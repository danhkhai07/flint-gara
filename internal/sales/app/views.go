package app

import (
	"encoding/json"

	parcel "flintsoftware.vn/flint-gara/internal/delivery/domain"
	stock "flintsoftware.vn/flint-gara/internal/inventory/app"
	"flintsoftware.vn/flint-gara/internal/kernel"
	"flintsoftware.vn/flint-gara/internal/sales/domain"
)

// What the API takes and gives. cmd/gentypes turns these into TypeScript.

type CustomerInput struct {
	Code              string     `json:"code,omitempty"`
	Name              string     `json:"name"`
	Contact           string     `json:"contact,omitempty"`
	Phone             string     `json:"phone,omitempty"`
	Email             string     `json:"email,omitempty"`
	TaxCode           string     `json:"tax_code,omitempty"`
	Address           string     `json:"address,omitempty"`
	GroupID           string     `json:"group_id,omitempty"`
	Note              string     `json:"note,omitempty"`
	OpeningReceivable kernel.Num `json:"opening_receivable,omitempty"`
	CreditLimit       kernel.Num `json:"credit_limit,omitempty"`
	TermDays          kernel.Num `json:"term_days,omitempty"`
	Active            *bool      `json:"active,omitempty"`
}

// DocInput is a quote or an order as typed.
type DocInput struct {
	CustomerID  string      `json:"customer_id"`
	WarehouseID string      `json:"warehouse_id"`
	Salesperson string      `json:"salesperson,omitempty"`
	Channel     string      `json:"channel,omitempty"`
	Address     string      `json:"address,omitempty"`
	Note        string      `json:"note,omitempty"`
	OccurredAt  string      `json:"occurred_at,omitempty"`
	ValidUntil  string      `json:"valid_until,omitempty"`
	ExpectedAt  string      `json:"expected_at,omitempty"`
	TermDays    kernel.Num  `json:"term_days,omitempty"`
	Discount    kernel.Num  `json:"discount,omitempty"`
	TaxRate     kernel.Num  `json:"tax_rate,omitempty"`
	Fee         kernel.Num  `json:"fee,omitempty"`
	BookID      string      `json:"book_id,omitempty"`
	Rev         kernel.Num  `json:"rev,omitempty"` // the version the person was looking at
	Lines       []LineInput `json:"lines"`

	// What to do right after saving, all or nothing: "send" a quote, "confirm" an order, or "deliver" it.
	Action      string        `json:"action,omitempty"`
	DeliveredAt string        `json:"delivered_at,omitempty"`
	Pay         Pays          `json:"pay,omitempty"`
	Ship        *parcel.Input `json:"ship,omitempty"`
}
type LineInput struct {
	ItemID      string     `json:"item_id"`
	Qty         kernel.Num `json:"qty"`
	UnitPrice   kernel.Num `json:"unit_price"`
	DiscountPct kernel.Num `json:"discount_pct,omitempty"`
	Note        string     `json:"note,omitempty"`
}
type Pay struct {
	Amount kernel.Num `json:"amount"`
	Method string     `json:"method,omitempty"`
	Note   string     `json:"note,omitempty"`
}

// DeliverInput sends out part of an order. Without lines everything that is left goes.
type DeliverInput struct {
	WarehouseID string     `json:"warehouse_id,omitempty"`
	OccurredAt  string     `json:"occurred_at,omitempty"`
	Note        string     `json:"note,omitempty"`
	Lines       []QtyInput `json:"lines,omitempty"`
}
type QtyInput struct {
	ItemID string     `json:"item_id"`
	Qty    kernel.Num `json:"qty"`
}
type ReasonInput struct {
	Reason string `json:"reason,omitempty"`
}
type PickInput struct {
	State string `json:"state"`
}
type ReturnInput struct {
	OrderID       string       `json:"order_id"`
	WarehouseID   string       `json:"warehouse_id,omitempty"`
	Reason        string       `json:"reason"`
	Note          string       `json:"note,omitempty"`
	Deduction     kernel.Num   `json:"deduction,omitempty"`
	DeductionNote string       `json:"deduction_note,omitempty"`
	Salesperson   string       `json:"salesperson,omitempty"`
	OccurredAt    string       `json:"occurred_at,omitempty"`
	Lines         []QtyInput   `json:"lines"`
	Refund        *RefundInput `json:"refund,omitempty"` // give the money back at once
}
type RefundInput struct {
	Method string `json:"method,omitempty"`
}
type ReceiptInput struct {
	Kind       string     `json:"kind,omitempty"` // collect or refund
	CustomerID string     `json:"customer_id"`
	OrderID    string     `json:"order_id,omitempty"`
	ReturnID   string     `json:"return_id,omitempty"`
	Amount     kernel.Num `json:"amount"`
	Method     string     `json:"method,omitempty"`
	Note       string     `json:"note,omitempty"`
	OccurredAt string     `json:"occurred_at,omitempty"`
}

type CustomerRow struct {
	domain.Customer
	Group string `json:"group"`
	domain.Account
}
type CustomerDetail struct {
	CustomerRow
	Orders    []DocRow     `json:"orders"`
	Quotes    []DocRow     `json:"quotes"`
	Receipts  []ReceiptRow `json:"receipts"`
	Statement []Movement   `json:"statement"` // newest first
}

// Movement is one line of a customer's statement.
type Movement struct {
	At          string  `json:"at"`
	Number      string  `json:"number"`
	Kind        string  `json:"kind"` // delivery, collect, return or refund
	ID          string  `json:"id,omitempty"`
	OrderID     string  `json:"order_id,omitempty"`
	OrderNumber *string `json:"order_number"`
	Note        string  `json:"note,omitempty"`
	Amount      int64   `json:"amount"`
	Balance     int64   `json:"balance"`
}

type DocHead struct {
	domain.Doc
	CustomerName  string  `json:"customer_name"`
	CustomerCode  string  `json:"customer_code"`
	CustomerPhone string  `json:"customer_phone"`
	WarehouseName *string `json:"warehouse_name"`
}

// DocRow is a quote or an order in a list. The figures below Payment are those of the books, for orders only.
type DocRow struct {
	DocHead
	Stage         domain.Stage   `json:"stage"`
	Payment       domain.Payment `json:"payment,omitempty"`
	LateDays      int            `json:"late_days"`
	Returned      string         `json:"returned,omitempty"` // all or part
	Billed        int64          `json:"billed"`
	Paid          int64          `json:"paid"`
	Outstanding   int64          `json:"outstanding"`
	Due           string         `json:"due"`
	Remaining     int64          `json:"remaining"`
	Revenue       int64          `json:"revenue"`
	Cost          int64          `json:"cost"`
	ReturnedTotal int64          `json:"returned_total"`
	Net           int64          `json:"net"`
	Peek
}

// Peek is the first goods of a document, so that a list can say what was sold.
type Peek struct {
	Goods     []Picture `json:"goods"`
	LineCount int       `json:"line_count"`
}
type Picture struct {
	Name  string `json:"name"`
	Image string `json:"image"`
}
type DocList struct {
	Stages      map[string]int `json:"stages"` // how many are in each, for the tabs
	Count       int            `json:"count"`
	Total       int64          `json:"total"`
	Outstanding int64          `json:"outstanding"`
	Rows        []DocRow       `json:"rows"`
}
type StoredLine struct {
	ID    int64  `json:"id"`
	DocID string `json:"doc_id"`
	domain.Line
	Code  string  `json:"code"`
	Name  string  `json:"name"`
	Unit  string  `json:"unit"`
	Cost  int64   `json:"cost"`
	Stock float64 `json:"stock"`
}
type DocLine struct {
	StoredLine
	Image       string  `json:"image"`
	Returned    float64 `json:"returned"`
	Returnable  float64 `json:"returnable"`
	ReturnValue float64 `json:"return_value"` // of one unit, before rounding
	Delivered   float64 `json:"delivered"`
	Left        float64 `json:"left"`
	Available   float64 `json:"available"` // on the shelf and not promised to others
}
type DocView struct {
	DocRow
	Customer   CustomerRow       `json:"customer"`
	Lines      []DocLine         `json:"lines"`
	Deliveries []DeliveryView    `json:"deliveries,omitempty"`
	Receipts   []domain.Receipt  `json:"receipts,omitempty"`
	Returns    []ReturnRef       `json:"returns,omitempty"`
	Shipments  []parcel.Shipment `json:"shipments,omitempty"`
	Quote      *DocRef           `json:"quote"`            // the quote an order was made from
	Orders     []DocRef          `json:"orders,omitempty"` // the orders made from a quote
}
type DocRef struct {
	ID     string        `json:"id"`
	Number string        `json:"number"`
	Status domain.Status `json:"status,omitempty"`
}
type DeliveryView struct {
	domain.Delivery
	WarehouseName string `json:"warehouse_name"`
}
type ReturnRef struct {
	ID         string `json:"id"`
	Number     string `json:"number"`
	OccurredAt string `json:"occurred_at"`
	Total      int64  `json:"total"`
	Reason     string `json:"reason"`
}

type ReturnHead struct {
	ID            string  `json:"id"`
	Number        string  `json:"number"`
	OrderID       string  `json:"order_id"`
	WarehouseID   string  `json:"warehouse_id"`
	Reason        string  `json:"reason"`
	Note          string  `json:"note"`
	Goods         int64   `json:"goods"`
	Tax           int64   `json:"tax"`
	Deduction     int64   `json:"deduction"`
	DeductionNote string  `json:"deduction_note"`
	Total         int64   `json:"total"`
	DebtOffset    int64   `json:"debt_offset"`
	Salesperson   string  `json:"salesperson"`
	OccurredAt    string  `json:"occurred_at"`
	Cancelled     bool    `json:"cancelled"`
	CreatedAt     string  `json:"created_at"`
	OrderNumber   string  `json:"order_number"`
	CustomerID    string  `json:"customer_id"`
	CustomerName  string  `json:"customer_name"`
	CustomerCode  string  `json:"customer_code"`
	CustomerPhone string  `json:"customer_phone"`
	WarehouseName string  `json:"warehouse_name"`
	Refunded      int64   `json:"refunded"`
	Qty           float64 `json:"qty"`
}

// pending is what the shop still owes the customer. Later purchases may already have used it up.
func (r ReturnHead) pending(credit int64) int64 {
	if r.Cancelled {
		return 0
	}
	return max(0, min(r.Total-r.DebtOffset-r.Refunded, credit))
}

// ReturnRow is a return in a list. "goods" is its value there, so the pictures are under "items".
type ReturnRow struct {
	ReturnHead
	Pending   int64     `json:"pending"`
	Items     []Picture `json:"items"`
	LineCount int       `json:"line_count"`
}
type ReturnList struct {
	Count   int         `json:"count"`
	Total   int64       `json:"total"`
	Pending int64       `json:"pending"`
	Rows    []ReturnRow `json:"rows"`
}
type ReturnLineView struct {
	ID       int64  `json:"id"`
	ReturnID string `json:"return_id"`
	domain.ReturnLine
	Code  string `json:"code"`
	Name  string `json:"name"`
	Unit  string `json:"unit"`
	Image string `json:"image"`
}
type ReturnView struct {
	ReturnHead
	Pending  int64            `json:"pending"`
	Lines    []ReturnLineView `json:"lines"`
	Receipts []domain.Receipt `json:"receipts"`
}

type ReceiptRow struct {
	domain.Receipt
	CustomerName    string  `json:"customer_name"`
	CustomerCode    string  `json:"customer_code"`
	CustomerAddress string  `json:"customer_address"`
	CustomerPhone   string  `json:"customer_phone"`
	OrderNumber     *string `json:"order_number"`
	ReturnNumber    *string `json:"return_number"`
}
type ReceiptList struct {
	Count     int          `json:"count"`
	Collected int64        `json:"collected"`
	Refunded  int64        `json:"refunded"`
	Rows      []ReceiptRow `json:"rows"`
}

// Sellable is an item at the till.
type Sellable struct {
	stock.StockRow
	Barcode   string  `json:"barcode"`
	Image     string  `json:"image"`
	Sold      float64 `json:"sold"` // in the last 30 days
	Reserved  float64 `json:"reserved"`
	Available float64 `json:"available"`
}

// The pages of the warehouse, with what selling adds to them.
type ItemDetail struct {
	stock.ItemView
	Balances any           `json:"balances"`
	Ledger   []LedgerEntry `json:"ledger"`
}
type LedgerEntry struct {
	stock.LedgerEntry
	Number   *string `json:"number"`
	Type     *string `json:"type"` // a kind of document, or customer_return
	ReturnID string  `json:"return_id,omitempty"`
}
type DocumentView struct {
	stock.DocumentView
	Order *DocRef `json:"order"`
}

type Overview struct {
	Unused          bool              `json:"unused"`
	HasItems        bool              `json:"has_items"`
	Revenue         int64             `json:"revenue"`
	Profit          int64             `json:"profit"`
	RevenueBefore   int64             `json:"revenue_before"` // last month up to the same day
	Collected       int64             `json:"collected"`
	Receivable      int64             `json:"receivable"`
	Overdue         int64             `json:"overdue"`
	ToDeliver       []DocRow          `json:"to_deliver"`
	Shipping        []parcel.Shipment `json:"shipping"`
	OpenQuotes      int               `json:"open_quotes"`
	OpenQuotesValue int64             `json:"open_quotes_value"`
	Flows           []DayFlow         `json:"flows"`
	Late            []LateCustomer    `json:"late"`
	TopCustomers    []TopCustomer     `json:"top_customers"`
	TopItems        []TopItem         `json:"top_items"`
	Recent          []DocRow          `json:"recent"`
	Today           string            `json:"today"`
}
type DayFlow struct {
	Day       string `json:"day"`
	Revenue   int64  `json:"revenue"`
	Collected int64  `json:"collected"`
}
type LateCustomer struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Overdue  int64  `json:"overdue"`
	LateDays int    `json:"late_days"`
}
type TopCustomer struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Revenue int64  `json:"revenue"`
}
type TopItem struct {
	ID    string  `json:"id"`
	Code  string  `json:"code"`
	Name  string  `json:"name"`
	Unit  string  `json:"unit"`
	Qty   float64 `json:"qty"`
	Image string  `json:"image"`
}

type DocFilter struct {
	Customer, Warehouse, Salesperson, Channel, From, To, Query string
	Payment                                                    string // paid, partial, unpaid or late
	Stage                                                      string // a stage, or open, returned, returnable
	Page
}
type ReturnFilter struct{ Customer, Warehouse, Reason, From, To, Query, State string }
type ReceiptFilter struct {
	Customer, Kind, Method, Status, From, To, Query string
	Page
}

// Page is a part of a long list.
type Page struct {
	Offset, Limit int
	All           bool
}

func cut[T any](rows []T, p Page) []T {
	if p.All {
		return rows
	}
	if p.Limit <= 0 {
		p.Limit = 500
	}
	from := min(max(0, p.Offset), len(rows))
	return rows[from:min(from+min(p.Limit, 2000), len(rows))]
}

// Pays is one payment or a list of them, one for each way of paying.
type Pays []Pay

func (p *Pays) UnmarshalJSON(raw []byte) error {
	if len(raw) > 0 && raw[0] == '{' {
		var one Pay
		if err := json.Unmarshal(raw, &one); err != nil {
			return err
		}
		*p = Pays{one}
		return nil
	}
	var list []Pay
	err := json.Unmarshal(raw, &list)
	*p = list
	return err
}
