// Package app holds the use cases of the garage: each public method is one thing a person can do or look at.
package app

import (
	"context"

	"flintsoftware.vn/flint-gara/internal/garage/domain"
	stock "flintsoftware.vn/flint-gara/internal/inventory/app"
	"flintsoftware.vn/flint-gara/internal/platform/config"
)

type Service struct {
	Store
	Stock  Stock
	Config *config.Live
}

// Store saves and loads what the rules work on, and answers the questions of the screens. A thing that is not there is nil.
type Store interface {
	Tx(ctx context.Context, fn func(ctx context.Context) error) error

	Customer(ctx context.Context, id string) (*domain.Customer, error)
	CustomerByCode(ctx context.Context, code string) (*domain.Customer, error)
	CustomerByPhone(ctx context.Context, phone string) (*domain.Customer, error) // without spaces
	SaveCustomer(ctx context.Context, c domain.Customer, isNew bool) error
	Accounts(ctx context.Context, id string) ([]CustomerRow, error) // of one customer, or of all by name
	Vehicle(ctx context.Context, id string) (*domain.Vehicle, error)
	VehicleByPlate(ctx context.Context, key string) (*domain.Vehicle, error)
	Vehicles(ctx context.Context, customerID string) ([]domain.Vehicle, error) // oldest first; of everybody without a customer
	SaveVehicle(ctx context.Context, v domain.Vehicle, isNew bool) error
	Visits(ctx context.Context, vehicleID string) ([]domain.Visit, error) // oldest first, without cancelled jobs
	PastWork(ctx context.Context, vehicleID string) ([]PastLine, error)   // of delivered jobs, newest first

	Service(ctx context.Context, id string) (*domain.Service, error)
	Services(ctx context.Context) ([]domain.Service, error)
	SaveService(ctx context.Context, s domain.Service, isNew bool) error
	Kit(ctx context.Context, id string) (*domain.Kit, error)
	Kits(ctx context.Context) ([]domain.Kit, error)
	KitLines(ctx context.Context) ([]KitLineRow, error)
	SaveKit(ctx context.Context, k domain.Kit, lines []domain.KitPart, isNew bool) error

	Parts(ctx context.Context) (map[string]PartFacts, error)
	Part(ctx context.Context, id string) (*PartFacts, error)
	SaveTerms(ctx context.Context, t domain.Terms) error
	Fitments(ctx context.Context, itemID string) (map[string][]domain.Fitment, error) // of one part, or of all
	SaveFitments(ctx context.Context, itemID string, list []domain.Fitment) error
	Shelves(ctx context.Context) ([]ShelfRow, error)
	SaveShelf(ctx context.Context, s ShelfRow) error // an empty name takes it away
	Balances(ctx context.Context) (map[domain.Shelf]float64, error)
	Wanted(ctx context.Context) ([]domain.Wanted, error) // oldest job first
	Incoming(ctx context.Context) (map[string]float64, error)
	Used(ctx context.Context, since string) (map[string]float64, error)
	LastBought(ctx context.Context) (map[string]Bought, error)
	MovesOfJobs(ctx context.Context, itemID string) ([]MoveOfJob, error)

	Job(ctx context.Context, id string) (*domain.Job, error)
	JobInside(ctx context.Context, vehicleID, exceptJobID string) (*domain.Job, error)
	SaveJob(ctx context.Context, j domain.Job, isNew bool) error
	Lines(ctx context.Context, jobID string) ([]domain.Line, error)
	SaveLines(ctx context.Context, jobID string, lines []domain.Line) error
	Handed(ctx context.Context, jobID string) ([]HandedRow, error) // of one job, or of all
	LinkIssue(ctx context.Context, documentID, jobID string) error
	JobOfIssue(ctx context.Context, documentID string) (*JobLink, error)
	SaveReturn(ctx context.Context, r Return) error
	JobRows(ctx context.Context, f JobFilter) ([]JobRow, error)
	WorkCounts(ctx context.Context) (map[string]WorkCount, error)
	WorkNames(ctx context.Context) (map[string][]string, error) // what is still to be done, labour first
	Labour(ctx context.Context) ([]LabourRow, error)
	LineViews(ctx context.Context, jobID, warehouseID string) ([]LineView, error)
	Issues(ctx context.Context, jobID string) ([]SlipView, error)
	Returns(ctx context.Context, jobID string) ([]SlipView, error)

	Receipt(ctx context.Context, id string) (*domain.Receipt, error)
	SaveReceipt(ctx context.Context, r domain.Receipt, isNew bool) error
	Receipts(ctx context.Context, f ReceiptFilter) ([]ReceiptRow, error) // newest first
	Paid(ctx context.Context, jobID string) (map[string]int64, error)    // of one job, or of all
	CashSince(ctx context.Context, at string) (int64, error)
	SoldLines(ctx context.Context) ([]SoldLine, error) // agreed lines of delivered jobs
	OutsideCosts(ctx context.Context) (map[string]int64, error)

	Booking(ctx context.Context, id string) (*domain.Booking, error)
	BookingByCode(ctx context.Context, code string) (*domain.Booking, error)
	SaveBooking(ctx context.Context, b domain.Booking, isNew bool) error
	Expected(ctx context.Context) ([]domain.Booking, error)                     // vehicles that should still come, soonest first
	ClosedBookings(ctx context.Context, since string) ([]domain.Booking, error) // the others, latest first

	NextNumber(ctx context.Context, kind Series) (string, error)
	CodeTaken(ctx context.Context, kind Series, code, exceptID string) (bool, error)
}

// Series are the things with numbers of their own.
type Series string

const (
	CustomerCode  Series = "customer"
	ServiceCode   Series = "service"
	JobNumber     Series = "job"
	ReturnNumber  Series = "job_return"
	CollectNumber Series = "collect"
	RefundNumber  Series = "refund"
)

// Stock is the warehouse. Handing a part to a mechanic is a real issue there, so stock and cost are always its numbers.
type Stock interface {
	SaveItem(ctx context.Context, id string, in stock.ItemInput) (string, error)
	ItemDetail(ctx context.Context, id string) (*stock.ItemDetail, error)
	Stock(ctx context.Context, f stock.StockFilter) ([]stock.StockRow, error)
	Warehouses(ctx context.Context) ([]stock.WarehouseView, error)
	SaveDocument(ctx context.Context, id string, in stock.DocumentInput) (string, error)
	DocumentView(ctx context.Context, id string) (*stock.DocumentView, error)
	TakeBack(ctx context.Context, in stock.TakeBack) (ledgerIDs []int64, err error)
}
