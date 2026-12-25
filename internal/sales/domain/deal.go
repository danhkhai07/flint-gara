package domain

import (
	"slices"

	"flintsoftware.vn/flint-gara/internal/kernel"
)

type Kind string

const (
	Quote Kind = "quote"
	Order Kind = "order"
)

type Status string

const (
	Draft     Status = "draft"
	Sent      Status = "sent"
	Accepted  Status = "accepted"
	Rejected  Status = "rejected"
	Confirmed Status = "confirmed"
	Cancelled Status = "cancelled"
)

// Doc is a quote or an order: goods at a price for one customer. How much of an order has been delivered and paid
// is never kept here, see Standing.
type Doc struct {
	ID          string  `json:"id"`
	Kind        Kind    `json:"kind"`
	Number      string  `json:"number"`
	Status      Status  `json:"status"`
	CustomerID  string  `json:"customer_id"`
	WarehouseID *string `json:"warehouse_id"`
	QuoteID     *string `json:"quote_id"`
	Salesperson string  `json:"salesperson"`
	Channel     string  `json:"channel"`
	Address     string  `json:"address"`
	Note        string  `json:"note"`
	OccurredAt  string  `json:"occurred_at"`
	ValidUntil  string  `json:"valid_until"`
	ExpectedAt  string  `json:"expected_at"`
	TermDays    int     `json:"term_days"`
	Subtotal    int64   `json:"subtotal"`
	Discount    int64   `json:"discount"`
	TaxRate     float64 `json:"tax_rate"`
	Tax         int64   `json:"tax"`
	Fee         int64   `json:"fee"`
	Total       int64   `json:"total"`
	Reason      string  `json:"reason"`
	CreatedAt   string  `json:"created_at"`
	ClosedAt    *string `json:"closed_at"`
	Picking     string  `json:"picking"`
	BookID      string  `json:"book_id"`
	Rev         int     `json:"rev"` // goes up with every change, so that two people cannot overwrite each other
	Lines       []Line  `json:"-"`
}
type Line struct {
	ItemID      string  `json:"item_id"`
	Qty         float64 `json:"qty"`
	UnitPrice   int64   `json:"unit_price"`
	DiscountPct float64 `json:"discount_pct"`
	Amount      int64   `json:"amount"`
	Note        string  `json:"note"`
}

// LineTerms is a line as it was typed. Code is empty when the goods do not exist.
type LineTerms struct {
	ItemID, Code             string
	Qty, UnitPrice, Discount kernel.Num
	Note                     string
}

const maxLines = 500

// Price fills in the lines and works out the amounts. The discount and tax are on the whole document.
func (d *Doc) Price(terms []LineTerms, discount, taxRate, fee kernel.Num, rates []float64, feeLabel string, p kernel.Precision) error {
	if len(terms) == 0 {
		return kernel.Invalid("Thêm ít nhất một dòng hàng.")
	}
	if len(terms) > maxLines {
		return kernel.Invalid("Tối đa %d dòng.", maxLines)
	}
	seen := map[string]bool{}
	d.Lines, d.Subtotal = nil, 0
	for i, t := range terms {
		if t.Code == "" {
			return kernel.Invalid("Dòng %d: hàng không tồn tại.", i+1)
		}
		if seen[t.ItemID] {
			return kernel.Invalid("%s bị lặp, gộp thành một dòng.", t.Code)
		}
		seen[t.ItemID] = true
		qty, err := t.Qty.Quantity(t.Code, p)
		if err != nil {
			return err
		}
		price, err := t.UnitPrice.Money(t.Code + " đơn giá")
		if err != nil {
			return err
		}
		pct, ok := t.Discount.Within(0, 100)
		if !ok {
			return kernel.Invalid("%s: chiết khấu từ 0 đến 100%%.", t.Code)
		}
		note, err := kernel.Text(t.Note, "Ghi chú dòng", 300)
		if err != nil {
			return err
		}
		amount, err := kernel.Worth(qty*float64(price)*(1-pct/100), t.Code)
		if err != nil {
			return err
		}
		line := Line{t.ItemID, qty, price, pct, amount, note}
		d.Lines, d.Subtotal = append(d.Lines, line), d.Subtotal+line.Amount
	}
	var err error
	if d.Discount, err = discount.Money("Giảm giá"); err != nil {
		return err
	}
	if d.Discount > d.Subtotal {
		return kernel.Invalid("Giảm giá lớn hơn tiền hàng.")
	}
	rate, ok := taxRate.Within(0, 100)
	if !ok || !slices.Contains(rates, rate) {
		return kernel.Invalid("Thuế suất không hợp lệ.")
	}
	d.TaxRate, d.Tax = rate, kernel.Round(float64(d.Subtotal-d.Discount)*rate/100)
	if d.Fee, err = fee.Money(feeLabel); err != nil {
		return err
	}
	d.Total = d.Subtotal - d.Discount + d.Tax + d.Fee
	return nil
}

// CanEdit refuses changes to what has been agreed on, and changes by someone who has not seen the newest version.
func (d *Doc) CanEdit(rev kernel.Num) error {
	if d.Status != Draft && !(d.Kind == Quote && d.Status == Sent) {
		if d.Kind == Quote {
			return kernel.Invalid("Báo giá đã chốt, không sửa được.")
		}
		return kernel.Invalid("Chỉ sửa được đơn nháp.")
	}
	if rev.Filled() && int(rev.Float()) != d.Rev {
		return Stale()
	}
	return nil
}

func Stale() error {
	return kernel.Refuse(kernel.KindConflict, "Đơn vừa được người khác sửa. Tải lại rồi thử lại.")
}

func (d *Doc) move(to Status, reason, now string) {
	d.Status, d.Reason, d.ClosedAt = to, reason, nil
	if to == Cancelled || to == Rejected || to == Accepted {
		d.ClosedAt = &now
	}
	d.Rev++
}

func (d *Doc) Confirm(now string) error {
	if d.Status != Draft {
		return kernel.Invalid("Đơn đã được xử lý.")
	}
	d.move(Confirmed, "", now)
	return nil
}

// Reopen turns a confirmed order back into a draft, as long as nothing has left the warehouse.
func (d *Doc) Reopen(issued bool, now string) error {
	if d.Status != Confirmed {
		return kernel.Invalid("Chỉ mở lại được đơn đã xác nhận.")
	}
	if issued {
		return kernel.Invalid("Đơn đã xuất kho, hãy hủy phiếu xuất trước.")
	}
	d.move(Draft, "", now)
	d.Picking = ""
	return nil
}
func (d *Doc) Cancel(reason, now string) error {
	if d.Status == Cancelled {
		return kernel.Invalid("Đơn đã hủy.")
	}
	d.move(Cancelled, reason, now)
	return nil
}
func (d *Doc) Send(now string) error {
	if d.Status != Draft {
		return kernel.Invalid("Báo giá đã được gửi.")
	}
	d.move(Sent, "", now)
	return nil
}
func (d *Doc) Reject(reason, now string) error {
	if d.Status != Draft && d.Status != Sent {
		return kernel.Invalid("Báo giá đã đóng.")
	}
	d.move(Rejected, reason, now)
	return nil
}
func (d *Doc) Accept(now string) error {
	if d.Status != Draft && d.Status != Sent && d.Status != Accepted {
		return kernel.Invalid("Báo giá đã đóng.")
	}
	d.move(Accepted, "", now)
	return nil
}

// Agree closes a quote as sold where no order follows from it.
func (d *Doc) Agree(now string) error {
	if d.Status == Accepted {
		return kernel.Invalid("Khách đã đồng ý báo giá này.")
	}
	return d.Accept(now)
}

// Resend opens a quote again after the order made from it was deleted. It also marks a quote as sent right after saving.
func (d *Doc) Resend(now string) { d.move(Sent, "", now) }

func (d *Doc) Pick(state string) error {
	if d.Status != Confirmed {
		return kernel.Invalid("Chỉ nhặt hàng cho đơn đã xác nhận.")
	}
	if state != "picking" && state != "picked" {
		state = ""
	}
	d.Picking = state
	return nil
}

// Stage of a quote is its status, except that one the customer did not answer in time has expired.
func (d *Doc) Stage(today string) Stage {
	if (d.Status == Draft || d.Status == Sent) && d.ValidUntil != "" && d.ValidUntil < today {
		return Expired
	}
	return Stage(d.Status)
}

// Stage is how far a quote or an order has come. For an order it follows from what has been delivered.
type Stage string

const (
	Expired   Stage = "expired"
	Partial   Stage = "partial"
	Delivered Stage = "delivered"
)

var Stages = []Stage{Stage(Draft), Stage(Sent), Stage(Accepted), Stage(Rejected), Expired, Stage(Confirmed), Partial, Delivered, Stage(Cancelled)}

// Payment is how much of an order has been paid.
type Payment string

const (
	Paid       Payment = "paid"
	PartlyPaid Payment = "partial"
	Unpaid     Payment = "unpaid"
)

var Payments = []Payment{Paid, PartlyPaid, Unpaid}
