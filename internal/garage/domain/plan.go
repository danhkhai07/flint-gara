package domain

import (
	"cmp"
	"math"
	"slices"
	"time"

	"flintsoftware.vn/flint-gara/internal/kernel"
)

// PlanJob is a job as the repair plan sees it.
type PlanJob struct {
	Job   Job
	Hours float64 // of labour
}

// Block is a stretch of working time on one day. Start and End are hours of the day.
type Block struct {
	JobID string
	Start float64
	End   float64
	More  bool // it began on an earlier day
	Guess bool // nobody chose an hour and the work has not started
}

// Hours is when the garage is open.
type Hours struct{ Open, Close int }

// OpeningHours mends hours that cannot be.
func OpeningHours(from, to float64) Hours {
	open := min(23, max(0, int(from)))
	return Hours{open, max(open+1, min(24, int(to)))}
}

const (
	hour    = float64(time.Hour / time.Millisecond)
	quarter = hour / 4
)

// Plan lays each job out as blocks of working time. A job starts at the hour somebody chose, else when it really
// started, else now. Its length is the labour hours of its work, one hour while nobody has looked at the vehicle, and
// what passes closing time goes on the next morning.
func Plan(jobs []PlanJob, days []string, open Hours, clock kernel.Clock, now time.Time) map[string][]Block {
	ms := func(stamp string) float64 {
		t, _ := time.Parse(time.RFC3339, stamp)
		return float64(t.UnixMilli())
	}
	begins := func(day string) float64 { return ms(clock.Start(day)) }
	out := map[string][]Block{}
	last := begins(kernel.AddDays(days[len(days)-1], 1))
	for _, j := range jobs {
		guess := j.Job.PlannedAt == "" && j.Job.StartedAt == nil && j.Job.Status == Received
		at := ms(j.Job.ReceivedAt)
		switch {
		case j.Job.PlannedAt != "":
			at = ms(j.Job.PlannedAt)
		case guess:
			at = max(float64(now.UnixMilli()), at)
		case j.Job.StartedAt != nil:
			at = ms(*j.Job.StartedAt)
		}
		length := float64(kernel.Round(j.Hours*4)) / 4
		if length == 0 {
			length = 1
		}
		left := max(.5, length) * hour
		at = math.Floor(at/quarter+.5) * quarter
		for part := 0; left > 0 && at < last; part++ {
			day := clock.Day(kernel.Stamp(time.UnixMilli(int64(at))))
			if part == 0 && at >= begins(day)+(float64(open.Close)-.5)*hour {
				day = kernel.AddDays(day, 1)
				at = begins(day)
			}
			midnight := begins(day)
			begin := max(at, midnight+float64(open.Open)*hour)
			end := min(begin+left, midnight+float64(open.Close)*hour)
			if slices.Contains(days, day) {
				out[day] = append(out[day], Block{j.Job.ID, (begin - midnight) / hour, (end - midnight) / hour, part > 0, guess})
			}
			left -= end - begin
			at = begins(kernel.AddDays(day, 1))
		}
	}
	for _, blocks := range out {
		slices.SortStableFunc(blocks, func(a, b Block) int { return cmp.Or(cmp.Compare(a.Start, b.Start), cmp.Compare(b.End, a.End)) })
	}
	return out
}

// Busy counts the vehicles that are worked on in each hour that the garage is open.
func Busy(blocks []Block, open Hours) []int {
	out := make([]int, open.Close-open.Open)
	for i := range out {
		for _, b := range blocks {
			if from := float64(open.Open + i); b.Start < from+1 && b.End > from {
				out[i]++
			}
		}
	}
	return out
}
