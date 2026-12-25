// Package app holds the use cases of selling: quotes, orders, deliveries from stock, returns and money.
// Delivering an order makes a real document in the warehouse, so stock and cost are always the warehouse's own figures.
package app

import (
	"cmp"
	"context"
	"slices"
	"strings"

	stock "flintsoftware.vn/flint-gara/internal/inventory/app"
	goods "flintsoftware.vn/flint-gara/internal/inventory/domain"
	"flintsoftware.vn/flint-gara/internal/kernel"
	"flintsoftware.vn/flint-gara/internal/platform/config"
	"flintsoftware.vn/flint-gara/internal/platform/events"
	"flintsoftware.vn/flint-gara/internal/sales/domain"
)

type Service struct {
	Store
	Reports
	Books    *Bookkeeper
	Stock    Stock
	Shipping Shipping
	Till     Till
	Sight    kernel.Sight
	Config   *config.Live
}

// Listen keeps orders and the warehouse in step.
func (s *Service) Listen(bus *events.Bus) {
	events.On(bus, func(ctx context.Context, e goods.DocumentCancelled) error {
		order, err := s.OrderOfIssue(ctx, e.Document.ID)
		if order == nil || err != nil {
			return err
		}
		return s.noReturns(ctx, order.ID)
	})
}

func (s *Service) label(name string) string { return strings.ToLower(name) }

// Standing is what an order has come to by now.
func (s *Service) Standing(ctx context.Context, orderID string) (*domain.Standing, error) {
	b, err := s.Books.Now(ctx)
	if err != nil {
		return nil, err
	}
	return b.Orders[orderID], nil
}

// ---------- customers ----------

func (s *Service) SaveCustomer(ctx context.Context, id string, in CustomerInput) (string, error) {
	err := s.Tx(ctx, func(ctx context.Context) error {
		cfg := s.Config.Get()
		c, isNew := domain.Customer{ID: id, Active: in.Active == nil || *in.Active, CreatedAt: kernel.Now()}, id == ""
		old := &domain.Customer{}
		if !isNew {
			var err error
			if old, err = s.Customer(ctx, id); err != nil {
				return err
			}
			if old == nil {
				return kernel.NotFound("")
			}
		}
		var f kernel.Fields
		c.Name = f.Required(in.Name, "tên "+s.label(cfg.Labels.Customer), 200)
		c.Code = f.Text(in.Code, "code", 40)
		c.Contact = f.Text(in.Contact, "contact", 120)
		c.Phone = f.Text(in.Phone, "phone", 60)
		c.Email = f.Text(in.Email, "email", 160)
		c.TaxCode = f.Text(in.TaxCode, "tax_code", 40)
		c.Address = f.Text(in.Address, "address", 300)
		c.Note = f.Text(in.Note, "note", 1000)
		c.OpeningReceivable = f.Money(in.OpeningReceivable, "Nợ đầu kỳ")
		c.CreditLimit = f.Money(in.CreditLimit, "Hạn mức nợ")
		if f.Err != nil {
			return f.Err
		}
		var err error
		if c.TermDays, err = termDays(in.TermDays); err != nil {
			return err
		}
		if cfg.Group(in.GroupID) != nil {
			c.GroupID = in.GroupID
		}
		if c.Code = cmp.Or(c.Code, old.Code); c.Code == "" {
			if c.Code, err = s.Next(ctx, "customer"); err != nil {
				return err
			}
		}
		taken, err := s.CustomerCodeTaken(ctx, c.Code, id)
		if err != nil {
			return err
		}
		if taken {
			return kernel.Invalid("Mã %s đã tồn tại.", c.Code)
		}
		if isNew {
			id = kernel.NewID()
			c.ID = id
		}
		return s.Store.SaveCustomer(ctx, c, isNew)
	})
	return id, err
}

// InputOf is a customer as it would be typed again, to change only some of it.
func InputOf(c domain.Customer) CustomerInput {
	return CustomerInput{Code: c.Code, Name: c.Name, Contact: c.Contact, Phone: c.Phone, Email: c.Email, TaxCode: c.TaxCode, Address: c.Address, GroupID: c.GroupID, Note: c.Note,
		OpeningReceivable: kernel.N(float64(c.OpeningReceivable)), CreditLimit: kernel.N(float64(c.CreditLimit)), TermDays: kernel.N(float64(c.TermDays)), Active: &c.Active}
}

// MergeCustomers gives the papers and the money of one customer to another, who then is as in says.
func (s *Service) MergeCustomers(ctx context.Context, in CustomerInput, keepID, dropID string) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		if err := s.MoveCustomer(ctx, dropID, keepID); err != nil {
			return err
		}
		_, err := s.SaveCustomer(ctx, keepID, in)
		return err
	})
}

// Accounts is what every customer owes.
func (s *Service) Accounts(ctx context.Context) (map[string]domain.Account, error) {
	b, err := s.Books.Now(ctx)
	if err != nil {
		return nil, err
	}
	return b.Accounts, nil
}

func termDays(n kernel.Num) (int, error) {
	days, ok := n.Within(0, 3650)
	if !ok {
		return 0, kernel.Invalid("Số ngày được nợ không hợp lệ.")
	}
	return int(kernel.Round(days)), nil
}

func (s *Service) customerRow(c domain.Customer, b *Books) CustomerRow {
	row := CustomerRow{Customer: c, Account: b.Accounts[c.ID]}
	if g := s.Config.Get().Group(c.GroupID); g != nil {
		row.Group = g.Label
	}
	return row
}

func (s *Service) CustomerRows(ctx context.Context) ([]CustomerRow, error) {
	b, err := s.Books.Now(ctx)
	if err != nil {
		return nil, err
	}
	see, err := s.Sight.Of(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.Customers(ctx)
	out := make([]CustomerRow, 0, len(list))
	for _, c := range list {
		if see(c.ID) {
			out = append(out, s.customerRow(c, b))
		}
	}
	return out, err
}

var moveOrder = map[string]int{"delivery": 0, "collect": 1, "return": 2, "refund": 3}

func (s *Service) CustomerDetail(ctx context.Context, id string) (*CustomerDetail, error) {
	if err := s.Sight.Look(ctx, id); err != nil {
		return nil, err
	}
	c, err := s.Customer(ctx, id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, kernel.NotFound("")
	}
	b, err := s.Books.Now(ctx)
	if err != nil {
		return nil, err
	}
	out := &CustomerDetail{CustomerRow: s.customerRow(*c, b), Statement: []Movement{}}
	orders, err := s.Docs(ctx, domain.Order, DocFilter{Customer: id})
	if err != nil {
		return nil, err
	}
	quotes, err := s.Docs(ctx, domain.Quote, DocFilter{Customer: id})
	if err != nil {
		return nil, err
	}
	money, err := s.ReceiptIndex(ctx, ReceiptFilter{Customer: id})
	if err != nil {
		return nil, err
	}
	out.Orders, out.Quotes, out.Receipts = orders.Rows, quotes.Rows, cut(money, Page{})

	for _, o := range b.Of(id) {
		for _, d := range o.Deliveries {
			out.Statement = append(out.Statement, Movement{At: d.OccurredAt, Number: d.Number, Kind: "delivery", OrderID: o.ID, OrderNumber: &o.Number, Amount: d.Amount})
		}
		for _, r := range o.Returns {
			out.Statement = append(out.Statement, Movement{At: r.OccurredAt, Number: r.Number, Kind: "return", ID: r.ID, OrderID: o.ID, OrderNumber: &o.Number, Amount: -r.Total})
		}
	}
	for _, r := range money {
		if r.Cancelled {
			continue
		}
		m := Movement{At: r.OccurredAt, Number: r.Number, Kind: r.Kind, ID: r.ID, OrderNumber: r.OrderNumber, Note: r.Note, Amount: r.Amount}
		if r.Kind == domain.Collect {
			m.Amount = -r.Amount
		}
		out.Statement = append(out.Statement, m)
	}
	slices.SortFunc(out.Statement, func(x, y Movement) int {
		return cmp.Or(cmp.Compare(x.At, y.At), moveOrder[x.Kind]-moveOrder[y.Kind], cmp.Compare(x.Number, y.Number))
	})
	balance := c.OpeningReceivable
	for i := range out.Statement {
		balance += out.Statement[i].Amount
		out.Statement[i].Balance = balance
	}
	slices.Reverse(out.Statement)
	return out, nil
}

// CheckLimit refuses to let a customer owe more than agreed. It is asked after a delivery and after the money that
// was handed over with it.
func (s *Service) CheckLimit(ctx context.Context, customerID string) error {
	if s.Config.Get().CreditLimit != "block" {
		return nil
	}
	c, err := s.Customer(ctx, customerID)
	if err != nil || c.CreditLimit <= 0 {
		return err
	}
	b, err := s.Books.Now(ctx)
	if err != nil {
		return err
	}
	if owed := b.Accounts[customerID].Receivable; owed > c.CreditLimit {
		return kernel.Invalid("Vượt hạn mức nợ: %s sẽ nợ %s, hạn mức %s.", c.Name, money(owed), money(c.CreditLimit))
	}
	return nil
}

func money(v int64) string { return kernel.FormatVN(float64(v)) }

// ---------- quotes and orders ----------

func (s *Service) find(ctx context.Context, kind domain.Kind, id string) (*domain.Doc, error) {
	d, err := s.Doc(ctx, kind, id)
	if err == nil && d == nil {
		err = kernel.NotFound("")
	}
	return d, err
}

// keep returns the value when the list has it. A list in the settings may have changed since the document was
// written: what the document already says stays valid.
func keep(value string, list []string, before string) string {
	if value != "" && value == before || slices.Contains(list, value) {
		return value
	}
	return ""
}

// write saves a new quote or order, or changes one. from is the quote that an order is made of.
func (s *Service) write(ctx context.Context, d *domain.Doc, in DocInput, from *domain.Doc) error {
	cfg, isNew := s.Config.Get(), d.ID == ""
	if !isNew {
		if err := d.CanEdit(in.Rev); err != nil {
			return err
		}
	}
	before := d
	if from != nil {
		before = from
	}
	customer, err := s.Customer(ctx, in.CustomerID)
	if err != nil {
		return err
	}
	if customer == nil {
		return kernel.Invalid("Chọn %s.", s.label(cfg.Labels.Customer))
	}
	if !customer.Active && d.CustomerID != customer.ID {
		return kernel.Invalid("%s đã ngừng giao dịch.", cfg.Labels.Customer)
	}
	w, err := s.Stock.Warehouse(ctx, in.WarehouseID)
	if err != nil {
		return err
	}
	if w == nil || !w.Active {
		return kernel.Invalid("Chọn kho xuất hàng.")
	}
	ids := make([]string, len(in.Lines))
	for i, l := range in.Lines {
		ids[i] = l.ItemID
	}
	items, err := s.Goods(ctx, ids)
	if err != nil {
		return err
	}
	terms := make([]domain.LineTerms, len(in.Lines))
	for i, l := range in.Lines {
		terms[i] = domain.LineTerms{ItemID: l.ItemID, Code: items[l.ItemID].Code, Qty: l.Qty, UnitPrice: l.UnitPrice, Discount: l.DiscountPct, Note: l.Note}
	}
	if err := d.Price(terms, in.Discount, in.TaxRate, in.Fee, cfg.TaxRates, cfg.Labels.Fee, cfg.QuantityDecimals); err != nil {
		return err
	}
	var f kernel.Fields
	address, note, book := f.Text(in.Address, "Địa chỉ giao", 300), f.Text(in.Note, "Ghi chú", 1000), f.Text(in.BookID, "book_id", 60)
	if f.Err != nil {
		return f.Err
	}
	days := customer.TermDays
	if in.TermDays.Filled() {
		if days, err = termDays(in.TermDays); err != nil {
			return err
		}
	}
	if !isNew && d.CustomerID != customer.ID {
		paid, err := s.HasReceipts(ctx, d.ID, false)
		if err != nil {
			return err
		}
		if paid {
			return kernel.Invalid("Đơn đã thu tiền, không đổi được khách.")
		}
	}
	salesperson, channel := keep(in.Salesperson, cfg.Salespeople, before.Salesperson), keep(in.Channel, cfg.Channels, before.Channel)
	d.CustomerID, d.WarehouseID, d.Salesperson, d.Channel, d.Address, d.Note, d.BookID, d.TermDays = customer.ID, &w.ID, salesperson, channel, address, note, book, days
	d.OccurredAt = kernel.StampOr(in.OccurredAt)
	if d.Kind == domain.Quote {
		d.ValidUntil = cmp.Or(kernel.DayOr(in.ValidUntil), kernel.AddDays(cfg.Clock().Day(d.OccurredAt), cfg.QuoteValidDays))
	} else {
		d.ExpectedAt = kernel.DayOr(in.ExpectedAt)
	}
	if isNew {
		d.ID, d.CreatedAt, d.Status, d.Rev = kernel.NewID(), kernel.Now(), domain.Draft, 1
		if d.Number, err = s.Next(ctx, string(d.Kind)); err != nil {
			return err
		}
	} else {
		d.Rev++
	}
	return s.SaveDoc(ctx, d, isNew)
}

func (s *Service) SaveQuote(ctx context.Context, id string, in DocInput) (string, error) {
	err := s.Tx(ctx, func(ctx context.Context) (err error) {
		d := &domain.Doc{Kind: domain.Quote}
		if id != "" {
			if d, err = s.find(ctx, domain.Quote, id); err != nil {
				return err
			}
		}
		if err := s.write(ctx, d, in, nil); err != nil {
			return err
		}
		if id = d.ID; in.Action == "send" {
			d.Resend(kernel.Now())
			return s.SaveDocStatus(ctx, d)
		}
		return nil
	})
	return id, err
}

// SaveOrder writes an order and takes the next steps that were asked for: "confirm, deliver and collect" at the till
// is all or nothing.
func (s *Service) SaveOrder(ctx context.Context, id string, in DocInput) (string, error) {
	err := s.Tx(ctx, func(ctx context.Context) (err error) {
		confirms := in.Action == "confirm" || in.Action == "deliver"
		d := &domain.Doc{Kind: domain.Order}
		if id != "" {
			if d, err = s.find(ctx, domain.Order, id); err != nil {
				return err
			}
			if confirms && d.Status == domain.Confirmed { // the till may take over an order that has not left the warehouse yet
				rev := d.Rev
				if err := s.reopen(ctx, d); err != nil {
					return err
				}
				if in.Rev.Filled() && int(in.Rev.Float()) != rev {
					return domain.Stale()
				}
				in.Rev = kernel.Num{}
			}
		}
		if err := s.write(ctx, d, in, nil); err != nil {
			return err
		}
		id = d.ID
		if confirms {
			if err := s.step(ctx, d, func(now string) error { return d.Confirm(now) }); err != nil {
				return err
			}
		}
		at := cmp.Or(in.DeliveredAt, in.OccurredAt) // the till can finish an older order today
		if in.Action == "deliver" {
			if err := s.deliver(ctx, d, DeliverInput{OccurredAt: at}); err != nil {
				return err
			}
		}
		for _, pay := range in.Pay {
			if amount, err := pay.Amount.Money("Số tiền khách trả"); err != nil {
				return err
			} else if amount == 0 {
				continue
			}
			if !confirms {
				return kernel.Invalid("Xác nhận đơn trước khi thu tiền.")
			}
			if _, err := s.SaveReceipt(ctx, ReceiptInput{Kind: domain.Collect, CustomerID: d.CustomerID, OrderID: d.ID, Amount: pay.Amount, Method: pay.Method, Note: pay.Note, OccurredAt: at}); err != nil {
				return err
			}
		}
		if in.Action == "deliver" {
			if err := s.CheckLimit(ctx, d.CustomerID); err != nil {
				return err
			}
		}
		if in.Ship != nil {
			ship := *in.Ship
			ship.OrderID = d.ID
			_, err = s.Shipping.Ship(ctx, ship)
		}
		return err
	})
	return id, err
}

// step changes the status of a document and stores it.
func (s *Service) step(ctx context.Context, d *domain.Doc, change func(now string) error) error {
	if err := change(kernel.Now()); err != nil {
		return err
	}
	return s.SaveDocStatus(ctx, d)
}

func (s *Service) quoteStep(ctx context.Context, id string, change func(d *domain.Doc, now string) error) error {
	return s.docStep(ctx, domain.Quote, id, change)
}
func (s *Service) docStep(ctx context.Context, kind domain.Kind, id string, change func(d *domain.Doc, now string) error) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		d, err := s.find(ctx, kind, id)
		if err != nil {
			return err
		}
		return s.step(ctx, d, func(now string) error { return change(d, now) })
	})
}

func (s *Service) SendQuote(ctx context.Context, id string) error {
	return s.quoteStep(ctx, id, func(d *domain.Doc, now string) error { return d.Send(now) })
}
func (s *Service) RejectQuote(ctx context.Context, id, reason string) error {
	reason, err := kernel.Text(reason, "reason", 300)
	if err != nil {
		return err
	}
	return s.quoteStep(ctx, id, func(d *domain.Doc, now string) error { return d.Reject(reason, now) })
}

// AcceptQuote notes that the customer agreed, for a shop that keeps no orders here.
func (s *Service) AcceptQuote(ctx context.Context, id string) error {
	return s.quoteStep(ctx, id, func(d *domain.Doc, now string) error { return d.Agree(now) })
}

// ReopenQuote takes an answer of the customer back, as long as no order came of it.
func (s *Service) ReopenQuote(ctx context.Context, id string) error {
	return s.quoteStep(ctx, id, func(d *domain.Doc, now string) error {
		if d.Status != domain.Accepted && d.Status != domain.Rejected {
			return kernel.Invalid("Báo giá này đang mở.")
		}
		orders, err := s.OrdersOf(ctx, id)
		if err != nil {
			return err
		}
		for _, o := range orders {
			if o.Status != domain.Cancelled {
				return kernel.Invalid("Báo giá đã chuyển thành đơn %s.", o.Number)
			}
		}
		d.Resend(now)
		return nil
	})
}

// ConvertQuote makes an order from a quote, with the prices that were agreed on.
func (s *Service) ConvertQuote(ctx context.Context, id string) (orderID string, err error) {
	err = s.Tx(ctx, func(ctx context.Context) error {
		q, err := s.find(ctx, domain.Quote, id)
		if err != nil {
			return err
		}
		if err := q.Accept(kernel.Now()); err != nil {
			return err
		}
		orders, err := s.OrdersOf(ctx, id)
		if err != nil {
			return err
		}
		for _, o := range orders {
			if o.Status != domain.Cancelled {
				return kernel.Invalid("Báo giá đã chuyển thành đơn %s.", o.Number)
			}
		}
		in := DocInput{CustomerID: q.CustomerID, Salesperson: q.Salesperson, Channel: q.Channel, Address: q.Address, Note: q.Note, TermDays: kernel.N(float64(q.TermDays)),
			Discount: kernel.N(float64(q.Discount)), TaxRate: kernel.N(q.TaxRate), Fee: kernel.N(float64(q.Fee)), BookID: q.BookID}
		if q.WarehouseID != nil {
			in.WarehouseID = *q.WarehouseID
		}
		for _, l := range q.Lines {
			in.Lines = append(in.Lines, LineInput{l.ItemID, kernel.N(l.Qty), kernel.N(float64(l.UnitPrice)), kernel.N(l.DiscountPct), l.Note})
		}
		order := &domain.Doc{Kind: domain.Order, QuoteID: &q.ID}
		if err := s.write(ctx, order, in, q); err != nil {
			return err
		}
		orderID = order.ID
		return s.SaveDocStatus(ctx, q)
	})
	return orderID, err
}

func (s *Service) DeleteDraft(ctx context.Context, kind domain.Kind, id string) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		d, err := s.find(ctx, kind, id)
		if err != nil {
			return err
		}
		if d.Status != domain.Draft {
			return kernel.Invalid("Chỉ xóa được bản nháp.")
		}
		paid, err := s.HasReceipts(ctx, id, true)
		if err != nil {
			return err
		}
		issues, err := s.Issues(ctx, id, true)
		if err != nil {
			return err
		}
		if paid || len(issues) > 0 {
			return kernel.Invalid("Đơn đã có phiếu xuất hoặc phiếu thu, hãy hủy đơn thay vì xóa.")
		}
		if err := s.DeleteDoc(ctx, id); err != nil || d.QuoteID == nil {
			return err
		}
		orders, err := s.OrdersOf(ctx, *d.QuoteID)
		if err != nil || len(orders) > 0 {
			return err
		}
		return s.quoteStep(ctx, *d.QuoteID, func(q *domain.Doc, now string) error { q.Resend(now); return nil })
	})
}

func (s *Service) ConfirmOrder(ctx context.Context, id string) error {
	return s.docStep(ctx, domain.Order, id, func(d *domain.Doc, now string) error { return d.Confirm(now) })
}
func (s *Service) ReopenOrder(ctx context.Context, id string) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		d, err := s.find(ctx, domain.Order, id)
		if err != nil {
			return err
		}
		return s.reopen(ctx, d)
	})
}
func (s *Service) reopen(ctx context.Context, d *domain.Doc) error {
	issues, err := s.Issues(ctx, d.ID, false)
	if err != nil {
		return err
	}
	return s.step(ctx, d, func(now string) error { return d.Reopen(len(issues) > 0, now) })
}
func (s *Service) PickOrder(ctx context.Context, id string, in PickInput) error {
	return s.docStep(ctx, domain.Order, id, func(d *domain.Doc, _ string) error { return d.Pick(in.State) })
}

// CancelOrder puts everything back that has left the warehouse. Money already collected becomes credit of the customer.
func (s *Service) CancelOrder(ctx context.Context, id, reason string) error {
	reason, err := kernel.Text(reason, "reason", 300)
	if err != nil {
		return err
	}
	return s.Tx(ctx, func(ctx context.Context) error {
		d, err := s.find(ctx, domain.Order, id)
		if err != nil {
			return err
		}
		if err := d.Cancel(reason, kernel.Now()); err != nil {
			return err
		}
		if err := s.noReturns(ctx, id); err != nil {
			return err
		}
		issues, err := s.Issues(ctx, id, false)
		if err != nil {
			return err
		}
		for _, document := range issues {
			if err := s.Stock.CancelDocument(ctx, document); err != nil {
				return err
			}
		}
		return s.SaveDocStatus(ctx, d)
	})
}

func (s *Service) noReturns(ctx context.Context, orderID string) error {
	o, err := s.Standing(ctx, orderID)
	if err == nil && o != nil && len(o.Returns) > 0 {
		err = kernel.Invalid("Đơn đã có phiếu trả hàng %s, hãy hủy phiếu trả trước.", o.Returns[0].Number)
	}
	return err
}

func (s *Service) DeliverOrder(ctx context.Context, id string, in DeliverInput) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		d, err := s.find(ctx, domain.Order, id)
		if err != nil {
			return err
		}
		if err := s.deliver(ctx, d, in); err != nil {
			return err
		}
		return s.CheckLimit(ctx, d.CustomerID)
	})
}

// deliver makes the warehouse document for an order or a part of it.
func (s *Service) deliver(ctx context.Context, d *domain.Doc, in DeliverInput) error {
	if d.Status != domain.Confirmed {
		return kernel.Invalid("Xác nhận đơn trước khi xuất kho.")
	}
	cfg := s.Config.Get()
	o, err := s.Standing(ctx, d.ID)
	if err != nil {
		return err
	}
	out := stock.DocumentInput{Type: goods.Issue, WarehouseID: cmp.Or(in.WarehouseID, *d.WarehouseID), Reason: cfg.SaleIssueReason, Ref: d.Number, Note: in.Note, OccurredAt: in.OccurredAt, Complete: true}
	add := func(item string, qty float64) {
		out.Lines = append(out.Lines, stock.LineInput{ItemID: item, Qty: kernel.N(qty)})
	}
	if in.Lines == nil {
		for _, l := range d.Lines {
			if left := o.Left[l.ItemID]; left > 0 {
				add(l.ItemID, left)
			}
		}
	} else {
		ids := make([]string, len(d.Lines))
		for i, l := range d.Lines {
			ids[i] = l.ItemID
		}
		items, err := s.Goods(ctx, ids)
		if err != nil {
			return err
		}
		seen := map[string]bool{}
		for _, l := range in.Lines {
			item, ok := items[l.ItemID]
			switch {
			case !ok:
				return kernel.Invalid("Hàng không có trong đơn.")
			case l.Qty.Filled() && l.Qty.Float() == 0:
				continue
			case seen[item.ID]:
				return kernel.Invalid("%s bị lặp.", item.Code)
			}
			seen[item.ID] = true
			qty, err := l.Qty.Quantity(item.Code, cfg.QuantityDecimals)
			if err != nil {
				return err
			}
			if left := o.Left[item.ID]; qty > left {
				return kernel.Invalid("%s: chỉ còn %s chưa xuất.", item.Code, kernel.FormatNumber(left))
			}
			add(item.ID, qty)
		}
	}
	if len(out.Lines) == 0 {
		return kernel.Invalid("Không còn hàng để xuất.")
	}
	if out.Note == "" {
		customer, err := s.Customer(ctx, d.CustomerID)
		if err != nil {
			return err
		}
		out.Note = "Giao " + customer.Name
	}
	document, err := s.Stock.SaveDocument(ctx, "", out)
	if err != nil {
		return err
	}
	return s.LinkIssue(ctx, document, d.ID)
}

// ---------- goods that come back ----------

func (s *Service) SaveReturn(ctx context.Context, in ReturnInput) (string, error) {
	return s.TakeReturn(ctx, in, false)
}

// TakeReturn is used by the domain of parcels too: undelivered says that the customer never got the goods.
func (s *Service) TakeReturn(ctx context.Context, in ReturnInput, undelivered bool) (id string, err error) {
	err = s.Tx(ctx, func(ctx context.Context) error {
		cfg := s.Config.Get()
		d, err := s.find(ctx, domain.Order, in.OrderID)
		if err != nil {
			return err
		}
		o, err := s.Standing(ctx, d.ID)
		if err != nil {
			return err
		}
		if d.Status != domain.Confirmed || len(o.Deliveries) == 0 {
			return kernel.Invalid("Chỉ nhận trả hàng của đơn đã xuất kho.")
		}
		w, err := s.Stock.Warehouse(ctx, cmp.Or(in.WarehouseID, *d.WarehouseID))
		if err != nil {
			return err
		}
		if w == nil || !w.Active {
			return kernel.Invalid("Chọn kho nhận hàng trả.")
		}
		var f kernel.Fields
		r := &domain.Return{ID: kernel.NewID(), OrderID: d.ID, WarehouseID: w.ID, Salesperson: keep(in.Salesperson, cfg.Salespeople, ""), OccurredAt: kernel.StampOr(in.OccurredAt), CreatedAt: kernel.Now()}
		r.Reason = f.Required(in.Reason, "lý do trả hàng", 300)
		r.DeductionNote = f.Text(in.DeductionNote, "deduction_note", 300)
		r.Note = f.Text(in.Note, "Ghi chú", 1000)
		if f.Err != nil {
			return f.Err
		}
		ids := make([]string, len(in.Lines))
		for i, l := range in.Lines {
			ids[i] = l.ItemID
		}
		items, err := s.Goods(ctx, ids)
		if err != nil {
			return err
		}
		terms := make([]domain.ReturnTerms, len(in.Lines))
		for i, l := range in.Lines {
			terms[i] = domain.ReturnTerms{ItemID: l.ItemID, Code: items[l.ItemID].Code, Qty: l.Qty}
		}
		if err := r.Value(o, terms, in.Deduction, undelivered, cfg.QuantityDecimals); err != nil {
			return err
		}
		if r.Number, err = s.Next(ctx, "return"); err != nil {
			return err
		}
		if err := s.Store.SaveReturn(ctx, r); err != nil {
			return err
		}
		id = r.ID
		if err := s.moveReturn(ctx, r, r.OccurredAt, false); err != nil {
			return err
		}
		if in.Refund == nil || r.Total <= r.DebtOffset {
			return nil
		}
		_, err = s.saveReceipt(ctx, ReceiptInput{Kind: domain.Refund, CustomerID: d.CustomerID, ReturnID: r.ID, Amount: kernel.N(float64(r.Total - r.DebtOffset)), Method: in.Refund.Method,
			Note: "Hoàn tiền trả hàng " + r.Number, OccurredAt: r.OccurredAt}, true)
		return err
	})
	return id, err
}

func (s *Service) moveReturn(ctx context.Context, r *domain.Return, at string, undo bool) error {
	in := stock.TakeBack{WarehouseID: r.WarehouseID, OccurredAt: at, Undo: undo}
	for _, l := range r.Lines {
		in.Lines = append(in.Lines, stock.TakeBackLine{ItemID: l.ItemID, Qty: l.Qty, UnitCost: l.UnitCost})
	}
	moves, err := s.Stock.TakeBack(ctx, in)
	if err != nil {
		return err
	}
	return s.LinkReturnMoves(ctx, r.ID, moves)
}

func (s *Service) CancelReturn(ctx context.Context, id string) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		r, err := s.Return(ctx, id)
		if err != nil {
			return err
		}
		if r == nil {
			return kernel.NotFound("")
		}
		if r.Cancelled {
			return kernel.Invalid("Phiếu trả đã hủy.")
		}
		shipped, err := s.Shipping.FromShipment(ctx, id)
		if err != nil {
			return err
		}
		if shipped {
			return kernel.Invalid("Phiếu trả này được lập từ vận đơn hoàn về, không hủy riêng được.")
		}
		if err := s.moveReturn(ctx, r, kernel.Now(), true); err != nil {
			return err
		}
		refunds, err := s.RefundsOf(ctx, id)
		if err != nil {
			return err
		}
		if err := s.Store.CancelReturn(ctx, id); err != nil {
			return err
		}
		for _, r := range refunds {
			if err := s.Till.TakenBack(ctx, r); err != nil {
				return err
			}
		}
		return nil
	})
}

// ---------- money ----------

func (s *Service) SaveReceipt(ctx context.Context, in ReceiptInput) (string, error) {
	return s.saveReceipt(ctx, in, false)
}

// saveReceipt: withReturn is a refund given together with the return, which may not count as credit of the customer yet.
func (s *Service) saveReceipt(ctx context.Context, in ReceiptInput, withReturn bool) (id string, err error) {
	err = s.Tx(ctx, func(ctx context.Context) error {
		cfg := s.Config.Get()
		r := domain.Receipt{ID: kernel.NewID(), Kind: domain.Collect, CustomerID: in.CustomerID, Method: in.Method, OccurredAt: kernel.StampOr(in.OccurredAt), CreatedAt: kernel.Now()}
		if in.Kind == domain.Refund {
			r.Kind = domain.Refund
		}
		var err error
		if r.Amount, err = in.Amount.Money("Số tiền"); err != nil {
			return err
		}
		if r.Amount == 0 {
			return kernel.Invalid("Nhập số tiền.")
		}
		customer, err := s.Customer(ctx, in.CustomerID)
		if err != nil {
			return err
		}
		if customer == nil {
			return kernel.Invalid("Chọn %s.", s.label(cfg.Labels.Customer))
		}
		b, err := s.Books.Now(ctx)
		if err != nil {
			return err
		}
		credit := b.Accounts[customer.ID].Credit
		switch {
		case r.Kind == domain.Collect && in.OrderID != "":
			o := b.Orders[in.OrderID]
			if o == nil || o.CustomerID != customer.ID {
				return kernel.Invalid("Đơn không thuộc khách này.")
			}
			if o.Status != domain.Confirmed {
				return kernel.Invalid("Chỉ thu tiền cho đơn đã xác nhận.")
			}
			if left := o.Unpaid(); r.Amount > left {
				return kernel.Invalid("Đơn %s chỉ còn phải thu %s.", o.Number, money(left))
			}
			r.OrderID = &o.ID
		case r.Kind == domain.Refund && in.ReturnID != "":
			heads, err := s.ReturnHeads(ctx, in.ReturnID, ReturnFilter{})
			if err != nil {
				return err
			}
			if len(heads) == 0 {
				return kernel.NotFound("")
			}
			head := heads[0]
			left := head.pending(credit)
			if withReturn {
				left = head.Total - head.DebtOffset - head.Refunded
			}
			if head.CustomerID != customer.ID || r.Amount > left {
				return kernel.Invalid("Phiếu trả %s chỉ còn phải hoàn %s.", head.Number, money(left))
			}
			r.ReturnID = &head.ID
		case r.Kind == domain.Refund && r.Amount > credit:
			return kernel.Invalid("Khách chỉ còn dư %s để hoàn.", money(credit))
		}
		if r.Method == "" {
			r.Method = cfg.PaymentMethods[0]
		} else if !slices.Contains(cfg.PaymentMethods, r.Method) {
			return kernel.Invalid("Hình thức thanh toán \"%s\" không còn dùng, tải lại trang rồi chọn lại.", kernel.Clip(r.Method, 60))
		}
		if r.Note, err = kernel.Text(in.Note, "Ghi chú", 300); err != nil {
			return err
		}
		if r.ShiftID, err = s.Till.Shift(ctx); err != nil {
			return err
		}
		if r.Number, err = s.Next(ctx, r.Kind); err != nil {
			return err
		}
		id = r.ID
		return s.Store.SaveReceipt(ctx, r)
	})
	return id, err
}

func (s *Service) CancelReceipt(ctx context.Context, id string) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		r, err := s.Receipt(ctx, id)
		if err != nil {
			return err
		}
		if r.Cancelled {
			return kernel.Invalid("Phiếu đã hủy.")
		}
		if err := s.Store.CancelReceipt(ctx, id); err != nil {
			return err
		}
		return s.Till.TakenBack(ctx, r.Receipt)
	})
}
