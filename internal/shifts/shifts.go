// Package shifts is the domain of the cash drawer (ca thu ngân): who had it, what should be in it and what was counted.
package shifts

import (
	"context"
	"encoding/json"
	"slices"

	"flintsoftware.vn/flint-gara/internal/access"
	"flintsoftware.vn/flint-gara/internal/kernel"
	"flintsoftware.vn/flint-gara/internal/platform/config"
	"flintsoftware.vn/flint-gara/internal/platform/database"
	"flintsoftware.vn/flint-gara/internal/platform/numbering"
	"flintsoftware.vn/flint-gara/internal/platform/router"
	"flintsoftware.vn/flint-gara/internal/sales/domain"
)

const Name = "shifts"

var Migrations = []database.Migration{database.SQL(`
	CREATE TABLE IF NOT EXISTS shifts (id TEXT PRIMARY KEY, number TEXT NOT NULL UNIQUE, user_id TEXT NOT NULL, user_name TEXT NOT NULL, opened_at TEXT NOT NULL, opening_cash INTEGER NOT NULL DEFAULT 0,
		closed_at TEXT, counted_cash INTEGER, expected_cash INTEGER, summary TEXT NOT NULL DEFAULT '', note TEXT NOT NULL DEFAULT '');
	CREATE UNIQUE INDEX IF NOT EXISTS shifts_open ON shifts(user_id) WHERE closed_at IS NULL;
	CREATE TABLE IF NOT EXISTS shift_moves (id INTEGER PRIMARY KEY AUTOINCREMENT, shift_id TEXT NOT NULL REFERENCES shifts(id) ON DELETE CASCADE, kind TEXT NOT NULL CHECK (kind IN ('in','out')),
		amount INTEGER NOT NULL, reason TEXT NOT NULL, at TEXT NOT NULL);`)}

var Tables = []string{"shift_moves", "shifts"}

// Shift is the time one person had the drawer.
type Shift struct {
	ID           string  `json:"id"`
	Number       string  `json:"number"`
	UserID       string  `json:"user_id"`
	UserName     string  `json:"user_name"`
	OpenedAt     string  `json:"opened_at"`
	OpeningCash  int64   `json:"opening_cash"`
	ClosedAt     *string `json:"closed_at"`
	CountedCash  *int64  `json:"counted_cash"`
	ExpectedCash *int64  `json:"expected_cash"`
	Note         string  `json:"note"`
}

// Summary is what went through the drawer. It is worked out while the shift is open and kept as it was when it closed.
type Summary struct {
	Methods   []MethodSum `json:"methods"`
	Collected int64       `json:"collected"`
	Refunded  int64       `json:"refunded"`
	Count     int         `json:"count"`
	CashIn    int64       `json:"cash_in"`
	CashOut   int64       `json:"cash_out"`
	Moves     []Move      `json:"moves"`
	Expected  int64       `json:"expected"`
}
type MethodSum struct {
	Method string `json:"method"`
	Amount int64  `json:"amount"`
}

// Move is cash that goes in or out for another reason than a sale.
type Move struct {
	ID      int64  `json:"id"`
	ShiftID string `json:"shift_id"`
	Kind    string `json:"kind"` // in or out
	Amount  int64  `json:"amount"`
	Reason  string `json:"reason"`
	At      string `json:"at"`
}
type View struct {
	Shift
	Summary
}
type OpenInput struct {
	OpeningCash kernel.Num `json:"opening_cash,omitempty"`
}
type MoveInput struct {
	Kind   string     `json:"kind"`
	Amount kernel.Num `json:"amount"`
	Reason string     `json:"reason"`
}
type CloseInput struct {
	CountedCash kernel.Num `json:"counted_cash"`
	Note        string     `json:"note,omitempty"`
}
type Me struct {
	User  *config.Person `json:"user"`
	Shift *View          `json:"shift"`
}

type Service struct {
	DB      *database.DB
	Numbers numbering.Numbering
	Config  *config.Live
}

const columns = "id,number,user_id,user_name,opened_at,opening_cash,closed_at,counted_cash,expected_cash,note"

// Current is the open shift of the person who is asking, or nil.
func (s *Service) Current(ctx context.Context) (*Shift, error) {
	p := access.Asker(ctx)
	if p == nil {
		return nil, nil
	}
	return database.One[Shift](ctx, s.DB, "SELECT "+columns+" FROM shifts WHERE user_id=? AND closed_at IS NULL", p.ID)
}

// Shift is asked by sales for every receipt.
func (s *Service) Shift(ctx context.Context) (*string, error) {
	shift, err := s.Current(ctx)
	if shift == nil {
		return nil, err
	}
	return &shift.ID, nil
}

func (s *Service) summary(ctx context.Context, shift *Shift) (out Summary, err error) {
	rows, err := database.All[struct {
		Kind   string `json:"kind"`
		Method string `json:"method"`
		Amount int64  `json:"amount"`
		Count  int    `json:"count"`
	}](ctx, s.DB, "SELECT kind, method, sum(amount) AS amount, count(*) AS count FROM receipts WHERE shift_id=? AND cancelled=0 GROUP BY kind, method", shift.ID)
	if err != nil {
		return out, err
	}
	if out.Moves, err = database.All[Move](ctx, s.DB, "SELECT id,shift_id,kind,amount,reason,at FROM shift_moves WHERE shift_id=? ORDER BY id", shift.ID); err != nil {
		return out, err
	}
	methods, sums := s.Config.Get().PaymentMethods, map[string]int64{}
	cash := methods[0]
	for _, r := range rows {
		out.Count += r.Count
		if r.Kind == domain.Collect {
			out.Collected += r.Amount
			sums[r.Method] += r.Amount
			if r.Method == cash {
				out.CashIn += r.Amount
			}
		} else {
			out.Refunded += r.Amount
			sums[r.Method] -= r.Amount
			if r.Method == cash {
				out.CashOut += r.Amount
			}
		}
	}
	out.Methods, out.Expected = []MethodSum{}, shift.OpeningCash+out.CashIn-out.CashOut
	for _, m := range methods {
		if sums[m] != 0 {
			out.Methods = append(out.Methods, MethodSum{m, sums[m]})
		}
	}
	for _, m := range out.Moves {
		if m.Kind == "in" {
			out.Expected += m.Amount
		} else {
			out.Expected -= m.Amount
		}
	}
	return out, nil
}

func (s *Service) view(ctx context.Context, shift *Shift) (*View, error) {
	if shift == nil {
		return nil, nil
	}
	out := &View{Shift: *shift}
	var err error
	if shift.ClosedAt == nil {
		out.Summary, err = s.summary(ctx, shift)
		return out, err
	}
	raw, err := database.One[string](ctx, s.DB, "SELECT summary FROM shifts WHERE id=?", shift.ID)
	if err == nil {
		err = json.Unmarshal([]byte(*raw), &out.Summary)
	}
	return out, err
}

func (s *Service) CurrentView(ctx context.Context) (*View, error) {
	shift, err := s.Current(ctx)
	if err != nil {
		return nil, err
	}
	return s.view(ctx, shift)
}

func (s *Service) List(ctx context.Context) ([]View, error) {
	rows, err := database.All[Shift](ctx, s.DB, "SELECT "+columns+" FROM shifts ORDER BY opened_at DESC LIMIT 200")
	out := []View{}
	for _, r := range rows {
		v, err := s.view(ctx, &r)
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	return out, err
}

func (s *Service) byID(ctx context.Context, id string) (*View, error) {
	shift, err := database.One[Shift](ctx, s.DB, "SELECT "+columns+" FROM shifts WHERE id=?", id)
	if err != nil {
		return nil, err
	}
	if shift == nil {
		return nil, kernel.NotFound("")
	}
	return s.view(ctx, shift)
}

func amount(n kernel.Num, label string) (int64, error) {
	v, err := n.Money(label)
	if err == nil && v > 1e12 {
		err = kernel.Invalid("%s không hợp lệ.", label)
	}
	return v, err
}

func (s *Service) Open(ctx context.Context, in OpenInput) (id string, err error) {
	err = s.DB.Tx(ctx, func(ctx context.Context) error {
		if open, err := s.Current(ctx); err != nil || open != nil {
			if err == nil {
				err = kernel.Invalid("Bạn đang có ca mở.")
			}
			return err
		}
		cash, err := amount(in.OpeningCash, "Tiền đầu ca")
		if err != nil {
			return err
		}
		number, err := s.Numbers.Next(ctx, numbering.Series{Key: "shift", Table: "shifts", Column: "number", Width: 6})
		if err != nil {
			return err
		}
		p := access.Asker(ctx)
		id = kernel.NewID()
		_, err = s.DB.Exec(ctx, "INSERT INTO shifts(id,number,user_id,user_name,opened_at,opening_cash) VALUES (?,?,?,?,?,?)", id, number, p.ID, p.Name, kernel.Now(), cash)
		return err
	})
	return id, err
}

// with runs do on the open shift of the person who is asking.
func (s *Service) with(ctx context.Context, do func(ctx context.Context, shift *Shift) error) (id string, err error) {
	err = s.DB.Tx(ctx, func(ctx context.Context) error {
		shift, err := s.Current(ctx)
		if err != nil {
			return err
		}
		if shift == nil {
			return kernel.Invalid("Chưa mở ca.")
		}
		id = shift.ID
		return do(ctx, shift)
	})
	return id, err
}

func (s *Service) Move(ctx context.Context, in MoveInput) (string, error) {
	return s.with(ctx, func(ctx context.Context, shift *Shift) error {
		sum, err := amount(in.Amount, "Số tiền")
		if err != nil {
			return err
		}
		reason, kind := kernel.Clip(in.Reason, 200), "out"
		if sum == 0 || reason == "" {
			return kernel.Invalid("Nhập số tiền và lý do.")
		}
		if in.Kind == "in" {
			kind = "in"
		}
		_, err = s.DB.Exec(ctx, "INSERT INTO shift_moves(shift_id,kind,amount,reason,at) VALUES (?,?,?,?,?)", shift.ID, kind, sum, reason, kernel.Now())
		return err
	})
}

func (s *Service) Close(ctx context.Context, in CloseInput) (string, error) {
	return s.with(ctx, func(ctx context.Context, shift *Shift) error {
		counted, err := amount(in.CountedCash, "Tiền đếm được")
		if err != nil {
			return err
		}
		sum, err := s.summary(ctx, shift)
		if err != nil {
			return err
		}
		raw, err := json.Marshal(sum)
		if err != nil {
			return err
		}
		_, err = s.DB.Exec(ctx, "UPDATE shifts SET closed_at=?, counted_cash=?, expected_cash=?, summary=?, note=? WHERE id=?", kernel.Now(), counted, sum.Expected, string(raw), kernel.Clip(in.Note, 500), shift.ID)
		return err
	})
}

func Routes(r *router.Router, s *Service) {
	r.Handle("GET /api/me", func(ctx context.Context, _ *router.Request) (router.Response, error) {
		shift, err := s.CurrentView(ctx)
		return router.OK(Me{access.Asker(ctx), shift}, err)
	})
	r.Handle("GET /api/shift", func(ctx context.Context, _ *router.Request) (router.Response, error) {
		return router.OK(s.CurrentView(ctx))
	})
	r.Handle("GET /api/shifts", func(ctx context.Context, _ *router.Request) (router.Response, error) { return router.OK(s.List(ctx)) })
	ok := func(h router.Handler) router.Handler { // a shift is not a thing people make, so the answer is not "created"
		return func(ctx context.Context, q *router.Request) (router.Response, error) {
			res, err := h(ctx, q)
			res.Status = 200
			return res, err
		}
	}
	r.Handle("POST /api/shift/open", ok(router.Create(s.Open, s.byID)))
	r.Handle("POST /api/shift/move", ok(router.Create(s.Move, s.byID)))
	r.Handle("POST /api/shift/close", ok(router.Create(s.Close, s.byID)))
}

// TakesMoney reports whether a request brings money in or out, so that a shop can insist on an open shift.
func TakesMoney(method, path string, body []byte) bool {
	if method != "POST" && method != "PUT" {
		return false
	}
	if _, cod := router.Match("/api/shipments/{id}/cod", path); cod || path == "/api/receipts" {
		return true
	}
	var sent struct {
		Pay    json.RawMessage `json:"pay"`
		Refund json.RawMessage `json:"refund"`
	}
	json.Unmarshal(body, &sent)
	if len(sent.Refund) > 0 && !slices.Contains([]string{"null", "false"}, string(sent.Refund)) {
		return true
	}
	if len(sent.Pay) > 0 && sent.Pay[0] == '{' {
		sent.Pay = slices.Concat([]byte("["), sent.Pay, []byte("]"))
	}
	var pays []struct {
		Amount kernel.Num `json:"amount"`
	}
	json.Unmarshal(sent.Pay, &pays)
	return slices.ContainsFunc(pays, func(p struct {
		Amount kernel.Num `json:"amount"`
	}) bool {
		return p.Amount.Float() > 0
	})
}

var Types = []any{View{}, Me{}, OpenInput{}, MoveInput{}, CloseInput{}}
