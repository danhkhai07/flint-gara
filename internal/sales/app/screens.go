package app

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	stock "flintsoftware.vn/flint-gara/internal/inventory/app"
	"flintsoftware.vn/flint-gara/internal/kernel"
	"flintsoftware.vn/flint-gara/internal/sales/domain"
)

// ---------- lists of quotes and orders ----------

// facts is what a list needs to count, filter and colour a document.
func facts(e DocEntry, o *domain.Standing, today string) (stage domain.Stage, payment domain.Payment, returned string, late int) {
	if e.Kind == domain.Quote {
		return (&domain.Doc{Status: e.Status, ValidUntil: e.ValidUntil}).Stage(today), "", "", 0
	}
	return o.Stage, o.Payment(), o.ReturnedShare(), o.LateDays
}

func row(h DocHead, o *domain.Standing, today string) DocRow {
	r := DocRow{DocHead: h}
	r.Stage, r.Payment, r.Returned, r.LateDays = facts(DocEntry{Kind: h.Kind, Status: h.Status, ValidUntil: h.ValidUntil}, o, today)
	if o != nil {
		r.Billed, r.Paid, r.Outstanding, r.Due, r.Revenue, r.Cost, r.ReturnedTotal, r.Net = o.Billed, o.Paid, o.Outstanding, o.Due, o.Revenue, o.Cost, o.ReturnedTotal, o.Net
		if h.Status != domain.Cancelled {
			r.Remaining = o.Unpaid()
		}
	}
	return r
}

func matches(query string, texts map[string]string, customerID string, own ...string) bool {
	return kernel.Matches(query, strings.Join(own, " ")) || strings.Contains(texts[customerID], kernel.Fold(query))
}

// Docs lists quotes or orders in two steps: a narrow look at all of them for the counts and filters, then the full
// rows of the page on screen.
func (s *Service) Docs(ctx context.Context, kind domain.Kind, f DocFilter) (*DocList, error) {
	b, err := s.Books.Now(ctx)
	if err != nil {
		return nil, err
	}
	entries, err := s.DocIndex(ctx, kind, f)
	if err != nil {
		return nil, err
	}
	texts := map[string]string{}
	query := strings.TrimSpace(f.Query)
	if query != "" {
		if texts, err = s.SearchTexts(ctx); err != nil {
			return nil, err
		}
	}
	see, err := s.Sight.Of(ctx)
	if err != nil {
		return nil, err
	}
	today := s.Config.Get().Clock().Today()
	out, ids := &DocList{Stages: map[string]int{"all": 0, "returned": 0}}, []string{}
	for _, e := range entries {
		if !see(e.CustomerID) || query != "" && !matches(query, texts, e.CustomerID, e.Number, e.Note) {
			continue
		}
		o := b.Orders[e.ID]
		stage, payment, returned, late := facts(e, o, today)
		if f.Payment == "late" && late == 0 || f.Payment != "" && f.Payment != "late" && string(payment) != f.Payment {
			continue
		}
		out.Stages["all"]++
		out.Stages[string(stage)]++
		if returned != "" {
			out.Stages["returned"]++
		}
		show := true
		switch f.Stage {
		case "":
		case "open":
			show = stage == domain.Stage(domain.Confirmed) || stage == domain.Partial
		case "returned":
			show = returned != ""
		case "returnable":
			show = o != nil && o.Billed+o.ReturnedTotal > 0 && returned != "all"
		default:
			show = string(stage) == f.Stage
		}
		if !show {
			continue
		}
		ids = append(ids, e.ID)
		if stage == domain.Stage(domain.Cancelled) || stage == domain.Stage(domain.Rejected) || stage == domain.Stage(domain.Draft) {
			continue
		}
		if o != nil {
			out.Total, out.Outstanding = out.Total+o.Net, out.Outstanding+o.Outstanding
		} else {
			out.Total += e.Total
		}
	}
	out.Count = len(ids)
	out.Rows, err = s.rows(ctx, b, cut(ids, f.Page), today)
	return out, err
}

func (s *Service) rows(ctx context.Context, b *Books, ids []string, today string) ([]DocRow, error) {
	heads, err := s.DocHeads(ctx, ids)
	if err != nil {
		return nil, err
	}
	goods, err := s.DocPeeks(ctx, ids)
	if err != nil {
		return nil, err
	}
	images, err := s.Stock.Images(ctx)
	out := make([]DocRow, len(ids))
	for i, id := range ids {
		out[i] = row(heads[id], b.Orders[id], today)
		out[i].Peek = peek(goods[id], images)
	}
	return out, err
}

func peek(list []ItemPeek, images map[string]string) Peek {
	out := Peek{Goods: []Picture{}, LineCount: len(list)}
	for _, g := range list[:min(3, len(list))] {
		out.Goods = append(out.Goods, Picture{g.Name, images[g.ID]})
	}
	return out
}

func (s *Service) DocView(ctx context.Context, kind domain.Kind, id string) (*DocView, error) {
	d, err := s.find(ctx, kind, id)
	if err != nil {
		return nil, err
	}
	if err := s.Sight.Look(ctx, d.CustomerID); err != nil {
		return nil, err
	}
	b, err := s.Books.Now(ctx)
	if err != nil {
		return nil, err
	}
	cfg := s.Config.Get()
	rows, err := s.rows(ctx, b, []string{id}, cfg.Clock().Today())
	if err != nil {
		return nil, err
	}
	customer, err := s.Customer(ctx, d.CustomerID)
	if err != nil {
		return nil, err
	}
	stored, err := s.LinesOf(ctx, d)
	if err != nil {
		return nil, err
	}
	images, err := s.Stock.Images(ctx)
	if err != nil {
		return nil, err
	}
	out := &DocView{DocRow: rows[0], Customer: s.customerRow(*customer, b), Lines: make([]DocLine, len(stored))}
	o, reserved, p, warehouse := b.Orders[id], b.Reserved(cfg.QuantityDecimals), cfg.QuantityDecimals, ""
	if d.WarehouseID != nil {
		warehouse = *d.WarehouseID
	}
	for i, l := range stored {
		line := DocLine{StoredLine: l, Image: images[l.ItemID]}
		if o != nil {
			line.Delivered, line.Returned = o.Delivered[l.ItemID], o.ReturnedQty[l.ItemID]
			if o.WeightAll > 0 {
				line.ReturnValue = float64(d.Total-d.Fee) * o.Weight[l.ItemID] / o.WeightAll
			}
		}
		line.Returnable, line.Left = p.Round(line.Delivered-line.Returned), p.Round(l.Qty-line.Delivered)
		line.Available = l.Stock - reserved[[2]string{l.ItemID, warehouse}]
		if d.Status == domain.Confirmed { // what this order reserved is there for this order
			line.Available += line.Left
		}
		line.Available = p.Round(line.Available)
		out.Lines[i] = line
	}
	if kind == domain.Quote {
		out.Orders, err = s.OrdersOf(ctx, id)
		return out, err
	}
	warehouses, err := s.Stock.Warehouses(ctx)
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	for _, w := range warehouses {
		names[w.ID] = w.Name
	}
	for _, x := range o.Deliveries {
		out.Deliveries = append(out.Deliveries, DeliveryView{x, names[x.WarehouseID]})
	}
	for _, r := range o.Returns {
		out.Returns = append(out.Returns, ReturnRef{r.ID, r.Number, r.OccurredAt, r.Total, r.Reason})
	}
	if out.Receipts, err = s.ReceiptsOf(ctx, id, ""); err != nil {
		return nil, err
	}
	if out.Shipments, err = s.Shipping.ShipmentsOf(ctx, id); err != nil || d.QuoteID == nil {
		return out, err
	}
	quote, err := s.Doc(ctx, domain.Quote, *d.QuoteID)
	if quote != nil {
		out.Quote = &DocRef{ID: quote.ID, Number: quote.Number}
	}
	return out, err
}

// ---------- returns and receipts ----------

func (s *Service) Returns(ctx context.Context, f ReturnFilter) (*ReturnList, error) {
	b, err := s.Books.Now(ctx)
	if err != nil {
		return nil, err
	}
	heads, err := s.ReturnHeads(ctx, "", f)
	if err != nil {
		return nil, err
	}
	see, err := s.Sight.Of(ctx)
	if err != nil {
		return nil, err
	}
	out, owed := &ReturnList{Rows: []ReturnRow{}}, map[string]int64{}
	query := strings.TrimSpace(f.Query)
	for _, h := range heads {
		if !see(h.CustomerID) || query != "" && !kernel.Matches(query, h.Number+" "+h.OrderNumber+" "+h.CustomerName+" "+h.CustomerPhone+" "+strings.ReplaceAll(h.CustomerPhone, " ", "")+" "+h.Reason) {
			continue
		}
		credit := b.Accounts[h.CustomerID].Credit
		r := ReturnRow{ReturnHead: h, Pending: h.pending(credit)}
		if f.State == "pending" && r.Pending == 0 || f.State == "cancelled" && !r.Cancelled || f.State != "" && f.State != "pending" && f.State != "cancelled" && (r.Cancelled || r.Pending > 0) {
			continue
		}
		out.Rows = append(out.Rows, r)
		if !r.Cancelled {
			out.Total += r.Total
			owed[h.CustomerID] = min(owed[h.CustomerID]+r.Pending, credit) // several returns share one credit
		}
	}
	for _, v := range owed {
		out.Pending += v
	}
	out.Count = len(out.Rows)
	out.Rows = cut(out.Rows, Page{})
	ids := make([]string, len(out.Rows))
	for i, r := range out.Rows {
		ids[i] = r.ID
	}
	goods, err := s.ReturnPeeks(ctx, ids)
	if err != nil {
		return nil, err
	}
	images, err := s.Stock.Images(ctx)
	for i := range out.Rows {
		p := peek(goods[out.Rows[i].ID], images)
		out.Rows[i].Items, out.Rows[i].LineCount = p.Goods, p.LineCount
	}
	return out, err
}

func (s *Service) ReturnView(ctx context.Context, id string) (*ReturnView, error) {
	heads, err := s.ReturnHeads(ctx, id, ReturnFilter{})
	if err != nil {
		return nil, err
	}
	if len(heads) == 0 {
		return nil, kernel.NotFound("")
	}
	if err := s.Sight.Look(ctx, heads[0].CustomerID); err != nil {
		return nil, err
	}
	b, err := s.Books.Now(ctx)
	if err != nil {
		return nil, err
	}
	out := &ReturnView{ReturnHead: heads[0], Pending: heads[0].pending(b.Accounts[heads[0].CustomerID].Credit)}
	if out.Lines, err = s.ReturnLines(ctx, id); err != nil {
		return nil, err
	}
	images, err := s.Stock.Images(ctx)
	if err != nil {
		return nil, err
	}
	for i := range out.Lines {
		out.Lines[i].Image = images[out.Lines[i].ItemID]
	}
	out.Receipts, err = s.ReceiptsOf(ctx, "", id)
	return out, err
}

func (s *Service) Receipts(ctx context.Context, f ReceiptFilter) (*ReceiptList, error) {
	rows, err := s.ReceiptIndex(ctx, f)
	if err != nil {
		return nil, err
	}
	see, err := s.Sight.Of(ctx)
	if err != nil {
		return nil, err
	}
	rows = slices.DeleteFunc(rows, func(r ReceiptRow) bool { return !see(r.CustomerID) })
	if query := strings.TrimSpace(f.Query); query != "" {
		texts, err := s.SearchTexts(ctx)
		if err != nil {
			return nil, err
		}
		text := func(v *string) string {
			if v == nil {
				return ""
			}
			return *v
		}
		rows = slices.DeleteFunc(rows, func(r ReceiptRow) bool {
			return !matches(query, texts, r.CustomerID, r.Number, text(r.OrderNumber), text(r.ReturnNumber), r.Note)
		})
	}
	out := &ReceiptList{Count: len(rows)}
	for _, r := range rows {
		switch {
		case r.Cancelled:
		case r.Kind == domain.Collect:
			out.Collected += r.Amount
		default:
			out.Refunded += r.Amount
		}
	}
	out.Rows = cut(rows, f.Page)
	return out, nil
}

func (s *Service) Receipt(ctx context.Context, id string) (*ReceiptRow, error) {
	r, err := s.ReceiptRow(ctx, id)
	if err == nil && r == nil {
		err = kernel.NotFound("")
	}
	if err != nil {
		return nil, err
	}
	return r, s.Sight.Look(ctx, r.CustomerID)
}

// ---------- the warehouse as the shop sees it ----------

func (s *Service) Sellable(ctx context.Context, f stock.StockFilter) ([]Sellable, error) {
	b, err := s.Books.Now(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.Stock.Stock(ctx, f)
	if err != nil {
		return nil, err
	}
	sold, err := s.SoldSince(ctx, kernel.Stamp(time.Now().AddDate(0, 0, -30)))
	if err != nil {
		return nil, err
	}
	images, err := s.Stock.Images(ctx)
	p := s.Config.Get().QuantityDecimals
	reserved, out := b.Reserved(p), make([]Sellable, len(rows))
	for i, r := range rows {
		held := reserved[[2]string{r.ID, f.Warehouse}]
		out[i] = Sellable{StockRow: r, Barcode: r.Barcode, Image: images[r.ID], Sold: sold[r.ID], Reserved: held, Available: p.Round(r.Qty - held)}
	}
	return out, err
}

// ItemDetail names the returns behind movements that have no warehouse document.
func (s *Service) ItemDetail(ctx context.Context, id string) (*ItemDetail, error) {
	item, err := s.Stock.ItemDetail(ctx, id)
	if err != nil {
		return nil, err
	}
	images, err := s.Stock.Images(ctx)
	if err != nil {
		return nil, err
	}
	returns, err := s.ReturnsByMove(ctx, id)
	item.Image = images[id]
	out, returned := &ItemDetail{ItemView: item.ItemView, Balances: item.Balances, Ledger: make([]LedgerEntry, len(item.Ledger))}, "customer_return"
	for i, l := range item.Ledger {
		e := LedgerEntry{LedgerEntry: l, Number: l.Number}
		if l.Type != nil {
			kind := string(*l.Type)
			e.Type = &kind
		}
		if r, ok := returns[l.ID]; ok {
			e.Type, e.Number, e.ReturnID = &returned, &r.Number, r.ID
		}
		out.Ledger[i] = e
	}
	return out, err
}

func (s *Service) DocumentView(ctx context.Context, id string) (*DocumentView, error) {
	d, err := s.Stock.DocumentView(ctx, id)
	if err != nil {
		return nil, err
	}
	images, err := s.Stock.Images(ctx)
	if err != nil {
		return nil, err
	}
	for i := range d.Lines {
		d.Lines[i].Image = images[d.Lines[i].ItemID]
	}
	order, err := s.OrderOfIssue(ctx, id)
	return &DocumentView{*d, order}, err
}

// ---------- the first page ----------

func (s *Service) Overview(ctx context.Context) (*Overview, error) {
	b, err := s.Books.Now(ctx)
	if err != nil {
		return nil, err
	}
	clock := s.Config.Get().Clock()
	today := clock.Today()
	month, monthDay := today[:7], today[8:]
	lastMonth := kernel.AddDays(month+"-01", -1)[:7]
	first := kernel.AddDays(today, -29)
	out := &Overview{Today: today, ToDeliver: []DocRow{}, Late: []LateCustomer{}, TopCustomers: []TopCustomer{}}

	hasDocs, hasItems, err := s.Used(ctx)
	if err != nil {
		return nil, err
	}
	out.Unused, out.HasItems = !hasDocs, hasItems

	earned, collected, byCustomer := map[string]int64{}, map[string]int64{}, map[string]int64{}
	count := func(o *domain.Standing, at string, revenue, cost int64) {
		day := clock.Day(at)
		if day >= first {
			earned[day] += revenue
			byCustomer[o.CustomerID] += revenue
		}
		if day[:7] == month {
			out.Revenue, out.Profit = out.Revenue+revenue, out.Profit+revenue-cost
		} else if day[:7] == lastMonth && day[8:] <= monthDay {
			out.RevenueBefore += revenue
		}
	}
	open := []string{}
	for _, o := range b.Orders {
		for _, d := range o.Deliveries {
			count(o, d.OccurredAt, d.Revenue, d.Cost)
		}
		for _, r := range o.Returns {
			count(o, r.OccurredAt, -r.Revenue, -r.Cost)
		}
		if o.Stage == domain.Stage(domain.Confirmed) || o.Stage == domain.Partial {
			open = append(open, o.ID)
		}
	}
	since := clock.Start(min(first, month+"-01"))
	receipts, err := s.MoneySince(ctx, since)
	if err != nil {
		return nil, err
	}
	for _, r := range receipts {
		day, amount := clock.Day(r.OccurredAt), r.Amount
		if r.Kind == domain.Refund {
			amount = -amount
		}
		collected[day] += amount
		if day[:7] == month {
			out.Collected += amount
		}
	}
	for i := range 30 {
		day := kernel.AddDays(first, i)
		out.Flows = append(out.Flows, DayFlow{day, earned[day], collected[day]})
	}

	customers, err := s.CustomerRows(ctx)
	if err != nil {
		return nil, err
	}
	for _, c := range customers {
		out.Receivable, out.Overdue = out.Receivable+max(0, c.Receivable), out.Overdue+c.Overdue
		if c.Overdue > 0 {
			out.Late = append(out.Late, LateCustomer{c.ID, c.Name, c.Overdue, c.LateDays})
		}
		if v, ok := byCustomer[c.ID]; ok {
			out.TopCustomers = append(out.TopCustomers, TopCustomer{c.ID, c.Name, v})
		}
	}
	slices.SortStableFunc(out.Late, func(x, y LateCustomer) int { return cmp.Compare(y.Overdue, x.Overdue) })
	slices.SortStableFunc(out.TopCustomers, func(x, y TopCustomer) int { return cmp.Compare(y.Revenue, x.Revenue) })
	out.Late, out.TopCustomers = out.Late[:min(6, len(out.Late))], out.TopCustomers[:min(5, len(out.TopCustomers))]

	if out.ToDeliver, err = s.rows(ctx, b, open, today); err != nil {
		return nil, err
	}
	slices.SortFunc(out.ToDeliver, func(x, y DocRow) int {
		return cmp.Or(cmp.Compare(cmp.Or(x.ExpectedAt, "9999"), cmp.Or(y.ExpectedAt, "9999")), cmp.Compare(x.Number, y.Number))
	})
	if out.Shipping, err = s.Shipping.OnTheWay(ctx); err != nil {
		return nil, err
	}
	out.Shipping = out.Shipping[:min(6, len(out.Shipping))]
	quotes, err := s.DocIndex(ctx, domain.Quote, DocFilter{})
	if err != nil {
		return nil, err
	}
	for _, q := range quotes {
		if stage, _, _, _ := facts(q, nil, today); stage == domain.Stage(domain.Sent) {
			out.OpenQuotes, out.OpenQuotesValue = out.OpenQuotes+1, out.OpenQuotesValue+q.Total
		}
	}
	if out.TopItems, err = s.Reports.TopItems(ctx, clock.Start(first)); err != nil {
		return nil, err
	}
	images, err := s.Stock.Images(ctx)
	if err != nil {
		return nil, err
	}
	for i := range out.TopItems {
		out.TopItems[i].Image = images[out.TopItems[i].ID]
	}
	orders, err := s.DocIndex(ctx, domain.Order, DocFilter{})
	if err != nil {
		return nil, err
	}
	recent := []string{}
	for _, o := range orders[:min(6, len(orders))] {
		recent = append(recent, o.ID)
	}
	out.Recent, err = s.rows(ctx, b, recent, today)
	return out, err
}

// ---------- files for Excel ----------

var stageNames = map[domain.Stage]string{"draft": "Nháp", "confirmed": "Chờ xuất kho", "partial": "Xuất một phần", "delivered": "Đã giao đủ", "cancelled": "Đã hủy"}

func (s *Service) OrdersCSV(ctx context.Context, f DocFilter) (string, error) {
	f.Page = Page{All: true}
	list, err := s.Docs(ctx, domain.Order, f)
	if err != nil {
		return "", err
	}
	cfg := s.Config.Get()
	lines := []string{kernel.CSVRow("Số đơn", "Ngày", "Khách", "SĐT", "Nhân viên", "Kênh", "Trạng thái", "Tiền hàng", "Giảm giá", "VAT", cfg.Labels.Fee, "Tổng", "Khách trả hàng", "Đã thu", "Còn phải thu")}
	for _, d := range list.Rows {
		lines = append(lines, kernel.CSVRow(d.Number, cfg.Clock().Day(d.OccurredAt), d.CustomerName, d.CustomerPhone, d.Salesperson, d.Channel, stageNames[d.Stage], d.Subtotal, d.Discount, d.Tax, d.Fee, d.Total, d.ReturnedTotal, d.Paid, d.Remaining))
	}
	return "\uFEFF" + strings.Join(lines, "\n"), nil
}

func (s *Service) DebtsCSV(ctx context.Context) (string, error) {
	rows, err := s.CustomerRows(ctx)
	if err != nil {
		return "", err
	}
	lines := []string{kernel.CSVRow("Mã", "Khách", "SĐT", "Nhóm", "Nợ hiện tại", "Nợ đầu kỳ còn lại", "Chưa đến hạn", "Quá hạn 1-30 ngày", "Quá hạn 31-60 ngày", "Quá hạn trên 60 ngày", "Khách trả trước", "Hạn mức nợ")}
	for _, c := range rows {
		if c.Receivable == 0 {
			continue
		}
		var limit any
		if c.CreditLimit > 0 {
			limit = c.CreditLimit
		}
		lines = append(lines, kernel.CSVRow(c.Code, c.Name, c.Phone, c.Group, c.Receivable, c.Aging.Opening, c.Aging.Current, c.Aging.D30, c.Aging.D60, c.Aging.Over, c.Credit+c.Deposits, limit))
	}
	return "\uFEFF" + strings.Join(lines, "\n"), nil
}
