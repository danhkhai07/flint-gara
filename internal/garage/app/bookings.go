package app

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"flintsoftware.vn/flint-gara/internal/garage/domain"
	"flintsoftware.vn/flint-gara/internal/kernel"
)

// ---------- what customers do through the link ----------

const bookingsPerPhone = 3 // that are still to come

func (s *Service) mustBeOpen() error {
	if !s.Config.Get().Booking.On {
		return kernel.Refuse(kernel.KindForbidden, "Gara chưa nhận đặt lịch qua mạng. Vui lòng gọi điện.")
	}
	return nil
}

// BookingPage is what a customer sees before choosing anything.
func (s *Service) BookingPage(ctx context.Context) (*BookingPage, error) {
	cfg := s.Config.Get()
	out := &BookingPage{Demo: cfg.Demo.Local, On: cfg.Booking.On, Name: cmp.Or(cfg.Company.Name, cfg.Brand.Name), Logo: cfg.Brand.Logo, Accent: cfg.Brand.Accent, Address: cfg.Company.Address, Phone: cfg.Company.Phone,
		Note: cfg.Booking.Note, Open: domain.OpeningHours(cfg.OpenFrom, cfg.OpenTo).Open, Close: domain.OpeningHours(cfg.OpenFrom, cfg.OpenTo).Close, Types: []BookingType{}}
	if !out.On {
		return out, nil
	}
	services, err := s.Services(ctx)
	if err != nil {
		return nil, err
	}
	for _, t := range cfg.VehicleTypes {
		x := BookingType{ID: t.ID, Label: t.Label, Kinds: []string{}, Makes: []BookingMake{}}
		for _, v := range services {
			if v.Active && v.Category != "" && (v.VehicleType == "" || v.VehicleType == t.ID) && !slices.Contains(x.Kinds, v.Category) {
				x.Kinds = append(x.Kinds, v.Category)
			}
		}
		for _, m := range cfg.Makes {
			if m.Type == t.ID {
				x.Makes = append(x.Makes, BookingMake{m.Name, m.Models})
			}
		}
		out.Types = append(out.Types, x)
	}
	return out, nil
}

// FreeDays tells when a vehicle can come for some work. A customer only learns which hours are free, never why.
func (s *Service) FreeDays(ctx context.Context, vehicleType string, kinds []string) ([]BookingDay, error) {
	if err := s.mustBeOpen(); err != nil {
		return nil, err
	}
	services, err := s.Services(ctx)
	if err != nil {
		return nil, err
	}
	return s.freeDays(ctx, domain.BookingHours(services, vehicleType, kinds), "")
}

// freeDays leaves out one booking, so that it can move within its own time.
func (s *Service) freeDays(ctx context.Context, length float64, except string) ([]BookingDay, error) {
	cfg, clock := s.Config.Get(), s.clock()
	days := []string{}
	for i := range min(60, max(1, int(cfg.Booking.Days))) + 1 {
		days = append(days, kernel.AddDays(clock.Today(), i))
	}
	p, err := s.lay(ctx, days, except)
	if err != nil {
		return nil, err
	}
	earliest := kernel.Stamp(time.Now().Add(time.Duration(cfg.Booking.Notice * float64(time.Hour))))
	out := []BookingDay{}
	for _, day := range days {
		d := BookingDay{Day: day, Closed: s.closedOn(day), Hours: []BookingHour{}}
		for i, free := range domain.FreeHours(domain.Busy(p.blocks[day], p.open), cfg.Room(), length) {
			hour := p.open.Open + i
			free = free && !d.Closed && s.at(day, hour) >= earliest
			d.Free = d.Free || free
			d.Hours = append(d.Hours, BookingHour{hour, free})
		}
		out = append(out, d)
	}
	return out, nil
}

func (s *Service) at(day string, hour int) string {
	return s.clock().At(day, fmt.Sprintf("%02d:00:00", hour))
}

func (s *Service) closedOn(day string) bool {
	t, _ := time.Parse("2006-01-02", day)
	return slices.Contains(s.Config.Get().Booking.Closed, int(t.Weekday()))
}

// mustBeFree refuses a time that is not, or no longer, offered.
func (s *Service) mustBeFree(ctx context.Context, day string, hour int, length float64, except string) error {
	days, err := s.freeDays(ctx, length, except)
	if err != nil {
		return err
	}
	for _, d := range days {
		if d.Day == day && slices.Contains(d.Hours, BookingHour{hour, true}) {
			return nil
		}
	}
	return kernel.Refuse(kernel.KindConflict, "Giờ này vừa hết chỗ. Vui lòng chọn giờ khác.")
}

// Book keeps a time for a customer.
func (s *Service) Book(ctx context.Context, in BookInput) (*MyBooking, error) {
	if err := s.mustBeOpen(); err != nil {
		return nil, err
	}
	if in.Website != "" { // people do not see this field, programs fill it in
		return nil, kernel.Invalid("Không gửi được, hãy tải lại trang.")
	}
	day := kernel.DayOr(in.Day)
	hour, ok := in.Hour.Within(0, 23)
	if day == "" || !ok || !in.Hour.Filled() || hour != float64(int(hour)) {
		return nil, kernel.Invalid("Chọn ngày và giờ.")
	}
	b, err := s.readBooking(ctx, BookingInput{Name: in.Name, Phone: in.Phone, Plate: in.Plate, Type: in.Type, Make: in.Make, Model: in.Model, Kinds: in.Kinds, Complaint: in.Complaint, StartsAt: s.at(day, int(hour))}, domain.Booking{Source: "link", Status: domain.Waiting})
	if err != nil {
		return nil, err
	}
	err = s.Tx(ctx, func(ctx context.Context) error {
		coming, err := s.Expected(ctx)
		if err != nil {
			return err
		}
		now, theirs := time.Now(), 0
		for _, x := range coming {
			if x.StartsAt < kernel.Stamp(now) {
				continue
			}
			if x.PlateKey == b.PlateKey {
				if x.Phone == b.Phone && x.StartsAt == b.StartsAt && x.CreatedAt > kernel.Stamp(now.Add(-10*time.Minute)) {
					b = &x // the same form sent again because the answer got lost
					return nil
				}
				return kernel.Invalid("Xe này đã có một lịch hẹn. Mở lại link đã nhận để đổi giờ, hoặc gọi gara.")
			}
			if x.Phone == b.Phone {
				theirs++
			}
		}
		if theirs >= bookingsPerPhone {
			return kernel.Invalid("Số điện thoại này đã có %d lịch hẹn. Vui lòng gọi gara để hẹn thêm.", theirs)
		}
		if err := s.mustBeFree(ctx, day, int(hour), b.Hours, ""); err != nil {
			return err
		}
		return s.addBooking(ctx, b)
	})
	if err != nil {
		return nil, err
	}
	return s.mine(b), nil
}

func (s *Service) addBooking(ctx context.Context, b *domain.Booking) error {
	b.ID, b.Code, b.CreatedAt = kernel.NewID(), strings.ReplaceAll(kernel.NewID(), "-", ""), kernel.Now()
	return s.SaveBooking(ctx, *b, true)
}

// readBooking checks a form and fills it into a booking.
func (s *Service) readBooking(ctx context.Context, in BookingInput, b domain.Booking) (*domain.Booking, error) {
	var f kernel.Fields
	b.Name = f.Required(in.Name, "tên", 100)
	phone := f.Required(in.Phone, "số điện thoại", 60)
	plate := f.Required(in.Plate, "biển số", 20)
	b.Make, b.Model = f.Text(in.Make, "Hãng xe", 40), f.Text(in.Model, "Dòng xe", 60)
	b.Complaint, b.Note = f.Text(in.Complaint, "Mô tả", 500), f.Text(in.Note, "Ghi chú", 500)
	if f.Err != nil {
		return nil, f.Err
	}
	var ok bool
	if b.Phone, ok = domain.FormatPhone(phone); !ok {
		return nil, kernel.Invalid("Số điện thoại chưa đúng.")
	}
	if s.vehicleType(in.Type) == nil {
		return nil, kernel.Invalid("Chọn loại xe.")
	}
	b.Type, b.Plate, b.PlateKey = in.Type, domain.FormatPlate(plate, in.Type), domain.PlateKey(plate)
	if len(b.PlateKey) < 4 {
		return nil, kernel.Invalid("Biển số quá ngắn.")
	}
	services, err := s.Services(ctx)
	if err != nil {
		return nil, err
	}
	kinds := []string{}
	for _, k := range in.Kinds {
		if !slices.Contains(kinds, k) && slices.ContainsFunc(services, func(x domain.Service) bool { return x.Category == k && k != "" }) {
			kinds = append(kinds, k)
		}
	}
	b.Work, b.Hours = strings.Join(kinds, "\n"), domain.BookingHours(services, in.Type, kinds)
	if in.Hours.Filled() && in.Hours.Float() != 0 {
		if b.Hours, ok = in.Hours.Within(.5, 40); !ok {
			return nil, kernel.Invalid("Số giờ làm không hợp lệ.")
		}
	}
	if b.StartsAt = kernel.ReadStamp(in.StartsAt); b.StartsAt == "" {
		return nil, kernel.Invalid("Chọn ngày và giờ.")
	}
	return &b, nil
}

func (s *Service) mine(b *domain.Booking) *MyBooking {
	clock := s.clock()
	return &MyBooking{Code: b.Code, Status: b.Status, Day: clock.Day(b.StartsAt), Hour: clock.Hour(b.StartsAt)[:5], StartsAt: b.StartsAt, Plate: b.Plate, Vehicle: s.vehicleName(b.Make, b.Model, nil, b.Type),
		Type: b.Type, Kinds: b.Kinds(), Complaint: b.Complaint, Name: b.Name, Open: b.Status.Expected() && b.StartsAt > kernel.Now()}
}

func (s *Service) byCode(ctx context.Context, code string) (*domain.Booking, error) {
	b, err := s.BookingByCode(ctx, code)
	if err == nil && b == nil {
		err = kernel.NotFound("lịch hẹn")
	}
	return b, err
}

// MyBooking is the page behind the customer's own link. It works on when the garage takes no new bookings.
func (s *Service) MyBooking(ctx context.Context, code string) (*MyBooking, error) {
	b, err := s.byCode(ctx, code)
	if err != nil {
		return nil, err
	}
	return s.mine(b), nil
}

// MyFreeDays are the times a booking can move to.
func (s *Service) MyFreeDays(ctx context.Context, code string) ([]BookingDay, error) {
	b, err := s.byCode(ctx, code)
	if err != nil {
		return nil, err
	}
	return s.freeDays(ctx, b.Hours, b.ID)
}

func (s *Service) changeMine(ctx context.Context, code string, do func(ctx context.Context, b *domain.Booking) error) (*MyBooking, error) {
	var b *domain.Booking
	err := s.Tx(ctx, func(ctx context.Context) (err error) {
		if b, err = s.byCode(ctx, code); err != nil {
			return err
		}
		if !b.Status.Expected() || b.StartsAt <= kernel.Now() {
			return kernel.Invalid("Lịch hẹn này không đổi được nữa. Vui lòng gọi gara.")
		}
		if err := do(ctx, b); err != nil {
			return err
		}
		return s.SaveBooking(ctx, *b, false)
	})
	if err != nil {
		return nil, err
	}
	return s.mine(b), nil
}

// CancelMine gives the time back.
func (s *Service) CancelMine(ctx context.Context, code string) (*MyBooking, error) {
	return s.changeMine(ctx, code, func(_ context.Context, b *domain.Booking) error { return b.Close(domain.Dropped, "Khách tự hủy") })
}

// MoveMine changes the time. The garage has to confirm again.
func (s *Service) MoveMine(ctx context.Context, code string, in BookingMove) (*MyBooking, error) {
	return s.changeMine(ctx, code, func(ctx context.Context, b *domain.Booking) error {
		day := kernel.DayOr(in.Day)
		hour, ok := in.Hour.Within(0, 23)
		if day == "" || !ok || !in.Hour.Filled() || hour != float64(int(hour)) {
			return kernel.Invalid("Chọn ngày và giờ.")
		}
		if err := s.mustBeFree(ctx, day, int(hour), b.Hours, b.ID); err != nil {
			return err
		}
		b.StartsAt, b.Status = s.at(day, int(hour)), domain.Waiting
		return nil
	})
}

// ---------- what the garage does ----------

// BookingList is everything still to come, and what was closed in the last week.
func (s *Service) BookingList(ctx context.Context) (*BookingList, error) {
	clock := s.clock()
	coming, err := s.Expected(ctx)
	if err != nil {
		return nil, err
	}
	closed, err := s.ClosedBookings(ctx, clock.Start(kernel.AddDays(clock.Today(), -7)))
	if err != nil {
		return nil, err
	}
	out := &BookingList{Rows: []BookingRow{}, Today: clock.Today()}
	for _, b := range append(coming, closed...) {
		row, err := s.bookingRow(ctx, b)
		if err != nil {
			return nil, err
		}
		out.Rows = append(out.Rows, *row)
	}
	return out, nil
}

func (s *Service) bookingRow(ctx context.Context, b domain.Booking) (*BookingRow, error) {
	row := &BookingRow{Booking: b, Day: s.clock().Day(b.StartsAt), Kinds: b.Kinds(), Overdue: b.Overdue(time.Now()), VehicleName: s.vehicleName(b.Make, b.Model, nil, b.Type), PlateColor: "white"}
	car, err := s.VehicleByPlate(ctx, b.PlateKey)
	if car == nil || err != nil {
		return row, err
	}
	owner, err := s.Store.Customer(ctx, car.CustomerID)
	if owner == nil || err != nil {
		return row, err
	}
	row.VehicleID, row.Owner, row.PlateColor, row.VehicleName = car.ID, owner.Name, car.PlateColor, s.nameOf(*car)
	return row, nil
}

func (s *Service) BookingView(ctx context.Context, id string) (*BookingRow, error) {
	b, err := s.Store.Booking(ctx, id)
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, kernel.NotFound("lịch hẹn")
	}
	return s.bookingRow(ctx, *b)
}

// WriteBooking is for customers who call. Staff may take more vehicles than the link offers.
func (s *Service) WriteBooking(ctx context.Context, id string, in BookingInput) (string, error) {
	err := s.Tx(ctx, func(ctx context.Context) error {
		old := &domain.Booking{Source: "staff", Status: domain.Confirmed}
		if id != "" {
			var err error
			if old, err = s.Store.Booking(ctx, id); err != nil {
				return err
			}
			if old == nil {
				return kernel.NotFound("lịch hẹn")
			}
			if !old.Status.Expected() {
				return kernel.Invalid("Lịch hẹn này đã đóng.")
			}
		}
		b, err := s.readBooking(ctx, in, *old)
		if err != nil {
			return err
		}
		if id != "" {
			return s.SaveBooking(ctx, *b, false)
		}
		err = s.addBooking(ctx, b)
		id = b.ID
		return err
	})
	return id, err
}

func (s *Service) changeBooking(ctx context.Context, id string, do func(ctx context.Context, b *domain.Booking) error) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		b, err := s.Store.Booking(ctx, id)
		if err != nil {
			return err
		}
		if b == nil {
			return kernel.NotFound("lịch hẹn")
		}
		if err := do(ctx, b); err != nil {
			return err
		}
		return s.SaveBooking(ctx, *b, false)
	})
}

func (s *Service) ConfirmBooking(ctx context.Context, id string, _ struct{}) error {
	return s.changeBooking(ctx, id, func(_ context.Context, b *domain.Booking) error { return b.Confirm() })
}
func (s *Service) CancelBooking(ctx context.Context, id string, in ReasonInput) error {
	reason, err := kernel.Text(in.Reason, "Lý do", 300)
	if err != nil {
		return err
	}
	return s.changeBooking(ctx, id, func(_ context.Context, b *domain.Booking) error { return b.Close(domain.Dropped, reason) })
}
func (s *Service) MissBooking(ctx context.Context, id string, _ struct{}) error {
	return s.changeBooking(ctx, id, func(_ context.Context, b *domain.Booking) error { return b.Close(domain.Missed, "") })
}

// ReceiveBooking turns a booking into a job when the vehicle is there. Someone who was here before is known by the
// plate, then by the phone number.
func (s *Service) ReceiveBooking(ctx context.Context, id string, adviser string) (jobID string, err error) {
	err = s.changeBooking(ctx, id, func(ctx context.Context, b *domain.Booking) error {
		if !b.Status.Expected() {
			return kernel.Invalid("Lịch hẹn này đã đóng.")
		}
		complaint := strings.Join(b.Kinds(), ", ")
		if b.Complaint != "" {
			complaint = strings.TrimPrefix(complaint+". "+b.Complaint, ". ")
		}
		in := JobInput{Complaint: &complaint, PlannedAt: &b.StartsAt, Note: &b.Note, KMOK: true}
		if slices.Contains(s.Config.Get().Advisers, adviser) {
			in.Adviser = &adviser
		}
		car, err := s.VehicleByPlate(ctx, b.PlateKey)
		if err != nil {
			return err
		}
		if car != nil {
			in.VehicleID, in.CustomerID = car.ID, car.CustomerID
			owner, err := s.Store.Customer(ctx, car.CustomerID)
			if err != nil {
				return err
			}
			if owner != nil && kernel.Fold(owner.Name) != kernel.Fold(b.Name) { // somebody else brings it
				note := strings.TrimSpace(fmt.Sprintf("Người hẹn: %s, %s. %s", b.Name, b.Phone, b.Note))
				in.Note = &note
			}
		} else {
			in.NewVehicle = &VehicleInput{Plate: b.Plate, Type: b.Type, Make: b.Make, Model: b.Model}
			known, err := s.FindCustomer(ctx, "", b.Phone)
			if err != nil {
				return err
			}
			if known != nil {
				in.CustomerID = known.ID
			} else {
				in.NewCustomer = &CustomerInput{Name: b.Name, Phone: b.Phone}
			}
		}
		if jobID, err = s.WriteJob(ctx, "", in); err != nil {
			return err
		}
		return b.Arrive(jobID)
	})
	return jobID, err
}
