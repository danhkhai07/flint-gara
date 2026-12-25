package domain

import (
	"cmp"
	"math"
	"slices"

	"flintsoftware.vn/flint-gara/internal/kernel"
)

// The books (sổ công nợ) say what every order has come to and what every customer owes. All of it follows from orders,
// deliveries, returns and receipts; nothing is stored, so cancelling any of them puts the figures right by itself.
//
//   - Debt arises when goods leave the warehouse, in proportion to the value delivered (discount, VAT and fee included).
//   - Money collected for an order stays on that order. Everything else (general receipts, money of cancelled orders,
//     overpayment) forms a pool that settles the opening balance first, then the oldest delivered orders.
//   - Returned goods lower what the order is worth; money above that new value flows into the same pool.

// Facts is an order with everything that happened to it, as it is stored.
type Facts struct {
	ID          string
	Number      string
	CustomerID  string
	WarehouseID string
	Status      Status
	OccurredAt  string
	TermDays    int
	Tax         int64
	Fee         int64
	Total       int64
	Lines       []FactLine
	Issues      []Issue      // goods that left, one entry per item, oldest document first
	Returns     []ReturnFact // oldest first
}
type FactLine struct {
	ItemID string
	Qty    float64
	Amount int64
}
type Issue struct {
	DocumentID  string
	Number      string
	OccurredAt  string
	WarehouseID string
	ItemID      string
	Qty         float64
	UnitCost    int64
}
type ReturnFact struct {
	ID         string
	Number     string
	OccurredAt string
	Reason     string
	Goods      int64
	Tax        int64
	Deduction  int64
	Total      int64
	Lines      []ReturnedLine
}
type ReturnedLine struct {
	ItemID   string
	Qty      float64
	UnitCost int64
}

type Delivery struct {
	ID          string  `json:"id"`
	Number      string  `json:"number"`
	OccurredAt  string  `json:"occurred_at"`
	WarehouseID string  `json:"warehouse_id"`
	Qty         float64 `json:"qty"`
	Amount      int64   `json:"amount"`
	Revenue     int64   `json:"revenue"`
	Cost        int64   `json:"cost"`
}
type Returned struct {
	ReturnFact
	Revenue, Cost int64
}

// Standing is what an order has come to.
type Standing struct {
	Facts
	Delivered     map[string]float64
	ReturnedQty   map[string]float64
	Left          map[string]float64 // promised but not delivered yet, only for confirmed orders
	Deliveries    []Delivery
	Returns       []Returned
	Weight        map[string]float64 // value of one unit of each item, or its quantity when everything is free
	WeightAll     float64
	CostOf        map[string]int64 // average cost at which each item left
	Billed        int64
	Net           int64 // the total without what came back
	ReturnedTotal int64
	Revenue, Cost int64
	Stage         Stage
	Due           string

	// Filled in by Settle, which looks at all orders of the customer together.
	Paid        int64
	Direct      int64 // money given for this very order
	Outstanding int64
	LateDays    int
}

func NewStanding(f Facts, p kernel.Precision, clock kernel.Clock) *Standing {
	s := &Standing{Facts: f, Delivered: map[string]float64{}, ReturnedQty: map[string]float64{}, Left: map[string]float64{}, Weight: map[string]float64{}, CostOf: map[string]int64{}}
	byAmount := slices.ContainsFunc(f.Lines, func(l FactLine) bool { return l.Amount > 0 })
	for _, l := range f.Lines {
		value := l.Qty
		if byAmount {
			value = float64(l.Amount)
		}
		s.Weight[l.ItemID] = value / l.Qty
		s.WeightAll += value
		s.Delivered[l.ItemID], s.ReturnedQty[l.ItemID] = 0, 0
	}
	complete := func() bool {
		return !slices.ContainsFunc(f.Lines, func(l FactLine) bool { return s.Delivered[l.ItemID] < l.Qty })
	}
	var done float64
	var billed, earned int64
	costs, counts := map[string]float64{}, map[string]float64{}
	for i := 0; i < len(f.Issues); {
		first := f.Issues[i]
		d := Delivery{ID: first.DocumentID, Number: first.Number, OccurredAt: first.OccurredAt, WarehouseID: first.WarehouseID}
		var cost float64
		for ; i < len(f.Issues) && f.Issues[i].DocumentID == first.DocumentID; i++ {
			x := f.Issues[i]
			s.Delivered[x.ItemID] = p.Round(s.Delivered[x.ItemID] + x.Qty)
			done += x.Qty * s.Weight[x.ItemID]
			d.Qty += x.Qty
			cost += x.Qty * float64(x.UnitCost)
			costs[x.ItemID] += x.Qty * float64(x.UnitCost)
			counts[x.ItemID] += x.Qty
		}
		part := 1.0
		if !complete() {
			part = math.Min(1, done/s.WeightAll)
		}
		// The share is taken of the whole each time, so that several deliveries add up exactly.
		d.Amount = kernel.Round(float64(f.Total)*part) - billed
		d.Revenue = kernel.Round(float64(f.Total-f.Tax)*part) - earned
		d.Cost = kernel.Round(cost)
		billed, earned = billed+d.Amount, earned+d.Revenue
		s.Cost += d.Cost
		s.Deliveries = append(s.Deliveries, d)
	}
	for item, n := range counts {
		s.CostOf[item] = kernel.Round(costs[item] / n)
	}
	s.Revenue = earned
	for _, r := range f.Returns {
		var cost float64
		for _, l := range r.Lines {
			s.ReturnedQty[l.ItemID] = p.Round(s.ReturnedQty[l.ItemID] + l.Qty)
			cost += l.Qty * float64(l.UnitCost)
		}
		back := Returned{ReturnFact: r, Revenue: r.Goods - r.Tax - r.Deduction, Cost: kernel.Round(cost)}
		s.Returns = append(s.Returns, back)
		s.ReturnedTotal, s.Revenue, s.Cost = s.ReturnedTotal+r.Total, s.Revenue-back.Revenue, s.Cost-back.Cost
	}
	s.Billed, s.Net = billed-s.ReturnedTotal, f.Total-s.ReturnedTotal
	s.Stage = Stage(f.Status)
	if f.Status == Confirmed {
		for _, l := range f.Lines {
			if left := p.Round(l.Qty - s.Delivered[l.ItemID]); left > 0 {
				s.Left[l.ItemID] = left
			}
		}
		if len(f.Lines) > 0 && complete() {
			s.Stage = Delivered
		} else if len(s.Deliveries) > 0 {
			s.Stage = Partial
		}
	}
	if len(s.Deliveries) > 0 {
		s.Due = kernel.AddDays(clock.Day(s.Deliveries[0].OccurredAt), f.TermDays)
	}
	return s
}

// Unpaid is what the customer still has to pay for this order, delivered or not.
func (s *Standing) Unpaid() int64 { return max(0, s.Net-s.Paid) }

func (s *Standing) Payment() Payment {
	switch {
	case s.Status == Cancelled:
		return ""
	case s.Paid >= s.Net:
		return Paid
	case s.Paid > 0:
		return PartlyPaid
	}
	return Unpaid
}

// ReturnedShare is "all", "part" or empty.
func (s *Standing) ReturnedShare() string {
	if len(s.Returns) == 0 {
		return ""
	}
	for item, n := range s.Delivered {
		if s.ReturnedQty[item] < n {
			return "part"
		}
	}
	return "all"
}

// Money is a receipt or a refund that counts.
type Money struct {
	OrderID    *string `json:"order_id"`
	Kind       string  `json:"kind"`
	Amount     int64   `json:"amount"`
	OccurredAt string  `json:"occurred_at"`
}

type Aging struct {
	Opening int64 `json:"opening"`
	Current int64 `json:"current"`
	D30     int64 `json:"d30"`
	D60     int64 `json:"d60"`
	Over    int64 `json:"over"`
}

// Account is what one customer owes and why.
type Account struct {
	Receivable   int64   `json:"receivable"`
	Credit       int64   `json:"credit"`   // money the shop holds for them, free to use
	Deposits     int64   `json:"deposits"` // money for goods that are still to be delivered
	Aging        Aging   `json:"aging"`
	Overdue      int64   `json:"overdue"`
	LateDays     int     `json:"late_days"`
	Billed       int64   `json:"billed"`
	OrderCount   int     `json:"order_count"`
	LastActivity *string `json:"last_activity"`
}

// Settle spreads the money of one customer over their orders. held is the cash that carriers are still to hand over
// per order: it is not settled from the pool, or it would be collected twice. The orders given are copied, not changed.
func Settle(opening int64, orders []*Standing, money []Money, held map[string]int64, today string) ([]*Standing, Account) {
	own, byID := make([]*Standing, len(orders)), map[string]*Standing{}
	for i, o := range orders {
		fresh := *o
		own[i], byID[o.ID] = &fresh, &fresh
	}
	a := Account{Receivable: opening}
	var pool int64
	var last string
	for _, m := range money {
		last = max(last, m.OccurredAt)
		amount := m.Amount
		if m.Kind == Refund {
			amount = -amount
		}
		a.Receivable -= amount
		var order *Standing
		if m.OrderID != nil && m.Kind == Collect {
			order = byID[*m.OrderID]
		}
		if order == nil || order.Status == Cancelled {
			pool += amount
			continue
		}
		keep := max(0, min(m.Amount, order.Net-order.Paid))
		order.Paid += keep
		pool += m.Amount - keep
	}
	owing := []*Standing{}
	for _, o := range own {
		o.Direct = o.Paid
		if o.Billed > 0 {
			owing = append(owing, o)
		}
		if o.Status == Confirmed {
			a.OrderCount++
		}
		a.Billed += o.Billed
		last = max(last, o.OccurredAt)
	}
	a.Receivable += a.Billed
	if pool < 0 {
		opening, pool = opening-pool, 0
	}
	use := min(pool, opening)
	a.Aging.Opening, pool = opening-use, pool-use
	slices.SortFunc(owing, func(x, y *Standing) int {
		return cmp.Or(cmp.Compare(x.Deliveries[0].OccurredAt, y.Deliveries[0].OccurredAt), cmp.Compare(x.Number, y.Number))
	})
	for _, o := range owing {
		use := min(pool, max(0, o.Billed-o.Paid-held[o.ID]))
		o.Paid, pool = o.Paid+use, pool-use
		o.Outstanding = max(0, o.Billed-o.Paid)
		if o.Outstanding > held[o.ID] {
			o.LateDays = max(0, kernel.DaysBetween(o.Due, today))
		}
		a.LateDays = max(a.LateDays, o.LateDays)
		switch {
		case o.LateDays == 0:
			a.Aging.Current += o.Outstanding
		case o.LateDays <= 30:
			a.Aging.D30 += o.Outstanding
		case o.LateDays <= 60:
			a.Aging.D60 += o.Outstanding
		default:
			a.Aging.Over += o.Outstanding
		}
	}
	a.Credit, a.Overdue = pool, a.Aging.D30+a.Aging.D60+a.Aging.Over
	for _, o := range own {
		a.Deposits += max(0, o.Paid-o.Billed)
	}
	if last != "" {
		a.LastActivity = &last
	}
	return own, a
}

const (
	Collect = "collect"
	Refund  = "refund"
)

// Receipt is money that comes in (phiếu thu) or goes back to the customer (phiếu chi).
type Receipt struct {
	ID         string  `json:"id"`
	Number     string  `json:"number"`
	Kind       string  `json:"kind"`
	CustomerID string  `json:"customer_id"`
	OrderID    *string `json:"order_id"`
	ReturnID   *string `json:"return_id"`
	ShiftID    *string `json:"shift_id"`
	Amount     int64   `json:"amount"`
	Method     string  `json:"method"`
	Note       string  `json:"note"`
	OccurredAt string  `json:"occurred_at"`
	Cancelled  bool    `json:"cancelled"`
	CreatedAt  string  `json:"created_at"`
}
