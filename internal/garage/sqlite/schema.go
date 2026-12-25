// Package sqlite stores the garage in tables beside those of the warehouse. They are the tables of the JavaScript
// releases, so a client's existing file opens as it is.
package sqlite

import "flintsoftware.vn/flint-gara/internal/platform/database"

var Migrations = []database.Migration{database.SQL(`
	CREATE TABLE IF NOT EXISTS customers (
	  id TEXT PRIMARY KEY, code TEXT NOT NULL UNIQUE COLLATE NOCASE, name TEXT NOT NULL, phone TEXT NOT NULL DEFAULT '',
	  address TEXT NOT NULL DEFAULT '', tax_code TEXT NOT NULL DEFAULT '', note TEXT NOT NULL DEFAULT '',
	  opening_receivable INTEGER NOT NULL DEFAULT 0, active INTEGER NOT NULL DEFAULT 1, created_at TEXT NOT NULL);
	CREATE TABLE IF NOT EXISTS vehicles (
	  id TEXT PRIMARY KEY, plate TEXT NOT NULL, plate_key TEXT NOT NULL UNIQUE, plate_color TEXT NOT NULL DEFAULT 'white',
	  type TEXT NOT NULL, make TEXT NOT NULL DEFAULT '', model TEXT NOT NULL DEFAULT '', year INTEGER, color TEXT NOT NULL DEFAULT '',
	  vin TEXT NOT NULL DEFAULT '', engine_no TEXT NOT NULL DEFAULT '', customer_id TEXT NOT NULL REFERENCES customers(id),
	  note TEXT NOT NULL DEFAULT '', next_date TEXT NOT NULL DEFAULT '', next_km INTEGER NOT NULL DEFAULT 0,
	  remind_after TEXT NOT NULL DEFAULT '', remind_note TEXT NOT NULL DEFAULT '', reminded_at TEXT, created_at TEXT NOT NULL);
	CREATE INDEX IF NOT EXISTS vehicles_customer ON vehicles(customer_id);
	CREATE TABLE IF NOT EXISTS services (
	  id TEXT PRIMARY KEY, code TEXT NOT NULL UNIQUE COLLATE NOCASE, name TEXT NOT NULL, category TEXT NOT NULL DEFAULT '',
	  vehicle_type TEXT NOT NULL DEFAULT '', price INTEGER NOT NULL DEFAULT 0, hours REAL NOT NULL DEFAULT 0,
	  warranty_months INTEGER NOT NULL DEFAULT 0, note TEXT NOT NULL DEFAULT '', active INTEGER NOT NULL DEFAULT 1);
	CREATE TABLE IF NOT EXISTS kits (
	  id TEXT PRIMARY KEY, name TEXT NOT NULL, vehicle_type TEXT NOT NULL DEFAULT '', make TEXT NOT NULL DEFAULT '', model TEXT NOT NULL DEFAULT '',
	  next_km INTEGER NOT NULL DEFAULT 0, next_months INTEGER NOT NULL DEFAULT 0, note TEXT NOT NULL DEFAULT '', active INTEGER NOT NULL DEFAULT 1);
	CREATE TABLE IF NOT EXISTS kit_lines (
	  id INTEGER PRIMARY KEY AUTOINCREMENT, kit_id TEXT NOT NULL REFERENCES kits(id) ON DELETE CASCADE,
	  item_id TEXT REFERENCES items(id), service_id TEXT REFERENCES services(id), qty REAL NOT NULL DEFAULT 1);
	CREATE TABLE IF NOT EXISTS fitments (
	  id INTEGER PRIMARY KEY AUTOINCREMENT, item_id TEXT NOT NULL REFERENCES items(id) ON DELETE CASCADE,
	  make TEXT NOT NULL, model TEXT NOT NULL DEFAULT '', year_from INTEGER, year_to INTEGER);
	CREATE INDEX IF NOT EXISTS fitments_item ON fitments(item_id);
	CREATE TABLE IF NOT EXISTS shelves (
	  item_id TEXT NOT NULL REFERENCES items(id) ON DELETE CASCADE, warehouse_id TEXT NOT NULL REFERENCES warehouses(id) ON DELETE CASCADE,
	  shelf TEXT NOT NULL, PRIMARY KEY (item_id, warehouse_id));
	CREATE TABLE IF NOT EXISTS part_terms (
	  item_id TEXT PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE, warranty_months INTEGER NOT NULL DEFAULT 0, warranty_km INTEGER NOT NULL DEFAULT 0);
	CREATE TABLE IF NOT EXISTS jobs (
	  id TEXT PRIMARY KEY, number TEXT NOT NULL UNIQUE, status TEXT NOT NULL CHECK (status IN ('received','working','ready','delivered','cancelled')),
	  vehicle_id TEXT NOT NULL REFERENCES vehicles(id), customer_id TEXT NOT NULL REFERENCES customers(id), warehouse_id TEXT NOT NULL REFERENCES warehouses(id),
	  km INTEGER NOT NULL DEFAULT 0, fuel INTEGER NOT NULL DEFAULT -1, complaint TEXT NOT NULL DEFAULT '', condition TEXT NOT NULL DEFAULT '', diagnosis TEXT NOT NULL DEFAULT '',
	  adviser TEXT NOT NULL DEFAULT '', technician TEXT NOT NULL DEFAULT '', bay TEXT NOT NULL DEFAULT '', note TEXT NOT NULL DEFAULT '',
	  received_at TEXT NOT NULL, promised_at TEXT NOT NULL DEFAULT '', started_at TEXT, ready_at TEXT, delivered_at TEXT, cancelled_at TEXT, reason TEXT NOT NULL DEFAULT '',
	  parts INTEGER NOT NULL DEFAULT 0, labour INTEGER NOT NULL DEFAULT 0, discount INTEGER NOT NULL DEFAULT 0, tax_rate REAL NOT NULL DEFAULT 0, tax INTEGER NOT NULL DEFAULT 0, total INTEGER NOT NULL DEFAULT 0,
	  rev INTEGER NOT NULL DEFAULT 1, created_at TEXT NOT NULL);
	CREATE INDEX IF NOT EXISTS jobs_time ON jobs(received_at DESC);
	CREATE INDEX IF NOT EXISTS jobs_vehicle ON jobs(vehicle_id);
	CREATE INDEX IF NOT EXISTS jobs_customer ON jobs(customer_id);
	CREATE TABLE IF NOT EXISTS job_lines (
	  id TEXT PRIMARY KEY, job_id TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE, seq INTEGER NOT NULL, kind TEXT NOT NULL CHECK (kind IN ('part','service')),
	  item_id TEXT REFERENCES items(id), service_id TEXT REFERENCES services(id), name TEXT NOT NULL, unit TEXT NOT NULL DEFAULT '', qty REAL NOT NULL, unit_price INTEGER NOT NULL,
	  discount_pct REAL NOT NULL DEFAULT 0, warranty INTEGER NOT NULL DEFAULT 0, amount INTEGER NOT NULL, state TEXT NOT NULL CHECK (state IN ('proposed','approved','declined')),
	  technician TEXT NOT NULL DEFAULT '', hours REAL NOT NULL DEFAULT 0, outside_cost INTEGER NOT NULL DEFAULT 0, done INTEGER NOT NULL DEFAULT 0, note TEXT NOT NULL DEFAULT '',
	  warranty_months INTEGER NOT NULL DEFAULT 0, warranty_km INTEGER NOT NULL DEFAULT 0);
	CREATE INDEX IF NOT EXISTS job_lines_job ON job_lines(job_id);
	CREATE INDEX IF NOT EXISTS job_lines_item ON job_lines(item_id);
	CREATE TABLE IF NOT EXISTS job_issues (document_id TEXT PRIMARY KEY REFERENCES documents(id) ON DELETE CASCADE, job_id TEXT NOT NULL REFERENCES jobs(id));
	CREATE INDEX IF NOT EXISTS job_issues_job ON job_issues(job_id);
	CREATE TABLE IF NOT EXISTS job_returns (
	  id TEXT PRIMARY KEY, number TEXT NOT NULL UNIQUE, job_id TEXT NOT NULL REFERENCES jobs(id), warehouse_id TEXT NOT NULL REFERENCES warehouses(id),
	  note TEXT NOT NULL DEFAULT '', occurred_at TEXT NOT NULL);
	CREATE INDEX IF NOT EXISTS job_returns_job ON job_returns(job_id);
	CREATE TABLE IF NOT EXISTS job_return_lines (
	  id INTEGER PRIMARY KEY AUTOINCREMENT, return_id TEXT NOT NULL REFERENCES job_returns(id) ON DELETE CASCADE, item_id TEXT NOT NULL REFERENCES items(id),
	  qty REAL NOT NULL, unit_cost INTEGER NOT NULL, ledger_id INTEGER NOT NULL);
	CREATE TABLE IF NOT EXISTS receipts (
	  id TEXT PRIMARY KEY, number TEXT NOT NULL UNIQUE, kind TEXT NOT NULL CHECK (kind IN ('collect','refund')), customer_id TEXT NOT NULL REFERENCES customers(id),
	  job_id TEXT REFERENCES jobs(id), amount INTEGER NOT NULL, method TEXT NOT NULL DEFAULT '', note TEXT NOT NULL DEFAULT '', occurred_at TEXT NOT NULL,
	  cancelled INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL);
	CREATE INDEX IF NOT EXISTS receipts_job ON receipts(job_id);
	CREATE INDEX IF NOT EXISTS receipts_customer ON receipts(customer_id);`),
	database.AddColumn("jobs", "planned_at", "TEXT NOT NULL DEFAULT ''"),
	database.SQL(`
	CREATE TABLE IF NOT EXISTS bookings (
	  id TEXT PRIMARY KEY, code TEXT NOT NULL UNIQUE, status TEXT NOT NULL CHECK (status IN ('waiting','confirmed','arrived','missed','cancelled')), source TEXT NOT NULL DEFAULT 'link',
	  name TEXT NOT NULL, phone TEXT NOT NULL, plate TEXT NOT NULL, plate_key TEXT NOT NULL, type TEXT NOT NULL, make TEXT NOT NULL DEFAULT '', model TEXT NOT NULL DEFAULT '',
	  work TEXT NOT NULL DEFAULT '', complaint TEXT NOT NULL DEFAULT '', starts_at TEXT NOT NULL, hours REAL NOT NULL DEFAULT 1, note TEXT NOT NULL DEFAULT '', reason TEXT NOT NULL DEFAULT '',
	  job_id TEXT REFERENCES jobs(id), created_at TEXT NOT NULL);
	CREATE INDEX IF NOT EXISTS bookings_time ON bookings(starts_at);`)}

// Tables in the order they can be emptied for the demo.
var Tables = []string{"bookings", "receipts", "job_return_lines", "job_returns", "job_issues", "job_lines", "jobs", "kit_lines", "kits", "services", "fitments", "shelves", "part_terms", "vehicles", "customers"}
