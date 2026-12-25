package suite

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"flintsoftware.vn/flint-gara/internal/access"
	"flintsoftware.vn/flint-gara/internal/garage"
	repair "flintsoftware.vn/flint-gara/internal/garage/app"
	"flintsoftware.vn/flint-gara/internal/garage/domain"
	"flintsoftware.vn/flint-gara/internal/importing"
	"flintsoftware.vn/flint-gara/internal/kernel"
	"flintsoftware.vn/flint-gara/internal/platform/config"
	"flintsoftware.vn/flint-gara/internal/platform/database"
	"flintsoftware.vn/flint-gara/internal/platform/router"
	"flintsoftware.vn/flint-gara/internal/platform/settings"
	"flintsoftware.vn/flint-gara/internal/shifts"
)

// Garage is the product for repairing vehicles (Flint Gara): the warehouse with vehicles, repair jobs, labour and the
// repair plan, and an account for everyone.
type Garage struct {
	*repair.Service
	suite *Suite
}

func (s *Suite) addGarage(ctx context.Context, file []byte) error {
	if err := s.migrate(ctx, part{garage.Name, garage.Migrations}); err != nil {
		return err
	}
	g := &Garage{garage.New(s.DB, s.Config, s.bus, s.numbers, s.Inventory), s}
	s.Garage = g
	s.tables = append(slices.Clone(garage.Tables), s.tables...)
	if err := s.addAccess(ctx, file, g.policy(), garageSettings); err != nil {
		return err
	}
	s.Router.Handle("GET /api/me", func(ctx context.Context, _ *router.Request) (router.Response, error) {
		return router.OK(shifts.Me{User: access.Asker(ctx)}, nil) // a garage keeps no shifts
	})
	garage.Routes(s.Router, g.Service)
	s.public = g.openToCustomers()
	importing.Routes(s.Router, &importing.Service{Stock: s.Inventory, Config: s.Config, ItemExtra: g.importPart, Owners: g.importOwner})
	return nil
}

var garageSettings = []settings.Definition{
	{Key: "company", Name: "Thông tin gara", Check: settings.Company},
	{Key: "bays", Name: "Khoang sửa chữa", Check: settings.Words(0)},
	{Key: "technicians", Name: "Danh sách thợ", Check: settings.Words(0)},
	{Key: "commission", Name: "Hoa hồng thợ", Check: settings.Number(0, 100)},
	{Key: "remindDays", Name: "Nhắc trước bao nhiêu ngày", Check: settings.Number(0, 90)},
	{Key: "openFrom", Name: "Giờ mở cửa", Check: settings.Number(0, 23)},
	{Key: "openTo", Name: "Giờ đóng cửa", Check: settings.Number(1, 24)},
	{Key: "booking", Name: "Khách đặt lịch", Check: settings.Shape(map[string]settings.Check{"on": settings.Flag, "days": settings.Number(1, 60), "notice": settings.Number(0, 72), "atOnce": settings.Number(0, 50), "closed": settings.Weekdays, "note": settings.Text(300)})},
	{Key: "quoteTerms", Name: "Ghi chú báo giá", Check: settings.Text(1000)},
	{Key: "deliverTerms", Name: "Ghi chú phiếu giao xe", Check: settings.Text(1000)},
	{Key: "allowNegativeStock", Name: "Xuất khi thiếu tồn", Check: settings.Flag},
}

var garagePermissions = []config.Option{
	{ID: "jobs", Label: "Tiếp nhận xe, báo giá, giao xe"}, {ID: "work", Label: "Cập nhật tiến độ sửa chữa"}, {ID: "issue", Label: "Xuất phụ tùng cho phiếu sửa"}, {ID: "credit", Label: "Giao xe khi khách còn nợ"},
	{ID: "price", Label: "Giảm giá quá mức, miễn phí bảo hành"}, {ID: "cancel", Label: "Hủy và mở lại chứng từ"}, {ID: "money", Label: "Thu tiền và công nợ"}, {ID: "customers", Label: "Sửa nợ đầu kỳ của khách"},
	{ID: "catalog", Label: "Phụ tùng, giá bán, công thợ, gói"}, {ID: "stock", Label: "Nhập, chuyển, kiểm kho"}, {ID: "cost", Label: "Xem giá vốn và lãi gộp"}, {ID: "reports", Label: "Xem tổng quan, báo cáo, xuất file"},
	{ID: "settings", Label: "Cấu hình, nhật ký, sao lưu"}, {ID: "users", Label: "Quản lý tài khoản"},
}

// everyday is for whatever most people of the garage need to look something up.
const everyday = "jobs|work|issue|money|stock|reports|catalog"

// thing says "Thêm gói dịch vụ" or "Thêm công thợ" by the address that is used.
func thing(verb string) func(a *access.Action) (can, label string) {
	return func(a *access.Action) (can, label string) {
		if about(a, "kits") {
			return "catalog", verb + " gói dịch vụ"
		}
		return "catalog", verb + " công thợ"
	}
}

var garageRules = []access.Rule{
	{Route: "GET /api/categories /api/warehouses /api/parts /api/stock /api/services /api/kits /api/board /api/search /api/items /api/items/{id} /api/jobs /api/jobs/{id} /api/vehicles /api/vehicles/{id}", Can: everyday},
	{Route: "GET /api/garage/overview /api/plan /api/jobs.csv", Can: "reports"},
	{Route: "GET /api/report", Can: "reports&cost"},
	{Route: "GET /api/parts.csv /api/needs.csv", Can: "stock&cost"},
	{Route: "GET /api/customers /api/customers/{id} /api/receipts", Can: "jobs|money|reports"},
	{Route: "GET /api/reminders /api/bookings /api/bookings/{id}", Can: "jobs|reports"},
	{Route: "GET /api/needs", Can: "stock|issue|reports"},
	{Route: "GET /api/suppliers /api/suppliers/{id} /api/documents /api/documents/{id}", Can: "stock|issue"},

	{Route: "POST /api/jobs", Can: "jobs", Label: "Tiếp nhận xe", Event: "job.created"},
	{Route: "PUT /api/jobs/{id}", Can: "jobs", Label: "Sửa phiếu sửa chữa", Event: "job.updated"},
	{Route: "POST /api/jobs/{id}/answer", Can: "jobs", Label: "Ghi khách duyệt báo giá", Event: "job.answered"},
	{Route: "POST /api/jobs/{id}/start", Can: "jobs|work", Label: "Bắt đầu sửa", Event: "job.started"},
	{Route: "POST /api/jobs/{id}/issue", Can: "issue", Label: "Xuất phụ tùng cho phiếu", Event: "job.issued"},
	{Route: "POST /api/jobs/{id}/return", Can: "issue", Label: "Nhận lại phụ tùng", Event: "job.returned"},
	{Route: "POST /api/jobs/{id}/assign", Can: "jobs|work", Event: "job.assigned"},
	{Route: "POST /api/jobs/{id}/tick", Can: "jobs|work", Event: "job.ticked"},
	{Route: "POST /api/jobs/{id}/ready", Can: "jobs|work", Label: "Báo sửa xong", Event: "job.ready"},
	{Route: "POST /api/jobs/{id}/rework", Can: "jobs|work", Label: "Chuyển lại đang sửa", Event: "job.started"},
	{Route: "POST /api/jobs/{id}/deliver", Can: "jobs", Label: "Giao xe", Event: "job.delivered"},
	{Route: "POST /api/jobs/{id}/reopen", Can: "cancel", Label: "Mở lại phiếu đã giao", Event: "job.reopened"},
	{Route: "POST /api/jobs/{id}/cancel", Can: "cancel", Label: "Hủy phiếu sửa", Event: "job.cancelled"},
	{Route: "POST /api/bookings", Can: "jobs", Label: "Thêm lịch hẹn", Event: "booking.created"},
	{Route: "PUT /api/bookings/{id}", Can: "jobs", Label: "Sửa lịch hẹn", Event: "booking.changed"},
	{Route: "POST /api/bookings/{id}/confirm", Can: "jobs", Label: "Xác nhận lịch hẹn", Event: "booking.changed"},
	{Route: "POST /api/bookings/{id}/cancel", Can: "jobs", Label: "Hủy lịch hẹn", Event: "booking.changed"},
	{Route: "POST /api/bookings/{id}/miss", Can: "jobs", Label: "Ghi khách không tới", Event: "booking.changed"},
	{Route: "POST /api/bookings/{id}/receive", Can: "jobs", Label: "Tiếp nhận xe đã hẹn", Event: "job.created"},
	{Route: "POST /api/receipts", Event: "receipt.created", Choose: func(a *access.Action) (can, label string) {
		var in repair.ReceiptInput
		if a.Decode(&in); in.Kind == domain.Refund {
			return "money", "Hoàn tiền khách"
		}
		return "money", "Thu tiền"
	}},
	{Route: "POST /api/receipts/{id}/cancel", Can: "cancel", Label: "Hủy phiếu thu chi", Event: "receipt.cancelled"},
	{Route: "POST /api/customers/{id}/collect", Can: "money", Label: "Thu nợ", Event: "receipt.created"},
	{Route: "POST /api/customers", Can: "jobs", Label: "Thêm khách", Event: "customer.created"},
	{Route: "PUT /api/customers/{id}", Can: "jobs", Label: "Sửa khách", Event: "customer.updated"},
	{Route: "POST /api/vehicles", Can: "jobs", Label: "Thêm xe", Event: "vehicle.created"},
	{Route: "PUT /api/vehicles/{id}", Can: "jobs", Label: "Sửa xe", Event: "vehicle.updated"},
	{Route: "POST /api/vehicles/{id}/remind", Can: "jobs", Label: "Ghi đã nhắc khách", Event: "vehicle.reminded"},
	{Route: "POST /api/services /api/kits", Event: "catalog.changed", Choose: thing("Thêm")},
	{Route: "PUT /api/services/{id} /api/kits/{id}", Event: "catalog.changed", Choose: thing("Sửa")},
	{Route: "POST /api/items", Can: "catalog", Label: "Thêm phụ tùng", Event: "item.created"},
	{Route: "PUT /api/items/{id}", Can: "catalog", Label: "Sửa phụ tùng", Event: "item.updated"},
	{Route: "POST /api/needs/order", Can: "stock", Label: "Lập phiếu nhập từ danh sách cần nhập", Event: "stock.changed"},
	{Route: "POST /api/import/items", Can: "catalog&stock", Label: "Nhập danh sách phụ tùng", Event: "item.imported"},
	{Route: "POST /api/import/customers", Can: "jobs&customers", Label: "Nhập danh sách khách và xe", Event: "customer.imported"},
}

func (g *Garage) policy() *access.Policy {
	return &access.Policy{
		Place: "gara", Permissions: garagePermissions,
		Roles: []config.Role{
			{ID: access.Owner, Label: "Chủ gara", Can: allBut(garagePermissions), MaxDiscount: 100},
			{ID: "manager", Label: "Quản lý", Can: allBut(garagePermissions, "settings", "users"), MaxDiscount: 100},
			{ID: "adviser", Label: "Cố vấn dịch vụ", Can: []string{"jobs", "work", "money"}, MaxDiscount: 5},
			{ID: "stock", Label: "Thủ kho", Can: []string{"issue", "stock", "cost"}},
			{ID: "tech", Label: "Thợ", Can: []string{"work"}},
		},
		Approval: map[string]string{"price": "Giảm giá quá mức cho phép hoặc làm miễn phí", "credit": "Giao xe khi khách còn nợ", "cancel": "Hủy hoặc mở lại chứng từ", "customers": "Sửa nợ đầu kỳ của khách"},
		Rules:    slices.Concat(garageRules, warehouseRules, accountRules),
		Targets: slices.Concat([]access.Target{{Prefix: "jobs", Table: "jobs", Column: "number||' · '||(SELECT plate FROM vehicles v WHERE v.id=vehicle_id)"}, {Prefix: "receipts", Table: "receipts", Column: "number"}, {Prefix: "bookings", Table: "bookings", Column: "plate||' · '||name"},
			{Prefix: "customers", Table: "customers", Column: "name"}, {Prefix: "vehicles", Table: "vehicles", Column: "plate"}, {Prefix: "services", Table: "services", Column: "name"}, {Prefix: "kits", Table: "kits", Column: "name"}}, warehouseTargets),
		Secret: append(slices.Clone(secret), "outside_cost"), Check: g.check, Settle: g.settle, Detail: g.detail,
	}
}

// figure is a number that the log follows through a change.
type figure struct {
	label, query string
	was          int64
}

// follow finds the number that matters on the thing an action changes.
func (g *Garage) follow(ctx context.Context, a *access.Action) (*figure, error) {
	if a.Method != "PUT" || a.Step {
		return nil, nil
	}
	for prefix, f := range map[string]figure{"items": {"Giá bán", "SELECT price FROM items WHERE id=?", 0}, "customers": {"Nợ đầu kỳ", "SELECT opening_receivable FROM customers WHERE id=?", 0}, "jobs": {"Tổng", "SELECT total FROM jobs WHERE id=?", 0}} {
		if about(a, prefix) {
			n, err := database.One[int64](ctx, g.suite.DB, f.query, a.ID)
			if n == nil {
				return nil, err
			}
			f.was = *n
			return &f, err
		}
	}
	return nil, nil
}

// check asks for more rights when it depends on what is being written.
func (g *Garage) check(ctx context.Context, a *access.Action) error {
	was, err := g.follow(ctx, a)
	if err != nil {
		return err
	}
	a.Before = was
	if err := checkPaid(ctx, g.suite.DB, a); err != nil {
		return err
	}
	may := func(rule string) bool { return access.May(a.Person, rule) }
	saves := !a.Step && (a.Method == "POST" || a.Method == "PUT")
	if about(a, "jobs") && saves {
		var in repair.JobInput
		if err := a.Decode(&in); err != nil {
			return err
		}
		if !may("price") {
			low, err := g.UnderPriced(ctx, a.ID, in, a.Person.MaxDiscount)
			if err != nil {
				return err
			}
			if low {
				if err := a.Demand(ctx, "price"); err != nil {
					return err
				}
			}
		}
		if in.NewCustomer != nil && in.NewCustomer.OpeningReceivable.Float() != 0 {
			return a.Demand(ctx, "customers")
		}
	}
	if about(a, "customers") && saves && !may("customers") {
		var in repair.CustomerInput
		if err := a.Decode(&in); err != nil {
			return err
		}
		old := int64(0)
		if was != nil {
			old = was.was
		}
		if in.OpeningReceivable.Float() != float64(old) {
			return a.Demand(ctx, "customers")
		}
	}
	if about(a, "jobs") && strings.HasSuffix(a.Path, "/deliver") {
		var in repair.DeliverInput
		if err := a.Decode(&in); err != nil {
			return err
		}
		if slices.ContainsFunc(in.Pay, func(p repair.PayInput) bool { return p.Amount.Float() > 0 }) {
			return a.Demand(ctx, "money")
		}
	}
	return nil
}

// settle: whether a vehicle leaves with a debt is only known once the payment has been written.
func (g *Garage) settle(ctx context.Context, a *access.Action) error {
	if !about(a, "jobs") || !strings.HasSuffix(a.Path, "/deliver") || access.May(a.Person, "credit") {
		return nil
	}
	debt, err := g.LeavesDebt(ctx, a.ID)
	if err == nil && debt {
		err = a.Demand(ctx, "credit")
	}
	return err
}

func (g *Garage) detail(ctx context.Context, a *access.Action) (string, error) {
	if f, _ := a.Before.(*figure); f != nil {
		now, err := database.One[int64](ctx, g.suite.DB, f.query, a.ID)
		if err != nil || *now == f.was {
			return "", err
		}
		return change(f.label, f.was, *now), nil
	}
	var in struct {
		Accept  []string   `json:"accept"`
		Decline []string   `json:"decline"`
		Reason  string     `json:"reason"`
		Note    string     `json:"note"`
		Amount  kernel.Num `json:"amount"`
	}
	switch _, step, _ := strings.Cut(strings.TrimPrefix(a.Path, "/api/"), "/"); {
	case strings.HasSuffix(step, "/answer"):
		a.Decode(&in)
		out := []string{}
		if n := len(in.Accept); n > 0 {
			out = append(out, fmt.Sprintf("đồng ý %d", n))
		}
		if n := len(in.Decline); n > 0 {
			out = append(out, fmt.Sprintf("từ chối %d hạng mục", n))
		}
		return strings.Join(out, ", "), nil
	case strings.HasSuffix(step, "/cancel"):
		a.Decode(&in)
		return kernel.Clip(in.Reason, 300), nil
	case strings.HasSuffix(step, "/remind"):
		a.Decode(&in)
		return kernel.Clip(in.Note, 300), nil
	case a.Path == "/api/receipts", strings.HasSuffix(step, "/collect"):
		a.Decode(&in)
		return kernel.FormatVN(in.Amount.Float()), nil
	}
	return g.suite.describe(a), nil
}

// ---------- lists from Excel ----------

// importPart reads the warranty of a part and where it lies.
func (g *Garage) importPart(_ context.Context, row importing.Row) (func(ctx context.Context, itemID, warehouseID string) error, error) {
	var months, km kernel.Num
	if err := row.Number("warranty_months", "Bảo hành (tháng)", &months); err != nil {
		return nil, err
	}
	if err := row.Number("warranty_km", "Bảo hành (km)", &km); err != nil {
		return nil, err
	}
	return func(ctx context.Context, itemID, warehouseID string) error {
		return g.SetTerms(ctx, itemID, warehouseID, months, km, row.Text("shelf"))
	}, nil
}

// importOwner reads one vehicle with its owner. A customer with several vehicles takes several rows.
func (g *Garage) importOwner(ctx context.Context, row importing.Row, seen map[string]bool) (created bool, err error) {
	code, phone, plate := row.Text("code"), row.Text("phone"), row.Text("plate")
	old, err := g.FindCustomer(ctx, code, phone)
	if err != nil {
		return false, err
	}
	id, c := "", repair.CustomerInput{}
	if old != nil {
		if id = old.ID; seen[id] && plate == "" {
			return false, importing.ErrTwice
		}
		c = repair.CustomerInput{Code: old.Code, Name: old.Name, Phone: old.Phone, Address: old.Address, TaxCode: old.TaxCode, Note: old.Note, OpeningReceivable: kernel.N(float64(old.OpeningReceivable)), Active: &old.Active}
	}
	if old == nil || !seen[id] {
		row.Fill(map[string]*string{"code": &c.Code, "name": &c.Name, "phone": &c.Phone, "address": &c.Address, "tax_code": &c.TaxCode, "note": &c.Note})
		c.Name = cmp.Or(c.Name, c.Phone, plate)
		if err := row.Number("opening_receivable", "Nợ đầu kỳ", &c.OpeningReceivable); err != nil {
			return false, err
		}
		if id, err = g.SaveCustomer(ctx, id, c); err != nil {
			return false, err
		}
		seen[id] = true
	}
	if plate == "" {
		return old == nil, nil
	}
	car, err := g.VehicleByPlate(ctx, domain.PlateKey(plate))
	if err != nil {
		return false, err
	}
	v, carID := repair.VehicleInput{Plate: plate}, ""
	if car != nil {
		if car.CustomerID != id {
			return false, kernel.Invalid("Biển số %s đang đứng tên khách khác.", car.Plate)
		}
		carID = car.ID
		v = repair.VehicleInput{Plate: car.Plate, PlateColor: car.PlateColor, Type: car.Type, Make: car.Make, Model: car.Model, Color: car.Color, VIN: car.VIN, EngineNo: car.EngineNo, Note: car.Note}
		if car.Year != nil {
			v.Year = kernel.N(float64(*car.Year))
		}
	}
	if typed := row.Text("type"); typed != "" || car == nil {
		if v.Type, err = g.typeNamed(typed); err != nil {
			return false, err
		}
	}
	row.Fill(map[string]*string{"make": &v.Make, "model": &v.Model, "color": &v.Color, "vin": &v.VIN, "engine_no": &v.EngineNo})
	if err := row.Number("year", "Đời xe", &v.Year); err != nil {
		return false, err
	}
	v.CustomerID = id
	_, err = g.SaveVehicle(ctx, carID, v)
	return old == nil, err
}

// typeNamed finds a kind of vehicle by what people write in a sheet. An empty cell is the first kind.
func (g *Garage) typeNamed(typed string) (string, error) {
	types, names := g.Config.Get().VehicleTypes, []string{}
	for _, t := range types {
		if typed == "" || kernel.Fold(t.ID) == kernel.Fold(typed) || kernel.Fold(t.Label) == kernel.Fold(typed) {
			return t.ID, nil
		}
		names = append(names, t.Label)
	}
	return "", kernel.Invalid("Chưa có loại xe \"%s\". Dùng %s.", typed, strings.Join(names, " hoặc "))
}
