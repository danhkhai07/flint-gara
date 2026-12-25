package suite

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"time"

	repair "flintsoftware.vn/flint-gara/internal/garage/app"
	"flintsoftware.vn/flint-gara/internal/garage/domain"
	"flintsoftware.vn/flint-gara/internal/kernel"
)

// partSeed is what the sample data of a garage adds to an item.
type partSeed struct {
	Shelf    string        `json:"shelf"`
	Fits     [][]any       `json:"fits"`     // make, model, from, to
	Warranty []*kernel.Num `json:"warranty"` // months, km
}

// garageSeed is the part of the sample data that tells what happened in a garage.
type garageSeed struct {
	Adviser   string                 `json:"adviser"`
	Services  []repair.ServiceInput  `json:"services"`
	Customers []repair.CustomerInput `json:"customers"`
	Vehicles  []struct {
		repair.VehicleInput
		Owner string `json:"owner"`
	} `json:"vehicles"`
	Kits []struct {
		repair.KitInput
		Lines lines `json:"lines"`
	} `json:"kits"`
	Jobs     []seedJob     `json:"jobs"`
	Bookings []seedBooking `json:"bookings"`
}

// seedBooking is a customer who has asked for a time. When is days from today, hour.
type seedBooking struct {
	repair.BookingInput
	When   []float64 `json:"when"`
	Link   bool      `json:"link"` // booked by the customer, not by staff
	Waits  bool      `json:"waits"`
	Missed bool      `json:"missed"`
}
type seedJob struct {
	Plate      string              `json:"plate"`
	DaysAgo    int                 `json:"daysAgo"`
	Hour       *float64            `json:"hour"`
	Stage      string              `json:"stage"` // where it stands today; empty when the vehicle has left
	Stay       int                 `json:"stay"`  // days in the garage
	KM         float64             `json:"km"`
	Fuel       *float64            `json:"fuel"`
	Complaint  string              `json:"complaint"`
	Condition  string              `json:"condition"`
	Diagnosis  string              `json:"diagnosis"`
	Adviser    string              `json:"adviser"`
	Technician string              `json:"technician"`
	Bay        string              `json:"bay"`
	Note       string              `json:"note"`
	Due        *float64            `json:"due"`  // hours from now
	Plan       []float64           `json:"plan"` // days from today, hour
	Discount   float64             `json:"discount"`
	Tax        float64             `json:"tax"`
	Deposit    float64             `json:"deposit"`
	Pay        *float64            `json:"pay"`
	Method     string              `json:"method"`
	Next       []int               `json:"next"` // months, km
	Issue      *bool               `json:"issue"`
	Hold       []string            `json:"hold"` // parts not handed out yet
	Done       []string            `json:"done"`
	Cancelled  string              `json:"cancelled"`
	Lines      [][]json.RawMessage `json:"lines"` // code, number, more
}

// when is an hour of a day that lies back, but never later than now.
func (g *Garage) when(ago int, hour float64) string {
	return g.stamp(kernel.AddDays(g.Config.Get().Clock().Today(), -ago), hour, ago == 0)
}
func (g *Garage) stamp(day string, hour float64, past bool) string {
	midnight, _ := time.Parse(time.RFC3339, g.Config.Get().Clock().Start(day))
	t := midnight.Add(time.Duration(math.Round(hour*3600)) * time.Second)
	if now := time.Now(); past && t.After(now) {
		t = now
	}
	return kernel.Stamp(t)
}

// workingHour moves a time from now into opening hours, so that the sample garage looks right whenever it is opened.
func (g *Garage) workingHour(hours float64) string {
	half := 30 * time.Minute
	t := time.Now().Add(time.Duration(hours * float64(time.Hour))).Round(half)
	day := g.Config.Get().Clock().Day(kernel.Stamp(t))
	midnight, _ := time.Parse(time.RFC3339, g.Config.Get().Clock().Start(day))
	h := t.Sub(midnight).Hours()
	switch {
	case h >= 8 && h <= 17.5:
		return kernel.Stamp(t)
	case hours < 0 && h < 8:
		return g.stamp(day, -6.5, false)
	case hours < 0:
		return g.stamp(day, 17.5, false)
	}
	spread := float64(int(math.Floor(hours*2))%12) / 2
	if h < 8 {
		return g.stamp(day, 9+spread, false)
	}
	return g.stamp(day, 33+spread, false)
}

// repair tells the story of the garage: parts come in, vehicles are repaired, and some of them are still inside.
func (data *garageSeed) repair(ctx context.Context, g *Garage, all *seedData, ids map[string]string, events []happening) ([]happening, error) {
	if err := data.masters(ctx, g, all, ids); err != nil {
		return nil, err
	}
	times := make([]string, len(events))
	for i, e := range events {
		times[i] = g.when(e.daysAgo, 7.5)
	}
	happens := func(ago int, hour float64, do func() error) {
		events, times = append(events, happening{ago, 0, do}), append(times, g.when(ago, hour))
	}
	for _, j := range data.Jobs {
		data.job(ctx, g, j, ids, happens)
	}
	order := make([]int, len(events))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(times[a], times[b]) })
	out := []happening{}
	for _, i := range order {
		out = append(out, events[i])
	}
	for _, j := range data.Jobs {
		if len(j.Plan) == 2 {
			out = append(out, happening{do: func() error {
				job, err := g.JobInside(ctx, ids["vehicle "+j.Plate], "")
				if job == nil || err != nil {
					return err
				}
				job.PlannedAt = g.stamp(kernel.AddDays(g.Config.Get().Clock().Today(), int(j.Plan[0])), j.Plan[1], false)
				return g.Store.SaveJob(ctx, *job, false)
			}})
		}
	}
	for _, b := range data.Bookings {
		out = append(out, happening{do: func() error { return g.sampleBooking(ctx, b) }})
	}
	return out, nil
}

func (g *Garage) sampleBooking(ctx context.Context, b seedBooking) error {
	b.StartsAt = g.stamp(kernel.AddDays(g.Config.Get().Clock().Today(), int(b.When[0])), b.When[1], false)
	id, err := g.WriteBooking(ctx, "", b.BookingInput)
	if err != nil {
		return fmt.Errorf("sample booking of %s: %w", b.Plate, err)
	}
	made, err := g.Store.Booking(ctx, id)
	if err != nil {
		return err
	}
	if b.Link {
		made.Source = "link"
	}
	if b.Waits {
		made.Status = domain.Waiting
	}
	if b.Missed {
		made.Status = domain.Missed
	}
	return g.SaveBooking(ctx, *made, false)
}

func (data *garageSeed) masters(ctx context.Context, g *Garage, all *seedData, ids map[string]string) (err error) {
	for _, x := range data.Services {
		if ids[x.Code], err = g.SaveService(ctx, "", x); err != nil {
			return err
		}
	}
	for _, c := range data.Customers {
		if ids[c.Code], err = g.SaveCustomer(ctx, "", c); err != nil {
			return err
		}
	}
	for _, v := range data.Vehicles {
		if v.CustomerID, err = ref(ids, v.Owner); err != nil {
			return err
		}
		if ids["vehicle "+v.Plate], err = g.SaveVehicle(ctx, "", v.VehicleInput); err != nil {
			return err
		}
	}
	for _, i := range all.Items {
		if err := g.sampleTerms(ctx, ids[i.Code], ids[all.Warehouses[0].Code], i.partSeed); err != nil {
			return fmt.Errorf("sample part %s: %w", i.Code, err)
		}
	}
	for _, k := range data.Kits {
		err := k.Lines.each(ids, func(id string, qty, _ kernel.Num) {
			line := repair.KitLineInput{ItemID: id, Qty: qty.Or(1)}
			if slices.ContainsFunc(data.Services, func(x repair.ServiceInput) bool { return ids[x.Code] == id }) {
				line.ItemID, line.ServiceID = "", id
			}
			k.KitInput.Lines = append(k.KitInput.Lines, line)
		})
		if err == nil {
			_, err = g.SaveKit(ctx, "", k.KitInput)
		}
		if err != nil {
			return fmt.Errorf("sample kit %s: %w", k.Name, err)
		}
	}
	return nil
}

func (g *Garage) sampleTerms(ctx context.Context, itemID, warehouseID string, p partSeed) error {
	months, km := kernel.N(0), kernel.N(0)
	for i, into := range []*kernel.Num{&months, &km} {
		if i < len(p.Warranty) && p.Warranty[i] != nil {
			*into = *p.Warranty[i]
		}
	}
	if err := g.SetTerms(ctx, itemID, warehouseID, months, km, p.Shelf); err != nil {
		return err
	}
	fits := []domain.Fitment{}
	for _, x := range p.Fits {
		f := domain.Fitment{}
		for i, v := range x {
			switch v := v.(type) {
			case string:
				if i == 0 {
					f.Make = v
				} else {
					f.Model = v
				}
			case float64:
				if year := int(v); i == 2 {
					f.YearFrom = &year
				} else {
					f.YearTo = &year
				}
			}
		}
		fits = append(fits, f)
	}
	return g.SaveFitments(ctx, itemID, fits)
}

// line reads [code, number, more].
func (g *Garage) sampleLine(ctx context.Context, raw []json.RawMessage, ids map[string]string) (l repair.WorkInput, err error) {
	code := ""
	l = repair.WorkInput{Kind: domain.LabourWork, Qty: kernel.N(1), State: domain.Approved}
	for i, into := range []any{&code, &l.Qty, &l} {
		if i < len(raw) {
			if err := json.Unmarshal(raw[i], into); err != nil {
				return l, err
			}
		}
	}
	id, err := ref(ids, code)
	if err != nil {
		return l, err
	}
	service, err := g.Store.Service(ctx, id)
	if err != nil {
		return l, err
	}
	if service != nil {
		l.ServiceID, l.UnitPrice = id, l.UnitPrice.Or(float64(service.Price))
		return l, nil
	}
	part, err := g.Store.Part(ctx, id)
	if err != nil {
		return l, err
	}
	l.Kind, l.ItemID, l.UnitPrice = domain.PartWork, id, l.UnitPrice.Or(float64(part.Price))
	return l, nil
}

// job tells what happened to one vehicle.
func (data *garageSeed) job(ctx context.Context, g *Garage, j seedJob, ids map[string]string, happens func(ago int, hour float64, do func() error)) {
	id, hour := "", float64(8+(len(j.Plate)+j.DaysAgo)%6)
	if j.Hour != nil {
		hour = *j.Hour
	}
	waiting := j.Stage == "received" || j.Stage == "quote"
	happens(j.DaysAgo, hour, func() error {
		vehicle, err := g.Store.Vehicle(ctx, ids["vehicle "+j.Plate])
		if err != nil {
			return err
		}
		num := func(v float64) *kernel.Num { n := kernel.N(v); return &n }
		text := func(v string) *string { return &v }
		received, fuel, promised := g.when(j.DaysAgo, hour+float64(j.DaysAgo*7%50)/60), 4.0, ""
		if j.Fuel != nil {
			fuel = *j.Fuel
		}
		if j.Due != nil {
			promised = g.workingHour(*j.Due)
		}
		in := repair.JobInput{VehicleID: vehicle.ID, CustomerID: vehicle.CustomerID, KM: num(j.KM), KMOK: true, Fuel: num(fuel), Complaint: &j.Complaint, Condition: &j.Condition, Diagnosis: &j.Diagnosis,
			Adviser: text(cmp.Or(j.Adviser, data.Adviser)), Technician: &j.Technician, Bay: &j.Bay, Note: &j.Note, ReceivedAt: &received, PromisedAt: &promised, Discount: num(j.Discount), TaxRate: num(j.Tax), Lines: []repair.WorkInput{}, Start: !waiting}
		for _, raw := range j.Lines {
			l, err := g.sampleLine(ctx, raw, ids)
			if err != nil {
				return err
			}
			in.Lines = append(in.Lines, l)
		}
		if id, err = g.WriteJob(ctx, "", in); err != nil {
			return fmt.Errorf("sample job of %s, %d days ago: %w", j.Plate, j.DaysAgo, err)
		}
		if waiting {
			return nil
		}
		job, err := g.Job(ctx, id)
		if err != nil {
			return err
		}
		t, _ := time.Parse(time.RFC3339, received)
		started := kernel.Stamp(t.Add(30 * time.Minute))
		job.StartedAt = &started
		return g.Store.SaveJob(ctx, *job, false)
	})
	if j.Deposit != 0 {
		happens(j.DaysAgo, hour+.2, func() error {
			_, err := g.TakeMoney(ctx, repair.ReceiptInput{JobID: id, Amount: kernel.N(j.Deposit), Method: "Chuyển khoản", Note: "Khách đặt cọc", OccurredAt: g.when(j.DaysAgo, hour+.2)})
			return err
		})
	}
	if !waiting && (j.Issue == nil || *j.Issue) {
		happens(j.DaysAgo, hour+.5, func() error { return g.sampleIssue(ctx, id, j, ids, g.when(j.DaysAgo, hour+.5)) })
	}
	if len(j.Done) > 0 {
		happens(j.DaysAgo, hour+.6, func() error {
			lines, err := g.Lines(ctx, id)
			if err != nil {
				return err
			}
			for i, l := range lines {
				lines[i].Done = slices.ContainsFunc(j.Done, func(code string) bool {
					return l.ItemID != nil && *l.ItemID == ids[code] || l.ServiceID != nil && *l.ServiceID == ids[code]
				})
			}
			return g.SaveLines(ctx, id, lines)
		})
	}
	out := j.DaysAgo - j.Stay
	switch j.Stage {
	case "":
		happens(out, hour+4, func() error { return g.sampleDelivery(ctx, id, j, out, hour) })
	case "ready":
		happens(out, hour+1.5, func() error { return g.Finish(ctx, id, repair.WhenInput{OccurredAt: g.when(out, hour+1.5)}) })
	}
	if j.Cancelled != "" {
		happens(j.DaysAgo, hour+1, func() error { return g.Cancel(ctx, id, repair.ReasonInput{Reason: j.Cancelled}) })
	}
}

// sampleIssue hands out what is on the shelf.
func (g *Garage) sampleIssue(ctx context.Context, id string, j seedJob, ids map[string]string, at string) error {
	needed, err := g.Needed(ctx, id)
	if err != nil {
		return err
	}
	in := repair.HandInput{OccurredAt: at}
	for _, l := range needed {
		if l.Short == 0 && !slices.ContainsFunc(j.Hold, func(code string) bool { return ids[code] == l.ItemID }) {
			in.Lines = append(in.Lines, repair.HandLine{ItemID: l.ItemID, Qty: kernel.N(l.Need)})
		}
	}
	if len(in.Lines) == 0 {
		return nil
	}
	return g.Service.Issue(ctx, id, in)
}

func (g *Garage) sampleDelivery(ctx context.Context, id string, j seedJob, out int, hour float64) error {
	if err := g.Finish(ctx, id, repair.WhenInput{OccurredAt: g.when(out, hour+3)}); err != nil {
		return fmt.Errorf("sample job of %s, %d days ago: %w", j.Plate, j.DaysAgo, err)
	}
	job, err := g.Job(ctx, id)
	if err != nil {
		return err
	}
	vehicle, err := g.Store.Vehicle(ctx, job.VehicleID)
	if err != nil {
		return err
	}
	months, km := 6, 5000
	if vehicle.Type == "bike" {
		months, km = 3, 3000
	}
	if len(j.Next) == 2 {
		months, km = j.Next[0], j.Next[1]
	}
	date, next := "", kernel.N(0)
	if months > 0 {
		date = domain.MonthsLater(g.Config.Get().Clock().Day(g.when(out, 9)), months)
	}
	if km > 0 {
		next = kernel.N(j.KM + float64(km))
	}
	in := repair.DeliverInput{OccurredAt: g.when(out, hour+4), NextDate: &date, NextKM: &next}
	total := float64(job.Total)
	paid := total
	if j.Pay != nil {
		paid = *j.Pay
	}
	if paid > 0 {
		method := "Tiền mặt"
		if total > 1_500_000 {
			method = "Chuyển khoản"
		}
		in.Pay = repair.Payments{{Amount: kernel.N(min(paid, total-j.Deposit)), Method: cmp.Or(j.Method, method)}}
	}
	return g.Service.Deliver(ctx, id, in)
}
