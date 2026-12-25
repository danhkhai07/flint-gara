package suite

import (
	"os"
	"strings"
	"testing"
	"time"

	"flintsoftware.vn/flint-gara/internal/garage/domain"
)

// The garage, asked as its owner (chu), a manager (ql), a service adviser (cv), a stock keeper (kho) and a mechanic (tho).
// Part A costs 60.000 and sells for 100.000, ten on the shelf; part B costs 5.000 and sells for 20.000, a hundred.

func repairing(t *testing.T) *salesShop {
	t.Helper()
	return staffed(t, openProduct(t, "gara", memory(t), nil, nil), [][2]string{{"chu", "owner"}, {"ql", "manager"}, {"cv", "adviser"}, {"kho", "stock"}, {"tho", "tech"}})
}

func (s *salesShop) part(item string, qty, price any, over M) M {
	return with(M{"kind": "part", "item_id": item, "qty": qty, "unit_price": price, "state": "approved"}, over)
}
func labour(name string, price any, over M) M {
	return with(M{"kind": "service", "name": name, "qty": 1, "unit_price": price, "state": "approved"}, over)
}
func with(m, over M) M {
	for k, v := range over {
		m[k] = v
	}
	return m
}

func (s *salesShop) car(plate string) string {
	s.Helper()
	return s.ok("chu", "POST", "/api/vehicles", M{"plate": plate, "type": "car", "make": "Toyota", "model": "Vios", "year": 2020, "customer_id": s.customer})["id"].(string)
}
func (s *salesShop) job(who, plate string, over M) M {
	s.Helper()
	return s.ok(who, "POST", "/api/jobs", with(M{"vehicle_id": s.car(plate), "start": true}, over))
}
func (s *salesShop) step(who string, job M, name string, body M) M {
	s.Helper()
	if body == nil {
		body = M{}
	}
	return s.ok(who, "POST", "/api/jobs/"+job["id"].(string)+"/"+name, body)
}
func (s *salesShop) onShelf(item string) any {
	return s.ok("chu", "GET", "/api/items/"+item, nil)["on_hand"]
}
func lineOf(job M, i int) M { return job["lines"].(L)[i].(M) }

func TestJobFromQuoteToDelivery(t *testing.T) {
	s := repairing(t)
	ask := func(line M) M { return with(line, M{"state": "proposed"}) }
	j := s.job("cv", "51A-123.45", M{"start": false, "km": 20000, "lines": L{ask(s.part(s.A, 2, 100000, nil)), ask(labour("Thay má phanh", 200000, nil)), ask(labour("Rửa máy", 150000, nil))}})
	page := "/api/jobs/" + j["id"].(string)
	s.same("stage", j["stage"], "quote")
	s.same("waiting for the owner", j["proposed_total"], 550000)
	s.no(400, "Không còn phụ tùng", "kho", "POST", page+"/issue", M{})
	j = s.step("cv", j, "answer", M{"accept": L{lineOf(j, 0)["id"], lineOf(j, 1)["id"]}, "decline": L{lineOf(j, 2)["id"]}})
	s.same("stage", j["stage"], "working")
	s.same("total", j["total"], 400000)
	s.same("on the shelf until it is handed out", s.onShelf(s.A), 10)
	s.same("free to use", s.ok("chu", "GET", "/api/items/"+s.A, nil)["available"], 8)
	s.no(400, "chưa xuất kho", "tho", "POST", page+"/ready", M{})
	s.step("kho", j, "issue", nil)
	s.same("on the shelf", s.onShelf(s.A), 8)
	s.same("profit", s.ok("chu", "GET", page, nil)["profit"], 280000)
	s.step("tho", j, "ready", nil)
	j = s.step("ql", j, "deliver", M{"pay": L{M{"amount": 300000, "method": "Tiền mặt"}}, "next_km": 25000})
	s.same("debt", j["debt"], 100000)
	advised := s.ok("chu", "GET", "/api/vehicles/"+j["vehicle_id"].(string), nil)["advised"].(L)
	s.same("offered again next time", advised[0].(M)["name"], "Rửa máy")
	s.no(400, "chỉ còn nợ", "chu", "POST", "/api/customers/"+s.customer+"/collect", M{"amount": 100001})
	s.same("receivable", s.ok("cv", "POST", "/api/customers/"+s.customer+"/collect", M{"amount": 100000})["receivable"], 0)
	s.same("revenue", s.ok("chu", "GET", "/api/report", nil)["revenue"], 400000)
}

func TestOldestJobGetsThePartsFirst(t *testing.T) {
	s := repairing(t)
	first := s.job("cv", "51A-000.01", M{"received_at": "2026-01-02", "lines": L{s.part(s.A, 8, 100000, nil)}})
	late := s.job("cv", "51A-000.02", M{"received_at": "2026-01-03", "lines": L{s.part(s.A, 5, 100000, nil)}})
	page := func(j M) M { return s.ok("chu", "GET", "/api/jobs/"+j["id"].(string), nil) }
	s.same("the first", page(first)["stage"], "working")
	s.same("the later one", page(late)["stage"], "parts")
	need := s.list("kho", "/api/needs")[0].(M)
	s.same("to buy", need["buy"], 3)
	_, made := s.ask("kho", "POST", "/api/needs/order", M{"lines": L{M{"item_id": s.A, "qty": 3, "supplier_id": need["supplier_id"]}}})
	s.same("a draft counts as ordered", len(s.list("kho", "/api/needs")), 0)
	s.ok("kho", "POST", "/api/documents/"+made.(L)[0].(M)["id"].(string)+"/complete", M{})
	s.same("the later one", page(late)["stage"], "working")
}

func TestPartsComeBackAtTheirCost(t *testing.T) {
	s := repairing(t)
	j := s.job("cv", "51A-000.01", M{"lines": L{s.part(s.A, 4, 100000, nil)}})
	page := "/api/jobs/" + j["id"].(string)
	s.step("kho", j, "issue", nil)
	s.no(400, "đã xuất 4", "cv", "PUT", page, M{"lines": L{}})
	s.no(400, "chỉ đang giữ 4", "kho", "POST", page+"/return", M{"lines": L{M{"item_id": s.A, "qty": 5}}})
	j = s.step("kho", j, "return", M{"lines": L{M{"item_id": s.A, "qty": 1}}})
	s.same("cost of the job", j["cost"], 180000)
	s.no(400, "trả lại kho", "chu", "POST", "/api/documents/"+j["issues"].(L)[0].(M)["id"].(string)+"/cancel", M{})
	s.same("a refused cancel changes nothing", s.onShelf(s.A), 7)
	s.ok("cv", "POST", "/api/receipts", M{"job_id": j["id"], "amount": 5000})
	s.no(400, "tiền cọc", "ql", "POST", page+"/cancel", M{})
	s.ok("cv", "POST", "/api/receipts", M{"kind": "refund", "job_id": j["id"], "amount": 5000})
	s.same("stage", s.step("ql", j, "cancel", M{"reason": "Khách đổi ý"})["stage"], "cancelled")
	s.same("all back", s.onShelf(s.A), 10)
}

func TestVehiclesAreKnownByTheirPlate(t *testing.T) {
	s := repairing(t)
	j := s.job("cv", "59-X1 234.56", M{"km": 5000})
	s.no(400, "đã có", "cv", "POST", "/api/vehicles", M{"plate": "59X123456", "type": "car", "customer_id": s.customer})
	s.no(400, "chưa xong", "cv", "POST", "/api/jobs", M{"vehicle_id": j["vehicle_id"]})
	s.no(400, "đã có", "cv", "POST", "/api/jobs", M{"new_customer": M{"name": "Khách rơi"}, "new_vehicle": M{"plate": "59X1-23456", "type": "bike"}})
	s.same("nothing is half saved", len(s.list("chu", "/api/customers")), 1)
	for _, c := range [][3]string{{"51f99988", "car", "51F-999.88"}, {"59x3 28461", "bike", "59X3-284.61"}, {"30LD-1234", "car", "30LD-1234"}, {"xe chưa có biển", "car", "XE CHƯA CÓ BIỂN"}} {
		s.same("plate", domain.FormatPlate(c[0], c[1]), c[2])
	}
}

func TestWhoMayDoWhatInTheGarage(t *testing.T) {
	s := repairing(t)
	j := s.job("cv", "51A-000.01", M{"lines": L{s.part(s.A, 1, 100000, nil), labour("Tiện đĩa ngoài", 500, M{"outside_cost": 300})}})
	page := "/api/jobs/" + j["id"].(string)
	s.no(403, "", "tho", "POST", "/api/jobs", M{})
	s.no(403, "", "cv", "POST", page+"/issue", M{})
	s.no(403, "", "kho", "POST", page+"/deliver", M{})
	s.no(403, "", "tho", "GET", "/api/customers", M{})
	s.no(403, "", "cv", "GET", "/api/report", M{})
	for _, who := range []string{"cv", "kho", "tho"} {
		s.no(403, "", who, "GET", "/api/plan", M{})
	}
	s.same("days", len(s.ok("ql", "GET", "/api/plan", nil)["days"].(L)), 7)
	for _, target := range []string{page, "/api/items/" + s.A, "/api/parts"} {
		_, seen := s.ask("cv", "GET", target, nil)
		for _, k := range []string{"cost", "unit_cost", "outside_cost", "profit", "value"} {
			if strings.Contains(marshal(t, seen), `"`+k+`"`) {
				t.Fatalf("%s tells an adviser the %s", target, k)
			}
		}
	}
	mine := s.ok("cv", "GET", page, nil)
	s.ok("cv", "PUT", page, M{"lines": mine["lines"], "rev": mine["rev"]})
	s.no(409, "", "cv", "PUT", page, M{"note": "b", "rev": mine["rev"]})
	s.step("kho", j, "issue", nil)
	s.same("a cost that was not shown is kept", s.ok("chu", "GET", page, nil)["cost"], 60300)

	pay := M{"pay": L{M{"amount": 40000}}}
	s.no(403, `"need":"credit"`, "cv", "POST", page+"/deliver", pay)
	s.same("no money is kept", len(s.list("chu", "/api/receipts")), 0)
	s.same("debt", s.approve("ql1", "matkhau-ql1").step("cv", j, "deliver", M{"pay": L{M{"amount": 40000}}})["debt"], 60500)
}

func TestFreeAndCheapWorkNeedsAManager(t *testing.T) {
	s := repairing(t)
	car := s.car("51A-000.01")
	body := func(over M) M { return M{"vehicle_id": car, "lines": L{s.part(s.A, 1, 100000, over)}} }
	for _, over := range []M{{"discount_pct": 6}, {"unit_price": 1}, {"warranty": true}} {
		s.no(403, `"need":"price"`, "cv", "POST", "/api/jobs", body(over))
	}
	s.approve("tho1", "matkhau-tho1").no(403, `"need":"price"`, "cv", "POST", "/api/jobs", body(M{"warranty": true}))
	j := s.approve("ql1", "matkhau-ql1").ok("cv", "POST", "/api/jobs", body(M{"discount_pct": 50}))
	s.same("approved by", s.list("chu", "/api/audit")[0].(M)["approved_by"], "ql")
	page := "/api/jobs/" + j["id"].(string)
	s.ok("cv", "PUT", page, M{"lines": j["lines"], "note": "giá đã duyệt vẫn giữ"})
	s.no(403, `"need":"price"`, "cv", "PUT", page, M{"lines": L{with(lineOf(j, 0), M{"discount_pct": 60})}})
}

func TestWarrantyAndReminders(t *testing.T) {
	s := repairing(t)
	s.ok("chu", "PUT", "/api/items/"+s.A, M{"name": "A", "unit": "Cái", "price": 100000, "warranty_months": 6, "warranty_km": 10000})
	car := s.car("51A-000.01")
	ago := func(days int) string { return time.Now().AddDate(0, 0, -days).UTC().Format(time.RFC3339) }
	visit := func(days, km int, over M) M {
		j := s.ok("chu", "POST", "/api/jobs", M{"vehicle_id": car, "km": km, "received_at": ago(days), "start": true, "lines": L{s.part(s.A, 1, 100000, over)}})
		s.step("kho", j, "issue", nil)
		return s.step("chu", j, "deliver", M{"occurred_at": ago(days), "pay": L{M{"amount": j["total"]}}, "next_km": 20000, "next_date": ""})
	}
	visit(100, 10000, nil)
	free := visit(50, 15000, M{"warranty": true})
	s.same("free work", free["total"], 0)
	s.same("keeps its cost", free["profit"], -60000)
	v := s.ok("chu", "GET", "/api/vehicles/"+car, nil)
	s.same("km a day", v["km_day"], 100)
	s.same("due", v["due_in"], 0)
	s.same("still under warranty", v["warranty"].(L)[0].(M)["live"], true)
	s.same("reminders", len(s.list("cv", "/api/reminders")), 1)
	s.ok("cv", "POST", "/api/vehicles/"+car+"/remind", M{"after": "2099-01-01", "note": "Khách hẹn tháng sau"})
	s.same("reminders", len(s.list("cv", "/api/reminders")), 0)
	s.ok("cv", "POST", "/api/jobs", M{"vehicle_id": car, "km": 26000})
	s.same("the warranty ran out", s.ok("chu", "GET", "/api/vehicles/"+car, nil)["warranty"].(L)[0].(M)["live"], false)
}

func TestPlanFillsOpeningHours(t *testing.T) {
	s := repairing(t)
	at := func(day string, hour int) string {
		d, _ := time.ParseInLocation("2006-01-02", day, time.FixedZone("", 7*3600))
		return d.Add(time.Duration(hour) * time.Hour).UTC().Format(time.RFC3339)
	}
	days := func() L { return s.ok("ql", "GET", "/api/plan?from=2026-03-02&days=7", nil)["days"].(L) }
	block := func(day, i int) L {
		b := days()[day].(M)["blocks"].(L)[i].(M)
		return L{b["plate"], b["start"], b["end"], b["more"]}
	}
	long := s.job("cv", "51A-111.22", M{"start": false, "received_at": at("2026-03-02", 8), "planned_at": at("2026-03-02", 16), "lines": L{labour("Đại tu", 1, M{"hours": 3.5})}})
	s.job("cv", "51A-333.44", M{"start": false, "received_at": at("2026-03-02", 8), "planned_at": at("2026-03-02", 17)})
	s.same("until closing", block(0, 0), L{"51A-111.22", 16.0, 18.0, false})
	s.same("the rest next morning", block(1, 0), L{"51A-111.22", 8.0, 9.5, true})
	s.same("vehicles by hour", days()[0].(M)["hours"], L{0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 1.0, 2.0})
	s.step("tho", long, "assign", M{"planned_at": at("2026-03-04", 6)})
	s.same("before opening means at opening", block(2, 0), L{"51A-111.22", 8.0, 11.5, false})
}

func TestGarageListsFromExcel(t *testing.T) {
	s := repairing(t)
	parts := L{M{"code": "P9", "name": "Bugi", "price": "120.000", "cost": "80.000", "qty": "12", "shelf": "b2", "warranty_months": "3"}}
	s.same("dry", s.ok("ql", "POST", "/api/import/items", M{"rows": parts, "dry": true})["created"], 1)
	s.same("a dry run keeps nothing", len(s.list("ql", "/api/parts")), 2)
	s.ok("ql", "POST", "/api/import/items", M{"rows": parts})
	x := s.list("ql", "/api/parts?q=P9")[0].(M)
	s.same("part", L{x["qty"], x["shelf"], x["warranty_months"], x["cost"]}, L{12.0, "B2", 3.0, 80000.0})
	cars := L{M{"name": "Chú Ba", "phone": "0909", "plate": "51A-111.11", "type": "Ô tô", "make": "Kia"}, M{"name": "Chú Ba", "phone": "0909", "plate": "59X1-222.22", "type": "xe may"}}
	s.ok("ql", "POST", "/api/import/customers", M{"rows": cars})
	s.ok("ql", "POST", "/api/import/customers", M{"rows": cars})
	s.same("vehicles", len(s.list("ql", "/api/vehicles")), 2)
	bad := s.ok("ql", "POST", "/api/import/customers", M{"dry": true, "rows": L{M{"name": "Khác", "phone": "0808", "plate": "51A11111"}, M{"name": "X", "plate": "51A-333.33", "type": "tàu"}}})
	s.same("wrong lines", len(bad["errors"].(L)), 2)
}

func TestMechanicsWithAnAccountAreOnTheList(t *testing.T) {
	s := repairing(t)
	s.ok("chu", "PUT", "/api/settings", M{"technicians": L{"Tư"}, "commission": 25})
	cfg := s.Config.Get()
	s.same("mechanics", strings.Join(cfg.Technicians, ","), "Tư,tho")
	s.same("advisers", strings.Join(cfg.Advisers, ","), "chu,ql,cv")
	s.no(400, "", "chu", "PUT", "/api/settings", M{"commission": 101})
}

func TestGarageDemo(t *testing.T) {
	seed, err := os.ReadFile("../../configs/gara/demo.json")
	if err != nil {
		t.Fatal(err)
	}
	s := &salesShop{T: t, Suite: openProduct(t, "gara", memory(t), nil, seed), ids: map[string]string{"chu": "demo-owner", "tho": "demo-tech"}}
	look := func() any {
		o := s.ok("chu", "GET", "/api/garage/overview", nil)
		for _, stage := range []string{"received", "quote", "parts", "working", "ready"} {
			if o["stages"].(M)[stage] == 0.0 {
				t.Fatalf("no vehicle is %s", stage)
			}
		}
		for _, k := range []string{"needs_waiting", "reminders_count", "receivable", "revenue"} {
			if o[k] == 0.0 {
				t.Fatalf("no %s", k)
			}
		}
		return o["receivable"]
	}
	before := look()
	s.no(403, "", "tho", "POST", "/api/demo/reset", M{})
	s.ok("chu", "POST", "/api/demo/reset", M{})
	s.same("debts after loading again", look(), before)
}
