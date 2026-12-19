package policy

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestParseWindow(t *testing.T) {
	t.Parallel()

	valid := []struct {
		in   string
		want Window
	}{
		{"00:00-00:00", Window{Start: 0, End: 0}},
		{"19:00-21:00", Window{Start: 1140, End: 1260}},
		{"01:00-03:00", Window{Start: 60, End: 180}},
		{"23:30-01:00", Window{Start: 1410, End: 60}},
	}
	for _, tc := range valid {
		got, err := ParseWindow(tc.in)
		if err != nil {
			t.Errorf("ParseWindow(%q) error = %v, want nil", tc.in, err)

			continue
		}

		if got != tc.want {
			t.Errorf("ParseWindow(%q) = %+v, want %+v", tc.in, got, tc.want)
		}
	}

	invalid := []string{
		"",
		"19:00",
		"19-21",
		"9:00-10:00",
		"19:00-21:60",
		"19:00-21:00-22:00",
		"25:00-26:00",
		"19:00-26:00",
		"ab:cd-ef:gh",
		"190:0-210:0",
		"19:0a-21:00",
		"19:00_21:00",
		"19:00-21:00 ",
	}
	for _, in := range invalid {
		_, err := ParseWindow(in)
		if err == nil {
			t.Errorf("ParseWindow(%q) accepted, want error", in)

			continue
		}

		if !strings.Contains(err.Error(), strconv.Quote(in)) {
			t.Errorf("ParseWindow(%q) error %q does not name the input", in, err.Error())
		}
	}
}

func TestWindowContains(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		win  Window
		now  time.Time
		want bool
	}{
		{"start inclusive", Window{1140, 1260}, at(19, 0, 0, 0), true},
		{"inside", Window{1140, 1260}, at(20, 0, 0, 0), true},
		{"just before end", Window{1140, 1260}, at(20, 59, 59, 999999999), true},
		{"end exclusive", Window{1140, 1260}, at(21, 0, 0, 0), false},
		{"just before start", Window{1140, 1260}, at(18, 59, 59, 999999999), false},
		{"midnight crossing at start", Window{1410, 60}, at(23, 30, 0, 0), true},
		{"midnight crossing at 23:45", Window{1410, 60}, at(23, 45, 0, 0), true},
		{"midnight crossing at 00:30", Window{1410, 60}, at(0, 30, 0, 0), true},
		{"midnight crossing at end 01:00", Window{1410, 60}, at(1, 0, 0, 0), false},
		{"midnight crossing at 02:59", Window{1410, 60}, at(2, 59, 0, 0), false},
		{"midnight crossing before start", Window{1410, 60}, at(23, 29, 59, 999999999), false},
		{"empty window at its own minute", Window{0, 0}, at(0, 0, 0, 0), false},
		{"empty window at noon", Window{0, 0}, at(12, 0, 0, 0), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.win.Contains(tc.now); got != tc.want {
				t.Errorf("(%+v).Contains(%s) = %v, want %v", tc.win, clock(tc.now), got, tc.want)
			}
		})
	}
}

func TestDefaultWindows(t *testing.T) {
	t.Parallel()

	want := []Window{{Start: 1140, End: 1260}, {Start: 60, End: 180}}
	if got := DefaultWindows(); !reflect.DeepEqual(got, want) {
		t.Errorf("DefaultWindows() = %+v, want %+v", got, want)
	}
}
