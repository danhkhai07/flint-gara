// Package sales is the domain of selling (bán hàng): customers, quotes, orders, returns, receipts and debt.
package sales

import (
	"context"
	"net/url"
	"strconv"

	stock "flintsoftware.vn/flint-gara/internal/inventory/app"
	"flintsoftware.vn/flint-gara/internal/platform/config"
	"flintsoftware.vn/flint-gara/internal/platform/database"
	"flintsoftware.vn/flint-gara/internal/platform/events"
	"flintsoftware.vn/flint-gara/internal/platform/numbering"
	"flintsoftware.vn/flint-gara/internal/platform/router"
	"flintsoftware.vn/flint-gara/internal/sales/app"
	"flintsoftware.vn/flint-gara/internal/sales/domain"
	"flintsoftware.vn/flint-gara/internal/sales/sqlite"
)

const Name = "sales"

var (
	Migrations = sqlite.Migrations
	Tables     = sqlite.Tables
)

// New needs Shipping and Till to be filled in before the first use.
func New(db *database.DB, cfg *config.Live, bus *events.Bus, numbers numbering.Numbering, warehouse app.Stock) *app.Service {
	s := &app.Service{Store: sqlite.Store{DB: db, Numbers: numbers}, Reports: sqlite.Reports{DB: db}, Stock: warehouse, Config: cfg}
	s.Books = &app.Bookkeeper{Ledger: sqlite.Ledger{DB: db}, Config: cfg, Held: func(ctx context.Context, customers []string) (map[string]int64, error) {
		return s.Shipping.Held(ctx, customers)
	}}
	s.Listen(bus)
	return s
}

func page(q url.Values) app.Page {
	offset, _ := strconv.Atoi(q.Get("offset"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	return app.Page{Offset: offset, Limit: limit, All: q.Get("all") != ""}
}
func docFilter(q url.Values) app.DocFilter {
	return app.DocFilter{Customer: q.Get("customer"), Warehouse: q.Get("warehouse"), Salesperson: q.Get("salesperson"), Channel: q.Get("channel"),
		From: q.Get("from"), To: q.Get("to"), Query: q.Get("q"), Payment: q.Get("payment"), Stage: q.Get("stage"), Page: page(q)}
}

// Routes must come before those of the warehouse, because sales adds to some of its pages.
func Routes(r *router.Router, s *app.Service) {
	get := func(path string, do func(ctx context.Context, q *router.Request) (any, error)) {
		r.Handle("GET "+path, func(ctx context.Context, q *router.Request) (router.Response, error) { return router.OK(do(ctx, q)) })
	}
	file := func(path, name string, do func(ctx context.Context, q *router.Request) (string, error)) {
		r.Handle("GET "+path, func(ctx context.Context, q *router.Request) (router.Response, error) {
			csv, err := do(ctx, q)
			return router.Response{Status: 200, Body: csv, Type: "text/csv; charset=utf-8", Filename: name}, err
		})
	}
	get("/api/sales/overview", func(ctx context.Context, _ *router.Request) (any, error) { return s.Overview(ctx) })
	get("/api/sales/stock", func(ctx context.Context, q *router.Request) (any, error) {
		return s.Sellable(ctx, stock.StockFilter{Warehouse: q.Query.Get("warehouse"), Category: q.Query.Get("category"), Query: q.Query.Get("q"), State: q.Query.Get("filter")})
	})
	get("/api/items/{id}", func(ctx context.Context, q *router.Request) (any, error) { return s.ItemDetail(ctx, q.Param("id")) })
	get("/api/documents/{id}", func(ctx context.Context, q *router.Request) (any, error) { return s.DocumentView(ctx, q.Param("id")) })
	file("/api/orders.csv", "orders.csv", func(ctx context.Context, q *router.Request) (string, error) {
		return s.OrdersCSV(ctx, docFilter(q.Query))
	})
	file("/api/debts.csv", "debts.csv", func(ctx context.Context, _ *router.Request) (string, error) { return s.DebtsCSV(ctx) })

	get("/api/customers", func(ctx context.Context, _ *router.Request) (any, error) { return s.CustomerRows(ctx) })
	get("/api/customers/{id}", func(ctx context.Context, q *router.Request) (any, error) { return s.CustomerDetail(ctx, q.Param("id")) })
	router.Save(r, "/api/customers", s.SaveCustomer)

	get("/api/receipts", func(ctx context.Context, q *router.Request) (any, error) {
		v := q.Query
		return s.Receipts(ctx, app.ReceiptFilter{Customer: v.Get("customer"), Kind: v.Get("kind"), Method: v.Get("method"), Status: v.Get("status"), From: v.Get("from"), To: v.Get("to"), Query: v.Get("q"), Page: page(v)})
	})
	get("/api/receipts/{id}", func(ctx context.Context, q *router.Request) (any, error) { return s.Receipt(ctx, q.Param("id")) })
	r.Handle("POST /api/receipts", router.Create(s.SaveReceipt, s.Receipt))
	r.Handle("POST /api/receipts/{id}/cancel", router.Change(func(ctx context.Context, id string, _ struct{}) error { return s.CancelReceipt(ctx, id) }, s.Receipt))

	get("/api/returns", func(ctx context.Context, q *router.Request) (any, error) {
		v := q.Query
		return s.Returns(ctx, app.ReturnFilter{Customer: v.Get("customer"), Warehouse: v.Get("warehouse"), Reason: v.Get("reason"), From: v.Get("from"), To: v.Get("to"), Query: v.Get("q"), State: v.Get("state")})
	})
	get("/api/returns/{id}", func(ctx context.Context, q *router.Request) (any, error) { return s.ReturnView(ctx, q.Param("id")) })
	r.Handle("POST /api/returns", router.Create(s.SaveReturn, s.ReturnView))
	r.Handle("POST /api/returns/{id}/cancel", router.Change(func(ctx context.Context, id string, _ struct{}) error { return s.CancelReturn(ctx, id) }, s.ReturnView))

	quote := func(ctx context.Context, id string) (*app.DocView, error) { return s.DocView(ctx, domain.Quote, id) }
	order := func(ctx context.Context, id string) (*app.DocView, error) { return s.DocView(ctx, domain.Order, id) }
	for _, k := range []struct {
		path string
		kind domain.Kind
		save func(ctx context.Context, id string, in app.DocInput) (string, error)
		view func(ctx context.Context, id string) (*app.DocView, error)
	}{{"/api/quotes", domain.Quote, s.SaveQuote, quote}, {"/api/orders", domain.Order, s.SaveOrder, order}} {
		get(k.path, func(ctx context.Context, q *router.Request) (any, error) {
			return s.Docs(ctx, k.kind, docFilter(q.Query))
		})
		get(k.path+"/{id}", func(ctx context.Context, q *router.Request) (any, error) { return k.view(ctx, q.Param("id")) })
		r.Handle("POST "+k.path, router.Create(func(ctx context.Context, in app.DocInput) (string, error) { return k.save(ctx, "", in) }, k.view))
		r.Handle("PUT "+k.path+"/{id}", router.Change(func(ctx context.Context, id string, in app.DocInput) error { _, err := k.save(ctx, id, in); return err }, k.view))
		r.Handle("DELETE "+k.path+"/{id}", func(ctx context.Context, q *router.Request) (router.Response, error) {
			return router.OK(router.Done, s.DeleteDraft(ctx, k.kind, q.Param("id")))
		})
	}
	r.Handle("POST /api/quotes/{id}/send", router.Change(func(ctx context.Context, id string, _ struct{}) error { return s.SendQuote(ctx, id) }, quote))
	r.Handle("POST /api/quotes/{id}/accept", router.Change(func(ctx context.Context, id string, _ struct{}) error { return s.AcceptQuote(ctx, id) }, quote))
	r.Handle("POST /api/quotes/{id}/reopen", router.Change(func(ctx context.Context, id string, _ struct{}) error { return s.ReopenQuote(ctx, id) }, quote))
	r.Handle("POST /api/quotes/{id}/reject", router.Change(func(ctx context.Context, id string, in app.ReasonInput) error {
		return s.RejectQuote(ctx, id, in.Reason)
	}, quote))
	r.Handle("POST /api/quotes/{id}/convert", func(ctx context.Context, q *router.Request) (router.Response, error) {
		id, err := s.ConvertQuote(ctx, q.Param("id"))
		if err != nil {
			return router.Response{}, err
		}
		return router.Created(order(ctx, id))
	})
	r.Handle("POST /api/orders/{id}/confirm", router.Change(func(ctx context.Context, id string, _ struct{}) error { return s.ConfirmOrder(ctx, id) }, order))
	r.Handle("POST /api/orders/{id}/reopen", router.Change(func(ctx context.Context, id string, _ struct{}) error { return s.ReopenOrder(ctx, id) }, order))
	r.Handle("POST /api/orders/{id}/cancel", router.Change(func(ctx context.Context, id string, in app.ReasonInput) error {
		return s.CancelOrder(ctx, id, in.Reason)
	}, order))
	r.Handle("POST /api/orders/{id}/deliver", router.Change(s.DeliverOrder, order))
	r.Handle("POST /api/orders/{id}/pick", router.Change(s.PickOrder, order))
}

var Types = []any{app.CustomerInput{}, app.CustomerRow{}, app.CustomerDetail{}, app.DocInput{}, app.DocList{}, app.DocView{}, app.DeliverInput{}, app.ReasonInput{}, app.PickInput{},
	app.ReturnInput{}, app.ReturnList{}, app.ReturnView{}, app.ReceiptInput{}, app.ReceiptList{}, app.Sellable{}, app.ItemDetail{}, app.DocumentView{}, app.Overview{}}
var Unions = []any{domain.Stages, domain.Payments}
