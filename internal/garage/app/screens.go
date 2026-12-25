package app

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"flintsoftware.vn/flint-gara/internal/garage/domain"
	stock "flintsoftware.vn/flint-gara/internal/inventory/app"
	"flintsoftware.vn/flint-gara/internal/kernel"
)

// rows reads jobs and works out where each one stands today.
func (s *Service) rows(ctx context.Context, f JobFilter) ([]JobRow, error) {
	jobs, err := s.JobRows(ctx, f)
	if err != nil || len(jobs) == 0 {
		return jobs, err
	}
	need, _, err := s.demand(ctx)
	if err != nil {
		return nil, err
	}
	paid, err := s.Paid(ctx, "")
	if err != nil {
		return nil, err
	}
	counts, err := s.WorkCounts(ctx)
	if err != nil {
		return nil, err
	}
	work, err := s.WorkNames(ctx)
	if err != nil {
		return nil, err
	}
	now := kernel.Now()
	for i := range jobs {
		j := &jobs[i]
		j.VehicleName = s.vehicleName(j.Make, j.Model, j.Year, j.VehicleType)
		if j.Work = work[j.ID]; j.Work == nil {
			j.Work = []string{}
		}
		f := JobFacts{WorkCount: counts[j.ID], ToIssue: len(need.ByJob[j.ID]), ShortNames: need.ShortOf(j.ID), Paid: paid[j.ID]}
		f.Short = len(f.ShortNames)
		f.Stage = j.Status.Stage(f.Proposed, f.Short)
		if j.Status != domain.Cancelled {
			f.Remaining = max(0, j.Total-f.Paid)
		}
		if j.Status == domain.Delivered {
			f.Debt = j.Total - f.Paid
		}
		f.Late = (j.Status == domain.Received || j.Status == domain.Working) && j.PromisedAt != "" && j.PromisedAt < now
		j.JobFacts = f
	}
	return jobs, nil
}

// Board is the vehicles in the garage, by when they are promised.
func (s *Service) Board(ctx context.Context) ([]JobRow, error) {
	return s.rows(ctx, JobFilter{Inside: true})
}

func (s *Service) Jobs(ctx context.Context, f JobListFilter) (*JobList, error) {
	rows, err := s.rows(ctx, f.JobFilter)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(f.Query) != "" {
		rows = slices.DeleteFunc(rows, func(j JobRow) bool {
			return !matches(f.Query, j.Plate, j.Number, j.CustomerName, j.CustomerPhone, strings.Join(strings.Fields(j.CustomerPhone), ""), j.VehicleName, j.Complaint)
		})
	}
	out := &JobList{}
	in := func(j JobRow, stage string) bool {
		switch stage {
		case "":
			return true
		case "open":
			return j.Status.Inside()
		case "debt":
			return j.Debt > 0
		}
		return string(j.Stage) == stage
	}
	for _, j := range rows {
		for stage, n := range map[string]*int{"": &out.Stages.All, "open": &out.Stages.Open, "delivered": &out.Stages.Delivered, "debt": &out.Stages.Debt, "cancelled": &out.Stages.Cancelled} {
			if in(j, stage) {
				*n++
			}
		}
	}
	rows = slices.DeleteFunc(rows, func(j JobRow) bool { return !in(j, f.Stage) })
	for _, j := range rows {
		if j.Status != domain.Cancelled {
			out.Total += j.Total
		}
		out.Debt += max(0, j.Debt)
	}
	out.Count, out.Rows = len(rows), rows
	if limit := min(2000, cmp.Or(max(0, f.Limit), 300)); !f.All && len(rows) > limit {
		out.Rows = rows[:limit]
	}
	return out, nil
}

// JobView is one job with everything about it.
func (s *Service) JobView(ctx context.Context, id string) (*JobView, error) {
	w, err := s.load(ctx, id)
	if err != nil {
		return nil, err
	}
	rows, err := s.rows(ctx, JobFilter{ID: id})
	if err != nil {
		return nil, err
	}
	out := &JobView{JobRow: rows[0], Lines: []LineView{}, Receipts: []domain.Receipt{}, Cost: w.Cost()}
	out.Profit = out.Total - out.Tax - out.Cost
	if out.Vehicle, err = s.jobVehicle(ctx, w); err != nil {
		return nil, err
	}
	owner, err := s.account(ctx, w.CustomerID)
	if err != nil {
		return nil, err
	}
	out.Customer = *owner
	warehouses, err := s.Stock.Warehouses(ctx)
	if err != nil {
		return nil, err
	}
	for _, x := range warehouses {
		if x.ID == w.WarehouseID {
			out.WarehouseName = x.Name
		}
	}
	if out.Lines, err = s.lineViews(ctx, w, rows[0]); err != nil {
		return nil, err
	}
	if out.Issues, err = s.Issues(ctx, id); err != nil {
		return nil, err
	}
	if out.Returns, err = s.Returns(ctx, id); err != nil {
		return nil, err
	}
	receipts, err := s.Receipts(ctx, ReceiptFilter{Job: id})
	if err != nil {
		return nil, err
	}
	for _, r := range slices.Backward(receipts) {
		if !r.Cancelled {
			out.Receipts = append(out.Receipts, r.Receipt)
		}
	}
	return out, nil
}

// jobVehicle tells what is known of the vehicle from its other visits.
func (s *Service) jobVehicle(ctx context.Context, w *domain.WorkOrder) (out JobVehicle, err error) {
	v, err := s.Store.Vehicle(ctx, w.VehicleID)
	if err != nil {
		return out, err
	}
	visits, err := s.Visits(ctx, v.ID)
	if err != nil {
		return out, err
	}
	visits = slices.DeleteFunc(visits, func(x domain.Visit) bool { return x.JobID == w.ID })
	out = JobVehicle{Vehicle: *v, Outlook: v.Outlook(visits, s.clock(), s.clock().Today()), Name: s.nameOf(*v)}
	out.LastKM = out.KM
	out.VehicleHistory, err = s.history(ctx, v.ID)
	out.Warranty = slices.DeleteFunc(out.Warranty, func(x WarrantyLine) bool { return !x.Live })
	return out, err
}

func (s *Service) lineViews(ctx context.Context, w *domain.WorkOrder, row JobRow) ([]LineView, error) {
	lines, err := s.LineViews(ctx, w.ID, w.WarehouseID)
	if err != nil {
		return nil, err
	}
	need, _, err := s.demand(ctx)
	if err != nil {
		return nil, err
	}
	fits, err := s.Fitments(ctx, "")
	if err != nil {
		return nil, err
	}
	shelves, err := s.shelvesOf(ctx, w.WarehouseID)
	if err != nil {
		return nil, err
	}
	round := w.Precision.Round
	for i := range lines {
		l := &lines[i]
		if l.Kind != domain.PartWork {
			continue
		}
		here := domain.Shelf{ItemID: *l.ItemID, WarehouseID: w.WarehouseID}
		for _, x := range need.ByJob[w.ID] {
			if x.ID == l.ID {
				l.Left, l.Short = x.Need, x.Short
			}
		}
		if l.State == domain.Approved {
			l.Issued = w.HandedOf(*l.ItemID).Qty
		}
		l.Available = round(l.Stock - round(need.Held[here]-l.Left))
		l.Shelf, l.Fit = shelves[here], domain.FitOf(fits[*l.ItemID], row.Make, row.Model, yearOf(row.Year))
	}
	return lines, nil
}

// Document is a document of the warehouse, with the job it belongs to and where its goods lie.
func (s *Service) Document(ctx context.Context, id string) (*GarageDocument, error) {
	d, err := s.Stock.DocumentView(ctx, id)
	if err != nil {
		return nil, err
	}
	out := &GarageDocument{DocumentHead: d.DocumentHead, Lines: []GarageDocumentLine{}}
	if out.Job, err = s.JobOfIssue(ctx, id); err != nil {
		return nil, err
	}
	shelves, err := s.shelvesOf(ctx, d.WarehouseID)
	for _, l := range d.Lines {
		out.Lines = append(out.Lines, GarageDocumentLine{l, shelves[domain.Shelf{ItemID: l.ItemID, WarehouseID: d.WarehouseID}]})
	}
	return out, err
}

// laid is the work of some days: what stands where, and what it is.
type laid struct {
	open   domain.Hours
	blocks map[string][]domain.Block
	of     map[string]PlanBlock
}

// lay puts the jobs and the bookings that are still to come on some days in a row. One booking can be left out.
func (s *Service) lay(ctx context.Context, days []string, except string) (*laid, error) {
	cfg, clock := s.Config.Get(), s.clock()
	out := &laid{open: domain.OpeningHours(cfg.OpenFrom, cfg.OpenTo), of: map[string]PlanBlock{}}
	rows, err := s.rows(ctx, JobFilter{InsideOrSince: clock.Start(kernel.AddDays(days[0], -60))})
	if err != nil {
		return nil, err
	}
	labour, err := s.Labour(ctx)
	if err != nil {
		return nil, err
	}
	work := map[string][]LabourRow{}
	for _, l := range labour {
		work[l.JobID] = append(work[l.JobID], l)
	}
	jobs := []domain.PlanJob{}
	for _, j := range rows {
		hours, names, kind := workOf(work[j.ID])
		jobs = append(jobs, domain.PlanJob{Job: j.Job, Hours: hours})
		out.of[j.ID] = PlanBlock{ID: j.ID, Number: j.Number, Plate: j.Plate, PlateColor: j.PlateColor, VehicleName: j.VehicleName, CustomerName: j.CustomerName, Technician: j.Technician, Bay: j.Bay, Stage: j.Stage, Late: j.Late, Kind: kind, Work: names}
	}
	expected, err := s.Expected(ctx)
	if err != nil {
		return nil, err
	}
	for _, b := range expected {
		if b.ID == except {
			continue
		}
		kinds, kind := b.Kinds(), ""
		if len(kinds) > 0 {
			kind = kinds[0]
		}
		jobs = append(jobs, domain.PlanJob{Job: domain.Job{ID: b.ID, Status: domain.Received, ReceivedAt: b.StartsAt, PlannedAt: b.StartsAt}, Hours: b.Hours})
		out.of[b.ID] = PlanBlock{ID: b.ID, Plate: b.Plate, PlateColor: "white", VehicleName: s.vehicleName(b.Make, b.Model, nil, b.Type), CustomerName: b.Name, Phone: b.Phone, Stage: domain.JobStage(domain.Received), Late: b.Overdue(time.Now()), Kind: kind, Work: kinds, Booking: string(b.Status)}
	}
	out.blocks = domain.Plan(jobs, days, out.open, clock, time.Now())
	return out, nil
}

func (s *Service) planDay(p *laid, day string) PlanDay {
	busy := domain.Busy(p.blocks[day], p.open)
	d := PlanDay{Day: day, Closed: s.closedOn(day), Jobs: len(p.blocks[day]), Hours: busy, Load: domain.LoadOf(busy, s.Config.Get().Room()), Blocks: []PlanBlock{}}
	for _, x := range p.blocks[day] {
		b := p.of[x.JobID]
		b.Start, b.End, b.More, b.Guess = x.Start, x.End, x.More, x.Guess
		if b.Booking != "" && !b.More {
			d.Booked++
		}
		d.Blocks = append(d.Blocks, b)
	}
	return d
}

// Plan lays the jobs and bookings out over some days.
func (s *Service) Plan(ctx context.Context, from string, days int) (*PlanView, error) {
	clock := s.clock()
	today, now := clock.Today(), time.Now()
	from = cmp.Or(kernel.DayOr(from), today)
	shown := []string{}
	for i := range min(31, max(1, days)) {
		shown = append(shown, kernel.AddDays(from, i))
	}
	p, err := s.lay(ctx, shown, "")
	if err != nil {
		return nil, err
	}
	midnight, _ := time.Parse(time.RFC3339, clock.Start(today))
	out := &PlanView{Open: p.open.Open, Close: p.open.Close, Room: s.Config.Get().Room(), Kinds: []string{}, Now: PlanNow{today, float64(now.Sub(midnight).Milliseconds()) / 36e5}}
	services, err := s.Services(ctx)
	if err != nil {
		return nil, err
	}
	for _, x := range services {
		if x.Category != "" && !slices.Contains(out.Kinds, x.Category) {
			out.Kinds = append(out.Kinds, x.Category)
		}
	}
	slices.Sort(out.Kinds)
	for _, day := range shown {
		out.Days = append(out.Days, s.planDay(p, day))
	}
	tomorrow := kernel.AddDays(today, 1)
	if !slices.Contains(shown, tomorrow) {
		if p, err = s.lay(ctx, []string{tomorrow}, ""); err != nil {
			return nil, err
		}
	}
	d := s.planDay(p, tomorrow)
	out.Ahead = PlanAhead{Day: tomorrow, Closed: d.Closed, Jobs: d.Jobs, Booked: d.Booked, Load: d.Load, Calm: p.open.Open + domain.Calmest(d.Hours)}
	return out, nil
}

// workOf adds up the labour of a job. Its kind is the category that takes the most time.
func workOf(lines []LabourRow) (hours float64, names []string, kind string) {
	per, order := map[string]float64{}, []string{}
	names = []string{}
	for _, l := range lines {
		hours += l.Hours * l.Qty
		names = append(names, l.Name)
		if _, ok := per[l.Category]; !ok {
			order = append(order, l.Category)
		}
		per[l.Category] += max(.01, l.Hours*l.Qty)
	}
	most := 0.0
	for _, c := range order {
		if per[c] > most {
			kind, most = c, per[c]
		}
	}
	return hours, names, kind
}

// Search is one box for everything: a plate, a phone number, a part code read from a label, a job number.
func (s *Service) Search(ctx context.Context, query string) (*Found, error) {
	out := &Found{Vehicles: []FoundVehicle{}, Parts: []FoundPart{}, Jobs: []FoundJob{}, Customers: []FoundCustomer{}}
	text, key := fold(query), domain.PlateKey(query)
	if len([]rune(text)) < 2 {
		return out, nil
	}
	has := func(words ...string) bool { return strings.Contains(kernel.Fold(strings.Join(words, " ")), text) }
	digits := digitsOf(text)
	isPhone := len(digits) >= 3 && digits == strings.NewReplacer(" ", "", ".", "").Replace(text)
	phone := func(p string) bool { return isPhone && strings.Contains(digitsOf(p), digits) }

	vehicles, err := s.VehicleList(ctx)
	if err != nil {
		return nil, err
	}
	for _, v := range vehicles {
		if len(out.Vehicles) < 6 && (len(key) > 1 && (strings.Contains(v.PlateKey, key) || strings.Contains(v.VIN, key)) || has(v.Name) || has(v.CustomerName) || phone(v.CustomerPhone)) {
			out.Vehicles = append(out.Vehicles, FoundVehicle{v.ID, v.Plate, v.PlateColor, v.Name, v.CustomerName, v.CustomerPhone, v.Inside})
		}
	}
	parts, err := s.PartList(ctx, PartFilter{})
	if err != nil {
		return nil, err
	}
	for _, p := range parts {
		words := []string{p.Code, p.Name, p.Barcode}
		for _, f := range s.Config.Get().ItemFields {
			words = append(words, p.Fields[f.ID])
		}
		if len(out.Parts) < 6 && has(words...) {
			out.Parts = append(out.Parts, FoundPart{p.ID, p.Code, p.Name, p.Unit, p.Available, p.Shelf, p.Price, p.Category})
		}
	}
	jobs, err := s.JobRows(ctx, JobFilter{})
	if err != nil {
		return nil, err
	}
	for _, j := range jobs {
		if len(out.Jobs) < 5 && strings.Contains(strings.ToUpper(j.Number), strings.ToUpper(strings.TrimSpace(query))) {
			out.Jobs = append(out.Jobs, FoundJob{j.ID, j.Number, j.Plate, j.PlateColor, s.vehicleName(j.Make, j.Model, j.Year, j.VehicleType), j.Status})
		}
	}
	customers, err := s.Accounts(ctx, "")
	slices.SortStableFunc(customers, func(a, b CustomerRow) int { return strings.Compare(a.CreatedAt, b.CreatedAt) })
	for _, c := range customers {
		if len(out.Customers) < 5 && (has(c.Name, c.Code) || phone(c.Phone)) {
			out.Customers = append(out.Customers, FoundCustomer{c.ID, c.Name, c.Phone, c.Code})
		}
	}
	return out, err
}

func digitsOf(s string) string {
	return strings.Map(func(r rune) rune {
		if r < '0' || r > '9' {
			return -1
		}
		return r
	}, s)
}

// ---------- files for Excel ----------

func csvFile(lines ...string) string { return "\uFEFF" + strings.Join(lines, "\n") }

var stageNames = map[domain.JobStage]string{"received": "Tiếp nhận", "quote": "Chờ khách duyệt", "parts": "Chờ phụ tùng", "working": "Đang sửa", "ready": "Chờ giao", "delivered": "Đã giao", "cancelled": "Đã hủy"}

func (s *Service) JobsCSV(ctx context.Context, f JobListFilter) (string, error) {
	f.All = true
	list, err := s.Jobs(ctx, f)
	if err != nil {
		return "", err
	}
	out := []string{kernel.CSVRow("Số phiếu", "Ngày nhận", "Biển số", "Xe", "Khách", "SĐT", "Km", "Yêu cầu", "Thợ", "Trạng thái", "Phụ tùng", "Công", "Giảm giá", "VAT", "Tổng", "Đã thu", "Còn phải thu")}
	for _, j := range list.Rows {
		out = append(out, kernel.CSVRow(j.Number, s.clock().Day(j.ReceivedAt), j.Plate, j.VehicleName, j.CustomerName, j.CustomerPhone, j.KM, j.Complaint, j.Technician, stageNames[j.Stage], j.Parts, j.Labour, j.Discount, j.Tax, j.Total, j.Paid, j.Remaining))
	}
	return csvFile(out...), nil
}

func (s *Service) PartsCSV(ctx context.Context, f PartFilter) (string, error) {
	rows, err := s.PartList(ctx, f)
	if err != nil {
		return "", err
	}
	fields := s.Config.Get().ItemFields
	head := []any{"Mã", "Tên", "Nhóm", "ĐVT", "Vị trí", "Dòng xe", "Tồn", "Đang giữ", "Dùng được", "Đang đặt", "Định mức", "Giá vốn", "Giá bán", "Giá trị tồn"}
	for _, f := range fields {
		head = append(head, f.Label)
	}
	out := []string{kernel.CSVRow(head...)}
	for _, p := range rows {
		cells := []any{p.Code, p.Name, or(p.Category, ""), p.Unit, p.Shelf, strings.Join(p.Fits, "; "), p.Qty, p.Reserved, p.Available, p.Incoming, p.MinStock, p.Cost, p.Price, p.Value}
		for _, f := range fields {
			cells = append(cells, p.Fields[f.ID])
		}
		out = append(out, kernel.CSVRow(cells...))
	}
	return csvFile(out...), nil
}

func (s *Service) NeedsCSV(ctx context.Context) (string, error) {
	rows, err := s.Needs(ctx)
	if err != nil {
		return "", err
	}
	out := []string{kernel.CSVRow("Nhà cung cấp", "Mã", "Phụ tùng", "ĐVT", "Cần nhập", "Dùng được", "Đang đặt", "Định mức", "Giá nhập gần nhất", "Xe đang chờ")}
	for _, n := range rows {
		plates := []string{}
		for _, j := range n.Jobs {
			plates = append(plates, j.Plate)
		}
		out = append(out, kernel.CSVRow(n.SupplierName, n.Code, n.Name, n.Unit, n.Buy, n.Available, n.Incoming, n.MinStock, n.Cost, strings.Join(plates, "; ")))
	}
	return csvFile(out...), nil
}

var _ Stock = (*stock.Service)(nil)
