package suite

import (
	"context"
	"fmt"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"flintsoftware.vn/flint-gara/internal/garage/app"
	"flintsoftware.vn/flint-gara/internal/kernel"
	"flintsoftware.vn/flint-gara/internal/platform/config"
	"flintsoftware.vn/flint-gara/internal/platform/router"
	"flintsoftware.vn/flint-gara/internal/platform/web"
)

// Customers without an account, who come through the public link.

func booking(t *testing.T, settings M) *salesShop {
	t.Helper()
	s := repairing(t)
	s.ok("chu", "PUT", "/api/settings", M{"booking": with(M{"on": true, "days": 10, "notice": 2, "atOnce": 2}, settings)})
	s.ok("chu", "POST", "/api/services", M{"name": "Thay má phanh", "category": "Phanh", "vehicle_type": "car", "price": 200000, "hours": 1.6})
	return s
}

// guest asks like somebody from the street.
func (s *salesShop) guest(method, target string, body M) router.Response {
	s.Helper()
	u, _ := url.Parse(target)
	res, ok := s.Public(s.Context(), &router.Request{Method: method, Path: u.Path, Query: u.Query(), Body: []byte(marshal(s.T, body))})
	if !ok {
		s.Fatalf("%s %s is not open to customers", method, target)
	}
	return res
}
func (s *salesShop) book(status int, over M) *app.MyBooking {
	s.Helper()
	res := s.guest("POST", "/api/booking", with(M{"type": "car", "plate": "51f99988", "name": "Anh Ba", "phone": "+84 901 234 567", "kinds": L{"Phanh"}, "complaint": "Kêu", "day": ahead(1), "hour": 9}, over))
	if res.Status != status {
		s.Fatalf("status %d: %s", res.Status, marshal(s.T, res.Body))
	}
	made, _ := res.Body.(*app.MyBooking)
	return made
}
func (s *salesShop) freeAt(day, hour int) bool {
	s.Helper()
	return s.guest("GET", "/api/booking/days?type=car&kind=Phanh", nil).Body.([]app.BookingDay)[day].Hours[hour-8].Free
}
func ahead(days int) string {
	return kernel.AddDays(kernel.Clock{OffsetMinutes: 420}.Today(), days)
}

func TestCustomersBookThemselves(t *testing.T) {
	s := booking(t, nil)
	mine := s.book(201, nil)
	s.same("plate", mine.Plate, "51F-999.88")
	s.same("status", string(mine.Status), "waiting")
	s.same("sent again", s.book(201, nil).Code, mine.Code)
	s.book(400, M{"hour": 14})
	s.same("one vehicle fits beside it", s.freeAt(1, 9), true)
	s.book(201, M{"plate": "51A-000.02", "phone": "0901234568"})
	s.same("now it is full", s.freeAt(1, 9), false)
	s.same("two hours of work do not fit before it", s.freeAt(1, 8), false)
	s.same("after it", s.freeAt(1, 11), true)
	s.book(409, M{"plate": "51A-000.03", "phone": "0901234569"})

	own := "/api/booking/" + mine.Code
	s.same("within its own time", s.guest("POST", own+"/move", M{"day": ahead(1), "hour": 10}).Status, 200)
	s.book(201, M{"plate": "51A-000.04", "phone": "0901234560", "hour": 14})
	s.book(201, M{"plate": "51A-000.05", "phone": "0901234560", "hour": 14})
	s.same("full", s.guest("POST", own+"/move", M{"day": ahead(1), "hour": 13}).Status, 409)
	s.same("moved", s.guest("POST", own+"/move", M{"day": ahead(2), "hour": 10}).Body.(*app.MyBooking).Hour, "10:00")
	s.same("free again", s.freeAt(1, 9), true)
	s.same("cancelled", string(s.guest("POST", own+"/cancel", M{}).Body.(*app.MyBooking).Status), "cancelled")
	s.same("only once", s.guest("POST", own+"/cancel", M{}).Status, 400)
	s.same("another code", s.guest("GET", "/api/booking/123", nil).Status, 404)
	s.same("told to other programs", s.events[len(s.events)-1].Type, "booking.changed")
}

func TestWhatCustomersCannotBook(t *testing.T) {
	s := booking(t, M{"notice": 0, "closed": L{int(time.Now().UTC().Add(7*time.Hour).AddDate(0, 0, 3).Weekday())}})
	s.book(409, M{"day": ahead(3)})
	s.book(409, M{"day": ahead(-1)})
	s.book(409, M{"day": ahead(11)})
	s.book(409, M{"hour": 7})
	s.book(409, M{"hour": 18})
	s.book(400, M{"hour": 9.5})
	s.book(400, M{"hour": nil})
	s.book(400, M{"day": "mai"})
	s.book(400, M{"phone": "123"})
	s.book(400, M{"type": "boat"})
	s.book(400, M{"plate": "1"})
	s.book(400, M{"name": " "})
	s.book(400, M{"website": "http://x"})
	for i := range 3 {
		s.book(201, M{"plate": fmt.Sprintf("51A-000.1%d", i), "day": ahead(4 + i)})
	}
	s.book(400, M{"plate": "51A-000.19", "day": ahead(8)})
	s.same("nobody becomes a customer by booking", len(s.list("chu", "/api/customers")), 1)

	s.ok("chu", "PUT", "/api/settings", M{"booking": M{"on": false}})
	s.book(403, nil)
	s.same("closed page", s.guest("GET", "/api/booking", nil).Body.(*app.BookingPage).On, false)
	s.no(400, "", "chu", "PUT", "/api/settings", M{"booking": M{"closed": L{0, 1, 2, 3, 4, 5, 6}}})
	if _, ok := s.Public(s.Context(), &router.Request{Method: "GET", Path: "/api/bookings"}); ok {
		t.Fatal("the list of the garage is open to everybody")
	}
}

func TestTooManyBookingsFromOneAddress(t *testing.T) {
	s := booking(t, nil)
	last := 0
	for range 13 {
		res, _ := s.Public(s.Context(), &router.Request{Method: "POST", Path: "/api/booking", Body: []byte("{}"), Address: "10.0.0.1"})
		last = res.Status
	}
	s.same("the thirteenth", last, 429)
	res, _ := s.Public(s.Context(), &router.Request{Method: "POST", Path: "/api/booking", Body: []byte("{}"), Address: "10.0.0.2"})
	s.same("somebody else", res.Status, 400)
}

func TestBookingsBecomeJobs(t *testing.T) {
	s := booking(t, nil)
	mine := s.book(201, nil)
	row := s.ok("cv", "GET", "/api/bookings", nil)["rows"].(L)[0].(M)
	page := "/api/bookings/" + row["id"].(string)
	s.no(403, "", "tho", "GET", "/api/bookings", nil)
	s.no(403, "", "tho", "POST", page+"/confirm", M{})
	s.same("confirmed", s.ok("cv", "POST", page+"/confirm", M{})["status"], "confirmed")

	plan := s.ok("ql", "GET", "/api/plan", nil)
	s.same("tomorrow", L{plan["ahead"].(M)["jobs"], plan["ahead"].(M)["booked"], plan["ahead"].(M)["load"]}, L{1.0, 1.0, "quiet"})
	block := plan["days"].(L)[1].(M)["blocks"].(L)[0].(M)
	s.same("block", L{block["booking"], block["start"], block["end"], block["kind"], block["phone"]}, L{"confirmed", 9.0, 11.0, "Phanh", "0901234567"})

	job := s.ok("cv", "GET", "/api/jobs/"+s.ok("cv", "POST", page+"/receive", M{})["id"].(string), nil)
	s.same("job", L{job["plate"], job["customer_name"], job["complaint"], job["adviser"]}, L{"51F-999.88", "Anh Ba", "Phanh. Kêu", "cv"})
	s.same("the customer sees it", string(s.guest("GET", "/api/booking/"+mine.Code, nil).Body.(*app.MyBooking).Status), "arrived")
	s.no(400, "đã đóng", "cv", "POST", page+"/receive", M{})
	s.same("counted once", s.ok("ql", "GET", "/api/plan", nil)["ahead"].(M)["jobs"], 1)

	s.car("51A-777.77")
	known := s.ok("cv", "POST", "/api/bookings", M{"type": "car", "plate": "51a77777", "name": "Người nhà", "phone": "0909 000 111", "starts_at": time.Now().Add(-time.Hour).UTC().Format(time.RFC3339), "hours": 2})
	list := s.ok("cv", "GET", "/api/bookings", nil)["rows"].(L)[0].(M)
	s.same("known vehicle", L{list["source"], list["status"], list["overdue"], list["vehicle_name"]}, L{"staff", "confirmed", true, "Toyota Vios 2020"})
	of := "/api/bookings/" + known["id"].(string)
	s.ok("cv", "POST", of+"/miss", M{})
	s.no(400, "đã đóng", "cv", "POST", of+"/receive", M{})
	s.ok("cv", "POST", of+"/confirm", M{})
	job = s.ok("cv", "GET", "/api/jobs/"+s.ok("cv", "POST", of+"/receive", M{})["id"].(string), nil)
	s.same("owner in the books", job["customer_id"], s.customer)
	s.same("who made the booking", job["note"], "Người hẹn: Người nhà, 0909000111.")
	s.same("logged", s.list("chu", "/api/audit")[0].(M)["action"], "Tiếp nhận xe đã hẹn")
}

// closed is a gate that lets nobody in.
type closed struct{}

func (closed) Enter(*web.Visit) (*config.Person, config.Auth, error) {
	return nil, config.Auth{Mode: config.Own}, nil
}
func (closed) Handle(*web.Visit, *config.Person, config.Auth) (router.Response, bool, error) {
	return router.Response{}, false, nil
}

func TestBookingOverHTTP(t *testing.T) {
	s := booking(t, nil)
	server := &web.Server{Config: s.Config, Answer: s.Answer, Public: s.Garage.Knock, Gate: closed{}, Ready: func(context.Context) error { return nil }}
	call := func(method, path, body, origin string) int {
		r := httptest.NewRequest(method, "http://gara.example"+path, strings.NewReader(body))
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		server.ServeHTTP(w, r)
		return w.Code
	}
	form := marshal(t, M{"type": "car", "plate": "51f99988", "name": "Anh Ba", "phone": "0901234567", "day": ahead(1), "hour": 9})
	s.same("the page", call("GET", "/api/booking", "", ""), 200)
	s.same("from another site", call("POST", "/api/booking", form, "http://evil.example"), 403)
	s.same("too long", call("POST", "/api/booking", strings.Repeat(" ", 9000), "http://gara.example"), 413)
	s.same("booked", call("POST", "/api/booking", form, "http://gara.example"), 201)
	for _, path := range []string{"/api/bookings", "/api/jobs", "/api/customers", "/api/bookingx"} {
		s.same("signed in only: "+path, call("GET", path, "", ""), 401)
	}
}

func TestOnlyGaragesTakeBookings(t *testing.T) {
	s := open(t, nil, nil)
	if _, ok := s.Public(t.Context(), &router.Request{Method: "GET", Path: "/api/booking"}); ok {
		t.Fatal("a shop without a garage answers customers")
	}
}
