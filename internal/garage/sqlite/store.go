package sqlite

import (
	"context"
	"strings"

	"flintsoftware.vn/flint-gara/internal/garage/app"
	"flintsoftware.vn/flint-gara/internal/garage/domain"
	"flintsoftware.vn/flint-gara/internal/platform/database"
	"flintsoftware.vn/flint-gara/internal/platform/numbering"
)

type Store struct {
	*database.DB
	Numbers numbering.Numbering
}

const inside = "('received','working','ready')"

func (s Store) exec(ctx context.Context, query string, args ...any) error {
	_, err := s.Exec(ctx, query, args...)
	return err
}

// where collects conditions with their values.
type where struct {
	parts []string
	args  []any
}

// maybe adds a condition when there is something to compare with.
func (w *where) maybe(condition, value string) {
	if value != "" {
		w.parts, w.args = append(w.parts, condition), append(w.args, value)
	}
}
func (w *where) String() string {
	if len(w.parts) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(w.parts, " AND ")
}

// byKey reads rows of two columns, named key and value.
func byKey[V any](ctx context.Context, s Store, query string, args ...any) (map[string]V, error) {
	rows, err := database.All[struct {
		Key   string `json:"key"`
		Value V      `json:"value"`
	}](ctx, s.DB, query, args...)
	out := make(map[string]V, len(rows))
	for _, r := range rows {
		out[r.Key] = r.Value
	}
	return out, err
}

var series = map[app.Series]numbering.Series{
	app.CustomerCode: {Key: "customer", Table: "customers", Column: "code", Width: 4}, app.ServiceCode: {Key: "service", Table: "services", Column: "code", Width: 4},
	app.JobNumber: {Key: "job", Table: "jobs", Column: "number", Width: 6}, app.ReturnNumber: {Key: "job_return", Table: "job_returns", Column: "number", Width: 6},
	app.CollectNumber: {Key: "collect", Table: "receipts", Column: "number", Width: 6}, app.RefundNumber: {Key: "refund", Table: "receipts", Column: "number", Width: 6},
}

func (s Store) NextNumber(ctx context.Context, kind app.Series) (string, error) {
	return s.Numbers.Next(ctx, series[kind])
}
func (s Store) CodeTaken(ctx context.Context, kind app.Series, code, exceptID string) (bool, error) {
	x := series[kind]
	return database.Exists(ctx, s.DB, "SELECT 1 FROM "+x.Table+" WHERE "+x.Column+"=? AND id<>?", code, exceptID)
}

// ---------- customers and vehicles ----------

func (s Store) Customer(ctx context.Context, id string) (*domain.Customer, error) {
	return database.One[domain.Customer](ctx, s.DB, "SELECT * FROM customers WHERE id=?", id)
}
func (s Store) CustomerByCode(ctx context.Context, code string) (*domain.Customer, error) {
	return database.One[domain.Customer](ctx, s.DB, "SELECT * FROM customers WHERE code=?", code)
}
func (s Store) CustomerByPhone(ctx context.Context, phone string) (*domain.Customer, error) {
	return database.One[domain.Customer](ctx, s.DB, "SELECT * FROM customers WHERE replace(phone,' ','')=?", phone)
}
func (s Store) SaveCustomer(ctx context.Context, c domain.Customer, isNew bool) error {
	query := "UPDATE customers SET code=?,name=?,phone=?,address=?,tax_code=?,note=?,opening_receivable=?,active=?,created_at=? WHERE id=?"
	if isNew {
		query = "INSERT INTO customers(code,name,phone,address,tax_code,note,opening_receivable,active,created_at,id) VALUES (?,?,?,?,?,?,?,?,?,?)"
	}
	return s.exec(ctx, query, c.Code, c.Name, c.Phone, c.Address, c.TaxCode, c.Note, c.OpeningReceivable, c.Active, c.CreatedAt, c.ID)
}

const received = "sum(CASE r.kind WHEN 'collect' THEN r.amount ELSE -r.amount END)"

func (s Store) Accounts(ctx context.Context, id string) ([]app.CustomerRow, error) {
	w := &where{}
	w.maybe("c.id=?", id)
	ofJobs := "coalesce((SELECT " + received + " FROM receipts r JOIN jobs j ON j.id=r.job_id WHERE j.customer_id=c.id AND r.cancelled=0 AND j.status"
	return database.All[app.CustomerRow](ctx, s.DB, `SELECT c.*,
		c.opening_receivable-coalesce((SELECT `+received+` FROM receipts r WHERE r.customer_id=c.id AND r.job_id IS NULL AND r.cancelled=0),0) AS opening_left,
		coalesce((SELECT sum(total) FROM jobs j WHERE j.customer_id=c.id AND j.status='delivered'),0) AS billed,
		`+ofJobs+`='delivered'),0) AS paid, `+ofJobs+` IN `+inside+`),0) AS deposits,
		(SELECT count(*) FROM jobs j WHERE j.customer_id=c.id AND j.status<>'cancelled') AS job_count,
		(SELECT max(received_at) FROM jobs j WHERE j.customer_id=c.id) AS last_visit
		FROM customers c`+w.String()+" ORDER BY c.name COLLATE NOCASE", w.args...)
}

func (s Store) Vehicle(ctx context.Context, id string) (*domain.Vehicle, error) {
	return database.One[domain.Vehicle](ctx, s.DB, "SELECT * FROM vehicles WHERE id=?", id)
}
func (s Store) VehicleByPlate(ctx context.Context, key string) (*domain.Vehicle, error) {
	return database.One[domain.Vehicle](ctx, s.DB, "SELECT * FROM vehicles WHERE plate_key=?", key)
}
func (s Store) Vehicles(ctx context.Context, customerID string) ([]domain.Vehicle, error) {
	w := &where{}
	w.maybe("customer_id=?", customerID)
	return database.All[domain.Vehicle](ctx, s.DB, "SELECT * FROM vehicles"+w.String()+" ORDER BY created_at, rowid", w.args...)
}
func (s Store) SaveVehicle(ctx context.Context, v domain.Vehicle, isNew bool) error {
	query := `UPDATE vehicles SET plate=?,plate_key=?,plate_color=?,type=?,make=?,model=?,year=?,color=?,vin=?,engine_no=?,customer_id=?,note=?,next_date=?,next_km=?,
		remind_after=?,remind_note=?,reminded_at=?,created_at=? WHERE id=?`
	if isNew {
		query = `INSERT INTO vehicles(plate,plate_key,plate_color,type,make,model,year,color,vin,engine_no,customer_id,note,next_date,next_km,remind_after,remind_note,reminded_at,created_at,id)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`
	}
	return s.exec(ctx, query, v.Plate, v.PlateKey, v.PlateColor, v.Type, v.Make, v.Model, v.Year, v.Color, v.VIN, v.EngineNo, v.CustomerID, v.Note, v.NextDate, v.NextKM, v.RemindOn, v.RemindNote, v.RemindedAt, v.CreatedAt, v.ID)
}
func (s Store) Visits(ctx context.Context, vehicleID string) ([]domain.Visit, error) {
	w := &where{parts: []string{"status<>'cancelled'"}}
	w.maybe("vehicle_id=?", vehicleID)
	return database.All[domain.Visit](ctx, s.DB, "SELECT vehicle_id,id AS job_id,km,received_at,status FROM jobs"+w.String()+" ORDER BY received_at", w.args...)
}
func (s Store) PastWork(ctx context.Context, vehicleID string) ([]app.PastLine, error) {
	return database.All[app.PastLine](ctx, s.DB, `SELECT l.*,j.number,j.km AS job_km,j.delivered_at,i.code FROM job_lines l JOIN jobs j ON j.id=l.job_id LEFT JOIN items i ON i.id=l.item_id
		WHERE j.vehicle_id=? AND j.status='delivered' ORDER BY j.delivered_at DESC, l.seq`, vehicleID)
}

// ---------- labour and kits ----------

func (s Store) Service(ctx context.Context, id string) (*domain.Service, error) {
	return database.One[domain.Service](ctx, s.DB, "SELECT * FROM services WHERE id=?", id)
}
func (s Store) Services(ctx context.Context) ([]domain.Service, error) {
	return database.All[domain.Service](ctx, s.DB, "SELECT * FROM services ORDER BY active DESC, category, name")
}
func (s Store) SaveService(ctx context.Context, x domain.Service, isNew bool) error {
	query := "UPDATE services SET code=?,name=?,category=?,vehicle_type=?,price=?,hours=?,warranty_months=?,note=?,active=? WHERE id=?"
	if isNew {
		query = "INSERT INTO services(code,name,category,vehicle_type,price,hours,warranty_months,note,active,id) VALUES (?,?,?,?,?,?,?,?,?,?)"
	}
	return s.exec(ctx, query, x.Code, x.Name, x.Category, x.VehicleType, x.Price, x.Hours, x.WarrantyMonths, x.Note, x.Active, x.ID)
}
func (s Store) Kit(ctx context.Context, id string) (*domain.Kit, error) {
	return database.One[domain.Kit](ctx, s.DB, "SELECT * FROM kits WHERE id=?", id)
}
func (s Store) Kits(ctx context.Context) ([]domain.Kit, error) {
	return database.All[domain.Kit](ctx, s.DB, "SELECT * FROM kits ORDER BY active DESC, name")
}
func (s Store) KitLines(ctx context.Context) ([]app.KitLineRow, error) {
	return database.All[app.KitLineRow](ctx, s.DB, `SELECT k.kit_id, CASE WHEN k.item_id IS NULL THEN 'service' ELSE 'part' END AS kind, k.item_id, k.service_id, coalesce(i.code,s.code) AS code,
		coalesce(i.name,s.name) AS name, coalesce(i.unit,'Lần') AS unit, k.qty, coalesce(i.price,s.price) AS unit_price, coalesce(s.hours,0) AS hours,
		coalesce(s.warranty_months,t.warranty_months,0) AS warranty_months, coalesce(t.warranty_km,0) AS warranty_km
		FROM kit_lines k LEFT JOIN items i ON i.id=k.item_id LEFT JOIN services s ON s.id=k.service_id LEFT JOIN part_terms t ON t.item_id=k.item_id ORDER BY k.id`)
}
func (s Store) SaveKit(ctx context.Context, k domain.Kit, lines []domain.KitPart, isNew bool) error {
	query := "UPDATE kits SET name=?,vehicle_type=?,make=?,model=?,next_km=?,next_months=?,note=?,active=? WHERE id=?"
	if isNew {
		query = "INSERT INTO kits(name,vehicle_type,make,model,next_km,next_months,note,active,id) VALUES (?,?,?,?,?,?,?,?,?)"
	}
	if err := s.exec(ctx, query, k.Name, k.VehicleType, k.Make, k.Model, k.NextKM, k.NextMonths, k.Note, k.Active, k.ID); err != nil {
		return err
	}
	if err := s.exec(ctx, "DELETE FROM kit_lines WHERE kit_id=?", k.ID); err != nil {
		return err
	}
	for _, l := range lines {
		if err := s.exec(ctx, "INSERT INTO kit_lines(kit_id,item_id,service_id,qty) VALUES (?,?,?,?)", k.ID, l.ItemID, l.ServiceID, l.Qty); err != nil {
			return err
		}
	}
	return nil
}

// ---------- parts ----------

const partFacts = `SELECT i.id,i.name,i.unit,i.cost,i.price,i.barcode,i.fields,coalesce(t.warranty_months,0) AS warranty_months,coalesce(t.warranty_km,0) AS warranty_km
	FROM items i LEFT JOIN part_terms t ON t.item_id=i.id`

func (s Store) Parts(ctx context.Context) (map[string]app.PartFacts, error) {
	rows, err := database.All[app.PartFacts](ctx, s.DB, partFacts)
	out := make(map[string]app.PartFacts, len(rows))
	for _, r := range rows {
		out[r.ID] = r
	}
	return out, err
}
func (s Store) Part(ctx context.Context, id string) (*app.PartFacts, error) {
	return database.One[app.PartFacts](ctx, s.DB, partFacts+" WHERE i.id=?", id)
}
func (s Store) SaveTerms(ctx context.Context, t domain.Terms) error {
	return s.exec(ctx, "INSERT INTO part_terms VALUES (?,?,?) ON CONFLICT(item_id) DO UPDATE SET warranty_months=excluded.warranty_months, warranty_km=excluded.warranty_km", t.ItemID, t.WarrantyMonths, t.WarrantyKM)
}
func (s Store) Fitments(ctx context.Context, itemID string) (map[string][]domain.Fitment, error) {
	w := &where{}
	w.maybe("item_id=?", itemID)
	rows, err := database.All[struct {
		Part string `json:"item_id"`
		domain.Fitment
	}](ctx, s.DB, "SELECT item_id,make,model,year_from,year_to FROM fitments"+w.String()+" ORDER BY make, model, year_from", w.args...)
	out := map[string][]domain.Fitment{}
	for _, r := range rows {
		out[r.Part] = append(out[r.Part], r.Fitment)
	}
	return out, err
}
func (s Store) SaveFitments(ctx context.Context, itemID string, list []domain.Fitment) error {
	if err := s.exec(ctx, "DELETE FROM fitments WHERE item_id=?", itemID); err != nil {
		return err
	}
	for _, f := range list {
		if err := s.exec(ctx, "INSERT INTO fitments(item_id,make,model,year_from,year_to) VALUES (?,?,?,?,?)", itemID, f.Make, f.Model, f.YearFrom, f.YearTo); err != nil {
			return err
		}
	}
	return nil
}
func (s Store) Shelves(ctx context.Context) ([]app.ShelfRow, error) {
	return database.All[app.ShelfRow](ctx, s.DB, "SELECT * FROM shelves")
}
func (s Store) SaveShelf(ctx context.Context, x app.ShelfRow) error {
	if x.Shelf == "" {
		return s.exec(ctx, "DELETE FROM shelves WHERE item_id=? AND warehouse_id=?", x.ItemID, x.WarehouseID)
	}
	return s.exec(ctx, "INSERT INTO shelves VALUES (?,?,?) ON CONFLICT(item_id,warehouse_id) DO UPDATE SET shelf=excluded.shelf", x.ItemID, x.WarehouseID, x.Shelf)
}
func (s Store) Balances(ctx context.Context) (map[domain.Shelf]float64, error) {
	rows, err := database.All[struct {
		ItemID      string  `json:"item_id"`
		WarehouseID string  `json:"warehouse_id"`
		Qty         float64 `json:"qty"`
	}](ctx, s.DB, "SELECT item_id,warehouse_id,qty FROM balances")
	out := make(map[domain.Shelf]float64, len(rows))
	for _, r := range rows {
		out[domain.Shelf{ItemID: r.ItemID, WarehouseID: r.WarehouseID}] = r.Qty
	}
	return out, err
}
func (s Store) Wanted(ctx context.Context) ([]domain.Wanted, error) {
	return database.All[domain.Wanted](ctx, s.DB, `SELECT l.id,l.job_id,l.item_id,l.name,l.unit,l.qty,j.warehouse_id,j.number,j.vehicle_id FROM job_lines l JOIN jobs j ON j.id=l.job_id
		WHERE l.kind='part' AND l.state='approved' AND j.status IN ('received','working') ORDER BY j.received_at, j.number, l.seq`)
}
func (s Store) Incoming(ctx context.Context) (map[string]float64, error) {
	return byKey[float64](ctx, s, "SELECT l.item_id AS key, sum(l.qty) AS value FROM documents d JOIN document_lines l ON l.document_id=d.id WHERE d.type='receipt' AND d.status='draft' GROUP BY l.item_id")
}
func (s Store) Used(ctx context.Context, since string) (map[string]float64, error) {
	return byKey[float64](ctx, s, `SELECT l.item_id AS key, sum(-l.delta) AS value FROM ledger l JOIN documents d ON d.id=l.document_id
		WHERE d.type='issue' AND d.status='completed' AND l.occurred_at>=? GROUP BY l.item_id`, since)
}
func (s Store) LastBought(ctx context.Context) (map[string]app.Bought, error) {
	rows, err := database.All[app.Bought](ctx, s.DB, `SELECT l.item_id,l.unit_cost,d.supplier_id,s.name AS supplier_name,d.occurred_at FROM documents d JOIN document_lines l ON l.document_id=d.id
		JOIN suppliers s ON s.id=d.supplier_id WHERE d.type='receipt' AND d.status='completed' ORDER BY d.occurred_at, d.number`)
	out := map[string]app.Bought{}
	for _, r := range rows {
		out[r.ItemID] = r
	}
	return out, err
}
func (s Store) MovesOfJobs(ctx context.Context, itemID string) ([]app.MoveOfJob, error) {
	return database.All[app.MoveOfJob](ctx, s.DB, `SELECT x.document_id, 0 AS ledger_id, '' AS number, j.id AS job_id, j.number AS job_number, v.plate FROM job_issues x JOIN jobs j ON j.id=x.job_id
			JOIN vehicles v ON v.id=j.vehicle_id JOIN document_lines l ON l.document_id=x.document_id WHERE l.item_id=?1
		UNION ALL SELECT '', l.ledger_id, r.number, j.id, j.number, v.plate FROM job_return_lines l JOIN job_returns r ON r.id=l.return_id JOIN jobs j ON j.id=r.job_id
			JOIN vehicles v ON v.id=j.vehicle_id WHERE l.item_id=?1`, itemID)
}

// ---------- jobs ----------

func (s Store) Job(ctx context.Context, id string) (*domain.Job, error) {
	return database.One[domain.Job](ctx, s.DB, "SELECT * FROM jobs WHERE id=?", id)
}
func (s Store) JobInside(ctx context.Context, vehicleID, exceptJobID string) (*domain.Job, error) {
	return database.One[domain.Job](ctx, s.DB, "SELECT * FROM jobs WHERE vehicle_id=? AND id<>? AND status IN "+inside, vehicleID, exceptJobID)
}

const jobColumns = `number,status,vehicle_id,customer_id,warehouse_id,km,fuel,complaint,condition,diagnosis,adviser,technician,bay,note,received_at,promised_at,planned_at,
	started_at,ready_at,delivered_at,cancelled_at,reason,parts,labour,discount,tax_rate,tax,total,rev,created_at,id`

func (s Store) SaveJob(ctx context.Context, j domain.Job, isNew bool) error {
	n := strings.Count(jobColumns, ",")
	query := "UPDATE jobs SET (" + strings.TrimSuffix(jobColumns, ",id") + ")=(?" + strings.Repeat(",?", n-1) + ") WHERE id=?"
	if isNew {
		query = "INSERT INTO jobs(" + jobColumns + ") VALUES (?" + strings.Repeat(",?", n) + ")"
	}
	return s.exec(ctx, query, j.Number, j.Status, j.VehicleID, j.CustomerID, j.WarehouseID, j.KM, j.Fuel, j.Complaint, j.Condition, j.Diagnosis, j.Adviser, j.Technician, j.Bay, j.Note, j.ReceivedAt, j.PromisedAt, j.PlannedAt,
		j.StartedAt, j.ReadyAt, j.DeliveredAt, j.CancelledAt, j.Reason, j.Parts, j.Labour, j.Discount, j.TaxRate, j.Tax, j.Total, j.Rev, j.CreatedAt, j.ID)
}
func (s Store) Lines(ctx context.Context, jobID string) ([]domain.Line, error) {
	return database.All[domain.Line](ctx, s.DB, "SELECT * FROM job_lines WHERE job_id=? ORDER BY seq", jobID)
}
func (s Store) SaveLines(ctx context.Context, jobID string, lines []domain.Line) error {
	if err := s.exec(ctx, "DELETE FROM job_lines WHERE job_id=?", jobID); err != nil {
		return err
	}
	for _, l := range lines {
		if err := s.exec(ctx, `INSERT INTO job_lines(id,job_id,seq,kind,item_id,service_id,name,unit,qty,unit_price,discount_pct,warranty,amount,state,technician,hours,outside_cost,done,note,warranty_months,warranty_km)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, l.ID, jobID, l.Seq, l.Kind, l.ItemID, l.ServiceID, l.Name, l.Unit, l.Qty, l.UnitPrice, l.DiscountPct, l.Warranty, l.Amount, l.State, l.Technician, l.Hours,
			l.OutsideCost, l.Done, l.Note, l.WarrantyMonths, l.WarrantyKM); err != nil {
			return err
		}
	}
	return nil
}
func (s Store) Handed(ctx context.Context, jobID string) ([]app.HandedRow, error) {
	one := ""
	if jobID != "" {
		one = " AND x.job_id=?1"
	}
	args := []any{}
	if one != "" {
		args = append(args, jobID)
	}
	return database.All[app.HandedRow](ctx, s.DB, `SELECT x.job_id,l.item_id,l.qty,l.unit_cost FROM job_issues x JOIN documents d ON d.id=x.document_id JOIN document_lines l ON l.document_id=d.id WHERE d.status='completed'`+one+`
		UNION ALL SELECT x.job_id,l.item_id,-l.qty,l.unit_cost FROM job_returns x JOIN job_return_lines l ON l.return_id=x.id WHERE 1=1`+one, args...)
}
func (s Store) LinkIssue(ctx context.Context, documentID, jobID string) error {
	return s.exec(ctx, "INSERT INTO job_issues(document_id,job_id) VALUES (?,?)", documentID, jobID)
}
func (s Store) JobOfIssue(ctx context.Context, documentID string) (*app.JobLink, error) {
	return database.One[app.JobLink](ctx, s.DB, "SELECT j.id,j.number,v.plate,j.status FROM job_issues x JOIN jobs j ON j.id=x.job_id JOIN vehicles v ON v.id=j.vehicle_id WHERE x.document_id=?", documentID)
}
func (s Store) SaveReturn(ctx context.Context, r app.Return) error {
	if err := s.exec(ctx, "INSERT INTO job_returns(id,number,job_id,warehouse_id,note,occurred_at) VALUES (?,?,?,?,?,?)", r.ID, r.Number, r.JobID, r.WarehouseID, r.Note, r.OccurredAt); err != nil {
		return err
	}
	for i, l := range r.Lines {
		if err := s.exec(ctx, "INSERT INTO job_return_lines(return_id,item_id,qty,unit_cost,ledger_id) VALUES (?,?,?,?,?)", r.ID, l.ItemID, l.Qty, l.UnitCost, r.LedgerIDs[i]); err != nil {
			return err
		}
	}
	return nil
}
func (s Store) JobRows(ctx context.Context, f app.JobFilter) ([]app.JobRow, error) {
	w, order := &where{}, "j.received_at DESC, j.number DESC"
	for condition, value := range map[string]string{"j.id=?": f.ID, "j.customer_id=?": f.Customer, "j.vehicle_id=?": f.Vehicle, "j.technician=?": f.Technician, "j.adviser=?": f.Adviser, "v.type=?": f.Type,
		"j.received_at>=?": f.From, "j.received_at<?": f.To} {
		w.maybe(condition, value)
	}
	switch {
	case f.Inside:
		w.parts, order = append(w.parts, "j.status IN "+inside), "CASE WHEN j.promised_at='' THEN '9999' ELSE j.promised_at END, j.received_at"
	case f.InsideOrSince != "":
		w.maybe("(j.status IN "+inside+" OR j.status<>'cancelled' AND j.received_at>=?)", f.InsideOrSince)
		order = "j.received_at, j.number"
	case f.DeliveredFrom != "":
		w.maybe("j.status='delivered' AND j.delivered_at>=?", f.DeliveredFrom)
		w.maybe("j.delivered_at<?", f.DeliveredTo)
		order = "j.delivered_at"
	}
	return database.All[app.JobRow](ctx, s.DB, `SELECT j.*,v.plate,v.plate_color,v.type AS vehicle_type,v.make,v.model,v.year,v.color AS vehicle_color,c.name AS customer_name,c.phone AS customer_phone
		FROM jobs j JOIN vehicles v ON v.id=j.vehicle_id JOIN customers c ON c.id=j.customer_id`+w.String()+" ORDER BY "+order, w.args...)
}
func (s Store) WorkCounts(ctx context.Context) (map[string]app.WorkCount, error) {
	rows, err := database.All[struct {
		JobID string `json:"job_id"`
		app.WorkCount
	}](ctx, s.DB, `SELECT job_id, sum(state='proposed') AS proposed, sum(CASE WHEN state='proposed' THEN amount ELSE 0 END) AS proposed_total, sum(state='approved') AS approved,
		sum(state='approved' AND done=1) AS done, count(*) AS line_count FROM job_lines GROUP BY job_id`)
	out := make(map[string]app.WorkCount, len(rows))
	for _, r := range rows {
		out[r.JobID] = r.WorkCount
	}
	return out, err
}
func (s Store) WorkNames(ctx context.Context) (map[string][]string, error) {
	rows, err := database.All[app.LabourRow](ctx, s.DB, "SELECT job_id,name FROM job_lines WHERE state<>'declined' AND done=0 ORDER BY kind DESC, seq")
	out := map[string][]string{}
	for _, r := range rows {
		out[r.JobID] = append(out[r.JobID], r.Name)
	}
	return out, err
}
func (s Store) Labour(ctx context.Context) ([]app.LabourRow, error) {
	return database.All[app.LabourRow](ctx, s.DB, `SELECT l.job_id,l.name,l.hours,l.qty,coalesce(s.category,'') AS category FROM job_lines l LEFT JOIN services s ON s.id=l.service_id
		WHERE l.kind='service' AND l.state<>'declined' ORDER BY l.seq`)
}
func (s Store) LineViews(ctx context.Context, jobID, warehouseID string) ([]app.LineView, error) {
	return database.All[app.LineView](ctx, s.DB, `SELECT l.*,coalesce(i.code,s.code,'') AS code,c.name AS category,i.cost,coalesce(b.qty,0) AS stock FROM job_lines l LEFT JOIN items i ON i.id=l.item_id
		LEFT JOIN categories c ON c.id=i.category_id LEFT JOIN services s ON s.id=l.service_id LEFT JOIN balances b ON b.item_id=l.item_id AND b.warehouse_id=? WHERE l.job_id=? ORDER BY l.seq`, warehouseID, jobID)
}

// slips puts the lines under the documents they belong to.
func (s Store) slips(ctx context.Context, heads, lines, jobID string) ([]app.SlipView, error) {
	out, err := database.All[app.SlipView](ctx, s.DB, heads, jobID)
	if err != nil {
		return nil, err
	}
	rows, err := database.All[struct {
		Slip string `json:"slip_id"`
		app.SlipLine
	}](ctx, s.DB, lines, jobID)
	for i := range out {
		out[i].Lines = []app.SlipLine{}
		for _, l := range rows {
			if l.Slip == out[i].ID {
				out[i].Lines = append(out[i].Lines, l.SlipLine)
			}
		}
	}
	return out, err
}
func (s Store) Issues(ctx context.Context, jobID string) ([]app.SlipView, error) {
	return s.slips(ctx, "SELECT d.id,d.number,d.status,d.occurred_at,d.note FROM job_issues x JOIN documents d ON d.id=x.document_id WHERE x.job_id=? ORDER BY d.occurred_at, d.number",
		"SELECT l.document_id AS slip_id,l.qty,i.code,i.name,i.unit FROM job_issues x JOIN document_lines l ON l.document_id=x.document_id JOIN items i ON i.id=l.item_id WHERE x.job_id=? ORDER BY l.id", jobID)
}
func (s Store) Returns(ctx context.Context, jobID string) ([]app.SlipView, error) {
	return s.slips(ctx, "SELECT id,number,'completed' AS status,occurred_at,note FROM job_returns WHERE job_id=? ORDER BY occurred_at, number",
		"SELECT l.return_id AS slip_id,l.qty,i.code,i.name,i.unit FROM job_returns r JOIN job_return_lines l ON l.return_id=r.id JOIN items i ON i.id=l.item_id WHERE r.job_id=? ORDER BY l.id", jobID)
}

// ---------- money ----------

func (s Store) Receipt(ctx context.Context, id string) (*domain.Receipt, error) {
	return database.One[domain.Receipt](ctx, s.DB, "SELECT * FROM receipts WHERE id=?", id)
}
func (s Store) SaveReceipt(ctx context.Context, r domain.Receipt, isNew bool) error {
	if !isNew { // money that was written down stays as it was, it can only be cancelled
		return s.exec(ctx, "UPDATE receipts SET cancelled=? WHERE id=?", r.Cancelled, r.ID)
	}
	return s.exec(ctx, "INSERT INTO receipts(id,number,kind,customer_id,job_id,amount,method,note,occurred_at,cancelled,created_at) VALUES (?,?,?,?,?,?,?,?,?,?,?)", r.ID, r.Number, r.Kind, r.CustomerID, r.JobID, r.Amount, r.Method, r.Note,
		r.OccurredAt, r.Cancelled, r.CreatedAt)
}
func (s Store) Receipts(ctx context.Context, f app.ReceiptFilter) ([]app.ReceiptRow, error) {
	w := &where{}
	for condition, value := range map[string]string{"r.id=?": f.ID, "r.kind=?": f.Kind, "r.method=?": f.Method, "r.customer_id=?": f.Customer, "r.job_id=?": f.Job, "r.occurred_at>=?": f.From, "r.occurred_at<?": f.To} {
		w.maybe(condition, value)
	}
	return database.All[app.ReceiptRow](ctx, s.DB, `SELECT r.*,c.name AS customer_name,c.phone AS customer_phone,c.address AS customer_address,j.number AS job_number,v.plate,v.plate_color FROM receipts r
		JOIN customers c ON c.id=r.customer_id LEFT JOIN jobs j ON j.id=r.job_id LEFT JOIN vehicles v ON v.id=j.vehicle_id`+w.String()+" ORDER BY r.occurred_at DESC, r.number DESC", w.args...)
}
func (s Store) Paid(ctx context.Context, jobID string) (map[string]int64, error) {
	w := &where{parts: []string{"r.cancelled=0", "r.job_id IS NOT NULL"}}
	w.maybe("r.job_id=?", jobID)
	return byKey[int64](ctx, s, "SELECT r.job_id AS key, "+received+" AS value FROM receipts r"+w.String()+" GROUP BY r.job_id", w.args...)
}
func (s Store) CashSince(ctx context.Context, at string) (int64, error) {
	sum, err := database.One[int64](ctx, s.DB, "SELECT coalesce("+received+",0) FROM receipts r WHERE r.cancelled=0 AND r.occurred_at>=?", at)
	if err != nil {
		return 0, err
	}
	return *sum, nil
}
func (s Store) SoldLines(ctx context.Context) ([]app.SoldLine, error) {
	return database.All[app.SoldLine](ctx, s.DB, `SELECT l.*,i.code,i.unit AS item_unit FROM job_lines l JOIN jobs j ON j.id=l.job_id LEFT JOIN items i ON i.id=l.item_id
		WHERE l.state='approved' AND j.status='delivered' ORDER BY j.delivered_at, l.seq`)
}
func (s Store) OutsideCosts(ctx context.Context) (map[string]int64, error) {
	return byKey[int64](ctx, s, "SELECT job_id AS key, sum(outside_cost) AS value FROM job_lines WHERE state='approved' GROUP BY job_id")
}

// ---------- bookings ----------

const bookingColumns = "code,status,source,name,phone,plate,plate_key,type,make,model,work,complaint,starts_at,hours,note,reason,job_id,created_at,id"

func (s Store) Booking(ctx context.Context, id string) (*domain.Booking, error) {
	return database.One[domain.Booking](ctx, s.DB, "SELECT * FROM bookings WHERE id=?", id)
}
func (s Store) BookingByCode(ctx context.Context, code string) (*domain.Booking, error) {
	return database.One[domain.Booking](ctx, s.DB, "SELECT * FROM bookings WHERE code=?", code)
}
func (s Store) SaveBooking(ctx context.Context, b domain.Booking, isNew bool) error {
	n := strings.Count(bookingColumns, ",")
	query := "UPDATE bookings SET (" + strings.TrimSuffix(bookingColumns, ",id") + ")=(?" + strings.Repeat(",?", n-1) + ") WHERE id=?"
	if isNew {
		query = "INSERT INTO bookings(" + bookingColumns + ") VALUES (?" + strings.Repeat(",?", n) + ")"
	}
	return s.exec(ctx, query, b.Code, b.Status, b.Source, b.Name, b.Phone, b.Plate, b.PlateKey, b.Type, b.Make, b.Model, b.Work, b.Complaint, b.StartsAt, b.Hours, b.Note, b.Reason, b.JobID, b.CreatedAt, b.ID)
}
func (s Store) Expected(ctx context.Context) ([]domain.Booking, error) {
	return database.All[domain.Booking](ctx, s.DB, "SELECT * FROM bookings WHERE status IN ('waiting','confirmed') ORDER BY starts_at,created_at")
}
func (s Store) ClosedBookings(ctx context.Context, since string) ([]domain.Booking, error) {
	return database.All[domain.Booking](ctx, s.DB, "SELECT * FROM bookings WHERE status NOT IN ('waiting','confirmed') AND starts_at>=? ORDER BY starts_at DESC LIMIT 200", since)
}
