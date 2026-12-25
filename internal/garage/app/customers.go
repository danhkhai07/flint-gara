package app

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"flintsoftware.vn/flint-gara/internal/garage/domain"
	"flintsoftware.vn/flint-gara/internal/kernel"
	"flintsoftware.vn/flint-gara/internal/platform/config"
)

func isOn(flag *bool) bool { return flag == nil || *flag }

func (s *Service) clock() kernel.Clock { return s.Config.Get().Clock() }

// whole reads a number without decimals. An empty field is zero.
func whole(n kernel.Num, label string, most float64) (int64, error) {
	v, ok := n.Within(0, most)
	if !ok {
		return 0, kernel.Invalid("%s không hợp lệ.", label)
	}
	return kernel.Round(v), nil
}

// vehicleType finds a kind of vehicle in the configuration.
func (s *Service) vehicleType(id string) *config.VehicleType {
	for _, t := range s.Config.Get().VehicleTypes {
		if t.ID == id {
			return &t
		}
	}
	return nil
}
func (s *Service) nameOf(v domain.Vehicle) string {
	return s.vehicleName(v.Make, v.Model, v.Year, v.Type)
}
func (s *Service) vehicleName(make, model string, year *int, kind string) string {
	label := ""
	if t := s.vehicleType(kind); t != nil {
		label = t.Label
	}
	return domain.VehicleName(make, model, year, label)
}

// settleCode keeps the old code or gives out the next one when none was typed, and refuses one that is in use.
func (s *Service) settleCode(ctx context.Context, kind Series, typed, old, id string) (code string, err error) {
	if code = cmp.Or(typed, old); code == "" {
		if code, err = s.NextNumber(ctx, kind); err != nil {
			return "", err
		}
	}
	taken, err := s.CodeTaken(ctx, kind, code, id)
	if err == nil && taken {
		err = kernel.Invalid("Mã %s đã tồn tại.", code)
	}
	return code, err
}

// ---------- customers ----------

func (s *Service) SaveCustomer(ctx context.Context, id string, in CustomerInput) (string, error) {
	err := s.Tx(ctx, func(ctx context.Context) error {
		c, isNew := &domain.Customer{CreatedAt: kernel.Now()}, id == ""
		if !isNew {
			var err error
			if c, err = s.Store.Customer(ctx, id); err != nil {
				return err
			}
			if c == nil {
				return kernel.NotFound("")
			}
		}
		owed := c.OpeningReceivable
		var f kernel.Fields
		typed := f.Text(in.Code, "code", 40)
		if f.Err != nil {
			return f.Err
		}
		code, err := s.settleCode(ctx, CustomerCode, typed, c.Code, id)
		if err != nil {
			return err
		}
		c.Code, c.Active = code, isOn(in.Active)
		c.Name = f.Required(in.Name, "tên khách", 200)
		c.Phone = f.Text(in.Phone, "Điện thoại", 60)
		c.Address = f.Text(in.Address, "Địa chỉ", 300)
		c.TaxCode = f.Text(in.TaxCode, "Mã số thuế", 40)
		c.Note = f.Text(in.Note, "Ghi chú", 1000)
		c.OpeningReceivable = f.Money(in.OpeningReceivable, "Nợ đầu kỳ")
		if f.Err != nil {
			return f.Err
		}
		if isNew {
			id = kernel.NewID()
			c.ID = id
		} else if owed != c.OpeningReceivable {
			a, err := s.account(ctx, id)
			if err != nil {
				return err
			}
			if paid := owed - a.OpeningLeft; c.OpeningReceivable < paid {
				return kernel.Invalid("Khách đã trả %s nợ đầu kỳ, không sửa thấp hơn số đó.", kernel.FormatVN(float64(paid)))
			}
		}
		return s.Store.SaveCustomer(ctx, *c, isNew)
	})
	return id, err
}

// account is one customer with what they owe, or nil.
func (s *Service) account(ctx context.Context, id string) (*CustomerRow, error) {
	if id == "" {
		return nil, nil
	}
	rows, err := s.accounts(ctx, id)
	if len(rows) == 0 {
		return nil, err
	}
	return &rows[0], err
}

func (s *Service) accounts(ctx context.Context, id string) ([]CustomerRow, error) {
	rows, err := s.Accounts(ctx, id)
	if err != nil {
		return nil, err
	}
	vehicles, err := s.Store.Vehicles(ctx, id)
	if err != nil {
		return nil, err
	}
	of := map[string][]VehicleTag{}
	for _, v := range vehicles {
		of[v.CustomerID] = append(of[v.CustomerID], VehicleTag{v.ID, v.Plate, v.PlateColor, v.Type, v.Make, v.Model, v.Year, s.nameOf(v)})
	}
	for i := range rows {
		c := &rows[i]
		c.Receivable = c.OpeningLeft + c.Billed - c.Paid
		if c.Vehicles = of[c.ID]; c.Vehicles == nil {
			c.Vehicles = []VehicleTag{}
		}
	}
	return rows, nil
}

// FindCustomer looks for somebody by code, or by phone when there is no code.
func (s *Service) FindCustomer(ctx context.Context, code, phone string) (*domain.Customer, error) {
	if code != "" {
		return s.CustomerByCode(ctx, code)
	}
	if phone = strings.Join(strings.Fields(phone), ""); phone == "" {
		return nil, nil
	}
	return s.CustomerByPhone(ctx, phone)
}

func (s *Service) Customers(ctx context.Context) ([]CustomerRow, error) { return s.accounts(ctx, "") }

func (s *Service) CustomerDetail(ctx context.Context, id string) (*CustomerDetail, error) {
	c, err := s.account(ctx, id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, kernel.NotFound("")
	}
	out := &CustomerDetail{CustomerRow: *c}
	jobs, err := s.Jobs(ctx, JobListFilter{JobFilter: JobFilter{Customer: id}})
	if err != nil {
		return nil, err
	}
	receipts, err := s.ReceiptList(ctx, ReceiptFilter{Customer: id})
	if err != nil {
		return nil, err
	}
	out.Jobs, out.Receipts = jobs.Rows, receipts.Rows
	return out, nil
}

// ---------- vehicles ----------

func (s *Service) SaveVehicle(ctx context.Context, id string, in VehicleInput) (string, error) {
	err := s.Tx(ctx, func(ctx context.Context) error {
		v, isNew := &domain.Vehicle{CreatedAt: kernel.Now()}, id == ""
		if !isNew {
			var err error
			if v, err = s.Store.Vehicle(ctx, id); err != nil {
				return err
			}
			if v == nil {
				return kernel.NotFound("")
			}
		}
		plate, err := kernel.RequiredText(in.Plate, "biển số", 20)
		if err != nil {
			return err
		}
		if v.PlateKey = domain.PlateKey(plate); len(v.PlateKey) < 4 {
			return kernel.Invalid("Biển số quá ngắn.")
		}
		twin, err := s.VehicleByPlate(ctx, v.PlateKey)
		if err != nil {
			return err
		}
		if twin != nil && twin.ID != id {
			owner, err := s.Store.Customer(ctx, twin.CustomerID)
			if err != nil {
				return err
			}
			return kernel.Invalid("Biển số %s đã có, đang đứng tên %s.", twin.Plate, owner.Name)
		}
		if s.vehicleType(in.Type) == nil {
			return kernel.Invalid("Chọn loại xe.")
		}
		owner, err := s.Store.Customer(ctx, in.CustomerID)
		if err != nil {
			return err
		}
		if owner == nil {
			return kernel.Invalid("Chọn chủ xe.")
		}
		year, err := whole(in.Year, "Đời xe", 2100)
		if err != nil {
			return err
		}
		if v.Year = nil; year != 0 {
			if year < 1950 {
				return kernel.Invalid("Đời xe không hợp lệ.")
			}
			n := int(year)
			v.Year = &n
		}
		v.Type, v.CustomerID, v.Plate, v.PlateColor = in.Type, in.CustomerID, domain.FormatPlate(plate, in.Type), "white"
		if slices.Contains(domain.PlateColors, in.PlateColor) {
			v.PlateColor = in.PlateColor
		}
		var f kernel.Fields
		v.Make = f.Text(in.Make, "Hãng xe", 40)
		v.Model = f.Text(in.Model, "Dòng xe", 60)
		v.Color = f.Text(in.Color, "Màu xe", 40)
		v.VIN = strings.ToUpper(f.Text(in.VIN, "Số khung", 40))
		v.EngineNo = strings.ToUpper(f.Text(in.EngineNo, "Số máy", 40))
		v.Note = f.Text(in.Note, "Ghi chú", 1000)
		if f.Err != nil {
			return f.Err
		}
		if in.NextDate != nil {
			v.NextDate = kernel.DayOr(*in.NextDate)
		}
		if in.NextKM != nil {
			if v.NextKM, err = whole(*in.NextKM, "Km bảo dưỡng tới", maxKM); err != nil {
				return err
			}
		}
		if isNew {
			id = kernel.NewID()
			v.ID = id
		}
		return s.Store.SaveVehicle(ctx, *v, isNew)
	})
	return id, err
}

const maxKM = 9_999_999

func (s *Service) VehicleList(ctx context.Context) ([]VehicleRow, error) {
	vehicles, err := s.Store.Vehicles(ctx, "")
	if err != nil {
		return nil, err
	}
	accounts, err := s.Accounts(ctx, "")
	if err != nil {
		return nil, err
	}
	visits, err := s.Visits(ctx, "")
	if err != nil {
		return nil, err
	}
	owners, seen := map[string]*CustomerRow{}, map[string][]domain.Visit{}
	for i := range accounts {
		owners[accounts[i].ID] = &accounts[i]
	}
	for _, x := range visits {
		seen[x.VehicleID] = append(seen[x.VehicleID], x)
	}
	out, today := []VehicleRow{}, s.clock().Today()
	for _, v := range vehicles {
		out = append(out, s.vehicleRow(v, owners[v.CustomerID].Customer, seen[v.ID], today))
	}
	last := func(v VehicleRow) string {
		if v.LastVisit != nil {
			return *v.LastVisit
		}
		return v.CreatedAt
	}
	slices.SortStableFunc(out, func(a, b VehicleRow) int { return cmp.Compare(last(b), last(a)) })
	return out, nil
}

func (s *Service) vehicleRow(v domain.Vehicle, owner domain.Customer, visits []domain.Visit, today string) VehicleRow {
	row := VehicleRow{Vehicle: v, Outlook: v.Outlook(visits, s.clock(), today), Name: s.nameOf(v), CustomerName: owner.Name, CustomerPhone: owner.Phone, Visits: len(visits)}
	if len(visits) > 0 {
		row.LastVisit = &visits[len(visits)-1].ReceivedAt
	}
	row.Inside = slices.ContainsFunc(visits, func(x domain.Visit) bool { return x.Status.Inside() })
	return row
}

func (s *Service) VehicleDetail(ctx context.Context, id string) (*VehicleDetail, error) {
	v, err := s.Store.Vehicle(ctx, id)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, kernel.NotFound("")
	}
	owner, err := s.Store.Customer(ctx, v.CustomerID)
	if err != nil {
		return nil, err
	}
	visits, err := s.Visits(ctx, id)
	if err != nil {
		return nil, err
	}
	out := &VehicleDetail{VehicleRow: s.vehicleRow(*v, *owner, visits, s.clock().Today()), CustomerCode: owner.Code, Jobs: []PastJobView{}}
	if out.VehicleHistory, err = s.history(ctx, id); err != nil {
		return nil, err
	}
	jobs, err := s.Jobs(ctx, JobListFilter{JobFilter: JobFilter{Vehicle: id}})
	if err != nil {
		return nil, err
	}
	for _, j := range jobs.Rows {
		if j.Status == domain.Delivered {
			out.Spent += j.Total
		}
		lines, err := s.Lines(ctx, j.ID)
		if err != nil {
			return nil, err
		}
		done := []WorkDone{}
		for _, l := range lines {
			if l.State == domain.Approved {
				done = append(done, WorkDone{l.Kind, l.Name, l.Qty, l.Unit, l.Warranty})
			}
		}
		out.Jobs = append(out.Jobs, PastJobView{j, done})
	}
	return out, nil
}

func (s *Service) history(ctx context.Context, vehicleID string) (VehicleHistory, error) {
	out := VehicleHistory{Warranty: []WarrantyLine{}, Advised: []AdvisedLine{}}
	lines, err := s.PastWork(ctx, vehicleID)
	if err != nil {
		return out, err
	}
	visits, err := s.Visits(ctx, vehicleID)
	if err != nil {
		return out, err
	}
	km := int64(0)
	for _, x := range visits {
		km = max(km, x.KM)
	}
	clock := s.clock()
	today := clock.Today()
	same := func(a, b PastLine) bool {
		switch {
		case a.Kind != b.Kind:
			return false
		case a.ItemID != nil:
			return b.ItemID != nil && *a.ItemID == *b.ItemID
		case a.ServiceID != nil:
			return b.ServiceID != nil && *a.ServiceID == *b.ServiceID
		}
		return fold(a.Name) == fold(b.Name)
	}
	advised := []PastLine{}
	for _, l := range lines {
		if l.State == domain.Approved && (l.WarrantyMonths > 0 || l.WarrantyKM > 0) {
			w := WarrantyLine{ID: l.ID, Kind: l.Kind, ItemID: l.ItemID, ServiceID: l.ServiceID, Code: l.Code, Name: l.Name, Number: l.Number, JobID: l.JobID, DeliveredAt: l.DeliveredAt}
			if l.WarrantyMonths > 0 {
				w.Until = domain.MonthsLater(clock.Day(l.DeliveredAt), l.WarrantyMonths)
			}
			if l.WarrantyKM > 0 && l.JobKM > 0 {
				w.UntilKM = l.JobKM + l.WarrantyKM
			}
			w.Live = (w.Until == "" || w.Until >= today) && (w.UntilKM == 0 || km <= w.UntilKM)
			out.Warranty = append(out.Warranty, w)
		}
		since := func(x PastLine) bool {
			return x.State == domain.Approved && x.DeliveredAt > l.DeliveredAt && same(x, l)
		}
		if l.State == domain.Declined && !slices.ContainsFunc(advised, func(x PastLine) bool { return same(x, l) }) && !slices.ContainsFunc(lines, since) {
			advised = append(advised, l)
			out.Advised = append(out.Advised, AdvisedLine{l.ID, l.Kind, l.ItemID, l.ServiceID, l.Code, l.Name, l.Unit, l.Qty, l.UnitPrice, l.Hours, l.Number, l.JobID, l.DeliveredAt, l.Note})
		}
	}
	return out, nil
}

func fold(s string) string { return kernel.Fold(strings.TrimSpace(s)) }

// Reminders are the vehicles that should come back soon, or should have.
func (s *Service) Reminders(ctx context.Context) ([]VehicleRow, error) {
	rows, err := s.VehicleList(ctx)
	if err != nil {
		return nil, err
	}
	today, horizon := s.clock().Today(), s.Config.Get().RemindDays
	rows = slices.DeleteFunc(rows, func(v VehicleRow) bool {
		return v.Due == "" || v.Inside || float64(*v.DueIn) > horizon || v.RemindOn > today
	})
	slices.SortStableFunc(rows, func(a, b VehicleRow) int { return cmp.Compare(a.Due, b.Due) })
	return rows, nil
}

// Remind notes that the owner was called, and when to call again.
func (s *Service) Remind(ctx context.Context, id string, in RemindInput) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		v, err := s.Store.Vehicle(ctx, id)
		if err != nil {
			return err
		}
		if v == nil {
			return kernel.NotFound("")
		}
		if v.RemindNote, err = kernel.Text(in.Note, "Ghi chú", 300); err != nil {
			return err
		}
		now := kernel.Now()
		v.RemindOn, v.RemindedAt = cmp.Or(kernel.DayOr(in.After), kernel.AddDays(s.clock().Today(), 7)), &now
		return s.Store.SaveVehicle(ctx, *v, false)
	})
}
