package suite

import (
	"context"
	"io"
	"net/http"
	"strings"
	"time"

	"flintsoftware.vn/flint-gara/internal/access"
	"flintsoftware.vn/flint-gara/internal/garage"
	repair "flintsoftware.vn/flint-gara/internal/garage/app"
	"flintsoftware.vn/flint-gara/internal/kernel"
	"flintsoftware.vn/flint-gara/internal/platform/config"
	"flintsoftware.vn/flint-gara/internal/platform/limit"
	"flintsoftware.vn/flint-gara/internal/platform/router"
	"flintsoftware.vn/flint-gara/internal/platform/web"
)

// public is what customers of the client use without an account. It has a router of its own, so nothing else can be
// reached through it by mistake.
type public struct {
	router router.Router
	reads  limit.Limit
	writes limit.Limit
}

const maxPublicBody = 8000

func (g *Garage) openToCustomers() *public {
	p := &public{reads: limit.Limit{Most: 90, Every: time.Minute}, writes: limit.Limit{Most: 12, Every: 10 * time.Minute}}
	garage.PublicRoutes(&p.router, g.Service)
	return p
}

// Knock is Public for the web server, which asks it before anybody has signed in. Only the app's own pages may write.
func (g *Garage) Knock(v *web.Visit) (router.Response, bool) {
	if !bookingPath(v.Path) {
		return router.Response{}, false
	}
	if v.Method != http.MethodGet && !v.SameSite() {
		return router.Failure(v.Request, kernel.Refuse(kernel.KindForbidden, "Yêu cầu không hợp lệ.")), true
	}
	var err error
	if v.Body, err = io.ReadAll(http.MaxBytesReader(v.W, v.R.Body, maxPublicBody)); err != nil {
		return router.Failure(v.Request, kernel.Refuse(kernel.KindTooLarge, "Nội dung quá lớn.")), true
	}
	return g.suite.Public(v.R.Context(), v.Request)
}

func bookingPath(path string) bool {
	return path == "/api/booking" || strings.HasPrefix(path, "/api/booking/")
}

// Public answers a customer who has no account. ok is false for every other request, which has to come from somebody
// who has signed in.
func (s *Suite) Public(ctx context.Context, req *router.Request) (res router.Response, ok bool) {
	if s.public == nil || !bookingPath(req.Path) {
		return res, false
	}
	refuse := func(kind kernel.Kind, words string) (router.Response, bool) {
		return router.Failure(req, kernel.Refuse(kind, "%s", words)), true
	}
	counter, run := &s.public.reads, s.DB.Read
	if req.Method != "GET" {
		counter, run = &s.public.writes, s.DB.Tx
	}
	if req.Address != "" && counter.Over(req.Address) { // the browser demo has no address
		return refuse(kernel.KindTooMany, "Gửi quá nhiều lần. Vui lòng thử lại sau ít phút hoặc gọi gara.")
	}
	if len(req.Body) > maxPublicBody {
		return refuse(kernel.KindTooLarge, "Nội dung quá lớn.")
	}
	err := run(ctx, func(ctx context.Context) (err error) {
		res, err = s.public.router.Do(ctx, req)
		return err
	})
	if err != nil {
		return router.Failure(req, err), true
	}
	if req.Method != "GET" && s.Guard != nil && s.Guard.Notify != nil {
		event := "booking.changed"
		if req.Path == "/api/booking" {
			event = "booking.created"
		}
		target := ""
		if b, ok := res.Body.(*repair.MyBooking); ok {
			target = b.Plate + " · " + b.Name
		}
		s.Guard.Notify(access.Event{Type: event, Target: target, User: config.Option{Label: "Khách đặt lịch"}, Path: "/api/bookings"})
	}
	return res, true
}
