// Package app holds the use cases of delivering parcels and of the cash that carriers collect.
package app

import (
	"context"
	"slices"
	"strings"

	"flintsoftware.vn/flint-gara/internal/delivery/domain"
	goods "flintsoftware.vn/flint-gara/internal/inventory/domain"
	"flintsoftware.vn/flint-gara/internal/kernel"
	"flintsoftware.vn/flint-gara/internal/platform/config"
	"flintsoftware.vn/flint-gara/internal/platform/events"
	sales "flintsoftware.vn/flint-gara/internal/sales/app"
	selling "flintsoftware.vn/flint-gara/internal/sales/domain"
)

type Store interface {
	Tx(ctx context.Context, fn func(ctx context.Context) error) error
	NextNumber(ctx context.Context) (string, error)
	Shipments(ctx context.Context, f Filter) ([]domain.Shipment, error) // newest first; query, state and cod are not looked at
	Insert(ctx context.Context, s *domain.Shipment) error
	Update(ctx context.Context, s *domain.Shipment) error
	CancelFor(ctx context.Context, documentID string) error
	Unsent(ctx context.Context, orderID string) (documentID string, err error) // the newest delivery of an order without a parcel
	Held(ctx context.Context, customerIDs []string) (map[string]int64, error)
	FromShipment(ctx context.Context, returnID string) (bool, error)
}

// Orders is what this domain needs from sales.
type Orders interface {
	Doc(ctx context.Context, kind selling.Kind, id string) (*selling.Doc, error)
	Standing(ctx context.Context, orderID string) (*selling.Standing, error)
	TakeReturn(ctx context.Context, in sales.ReturnInput, undelivered bool) (string, error)
	SaveReceipt(ctx context.Context, in sales.ReceiptInput) (string, error)
}

type Service struct {
	Store
	Orders Orders
	Sight  kernel.Sight
	Config *config.Live
}

// Listen: goods that never left the warehouse are not on the way either.
func (s *Service) Listen(bus *events.Bus) {
	events.On(bus, func(ctx context.Context, e goods.DocumentCancelled) error { return s.CancelFor(ctx, e.Document.ID) })
}

type Filter struct{ ID, Order, Carrier, Customer, From, To, Query, State, COD string }
type StatusInput struct {
	Status     domain.Status `json:"status"`
	Note       string        `json:"note,omitempty"`
	OccurredAt string        `json:"occurred_at,omitempty"`
}
type CODInput struct {
	Method     string `json:"method,omitempty"`
	OccurredAt string `json:"occurred_at,omitempty"`
}
type ShipmentList struct {
	States     map[string]int    `json:"states"`
	Count      int               `json:"count"`
	CODPending int64             `json:"cod_pending"`
	Cost       int64             `json:"cost"`
	Rows       []domain.Shipment `json:"rows"`
}

func onTheWay(s domain.Status) bool {
	return s == domain.Pending || s == domain.Handed || s == domain.Shipping
}

func (s *Service) List(ctx context.Context, f Filter) (*ShipmentList, error) {
	rows, err := s.Shipments(ctx, f)
	if err != nil {
		return nil, err
	}
	see, err := s.Sight.Of(ctx)
	if err != nil {
		return nil, err
	}
	out, query := &ShipmentList{States: map[string]int{"all": 0}, Rows: []domain.Shipment{}}, strings.TrimSpace(f.Query)
	for _, h := range rows {
		if !see(h.CustomerID) || query != "" && !kernel.Matches(query, h.Number+" "+h.OrderNumber+" "+h.Tracking+" "+h.Recipient+" "+h.CustomerName+" "+h.Phone+" "+strings.ReplaceAll(h.Phone, " ", "")) ||
			f.COD == "pending" && !(h.Status == domain.Delivered && h.CODPending > 0) || f.COD != "" && f.COD != "pending" && h.ReceiptNumber == nil {
			continue
		}
		out.States["all"]++
		out.States[string(h.Status)]++
		if f.State == "open" && !onTheWay(h.Status) || f.State != "" && f.State != "open" && string(h.Status) != f.State {
			continue
		}
		out.Count, out.CODPending = out.Count+1, out.CODPending+h.CODPending
		if h.Status != domain.Cancelled {
			out.Cost += h.Cost
		}
		if len(out.Rows) < 500 {
			out.Rows = append(out.Rows, h)
		}
	}
	return out, nil
}

func (s *Service) ShipmentsOf(ctx context.Context, orderID string) ([]domain.Shipment, error) {
	return s.Shipments(ctx, Filter{Order: orderID})
}
func (s *Service) OnTheWay(ctx context.Context) ([]domain.Shipment, error) {
	list, err := s.List(ctx, Filter{State: "open"})
	if err != nil {
		return nil, err
	}
	return list.Rows, nil
}

func (s *Service) Shipment(ctx context.Context, id string) (*domain.Shipment, error) {
	rows, err := s.Shipments(ctx, Filter{ID: id})
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, kernel.NotFound("")
	}
	return &rows[0], s.Sight.Look(ctx, rows[0].CustomerID)
}

// checkCOD refuses to let a carrier collect more than the customer still has to pay for the order.
func (s *Service) checkCOD(ctx context.Context, orderID string, cod int64, except string) error {
	o, err := s.Orders.Standing(ctx, orderID)
	if err != nil {
		return err
	}
	others, err := s.ShipmentsOf(ctx, orderID)
	if err != nil {
		return err
	}
	left := o.Net - o.Direct
	for _, h := range others {
		if h.ID != except {
			left -= h.CODPending
		}
	}
	if left = max(0, left); cod > left {
		return kernel.Invalid("Tiền thu hộ lớn hơn số đơn còn phải thu (%s).", kernel.FormatVN(float64(left)))
	}
	return nil
}

// Ship makes a parcel for the newest delivery of an order that has none yet.
func (s *Service) Ship(ctx context.Context, in domain.Input) (id string, err error) {
	err = s.Tx(ctx, func(ctx context.Context) error {
		d, err := s.Orders.Doc(ctx, selling.Order, in.OrderID)
		if err != nil {
			return err
		}
		if d == nil {
			return kernel.NotFound("")
		}
		if d.Status != selling.Confirmed {
			return kernel.Invalid("Chỉ tạo vận đơn cho đơn đã xác nhận.")
		}
		document, err := s.Unsent(ctx, d.ID)
		if err != nil {
			return err
		}
		if document == "" {
			return kernel.Invalid("Không còn đợt xuất kho nào chưa có vận đơn.")
		}
		terms, err := in.Terms(s.Config.Get().Carriers)
		if err != nil {
			return err
		}
		if err := s.checkCOD(ctx, d.ID, terms.COD, ""); err != nil {
			return err
		}
		at := kernel.StampOr(in.OccurredAt)
		h := &domain.Shipment{ID: kernel.NewID(), OrderID: d.ID, DocumentID: &document, Status: domain.Pending, Terms: terms, History: domain.History{{At: at, Status: domain.Pending}}, OccurredAt: at, CreatedAt: kernel.Now()}
		if h.Number, err = s.NextNumber(ctx); err != nil {
			return err
		}
		id = h.ID
		return s.Insert(ctx, h)
	})
	return id, err
}

func (s *Service) edit(ctx context.Context, id string, change func(ctx context.Context, h *domain.Shipment) error) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		h, err := s.Shipment(ctx, id)
		if err != nil {
			return err
		}
		if err := change(ctx, h); err != nil {
			return err
		}
		return s.Update(ctx, h)
	})
}

func (s *Service) Change(ctx context.Context, id string, in domain.Input) error {
	return s.edit(ctx, id, func(ctx context.Context, h *domain.Shipment) error {
		if h.Status.Ended() {
			return kernel.Invalid("Vận đơn đã kết thúc.")
		}
		terms, err := in.Terms(append(slices.Clone(s.Config.Get().Carriers), h.Carrier)) // a carrier that is gone from the list stays on old parcels
		if err != nil {
			return err
		}
		if h.ReceiptNumber == nil {
			err = s.checkCOD(ctx, h.OrderID, terms.COD, id)
		} else if terms.COD != h.COD {
			err = kernel.Invalid("Đã nhận tiền thu hộ, không đổi được số tiền.")
		}
		h.Terms = terms
		return err
	})
}

// Move follows a parcel. When it comes back undelivered, its goods go back on the shelf.
func (s *Service) Move(ctx context.Context, id string, in StatusInput) error {
	return s.edit(ctx, id, func(ctx context.Context, h *domain.Shipment) error {
		note, err := kernel.Text(in.Note, "Ghi chú", 300)
		if err != nil {
			return err
		}
		if err := h.Move(in.Status, kernel.StampOr(in.OccurredAt), note); err != nil || in.Status != domain.Returned || h.DocumentID == nil {
			return err
		}
		o, err := s.Orders.Standing(ctx, h.OrderID)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(o.Deliveries, func(d selling.Delivery) bool { return d.ID == *h.DocumentID })
		if i < 0 {
			return nil
		}
		back := sales.ReturnInput{OrderID: h.OrderID, WarehouseID: o.Deliveries[i].WarehouseID, Reason: s.Config.Get().FailedDeliveryReason, Note: "Vận đơn " + h.Number, OccurredAt: in.OccurredAt}
		if note != "" {
			back.Note += ": " + note
		}
		for _, l := range o.Issues {
			if l.DocumentID != *h.DocumentID {
				continue
			}
			if left := min(l.Qty, o.Delivered[l.ItemID]-o.ReturnedQty[l.ItemID]); left > 0 {
				back.Lines = append(back.Lines, sales.QtyInput{ItemID: l.ItemID, Qty: kernel.N(left)})
			}
		}
		if len(back.Lines) == 0 {
			return nil
		}
		returned, err := s.Orders.TakeReturn(ctx, back, true)
		h.ReturnID = &returned
		return err
	})
}

// Collected books the cash that a carrier hands over.
func (s *Service) Collected(ctx context.Context, id string, in CODInput) error {
	return s.edit(ctx, id, func(ctx context.Context, h *domain.Shipment) error {
		if h.Status != domain.Delivered || h.CODPending == 0 {
			return kernel.Invalid("Vận đơn không có tiền thu hộ đang chờ.")
		}
		receipt, err := s.Orders.SaveReceipt(ctx, sales.ReceiptInput{Kind: selling.Collect, CustomerID: h.CustomerID, OrderID: h.OrderID, Amount: kernel.N(float64(h.COD)), Method: in.Method,
			Note: "Thu hộ vận đơn " + h.Number, OccurredAt: in.OccurredAt})
		h.ReceiptID = &receipt
		return err
	})
}
