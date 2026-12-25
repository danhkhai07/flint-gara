package app

import (
	"cmp"
	"context"
	"math"
	"slices"
	"strings"

	"flintsoftware.vn/flint-gara/internal/garage/domain"
	"flintsoftware.vn/flint-gara/internal/kernel"
)

// sale is a delivered job as the figures see it. Money is without tax.
type sale struct {
	JobRow
	day                                   string
	revenue, parts, labour, spent, profit int64
}

func (s *Service) sales(ctx context.Context, from, to string) ([]sale, error) {
	jobs, err := s.JobRows(ctx, JobFilter{DeliveredFrom: from, DeliveredTo: to})
	if err != nil {
		return nil, err
	}
	handed, err := s.handedByJob(ctx, "")
	if err != nil {
		return nil, err
	}
	outside, err := s.OutsideCosts(ctx)
	if err != nil {
		return nil, err
	}
	out := []sale{}
	for _, j := range jobs {
		x := sale{JobRow: j, day: s.clock().Day(*j.DeliveredAt), revenue: j.Total - j.Tax}
		if gross := j.Parts + j.Labour; gross != 0 {
			x.parts = kernel.Round(float64(x.revenue) * float64(j.Parts) / float64(gross))
		}
		cost := float64(outside[j.ID])
		for _, h := range handed[j.ID] {
			cost += h.Cost
		}
		x.labour, x.spent = x.revenue-x.parts, kernel.Round(cost)
		x.profit = x.revenue - x.spent
		out = append(out, x)
	}
	return out, nil
}

func (s *Service) Overview(ctx context.Context) (*GarageOverview, error) {
	clock := s.clock()
	day := clock.Today()
	month, before := day[:7], kernel.AddDays(day[:7]+"-01", -1)[:7]
	out := &GarageOverview{Today: day, Stages: map[domain.JobStage]int{"received": 0, "quote": 0, "parts": 0, "working": 0, "ready": 0}, Flows: []GarageFlow{}, Owing: []Owing{}}

	flows := map[string]*GarageFlow{}
	for i := range 30 {
		out.Flows = append(out.Flows, GarageFlow{Day: kernel.AddDays(day, i-29)})
	}
	for i := range out.Flows {
		flows[out.Flows[i].Day] = &out.Flows[i]
	}
	since := min(before+"-01", out.Flows[0].Day)
	sales, err := s.sales(ctx, clock.Start(since), clock.Start(kernel.AddDays(day, 1)))
	if err != nil {
		return nil, err
	}
	for _, x := range sales {
		if strings.HasPrefix(x.day, month) {
			out.DoneMonth++
			out.Revenue, out.Profit = out.Revenue+x.revenue, out.Profit+x.profit
			out.PartsNet, out.LabourNet = out.PartsNet+x.parts, out.LabourNet+x.labour
		}
		if strings.HasPrefix(x.day, before) && x.day[8:] <= day[8:] {
			out.RevenueBefore += x.revenue
		}
		if f := flows[x.day]; f != nil {
			f.Parts, f.Labour, f.Jobs = f.Parts+x.parts, f.Labour+x.labour, f.Jobs+1
		}
	}
	if out.Jobs, err = s.Board(ctx); err != nil {
		return nil, err
	}
	out.Inside = len(out.Jobs)
	for _, j := range out.Jobs {
		out.Stages[j.Stage]++
	}
	if out.CashToday, err = s.CashSince(ctx, clock.Start(day)); err != nil {
		return nil, err
	}
	needs, err := s.Needs(ctx)
	if err != nil {
		return nil, err
	}
	out.Needs, out.NeedsCount = needs[:min(6, len(needs))], len(needs)
	for _, n := range needs {
		if len(n.Jobs) > 0 {
			out.NeedsWaiting++
		}
	}
	late, err := s.Reminders(ctx)
	if err != nil {
		return nil, err
	}
	out.Reminders, out.RemindersCount = late[:min(6, len(late))], len(late)
	customers, err := s.accounts(ctx, "")
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(customers, func(a, b CustomerRow) int { return cmp.Compare(b.Receivable, a.Receivable) })
	for _, c := range customers {
		if c.Receivable > 0 {
			if out.Receivable += c.Receivable; len(out.Owing) < 6 {
				out.Owing = append(out.Owing, Owing{c.ID, c.Name, c.Phone, c.Receivable})
			}
		}
	}
	parts, err := s.PartList(ctx, PartFilter{})
	if err != nil {
		return nil, err
	}
	for _, p := range parts {
		if out.StockValue += p.Value; p.Low {
			out.Low++
		}
	}
	out.SKU = len(parts)
	jobs, err := s.JobRows(ctx, JobFilter{})
	if err != nil {
		return nil, err
	}
	facts, err := s.Parts(ctx)
	out.Unused, out.HasItems = len(jobs) == 0, len(facts) > 0
	return out, err
}

const nobody = "Chưa giao thợ"

// ranked puts rows with the same key together, the largest groups of money first.
func ranked[Row, Out any](rows []Row, most int, key func(Row) string, sum func([]Row) Out, net func(Out) int64) []Out {
	groups, order := map[string][]Row{}, []string{}
	for _, r := range rows {
		k := key(r)
		if k == "" {
			continue
		}
		if groups[k] == nil {
			order = append(order, k)
		}
		groups[k] = append(groups[k], r)
	}
	out := []Out{}
	for _, k := range order {
		out = append(out, sum(groups[k]))
	}
	slices.SortStableFunc(out, func(a, b Out) int { return cmp.Compare(net(b), net(a)) })
	return out[:min(most, len(out))]
}

// soldLine is a line of the report with its share of what the customer really paid.
type soldLine struct {
	SoldLine
	net float64
	who string
}

// total adds up lines that belong together.
func total(lines []soldLine) (net int64, qty, hours float64) {
	sum := 0.0
	for _, l := range lines {
		sum, qty, hours = sum+l.net, qty+l.Qty, hours+l.Hours*l.Qty
	}
	return kernel.Round(sum), qty, hours
}

// Report is what was delivered in a period: this month when nothing is asked for.
func (s *Service) Report(ctx context.Context, from, to string) (*GarageReport, error) {
	clock, cfg := s.clock(), s.Config.Get()
	today := clock.Today()
	out := &GarageReport{From: cmp.Or(from, clock.Start(today[:7]+"-01")), To: cmp.Or(to, clock.Start(kernel.AddDays(today, 1))), CommissionPct: cfg.Commission}
	sales, err := s.sales(ctx, out.From, out.To)
	if err != nil {
		return nil, err
	}
	of := map[string]sale{}
	for _, x := range sales {
		of[x.ID] = x
		out.Jobs++
		out.Revenue, out.PartsNet, out.LabourNet = out.Revenue+x.revenue, out.PartsNet+x.parts, out.LabourNet+x.labour
		out.Cost, out.Profit, out.Tax = out.Cost+x.spent, out.Profit+x.profit, out.Tax+x.Tax
	}
	lines, err := s.SoldLines(ctx)
	if err != nil {
		return nil, err
	}
	parts, labour := []soldLine{}, []soldLine{}
	for _, l := range lines {
		job, ok := of[l.JobID]
		if !ok {
			continue
		}
		x := soldLine{SoldLine: l, who: cmp.Or(l.Technician, job.Technician, nobody)}
		if gross := job.Parts + job.Labour; gross != 0 {
			x.net = float64(l.Amount) * (float64(job.revenue) / float64(gross))
		}
		if l.Warranty {
			out.Warranty++
		}
		if l.Kind == domain.PartWork {
			parts = append(parts, x)
		} else {
			labour = append(labour, x)
		}
	}
	round := cfg.QuantityDecimals.Round
	out.Technicians = ranked(labour, 50, func(l soldLine) string { return l.who }, func(g []soldLine) TechnicianLine {
		jobs := map[string]bool{}
		for _, l := range g {
			jobs[l.JobID] = true
		}
		net, _, hours := total(g)
		x := TechnicianLine{Name: g[0].who, Jobs: len(jobs), Hours: math.Floor(hours*10+.5) / 10, Net: net}
		if x.Name != nobody {
			x.Commission = kernel.Round(float64(net) * cfg.Commission / 100)
		}
		return x
	}, func(x TechnicianLine) int64 { return x.Net })
	out.Parts = ranked(parts, 10, func(l soldLine) string { return *l.ItemID }, func(g []soldLine) SoldPart {
		net, qty, _ := total(g)
		return SoldPart{*g[0].ItemID, or(g[0].Code, ""), g[0].Name, or(g[0].ItemUnit, ""), round(qty), net}
	}, func(x SoldPart) int64 { return x.Net })
	out.Services = ranked(labour, 10, func(l soldLine) string { return or(l.ServiceID, fold(l.Name)) }, func(g []soldLine) SoldService {
		net, qty, _ := total(g)
		return SoldService{g[0].Name, round(qty), net}
	}, func(x SoldService) int64 { return x.Net })
	kind := func(x sale) string { return cmp.Or(strings.TrimSpace(x.Make+" "+x.Model), "Khác") }
	out.Makes = ranked(sales, 10, kind, func(g []sale) SoldMake {
		m := SoldMake{Name: kind(g[0]), Jobs: len(g)}
		for _, x := range g {
			m.Net += x.revenue
		}
		return m
	}, func(x SoldMake) int64 { return x.Net })
	return out, nil
}
