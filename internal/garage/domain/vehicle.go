// Package domain holds the rules of a garage: vehicles, repair jobs, parts held for them, and the repair plan.
// It is plain Go without a database or a web server, so each rule can be read and tested by itself.
package domain

import (
	"cmp"
	"regexp"
	"strconv"
	"strings"
	"time"

	"flintsoftware.vn/flint-gara/internal/kernel"
)

type Customer struct {
	ID                string `json:"id"`
	Code              string `json:"code"`
	Name              string `json:"name"`
	Phone             string `json:"phone"`
	Address           string `json:"address"`
	TaxCode           string `json:"tax_code"`
	Note              string `json:"note"`
	OpeningReceivable int64  `json:"opening_receivable"`
	Active            bool   `json:"active"`
	CreatedAt         string `json:"created_at"`
}

type Vehicle struct {
	ID         string  `json:"id"`
	Plate      string  `json:"plate"`
	PlateKey   string  `json:"plate_key"`
	PlateColor string  `json:"plate_color"`
	Type       string  `json:"type"`
	Make       string  `json:"make"`
	Model      string  `json:"model"`
	Year       *int    `json:"year"`
	Color      string  `json:"color"`
	VIN        string  `json:"vin"`
	EngineNo   string  `json:"engine_no"`
	CustomerID string  `json:"customer_id"`
	Note       string  `json:"note"`
	NextDate   string  `json:"next_date"` // the next service, by day or by km, whichever comes first
	NextKM     int64   `json:"next_km"`
	RemindOn   string  `json:"remind_after"`
	RemindNote string  `json:"remind_note"`
	RemindedAt *string `json:"reminded_at"`
	CreatedAt  string  `json:"created_at"`
}

var PlateColors = []string{"white", "yellow", "blue", "red"}

var (
	notPlate  = regexp.MustCompile(`[^A-ZĐ0-9]`)
	bikePlate = regexp.MustCompile(`^(\d{2}[A-ZĐ][A-Z0-9])(\d{4,5})$`)
	carPlate  = regexp.MustCompile(`^(\d{2}[A-ZĐ]{1,2})(\d{4,5})$`)
	notKey    = regexp.MustCompile(`[^A-Z0-9]`)
)

// FormatPlate writes 51f99988 as 51F-999.88 and 59x328461 as 59X3-284.61. Anything that is not a usual Vietnamese
// plate stays as typed.
func FormatPlate(typed, vehicleType string) string {
	typed = strings.ToUpper(strings.TrimSpace(typed))
	key := notPlate.ReplaceAllString(typed, "")
	m := carPlate.FindStringSubmatch(key)
	if vehicleType == "bike" && bikePlate.MatchString(key) {
		m = bikePlate.FindStringSubmatch(key)
	}
	if m == nil {
		return typed
	}
	number := m[2]
	if len(number) == 5 {
		number = number[:3] + "." + number[3:]
	}
	return m[1] + "-" + number
}

// PlateKey is a plate without dots and dashes. Two plates with the same key are the same vehicle.
func PlateKey(plate string) string {
	return notKey.ReplaceAllString(strings.ReplaceAll(strings.ToUpper(plate), "Đ", "D"), "")
}

// VehicleName is what people call a vehicle: "Toyota Vios 2019", or its type when nothing is known.
func VehicleName(make, model string, year *int, typeLabel string) string {
	parts := []string{}
	for _, p := range []string{make, model} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	if year != nil && *year != 0 {
		parts = append(parts, strconv.Itoa(*year))
	}
	return cmp.Or(strings.Join(parts, " "), typeLabel)
}

// Visit is one time that a vehicle came in.
type Visit struct {
	VehicleID  string    `json:"vehicle_id"`
	JobID      string    `json:"job_id"`
	KM         int64     `json:"km"`
	ReceivedAt string    `json:"received_at"`
	Status     JobStatus `json:"status"`
}

// Outlook is when a vehicle should come back.
type Outlook struct {
	KM      int64   `json:"km"`
	KMAt    *string `json:"km_at"`
	KMNow   int64   `json:"km_now"`
	KMDay   int64   `json:"km_day"`
	Learned bool    `json:"learned"` // from this vehicle itself, not from the usual distance
	Due     string  `json:"due"`
	DueBy   string  `json:"due_by"` // km or date
	DueIn   *int    `json:"due_in"`
}

const kmPerDay = 30 // until a vehicle has two visits to learn from

// Outlook learns from the odometer at each visit how far the vehicle runs in a day, which tells when the km of the next
// service will be reached. Visits come oldest first.
func (v Vehicle) Outlook(visits []Visit, clock kernel.Clock, today string) Outlook {
	seen := []Visit{}
	for _, x := range visits {
		if x.KM > 0 {
			seen = append(seen, x)
		}
	}
	out, rate, byKM := Outlook{}, float64(kmPerDay), ""
	if len(seen) > 0 {
		first, last := seen[0], seen[len(seen)-1]
		lastDay := clock.Day(last.ReceivedAt)
		span := kernel.DaysBetween(clock.Day(first.ReceivedAt), lastDay)
		out.Learned = span >= 14
		if out.Learned && last.KM > first.KM {
			rate = float64(last.KM-first.KM) / float64(span)
		}
		if v.NextKM != 0 {
			byKM = kernel.AddDays(lastDay, int(kernel.Round(min(3650, float64(max(0, v.NextKM-last.KM))/rate))))
		}
		out.KM, out.KMAt = last.KM, &last.ReceivedAt
		out.KMNow = kernel.Round(float64(last.KM) + rate*float64(kernel.DaysBetween(lastDay, today)))
	}
	out.KMDay = kernel.Round(rate)
	switch {
	case v.NextDate != "" && (byKM == "" || v.NextDate <= byKM):
		out.Due, out.DueBy = v.NextDate, "date"
	case byKM != "":
		out.Due, out.DueBy = byKM, "km"
	default:
		return out
	}
	in := kernel.DaysBetween(today, out.Due)
	out.DueIn = &in
	return out
}

// MonthsLater goes n months on. The last day of a long month becomes the last day of a short one.
func MonthsLater(day string, n int) string {
	t, err := time.Parse("2006-01-02", day)
	if err != nil {
		return ""
	}
	first := time.Date(t.Year(), t.Month()+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
	return first.AddDate(0, 0, min(t.Day(), first.AddDate(0, 1, -1).Day())-1).Format("2006-01-02")
}
