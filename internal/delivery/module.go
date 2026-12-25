// Package delivery is the domain of parcels (giao hàng): carriers, tracking and cash on delivery.
package delivery

import (
	"context"

	"flintsoftware.vn/flint-gara/internal/delivery/app"
	"flintsoftware.vn/flint-gara/internal/delivery/domain"
	"flintsoftware.vn/flint-gara/internal/delivery/sqlite"
	"flintsoftware.vn/flint-gara/internal/platform/config"
	"flintsoftware.vn/flint-gara/internal/platform/database"
	"flintsoftware.vn/flint-gara/internal/platform/events"
	"flintsoftware.vn/flint-gara/internal/platform/numbering"
	"flintsoftware.vn/flint-gara/internal/platform/router"
)

const Name = "delivery"

var (
	Migrations = sqlite.Migrations
	Tables     = sqlite.Tables
)

func New(db *database.DB, cfg *config.Live, bus *events.Bus, numbers numbering.Numbering, orders app.Orders) *app.Service {
	s := &app.Service{Store: sqlite.Store{DB: db, Numbers: numbers}, Orders: orders, Config: cfg}
	s.Listen(bus)
	return s
}

func Routes(r *router.Router, s *app.Service) {
	r.Handle("GET /api/shipments", func(ctx context.Context, q *router.Request) (router.Response, error) {
		v := q.Query
		return router.OK(s.List(ctx, app.Filter{Order: v.Get("order"), Carrier: v.Get("carrier"), Customer: v.Get("customer"), From: v.Get("from"), To: v.Get("to"), Query: v.Get("q"), State: v.Get("state"), COD: v.Get("cod")}))
	})
	r.Handle("GET /api/shipments/{id}", func(ctx context.Context, q *router.Request) (router.Response, error) {
		return router.OK(s.Shipment(ctx, q.Param("id")))
	})
	r.Handle("POST /api/shipments", router.Create(s.Ship, s.Shipment))
	r.Handle("PUT /api/shipments/{id}", router.Change(s.Change, s.Shipment))
	r.Handle("POST /api/shipments/{id}/status", router.Change(s.Move, s.Shipment))
	r.Handle("POST /api/shipments/{id}/cod", router.Change(s.Collected, s.Shipment))
}

var Types = []any{domain.Input{}, domain.Shipment{}, app.ShipmentList{}, app.StatusInput{}, app.CODInput{}}
var Unions = []any{domain.Statuses}
