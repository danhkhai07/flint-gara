// Package sqlite stores sales in SQLite. The tables are those of the JavaScript releases of Flint Bán hàng, so a
// client's existing file opens as it is.
package sqlite

import (
	"strings"

	"flintsoftware.vn/flint-gara/internal/platform/database"
)

var Migrations = []database.Migration{
	database.SQL(`
	CREATE TABLE IF NOT EXISTS customers (
		id TEXT PRIMARY KEY, code TEXT NOT NULL UNIQUE COLLATE NOCASE, name TEXT NOT NULL,
		contact TEXT NOT NULL DEFAULT '', phone TEXT NOT NULL DEFAULT '', email TEXT NOT NULL DEFAULT '',
		tax_code TEXT NOT NULL DEFAULT '', address TEXT NOT NULL DEFAULT '', group_id TEXT NOT NULL DEFAULT '',
		note TEXT NOT NULL DEFAULT '', opening_receivable INTEGER NOT NULL DEFAULT 0, credit_limit INTEGER NOT NULL DEFAULT 0,
		term_days INTEGER NOT NULL DEFAULT 0, active INTEGER NOT NULL DEFAULT 1, created_at TEXT NOT NULL);
	CREATE TABLE IF NOT EXISTS sales_docs (
		id TEXT PRIMARY KEY, kind TEXT NOT NULL CHECK (kind IN ('quote','order')), number TEXT NOT NULL UNIQUE,
		status TEXT NOT NULL CHECK (status IN ('draft','sent','accepted','rejected','confirmed','cancelled')),
		customer_id TEXT NOT NULL REFERENCES customers(id), warehouse_id TEXT REFERENCES warehouses(id),
		quote_id TEXT REFERENCES sales_docs(id), salesperson TEXT NOT NULL DEFAULT '', channel TEXT NOT NULL DEFAULT '',
		address TEXT NOT NULL DEFAULT '', note TEXT NOT NULL DEFAULT '', occurred_at TEXT NOT NULL,
		valid_until TEXT NOT NULL DEFAULT '', expected_at TEXT NOT NULL DEFAULT '', term_days INTEGER NOT NULL DEFAULT 0,
		subtotal INTEGER NOT NULL DEFAULT 0, discount INTEGER NOT NULL DEFAULT 0, tax_rate REAL NOT NULL DEFAULT 0,
		tax INTEGER NOT NULL DEFAULT 0, fee INTEGER NOT NULL DEFAULT 0, total INTEGER NOT NULL DEFAULT 0,
		reason TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL, closed_at TEXT);
	CREATE INDEX IF NOT EXISTS sales_docs_kind ON sales_docs(kind, occurred_at DESC);
	CREATE INDEX IF NOT EXISTS sales_docs_customer ON sales_docs(customer_id);
	CREATE TABLE IF NOT EXISTS sales_lines (
		id INTEGER PRIMARY KEY AUTOINCREMENT, doc_id TEXT NOT NULL REFERENCES sales_docs(id) ON DELETE CASCADE,
		item_id TEXT NOT NULL REFERENCES items(id), qty REAL NOT NULL, unit_price INTEGER NOT NULL,
		discount_pct REAL NOT NULL DEFAULT 0, amount INTEGER NOT NULL);
	CREATE INDEX IF NOT EXISTS sales_lines_doc ON sales_lines(doc_id);
	CREATE TABLE IF NOT EXISTS order_issues (
		document_id TEXT PRIMARY KEY REFERENCES documents(id) ON DELETE CASCADE,
		order_id TEXT NOT NULL REFERENCES sales_docs(id));
	CREATE TABLE IF NOT EXISTS receipts (
		id TEXT PRIMARY KEY, number TEXT NOT NULL UNIQUE, kind TEXT NOT NULL CHECK (kind IN ('collect','refund')),
		customer_id TEXT NOT NULL REFERENCES customers(id), order_id TEXT REFERENCES sales_docs(id),
		amount INTEGER NOT NULL, method TEXT NOT NULL DEFAULT '', note TEXT NOT NULL DEFAULT '', occurred_at TEXT NOT NULL,
		cancelled INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL);
	CREATE INDEX IF NOT EXISTS receipts_customer ON receipts(customer_id);
	CREATE TABLE IF NOT EXISTS sales_returns (
		id TEXT PRIMARY KEY, number TEXT NOT NULL UNIQUE, order_id TEXT NOT NULL REFERENCES sales_docs(id),
		warehouse_id TEXT NOT NULL REFERENCES warehouses(id), reason TEXT NOT NULL, note TEXT NOT NULL DEFAULT '',
		goods INTEGER NOT NULL, tax INTEGER NOT NULL, deduction INTEGER NOT NULL DEFAULT 0, deduction_note TEXT NOT NULL DEFAULT '',
		total INTEGER NOT NULL, debt_offset INTEGER NOT NULL, salesperson TEXT NOT NULL DEFAULT '',
		occurred_at TEXT NOT NULL, cancelled INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL);
	CREATE INDEX IF NOT EXISTS sales_returns_order ON sales_returns(order_id);
	CREATE TABLE IF NOT EXISTS sales_return_lines (
		id INTEGER PRIMARY KEY AUTOINCREMENT, return_id TEXT NOT NULL REFERENCES sales_returns(id) ON DELETE CASCADE,
		item_id TEXT NOT NULL REFERENCES items(id), qty REAL NOT NULL, amount INTEGER NOT NULL, unit_cost INTEGER NOT NULL);
	CREATE INDEX IF NOT EXISTS sales_return_lines_return ON sales_return_lines(return_id);
	CREATE INDEX IF NOT EXISTS order_issues_order ON order_issues(order_id);
	CREATE INDEX IF NOT EXISTS receipts_order ON receipts(order_id);
	CREATE TABLE IF NOT EXISTS book_changes (id INTEGER PRIMARY KEY AUTOINCREMENT, order_id TEXT, customer_id TEXT);
	CREATE TABLE IF NOT EXISTS return_moves (ledger_id INTEGER PRIMARY KEY, return_id TEXT NOT NULL REFERENCES sales_returns(id) ON DELETE CASCADE);`),
	database.AddColumn("receipts", "return_id", "TEXT REFERENCES sales_returns(id)"),
	database.AddColumn("sales_lines", "note", "TEXT NOT NULL DEFAULT ''"),
	database.AddColumn("sales_docs", "picking", "TEXT NOT NULL DEFAULT ''"),
	database.AddColumn("sales_docs", "book_id", "TEXT NOT NULL DEFAULT ''"),
	database.AddColumn("sales_docs", "rev", "INTEGER NOT NULL DEFAULT 1"),
	database.AddColumn("receipts", "shift_id", "TEXT"),
	database.SQL(strings.Join([]string{
		Watch("sales_docs", "INSERT UPDATE DELETE", "ROW.id", "ROW.customer_id", "WHEN ROW.kind='order'"),
		Watch("sales_lines", "INSERT DELETE", "ROW.doc_id", CustomerOf("ROW.doc_id"), ""),
		Watch("order_issues", "INSERT DELETE", "ROW.order_id", CustomerOf("ROW.order_id"), ""),
		Watch("sales_returns", "INSERT UPDATE DELETE", "ROW.order_id", CustomerOf("ROW.order_id"), ""),
		Watch("receipts", "INSERT UPDATE DELETE", "NULL", "ROW.customer_id", ""),
		Watch("customers", "INSERT UPDATE DELETE", "NULL", "ROW.id", ""),
		Watch("documents", "UPDATE", "(SELECT order_id FROM order_issues WHERE document_id=ROW.id)", "NULL", "WHEN EXISTS (SELECT 1 FROM order_issues WHERE document_id=ROW.id)"),
	}, "\n")),
}

// Watch makes the database note every change of a table that the books depend on: which order or customer to work out
// again. That way nothing is missed, also when the change comes from the warehouse or from another program.
func Watch(table, events, order, customer, when string) string {
	var out strings.Builder
	for _, event := range strings.Fields(events) {
		row := "NEW"
		if event == "DELETE" {
			row = "OLD"
		}
		name := "books_" + table + "_" + strings.ToLower(event)
		out.WriteString(strings.ReplaceAll("DROP TRIGGER IF EXISTS "+name+"; CREATE TRIGGER "+name+" AFTER "+event+" ON "+table+" "+when+
			" BEGIN INSERT INTO book_changes(order_id,customer_id) VALUES ("+order+","+customer+"); END;\n", "ROW", row))
	}
	return out.String()
}

func CustomerOf(order string) string {
	return "(SELECT customer_id FROM sales_docs WHERE id=" + order + ")"
}

// Tables in the order they can be emptied for the demo. The log of changes stays: the books notice that all is gone.
var Tables = []string{"receipts", "return_moves", "sales_return_lines", "sales_returns", "order_issues", "sales_lines", "sales_docs", "customers"}
