package app

import (
	"bytes"
	"encoding/json"

	"flintsoftware.vn/flint-gara/internal/garage/domain"
	stock "flintsoftware.vn/flint-gara/internal/inventory/app"
	inventory "flintsoftware.vn/flint-gara/internal/inventory/domain"
	"flintsoftware.vn/flint-gara/internal/kernel"
)

// What the API takes and gives. cmd/gentypes turns these into TypeScript, so the web app cannot fall behind.

// ---------- customers and vehicles ----------

type CustomerInput struct {
	Code              string     `json:"code,omitempty"`
	Name              string     `json:"name"`
	Phone             string     `json:"phone,omitempty"`
	Address           string     `json:"address,omitempty"`
	TaxCode           string     `json:"tax_code,omitempty"`
	Note              string     `json:"note,omitempty"`
	OpeningReceivable kernel.Num `json:"opening_receivable,omitempty"`
	Active            *bool      `json:"active,omitempty"`
}
type VehicleInput struct {
	Plate      string      `json:"plate"`
	PlateColor string      `json:"plate_color,omitempty"`
	Type       string      `json:"type"`
	Make       string      `json:"make,omitempty"`
	Model      string      `json:"model,omitempty"`
	Year       kernel.Num  `json:"year,omitempty"`
	Color      string      `json:"color,omitempty"`
	VIN        string      `json:"vin,omitempty"`
	EngineNo   string      `json:"engine_no,omitempty"`
	CustomerID string      `json:"customer_id,omitempty"`
	Note       string      `json:"note,omitempty"`
	NextDate   *string     `json:"next_date,omitempty"`
	NextKM     *kernel.Num `json:"next_km,omitempty"`
}
type RemindInput struct {
	After string `json:"after,omitempty"` // a day; a week from now when empty
	Note  string `json:"note,omitempty"`
}

// CustomerRow adds the account: what is owed is the opening balance and delivered jobs less money received. Money given
// for a job that is still in the garage is a deposit.
type CustomerRow struct {
	domain.Customer
	OpeningLeft int64        `json:"opening_left"`
	Billed      int64        `json:"billed"`
	Paid        int64        `json:"paid"`
	Deposits    int64        `json:"deposits"`
	JobCount    int          `json:"job_count"`
	LastVisit   *string      `json:"last_visit"`
	Receivable  int64        `json:"receivable"`
	Vehicles    []VehicleTag `json:"vehicles"`
}
type VehicleTag struct {
	ID         string `json:"id"`
	Plate      string `json:"plate"`
	PlateColor string `json:"plate_color"`
	Type       string `json:"type"`
	Make       string `json:"make"`
	Model      string `json:"model"`
	Year       *int   `json:"year"`
	Name       string `json:"name"`
}
type CustomerDetail struct {
	CustomerRow
	Jobs     []JobRow     `json:"jobs"`
	Receipts []ReceiptRow `json:"receipts"`
}

type VehicleRow struct {
	domain.Vehicle
	domain.Outlook
	Name          string  `json:"name"`
	CustomerName  string  `json:"customer_name"`
	CustomerPhone string  `json:"customer_phone"`
	Visits        int     `json:"visits"`
	LastVisit     *string `json:"last_visit"`
	Inside        bool    `json:"inside"`
}

// VehicleHistory is what was done before: work under warranty, and work advised that the owner has not had done since.
type VehicleHistory struct {
	Warranty []WarrantyLine `json:"warranty"`
	Advised  []AdvisedLine  `json:"advised"`
}
type WarrantyLine struct {
	ID          string          `json:"id"`
	Kind        domain.WorkKind `json:"kind"`
	ItemID      *string         `json:"item_id"`
	ServiceID   *string         `json:"service_id"`
	Code        *string         `json:"code"`
	Name        string          `json:"name"`
	Number      string          `json:"number"`
	JobID       string          `json:"job_id"`
	DeliveredAt string          `json:"delivered_at"`
	Until       string          `json:"until"`
	UntilKM     int64           `json:"until_km"`
	Live        bool            `json:"live"`
}
type AdvisedLine struct {
	ID          string          `json:"id"`
	Kind        domain.WorkKind `json:"kind"`
	ItemID      *string         `json:"item_id"`
	ServiceID   *string         `json:"service_id"`
	Code        *string         `json:"code"`
	Name        string          `json:"name"`
	Unit        string          `json:"unit"`
	Qty         float64         `json:"qty"`
	UnitPrice   int64           `json:"unit_price"`
	Hours       float64         `json:"hours"`
	Number      string          `json:"number"`
	JobID       string          `json:"job_id"`
	DeliveredAt string          `json:"delivered_at"`
	Note        string          `json:"note"`
}
type PastLine struct {
	domain.Line
	Number      string  `json:"number"`
	JobKM       int64   `json:"job_km"`
	DeliveredAt string  `json:"delivered_at"`
	Code        *string `json:"code"`
}
type VehicleDetail struct {
	VehicleRow
	VehicleHistory
	CustomerCode string        `json:"customer_code"`
	Spent        int64         `json:"spent"`
	Jobs         []PastJobView `json:"jobs"`
}
type PastJobView struct {
	JobRow
	Work []WorkDone `json:"work"`
}
type WorkDone struct {
	Kind     domain.WorkKind `json:"kind"`
	Name     string          `json:"name"`
	Qty      float64         `json:"qty"`
	Unit     string          `json:"unit"`
	Warranty bool            `json:"warranty"`
}

// ---------- labour, kits and parts ----------

type ServiceInput struct {
	Code           string     `json:"code,omitempty"`
	Name           string     `json:"name"`
	Category       string     `json:"category,omitempty"`
	VehicleType    string     `json:"vehicle_type,omitempty"`
	Price          kernel.Num `json:"price,omitempty"`
	Hours          kernel.Num `json:"hours,omitempty"`
	WarrantyMonths kernel.Num `json:"warranty_months,omitempty"`
	Note           string     `json:"note,omitempty"`
	Active         *bool      `json:"active,omitempty"`
}
type KitInput struct {
	Name        string         `json:"name"`
	VehicleType string         `json:"vehicle_type,omitempty"`
	Make        string         `json:"make,omitempty"`
	Model       string         `json:"model,omitempty"`
	NextKM      kernel.Num     `json:"next_km,omitempty"`
	NextMonths  kernel.Num     `json:"next_months,omitempty"`
	Note        string         `json:"note,omitempty"`
	Active      *bool          `json:"active,omitempty"`
	Lines       []KitLineInput `json:"lines"`
}
type KitLineInput struct {
	ItemID    string     `json:"item_id,omitempty"`
	ServiceID string     `json:"service_id,omitempty"`
	Qty       kernel.Num `json:"qty"`
}
type KitView struct {
	domain.Kit
	Lines []KitLine `json:"lines"`
	Total int64     `json:"total"`
}

// KitLine is a line as it goes on a job.
type KitLine struct {
	Kind           domain.WorkKind `json:"kind"`
	ItemID         *string         `json:"item_id"`
	ServiceID      *string         `json:"service_id"`
	Code           string          `json:"code"`
	Name           string          `json:"name"`
	Unit           string          `json:"unit"`
	Qty            float64         `json:"qty"`
	UnitPrice      int64           `json:"unit_price"`
	Hours          float64         `json:"hours"`
	WarrantyMonths int             `json:"warranty_months"`
	WarrantyKM     int64           `json:"warranty_km"`
}
type KitLineRow struct {
	KitID string `json:"kit_id"`
	KitLine
}

type PartInput struct {
	stock.ItemInput
	WarrantyMonths *kernel.Num       `json:"warranty_months,omitempty"`
	WarrantyKM     *kernel.Num       `json:"warranty_km,omitempty"`
	Fitments       []FitmentInput    `json:"fitments,omitempty"` // left out: as they are
	Shelves        map[string]string `json:"shelves,omitempty"`  // by warehouse
}
type FitmentInput struct {
	Make     string     `json:"make"`
	Model    string     `json:"model,omitempty"`
	YearFrom kernel.Num `json:"year_from,omitempty"`
	YearTo   kernel.Num `json:"year_to,omitempty"`
}

// PartFacts is what the garage needs to know about a part beside its stock.
type PartFacts struct {
	ID             string           `json:"id"`
	Name           string           `json:"name"`
	Unit           string           `json:"unit"`
	Cost           int64            `json:"cost"`
	Price          int64            `json:"price"`
	Barcode        string           `json:"barcode"`
	Fields         stock.ItemFields `json:"fields"`
	WarrantyMonths int              `json:"warranty_months"`
	WarrantyKM     int64            `json:"warranty_km"`
}
type ShelfRow struct {
	ItemID      string `json:"item_id"`
	WarehouseID string `json:"warehouse_id"`
	Shelf       string `json:"shelf"`
}
type PartFilter struct {
	stock.StockFilter
	Vehicle, Make, Model string // tell for each part whether it goes on this vehicle
	Year                 int
}
type PartRow struct {
	stock.StockRow
	Barcode        string           `json:"barcode"`
	Fields         stock.ItemFields `json:"fields"`
	WarrantyMonths int              `json:"warranty_months"`
	WarrantyKM     int64            `json:"warranty_km"`
	Shelf          string           `json:"shelf"`
	Fits           []string         `json:"fits"`
	Makes          []string         `json:"makes"`
	Fit            domain.Fit       `json:"fit"`       // empty when no vehicle was named
	Reserved       float64          `json:"reserved"`  // held for open jobs
	Available      float64          `json:"available"` // below zero when more is promised than there is
	Incoming       float64          `json:"incoming"`  // on purchases that are still drafts
	Used           float64          `json:"used"`      // in the last 90 days
}
type PartDetail struct {
	stock.ItemView
	Balances       []PartBalance    `json:"balances"`
	Ledger         []PartMove       `json:"ledger"`
	Fitments       []domain.Fitment `json:"fitments"`
	Fits           []string         `json:"fits"`
	WarrantyMonths int              `json:"warranty_months"`
	WarrantyKM     int64            `json:"warranty_km"`
	Reserved       float64          `json:"reserved"`
	Available      float64          `json:"available"`
	Incoming       float64          `json:"incoming"`
	Waiting        []PartWait       `json:"waiting"`
}
type PartBalance struct {
	inventory.Balance
	Shelf    string  `json:"shelf"`
	Reserved float64 `json:"reserved"`
}
type PartMove struct {
	stock.LedgerEntry
	Type      *string `json:"type"` // of the document, or job_return
	JobID     *string `json:"job_id"`
	JobNumber *string `json:"job_number"`
	Plate     *string `json:"plate"`
}
type PartWait struct {
	JobID      string  `json:"job_id"`
	Number     string  `json:"number"`
	Need       float64 `json:"need"`
	Short      float64 `json:"short"`
	Plate      string  `json:"plate"`
	PlateColor string  `json:"plate_color"`
}

// MoveOfJob says which job a movement on a stock card belongs to: of an issue the document, of a return the movement.
type MoveOfJob struct {
	DocumentID string `json:"document_id"`
	LedgerID   int64  `json:"ledger_id"`
	Number     string `json:"number"` // of the return
	JobID      string `json:"job_id"`
	JobNumber  string `json:"job_number"`
	Plate      string `json:"plate"`
}

// Need is a part to buy.
type Need struct {
	ID           string    `json:"id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	Unit         string    `json:"unit"`
	Category     *string   `json:"category"`
	Qty          float64   `json:"qty"`
	Reserved     float64   `json:"reserved"`
	Available    float64   `json:"available"`
	Incoming     float64   `json:"incoming"`
	MinStock     float64   `json:"min_stock"`
	Used         float64   `json:"used"`
	Buy          float64   `json:"buy"`
	Cost         int64     `json:"cost"`
	SupplierID   string    `json:"supplier_id"`
	SupplierName string    `json:"supplier_name"`
	BoughtAt     *string   `json:"bought_at"`
	Jobs         []NeedJob `json:"jobs"`
}
type NeedJob struct {
	ID         string  `json:"id"`
	Number     string  `json:"number"`
	Short      float64 `json:"short"`
	Plate      string  `json:"plate"`
	PlateColor string  `json:"plate_color"`
}
type Bought struct {
	ItemID       string `json:"item_id"`
	UnitCost     int64  `json:"unit_cost"`
	SupplierID   string `json:"supplier_id"`
	SupplierName string `json:"supplier_name"`
	OccurredAt   string `json:"occurred_at"`
}
type PurchaseInput struct {
	WarehouseID string         `json:"warehouse_id,omitempty"`
	Lines       []PurchaseLine `json:"lines"`
}
type PurchaseLine struct {
	ItemID     string      `json:"item_id"`
	SupplierID string      `json:"supplier_id"`
	Qty        kernel.Num  `json:"qty"`
	UnitCost   *kernel.Num `json:"unit_cost,omitempty"`
}
type PurchaseDraft struct {
	ID           string `json:"id"`
	Number       string `json:"number"`
	Total        int64  `json:"total"`
	SupplierName string `json:"supplier_name"`
}

// ---------- jobs ----------

// JobInput is a job as a form sends it. For a job that exists, what is left out stays as it is.
type JobInput struct {
	Rev         *kernel.Num    `json:"rev,omitempty"`
	CustomerID  string         `json:"customer_id,omitempty"`
	VehicleID   string         `json:"vehicle_id,omitempty"`
	NewCustomer *CustomerInput `json:"new_customer,omitempty"` // a new visitor can be written down together with the job
	NewVehicle  *VehicleInput  `json:"new_vehicle,omitempty"`
	WarehouseID string         `json:"warehouse_id,omitempty"`
	KM          *kernel.Num    `json:"km,omitempty"`
	KMOK        bool           `json:"km_ok,omitempty"` // fewer km than last time is right
	Fuel        *kernel.Num    `json:"fuel,omitempty"`
	Complaint   *string        `json:"complaint,omitempty"`
	Condition   *string        `json:"condition,omitempty"`
	Diagnosis   *string        `json:"diagnosis,omitempty"`
	Adviser     *string        `json:"adviser,omitempty"`
	Technician  *string        `json:"technician,omitempty"`
	Bay         *string        `json:"bay,omitempty"`
	Note        *string        `json:"note,omitempty"`
	ReceivedAt  *string        `json:"received_at,omitempty"`
	PromisedAt  *string        `json:"promised_at,omitempty"`
	PlannedAt   *string        `json:"planned_at,omitempty"`
	TaxRate     *kernel.Num    `json:"tax_rate,omitempty"`
	Discount    *kernel.Num    `json:"discount,omitempty"`
	Lines       []WorkInput    `json:"lines,omitempty"`
	Start       bool           `json:"start,omitempty"`
}
type WorkInput struct {
	ID          string           `json:"id,omitempty"`
	Kind        domain.WorkKind  `json:"kind"`
	ItemID      string           `json:"item_id,omitempty"`
	ServiceID   string           `json:"service_id,omitempty"`
	Name        string           `json:"name,omitempty"`
	Unit        string           `json:"unit,omitempty"`
	Qty         kernel.Num       `json:"qty"`
	UnitPrice   kernel.Num       `json:"unit_price"`
	DiscountPct kernel.Num       `json:"discount_pct,omitempty"`
	Warranty    bool             `json:"warranty,omitempty"`
	State       domain.WorkState `json:"state,omitempty"`
	Technician  string           `json:"technician,omitempty"`
	Hours       *kernel.Num      `json:"hours,omitempty"`
	OutsideCost *kernel.Num      `json:"outside_cost,omitempty"`
	Note        string           `json:"note,omitempty"`
}
type AnswerInput struct {
	Accept     []string `json:"accept,omitempty"`
	Decline    []string `json:"decline,omitempty"`
	OccurredAt string   `json:"occurred_at,omitempty"`
}

// HandInput is parts that go to a mechanic or come back.
type HandInput struct {
	Lines      []HandLine `json:"lines,omitempty"`
	Note       string     `json:"note,omitempty"`
	OccurredAt string     `json:"occurred_at,omitempty"`
}
type HandLine struct {
	ItemID string     `json:"item_id"`
	Qty    kernel.Num `json:"qty"`
}
type WhenInput struct {
	OccurredAt string `json:"occurred_at,omitempty"`
}
type DeliverInput struct {
	OccurredAt string      `json:"occurred_at,omitempty"`
	Pay        Payments    `json:"pay,omitempty"`
	NextDate   *string     `json:"next_date,omitempty"`
	NextKM     *kernel.Num `json:"next_km,omitempty"`
}
type PayInput struct {
	Amount kernel.Num `json:"amount"`
	Method string     `json:"method,omitempty"`
	Note   string     `json:"note,omitempty"`
}

// Payments may also be sent as a single one.
type Payments []PayInput

func (p *Payments) UnmarshalJSON(raw []byte) error {
	if raw = bytes.TrimSpace(raw); len(raw) > 0 && raw[0] == '{' {
		raw = append(append([]byte{'['}, raw...), ']')
	}
	return json.Unmarshal(raw, (*[]PayInput)(p))
}

type AssignInput struct {
	Technician *string `json:"technician,omitempty"`
	Bay        *string `json:"bay,omitempty"`
	PromisedAt *string `json:"promised_at,omitempty"`
	PlannedAt  *string `json:"planned_at,omitempty"`
}
type TickInput struct {
	Line string `json:"line"`
	Done bool   `json:"done"`
}
type ReasonInput struct {
	Reason string `json:"reason,omitempty"`
}

type JobFilter struct {
	ID, Customer, Vehicle, Technician, Adviser, Type, From, To string
	Inside                                                     bool   // only vehicles in the garage, by when they are promised
	InsideOrSince                                              string // those, and what came in since
	DeliveredFrom, DeliveredTo                                 string // only delivered jobs, oldest delivery first
}
type JobListFilter struct {
	JobFilter
	Query, Stage string // Stage: one of the stages, open or debt
	Limit        int
	All          bool
}

// JobFacts is how a job stands today. It is worked out from documents, never stored.
type JobFacts struct {
	WorkCount
	ToIssue    int             `json:"to_issue"`
	Short      int             `json:"short"`
	ShortNames []string        `json:"short_names"`
	Stage      domain.JobStage `json:"stage"`
	Paid       int64           `json:"paid"`
	Remaining  int64           `json:"remaining"`
	Debt       int64           `json:"debt"`
	Late       bool            `json:"late"`
}
type WorkCount struct {
	Proposed      int   `json:"proposed"`
	ProposedTotal int64 `json:"proposed_total"`
	Approved      int   `json:"approved"`
	Done          int   `json:"done"`
	LineCount     int   `json:"line_count"`
}
type JobRow struct {
	domain.Job
	JobFacts
	Plate         string   `json:"plate"`
	PlateColor    string   `json:"plate_color"`
	VehicleType   string   `json:"vehicle_type"`
	Make          string   `json:"make"`
	Model         string   `json:"model"`
	Year          *int     `json:"year"`
	VehicleColor  string   `json:"vehicle_color"`
	VehicleName   string   `json:"vehicle_name"`
	CustomerName  string   `json:"customer_name"`
	CustomerPhone string   `json:"customer_phone"`
	Work          []string `json:"work"` // still to be done
}
type JobCounts struct {
	All       int `json:"all"`
	Open      int `json:"open"`
	Delivered int `json:"delivered"`
	Debt      int `json:"debt"`
	Cancelled int `json:"cancelled"`
}
type JobList struct {
	Stages JobCounts `json:"stages"`
	Count  int       `json:"count"`
	Total  int64     `json:"total"`
	Debt   int64     `json:"debt"`
	Rows   []JobRow  `json:"rows"`
}
type JobView struct {
	JobRow
	Vehicle       JobVehicle       `json:"vehicle"`
	Customer      CustomerRow      `json:"customer"`
	WarehouseName string           `json:"warehouse_name"`
	Lines         []LineView       `json:"lines"`
	Issues        []SlipView       `json:"issues"`
	Returns       []SlipView       `json:"returns"`
	Receipts      []domain.Receipt `json:"receipts"`
	Cost          int64            `json:"cost"`
	Profit        int64            `json:"profit"`
}

// JobVehicle is the vehicle with what is known from its other visits.
type JobVehicle struct {
	domain.Vehicle
	domain.Outlook
	VehicleHistory
	Name   string `json:"name"`
	LastKM int64  `json:"last_km"`
}
type LineView struct {
	domain.Line
	Code      string     `json:"code"`
	Category  *string    `json:"category"`
	Cost      *int64     `json:"cost"`
	Stock     float64    `json:"stock"`
	Issued    float64    `json:"issued"`
	Left      float64    `json:"left"` // still to be handed out
	Short     float64    `json:"short"`
	Available float64    `json:"available"` // on the shelf and not held for other jobs
	Shelf     string     `json:"shelf"`
	Fit       domain.Fit `json:"fit"`
}

// SlipView is parts that were handed out or came back.
type SlipView struct {
	ID         string           `json:"id"`
	Number     string           `json:"number"`
	Status     inventory.Status `json:"status"`
	OccurredAt string           `json:"occurred_at"`
	Note       string           `json:"note"`
	Lines      []SlipLine       `json:"lines"`
}
type SlipLine struct {
	Qty  float64 `json:"qty"`
	Code string  `json:"code"`
	Name string  `json:"name"`
	Unit string  `json:"unit"`
}
type HandedRow struct {
	JobID    string  `json:"job_id"`
	ItemID   string  `json:"item_id"`
	Qty      float64 `json:"qty"` // below zero for what came back
	UnitCost int64   `json:"unit_cost"`
}
type JobLink struct {
	ID     string           `json:"id"`
	Number string           `json:"number"`
	Plate  string           `json:"plate"`
	Status domain.JobStatus `json:"status"`
}

// GarageDocument is a warehouse document with the job it belongs to and where its goods lie.
type GarageDocument struct {
	stock.DocumentHead
	Lines []GarageDocumentLine `json:"lines"`
	Job   *JobLink             `json:"job"`
}
type GarageDocumentLine struct {
	stock.DocumentLine
	Shelf string `json:"shelf"`
}

// Return is parts that a mechanic gave back.
type Return struct {
	ID, Number, JobID, WarehouseID, Note, OccurredAt string
	Lines                                            []domain.Returned
	LedgerIDs                                        []int64 // of each line, on the stock card
}

// ---------- the repair plan ----------

type PlanView struct {
	Open  int       `json:"open"`
	Close int       `json:"close"`
	Room  int       `json:"room"` // vehicles at the same time
	Kinds []string  `json:"kinds"`
	Now   PlanNow   `json:"now"`
	Days  []PlanDay `json:"days"`
	Ahead PlanAhead `json:"ahead"`
}

// PlanAhead is tomorrow in one sentence.
type PlanAhead struct {
	Day    string         `json:"day"`
	Closed bool           `json:"closed"`
	Jobs   int            `json:"jobs"`
	Booked int            `json:"booked"`
	Load   domain.DayLoad `json:"load"`
	Calm   int            `json:"calm"` // the quietest two hours begin at this hour
}
type PlanNow struct {
	Day  string  `json:"day"`
	Hour float64 `json:"hour"`
}
type PlanDay struct {
	Day    string         `json:"day"`
	Closed bool           `json:"closed"`
	Jobs   int            `json:"jobs"`   // vehicles, booked ones among them
	Booked int            `json:"booked"` // vehicles that still have to come
	Load   domain.DayLoad `json:"load"`
	Hours  []int          `json:"hours"` // vehicles at work in each hour
	Blocks []PlanBlock    `json:"blocks"`
}
type PlanBlock struct {
	ID           string          `json:"id"`
	Number       string          `json:"number"`
	Plate        string          `json:"plate"`
	PlateColor   string          `json:"plate_color"`
	VehicleName  string          `json:"vehicle_name"`
	CustomerName string          `json:"customer_name"`
	Technician   string          `json:"technician"`
	Bay          string          `json:"bay"`
	Stage        domain.JobStage `json:"stage"`
	Late         bool            `json:"late"`
	Kind         string          `json:"kind"`
	Guess        bool            `json:"guess"`
	More         bool            `json:"more"`
	Work         []string        `json:"work"`
	Booking      string          `json:"booking"` // waiting or confirmed; empty for a job
	Phone        string          `json:"phone"`   // of who booked
	Start        float64         `json:"start"`
	End          float64         `json:"end"`
}
type LabourRow struct {
	JobID    string  `json:"job_id"`
	Name     string  `json:"name"`
	Hours    float64 `json:"hours"`
	Qty      float64 `json:"qty"`
	Category string  `json:"category"`
}

// ---------- bookings ----------

type BookingPage struct {
	Demo    bool          `json:"demo"` // bookings stay in this browser
	On      bool          `json:"on"`
	Name    string        `json:"name"`
	Logo    string        `json:"logo"`
	Accent  string        `json:"accent"`
	Address string        `json:"address"`
	Phone   string        `json:"phone"`
	Note    string        `json:"note"`
	Open    int           `json:"open"`
	Close   int           `json:"close"`
	Types   []BookingType `json:"types"`
}
type BookingType struct {
	ID    string        `json:"id"`
	Label string        `json:"label"`
	Kinds []string      `json:"kinds"`
	Makes []BookingMake `json:"makes"`
}
type BookingMake struct {
	Name   string   `json:"name"`
	Models []string `json:"models"`
}
type BookingDay struct {
	Day    string        `json:"day"`
	Closed bool          `json:"closed"`
	Free   bool          `json:"free"`
	Hours  []BookingHour `json:"hours"`
}
type BookingHour struct {
	Hour int  `json:"hour"`
	Free bool `json:"free"`
}

// BookInput is what a customer fills in.
type BookInput struct {
	Type      string     `json:"type"`
	Plate     string     `json:"plate"`
	Make      string     `json:"make,omitempty"`
	Model     string     `json:"model,omitempty"`
	Kinds     []string   `json:"kinds,omitempty"`
	Complaint string     `json:"complaint,omitempty"`
	Name      string     `json:"name"`
	Phone     string     `json:"phone"`
	Day       string     `json:"day"`
	Hour      kernel.Num `json:"hour"`
	Website   string     `json:"website,omitempty"` // a trap for programs
}
type BookingMove struct {
	Day  string     `json:"day"`
	Hour kernel.Num `json:"hour"`
}

// MyBooking is what the customer's own link shows.
type MyBooking struct {
	Code      string               `json:"code"`
	Status    domain.BookingStatus `json:"status"`
	Open      bool                 `json:"open"` // it can still be moved or cancelled
	Day       string               `json:"day"`
	Hour      string               `json:"hour"`
	StartsAt  string               `json:"starts_at"`
	Type      string               `json:"type"`
	Plate     string               `json:"plate"`
	Vehicle   string               `json:"vehicle"`
	Kinds     []string             `json:"kinds"`
	Complaint string               `json:"complaint"`
	Name      string               `json:"name"`
}

// BookingInput is a booking as staff write it down.
type BookingInput struct {
	Name      string     `json:"name"`
	Phone     string     `json:"phone"`
	Plate     string     `json:"plate"`
	Type      string     `json:"type"`
	Make      string     `json:"make,omitempty"`
	Model     string     `json:"model,omitempty"`
	Kinds     []string   `json:"kinds,omitempty"`
	Complaint string     `json:"complaint,omitempty"`
	StartsAt  string     `json:"starts_at"`
	Hours     kernel.Num `json:"hours,omitempty"` // guessed from the kinds of work when empty
	Note      string     `json:"note,omitempty"`
}
type BookingRow struct {
	domain.Booking
	Day         string   `json:"day"`
	Kinds       []string `json:"kinds"`
	Overdue     bool     `json:"overdue"`
	VehicleID   string   `json:"vehicle_id"` // when the plate is known
	VehicleName string   `json:"vehicle_name"`
	PlateColor  string   `json:"plate_color"`
	Owner       string   `json:"owner"` // in the books
}
type BookingList struct {
	Today string       `json:"today"`
	Rows  []BookingRow `json:"rows"`
}

// ---------- money and figures ----------

type ReceiptInput struct {
	Kind       domain.MoneyKind `json:"kind,omitempty"`
	JobID      string           `json:"job_id,omitempty"`
	CustomerID string           `json:"customer_id,omitempty"` // without a job: for the opening balance
	Amount     kernel.Num       `json:"amount"`
	Method     string           `json:"method,omitempty"`
	Note       string           `json:"note,omitempty"`
	OccurredAt string           `json:"occurred_at,omitempty"`
}
type ReceiptFilter struct {
	ID, Kind, Method, Customer, Job, From, To, Query string
	Limit                                            int
}
type ReceiptRow struct {
	domain.Receipt
	CustomerName    string  `json:"customer_name"`
	CustomerPhone   string  `json:"customer_phone"`
	CustomerAddress string  `json:"customer_address"`
	JobNumber       *string `json:"job_number"`
	Plate           *string `json:"plate"`
	PlateColor      *string `json:"plate_color"`
}
type ReceiptList struct {
	Count     int          `json:"count"`
	Collected int64        `json:"collected"`
	Refunded  int64        `json:"refunded"`
	Rows      []ReceiptRow `json:"rows"`
}

type GarageOverview struct {
	Today          string                  `json:"today"`
	Inside         int                     `json:"inside"`
	Stages         map[domain.JobStage]int `json:"stages"`
	Jobs           []JobRow                `json:"jobs"`
	Revenue        int64                   `json:"revenue"` // this month, without tax
	Profit         int64                   `json:"profit"`
	PartsNet       int64                   `json:"parts_net"`
	LabourNet      int64                   `json:"labour_net"`
	RevenueBefore  int64                   `json:"revenue_before"` // last month up to the same day
	DoneMonth      int                     `json:"done_month"`
	CashToday      int64                   `json:"cash_today"`
	Flows          []GarageFlow            `json:"flows"`
	Needs          []Need                  `json:"needs"`
	NeedsCount     int                     `json:"needs_count"`
	NeedsWaiting   int                     `json:"needs_waiting"`
	Reminders      []VehicleRow            `json:"reminders"`
	RemindersCount int                     `json:"reminders_count"`
	Receivable     int64                   `json:"receivable"`
	Owing          []Owing                 `json:"owing"`
	StockValue     int64                   `json:"stock_value"`
	SKU            int                     `json:"sku"`
	Low            int                     `json:"low"`
	Unused         bool                    `json:"unused"` // no job was ever written
	HasItems       bool                    `json:"has_items"`
}
type GarageFlow struct {
	Day    string `json:"day"`
	Parts  int64  `json:"parts"`
	Labour int64  `json:"labour"`
	Jobs   int    `json:"jobs"`
}
type Owing struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Phone      string `json:"phone"`
	Receivable int64  `json:"receivable"`
}

// SoldLine is a line of a delivered job, for the report.
type SoldLine struct {
	domain.Line
	Code     *string `json:"code"`
	ItemUnit *string `json:"item_unit"`
}
type GarageReport struct {
	From          string           `json:"from"`
	To            string           `json:"to"`
	Jobs          int              `json:"jobs"`
	Revenue       int64            `json:"revenue"`
	PartsNet      int64            `json:"parts_net"`
	LabourNet     int64            `json:"labour_net"`
	Cost          int64            `json:"cost"`
	Profit        int64            `json:"profit"`
	Tax           int64            `json:"tax"`
	CommissionPct float64          `json:"commission_pct"`
	Technicians   []TechnicianLine `json:"technicians"`
	Parts         []SoldPart       `json:"parts"`
	Services      []SoldService    `json:"services"`
	Makes         []SoldMake       `json:"makes"`
	Warranty      int              `json:"warranty"`
}
type TechnicianLine struct {
	Name       string  `json:"name"`
	Jobs       int     `json:"jobs"`
	Hours      float64 `json:"hours"`
	Net        int64   `json:"net"`
	Commission int64   `json:"commission"`
}
type SoldPart struct {
	ID   string  `json:"id"`
	Code string  `json:"code"`
	Name string  `json:"name"`
	Unit string  `json:"unit"`
	Qty  float64 `json:"qty"`
	Net  int64   `json:"net"`
}
type SoldService struct {
	Name string  `json:"name"`
	Qty  float64 `json:"qty"`
	Net  int64   `json:"net"`
}
type SoldMake struct {
	Name string `json:"name"`
	Jobs int    `json:"jobs"`
	Net  int64  `json:"net"`
}

type Found struct {
	Vehicles  []FoundVehicle  `json:"vehicles"`
	Parts     []FoundPart     `json:"parts"`
	Jobs      []FoundJob      `json:"jobs"`
	Customers []FoundCustomer `json:"customers"`
}
type FoundVehicle struct {
	ID            string `json:"id"`
	Plate         string `json:"plate"`
	PlateColor    string `json:"plate_color"`
	Name          string `json:"name"`
	CustomerName  string `json:"customer_name"`
	CustomerPhone string `json:"customer_phone"`
	Inside        bool   `json:"inside"`
}
type FoundPart struct {
	ID        string  `json:"id"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Unit      string  `json:"unit"`
	Available float64 `json:"available"`
	Shelf     string  `json:"shelf"`
	Price     int64   `json:"price"`
	Category  *string `json:"category"`
}
type FoundJob struct {
	ID          string           `json:"id"`
	Number      string           `json:"number"`
	Plate       string           `json:"plate"`
	PlateColor  string           `json:"plate_color"`
	VehicleName string           `json:"vehicle_name"`
	Status      domain.JobStatus `json:"status"`
}
type FoundCustomer struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Code  string `json:"code"`
}
