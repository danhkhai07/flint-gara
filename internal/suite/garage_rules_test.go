package suite

import (
	"math/rand/v2"
	"testing"
)

func TestPriceIsNotLoweredStepByStep(t *testing.T) {
	s := repairing(t)
	j := s.job("cv", "51A-000.01", M{"lines": L{s.part(s.A, 1, 95000, nil)}})
	page := "/api/jobs/" + j["id"].(string)
	line := func(over M) M { return M{"lines": L{with(lineOf(j, 0), over)}} }
	s.no(403, `"need":"price"`, "cv", "PUT", page, line(M{"unit_price": 90250}))
	s.no(403, `"need":"price"`, "cv", "PUT", page, with(line(nil), M{"discount": 4700}))
}

func TestDiscountDoesNotOutliveTheWorkItWasFor(t *testing.T) {
	s := repairing(t)
	j := s.job("chu", "51A-000.01", M{"discount": 100000, "lines": L{s.part(s.A, 5, 100000, nil), s.part(s.B, 5, 20000, nil)}})
	page := "/api/jobs/" + j["id"].(string)
	s.no(403, `"need":"price"`, "cv", "PUT", page, M{"lines": L{lineOf(j, 1)}})
}

func TestGarageApprovalIsForTheQuantityToo(t *testing.T) {
	s := repairing(t)
	j := s.job("chu", "51A-000.01", M{"lines": L{s.part(s.A, 2, 50000, nil), s.part(s.B, 1, 20000, M{"warranty": true})}})
	page := "/api/jobs/" + j["id"].(string)
	with0 := func(over M) M { return M{"lines": L{with(lineOf(j, 0), over), lineOf(j, 1)}} }
	s.no(403, `"need":"price"`, "cv", "PUT", page, with0(M{"qty": 3}))
	s.no(403, `"need":"price"`, "cv", "PUT", page, M{"lines": L{lineOf(j, 0), with(lineOf(j, 1), M{"qty": 2})}})
	j = s.ok("chu", "GET", page, nil)
	s.ok("cv", "PUT", page, with0(M{"qty": 2}))
	s.ok("cv", "PUT", page, with0(M{"qty": 1}))
	s.no(403, `"need":"price"`, "cv", "PUT", page, with0(M{"qty": 2}))
	s.ok("cv", "PUT", page, with0(M{"qty": 5, "unit_price": 95000}))
}

func TestPriceOfOneLineIsNotGoodForAnother(t *testing.T) {
	s := repairing(t)
	j := s.job("cv", "51A-000.01", M{"lines": L{s.part(s.B, 1, 20000, nil)}})
	page := "/api/jobs/" + j["id"].(string)
	s.no(403, `"need":"price"`, "cv", "PUT", page, M{"lines": L{with(lineOf(j, 0), M{"item_id": s.A})}})
	free := s.job("chu", "51A-000.02", M{"lines": L{s.part(s.B, 1, 20000, M{"warranty": true})}})
	s.no(403, `"need":"price"`, "cv", "PUT", "/api/jobs/"+free["id"].(string), M{"lines": L{with(lineOf(free, 0), M{"item_id": s.A})}})
}

func TestPriceOfDeclinedWorkWasNeverSettled(t *testing.T) {
	s := repairing(t)
	j := s.job("cv", "51A-000.01", M{"lines": L{s.part(s.A, 1, 1, M{"state": "declined"}), s.part(s.B, 1, 20000, M{"state": "declined", "warranty": true})}})
	page := "/api/jobs/" + j["id"].(string)
	s.no(403, `"need":"price"`, "cv", "PUT", page, M{"lines": L{with(lineOf(j, 0), M{"state": "approved"})}})
	s.no(403, `"need":"price"`, "cv", "PUT", page, M{"lines": L{with(lineOf(j, 1), M{"state": "approved"})}})
}

func TestAnswerIsForTheWorkThatWasAsked(t *testing.T) {
	s := repairing(t)
	j := s.job("cv", "51A-000.01", M{"lines": L{labour("Rửa máy", 100, M{"outside_cost": 50, "hours": 2})}})
	j = s.ok("cv", "PUT", "/api/jobs/"+j["id"].(string), M{"lines": L{M{"id": lineOf(j, 0)["id"], "kind": "part", "item_id": s.A, "qty": 1, "unit_price": 100000}}})
	s.same("state", lineOf(j, 0)["state"], "proposed")
}

func TestDebtsOfOneCustomer(t *testing.T) {
	s := repairing(t)
	s.ok("chu", "PUT", "/api/customers/"+s.customer, M{"name": "Khách A", "opening_receivable": 50000})
	a := s.job("chu", "51A-000.01", M{"lines": L{labour("x", 100000, nil)}})
	s.step("chu", a, "deliver", nil)
	b := s.job("chu", "51A-000.02", M{"lines": L{labour("y", 70000, nil)}})
	s.ok("cv", "POST", "/api/receipts", M{"job_id": b["id"], "amount": 30000})
	c := s.ok("chu", "GET", "/api/customers/"+s.customer, nil)
	s.same("a deposit does not pay another job", c["receivable"], 150000)
	c = s.ok("cv", "POST", "/api/customers/"+s.customer+"/collect", M{"amount": 120000})
	s.same("left", c["receivable"], 30000)
	s.same("opening first", c["opening_left"], 0)
	s.no(400, "", "chu", "PUT", "/api/customers/"+s.customer, M{"name": "Khách A", "opening_receivable": 10000})
}

func TestHugeAmountsAreRefused(t *testing.T) {
	s := repairing(t)
	s.no(400, "quá lớn", "chu", "POST", "/api/jobs", M{"vehicle_id": s.car("51A-000.01"), "lines": L{s.part(s.A, 1e9, 1e13, nil)}})
}

func TestUnknownPaymentMethod(t *testing.T) {
	s := repairing(t)
	j := s.job("chu", "51A-000.01", M{"lines": L{labour("x", 100000, nil)}})
	s.no(400, "không còn dùng", "chu", "POST", "/api/receipts", M{"job_id": j["id"], "amount": 5, "method": "Vàng"})
}

func TestUnreadablePayment(t *testing.T) {
	s := repairing(t)
	j := s.job("chu", "51A-000.01", M{"lines": L{labour("x", 100000, nil)}})
	s.no(400, "không hợp lệ", "chu", "POST", "/api/jobs/"+j["id"].(string)+"/deliver", M{"pay": L{M{"amount": "1o0000"}}})
}

// After any work, stock and debts must follow from the jobs and the receipts, and nothing may break.
func TestGarageBooksStayRight(t *testing.T) {
	s := repairing(t)
	r := rand.New(rand.NewPCG(7, 3))
	jobs := []string{}
	cars := []string{s.car("51A-000.01"), s.car("51A-000.02"), s.car("51A-000.03")}
	codeA, codeB := s.ok("chu", "GET", "/api/items/"+s.A, nil)["code"].(string), s.ok("chu", "GET", "/api/items/"+s.B, nil)["code"].(string)
	done := map[string]int{}
	try := func(name, target string, body M) {
		status, out := s.ask("chu", "POST", target, body)
		if status >= 500 {
			t.Fatal(target, body, out)
		}
		if status < 300 {
			done[name]++
			if name == "job" {
				jobs = append(jobs, out.(M)["id"].(string))
			}
		}
	}
	for i := range 1200 {
		job := "none"
		if len(jobs) > 0 {
			job = jobs[max(0, len(jobs)-1-r.IntN(5))]
		}
		at := "/api/jobs/" + job + "/"
		switch r.IntN(12) {
		case 0, 1:
			try("job", "/api/jobs", M{"vehicle_id": cars[r.IntN(3)], "start": r.IntN(2) == 0, "discount": r.IntN(3) * 1000, "lines": L{s.part(s.A, 1+r.IntN(3), 100000, nil), s.part(s.B, 1+r.IntN(4), 20000, M{"warranty": r.IntN(4) == 0}), labour("Công", 50000, nil)}})
		case 2, 3:
			try("issue", at+"issue", M{})
		case 4:
			try("return", at+"return", M{"lines": L{M{"item_id": []string{s.A, s.B}[r.IntN(2)], "qty": 1}}})
		case 5:
			try("ready", at+"ready", M{})
		case 6:
			try("deliver", at+"deliver", M{"pay": L{M{"amount": r.IntN(3) * 50000}}})
		case 7:
			try([]string{"cancel", "reopen", "rework"}[i%3], at+[]string{"cancel", "reopen", "rework"}[i%3], M{"reason": "x"})
		case 8:
			try("receipt", "/api/receipts", M{"job_id": job, "amount": 1000 * (1 + r.IntN(90)), "kind": []string{"collect", "refund"}[r.IntN(2)]})
		case 9:
			if list := s.list("chu", "/api/receipts"); len(list) > 0 {
				try("receipt cancelled", "/api/receipts/"+list[r.IntN(len(list))].(M)["id"].(string)+"/cancel", M{})
			}
		case 10:
			try("collect", "/api/customers/"+s.customer+"/collect", M{"amount": 1000 * (1 + r.IntN(200))})
		case 11:
			if list := s.list("chu", "/api/documents?type=issue"); len(list) > 0 {
				try("issue cancelled", "/api/documents/"+list[r.IntN(len(list))].(M)["id"].(string)+"/cancel", M{})
			}
		}
		if i%60 != 59 {
			continue
		}
		held, owed := map[string]float64{}, 0.0
		for _, id := range jobs {
			j := s.ok("chu", "GET", "/api/jobs/"+id, nil)
			if j["paid"].(float64) < 0 {
				t.Fatal("paid less than nothing", j["number"])
			}
			if j["status"] == "delivered" {
				owed += j["total"].(float64) - j["paid"].(float64)
			}
			for _, d := range j["issues"].(L) {
				for _, l := range d.(M)["lines"].(L) {
					if d.(M)["status"] == "completed" {
						held[l.(M)["code"].(string)] += l.(M)["qty"].(float64)
					}
				}
			}
			for _, d := range j["returns"].(L) {
				for _, l := range d.(M)["lines"].(L) {
					held[l.(M)["code"].(string)] -= l.(M)["qty"].(float64)
				}
			}
		}
		s.same("A", s.onShelf(s.A), 10-held[codeA])
		s.same("B", s.onShelf(s.B), 100-held[codeB])
		s.same("receivable", s.ok("chu", "GET", "/api/customers/"+s.customer, nil)["receivable"], owed)
	}
	for _, name := range []string{"job", "issue", "return", "deliver", "cancel", "reopen", "receipt", "receipt cancelled", "collect", "issue cancelled"} {
		if done[name] == 0 {
			t.Fatalf("the test never did %s: %v", name, done)
		}
	}
}

func TestReceiptPaysOnlyWithTheRightInTheGarage(t *testing.T) {
	s := repairing(t)
	supplier := s.list("chu", "/api/suppliers")[0].(M)["id"]
	other := s.ok("chu", "POST", "/api/suppliers", M{"name": "Nguồn khác"})["id"]
	body := func(paid any, from any, complete bool) M {
		return M{"type": "receipt", "warehouse_id": s.wh, "supplier_id": from, "paid": paid, "complete": complete, "lines": L{M{"item_id": s.A, "qty": 1, "unit_cost": 5000}}}
	}
	s.no(403, "", "kho", "POST", "/api/documents", body(5000, supplier, true))
	s.no(403, "", "kho", "POST", "/api/documents", body("5000", supplier, false))
	s.ok("kho", "POST", "/api/documents", body(0, supplier, true))
	page := "/api/documents/" + s.ok("chu", "POST", "/api/documents", body(3000, supplier, false))["id"].(string)
	s.no(403, "", "kho", "PUT", page, body(4000, supplier, false))
	s.no(403, "", "kho", "PUT", page, body(3000, other, false))
	s.ok("kho", "PUT", page, body(3000, supplier, true))
	s.same("paid", s.ok("chu", "GET", page, nil)["paid"], 3000)
}
