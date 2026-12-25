package domain

import (
	"slices"

	"flintsoftware.vn/flint-gara/internal/kernel"
)

type JobStatus string

const (
	Received  JobStatus = "received"
	Working   JobStatus = "working"
	Ready     JobStatus = "ready"
	Delivered JobStatus = "delivered"
	Cancelled JobStatus = "cancelled"
)

var JobStatuses = []JobStatus{Received, Working, Ready, Delivered, Cancelled}

// Inside reports whether the vehicle is still in the garage.
func (s JobStatus) Inside() bool { return s == Received || s == Working || s == Ready }

// JobStage is where a job stands today: its status, or what it is waiting for.
type JobStage string

var JobStages = []JobStage{"received", "quote", "parts", "working", "ready", "delivered", "cancelled"}

func (s JobStatus) Stage(unanswered, short int) JobStage {
	switch {
	case s == Received && unanswered > 0:
		return "quote"
	case s == Working && short > 0:
		return "parts"
	}
	return JobStage(s)
}

type WorkKind string

const (
	PartWork   WorkKind = "part"
	LabourWork WorkKind = "service"
)

var WorkKinds = []WorkKind{PartWork, LabourWork}

// WorkState is what the owner of the vehicle says to a line of the quote.
type WorkState string

const (
	Proposed WorkState = "proposed"
	Approved WorkState = "approved"
	Declined WorkState = "declined"
)

var WorkStates = []WorkState{Proposed, Approved, Declined}

// Job is one visit of a vehicle, from the moment it comes in until it leaves (phiếu sửa chữa).
type Job struct {
	ID          string    `json:"id"`
	Number      string    `json:"number"`
	Status      JobStatus `json:"status"`
	VehicleID   string    `json:"vehicle_id"`
	CustomerID  string    `json:"customer_id"`
	WarehouseID string    `json:"warehouse_id"`
	KM          int64     `json:"km"`
	Fuel        int       `json:"fuel"` // eighths of a tank, -1 when nobody looked
	Complaint   string    `json:"complaint"`
	Condition   string    `json:"condition"`
	Diagnosis   string    `json:"diagnosis"`
	Adviser     string    `json:"adviser"`
	Technician  string    `json:"technician"`
	Bay         string    `json:"bay"`
	Note        string    `json:"note"`
	ReceivedAt  string    `json:"received_at"`
	PromisedAt  string    `json:"promised_at"`
	PlannedAt   string    `json:"planned_at"` // when the work should start, if somebody chose an hour
	StartedAt   *string   `json:"started_at"`
	ReadyAt     *string   `json:"ready_at"`
	DeliveredAt *string   `json:"delivered_at"`
	CancelledAt *string   `json:"cancelled_at"`
	Reason      string    `json:"reason"`
	Parts       int64     `json:"parts"`
	Labour      int64     `json:"labour"`
	Discount    int64     `json:"discount"`
	TaxRate     float64   `json:"tax_rate"`
	Tax         int64     `json:"tax"`
	Total       int64     `json:"total"`
	Rev         int64     `json:"rev"`
	CreatedAt   string    `json:"created_at"`
}

// Line is one part or one piece of labour on a job.
type Line struct {
	ID             string    `json:"id"`
	JobID          string    `json:"job_id"`
	Seq            int       `json:"seq"`
	Kind           WorkKind  `json:"kind"`
	ItemID         *string   `json:"item_id"`
	ServiceID      *string   `json:"service_id"`
	Name           string    `json:"name"`
	Unit           string    `json:"unit"`
	Qty            float64   `json:"qty"`
	UnitPrice      int64     `json:"unit_price"`
	DiscountPct    float64   `json:"discount_pct"`
	Warranty       bool      `json:"warranty"` // done for free
	Amount         int64     `json:"amount"`
	State          WorkState `json:"state"`
	Technician     string    `json:"technician"`
	Hours          float64   `json:"hours"`
	OutsideCost    int64     `json:"outside_cost"` // paid to another workshop
	Done           bool      `json:"done"`
	Note           string    `json:"note"`
	WarrantyMonths int       `json:"warranty_months"`
	WarrantyKM     int64     `json:"warranty_km"`
}

// Worth is what a line costs the customer.
func Worth(qty, price, discountPct float64, warranty bool) int64 {
	if warranty {
		return 0
	}
	return kernel.Round(qty * price * (1 - discountPct/100))
}

func (l Line) agreed(kind WorkKind) bool { return l.State == Approved && l.Kind == kind }

// SameWork tells whether two lines are about the same part or the same piece of labour. An empty id is none.
func (l Line) SameWork(o Line) bool {
	of := func(id *string) string {
		if id == nil {
			return ""
		}
		return *id
	}
	return (l.Kind == PartWork) == (o.Kind == PartWork) && of(l.ItemID) == of(o.ItemID) && of(l.ServiceID) == of(o.ServiceID)
}

// SameTerms compares what the customer agreed to.
func (l Line) SameTerms(o Line) bool {
	same := func(a, b *string) bool { return a == b || a != nil && b != nil && *a == *b }
	return same(l.ItemID, o.ItemID) && same(l.ServiceID, o.ServiceID) && l.Name == o.Name && l.Qty == o.Qty && l.UnitPrice == o.UnitPrice &&
		l.DiscountPct == o.DiscountPct && l.Warranty == o.Warranty && l.State == o.State
}

// Handed is how much of a part the mechanics hold for a job, and what it cost: handed out less given back.
type Handed struct {
	ItemID string
	Qty    float64
	Cost   float64
}

// WorkOrder is a job with everything its rules look at. All changes to a job go through it.
type WorkOrder struct {
	Job
	Lines     []Line
	Handed    []Handed // in the order the parts were first handed out
	Paid      int64
	Precision kernel.Precision
}

func (w *WorkOrder) Touch() { w.Rev++ }

func (w *WorkOrder) HandedOf(itemID string) Handed {
	for _, h := range w.Handed {
		if h.ItemID == itemID {
			return h
		}
	}
	return Handed{ItemID: itemID}
}

// Reprice adds up the lines that the customer agreed to.
func (w *WorkOrder) Reprice() {
	w.Parts, w.Labour = 0, 0
	for _, l := range w.Lines {
		if l.agreed(PartWork) {
			w.Parts += l.Amount
		}
		if l.agreed(LabourWork) {
			w.Labour += l.Amount
		}
	}
	net := w.Parts + w.Labour - min(w.Discount, w.Parts+w.Labour)
	w.Tax = kernel.Round(float64(net) * w.TaxRate / 100)
	w.Total = net + w.Tax
}

func (w *WorkOrder) CanRevise() error {
	switch w.Status {
	case Delivered:
		return kernel.Invalid("Xe đã giao, mở lại phiếu trước khi sửa.")
	case Cancelled:
		return kernel.Invalid("Phiếu đã hủy.")
	}
	return nil
}

// Replace changes the lines. Work on a vehicle that is finished stays as it is, and so do parts the mechanics hold.
func (w *WorkOrder) Replace(lines []Line, nameOf func(itemID string) string) error {
	if w.Status == Ready && !slices.EqualFunc(lines, w.Lines, Line.SameTerms) {
		return kernel.Invalid("Xe đã sửa xong. Chuyển về Đang sửa trước khi đổi hạng mục.")
	}
	for _, h := range w.Handed {
		if h.Qty <= 0 {
			continue
		}
		i := slices.IndexFunc(lines, func(l Line) bool { return l.ItemID != nil && *l.ItemID == h.ItemID && l.State == Approved })
		if i < 0 {
			return kernel.Invalid("%s đã xuất %s, trả lại kho trước khi bỏ khỏi phiếu.", nameOf(h.ItemID), kernel.FormatNumber(h.Qty))
		}
		if lines[i].Qty < h.Qty {
			return kernel.Invalid("%s đã xuất %s, trả lại kho trước khi giảm số lượng.", lines[i].Name, kernel.FormatNumber(h.Qty))
		}
	}
	w.Lines = lines
	return nil
}

// Begin starts the work. A plan for later stays: agreed today for tomorrow.
func (w *WorkOrder) Begin(at string) {
	if w.Status != Received {
		return
	}
	w.Status, w.StartedAt = Working, &at
	if w.PlannedAt <= at {
		w.PlannedAt = ""
	}
	w.Rev++
}

func (w *WorkOrder) Start(at string) error {
	if w.Status != Received {
		return kernel.Invalid("Xe đã vào sửa.")
	}
	w.Begin(at)
	return nil
}

// Answer is what the owner says to the quote. Work that was turned down is offered again at the next visit.
func (w *WorkOrder) Answer(accept, decline []string, at string) error {
	if w.Status != Received && w.Status != Working {
		return kernel.Invalid("Phiếu không còn chờ duyệt.")
	}
	yes, no := 0, 0
	for i := range w.Lines {
		l := &w.Lines[i]
		if l.State != Proposed {
			continue
		}
		if slices.Contains(accept, l.ID) {
			l.State, yes = Approved, yes+1
		} else if slices.Contains(decline, l.ID) {
			l.State, no = Declined, no+1
		}
	}
	if yes+no == 0 {
		return kernel.Invalid("Chọn hạng mục khách đồng ý hoặc từ chối.")
	}
	w.Reprice()
	w.Rev++
	if yes > 0 {
		w.Begin(at)
	}
	return nil
}

// Amount is a quantity of one part.
type Amount struct {
	ItemID string
	Qty    float64
}

// left is what still has to be handed out for a line.
func (w *WorkOrder) left(l Line) float64 {
	return w.Precision.Round(l.Qty - w.HandedOf(*l.ItemID).Qty)
}

// Issue works out what to hand to the mechanic. Without a wish it is everything that is still needed.
func (w *WorkOrder) Issue(wanted []Wish) ([]Amount, error) {
	if w.Status != Received && w.Status != Working {
		return nil, kernel.Invalid("Chỉ xuất phụ tùng cho xe đang sửa.")
	}
	out := []Amount{}
	if wanted == nil {
		for _, l := range w.Lines {
			if l.agreed(PartWork) {
				if n := w.left(l); n > 0 {
					out = append(out, Amount{*l.ItemID, n})
				}
			}
		}
	}
	for _, x := range wanted {
		if x.Qty.Filled() && x.Qty.Float() == 0 {
			continue
		}
		i := slices.IndexFunc(w.Lines, func(l Line) bool { return l.agreed(PartWork) && *l.ItemID == x.ItemID })
		if i < 0 {
			return nil, kernel.Invalid("Phụ tùng chưa có trong hạng mục khách đã duyệt.")
		}
		l := w.Lines[i]
		if slices.ContainsFunc(out, func(a Amount) bool { return a.ItemID == x.ItemID }) {
			return nil, kernel.Invalid("%s bị lặp.", l.Name)
		}
		n, err := x.Qty.Quantity(l.Name, w.Precision)
		if err != nil {
			return nil, err
		}
		if left := w.left(l); n > left {
			return nil, kernel.Invalid("%s: phiếu chỉ còn cần %s.", l.Name, kernel.FormatNumber(left))
		}
		out = append(out, Amount{x.ItemID, n})
	}
	if len(out) == 0 {
		return nil, kernel.Invalid("Không còn phụ tùng cần xuất.")
	}
	return out, nil
}

// Wish is a quantity that somebody typed. Zero means "not this one".
type Wish struct {
	ItemID string
	Qty    kernel.Num
}

// Returned is a part that goes back on the shelf at the cost it left with.
type Returned struct {
	Amount
	UnitCost int64
}

func (w *WorkOrder) GiveBack(wanted []Wish, nameOf func(itemID string) string) ([]Returned, error) {
	if !w.Status.Inside() {
		return nil, kernel.Invalid("Phiếu đã đóng.")
	}
	out := []Returned{}
	for _, x := range wanted {
		if x.Qty.Filled() && x.Qty.Float() == 0 {
			continue
		}
		i := slices.IndexFunc(w.Handed, func(h Handed) bool { return h.ItemID == x.ItemID })
		if i < 0 {
			return nil, kernel.Invalid("Phụ tùng chưa xuất cho phiếu này.")
		}
		h, name := w.Handed[i], nameOf(x.ItemID)
		if slices.ContainsFunc(out, func(r Returned) bool { return r.ItemID == x.ItemID }) {
			return nil, kernel.Invalid("%s bị lặp.", name)
		}
		n, err := x.Qty.Quantity(name, w.Precision)
		if err != nil {
			return nil, err
		}
		if n > h.Qty {
			return nil, kernel.Invalid("%s: thợ chỉ đang giữ %s.", name, kernel.FormatNumber(h.Qty))
		}
		out = append(out, Returned{Amount{x.ItemID, n}, kernel.Round(h.Cost / h.Qty)})
	}
	if len(out) == 0 {
		return nil, kernel.Invalid("Chọn phụ tùng trả lại kho.")
	}
	return out, nil
}

// Holding is everything the mechanics still hold.
func (w *WorkOrder) Holding() []Wish {
	out := []Wish{}
	for _, h := range w.Handed {
		if h.Qty > 0 {
			out = append(out, Wish{h.ItemID, kernel.N(h.Qty)})
		}
	}
	return out
}

// settled: before a job is finished nothing waits for an answer and every agreed part has left the shelf.
func (w *WorkOrder) settled() error {
	waiting := 0
	for _, l := range w.Lines {
		if l.State == Proposed {
			waiting++
		}
	}
	if waiting > 0 {
		return kernel.Invalid("Còn %d hạng mục chờ khách duyệt.", waiting)
	}
	for _, l := range w.Lines {
		if l.agreed(PartWork) && w.left(l) > 0 {
			return kernel.Invalid("%s chưa xuất kho đủ.", l.Name)
		}
	}
	return nil
}

func (w *WorkOrder) Finish(at string) error {
	if w.Status != Working {
		return kernel.Invalid("Chỉ xe đang sửa mới chuyển sang chờ giao.")
	}
	if err := w.settled(); err != nil {
		return err
	}
	if !slices.ContainsFunc(w.Lines, func(l Line) bool { return l.State == Approved }) {
		return kernel.Invalid("Phiếu chưa có hạng mục nào được duyệt.")
	}
	for i := range w.Lines {
		if w.Lines[i].State == Approved {
			w.Lines[i].Done = true
		}
	}
	w.Status, w.ReadyAt = Ready, &at
	w.Rev++
	return nil
}

func (w *WorkOrder) CanDeliver() error {
	if w.Status != Ready {
		return kernel.Invalid("Xe chưa sửa xong.")
	}
	return w.settled()
}

// Deliver lets the vehicle go, after the payments have been written down.
func (w *WorkOrder) Deliver(at string) error {
	if w.Paid > w.Total {
		return kernel.Invalid("Khách đã đặt cọc nhiều hơn tổng tiền, hoàn lại %s trước khi giao xe.", kernel.FormatVN(float64(w.Paid-w.Total)))
	}
	w.Status, w.DeliveredAt = Delivered, &at
	w.Rev++
	return nil
}

func (w *WorkOrder) CanCancel() error {
	switch {
	case w.Status == Cancelled:
		return kernel.Invalid("Phiếu đã hủy.")
	case w.Status == Delivered:
		return kernel.Invalid("Xe đã giao, mở lại phiếu trước khi hủy.")
	case w.Paid > 0:
		return kernel.Invalid("Phiếu đang giữ %s tiền cọc, hoàn lại khách trước khi hủy.", kernel.FormatVN(float64(w.Paid)))
	}
	return nil
}
func (w *WorkOrder) Cancel(reason, at string) {
	w.Status, w.CancelledAt, w.Reason = Cancelled, &at, reason
	w.Rev++
}

func (w *WorkOrder) Rework() error {
	if w.Status != Ready {
		return kernel.Invalid("Xe không ở trạng thái chờ giao.")
	}
	w.Status, w.ReadyAt = Working, nil
	w.Rev++
	return nil
}

// Reopen takes back a delivery. other is the number of the job that the vehicle is in the garage for now, if any.
func (w *WorkOrder) Reopen(other string) error {
	if w.Status != Delivered {
		return kernel.Invalid("Chỉ mở lại phiếu đã giao.")
	}
	if other != "" {
		return kernel.Invalid("Xe đang có phiếu %s chưa xong.", other)
	}
	w.Status, w.DeliveredAt = Ready, nil
	w.Rev++
	return nil
}

// Tick marks a line as done or not done.
func (w *WorkOrder) Tick(lineID string, done bool) error {
	i := slices.IndexFunc(w.Lines, func(l Line) bool { return l.ID == lineID && l.State == Approved })
	if i < 0 {
		return kernel.Invalid("Hạng mục chưa được duyệt.")
	}
	w.Lines[i].Done = done
	return nil
}

// Cost is what the parts and the work of others cost the garage.
func (w *WorkOrder) Cost() int64 {
	sum := 0.0
	for _, h := range w.Handed {
		sum += h.Cost
	}
	for _, l := range w.Lines {
		if l.State == Approved {
			sum += float64(l.OutsideCost)
		}
	}
	return kernel.Round(sum)
}
