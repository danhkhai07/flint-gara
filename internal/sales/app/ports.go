package app

import (
	"context"

	parcel "flintsoftware.vn/flint-gara/internal/delivery/domain"
	stock "flintsoftware.vn/flint-gara/internal/inventory/app"
	goods "flintsoftware.vn/flint-gara/internal/inventory/domain"
	"flintsoftware.vn/flint-gara/internal/sales/domain"
)

// Ports: what the use cases need from outside.

// Store keeps what the rules work on. The sqlite package provides it.
type Store interface {
	Tx(ctx context.Context, fn func(ctx context.Context) error) error
	Next(ctx context.Context, kind string) (string, error) // the next number of a quote, order, collect, refund, return or customer
	Goods(ctx context.Context, ids []string) (map[string]Goods, error)

	Customer(ctx context.Context, id string) (*domain.Customer, error)
	Customers(ctx context.Context) ([]domain.Customer, error)
	CustomerCodeTaken(ctx context.Context, code, exceptID string) (bool, error)
	CustomerLosesGroup(ctx context.Context, groups []string) (name string, err error) // someone in a group that is not in the list
	SaveCustomer(ctx context.Context, c domain.Customer, isNew bool) error
	MoveCustomer(ctx context.Context, from, to string) error // papers and money, and then from is gone

	Doc(ctx context.Context, kind domain.Kind, id string) (*domain.Doc, error)
	SaveDoc(ctx context.Context, d *domain.Doc, isNew bool) error
	SaveDocStatus(ctx context.Context, d *domain.Doc) error // everything but the lines
	DeleteDoc(ctx context.Context, id string) error
	OrdersOf(ctx context.Context, quoteID string) ([]DocRef, error)
	HasReceipts(ctx context.Context, orderID string, cancelledToo bool) (bool, error)

	LinkIssue(ctx context.Context, documentID, orderID string) error
	Issues(ctx context.Context, orderID string, cancelledToo bool) (documentIDs []string, err error)
	OrderOfIssue(ctx context.Context, documentID string) (*DocRef, error)

	Return(ctx context.Context, id string) (*domain.Return, error)
	SaveReturn(ctx context.Context, r *domain.Return) error
	CancelReturn(ctx context.Context, id string) error // with the refunds that belong to it
	LinkReturnMoves(ctx context.Context, returnID string, ledgerIDs []int64) error
	SaveReceipt(ctx context.Context, r domain.Receipt) error
	CancelReceipt(ctx context.Context, id string) error
	RefundsOf(ctx context.Context, returnID string) ([]domain.Receipt, error) // without the cancelled ones
}

// Goods is what a sale needs to know about an item.
type Goods struct {
	ID    string `json:"id"`
	Code  string `json:"code"`
	Price int64  `json:"price"`
}

// Ledger hands the books what is stored and what has changed since they were last worked out.
type Ledger interface {
	Writing(ctx context.Context) bool
	Memo(ctx context.Context) map[any]any
	AfterCommit(ctx context.Context, do func())
	LastChange(ctx context.Context) (int64, error)
	Changes(ctx context.Context, after int64) ([]Change, error)
	ForgetChanges(ctx context.Context, before int64) error
	// These return everything when the list is nil.
	Facts(ctx context.Context, orderIDs []string) ([]domain.Facts, error)
	Openings(ctx context.Context, customerIDs []string) (map[string]int64, error)
	Money(ctx context.Context, customerIDs []string) (map[string][]domain.Money, error)
}
type Change struct {
	ID         int64   `json:"id"`
	OrderID    *string `json:"order_id"`
	CustomerID *string `json:"customer_id"`
}

// Reports answers the questions of the screens.
type Reports interface {
	DocIndex(ctx context.Context, kind domain.Kind, f DocFilter) ([]DocEntry, error) // newest first; payment, stage and query are not looked at
	DocHeads(ctx context.Context, ids []string) (map[string]DocHead, error)
	DocPeeks(ctx context.Context, ids []string) (map[string][]ItemPeek, error)
	ReturnPeeks(ctx context.Context, ids []string) (map[string][]ItemPeek, error)
	LinesOf(ctx context.Context, d *domain.Doc) ([]StoredLine, error)
	SearchTexts(ctx context.Context) (map[string]string, error) // by customer: name, code and phone

	ReturnHeads(ctx context.Context, id string, f ReturnFilter) ([]ReturnHead, error)
	ReturnLines(ctx context.Context, returnID string) ([]ReturnLineView, error)
	ReceiptIndex(ctx context.Context, f ReceiptFilter) ([]ReceiptRow, error)
	ReceiptRow(ctx context.Context, id string) (*ReceiptRow, error)
	ReceiptsOf(ctx context.Context, orderID, returnID string) ([]domain.Receipt, error)
	ReturnsByMove(ctx context.Context, itemID string) (map[int64]DocRef, error)

	SoldSince(ctx context.Context, at string) (map[string]float64, error)
	TopItems(ctx context.Context, since string) ([]TopItem, error)
	MoneySince(ctx context.Context, at string) ([]domain.Money, error)
	Used(ctx context.Context) (hasDocs, hasItems bool, err error)
}

// DocEntry is what counting and filtering a list needs, so that only the page on screen is read in full.
type DocEntry struct {
	ID         string        `json:"id"`
	Kind       domain.Kind   `json:"kind"`
	Number     string        `json:"number"`
	CustomerID string        `json:"customer_id"`
	Status     domain.Status `json:"status"`
	ValidUntil string        `json:"valid_until"`
	Total      int64         `json:"total"`
	Note       string        `json:"note"`
}
type ItemPeek struct {
	Doc  string `json:"doc"`
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Stock is the warehouse next door. Goods only move through it.
type Stock interface {
	Warehouse(ctx context.Context, id string) (*goods.Warehouse, error)
	Warehouses(ctx context.Context) ([]stock.WarehouseView, error)
	SaveDocument(ctx context.Context, id string, in stock.DocumentInput) (string, error)
	CancelDocument(ctx context.Context, id string) error
	TakeBack(ctx context.Context, in stock.TakeBack) (ledgerIDs []int64, err error)
	Images(ctx context.Context) (map[string]string, error)
	Stock(ctx context.Context, f stock.StockFilter) ([]stock.StockRow, error)
	ItemDetail(ctx context.Context, id string) (*stock.ItemDetail, error)
	DocumentView(ctx context.Context, id string) (*stock.DocumentView, error)
}

// Shipping sends parcels. The money that carriers still have to hand over is known there.
type Shipping interface {
	Ship(ctx context.Context, in parcel.Input) (string, error)
	ShipmentsOf(ctx context.Context, orderID string) ([]parcel.Shipment, error)
	OnTheWay(ctx context.Context) ([]parcel.Shipment, error)
	FromShipment(ctx context.Context, returnID string) (bool, error)
	Held(ctx context.Context, customerIDs []string) (map[string]int64, error) // cash by order; everything when the list is nil
}

// Till says which cash shift the money of this request belongs to.
type Till interface {
	Shift(ctx context.Context) (*string, error)
	TakenBack(ctx context.Context, r domain.Receipt) error // a receipt that was just cancelled
}
