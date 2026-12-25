package domain

import (
	"math"

	"flintsoftware.vn/flint-gara/internal/kernel"
)

// Return is goods a customer brings back. They go into stock at the cost they left with. Their value (after discounts,
// VAT included, delivery fee excluded) first lowers what is still unpaid on that order; the rest is refunded now or later.
type Return struct {
	ID            string
	Number        string
	OrderID       string
	WarehouseID   string
	Reason        string
	Note          string
	Goods         int64
	Tax           int64
	Deduction     int64
	DeductionNote string
	Total         int64
	DebtOffset    int64
	Salesperson   string
	OccurredAt    string
	CreatedAt     string
	Cancelled     bool
	Lines         []ReturnLine
}
type ReturnLine struct {
	ItemID   string  `json:"item_id"`
	Qty      float64 `json:"qty"`
	Amount   int64   `json:"amount"`
	UnitCost int64   `json:"unit_cost"`
}

// ReturnTerms is what comes back, as typed. Code is empty when the goods do not exist.
type ReturnTerms struct {
	ItemID, Code string
	Qty          kernel.Num
}

// Value checks what comes back against what was delivered and works out what it is worth. undelivered: the parcel never
// reached the customer, so once everything is back the delivery fee is not owed either.
func (r *Return) Value(o *Standing, terms []ReturnTerms, deduction kernel.Num, undelivered bool, p kernel.Precision) error {
	after := map[string]float64{}
	for item, n := range o.ReturnedQty {
		after[item] = n
	}
	seen := map[string]bool{}
	for _, t := range terms {
		if t.Qty.Float() == 0 {
			continue
		}
		if _, ordered := o.Delivered[t.ItemID]; !ordered || t.Code == "" {
			return kernel.Invalid("Hàng không có trong đơn.")
		}
		if seen[t.ItemID] {
			return kernel.Invalid("%s bị lặp.", t.Code)
		}
		seen[t.ItemID] = true
		qty, err := t.Qty.Quantity(t.Code, p)
		if err != nil {
			return err
		}
		if left := p.Round(o.Delivered[t.ItemID] - o.ReturnedQty[t.ItemID]); qty > left {
			return kernel.Invalid("%s: chỉ còn %s có thể trả.", t.Code, kernel.FormatNumber(left))
		}
		after[t.ItemID] = p.Round(after[t.ItemID] + qty)
		r.Lines = append(r.Lines, ReturnLine{ItemID: t.ItemID, Qty: qty, UnitCost: o.CostOf[t.ItemID]})
	}
	if len(r.Lines) == 0 {
		return kernel.Invalid("Chọn hàng khách trả.")
	}
	// The share of everything that has come back so far, so that several returns add up exactly to the whole order.
	whole, back := true, 0.0
	for _, l := range o.Lines {
		whole = whole && after[l.ItemID] >= l.Qty
		back += after[l.ItemID] * o.Weight[l.ItemID]
	}
	share, fee := 1.0, o.Fee
	if !whole {
		share = math.Min(1, back/o.WeightAll)
	} else if undelivered {
		fee = 0
	}
	r.Goods, r.Tax = kernel.Round(float64(o.Total-fee)*share), kernel.Round(float64(o.Tax)*share)
	for _, before := range o.Returns {
		r.Goods, r.Tax = r.Goods-before.Goods, r.Tax-before.Tax
	}
	r.Goods, r.Tax = max(0, r.Goods), max(0, r.Tax)
	var err error
	if r.Deduction, err = deduction.Money("Khấu trừ"); err != nil {
		return err
	}
	if r.Deduction > r.Goods {
		return kernel.Invalid("Khấu trừ lớn hơn giá trị hàng trả.")
	}
	if r.Deduction == 0 {
		r.DeductionNote = ""
	} else if r.DeductionNote == "" {
		return kernel.Invalid("Nhập lý do khấu trừ.")
	}
	r.Total = r.Goods - r.Deduction
	r.DebtOffset = min(r.Total, o.Unpaid())

	var value float64
	for _, l := range r.Lines {
		value += l.Qty * o.Weight[l.ItemID]
	}
	rest := r.Goods
	for i := range r.Lines {
		l := &r.Lines[i]
		l.Amount = rest
		if i < len(r.Lines)-1 {
			l.Amount = 0
			if value > 0 {
				l.Amount = min(rest, kernel.Round(float64(r.Goods)*l.Qty*o.Weight[l.ItemID]/value))
			}
		}
		rest -= l.Amount
	}
	return nil
}
