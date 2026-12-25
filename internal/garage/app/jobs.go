package app

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"flintsoftware.vn/flint-gara/internal/garage/domain"
	stock "flintsoftware.vn/flint-gara/internal/inventory/app"
	inventory "flintsoftware.vn/flint-gara/internal/inventory/domain"
	"flintsoftware.vn/flint-gara/internal/kernel"
)

// load brings together everything the rules of a job look at.
func (s *Service) load(ctx context.Context, id string) (*domain.WorkOrder, error) {
	j, err := s.Job(ctx, id)
	if err != nil {
		return nil, err
	}
	if j == nil {
		return nil, kernel.NotFound("")
	}
	w := &domain.WorkOrder{Job: *j, Precision: s.Config.Get().QuantityDecimals}
	if w.Lines, err = s.Lines(ctx, id); err != nil {
		return nil, err
	}
	handed, err := s.handedByJob(ctx, id)
	if err != nil {
		return nil, err
	}
	paid, err := s.Paid(ctx, id)
	w.Handed, w.Paid = handed[id], paid[id]
	return w, err
}

// change loads a job, lets do work on it and saves it with its lines.
func (s *Service) change(ctx context.Context, id string, do func(ctx context.Context, w *domain.WorkOrder) error) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		w, err := s.load(ctx, id)
		if err != nil {
			return err
		}
		if err := do(ctx, w); err != nil {
			return err
		}
		return s.save(ctx, w, false)
	})
}

func (s *Service) save(ctx context.Context, w *domain.WorkOrder, isNew bool) error {
	if err := s.SaveJob(ctx, w.Job, isNew); err != nil {
		return err
	}
	return s.SaveLines(ctx, w.ID, w.Lines)
}

// partName is for refusals: the name of a part, whether or not it is still on the job.
func (s *Service) partName(ctx context.Context) func(id string) string {
	return func(id string) string {
		if p, err := s.Store.Part(ctx, id); err == nil && p != nil {
			return p.Name
		}
		return "Phụ tùng"
	}
}

// ---------- writing a job ----------

func or[T any](value *T, old T) T {
	if value == nil {
		return old
	}
	return *value
}

// WriteJob takes a vehicle in, or changes a job that is still open.
func (s *Service) WriteJob(ctx context.Context, id string, in JobInput) (string, error) {
	err := s.Tx(ctx, func(ctx context.Context) error {
		isNew := id == ""
		w := &domain.WorkOrder{Job: domain.Job{Status: domain.Received, Fuel: -1, TaxRate: s.Config.Get().DefaultTaxRate, Rev: 1, ReceivedAt: kernel.Now(), CreatedAt: kernel.Now()}, Precision: s.Config.Get().QuantityDecimals}
		if !isNew {
			var err error
			if w, err = s.load(ctx, id); err != nil {
				return err
			}
			if err := w.CanRevise(); err != nil {
				return err
			}
			if in.Rev != nil && in.Rev.Float() != float64(w.Rev) {
				return kernel.Refuse(kernel.KindConflict, "Phiếu vừa được người khác sửa. Tải lại rồi thử lại.")
			}
		}
		old := w.Job
		if err := s.settleVisitor(ctx, w, in); err != nil {
			return err
		}
		if err := s.settleWarehouse(ctx, w, in.WarehouseID, old.WarehouseID); err != nil {
			return err
		}
		if err := s.fillIn(ctx, w, in); err != nil {
			return err
		}
		if isNew {
			id = kernel.NewID()
			w.ID = id
			var err error
			if w.Number, err = s.NextNumber(ctx, JobNumber); err != nil {
				return err
			}
		} else {
			w.Touch()
		}
		if in.Lines != nil {
			lines, err := s.readLines(ctx, in.Lines, w.Lines)
			if err != nil {
				return err
			}
			if err := w.Replace(lines, s.partName(ctx)); err != nil {
				return err
			}
		}
		w.Reprice()
		agreed := slices.ContainsFunc(w.Lines, func(l domain.Line) bool { return l.State == domain.Approved })
		if in.Discount != nil && w.Discount > w.Parts+w.Labour && agreed && (isNew || w.Discount != old.Discount) {
			return kernel.Invalid("Giảm giá lớn hơn tiền phụ tùng và công.")
		}
		if in.Start {
			w.Begin(kernel.Now())
		}
		return s.save(ctx, w, isNew)
	})
	return id, err
}

// settleVisitor finds the vehicle and its owner, or writes down new ones.
func (s *Service) settleVisitor(ctx context.Context, w *domain.WorkOrder, in JobInput) (err error) {
	customerID, vehicleID := in.CustomerID, in.VehicleID
	if customerID == "" && in.NewCustomer != nil {
		if customerID, err = s.SaveCustomer(ctx, "", *in.NewCustomer); err != nil {
			return err
		}
	} else {
		customerID = cmp.Or(customerID, w.CustomerID)
	}
	if vehicleID == "" && in.NewVehicle != nil {
		fresh := *in.NewVehicle
		fresh.CustomerID = customerID
		if vehicleID, err = s.SaveVehicle(ctx, "", fresh); err != nil {
			return err
		}
	} else {
		vehicleID = cmp.Or(vehicleID, w.VehicleID)
	}
	vehicle, err := s.Store.Vehicle(ctx, vehicleID)
	if err != nil {
		return err
	}
	if vehicle == nil {
		return kernel.Invalid("Chọn xe.")
	}
	customer, err := s.Store.Customer(ctx, cmp.Or(customerID, vehicle.CustomerID))
	if err != nil {
		return err
	}
	if customer == nil {
		return kernel.Invalid("Chọn khách.")
	}
	if w.ID != "" && w.CustomerID != customer.ID {
		receipts, err := s.Receipts(ctx, ReceiptFilter{Job: w.ID})
		if err != nil {
			return err
		}
		if slices.ContainsFunc(receipts, func(r ReceiptRow) bool { return !r.Cancelled }) {
			return kernel.Invalid("Phiếu đã thu tiền, không đổi được khách.")
		}
	}
	other, err := s.JobInside(ctx, vehicle.ID, w.ID)
	if err != nil {
		return err
	}
	if other != nil {
		return kernel.Invalid("Xe %s đang có phiếu %s chưa xong.", vehicle.Plate, other.Number)
	}
	w.VehicleID, w.CustomerID = vehicle.ID, customer.ID
	return nil
}

func (s *Service) settleWarehouse(ctx context.Context, w *domain.WorkOrder, asked, old string) (err error) {
	if w.WarehouseID, err = s.warehouse(ctx, cmp.Or(asked, old)); err != nil {
		return err
	}
	if w.WarehouseID == "" {
		return kernel.Invalid("Chưa có kho phụ tùng.")
	}
	if old != "" && old != w.WarehouseID && len(w.Holding()) > 0 {
		return kernel.Invalid("Đã xuất phụ tùng, không đổi được kho.")
	}
	return nil
}

// fillIn reads the plain fields of the form.
func (s *Service) fillIn(ctx context.Context, w *domain.WorkOrder, in JobInput) (err error) {
	if in.ReceivedAt != nil {
		w.ReceivedAt = kernel.StampOr(*in.ReceivedAt)
	}
	if w.KM, err = whole(or(in.KM, kernel.N(float64(w.KM))), "Số km", maxKM); err != nil {
		return err
	}
	if err := s.checkKM(ctx, w, in.KMOK); err != nil {
		return err
	}
	cfg := s.Config.Get()
	rate, ok := or(in.TaxRate, kernel.N(w.TaxRate)).Within(0, 100)
	if !ok || !slices.Contains(cfg.TaxRates, rate) {
		return kernel.Invalid("Thuế suất không hợp lệ.")
	}
	w.TaxRate = rate
	var f kernel.Fields
	w.Discount = f.Money(or(in.Discount, kernel.N(float64(w.Discount))), "Giảm giá")
	for _, x := range []struct {
		into  *string
		typed *string
		label string
		max   int
	}{{&w.Complaint, in.Complaint, "Yêu cầu của khách", 1000}, {&w.Condition, in.Condition, "Tình trạng xe", 1000}, {&w.Diagnosis, in.Diagnosis, "Chẩn đoán", 1000},
		{&w.Adviser, in.Adviser, "Cố vấn", 60}, {&w.Technician, in.Technician, "Thợ", 60}, {&w.Bay, in.Bay, "Khoang", 60}, {&w.Note, in.Note, "Ghi chú", 1000}} {
		if x.typed != nil {
			*x.into = f.Text(*x.typed, x.label, x.max)
		}
	}
	if in.Fuel != nil {
		w.Fuel = int(min(8, max(-1, kernel.Round(in.Fuel.Float()))))
	}
	if in.PromisedAt != nil {
		w.PromisedAt = kernel.ReadStamp(*in.PromisedAt)
	}
	if in.PlannedAt != nil {
		w.PlannedAt = kernel.ReadStamp(*in.PlannedAt)
	}
	return f.Err
}

// checkKM catches a number that was typed wrong: an odometer does not run back.
func (s *Service) checkKM(ctx context.Context, w *domain.WorkOrder, sure bool) error {
	if w.KM == 0 || sure {
		return nil
	}
	visits, err := s.Visits(ctx, w.VehicleID)
	if err != nil {
		return err
	}
	for _, x := range slices.Backward(visits) {
		if x.JobID == w.ID || x.ReceivedAt >= w.ReceivedAt {
			continue
		}
		if x.KM > w.KM {
			before, err := s.Job(ctx, x.JobID)
			if err != nil {
				return err
			}
			return kernel.Invalid("Số km thấp hơn lần trước (%s km ở phiếu %s).", kernel.FormatVN(float64(x.KM)), before.Number)
		}
		break
	}
	return nil
}

func (s *Service) readLines(ctx context.Context, in []WorkInput, old []domain.Line) ([]domain.Line, error) {
	if len(in) > 300 {
		return nil, kernel.Invalid("Tối đa 300 dòng.")
	}
	was := map[string]domain.Line{}
	for _, l := range old {
		was[l.ID] = l
	}
	out, seen := []domain.Line{}, map[string]bool{}
	for i, x := range in {
		before, known := was[x.ID]
		delete(was, x.ID)
		l, err := s.readLine(ctx, x, before, known, fmt.Sprintf("Dòng %d", i+1))
		if err != nil {
			return nil, err
		}
		if l.Kind == domain.PartWork && l.State != domain.Declined {
			if seen[*l.ItemID] {
				return nil, kernel.Invalid("%s bị lặp, gộp thành một dòng.", l.Name)
			}
			seen[*l.ItemID] = true
		}
		l.Seq = i + 1
		out = append(out, *l)
	}
	return out, nil
}

// readLine reads one line of a job. was is the line as it is stored, if it is.
func (s *Service) readLine(ctx context.Context, x WorkInput, was domain.Line, known bool, at string) (*domain.Line, error) {
	l := &domain.Line{ID: kernel.NewID(), Kind: domain.LabourWork, State: domain.Proposed, Unit: "Lần", Warranty: x.Warranty}
	unit := ""
	if x.Kind == domain.PartWork {
		part, err := s.Store.Part(ctx, x.ItemID)
		if err != nil {
			return nil, err
		}
		if part == nil {
			return nil, kernel.Invalid("%s: phụ tùng không tồn tại.", at)
		}
		l.Kind, l.ItemID, l.Name, unit, l.WarrantyMonths, l.WarrantyKM = domain.PartWork, &part.ID, part.Name, part.Unit, part.WarrantyMonths, part.WarrantyKM
	} else {
		if x.ServiceID != "" {
			service, err := s.Store.Service(ctx, x.ServiceID)
			if err != nil {
				return nil, err
			}
			if service == nil {
				return nil, kernel.Invalid("%s: công việc không tồn tại.", at)
			}
			l.ServiceID, l.Name, unit, l.Hours, l.WarrantyMonths = &service.ID, service.Name, "Lần", service.Hours, service.WarrantyMonths
		}
		typed, err := kernel.Text(x.Name, at, 200)
		if err != nil {
			return nil, err
		}
		if l.Name = cmp.Or(typed, l.Name); l.Name == "" {
			return nil, kernel.Invalid("%s: nhập tên công việc.", at)
		}
	}
	if known && was.SameWork(*l) { // something else in its place was never offered to the customer
		l.ID, l.State, l.Hours, l.OutsideCost, l.Done, l.WarrantyMonths, l.WarrantyKM = was.ID, was.State, was.Hours, was.OutsideCost, was.Done, was.WarrantyMonths, was.WarrantyKM
	}
	if slices.Contains(domain.WorkStates, x.State) {
		l.State = x.State
	}
	var ok bool
	if l.DiscountPct, ok = x.DiscountPct.Within(0, 100); !ok {
		return nil, kernel.Invalid("%s: chiết khấu từ 0 đến 100%%.", l.Name)
	}
	var err error
	if x.Hours != nil {
		if l.Hours, err = hoursOf(*x.Hours, l.Name+": giờ công không hợp lệ."); err != nil {
			return nil, err
		}
	}
	if l.Qty, err = x.Qty.Quantity(l.Name, s.Config.Get().QuantityDecimals); err != nil {
		return nil, err
	}
	var f kernel.Fields
	l.Unit = cmp.Or(unit, f.Text(x.Unit, "unit", 30), l.Unit)
	l.UnitPrice = f.Money(x.UnitPrice, l.Name+": đơn giá")
	l.Technician = f.Text(x.Technician, "Thợ", 60)
	l.Note = f.Text(x.Note, "Ghi chú dòng", 300)
	if l.Kind == domain.PartWork {
		l.OutsideCost = 0
	} else if x.OutsideCost != nil {
		l.OutsideCost = f.Money(*x.OutsideCost, l.Name+": tiền gia công ngoài")
	}
	if f.Err != nil {
		return nil, f.Err
	}
	if _, err := kernel.Worth(l.Qty*float64(l.UnitPrice), l.Name); err != nil {
		return nil, err
	}
	l.Amount = domain.Worth(l.Qty, float64(l.UnitPrice), l.DiscountPct, l.Warranty)
	return l, nil
}

// ---------- the steps of a job ----------

func (s *Service) Start(ctx context.Context, id string, _ struct{}) error {
	return s.change(ctx, id, func(_ context.Context, w *domain.WorkOrder) error { return w.Start(kernel.Now()) })
}

func (s *Service) Answer(ctx context.Context, id string, in AnswerInput) error {
	return s.change(ctx, id, func(_ context.Context, w *domain.WorkOrder) error {
		return w.Answer(in.Accept, in.Decline, kernel.StampOr(in.OccurredAt))
	})
}

func wishes(lines []HandLine) []domain.Wish {
	if lines == nil {
		return nil
	}
	out := []domain.Wish{}
	for _, l := range lines {
		out = append(out, domain.Wish{ItemID: l.ItemID, Qty: l.Qty})
	}
	return out
}

// Issue hands parts to the mechanic with an issue document of the warehouse, for all or part of the agreed work.
func (s *Service) Issue(ctx context.Context, id string, in HandInput) error {
	return s.change(ctx, id, func(ctx context.Context, w *domain.WorkOrder) error {
		parts, err := w.Issue(wishes(in.Lines))
		if err != nil {
			return err
		}
		vehicle, err := s.Store.Vehicle(ctx, w.VehicleID)
		if err != nil {
			return err
		}
		note, err := kernel.Text(in.Note, "note", 300)
		if err != nil {
			return err
		}
		if note == "" {
			if note = vehicle.Plate; w.Technician != "" {
				note += ", giao thợ " + w.Technician
			}
		}
		d := stock.DocumentInput{Type: inventory.Issue, WarehouseID: w.WarehouseID, Reason: s.Config.Get().RepairIssueReason, Ref: w.Number, Note: note, OccurredAt: in.OccurredAt, Complete: true}
		for _, p := range parts {
			d.Lines = append(d.Lines, stock.LineInput{ItemID: p.ItemID, Qty: kernel.N(p.Qty)})
		}
		documentID, err := s.Stock.SaveDocument(ctx, "", d)
		if err != nil {
			return err
		}
		w.Begin(kernel.StampOr(in.OccurredAt))
		w.Touch()
		return s.LinkIssue(ctx, documentID, id)
	})
}

// GiveBack puts parts that were not used on the shelf again.
func (s *Service) GiveBack(ctx context.Context, id string, in HandInput) error {
	return s.change(ctx, id, func(ctx context.Context, w *domain.WorkOrder) error {
		return s.giveBack(ctx, w, wishes(in.Lines), in.Note, in.OccurredAt)
	})
}

func (s *Service) giveBack(ctx context.Context, w *domain.WorkOrder, wanted []domain.Wish, note, occurredAt string) error {
	parts, err := w.GiveBack(wanted, s.partName(ctx))
	if err != nil {
		return err
	}
	r := Return{ID: kernel.NewID(), JobID: w.ID, WarehouseID: w.WarehouseID, OccurredAt: kernel.StampOr(occurredAt), Lines: parts}
	if r.Note, err = kernel.Text(note, "note", 300); err != nil {
		return err
	}
	if r.Number, err = s.NextNumber(ctx, ReturnNumber); err != nil {
		return err
	}
	goods := stock.TakeBack{WarehouseID: r.WarehouseID, OccurredAt: r.OccurredAt}
	for _, p := range parts {
		goods.Lines = append(goods.Lines, stock.TakeBackLine{ItemID: p.ItemID, Qty: p.Qty, UnitCost: p.UnitCost})
	}
	if r.LedgerIDs, err = s.Stock.TakeBack(ctx, goods); err != nil {
		return err
	}
	w.Touch()
	return s.SaveReturn(ctx, r)
}

func (s *Service) Finish(ctx context.Context, id string, in WhenInput) error {
	return s.change(ctx, id, func(_ context.Context, w *domain.WorkOrder) error { return w.Finish(kernel.StampOr(in.OccurredAt)) })
}

// Deliver writes down what the customer pays, lets the vehicle go and notes when it should come back.
func (s *Service) Deliver(ctx context.Context, id string, in DeliverInput) error {
	return s.change(ctx, id, func(ctx context.Context, w *domain.WorkOrder) error {
		at := kernel.StampOr(in.OccurredAt)
		if w.Status == domain.Working {
			if err := w.Finish(at); err != nil {
				return err
			}
		}
		if err := w.CanDeliver(); err != nil {
			return err
		}
		for _, p := range in.Pay {
			if amount, err := p.Amount.Money("Số tiền khách trả"); err != nil {
				return err
			} else if amount > 0 {
				if _, err := s.take(ctx, w, ReceiptInput{Kind: domain.Collect, Amount: p.Amount, Method: p.Method, Note: p.Note, OccurredAt: at}); err != nil {
					return err
				}
			}
		}
		if err := w.Deliver(at); err != nil {
			return err
		}
		if in.NextDate == nil && in.NextKM == nil {
			return nil
		}
		vehicle, err := s.Store.Vehicle(ctx, w.VehicleID)
		if err != nil {
			return err
		}
		if vehicle.NextKM, err = whole(or(in.NextKM, kernel.Num{}), "Km bảo dưỡng tới", maxKM); err != nil {
			return err
		}
		vehicle.NextDate, vehicle.RemindOn, vehicle.RemindNote, vehicle.RemindedAt = kernel.DayOr(or(in.NextDate, "")), "", "", nil
		return s.Store.SaveVehicle(ctx, *vehicle, false)
	})
}

// Cancel closes a job without a delivery. What the mechanics hold goes back on the shelf.
func (s *Service) Cancel(ctx context.Context, id string, in ReasonInput) error {
	return s.change(ctx, id, func(ctx context.Context, w *domain.WorkOrder) error {
		reason, err := kernel.Text(in.Reason, "reason", 300)
		if err != nil {
			return err
		}
		if err := w.CanCancel(); err != nil {
			return err
		}
		if held := w.Holding(); len(held) > 0 {
			if err := s.giveBack(ctx, w, held, "Hủy phiếu "+w.Number, ""); err != nil {
				return err
			}
		}
		w.Cancel(reason, kernel.Now())
		return nil
	})
}

func (s *Service) Rework(ctx context.Context, id string, _ struct{}) error {
	return s.change(ctx, id, func(_ context.Context, w *domain.WorkOrder) error { return w.Rework() })
}

func (s *Service) Reopen(ctx context.Context, id string, _ struct{}) error {
	return s.change(ctx, id, func(ctx context.Context, w *domain.WorkOrder) error {
		other, err := s.JobInside(ctx, w.VehicleID, id)
		if err != nil {
			return err
		}
		number := ""
		if other != nil {
			number = other.Number
		}
		return w.Reopen(number)
	})
}

// Assign says who does the work, where and when.
func (s *Service) Assign(ctx context.Context, id string, in AssignInput) error {
	return s.change(ctx, id, func(_ context.Context, w *domain.WorkOrder) error {
		if !w.Status.Inside() {
			return kernel.Invalid("Phiếu đã đóng.")
		}
		var f kernel.Fields
		w.Technician = f.Text(or(in.Technician, w.Technician), "technician", 60)
		w.Bay = f.Text(or(in.Bay, w.Bay), "bay", 60)
		if in.PromisedAt != nil {
			w.PromisedAt = kernel.ReadStamp(*in.PromisedAt)
		}
		if in.PlannedAt != nil {
			w.PlannedAt = kernel.ReadStamp(*in.PlannedAt)
		}
		w.Touch()
		return f.Err
	})
}

func (s *Service) Tick(ctx context.Context, id string, in TickInput) error {
	return s.change(ctx, id, func(_ context.Context, w *domain.WorkOrder) error {
		if !w.Status.Inside() {
			return kernel.Invalid("Phiếu đã đóng.")
		}
		return w.Tick(in.Line, in.Done)
	})
}

// IssueCancelled hears from the warehouse that an issue was cancelled there. It is refused when the job is past that.
func (s *Service) IssueCancelled(ctx context.Context, e inventory.DocumentCancelled) error {
	link, err := s.JobOfIssue(ctx, e.Document.ID)
	if link == nil || err != nil {
		return err
	}
	if link.Status != domain.Received && link.Status != domain.Working {
		return kernel.Invalid("Phiếu sửa %s đã xong, chuyển về Đang sửa trước khi hủy phiếu xuất.", link.Number)
	}
	return s.change(ctx, link.ID, func(_ context.Context, w *domain.WorkOrder) error {
		if slices.ContainsFunc(w.Handed, func(h domain.Handed) bool { return h.Qty < 0 }) {
			return kernel.Invalid("Một phần phụ tùng của phiếu này đã trả lại kho, không hủy được.")
		}
		w.Touch()
		return nil
	})
}

// UnderPriced reports whether a job asks for less than the list price minus the discount someone may give, or gives work
// away under warranty. What the job already said was settled before, so as much of the
// same work may stay at that price; more of it is looked at again.
func (s *Service) UnderPriced(ctx context.Context, id string, in JobInput, maxDiscount float64) (bool, error) {
	old := &domain.WorkOrder{}
	if id != "" {
		var err error
		if old, err = s.load(ctx, id); err != nil {
			if e := kernel.AsError(err); e != nil && e.Kind == kernel.KindNotFound {
				return false, nil // the use case says so itself
			}
			return false, err
		}
	}
	lines := in.Lines
	if lines == nil {
		for _, l := range old.Lines {
			lines = append(lines, WorkInput{ID: l.ID, Kind: l.Kind, ItemID: or(l.ItemID, ""), ServiceID: or(l.ServiceID, ""), Qty: kernel.N(l.Qty), UnitPrice: kernel.N(float64(l.UnitPrice)), DiscountPct: kernel.N(l.DiscountPct), Warranty: l.Warranty, State: l.State})
		}
	}
	allowed := 1 - maxDiscount/100
	var asked, lowest, settled, kept, before float64
	agreed := make([]float64, len(old.Lines)) // how much of each line is still at the settled price
	for i, l := range old.Lines {
		if agreed[i] = l.Qty; l.State != domain.Declined {
			before += float64(l.Amount)
		}
	}
	for _, l := range lines {
		if l.State == domain.Declined {
			continue
		}
		// Nobody looked at the price of work that was turned down, nor of something else in the same line.
		i := slices.IndexFunc(old.Lines, func(x domain.Line) bool {
			return x.ID == l.ID && x.State != domain.Declined && x.SameWork(domain.Line{Kind: l.Kind, ItemID: &l.ItemID, ServiceID: &l.ServiceID})
		})
		qty, same := l.Qty.Float(), 0.0
		if i >= 0 {
			same = min(qty, agreed[i])
			agreed[i] -= same
		}
		if l.Warranty {
			if i >= 0 && old.Lines[i].Warranty && same == qty {
				continue
			}
			return true, nil
		}
		list, found, err := s.listPrice(ctx, l)
		if err != nil {
			return false, err
		}
		value := float64(domain.Worth(qty, l.UnitPrice.Float(), l.DiscountPct.Float(), false))
		asked += value
		full := value // work without a list price costs what is asked
		if found {
			full = list * qty
		}
		lowest += full * allowed
		if i < 0 || old.Lines[i].Warranty {
			settled += full * allowed
			continue
		}
		was := old.Lines[i]
		if found {
			full = float64(was.UnitPrice) * (1 - was.DiscountPct/100) * same
			settled += list * allowed * (qty - same)
		}
		settled += full
		kept += min(full, float64(was.Amount))
	}
	discount := float64(old.Discount)
	if in.Discount != nil {
		discount = in.Discount.Float()
	}
	if before > 0 { // the discount on the whole job stays with the work it was given for
		settled -= float64(old.Discount) * min(1, kept/before)
	}
	return asked-discount < min(lowest, settled)-1-float64(len(lines)), nil // rounding may take a đồng off each line
}

func (s *Service) listPrice(ctx context.Context, l WorkInput) (price float64, found bool, err error) {
	if l.Kind == domain.PartWork {
		part, err := s.Store.Part(ctx, l.ItemID)
		if part == nil {
			return 0, false, err
		}
		return float64(part.Price), true, err
	}
	service, err := s.Store.Service(ctx, l.ServiceID)
	if service == nil {
		return 0, false, err
	}
	return float64(service.Price), true, err
}

// LeavesDebt reports whether a job is not paid in full.
func (s *Service) LeavesDebt(ctx context.Context, id string) (bool, error) {
	w, err := s.load(ctx, id)
	if err != nil {
		return false, err
	}
	return w.Total > w.Paid, nil
}
