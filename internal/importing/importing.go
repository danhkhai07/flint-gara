// Package importing loads lists of goods and customers that people already have in Excel. A trial run does all the work
// and takes it back.
package importing

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	stock "flintsoftware.vn/flint-gara/internal/inventory/app"
	goods "flintsoftware.vn/flint-gara/internal/inventory/domain"
	"flintsoftware.vn/flint-gara/internal/kernel"
	"flintsoftware.vn/flint-gara/internal/platform/config"
	"flintsoftware.vn/flint-gara/internal/platform/router"
	sales "flintsoftware.vn/flint-gara/internal/sales/app"
)

const maxRows, maxCount = 5000, 500

type Input struct {
	Rows        []Row  `json:"rows"`
	WarehouseID string `json:"warehouse_id,omitempty"` // where the opening stock lies
	Dry         bool   `json:"dry,omitempty"`
	SkipErrors  bool   `json:"skip_errors,omitempty"`
}

// Row is one line of the sheet: field to cell.
type Row map[string]any

type Result struct {
	Created   int        `json:"created"`
	Updated   int        `json:"updated"`
	Stocked   int        `json:"stocked"`
	KeptStock int        `json:"kept_stock"` // goods that already moved, whose stock was left alone
	Errors    []RowError `json:"errors"`
	Warehouse string     `json:"warehouse,omitempty"`
}
type RowError struct {
	Row     int    `json:"row"`
	Message string `json:"message"`
}

type Service struct {
	Stock  *stock.Service
	Sales  *sales.Service
	Config *config.Live
	// Extra reads cells that another module knows about. It checks them before anything of the row is written, and
	// returns what to do once the customer is there.
	Extra func(ctx context.Context, cell func(key string) string) (func(ctx context.Context, customerID string) error, error)
	// ItemExtra does the same for goods, which lie in the warehouse that was chosen.
	ItemExtra func(ctx context.Context, row Row) (func(ctx context.Context, itemID, warehouseID string) error, error)
	// Owners replaces the list of customers in a product without sales.
	Owners func(ctx context.Context, row Row, seen map[string]bool) (created bool, err error)
}

// Text is a cell as words.
func (r Row) Text(key string) string {
	switch v := r[key].(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(v)
	case float64:
		return kernel.FormatNumber(v)
	default:
		return strings.TrimSpace(fmt.Sprint(v))
	}
}

var grouped = regexp.MustCompile(`^-?[1-9]\d{0,2}(?:(?:\.\d{3})+|(?:,\d{3})+)$`)
var noise = regexp.MustCompile(`[\s₫đĐ]`)

// ReadNumber understands 1.250.000, 1,250,000, "12,5", "12.500 đ" and plain numbers. "0,125" and "1.250,500" are
// fractions. An empty cell is not a number: ok is false.
func ReadNumber(v any) (n float64, ok bool) {
	if f, isNumber := v.(float64); isNumber {
		return f, true
	}
	s, _ := v.(string)
	if s = noise.ReplaceAllString(s, ""); s == "" {
		return 0, false
	}
	switch {
	case grouped.MatchString(s):
		s = strings.NewReplacer(".", "", ",", "").Replace(s)
	case strings.LastIndex(s, ",") > strings.LastIndex(s, "."):
		s = strings.Replace(strings.ReplaceAll(s, ".", ""), ",", ".", 1)
	default:
		s = strings.ReplaceAll(s, ",", "")
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsInf(n, 0) {
		return math.NaN(), true
	}
	return n, true
}

// Number fills a field from a cell and leaves it alone when the cell is empty.
func (r Row) Number(key, label string, into *kernel.Num) error {
	n, ok := ReadNumber(r[key])
	if !ok {
		return nil
	}
	if math.IsNaN(n) || n < 0 {
		return kernel.Invalid("%s \"%s\" không phải là số.", label, r.Text(key))
	}
	*into = kernel.N(n)
	return nil
}

// Fill takes over the cells that are not empty.
func (r Row) Fill(fields map[string]*string) {
	for key, into := range fields {
		if v := r.Text(key); v != "" {
			*into = v
		}
	}
}

func plain(s string) string  { return strings.ToLower(s) }
func digits(s string) string { return strings.Join(strings.Fields(s), "") }

// ErrTwice refuses a row about something that an earlier row was about.
var ErrTwice = kernel.Invalid("Trùng với một dòng ở trên.")

// run reads every row and keeps going after a refusal, so that people see all their mistakes at once.
func (s *Service) run(ctx context.Context, in Input, read func(row Row) (created bool, err error), finish func(out *Result) error) (*Result, error) {
	out := &Result{Errors: []RowError{}}
	if len(in.Rows) == 0 {
		return nil, kernel.Invalid("Không có dòng nào để nhập.")
	}
	if len(in.Rows) > maxRows {
		return nil, kernel.Invalid("Mỗi lần nhập tối đa %s dòng.", kernel.FormatVN(maxRows))
	}
	for i, row := range in.Rows {
		created, err := read(row)
		if e := kernel.AsError(err); e != nil {
			out.Errors = append(out.Errors, RowError{i, e.Message})
			continue
		}
		if err != nil {
			return nil, err
		}
		if created {
			out.Created++
		} else {
			out.Updated++
		}
	}
	if err := finish(out); err != nil || in.Dry {
		return out, err
	}
	if len(out.Errors) > 0 && !in.SkipErrors {
		return nil, kernel.Invalid("Còn %d dòng lỗi.", len(out.Errors))
	}
	if out.Created+out.Updated == 0 {
		return nil, kernel.Invalid("Không có dòng nào nhập được.")
	}
	return out, nil
}

func (s *Service) Items(ctx context.Context, in Input) (out *Result, err error) {
	err = s.Stock.Tx(ctx, func(ctx context.Context) error {
		cfg := s.Config.Get()
		known, err := s.Stock.Items(ctx, "")
		if err != nil {
			return err
		}
		moved, err := s.Stock.ItemsThatMoved(ctx)
		if err != nil {
			return err
		}
		warehouses, err := s.Stock.Warehouses(ctx)
		if err != nil {
			return err
		}
		warehouses = slices.DeleteFunc(warehouses, func(w stock.WarehouseView) bool { return !w.Active })
		warehouse := slices.IndexFunc(warehouses, func(w stock.WarehouseView) bool { return w.ID == in.WarehouseID })
		if warehouse = max(0, warehouse); warehouse >= len(warehouses) {
			return kernel.Invalid("Chọn kho.")
		}
		byCode, byBarcode, byName, seen, count := map[string]*stock.ItemView{}, map[string]*stock.ItemView{}, map[string]*stock.ItemView{}, map[string]bool{}, []stock.LineInput{}
		remember := func(i *stock.ItemView) {
			byCode[plain(i.Code)] = i
			if i.Barcode != "" && byBarcode[i.Barcode] == nil {
				byBarcode[i.Barcode] = i
			}
			if byName[plain(i.Name)] == nil {
				byName[plain(i.Name)] = i
			}
		}
		for i := range known {
			remember(&known[i])
		}
		kept := 0
		out, err = s.run(ctx, in, func(row Row) (bool, error) {
			code, barcode, name := row.Text("code"), row.Text("barcode"), row.Text("name")
			old := byName[plain(name)]
			if code != "" {
				old = byCode[plain(code)]
			} else if barcode != "" {
				old = byBarcode[barcode]
			}
			if old != nil && seen[old.ID] {
				return false, ErrTwice
			}
			item, id := stock.ItemInput{Unit: cfg.Units[0], Fields: map[string]any{}}, ""
			if old != nil {
				id = old.ID
				item = stock.ItemInput{Code: old.Code, Name: old.Name, Unit: old.Unit, Barcode: old.Barcode, Price: kernel.N(float64(old.Price)), Cost: kernel.N(float64(old.Cost)), MinStock: kernel.N(old.MinStock), Fields: map[string]any{}, Note: old.Note, Active: &old.Active}
				if old.Category != nil {
					item.Category = *old.Category
				}
				for k, v := range old.Fields {
					item.Fields[k] = v
				}
			}
			row.Fill(map[string]*string{"code": &item.Code, "name": &item.Name, "unit": &item.Unit, "category": &item.Category, "barcode": &item.Barcode, "note": &item.Note})
			var cost, qty kernel.Num
			for _, f := range []struct {
				key, label string
				into       *kernel.Num
			}{{"price", "Giá bán", &item.Price}, {"cost", "Giá vốn", &cost}, {"min_stock", "Định mức tồn", &item.MinStock}, {"qty", "Tồn đầu", &qty}} {
				if err := row.Number(f.key, f.label, f.into); err != nil {
					return false, err
				}
			}
			if qty.Filled() {
				if _, err := qty.QuantityOrZero("Tồn đầu", cfg.QuantityDecimals); err != nil {
					return false, err
				}
			}
			if cost.Filled() {
				item.Cost = cost
			}
			for _, f := range cfg.ItemFields {
				if v := row.Text(f.ID); v != "" {
					item.Fields[f.ID] = v
				}
			}
			extra := func(context.Context, string, string) error { return nil }
			if s.ItemExtra != nil {
				var err error
				if extra, err = s.ItemExtra(ctx, row); err != nil {
					return false, err
				}
			}
			id, err := s.Stock.SaveItem(ctx, id, item)
			if err != nil {
				return false, err
			}
			if err := extra(ctx, id, warehouses[warehouse].ID); err != nil {
				return false, err
			}
			seen[id] = true
			fresh := !slices.Contains(moved, id)
			if old != nil && fresh && cost.Filled() { // nothing has moved yet, so this is still the first cost
				value, err := cost.Money("Giá vốn")
				if err != nil {
					return false, err
				}
				if err := s.Stock.SetCost(ctx, id, value); err != nil {
					return false, err
				}
			}
			if old == nil {
				remember(&stock.ItemView{ID: id, Code: item.Code, Name: item.Name, Barcode: item.Barcode})
			}
			if qty.Float() > 0 {
				if fresh {
					count = append(count, stock.LineInput{ItemID: id, ActualQty: qty})
				} else {
					kept++
				}
			}
			return old == nil, nil
		}, func(out *Result) error {
			out.Stocked, out.KeptStock, out.Warehouse = len(count), kept, warehouses[warehouse].Name
			for lines := range slices.Chunk(count, maxCount) {
				if _, err := s.Stock.SaveDocument(ctx, "", stock.DocumentInput{Type: goods.Count, WarehouseID: warehouses[warehouse].ID, Note: "Tồn đầu khi nhập danh sách " + cfg.Labels.ItemShort, Lines: lines, Complete: true}); err != nil {
					return err
				}
			}
			return nil
		})
		return err
	})
	return out, err
}

func (s *Service) Customers(ctx context.Context, in Input) (out *Result, err error) {
	err = s.Stock.Tx(ctx, func(ctx context.Context) error {
		if s.Owners != nil {
			seen := map[string]bool{}
			out, err = s.run(ctx, in, func(row Row) (bool, error) { return s.Owners(ctx, row, seen) }, func(*Result) error { return nil })
			return err
		}
		cfg := s.Config.Get()
		known, err := s.Sales.Customers(ctx)
		if err != nil {
			return err
		}
		byCode, byPhone, seen := map[string]int{}, map[string]int{}, map[string]bool{}
		remember := func(i int) {
			byCode[plain(known[i].Code)] = i
			if phone := digits(known[i].Phone); phone != "" {
				if _, ok := byPhone[phone]; !ok {
					byPhone[phone] = i
				}
			}
		}
		for i := range known {
			remember(i)
		}
		out, err = s.run(ctx, in, func(row Row) (bool, error) {
			i, found := byPhone[digits(row.Text("phone"))]
			if code := row.Text("code"); code != "" {
				i, found = byCode[plain(code)]
			}
			c, id := sales.CustomerInput{GroupID: cfg.CustomerGroups[0].ID}, ""
			if found {
				old := known[i]
				if id = old.ID; seen[id] {
					return false, ErrTwice
				}
				c = sales.InputOf(old)
			}
			if group := row.Text("group"); group != "" {
				g := slices.IndexFunc(cfg.CustomerGroups, func(g config.Group) bool { return plain(g.ID) == plain(group) || plain(g.Label) == plain(group) })
				if g < 0 {
					return false, kernel.Invalid("Chưa có nhóm khách \"%s\".", group)
				}
				c.GroupID = cfg.CustomerGroups[g].ID
			}
			row.Fill(map[string]*string{"code": &c.Code, "name": &c.Name, "contact": &c.Contact, "phone": &c.Phone, "email": &c.Email, "address": &c.Address, "tax_code": &c.TaxCode, "note": &c.Note})
			c.Name = cmp.Or(c.Name, c.Phone)
			for _, f := range []struct {
				key, label string
				into       *kernel.Num
			}{{"opening_receivable", "Nợ đầu kỳ", &c.OpeningReceivable}, {"credit_limit", "Hạn mức nợ", &c.CreditLimit}, {"term_days", "Số ngày được nợ", &c.TermDays}} {
				if err := row.Number(f.key, f.label, f.into); err != nil {
					return false, err
				}
			}
			extra := func(context.Context, string) error { return nil }
			if s.Extra != nil {
				var err error
				if extra, err = s.Extra(ctx, row.Text); err != nil {
					return false, err
				}
			}
			id, err := s.Sales.SaveCustomer(ctx, id, c)
			if err != nil {
				return false, err
			}
			if err := extra(ctx, id); err != nil {
				return false, err
			}
			seen[id] = true
			if !found {
				saved, err := s.Sales.Customer(ctx, id)
				if err != nil {
					return false, err
				}
				known = append(known, *saved)
				remember(len(known) - 1)
			}
			return !found, nil
		}, func(*Result) error { return nil })
		return err
	})
	return out, err
}

func Routes(r *router.Router, s *Service) {
	for kind, load := range map[string]func(context.Context, Input) (*Result, error){"items": s.Items, "customers": s.Customers} {
		r.Handle("POST /api/import/"+kind, func(ctx context.Context, q *router.Request) (router.Response, error) {
			var in Input
			if err := q.Decode(&in); err != nil {
				return router.Response{}, err
			}
			out, err := load(ctx, in)
			return router.Response{Status: 200, Body: out, Undo: in.Dry}, err
		})
	}
}

var Types = []any{Input{}, Result{}}
