// Package garage is the domain of repairing vehicles (gara): customers with their vehicles, repair jobs, labour and
// kits, parts held for jobs, what to buy, reminders and the repair plan. It is built on the warehouse.
package garage

import (
	"context"
	"math"
	"net/url"
	"strconv"

	"flintsoftware.vn/flint-gara/internal/access"
	"flintsoftware.vn/flint-gara/internal/garage/app"
	"flintsoftware.vn/flint-gara/internal/garage/domain"
	"flintsoftware.vn/flint-gara/internal/garage/sqlite"
	stock "flintsoftware.vn/flint-gara/internal/inventory/app"
	"flintsoftware.vn/flint-gara/internal/platform/config"
	"flintsoftware.vn/flint-gara/internal/platform/database"
	"flintsoftware.vn/flint-gara/internal/platform/events"
	"flintsoftware.vn/flint-gara/internal/platform/numbering"
	"flintsoftware.vn/flint-gara/internal/platform/router"
)

const Name = "garage"

var (
	Migrations = sqlite.Migrations
	Tables     = sqlite.Tables
)

func New(db *database.DB, cfg *config.Live, bus *events.Bus, numbers numbering.Numbering, warehouse app.Stock) *app.Service {
	s := &app.Service{Store: sqlite.Store{DB: db, Numbers: numbers}, Stock: warehouse, Config: cfg}
	events.On(bus, s.IssueCancelled)
	return s
}

func number(text string) int {
	n, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0
	}
	return int(math.Floor(min(1e6, max(-1e6, n)) + .5))
}
func jobFilter(q url.Values) app.JobListFilter {
	return app.JobListFilter{JobFilter: app.JobFilter{Customer: q.Get("customer"), Vehicle: q.Get("vehicle"), Technician: q.Get("technician"), Adviser: q.Get("adviser"), Type: q.Get("type"), From: q.Get("from"), To: q.Get("to")},
		Query: q.Get("q"), Stage: q.Get("stage"), Limit: number(q.Get("limit")), All: q.Get("all") != ""}
}
func partFilter(q url.Values) app.PartFilter {
	return app.PartFilter{StockFilter: stock.StockFilter{Warehouse: q.Get("warehouse"), Category: q.Get("category"), Query: q.Get("q"), State: q.Get("state")},
		Vehicle: q.Get("vehicle"), Make: q.Get("make"), Model: q.Get("model"), Year: number(q.Get("year"))}
}

// Routes must come before those of the warehouse, because a garage knows more about its parts.
func Routes(r *router.Router, s *app.Service) {
	get := func(path string, do func(ctx context.Context, q *router.Request) (any, error)) {
		r.Handle("GET "+path, func(ctx context.Context, q *router.Request) (router.Response, error) { return router.OK(do(ctx, q)) })
	}
	file := func(path, name string, do func(ctx context.Context, q url.Values) (string, error)) {
		r.Handle("GET "+path, func(ctx context.Context, q *router.Request) (router.Response, error) {
			csv, err := do(ctx, q.Query)
			return router.Response{Status: 200, Body: csv, Type: "text/csv; charset=utf-8", Filename: name}, err
		})
	}
	get("/api/garage/overview", func(ctx context.Context, _ *router.Request) (any, error) { return s.Overview(ctx) })
	get("/api/board", func(ctx context.Context, _ *router.Request) (any, error) { return s.Board(ctx) })
	get("/api/plan", func(ctx context.Context, q *router.Request) (any, error) {
		days := number(q.Query.Get("days"))
		if days == 0 {
			days = 7
		}
		return s.Plan(ctx, q.Query.Get("from"), days)
	})
	get("/api/report", func(ctx context.Context, q *router.Request) (any, error) {
		return s.Report(ctx, q.Query.Get("from"), q.Query.Get("to"))
	})
	get("/api/search", func(ctx context.Context, q *router.Request) (any, error) { return s.Search(ctx, q.Query.Get("q")) })

	get("/api/customers", func(ctx context.Context, _ *router.Request) (any, error) { return s.Customers(ctx) })
	get("/api/customers/{id}", func(ctx context.Context, q *router.Request) (any, error) { return s.CustomerDetail(ctx, q.Param("id")) })
	router.Save(r, "/api/customers", s.SaveCustomer)
	r.Handle("POST /api/customers/{id}/collect", router.Change(s.CollectDebt, s.CustomerDetail))
	get("/api/vehicles", func(ctx context.Context, _ *router.Request) (any, error) { return s.VehicleList(ctx) })
	get("/api/vehicles/{id}", func(ctx context.Context, q *router.Request) (any, error) { return s.VehicleDetail(ctx, q.Param("id")) })
	router.Save(r, "/api/vehicles", s.SaveVehicle)
	r.Handle("POST /api/vehicles/{id}/remind", router.Change(s.Remind, done))
	get("/api/reminders", func(ctx context.Context, _ *router.Request) (any, error) { return s.Reminders(ctx) })

	get("/api/services", func(ctx context.Context, _ *router.Request) (any, error) { return s.Services(ctx) })
	router.Save(r, "/api/services", s.SaveService)
	get("/api/kits", func(ctx context.Context, _ *router.Request) (any, error) { return s.KitList(ctx) })
	router.Save(r, "/api/kits", s.SaveKit)
	get("/api/parts", func(ctx context.Context, q *router.Request) (any, error) { return s.PartList(ctx, partFilter(q.Query)) })
	file("/api/parts.csv", "parts.csv", func(ctx context.Context, q url.Values) (string, error) { return s.PartsCSV(ctx, partFilter(q)) })
	get("/api/items/{id}", func(ctx context.Context, q *router.Request) (any, error) { return s.PartDetail(ctx, q.Param("id")) })
	router.Save(r, "/api/items", s.SavePart)
	get("/api/needs", func(ctx context.Context, _ *router.Request) (any, error) { return s.Needs(ctx) })
	file("/api/needs.csv", "needs.csv", func(ctx context.Context, _ url.Values) (string, error) { return s.NeedsCSV(ctx) })
	r.Handle("POST /api/needs/order", func(ctx context.Context, q *router.Request) (router.Response, error) {
		var in app.PurchaseInput
		if err := q.Decode(&in); err != nil {
			return router.Response{}, err
		}
		return router.Created(s.Purchase(ctx, in))
	})
	get("/api/documents/{id}", func(ctx context.Context, q *router.Request) (any, error) { return s.Document(ctx, q.Param("id")) })

	get("/api/jobs", func(ctx context.Context, q *router.Request) (any, error) { return s.Jobs(ctx, jobFilter(q.Query)) })
	file("/api/jobs.csv", "jobs.csv", func(ctx context.Context, q url.Values) (string, error) { return s.JobsCSV(ctx, jobFilter(q)) })
	get("/api/jobs/{id}", func(ctx context.Context, q *router.Request) (any, error) { return s.JobView(ctx, q.Param("id")) })
	r.Handle("POST /api/jobs", router.Create(func(ctx context.Context, in app.JobInput) (string, error) { return s.WriteJob(ctx, "", in) }, s.JobView))
	r.Handle("PUT /api/jobs/{id}", router.Change(func(ctx context.Context, id string, in app.JobInput) error {
		_, err := s.WriteJob(ctx, id, in)
		return err
	}, s.JobView))
	step(r, "start", s, s.Start)
	step(r, "answer", s, s.Answer)
	step(r, "issue", s, s.Issue)
	step(r, "return", s, s.GiveBack)
	step(r, "ready", s, s.Finish)
	step(r, "deliver", s, s.Deliver)
	step(r, "cancel", s, s.Cancel)
	step(r, "rework", s, s.Rework)
	step(r, "reopen", s, s.Reopen)
	step(r, "assign", s, s.Assign)
	step(r, "tick", s, s.Tick)

	get("/api/bookings", func(ctx context.Context, _ *router.Request) (any, error) { return s.BookingList(ctx) })
	get("/api/bookings/{id}", func(ctx context.Context, q *router.Request) (any, error) { return s.BookingView(ctx, q.Param("id")) })
	router.Save(r, "/api/bookings", s.WriteBooking)
	r.Handle("POST /api/bookings/{id}/confirm", router.Change(s.ConfirmBooking, s.BookingView))
	r.Handle("POST /api/bookings/{id}/cancel", router.Change(s.CancelBooking, s.BookingView))
	r.Handle("POST /api/bookings/{id}/miss", router.Change(s.MissBooking, s.BookingView))
	r.Handle("POST /api/bookings/{id}/receive", func(ctx context.Context, q *router.Request) (router.Response, error) {
		name := ""
		if p := access.Asker(ctx); p != nil {
			name = p.Name
		}
		id, err := s.ReceiveBooking(ctx, q.Param("id"), name)
		return router.OK(router.IDReply{ID: id}, err)
	})

	get("/api/receipts", func(ctx context.Context, q *router.Request) (any, error) {
		v := q.Query
		return s.ReceiptList(ctx, app.ReceiptFilter{Kind: v.Get("kind"), Method: v.Get("method"), Customer: v.Get("customer"), From: v.Get("from"), To: v.Get("to"), Query: v.Get("q"), Limit: number(v.Get("limit"))})
	})
	r.Handle("POST /api/receipts", router.Create(s.TakeMoney, s.ReceiptView))
	r.Handle("POST /api/receipts/{id}/cancel", router.Change(func(ctx context.Context, id string, _ app.ReasonInput) error { return s.CancelReceipt(ctx, id) }, done))
}

// PublicRoutes are what customers without an account use. They say which hours are free and show a booking to whoever
// has its secret link, nothing else.
func PublicRoutes(r *router.Router, s *app.Service) {
	r.Handle("GET /api/booking", func(ctx context.Context, _ *router.Request) (router.Response, error) {
		return router.OK(s.BookingPage(ctx))
	})
	r.Handle("GET /api/booking/days", func(ctx context.Context, q *router.Request) (router.Response, error) {
		return router.OK(s.FreeDays(ctx, q.Query.Get("type"), q.Query["kind"]))
	})
	r.Handle("POST /api/booking", func(ctx context.Context, q *router.Request) (router.Response, error) {
		var in app.BookInput
		if err := q.Decode(&in); err != nil {
			return router.Response{}, err
		}
		return router.Created(s.Book(ctx, in))
	})
	r.Handle("GET /api/booking/{code}", func(ctx context.Context, q *router.Request) (router.Response, error) {
		return router.OK(s.MyBooking(ctx, q.Param("code")))
	})
	r.Handle("GET /api/booking/{code}/days", func(ctx context.Context, q *router.Request) (router.Response, error) {
		return router.OK(s.MyFreeDays(ctx, q.Param("code")))
	})
	r.Handle("POST /api/booking/{code}/move", func(ctx context.Context, q *router.Request) (router.Response, error) {
		var in app.BookingMove
		if err := q.Decode(&in); err != nil {
			return router.Response{}, err
		}
		return router.OK(s.MoveMine(ctx, q.Param("code"), in))
	})
	r.Handle("POST /api/booking/{code}/cancel", func(ctx context.Context, q *router.Request) (router.Response, error) {
		return router.OK(s.CancelMine(ctx, q.Param("code")))
	})
}

func done(context.Context, string) (router.DoneReply, error) { return router.Done, nil }

func step[In any](r *router.Router, name string, s *app.Service, do func(ctx context.Context, id string, in In) error) {
	r.Handle("POST /api/jobs/{id}/"+name, router.Change(do, s.JobView))
}

var Types = []any{app.CustomerInput{}, app.CustomerRow{}, app.CustomerDetail{}, app.PayInput{}, app.VehicleInput{}, app.VehicleRow{}, app.VehicleDetail{}, app.RemindInput{}, app.ServiceInput{}, domain.Service{}, app.KitInput{}, app.KitView{},
	app.PartInput{}, app.PartRow{}, app.PartDetail{}, app.Need{}, app.PurchaseInput{}, app.PurchaseDraft{}, app.GarageDocument{}, app.JobInput{}, app.JobRow{}, app.JobList{}, app.JobView{}, app.AnswerInput{}, app.HandInput{}, app.WhenInput{},
	app.DeliverInput{}, app.AssignInput{}, app.TickInput{}, app.ReasonInput{}, app.ReceiptInput{}, app.ReceiptRow{}, app.ReceiptList{}, app.PlanView{}, app.BookingPage{}, app.BookingDay{}, app.BookInput{}, app.BookingMove{}, app.MyBooking{}, app.BookingInput{}, app.BookingList{}, app.GarageOverview{}, app.GarageReport{}, app.Found{}}
var Unions = []any{domain.JobStatuses, domain.JobStages, domain.WorkKinds, domain.WorkStates, domain.MoneyKinds, domain.Fits, domain.BookingStatuses, domain.DayLoads}
