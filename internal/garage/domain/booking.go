package domain

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"flintsoftware.vn/flint-gara/internal/kernel"
)

// BookingStatus is how far a booking has come.
type BookingStatus string

const (
	Waiting   BookingStatus = "waiting" // the customer chose a time, nobody at the garage has answered yet
	Confirmed BookingStatus = "confirmed"
	Arrived   BookingStatus = "arrived" // it became a job
	Missed    BookingStatus = "missed"
	Dropped   BookingStatus = "cancelled"
)

var BookingStatuses = []BookingStatus{Waiting, Confirmed, Arrived, Missed, Dropped}

// Expected reports whether the garage keeps the time free.
func (s BookingStatus) Expected() bool { return s == Waiting || s == Confirmed }

// Booking is a time that a customer has asked for. The vehicle need not be known yet.
type Booking struct {
	ID        string        `json:"id"`
	Code      string        `json:"code"` // the secret in the customer's own link
	Status    BookingStatus `json:"status"`
	Source    string        `json:"source"` // link or staff
	Name      string        `json:"name"`
	Phone     string        `json:"phone"`
	Plate     string        `json:"plate"`
	PlateKey  string        `json:"plate_key"`
	Type      string        `json:"type"`
	Make      string        `json:"make"`
	Model     string        `json:"model"`
	Work      string        `json:"work"` // kinds of work, one on each line
	Complaint string        `json:"complaint"`
	StartsAt  string        `json:"starts_at"`
	Hours     float64       `json:"hours"`
	Note      string        `json:"note"` // for the garage only
	Reason    string        `json:"reason"`
	JobID     *string       `json:"job_id"`
	CreatedAt string        `json:"created_at"`
}

// Kinds are the kinds of work that were asked for.
func (b *Booking) Kinds() []string {
	return slices.DeleteFunc(strings.Split(b.Work, "\n"), func(k string) bool { return k == "" })
}

// Overdue reports that the vehicle should have been here half an hour ago.
func (b *Booking) Overdue(now time.Time) bool {
	return b.Status.Expected() && b.StartsAt < kernel.Stamp(now.Add(-30*time.Minute))
}

// Confirm also takes back a booking that was cancelled or missed.
func (b *Booking) Confirm() error {
	if b.Status == Arrived {
		return kernel.Invalid("Xe đã tới, lịch này đã thành phiếu sửa.")
	}
	b.Status, b.Reason = Confirmed, ""
	return nil
}

// Close ends a booking without a job.
func (b *Booking) Close(as BookingStatus, reason string) error {
	if !b.Status.Expected() {
		return kernel.Invalid("Lịch hẹn này đã đóng.")
	}
	b.Status, b.Reason = as, reason
	return nil
}

// Arrive ties the booking to the job it became.
func (b *Booking) Arrive(jobID string) error {
	if !b.Status.Expected() {
		return kernel.Invalid("Lịch hẹn này đã đóng.")
	}
	b.Status, b.JobID = Arrived, &jobID
	return nil
}

var phoneNumber = regexp.MustCompile(`^0\d{8,10}$`)

// FormatPhone writes +84 901 234 567 as 0901234567. ok is false for what cannot be a Vietnamese number.
func FormatPhone(typed string) (phone string, ok bool) {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, typed)
	if rest, abroad := strings.CutPrefix(digits, "84"); abroad && len(digits) > 10 {
		digits = "0" + strings.TrimPrefix(rest, "0")
	}
	return digits, phoneNumber.MatchString(digits)
}

// BookingHours guesses how long the work takes: for each kind the middle of what the garage's own services of that kind
// need, in half hours. Work that nobody can name yet takes one hour.
func BookingHours(services []Service, vehicleType string, kinds []string) float64 {
	total := 0.0
	for _, kind := range kinds {
		hours := []float64{}
		for _, s := range services {
			if s.Active && s.Category == kind && s.Hours > 0 && (s.VehicleType == "" || s.VehicleType == vehicleType) {
				hours = append(hours, s.Hours)
			}
		}
		if len(hours) > 0 {
			slices.Sort(hours)
			total += hours[len(hours)/2]
		}
	}
	return max(1, math.Ceil(total*2)/2)
}

// FreeHours tells for each hour of a day whether a vehicle that needs length hours can begin in it. busy counts the
// vehicles in each hour, room is how many the garage takes at the same time. Work that passes closing time goes on the
// next morning, so only the hours of this day have to be free.
func FreeHours(busy []int, room int, length float64) []bool {
	out := make([]bool, len(busy))
	for i := range busy {
		until := min(len(busy), i+max(1, int(math.Ceil(length))))
		out[i] = !slices.ContainsFunc(busy[i:until], func(n int) bool { return n >= room })
	}
	return out
}

// DayLoad says in one word how full a day is.
type DayLoad string

var DayLoads = []DayLoad{"quiet", "normal", "busy", "full"}

// LoadOf compares the vehicles in each hour with the room there is.
func LoadOf(busy []int, room int) DayLoad {
	used := 0
	for _, n := range busy {
		used += min(n, room)
	}
	switch share := float64(used) / float64(max(1, room*len(busy))); {
	case share < .2:
		return "quiet"
	case share < .5:
		return "normal"
	case share < .85:
		return "busy"
	}
	return "full"
}

// Calmest is the first of the two hours in a row with the fewest vehicles.
func Calmest(busy []int) int {
	best := 0
	for i := range len(busy) - 1 {
		if cmp.Less(busy[i]+busy[i+1], busy[best]+busy[best+1]) {
			best = i
		}
	}
	return best
}
