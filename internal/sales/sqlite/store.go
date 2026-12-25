package sqlite

import (
	"context"
	"encoding/json"
	"strings"

	"flintsoftware.vn/flint-gara/internal/platform/database"
	"flintsoftware.vn/flint-gara/internal/platform/numbering"
	"flintsoftware.vn/flint-gara/internal/sales/app"
	"flintsoftware.vn/flint-gara/internal/sales/domain"
)

type Store struct {
	*database.DB
	Numbers numbering.Numbering
}

func list(ids []string) string {
	if ids == nil {
		ids = []string{}
	}
	raw, _ := json.Marshal(ids)
	return string(raw)
}
func marks(n int) string { return strings.TrimSuffix(strings.Repeat("?,", n), ",") }

var series = map[string]numbering.Series{
	"quote": {Table: "sales_docs"}, "order": {Table: "sales_docs"}, "collect": {Table: "receipts"}, "refund": {Table: "receipts"},
	"return": {Table: "sales_returns"}, "customer": {Table: "customers", Column: "code", Width: 4},
}

func (s Store) Next(ctx context.Context, kind string) (string, error) {
	n := series[kind]
	n.Key = kind
	if n.Column == "" {
		n.Column, n.Width = "number", 6
	}
	return s.Numbers.Next(ctx, n)
}

func (s Store) Goods(ctx context.Context, ids []string) (map[string]app.Goods, error) {
	rows, err := database.All[app.Goods](ctx, s.DB, "SELECT id,code,price FROM items WHERE id IN (SELECT value FROM json_each(?))", list(ids))
	out := make(map[string]app.Goods, len(rows))
	for _, r := range rows {
		out[r.ID] = r
	}
	return out, err
}

// ---------- customers ----------

const customerColumns = "id,code,name,contact,phone,email,tax_code,address,group_id,note,opening_receivable,credit_limit,term_days,active,created_at"

func (s Store) Customer(ctx context.Context, id string) (*domain.Customer, error) {
	return database.One[domain.Customer](ctx, s.DB, "SELECT "+customerColumns+" FROM customers WHERE id=?", id)
}
func (s Store) Customers(ctx context.Context) ([]domain.Customer, error) {
	return database.All[domain.Customer](ctx, s.DB, "SELECT "+customerColumns+" FROM customers ORDER BY code")
}
func (s Store) CustomerCodeTaken(ctx context.Context, code, exceptID string) (bool, error) {
	return database.Exists(ctx, s.DB, "SELECT 1 FROM customers WHERE code=? AND id<>?", code, exceptID)
}
func (s Store) CustomerLosesGroup(ctx context.Context, groups []string) (string, error) {
	name, err := database.One[string](ctx, s.DB, "SELECT name FROM customers WHERE group_id<>'' AND group_id NOT IN (SELECT value FROM json_each(?))", list(groups))
	if name == nil {
		return "", err
	}
	return *name, nil
}
func (s Store) SaveCustomer(ctx context.Context, c domain.Customer, isNew bool) error {
	args := []any{c.Code, c.Name, c.Contact, c.Phone, c.Email, c.TaxCode, c.Address, c.GroupID, c.Note, c.OpeningReceivable, c.CreditLimit, c.TermDays, c.Active, c.ID}
	query := "UPDATE customers SET code=?,name=?,contact=?,phone=?,email=?,tax_code=?,address=?,group_id=?,note=?,opening_receivable=?,credit_limit=?,term_days=?,active=? WHERE id=?"
	if isNew {
		query = "INSERT INTO customers(code,name,contact,phone,email,tax_code,address,group_id,note,opening_receivable,credit_limit,term_days,active,id,created_at) VALUES (" + marks(15) + ")"
		args = append(args, c.CreatedAt)
	}
	_, err := s.Exec(ctx, query, args...)
	return err
}

func (s Store) MoveCustomer(ctx context.Context, from, to string) error {
	for _, query := range []string{"UPDATE sales_docs SET customer_id=? WHERE customer_id=?", "UPDATE receipts SET customer_id=? WHERE customer_id=?", "DELETE FROM customers WHERE ?<>id AND id=?"} {
		if _, err := s.Exec(ctx, query, to, from); err != nil {
			return err
		}
	}
	return nil
}

// ---------- quotes and orders ----------

const docColumns = `s.id,s.kind,s.number,s.status,s.customer_id,s.warehouse_id,s.quote_id,s.salesperson,s.channel,s.address,s.note,s.occurred_at,s.valid_until,s.expected_at,
	s.term_days,s.subtotal,s.discount,s.tax_rate,s.tax,s.fee,s.total,s.reason,s.created_at,s.closed_at,s.picking,s.book_id,s.rev`

func (s Store) Doc(ctx context.Context, kind domain.Kind, id string) (*domain.Doc, error) {
	d, err := database.One[domain.Doc](ctx, s.DB, "SELECT "+docColumns+" FROM sales_docs s WHERE s.id=? AND s.kind=?", id, kind)
	if d == nil {
		return nil, err
	}
	d.Lines, err = database.All[domain.Line](ctx, s.DB, "SELECT item_id,qty,unit_price,discount_pct,amount,note FROM sales_lines WHERE doc_id=? ORDER BY id", id)
	return d, err
}

func (s Store) SaveDocStatus(ctx context.Context, d *domain.Doc) error {
	return s.saveHead(ctx, d, false)
}

func (s Store) saveHead(ctx context.Context, d *domain.Doc, isNew bool) error {
	args := []any{d.Status, d.CustomerID, d.WarehouseID, d.QuoteID, d.Salesperson, d.Channel, d.Address, d.Note, d.OccurredAt, d.ValidUntil, d.ExpectedAt,
		d.TermDays, d.Subtotal, d.Discount, d.TaxRate, d.Tax, d.Fee, d.Total, d.Reason, d.ClosedAt, d.Picking, d.BookID, d.Rev, d.ID}
	query := `UPDATE sales_docs SET status=?,customer_id=?,warehouse_id=?,quote_id=?,salesperson=?,channel=?,address=?,note=?,occurred_at=?,valid_until=?,expected_at=?,
		term_days=?,subtotal=?,discount=?,tax_rate=?,tax=?,fee=?,total=?,reason=?,closed_at=?,picking=?,book_id=?,rev=? WHERE id=?`
	if isNew {
		query = `INSERT INTO sales_docs(status,customer_id,warehouse_id,quote_id,salesperson,channel,address,note,occurred_at,valid_until,expected_at,
			term_days,subtotal,discount,tax_rate,tax,fee,total,reason,closed_at,picking,book_id,rev,id,kind,number,created_at) VALUES (` + marks(27) + ")"
		args = append(args, d.Kind, d.Number, d.CreatedAt)
	}
	_, err := s.Exec(ctx, query, args...)
	return err
}

func (s Store) SaveDoc(ctx context.Context, d *domain.Doc, isNew bool) error {
	if err := s.saveHead(ctx, d, isNew); err != nil {
		return err
	}
	if !isNew {
		if _, err := s.Exec(ctx, "DELETE FROM sales_lines WHERE doc_id=?", d.ID); err != nil {
			return err
		}
	}
	for _, l := range d.Lines {
		if _, err := s.Exec(ctx, "INSERT INTO sales_lines(doc_id,item_id,qty,unit_price,discount_pct,amount,note) VALUES (?,?,?,?,?,?,?)", d.ID, l.ItemID, l.Qty, l.UnitPrice, l.DiscountPct, l.Amount, l.Note); err != nil {
			return err
		}
	}
	return nil
}

func (s Store) DeleteDoc(ctx context.Context, id string) error {
	_, err := s.Exec(ctx, "DELETE FROM sales_docs WHERE id=?", id) // the lines go with it
	return err
}
func (s Store) OrdersOf(ctx context.Context, quoteID string) ([]app.DocRef, error) {
	return database.All[app.DocRef](ctx, s.DB, "SELECT id,number,status FROM sales_docs WHERE quote_id=? ORDER BY number", quoteID)
}
func (s Store) HasReceipts(ctx context.Context, orderID string, cancelledToo bool) (bool, error) {
	return database.Exists(ctx, s.DB, "SELECT 1 FROM receipts WHERE order_id=? AND (cancelled=0 OR ?)", orderID, cancelledToo)
}

func (s Store) LinkIssue(ctx context.Context, documentID, orderID string) error {
	_, err := s.Exec(ctx, "INSERT INTO order_issues(document_id,order_id) VALUES (?,?)", documentID, orderID)
	return err
}
func (s Store) Issues(ctx context.Context, orderID string, cancelledToo bool) ([]string, error) {
	return database.All[string](ctx, s.DB, "SELECT d.id FROM order_issues oi JOIN documents d ON d.id=oi.document_id WHERE oi.order_id=? AND (d.status='completed' OR ?) ORDER BY oi.rowid", orderID, cancelledToo)
}
func (s Store) OrderOfIssue(ctx context.Context, documentID string) (*app.DocRef, error) {
	return database.One[app.DocRef](ctx, s.DB, "SELECT s.id, s.number FROM order_issues oi JOIN sales_docs s ON s.id=oi.order_id WHERE oi.document_id=?", documentID)
}

// ---------- returns and receipts ----------

func (s Store) Return(ctx context.Context, id string) (*domain.Return, error) {
	head, err := database.One[struct {
		OrderID     string `json:"order_id"`
		WarehouseID string `json:"warehouse_id"`
		Cancelled   bool   `json:"cancelled"`
	}](ctx, s.DB, "SELECT order_id,warehouse_id,cancelled FROM sales_returns WHERE id=?", id)
	if head == nil {
		return nil, err
	}
	r := &domain.Return{ID: id, OrderID: head.OrderID, WarehouseID: head.WarehouseID, Cancelled: head.Cancelled}
	r.Lines, err = database.All[domain.ReturnLine](ctx, s.DB, "SELECT item_id,qty,amount,unit_cost FROM sales_return_lines WHERE return_id=? ORDER BY id", id)
	return r, err
}

func (s Store) SaveReturn(ctx context.Context, r *domain.Return) error {
	if _, err := s.Exec(ctx, "INSERT INTO sales_returns(id,number,order_id,warehouse_id,reason,note,goods,tax,deduction,deduction_note,total,debt_offset,salesperson,occurred_at,created_at) VALUES ("+marks(15)+")",
		r.ID, r.Number, r.OrderID, r.WarehouseID, r.Reason, r.Note, r.Goods, r.Tax, r.Deduction, r.DeductionNote, r.Total, r.DebtOffset, r.Salesperson, r.OccurredAt, r.CreatedAt); err != nil {
		return err
	}
	for _, l := range r.Lines {
		if _, err := s.Exec(ctx, "INSERT INTO sales_return_lines(return_id,item_id,qty,amount,unit_cost) VALUES (?,?,?,?,?)", r.ID, l.ItemID, l.Qty, l.Amount, l.UnitCost); err != nil {
			return err
		}
	}
	return nil
}
func (s Store) CancelReturn(ctx context.Context, id string) error {
	_, err := s.Exec(ctx, "UPDATE receipts SET cancelled=1 WHERE return_id=?", id)
	if err == nil {
		_, err = s.Exec(ctx, "UPDATE sales_returns SET cancelled=1 WHERE id=?", id)
	}
	return err
}
func (s Store) LinkReturnMoves(ctx context.Context, returnID string, ledgerIDs []int64) error {
	for _, id := range ledgerIDs {
		if _, err := s.Exec(ctx, "INSERT INTO return_moves(ledger_id,return_id) VALUES (?,?)", id, returnID); err != nil {
			return err
		}
	}
	return nil
}
func (s Store) SaveReceipt(ctx context.Context, r domain.Receipt) error {
	_, err := s.Exec(ctx, "INSERT INTO receipts(id,number,kind,customer_id,order_id,return_id,amount,method,note,occurred_at,created_at,shift_id) VALUES ("+marks(12)+")",
		r.ID, r.Number, r.Kind, r.CustomerID, r.OrderID, r.ReturnID, r.Amount, r.Method, r.Note, r.OccurredAt, r.CreatedAt, r.ShiftID)
	return err
}
func (s Store) RefundsOf(ctx context.Context, returnID string) ([]domain.Receipt, error) {
	return database.All[domain.Receipt](ctx, s.DB, "SELECT "+receiptColumns+" FROM receipts r WHERE r.return_id=? AND r.cancelled=0 ORDER BY r.number", returnID)
}
func (s Store) CancelReceipt(ctx context.Context, id string) error {
	_, err := s.Exec(ctx, "UPDATE receipts SET cancelled=1 WHERE id=?", id)
	return err
}

// ---------- what the books are made of ----------

type Ledger struct{ *database.DB }

func (l Ledger) LastChange(ctx context.Context) (int64, error) {
	n, err := database.One[int64](ctx, l.DB, "SELECT coalesce(max(id),0) FROM book_changes")
	if n == nil {
		return 0, err
	}
	return *n, nil
}
func (l Ledger) Changes(ctx context.Context, after int64) ([]app.Change, error) {
	return database.All[app.Change](ctx, l.DB, "SELECT id, order_id, customer_id FROM book_changes WHERE id>? ORDER BY id", after)
}
func (l Ledger) ForgetChanges(ctx context.Context, before int64) error {
	_, err := l.Exec(ctx, "DELETE FROM book_changes WHERE id<?", before)
	return err
}

func (l Ledger) Facts(ctx context.Context, orderIDs []string) ([]domain.Facts, error) {
	filter, args := "", []any{}
	if orderIDs != nil {
		filter, args = " AND s.id IN (SELECT value FROM json_each(?))", []any{list(orderIDs)}
	}
	heads, err := database.All[struct {
		ID          string        `json:"id"`
		Number      string        `json:"number"`
		CustomerID  string        `json:"customer_id"`
		WarehouseID *string       `json:"warehouse_id"`
		Status      domain.Status `json:"status"`
		OccurredAt  string        `json:"occurred_at"`
		TermDays    int           `json:"term_days"`
		Tax         int64         `json:"tax"`
		Fee         int64         `json:"fee"`
		Total       int64         `json:"total"`
	}](ctx, l.DB, "SELECT s.id,s.number,s.customer_id,s.warehouse_id,s.status,s.occurred_at,s.term_days,s.tax,s.fee,s.total FROM sales_docs s WHERE s.kind='order'"+filter, args...)
	if err != nil {
		return nil, err
	}
	out, at := make([]domain.Facts, len(heads)), make(map[string]*domain.Facts, len(heads))
	for i, h := range heads {
		out[i] = domain.Facts{ID: h.ID, Number: h.Number, CustomerID: h.CustomerID, Status: h.Status, OccurredAt: h.OccurredAt, TermDays: h.TermDays, Tax: h.Tax, Fee: h.Fee, Total: h.Total}
		if h.WarehouseID != nil {
			out[i].WarehouseID = *h.WarehouseID
		}
		at[h.ID] = &out[i]
	}
	lines, err := database.All[struct {
		OrderID string  `json:"order_id"`
		ItemID  string  `json:"item_id"`
		Qty     float64 `json:"qty"`
		Amount  int64   `json:"amount"`
	}](ctx, l.DB, "SELECT l.doc_id AS order_id, l.item_id, l.qty, l.amount FROM sales_lines l JOIN sales_docs s ON s.id=l.doc_id WHERE s.kind='order'"+filter+" ORDER BY l.id", args...)
	if err != nil {
		return nil, err
	}
	for _, x := range lines {
		o := at[x.OrderID]
		o.Lines = append(o.Lines, domain.FactLine{ItemID: x.ItemID, Qty: x.Qty, Amount: x.Amount})
	}
	issues, err := database.All[struct {
		OrderID     string  `json:"order_id"`
		DocumentID  string  `json:"document_id"`
		Number      string  `json:"number"`
		OccurredAt  string  `json:"occurred_at"`
		WarehouseID string  `json:"warehouse_id"`
		ItemID      string  `json:"item_id"`
		Qty         float64 `json:"qty"`
		UnitCost    int64   `json:"unit_cost"`
	}](ctx, l.DB, `SELECT oi.order_id, d.id AS document_id, d.number, d.occurred_at, d.warehouse_id, dl.item_id, dl.qty, dl.unit_cost
		FROM sales_docs s JOIN order_issues oi ON oi.order_id=s.id JOIN documents d ON d.id=oi.document_id JOIN document_lines dl ON dl.document_id=d.id
		WHERE d.status='completed'`+filter+" ORDER BY d.occurred_at, d.number, dl.id", args...)
	if err != nil {
		return nil, err
	}
	for _, x := range issues {
		if o := at[x.OrderID]; o != nil {
			o.Issues = append(o.Issues, domain.Issue{DocumentID: x.DocumentID, Number: x.Number, OccurredAt: x.OccurredAt, WarehouseID: x.WarehouseID, ItemID: x.ItemID, Qty: x.Qty, UnitCost: x.UnitCost})
		}
	}
	back, err := database.All[struct {
		OrderID    string  `json:"order_id"`
		ID         string  `json:"id"`
		Number     string  `json:"number"`
		OccurredAt string  `json:"occurred_at"`
		Reason     string  `json:"reason"`
		Goods      int64   `json:"goods"`
		Tax        int64   `json:"tax"`
		Deduction  int64   `json:"deduction"`
		Total      int64   `json:"total"`
		ItemID     string  `json:"item_id"`
		Qty        float64 `json:"qty"`
		UnitCost   int64   `json:"unit_cost"`
	}](ctx, l.DB, `SELECT r.order_id, r.id, r.number, r.occurred_at, r.reason, r.goods, r.tax, r.deduction, r.total, rl.item_id, rl.qty, rl.unit_cost
		FROM sales_returns r JOIN sales_docs s ON s.id=r.order_id JOIN sales_return_lines rl ON rl.return_id=r.id
		WHERE r.cancelled=0`+filter+" ORDER BY r.occurred_at, r.number, rl.id", args...)
	for _, x := range back {
		o := at[x.OrderID]
		if n := len(o.Returns); n == 0 || o.Returns[n-1].ID != x.ID {
			o.Returns = append(o.Returns, domain.ReturnFact{ID: x.ID, Number: x.Number, OccurredAt: x.OccurredAt, Reason: x.Reason, Goods: x.Goods, Tax: x.Tax, Deduction: x.Deduction, Total: x.Total})
		}
		r := &o.Returns[len(o.Returns)-1]
		r.Lines = append(r.Lines, domain.ReturnedLine{ItemID: x.ItemID, Qty: x.Qty, UnitCost: x.UnitCost})
	}
	return out, err
}

func (l Ledger) Openings(ctx context.Context, customerIDs []string) (map[string]int64, error) {
	rows, err := database.All[struct {
		ID      string `json:"id"`
		Opening int64  `json:"opening_receivable"`
	}](ctx, l.DB, "SELECT id, opening_receivable FROM customers WHERE ? OR id IN (SELECT value FROM json_each(?))", customerIDs == nil, list(customerIDs))
	out := make(map[string]int64, len(rows))
	for _, r := range rows {
		out[r.ID] = r.Opening
	}
	return out, err
}

func (l Ledger) Money(ctx context.Context, customerIDs []string) (map[string][]domain.Money, error) {
	rows, err := database.All[struct {
		CustomerID string `json:"customer_id"`
		domain.Money
	}](ctx, l.DB, "SELECT customer_id,order_id,kind,amount,occurred_at FROM receipts WHERE cancelled=0 AND (? OR customer_id IN (SELECT value FROM json_each(?))) ORDER BY rowid", customerIDs == nil, list(customerIDs))
	out := map[string][]domain.Money{}
	for _, r := range rows {
		out[r.CustomerID] = append(out[r.CustomerID], r.Money)
	}
	return out, err
}
