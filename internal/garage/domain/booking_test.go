package domain

import (
	"slices"
	"testing"
)

func TestPhoneNumbers(t *testing.T) {
	for typed, want := range map[string]string{"0901 234 567": "0901234567", "+84 901.234.567": "0901234567", "84901234567": "0901234567", "+84 0901234567": "0901234567", "028 3822 1234": "02838221234"} {
		if got, ok := FormatPhone(typed); !ok || got != want {
			t.Errorf("%s became %s", typed, got)
		}
	}
	for _, typed := range []string{"", "123", "abc", "9012345678901234", "1234567890"} {
		if got, ok := FormatPhone(typed); ok {
			t.Errorf("%q was taken as %s", typed, got)
		}
	}
}

func TestFreeHours(t *testing.T) {
	busy := []int{1, 2, 1, 0, 2}
	for _, c := range []struct {
		length float64
		want   []bool
	}{{1, []bool{true, false, true, true, false}}, {1.5, []bool{false, false, true, false, false}}, {.5, []bool{true, false, true, true, false}}} {
		if got := FreeHours(busy, 2, c.length); !slices.Equal(got, c.want) {
			t.Errorf("%v hours: %v", c.length, got)
		}
	}
	if got := FreeHours([]int{0, 0}, 1, 9); !slices.Equal(got, []bool{true, true}) {
		t.Errorf("long work may go on the next day: %v", got)
	}
}

func TestLoadOfADay(t *testing.T) {
	for want, busy := range map[DayLoad][]int{"quiet": {0, 0, 1, 0}, "normal": {1, 1, 1, 0}, "busy": {2, 2, 1, 0}, "full": {2, 9, 2, 2}} {
		if got := LoadOf(busy, 2); got != want {
			t.Errorf("%v is %s, not %s", busy, got, want)
		}
	}
	if got := Calmest([]int{3, 1, 1, 0, 0, 2}); got != 3 {
		t.Errorf("calmest is %d", got)
	}
}

func TestBookingHours(t *testing.T) {
	services := []Service{{Category: "Phanh", VehicleType: "car", Hours: 1.8, Active: true}, {Category: "Phanh", VehicleType: "car", Hours: .8, Active: true}, {Category: "Phanh", VehicleType: "car", Hours: 1.2, Active: true},
		{Category: "Phanh", VehicleType: "bike", Hours: 9, Active: true}, {Category: "Gầm", Hours: 1.1, Active: true}, {Category: "Gầm", Hours: 8}}
	for want, kinds := range map[float64][]string{1: {}, 1.5: {"Phanh"}, 2.5: {"Phanh", "Gầm"}} {
		if got := BookingHours(services, "car", kinds); got != want {
			t.Errorf("%v take %v, not %v", kinds, got, want)
		}
	}
}
