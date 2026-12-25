package suite

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"

	"flintsoftware.vn/flint-gara/internal/access"
	"flintsoftware.vn/flint-gara/internal/platform/config"
	"flintsoftware.vn/flint-gara/internal/platform/database"
	"flintsoftware.vn/flint-gara/internal/platform/router"
)

// A product with accounts, asked as its people. Each test works in a shop of its own.

type salesShop struct {
	*testing.T
	*Suite
	ids                 map[string]string
	events              []access.Event
	A, B, wh, customer  string
	key                 string
	approver, approvePw string
}

func openProduct(t *testing.T, product string, db *database.DB, over M, seed []byte) *Suite {
	t.Helper()
	raw, err := os.ReadFile("../../configs/" + product + "/config.json")
	if err != nil {
		t.Fatal(err)
	}
	var file M
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	delete(file, "walkInCustomer")
	for k, v := range over {
		file[k] = v
	}
	if raw, err = json.Marshal(file); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Demo.Enabled = seed != nil
	s, err := New(context.Background(), db, cfg, raw, seed)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func memory(t *testing.T) *database.DB {
	t.Helper()
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func staffed(t *testing.T, app *Suite, people [][2]string) *salesShop {
	t.Helper()
	s := &salesShop{T: t, Suite: app, ids: map[string]string{}}
	s.people(people)
	s.A = s.ok("chu", "POST", "/api/items", M{"name": "A", "unit": "Cái", "price": 100000})["id"].(string)
	s.B = s.ok("chu", "POST", "/api/items", M{"name": "B", "unit": "Cái", "price": 20000})["id"].(string)
	s.wh = s.list("chu", "/api/warehouses")[0].(M)["id"].(string)
	supplier := s.ok("chu", "POST", "/api/suppliers", M{"name": "NCC"})["id"]
	s.ok("chu", "POST", "/api/documents", M{"type": "receipt", "warehouse_id": s.wh, "supplier_id": supplier, "complete": true,
		"lines": L{M{"item_id": s.A, "qty": 10, "unit_cost": 60000}, M{"item_id": s.B, "qty": 100, "unit_cost": 5000}}})
	s.customer = s.ok("chu", "POST", "/api/customers", M{"name": "Khách A"})["id"].(string)
	return s
}

// people opens an account for each of them.
func (s *salesShop) people(people [][2]string) {
	s.Helper()
	s.Guard.Notify = func(e access.Event) { s.events = append(s.events, e) }
	for _, u := range people {
		name := u[0] + "1"
		id, err := s.Access.SaveUser(context.Background(), "", access.UserInput{Username: &name, Name: &u[0], Role: &u[1], Password: "matkhau-" + name}, nil)
		if err != nil {
			s.Fatal(err)
		}
		s.ids[u[0]] = id
	}
}

func (s *salesShop) ask(who, method, target string, body M) (int, any) {
	s.Helper()
	u, err := url.Parse(target)
	if err != nil {
		s.Fatal(err)
	}
	if s.approver != "" {
		body["approve"] = M{"username": s.approver, "password": s.approvePw}
	}
	raw, _ := json.Marshal(body)
	p, err := s.Access.Find(context.Background(), s.ids[who])
	if err != nil {
		s.Fatal(err)
	}
	r := s.Answer(context.Background(), &router.Request{Method: method, Path: u.Path, Query: u.Query(), Body: raw, Key: s.key}, p)
	s.key, s.approver, s.approvePw = "", "", ""
	if text, isText := r.Body.(string); isText {
		return r.Status, text
	}
	raw, _ = json.Marshal(r.Body)
	var out any
	json.Unmarshal(raw, &out)
	return r.Status, out
}

func (s *salesShop) ok(who, method, target string, body M) M {
	s.Helper()
	status, out := s.ask(who, method, target, body)
	if status >= 300 {
		s.Fatalf("%s %s %s: %d %v", who, method, target, status, out)
	}
	m, _ := out.(M)
	return m
}

func (s *salesShop) list(who, target string) L {
	s.Helper()
	status, out := s.ask(who, "GET", target, nil)
	if status != 200 {
		s.Fatalf("%s %s: %d %v", who, target, status, out)
	}
	if m, isPage := out.(M); isPage {
		return m["rows"].(L)
	}
	return out.(L)
}

// no expects a refusal. need is the right a manager could lend, or the words to look for.
func (s *salesShop) no(status int, need, who, method, target string, body M) {
	s.Helper()
	got, out := s.ask(who, method, target, body)
	raw, _ := json.Marshal(out)
	if got != status || !strings.Contains(string(raw), need) {
		s.Fatalf("%s %s %s: want %d %s, got %d %s", who, method, target, status, need, got, raw)
	}
}

func (s *salesShop) approve(username, password string) *salesShop {
	s.approver, s.approvePw = username, password
	return s
}

func (s *salesShop) same(what string, got, want any) {
	s.Helper()
	for _, v := range []*any{&got, &want} { // JSON has only one kind of number
		if n, ok := (*v).(int); ok {
			*v = float64(n)
		}
	}
	if !reflect.DeepEqual(got, want) {
		s.Fatalf("%s: want %v, got %v", what, want, got)
	}
}

func marshal(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func with(m, over M) M {
	for k, v := range over {
		m[k] = v
	}
	return m
}
