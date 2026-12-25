package sqlite

import (
	"context"
	"strings"

	"flintsoftware.vn/flint-gara/internal/kernel"
	"flintsoftware.vn/flint-gara/internal/platform/database"
	"flintsoftware.vn/flint-gara/internal/sales/app"
	"flintsoftware.vn/flint-gara/internal/sales/domain"
)

type Reports struct{ *database.DB }

// where collects the conditions of a list. Empty values ask for nothing.
type where struct {
	conditions []string
	args       []any
}

func (w *where) add(condition, value string) {
	if value != "" {
		w.conditions, w.args = append(w.conditions, condition), append(w.args, value)
	}
}
func (w *where) String() string {
	return strings.Join(append([]string{"1=1"}, w.conditions...), " AND ")
}

func (r Reports) DocIndex(ctx context.Context, kind domain.Kind, f app.DocFilter) ([]app.DocEntry, error) {
	var w where
	w.add("s.kind=?", string(kind))
	w.add("s.customer_id=?", f.Customer)
	w.add("s.warehouse_id=?", f.Warehouse)
	w.add("s.salesperson=?", f.Salesperson)
	w.add("s.channel=?", f.Channel)
	w.add("s.occurred_at>=?", f.From)
	w.add("s.occurred_at<?", f.To)
	return database.All[app.DocEntry](ctx, r.DB, "SELECT s.id, s.kind, s.number, s.customer_id, s.status, s.valid_until, s.total, s.note FROM sales_docs s WHERE "+w.String()+" ORDER BY s.occurred_at DESC, s.number DESC", w.args...)
}

func (r Reports) DocHeads(ctx context.Context, ids []string) (map[string]app.DocHead, error) {
	rows, err := database.All[app.DocHead](ctx, r.DB, "SELECT "+docColumns+`, c.name AS customer_name, c.code AS customer_code, c.phone AS customer_phone, w.name AS warehouse_name
		FROM sales_docs s JOIN customers c ON c.id=s.customer_id LEFT JOIN warehouses w ON w.id=s.warehouse_id WHERE s.id IN (SELECT value FROM json_each(?))`, list(ids))
	out := make(map[string]app.DocHead, len(rows))
	for _, d := range rows {
		out[d.ID] = d
	}
	return out, err
}

func (r Reports) peeks(ctx context.Context, table, key string, ids []string) (map[string][]app.ItemPeek, error) {
	rows, err := database.All[app.ItemPeek](ctx, r.DB, "SELECT l."+key+" AS doc, i.id, i.name FROM "+table+" l JOIN items i ON i.id=l.item_id WHERE l."+key+" IN (SELECT value FROM json_each(?)) ORDER BY l.id", list(ids))
	out := map[string][]app.ItemPeek{}
	for _, l := range rows {
		out[l.Doc] = append(out[l.Doc], l)
	}
	return out, err
}
func (r Reports) DocPeeks(ctx context.Context, ids []string) (map[string][]app.ItemPeek, error) {
	return r.peeks(ctx, "sales_lines", "doc_id", ids)
}
func (r Reports) ReturnPeeks(ctx context.Context, ids []string) (map[string][]app.ItemPeek, error) {
	return r.peeks(ctx, "sales_return_lines", "return_id", ids)
}

func (r Reports) LinesOf(ctx context.Context, d *domain.Doc) ([]app.StoredLine, error) {
	return database.All[app.StoredLine](ctx, r.DB, `SELECT l.id,l.doc_id,l.item_id,l.qty,l.unit_price,l.discount_pct,l.amount,l.note, i.code, i.name, i.unit, i.cost,
		coalesce((SELECT qty FROM balances b WHERE b.item_id=l.item_id AND b.warehouse_id=?),0) AS stock
		FROM sales_lines l JOIN items i ON i.id=l.item_id WHERE l.doc_id=? ORDER BY l.id`, d.WarehouseID, d.ID)
}

func (r Reports) SearchTexts(ctx context.Context) (map[string]string, error) {
	rows, err := database.All[struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Code  string `json:"code"`
		Phone string `json:"phone"`
	}](ctx, r.DB, "SELECT id,name,code,phone FROM customers")
	out := make(map[string]string, len(rows))
	for _, c := range rows {
		out[c.ID] = kernel.Fold(c.Name + " " + c.Code + " " + c.Phone + " " + strings.ReplaceAll(c.Phone, " ", ""))
	}
	return out, err
}

func (r Reports) ReturnHeads(ctx context.Context, id string, f app.ReturnFilter) ([]app.ReturnHead, error) {
	var w where
	w.add("r.id=?", id)
	w.add("s.customer_id=?", f.Customer)
	w.add("r.warehouse_id=?", f.Warehouse)
	w.add("r.reason=?", f.Reason)
	w.add("r.occurred_at>=?", f.From)
	w.add("r.occurred_at<?", f.To)
	return database.All[app.ReturnHead](ctx, r.DB, `SELECT r.id,r.number,r.order_id,r.warehouse_id,r.reason,r.note,r.goods,r.tax,r.deduction,r.deduction_note,r.total,r.debt_offset,r.salesperson,
		r.occurred_at,r.cancelled,r.created_at, s.number AS order_number, s.customer_id, c.name AS customer_name, c.code AS customer_code, c.phone AS customer_phone, w.name AS warehouse_name,
		coalesce((SELECT sum(amount) FROM receipts p WHERE p.return_id=r.id AND p.cancelled=0),0) AS refunded, coalesce((SELECT sum(qty) FROM sales_return_lines l WHERE l.return_id=r.id),0) AS qty
		FROM sales_returns r JOIN sales_docs s ON s.id=r.order_id JOIN customers c ON c.id=s.customer_id JOIN warehouses w ON w.id=r.warehouse_id
		WHERE `+w.String()+" ORDER BY r.occurred_at DESC, r.number DESC", w.args...)
}
func (r Reports) ReturnLines(ctx context.Context, returnID string) ([]app.ReturnLineView, error) {
	return database.All[app.ReturnLineView](ctx, r.DB, "SELECT l.id,l.return_id,l.item_id,l.qty,l.amount,l.unit_cost, i.code, i.name, i.unit FROM sales_return_lines l JOIN items i ON i.id=l.item_id WHERE l.return_id=? ORDER BY l.id", returnID)
}

const receiptColumns = "r.id,r.number,r.kind,r.customer_id,r.order_id,r.return_id,r.shift_id,r.amount,r.method,r.note,r.occurred_at,r.cancelled,r.created_at"
const receiptSelect = "SELECT " + receiptColumns + `, c.name AS customer_name, c.code AS customer_code, c.address AS customer_address, c.phone AS customer_phone, s.number AS order_number, t.number AS return_number
	FROM receipts r JOIN customers c ON c.id=r.customer_id LEFT JOIN sales_docs s ON s.id=r.order_id LEFT JOIN sales_returns t ON t.id=r.return_id WHERE `

func (r Reports) ReceiptIndex(ctx context.Context, f app.ReceiptFilter) ([]app.ReceiptRow, error) {
	var w where
	w.add("r.customer_id=?", f.Customer)
	w.add("r.kind=?", f.Kind)
	w.add("r.method=?", f.Method)
	if f.Status != "" {
		w.conditions, w.args = append(w.conditions, "r.cancelled=?"), append(w.args, f.Status == "cancelled")
	}
	w.add("r.occurred_at>=?", f.From)
	w.add("r.occurred_at<?", f.To)
	return database.All[app.ReceiptRow](ctx, r.DB, receiptSelect+w.String()+" ORDER BY r.occurred_at DESC, r.number DESC", w.args...)
}
func (r Reports) ReceiptRow(ctx context.Context, id string) (*app.ReceiptRow, error) {
	return database.One[app.ReceiptRow](ctx, r.DB, receiptSelect+"r.id=?", id)
}
func (r Reports) ReceiptsOf(ctx context.Context, orderID, returnID string) ([]domain.Receipt, error) {
	var w where
	w.add("r.order_id=?", orderID)
	w.add("r.return_id=?", returnID)
	return database.All[domain.Receipt](ctx, r.DB, "SELECT "+receiptColumns+" FROM receipts r WHERE r.cancelled=0 AND "+w.String()+" ORDER BY r.occurred_at", w.args...)
}

func (r Reports) ReturnsByMove(ctx context.Context, itemID string) (map[int64]app.DocRef, error) {
	rows, err := database.All[struct {
		LedgerID int64  `json:"ledger_id"`
		ID       string `json:"id"`
		Number   string `json:"number"`
	}](ctx, r.DB, "SELECT m.ledger_id, r.id, r.number FROM ledger l JOIN return_moves m ON m.ledger_id=l.id JOIN sales_returns r ON r.id=m.return_id WHERE l.item_id=?", itemID)
	out := map[int64]app.DocRef{}
	for _, x := range rows {
		out[x.LedgerID] = app.DocRef{ID: x.ID, Number: x.Number}
	}
	return out, err
}

func (r Reports) SoldSince(ctx context.Context, at string) (map[string]float64, error) {
	rows, err := database.All[struct {
		ItemID string  `json:"item_id"`
		Qty    float64 `json:"qty"`
	}](ctx, r.DB, "SELECT dl.item_id, sum(dl.qty) AS qty FROM documents d JOIN order_issues oi ON oi.document_id=d.id JOIN document_lines dl ON dl.document_id=d.id WHERE d.type='issue' AND d.status='completed' AND d.occurred_at>=? GROUP BY dl.item_id", at)
	out := make(map[string]float64, len(rows))
	for _, x := range rows {
		out[x.ItemID] = x.Qty
	}
	return out, err
}
func (r Reports) TopItems(ctx context.Context, since string) ([]app.TopItem, error) {
	return database.All[app.TopItem](ctx, r.DB, `SELECT i.id,i.code,i.name,i.unit,sum(m.qty) AS qty FROM (
			SELECT dl.item_id, dl.qty FROM order_issues oi JOIN documents d ON d.id=oi.document_id JOIN document_lines dl ON dl.document_id=d.id WHERE d.status='completed' AND d.occurred_at>=?
			UNION ALL SELECT l.item_id, -l.qty FROM sales_return_lines l JOIN sales_returns r ON r.id=l.return_id WHERE r.cancelled=0 AND r.occurred_at>=?) m
		JOIN items i ON i.id=m.item_id GROUP BY i.id HAVING sum(m.qty)>0 ORDER BY sum(m.qty*i.price) DESC, i.code LIMIT 5`, since, since)
}
func (r Reports) MoneySince(ctx context.Context, at string) ([]domain.Money, error) {
	return database.All[domain.Money](ctx, r.DB, "SELECT order_id,kind,amount,occurred_at FROM receipts WHERE cancelled=0 AND occurred_at>=?", at)
}
func (r Reports) Used(ctx context.Context) (hasDocs, hasItems bool, err error) {
	if hasDocs, err = database.Exists(ctx, r.DB, "SELECT 1 FROM sales_docs"); err == nil {
		hasItems, err = database.Exists(ctx, r.DB, "SELECT 1 FROM items")
	}
	return hasDocs, hasItems, err
}
