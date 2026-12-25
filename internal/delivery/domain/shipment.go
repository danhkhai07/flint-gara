// Package domain holds the rules of delivering a parcel: the way from the shop to the customer, or back.
package domain

import (
	"database/sql/driver"
	"encoding/json"
	"slices"

	"flintsoftware.vn/flint-gara/internal/kernel"
)

type Status string

const (
	Pending   Status = "pending"
	Handed    Status = "handed"
	Shipping  Status = "shipping"
	Delivered Status = "delivered"
	Failed    Status = "failed"
	Returned  Status = "returned"
	Cancelled Status = "cancelled"
)

var Statuses = []Status{Pending, Handed, Shipping, Delivered, Failed, Returned, Cancelled}

var next = map[Status][]Status{Pending: {Handed, Shipping, Delivered, Cancelled}, Handed: {Shipping, Delivered, Failed}, Shipping: {Delivered, Failed}, Failed: {Shipping, Returned}}

// Next lists where a parcel can go from here.
func (s Status) Next() []Status { return append([]Status{}, next[s]...) }
func (s Status) Ended() bool    { return s == Returned || s == Cancelled }

type Step struct {
	At     string `json:"at"`
	Status Status `json:"status"`
	Note   string `json:"note,omitempty"`
}
type History []Step

func (h *History) Scan(v any) error            { text, _ := v.(string); return json.Unmarshal([]byte(text), h) }
func (h History) Value() (driver.Value, error) { raw, err := json.Marshal(h); return string(raw), err }

// Terms is what is written on the parcel.
type Terms struct {
	Recipient string `json:"recipient"`
	Phone     string `json:"phone"`
	Address   string `json:"address"`
	Carrier   string `json:"carrier"`
	Tracking  string `json:"tracking"`
	Packages  int64  `json:"packages"`
	Cost      int64  `json:"cost"` // what the carrier asks
	COD       int64  `json:"cod"`  // cash the carrier collects for the shop
	Note      string `json:"note"`
}

// Input is a parcel as typed.
type Input struct {
	OrderID    string     `json:"order_id,omitempty"`
	Recipient  string     `json:"recipient"`
	Phone      string     `json:"phone"`
	Address    string     `json:"address"`
	Carrier    string     `json:"carrier,omitempty"`
	Tracking   string     `json:"tracking,omitempty"`
	Packages   kernel.Num `json:"packages,omitempty"`
	Cost       kernel.Num `json:"cost,omitempty"`
	COD        kernel.Num `json:"cod,omitempty"`
	Note       string     `json:"note,omitempty"`
	OccurredAt string     `json:"occurred_at,omitempty"`
}

func (in Input) Terms(carriers []string) (Terms, error) {
	var f kernel.Fields
	t := Terms{Recipient: f.Required(in.Recipient, "tên người nhận", 120), Phone: f.Required(in.Phone, "số điện thoại người nhận", 60), Address: f.Required(in.Address, "địa chỉ giao", 300)}
	if slices.Contains(carriers, in.Carrier) {
		t.Carrier = in.Carrier
	}
	t.Tracking = f.Text(in.Tracking, "Mã vận đơn", 60)
	t.Packages = max(1, f.Money(in.Packages.Or(1), "Số kiện"))
	if f.Err == nil && t.Packages > 999 {
		f.Err = kernel.Invalid("Số kiện không hợp lệ.")
	}
	t.Cost, t.COD = f.Money(in.Cost, "Phí trả đơn vị giao"), f.Money(in.COD, "Tiền thu hộ")
	t.Note = f.Text(in.Note, "Ghi chú giao hàng", 300)
	return t, f.Err
}

// Shipment is one parcel with the names of what it belongs to.
type Shipment struct {
	ID         string  `json:"id"`
	Number     string  `json:"number"`
	OrderID    string  `json:"order_id"`
	DocumentID *string `json:"document_id"`
	Status     Status  `json:"status"`
	Terms
	ReceiptID  *string `json:"receipt_id"`
	ReturnID   *string `json:"return_id"`
	History    History `json:"history"`
	OccurredAt string  `json:"occurred_at"`
	CreatedAt  string  `json:"created_at"`

	OrderNumber    string  `json:"order_number"`
	CustomerID     string  `json:"customer_id"`
	CustomerName   string  `json:"customer_name"`
	DocumentNumber *string `json:"document_number"`
	ReceiptNumber  *string `json:"receipt_number"` // of the cash collected, while that receipt counts
	CODReceived    *int64  `json:"cod_received"`
	ReturnNumber   *string `json:"return_number"`

	Next       []Status `json:"next"`
	CODPending int64    `json:"cod_pending"`
}

// Derive fills in what follows from the rest.
func (s *Shipment) Derive() {
	s.Next = s.Status.Next()
	if s.ReceiptNumber == nil && !s.Status.Ended() {
		s.CODPending = s.COD
	}
}

func (s *Shipment) Move(to Status, at, note string) error {
	if !slices.Contains(next[s.Status], to) {
		return kernel.Invalid("Không chuyển được sang trạng thái này.")
	}
	s.Status, s.History = to, append(s.History, Step{at, to, note})
	return nil
}
