// Package sqlite stores parcels in the table of the JavaScript releases.
package sqlite

import (
	"context"
	"encoding/json"
	"strings"

	"flintsoftware.vn/flint-gara/internal/delivery/app"
	"flintsoftware.vn/flint-gara/internal/delivery/domain"
	"flintsoftware.vn/flint-gara/internal/platform/database"
	"flintsoftware.vn/flint-gara/internal/platform/numbering"
	sales "flintsoftware.vn/flint-gara/internal/sales/sqlite"
)

var Migrations = []database.Migration{
	database.SQL(`
	CREATE TABLE IF NOT EXISTS shipments (
		id TEXT PRIMARY KEY, number TEXT NOT NULL UNIQUE, order_id TEXT NOT NULL REFERENCES sales_docs(id),
		document_id TEXT REFERENCES documents(id) ON DELETE SET NULL, status TEXT NOT NULL,
		recipient TEXT NOT NULL, phone TEXT NOT NULL, address TEXT NOT NULL, carrier TEXT NOT NULL DEFAULT '', tracking TEXT NOT NULL DEFAULT '',
		packages INTEGER NOT NULL DEFAULT 1, cost INTEGER NOT NULL DEFAULT 0, cod INTEGER NOT NULL DEFAULT 0, note TEXT NOT NULL DEFAULT '',
		receipt_id TEXT REFERENCES receipts(id) ON DELETE SET NULL, return_id TEXT REFERENCES sales_returns(id) ON DELETE SET NULL,
		history TEXT NOT NULL DEFAULT '[]', occurred_at TEXT NOT NULL, created_at TEXT NOT NULL);
	CREATE INDEX IF NOT EXISTS shipments_order ON shipments(order_id);`),
	database.SQL(sales.Watch("shipments", "INSERT UPDATE DELETE", "NULL", sales.CustomerOf("ROW.order_id"), "")),
}

var Tables = []string{"shipments"}

type Store struct {
	*database.DB
	Numbers numbering.Numbering
}

func (s Store) NextNumber(ctx context.Context) (string, error) {
	return s.Numbers.Next(ctx, numbering.Series{Key: "shipment", Table: "shipments", Column: "number", Width: 6})
}

func (s Store) Shipments(ctx context.Context, f app.Filter) ([]domain.Shipment, error) {
	where, args := "1=1", []any{}
	for _, c := range [][2]string{{"h.id=?", f.ID}, {"h.order_id=?", f.Order}, {"h.carrier=?", f.Carrier}, {"s.customer_id=?", f.Customer}, {"h.occurred_at>=?", f.From}, {"h.occurred_at<?", f.To}} {
		if c[1] != "" {
			where, args = where+" AND "+c[0], append(args, c[1])
		}
	}
	rows, err := database.All[domain.Shipment](ctx, s.DB, `SELECT h.id,h.number,h.order_id,h.document_id,h.status,h.recipient,h.phone,h.address,h.carrier,h.tracking,h.packages,h.cost,h.cod,h.note,
		h.receipt_id,h.return_id,h.history,h.occurred_at,h.created_at, s.number AS order_number, s.customer_id, c.name AS customer_name, d.number AS document_number,
		r.number AS receipt_number, r.amount AS cod_received, t.number AS return_number
		FROM shipments h JOIN sales_docs s ON s.id=h.order_id JOIN customers c ON c.id=s.customer_id LEFT JOIN documents d ON d.id=h.document_id
		LEFT JOIN receipts r ON r.id=h.receipt_id AND r.cancelled=0 LEFT JOIN sales_returns t ON t.id=h.return_id WHERE `+where+" ORDER BY h.occurred_at DESC, h.number DESC", args...)
	for i := range rows {
		rows[i].Derive()
	}
	return rows, err
}

func (s Store) Insert(ctx context.Context, h *domain.Shipment) error {
	_, err := s.Exec(ctx, "INSERT INTO shipments(id,number,order_id,document_id,status,recipient,phone,address,carrier,tracking,packages,cost,cod,note,history,occurred_at,created_at) VALUES (?"+strings.Repeat(",?", 16)+")",
		h.ID, h.Number, h.OrderID, h.DocumentID, h.Status, h.Recipient, h.Phone, h.Address, h.Carrier, h.Tracking, h.Packages, h.Cost, h.COD, h.Note, h.History, h.OccurredAt, h.CreatedAt)
	return err
}
func (s Store) Update(ctx context.Context, h *domain.Shipment) error {
	_, err := s.Exec(ctx, "UPDATE shipments SET status=?,recipient=?,phone=?,address=?,carrier=?,tracking=?,packages=?,cost=?,cod=?,note=?,receipt_id=?,return_id=?,history=? WHERE id=?",
		h.Status, h.Recipient, h.Phone, h.Address, h.Carrier, h.Tracking, h.Packages, h.Cost, h.COD, h.Note, h.ReceiptID, h.ReturnID, h.History, h.ID)
	return err
}
func (s Store) CancelFor(ctx context.Context, documentID string) error {
	_, err := s.Exec(ctx, "UPDATE shipments SET status='cancelled' WHERE document_id=? AND status NOT IN ('returned','cancelled')", documentID)
	return err
}
func (s Store) Unsent(ctx context.Context, orderID string) (string, error) {
	id, err := database.One[string](ctx, s.DB, `SELECT d.id FROM order_issues oi JOIN documents d ON d.id=oi.document_id WHERE oi.order_id=? AND d.status='completed'
		AND NOT EXISTS (SELECT 1 FROM shipments h WHERE h.document_id=d.id AND h.status<>'cancelled') ORDER BY d.occurred_at DESC, d.number DESC LIMIT 1`, orderID)
	if id == nil {
		return "", err
	}
	return *id, nil
}
func (s Store) FromShipment(ctx context.Context, returnID string) (bool, error) {
	return database.Exists(ctx, s.DB, "SELECT 1 FROM shipments WHERE return_id=?", returnID)
}

func (s Store) Held(ctx context.Context, customerIDs []string) (map[string]int64, error) {
	ids, err := json.Marshal(customerIDs)
	if err != nil {
		return nil, err
	}
	rows, err := database.All[struct {
		OrderID string `json:"order_id"`
		COD     int64  `json:"cod"`
	}](ctx, s.DB, `SELECT h.order_id, sum(h.cod) AS cod FROM shipments h JOIN sales_docs s ON s.id=h.order_id WHERE (? OR s.customer_id IN (SELECT value FROM json_each(?)))
		AND h.status NOT IN ('returned','cancelled') AND NOT EXISTS (SELECT 1 FROM receipts r WHERE r.id=h.receipt_id AND r.cancelled=0) GROUP BY h.order_id`, customerIDs == nil, string(ids))
	out := make(map[string]int64, len(rows))
	for _, r := range rows {
		out[r.OrderID] = r.COD
	}
	return out, err
}
