package app

import (
	"cmp"
	"context"
	"math"
	"slices"
	"strings"
	"time"

	"flintsoftware.vn/flint-gara/internal/garage/domain"
	stock "flintsoftware.vn/flint-gara/internal/inventory/app"
	inventory "flintsoftware.vn/flint-gara/internal/inventory/domain"
	"flintsoftware.vn/flint-gara/internal/kernel"
)

// ---------- labour and kits ----------

// knownType keeps a kind of vehicle that exists. Empty is every kind.
func (s *Service) knownType(id string) string {
	if s.vehicleType(id) == nil {
		return ""
	}
	return id
}

func hoursOf(n kernel.Num, refusal string) (float64, error) {
	v, ok := n.Within(0, 500)
	if !ok {
		return 0, kernel.Invalid("%s", refusal)
	}
	return v, nil
}

func (s *Service) SaveService(ctx context.Context, id string, in ServiceInput) (string, error) {
	err := s.Tx(ctx, func(ctx context.Context) error {
		x, isNew := &domain.Service{}, id == ""
		if !isNew {
			var err error
			if x, err = s.Store.Service(ctx, id); err != nil {
				return err
			}
			if x == nil {
				return kernel.NotFound("")
			}
		}
		typed, err := kernel.Text(in.Code, "code", 40)
		if err != nil {
			return err
		}
		if x.Code, err = s.settleCode(ctx, ServiceCode, typed, x.Code, id); err != nil {
			return err
		}
		if x.Hours, err = hoursOf(in.Hours, "Giờ công không hợp lệ."); err != nil {
			return err
		}
		var f kernel.Fields
		x.Name = f.Required(in.Name, "tên công việc", 200)
		x.Category = f.Text(in.Category, "Nhóm", 60)
		x.Price = f.Money(in.Price, "Giá công")
		x.Note = f.Text(in.Note, "Ghi chú", 500)
		if f.Err != nil {
			return f.Err
		}
		months, err := whole(in.WarrantyMonths, "Bảo hành", 240)
		if err != nil {
			return err
		}
		x.WarrantyMonths, x.VehicleType, x.Active = int(months), s.knownType(in.VehicleType), isOn(in.Active)
		if isNew {
			id = kernel.NewID()
			x.ID = id
		}
		return s.Store.SaveService(ctx, *x, isNew)
	})
	return id, err
}

func (s *Service) KitList(ctx context.Context) ([]KitView, error) {
	kits, err := s.Kits(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.KitLines(ctx)
	if err != nil {
		return nil, err
	}
	lines := map[string][]KitLine{}
	for _, r := range rows {
		lines[r.KitID] = append(lines[r.KitID], r.KitLine)
	}
	out := []KitView{}
	for _, k := range kits {
		v := KitView{Kit: k, Lines: lines[k.ID]}
		if v.Lines == nil {
			v.Lines = []KitLine{}
		}
		for _, l := range v.Lines {
			v.Total += domain.Worth(l.Qty, float64(l.UnitPrice), 0, false)
		}
		out = append(out, v)
	}
	return out, nil
}

func (s *Service) SaveKit(ctx context.Context, id string, in KitInput) (string, error) {
	err := s.Tx(ctx, func(ctx context.Context) error {
		k, isNew := &domain.Kit{}, id == ""
		if !isNew {
			var err error
			if k, err = s.Store.Kit(ctx, id); err != nil {
				return err
			}
			if k == nil {
				return kernel.NotFound("")
			}
		}
		if len(in.Lines) == 0 {
			return kernel.Invalid("Thêm ít nhất một phụ tùng hoặc công việc.")
		}
		if len(in.Lines) > 60 {
			return kernel.Invalid("Tối đa 60 dòng.")
		}
		var f kernel.Fields
		k.Name = f.Required(in.Name, "tên gói", 200)
		k.Make = f.Text(in.Make, "make", 40)
		k.Model = f.Text(in.Model, "model", 60)
		k.Note = f.Text(in.Note, "note", 500)
		if f.Err != nil {
			return f.Err
		}
		km, err := whole(in.NextKM, "Km bảo dưỡng tới", 1e6)
		if err != nil {
			return err
		}
		months, err := whole(in.NextMonths, "Số tháng", 120)
		if err != nil {
			return err
		}
		k.NextKM, k.NextMonths, k.VehicleType, k.Active = km, int(months), s.knownType(in.VehicleType), isOn(in.Active)
		lines, err := s.kitParts(ctx, in.Lines)
		if err != nil {
			return err
		}
		if isNew {
			id = kernel.NewID()
			k.ID = id
		}
		return s.Store.SaveKit(ctx, *k, lines, isNew)
	})
	return id, err
}

func (s *Service) kitParts(ctx context.Context, in []KitLineInput) ([]domain.KitPart, error) {
	out, seen := []domain.KitPart{}, map[string]bool{}
	for _, l := range in {
		line, name := domain.KitPart{}, ""
		if l.ItemID != "" {
			part, err := s.Store.Part(ctx, l.ItemID)
			if err != nil {
				return nil, err
			}
			if part != nil {
				line.ItemID, name = &part.ID, part.Name
			}
		} else {
			service, err := s.Store.Service(ctx, l.ServiceID)
			if err != nil {
				return nil, err
			}
			if service != nil {
				line.ServiceID, name = &service.ID, service.Name
			}
		}
		if line.ItemID == nil && line.ServiceID == nil {
			return nil, kernel.Invalid("Một dòng trong gói không còn tồn tại.")
		}
		if key := cmp.Or(l.ItemID, l.ServiceID); seen[key] {
			return nil, kernel.Invalid("%s bị lặp.", name)
		} else {
			seen[key] = true
		}
		var err error
		if line.Qty, err = l.Qty.Quantity(name, s.Config.Get().QuantityDecimals); err != nil {
			return nil, err
		}
		out = append(out, line)
	}
	return out, nil
}

// ---------- parts ----------

// demand is what open jobs still need, with what each job has already.
func (s *Service) demand(ctx context.Context) (*domain.Demand, map[string][]domain.Handed, error) {
	handed, err := s.handedByJob(ctx, "")
	if err != nil {
		return nil, nil, err
	}
	balances, err := s.Balances(ctx)
	if err != nil {
		return nil, nil, err
	}
	wanted, err := s.Wanted(ctx)
	if err != nil {
		return nil, nil, err
	}
	got := func(jobID, itemID string) float64 {
		w := domain.WorkOrder{Handed: handed[jobID]}
		return w.HandedOf(itemID).Qty
	}
	return domain.Share(wanted, balances, got, s.Config.Get().QuantityDecimals), handed, nil
}

// Needed is what one job still has to get from the shelves.
func (s *Service) Needed(ctx context.Context, jobID string) ([]domain.Wanted, error) {
	need, _, err := s.demand(ctx)
	if err != nil {
		return nil, err
	}
	return need.ByJob[jobID], nil
}

// handedByJob adds up what mechanics hold, of one job or of all.
func (s *Service) handedByJob(ctx context.Context, jobID string) (map[string][]domain.Handed, error) {
	rows, err := s.Handed(ctx, jobID)
	round := s.Config.Get().QuantityDecimals.Round
	out := map[string][]domain.Handed{}
	for _, r := range rows {
		list := out[r.JobID]
		i := slices.IndexFunc(list, func(h domain.Handed) bool { return h.ItemID == r.ItemID })
		if i < 0 {
			list, i = append(list, domain.Handed{ItemID: r.ItemID}), len(list)
		}
		list[i].Qty = round(list[i].Qty + r.Qty)
		list[i].Cost += r.Qty * float64(r.UnitCost)
		out[r.JobID] = list
	}
	return out, err
}

func texts(list []domain.Fitment) []string {
	out := []string{}
	for _, f := range list {
		out = append(out, f.String())
	}
	return out
}

func (s *Service) PartList(ctx context.Context, f PartFilter) ([]PartRow, error) {
	rows, err := s.Stock.Stock(ctx, f.StockFilter)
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
	incoming, err := s.Incoming(ctx)
	if err != nil {
		return nil, err
	}
	facts, err := s.Parts(ctx)
	if err != nil {
		return nil, err
	}
	used, err := s.Used(ctx, kernel.Stamp(time.Now().AddDate(0, 0, -90)))
	if err != nil {
		return nil, err
	}
	shelves, err := s.Shelves(ctx)
	if err != nil {
		return nil, err
	}
	places := map[string][]string{}
	for _, x := range shelves {
		if f.Warehouse == "" || f.Warehouse == x.WarehouseID {
			places[x.ItemID] = append(places[x.ItemID], x.Shelf)
		}
	}
	named := f.Make != ""
	if f.Vehicle != "" {
		v, err := s.Store.Vehicle(ctx, f.Vehicle)
		if err != nil {
			return nil, err
		}
		if named = v != nil; named {
			f.Make, f.Model, f.Year = v.Make, v.Model, yearOf(v.Year)
		}
	}
	out, round := []PartRow{}, s.Config.Get().QuantityDecimals.Round
	for _, r := range rows {
		x, own := facts[r.ID], fits[r.ID]
		r.Low = r.MinStock > 0 && r.Qty <= r.MinStock
		p := PartRow{StockRow: r, Barcode: x.Barcode, Fields: x.Fields, WarrantyMonths: x.WarrantyMonths, WarrantyKM: x.WarrantyKM, Shelf: strings.Join(places[r.ID], ", "), Fits: texts(own), Makes: []string{},
			Reserved: need.Held[domain.Shelf{ItemID: r.ID, WarehouseID: f.Warehouse}], Incoming: incoming[r.ID], Used: used[r.ID]}
		p.Available = round(r.Qty - p.Reserved)
		for _, y := range own {
			if !slices.Contains(p.Makes, y.Make) {
				p.Makes = append(p.Makes, y.Make)
			}
		}
		if named {
			p.Fit = domain.FitOf(own, f.Make, f.Model, f.Year)
		}
		out = append(out, p)
	}
	return out, nil
}

func yearOf(year *int) int {
	if year == nil {
		return 0
	}
	return *year
}

// SavePart saves the item in the warehouse with its warranty, the vehicles it fits and where it lies.
func (s *Service) SavePart(ctx context.Context, id string, in PartInput) (string, error) {
	err := s.Tx(ctx, func(ctx context.Context) (err error) {
		if id, err = s.Stock.SaveItem(ctx, id, in.ItemInput); err != nil {
			return err
		}
		if in.WarrantyMonths != nil || in.WarrantyKM != nil {
			if err := s.saveTerms(ctx, id, in.WarrantyMonths, in.WarrantyKM); err != nil {
				return err
			}
		}
		if in.Fitments != nil {
			list, err := readFitments(in.Fitments)
			if err != nil {
				return err
			}
			if err := s.SaveFitments(ctx, id, list); err != nil {
				return err
			}
		}
		warehouses, err := s.Stock.Warehouses(ctx)
		if err != nil {
			return err
		}
		for _, w := range warehouses {
			if shelf, given := in.Shelves[w.ID]; given {
				if err := s.SaveShelf(ctx, ShelfRow{id, w.ID, kernel.Clip(strings.ToUpper(shelf), 40)}); err != nil {
					return err
				}
			}
		}
		return nil
	})
	return id, err
}

// saveTerms changes the warranty of a part. The half that is not sent stays.
func (s *Service) saveTerms(ctx context.Context, id string, months, km *kernel.Num) error {
	old, err := s.Store.Part(ctx, id)
	if err != nil {
		return err
	}
	t := domain.Terms{ItemID: id, WarrantyMonths: old.WarrantyMonths, WarrantyKM: old.WarrantyKM}
	if months != nil {
		n, err := whole(*months, "Bảo hành", 240)
		if err != nil {
			return err
		}
		t.WarrantyMonths = int(n)
	}
	if km != nil {
		if t.WarrantyKM, err = whole(*km, "Bảo hành theo km", 1e6); err != nil {
			return err
		}
	}
	return s.Store.SaveTerms(ctx, t)
}

func readFitments(in []FitmentInput) ([]domain.Fitment, error) {
	if len(in) > 200 {
		return nil, kernel.Invalid("Tối đa 200 dòng xe.")
	}
	out := []domain.Fitment{}
	for _, x := range in {
		var f kernel.Fields
		fit := domain.Fitment{Make: f.Required(x.Make, "hãng xe", 40), Model: f.Text(x.Model, "Dòng xe", 60)}
		if f.Err != nil {
			return nil, f.Err
		}
		for _, y := range []struct {
			typed kernel.Num
			into  **int
		}{{x.YearFrom, &fit.YearFrom}, {x.YearTo, &fit.YearTo}} {
			n, err := whole(y.typed, "Đời xe", 2100)
			if err != nil {
				return nil, err
			}
			if year := int(n); year != 0 {
				*y.into = &year
			}
		}
		if fit.YearFrom != nil && fit.YearTo != nil && *fit.YearFrom > *fit.YearTo {
			return nil, kernel.Invalid("%s: đời xe từ %d đến %d bị ngược.", fit.Make, *fit.YearFrom, *fit.YearTo)
		}
		out = append(out, fit)
	}
	return out, nil
}

func (s *Service) PartDetail(ctx context.Context, id string) (*PartDetail, error) {
	item, err := s.Stock.ItemDetail(ctx, id)
	if err != nil {
		return nil, err
	}
	need, _, err := s.demand(ctx)
	if err != nil {
		return nil, err
	}
	facts, err := s.Store.Part(ctx, id)
	if err != nil {
		return nil, err
	}
	fits, err := s.Fitments(ctx, id)
	if err != nil {
		return nil, err
	}
	incoming, err := s.Incoming(ctx)
	if err != nil {
		return nil, err
	}
	out := &PartDetail{ItemView: item.ItemView, Balances: []PartBalance{}, Ledger: []PartMove{}, Fitments: fits[id], Fits: texts(fits[id]), WarrantyMonths: facts.WarrantyMonths, WarrantyKM: facts.WarrantyKM,
		Reserved: need.Held[domain.Shelf{ItemID: id}], Incoming: incoming[id], Waiting: []PartWait{}}
	if out.Fitments == nil {
		out.Fitments = []domain.Fitment{}
	}
	out.Available = s.Config.Get().QuantityDecimals.Round(item.OnHand - out.Reserved)
	shelves, err := s.shelvesOf(ctx, "")
	if err != nil {
		return nil, err
	}
	for _, b := range item.Balances {
		here := domain.Shelf{ItemID: id, WarehouseID: b.WarehouseID}
		out.Balances = append(out.Balances, PartBalance{b, shelves[here], need.Held[here]})
	}
	inside, err := s.JobRows(ctx, JobFilter{Inside: true})
	if err != nil {
		return nil, err
	}
	for _, l := range need.All {
		if l.ItemID == id {
			i := slices.IndexFunc(inside, func(j JobRow) bool { return j.ID == l.JobID })
			out.Waiting = append(out.Waiting, PartWait{l.JobID, l.Number, l.Need, l.Short, inside[i].Plate, inside[i].PlateColor})
		}
	}
	moves, err := s.MovesOfJobs(ctx, id)
	if err != nil {
		return nil, err
	}
	for _, l := range item.Ledger {
		m := PartMove{LedgerEntry: l}
		if l.Type != nil {
			kind := string(*l.Type)
			m.Type = &kind
		}
		for _, x := range moves {
			switch {
			case l.DocumentID != nil && x.DocumentID == *l.DocumentID:
				m.JobID, m.JobNumber, m.Plate = &x.JobID, &x.JobNumber, &x.Plate
			case x.LedgerID == l.ID:
				kind := string(ReturnNumber)
				m.Type, m.Number, m.JobID, m.JobNumber, m.Plate = &kind, &x.Number, &x.JobID, &x.JobNumber, &x.Plate
			}
		}
		out.Ledger = append(out.Ledger, m)
	}
	return out, nil
}

// shelvesOf tells where things lie, in one warehouse or in all.
func (s *Service) shelvesOf(ctx context.Context, warehouseID string) (map[domain.Shelf]string, error) {
	rows, err := s.Shelves(ctx)
	out := map[domain.Shelf]string{}
	for _, r := range rows {
		if warehouseID == "" || r.WarehouseID == warehouseID {
			out[domain.Shelf{ItemID: r.ItemID, WarehouseID: r.WarehouseID}] = r.Shelf
		}
	}
	return out, err
}

// ---------- what to buy ----------

// Needs are the parts that open jobs wait for, and parts at or under their minimum. Drafts of purchases count as ordered.
func (s *Service) Needs(ctx context.Context) ([]Need, error) {
	parts, err := s.PartList(ctx, PartFilter{})
	if err != nil {
		return nil, err
	}
	need, _, err := s.demand(ctx)
	if err != nil {
		return nil, err
	}
	bought, err := s.LastBought(ctx)
	if err != nil {
		return nil, err
	}
	inside, err := s.JobRows(ctx, JobFilter{Inside: true})
	if err != nil {
		return nil, err
	}
	jobs := map[string]JobRow{}
	for _, j := range inside {
		jobs[j.ID] = j
	}
	out, round := []Need{}, s.Config.Get().QuantityDecimals.Round
	for _, p := range parts {
		n := Need{ID: p.ID, Code: p.Code, Name: p.Name, Unit: p.Unit, Category: p.Category, Qty: p.Qty, Reserved: p.Reserved, Available: p.Available, Incoming: p.Incoming, MinStock: p.MinStock, Used: p.Used, Cost: p.Cost, Jobs: []NeedJob{}}
		lacking := 0.0
		for _, l := range need.All {
			if l.ItemID == p.ID && l.Short > 0 {
				lacking += l.Short
				n.Jobs = append(n.Jobs, NeedJob{l.JobID, l.Number, l.Short, jobs[l.JobID].Plate, jobs[l.JobID].PlateColor})
			}
		}
		if ahead := round(p.Available + p.Incoming); p.MinStock > 0 && ahead <= p.MinStock {
			n.Buy = max(0, p.MinStock*2-ahead)
		}
		if len(n.Jobs) > 0 {
			n.Buy = max(n.Buy, lacking-p.Incoming)
		}
		if n.Buy = math.Ceil(n.Buy); n.Buy <= 0 {
			continue
		}
		if from, ok := bought[p.ID]; ok {
			n.Cost, n.SupplierID, n.SupplierName, n.BoughtAt = from.UnitCost, from.SupplierID, from.SupplierName, &from.OccurredAt
		}
		out = append(out, n)
	}
	slices.SortStableFunc(out, func(a, b Need) int {
		return cmp.Or(len(b.Jobs)-len(a.Jobs), cmp.Compare(a.Available, b.Available))
	})
	return out, nil
}

// warehouse is the one that was asked for when it is in use, or the first one.
func (s *Service) warehouse(ctx context.Context, id string) (string, error) {
	list, err := s.Stock.Warehouses(ctx)
	first := ""
	for _, w := range list {
		if w.Active {
			if w.ID == id {
				return id, nil
			}
			first = cmp.Or(first, w.ID)
		}
	}
	return first, err
}

// Purchase writes a draft for each supplier.
func (s *Service) Purchase(ctx context.Context, in PurchaseInput) (out []PurchaseDraft, err error) {
	err = s.Tx(ctx, func(ctx context.Context) error {
		if len(in.Lines) == 0 {
			return kernel.Invalid("Chọn phụ tùng cần nhập.")
		}
		warehouseID, err := s.warehouse(ctx, in.WarehouseID)
		if err != nil {
			return err
		}
		suppliers, lines := []string{}, map[string][]stock.LineInput{}
		for _, l := range in.Lines {
			if l.SupplierID == "" {
				return kernel.Invalid("Chọn nhà cung cấp cho mọi phụ tùng.")
			}
			cost := l.UnitCost
			if cost == nil {
				part, err := s.Store.Part(ctx, l.ItemID)
				if err != nil {
					return err
				}
				now := kernel.N(0)
				if part != nil {
					now = kernel.N(float64(part.Cost))
				}
				cost = &now
			}
			if lines[l.SupplierID] == nil {
				suppliers = append(suppliers, l.SupplierID)
			}
			lines[l.SupplierID] = append(lines[l.SupplierID], stock.LineInput{ItemID: l.ItemID, Qty: l.Qty, UnitCost: *cost})
		}
		for _, supplier := range suppliers {
			id, err := s.Stock.SaveDocument(ctx, "", stock.DocumentInput{Type: inventory.Receipt, WarehouseID: warehouseID, SupplierID: supplier, Note: "Lập từ danh sách cần nhập", Lines: lines[supplier]})
			if err != nil {
				return err
			}
			d, err := s.Stock.DocumentView(ctx, id)
			if err != nil {
				return err
			}
			out = append(out, PurchaseDraft{d.ID, d.Number, d.Total, *d.SupplierName})
		}
		return nil
	})
	return out, err
}

// SetTerms fills in the warranty of a part and where it lies, as far as they are given.
func (s *Service) SetTerms(ctx context.Context, itemID, warehouseID string, months, km kernel.Num, shelf string) error {
	given := func(n kernel.Num) *kernel.Num {
		if n.Filled() {
			return &n
		}
		return nil
	}
	if months.Filled() || km.Filled() {
		if err := s.saveTerms(ctx, itemID, given(months), given(km)); err != nil {
			return err
		}
	}
	if shelf == "" {
		return nil
	}
	return s.SaveShelf(ctx, ShelfRow{itemID, warehouseID, kernel.Clip(strings.ToUpper(shelf), 40)})
}
