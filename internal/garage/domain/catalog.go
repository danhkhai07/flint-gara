package domain

import (
	"fmt"
	"strings"

	"flintsoftware.vn/flint-gara/internal/kernel"
)

// Service is a piece of labour with its price (công thợ).
type Service struct {
	ID             string  `json:"id"`
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	Category       string  `json:"category"`
	VehicleType    string  `json:"vehicle_type"` // empty for all
	Price          int64   `json:"price"`
	Hours          float64 `json:"hours"`
	WarrantyMonths int     `json:"warranty_months"`
	Note           string  `json:"note"`
	Active         bool    `json:"active"`
}

// Kit is parts and labour that belong together, such as the service at 5.000 km (gói dịch vụ).
type Kit struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	VehicleType string `json:"vehicle_type"`
	Make        string `json:"make"`
	Model       string `json:"model"`
	NextKM      int64  `json:"next_km"`
	NextMonths  int    `json:"next_months"`
	Note        string `json:"note"`
	Active      bool   `json:"active"`
}

// KitPart is one line of a kit: a part or a piece of labour.
type KitPart struct {
	ItemID, ServiceID *string
	Qty               float64
}

// Terms is the warranty that comes with a part.
type Terms struct {
	ItemID         string `json:"item_id"`
	WarrantyMonths int    `json:"warranty_months"`
	WarrantyKM     int64  `json:"warranty_km"`
}

// Fitment is a vehicle that a part is made for. Without a model it is every model of the make.
type Fitment struct {
	Make     string `json:"make"`
	Model    string `json:"model"`
	YearFrom *int   `json:"year_from"`
	YearTo   *int   `json:"year_to"`
}

func (f Fitment) String() string {
	from, to := 0, 0
	if f.YearFrom != nil {
		from = *f.YearFrom
	}
	if f.YearTo != nil {
		to = *f.YearTo
	}
	years := ""
	switch {
	case from != 0 && from == to:
		years = fmt.Sprint(from)
	case from != 0 && to != 0:
		years = fmt.Sprintf("%d–%d", from, to)
	case from != 0:
		years = fmt.Sprintf("từ %d", from)
	case to != 0:
		years = fmt.Sprintf("đến %d", to)
	}
	return strings.Join(strings.Fields(f.Make+" "+f.Model+" "+years), " ")
}

func (f Fitment) covers(make, model string, year int) bool {
	same := func(a, b string) bool { return kernel.Fold(strings.TrimSpace(a)) == kernel.Fold(strings.TrimSpace(b)) }
	return same(f.Make, make) && (f.Model == "" || same(f.Model, model)) &&
		(year == 0 || (f.YearFrom == nil || year >= *f.YearFrom) && (f.YearTo == nil || year <= *f.YearTo))
}

// Fit tells whether a part goes on a vehicle: it is listed for it, it goes on every vehicle, or it is listed for others.
type Fit string

const (
	FitsThis  Fit = "yes"
	FitsAny   Fit = "any"
	FitsOther Fit = "no"
)

var Fits = []Fit{FitsThis, FitsAny, FitsOther, ""} // empty when no vehicle was named

func FitOf(list []Fitment, make, model string, year int) Fit {
	if len(list) == 0 {
		return FitsAny
	}
	if make != "" {
		for _, f := range list {
			if f.covers(make, model, year) {
				return FitsThis
			}
		}
	}
	return FitsOther
}
