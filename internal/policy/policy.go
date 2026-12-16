// Package policy turns pointer speed and the wall clock into a display state
// for the pink ribbon pointer decoration. It is pure: no globals, no I/O, and
// every time value is passed in by the caller.
package policy

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// State is what the pointer decoration should do right now.
type State int

const (
	// Hidden means the ribbon is not shown.
	Hidden State = iota
	// Idle means the ribbon is shown with the gentle animation (clock window).
	Idle
	// Flutter means the ribbon is shown with the fast animation (fast motion,
	// or shortly after).
	Flutter
)

// Window is a clock window in local time, in minutes since midnight.
type Window struct{ Start, End int }

// String prints the window as "HH:MM-HH:MM".
func (w Window) String() string {
	return fmt.Sprintf("%02d:%02d-%02d:%02d", w.Start/60, w.Start%60, w.End/60, w.End%60)
}

// ParseWindow parses "HH:MM-HH:MM" (24h, zero padded, local time).
// Start == End means an empty window that never matches.
// End < Start is a window that crosses midnight (e.g. "23:30-01:00").
// Malformed input returns an error naming the input.
func ParseWindow(s string) (Window, error) {
	parts := strings.Split(s, "-")
	if len(parts) != 2 {
		return Window{}, fmt.Errorf("policy: invalid window %q: want HH:MM-HH:MM", s)
	}

	start, err := parseClock(parts[0])
	if err != nil {
		return Window{}, fmt.Errorf("policy: invalid window %q: %w", s, err)
	}

	end, err := parseClock(parts[1])
	if err != nil {
		return Window{}, fmt.Errorf("policy: invalid window %q: %w", s, err)
	}

	return Window{Start: start, End: end}, nil
}

// parseClock returns minutes since midnight for a zero padded "HH:MM" string.
func parseClock(s string) (int, error) {
	if len(s) != 5 || s[2] != ':' {
		return 0, fmt.Errorf("clock %q is not HH:MM", s)
	}

	for i := range len(s) {
		if i == 2 {
			continue
		}

		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("clock %q is not zero padded digits", s)
		}
	}

	hour := int(s[0]-'0')*10 + int(s[1]-'0')

	minute := int(s[3]-'0')*10 + int(s[4]-'0')
	if hour > 23 {
		return 0, fmt.Errorf("clock %q has an hour after 23", s)
	}

	if minute > 59 {
		return 0, fmt.Errorf("clock %q has a minute after 59", s)
	}

	return hour*60 + minute, nil
}

// Contains reports whether now falls in the window, using the minute of day
// in the location of now. Minutes keep the window half open: "19:00-21:00"
// contains 19:00:00.000 and 20:59:59.999 but not 21:00.
func (w Window) Contains(now time.Time) bool {
	minute := now.Hour()*60 + now.Minute()

	switch {
	case w.Start == w.End:
		return false
	case w.End < w.Start:
		return minute >= w.Start || minute < w.End
	default:
		return minute >= w.Start && minute < w.End
	}
}

// Config controls when the ribbon shows. A non positive FastPxPerSecond, Hold
// or Calm falls back to the defaults in New.
type Config struct {
	Windows         []Window
	FastPxPerSecond float64
	Hold            time.Duration
	Calm            time.Duration
}

const (
	defaultFastPxPerSecond = 1400.0
	defaultHold            = 600 * time.Millisecond
	defaultCalm            = 400 * time.Millisecond
)

// Tracker folds speed samples and clock windows into a State.
type Tracker struct {
	cfg      Config
	last     time.Time
	lastFast time.Time
	hasLast  bool
	fastSeen bool
}

// New returns a Tracker with the config normalised so Config reports the
// effective values. NaN FastPxPerSecond also falls back to 1400 because every
// comparison with NaN is false.
func New(cfg Config) *Tracker {
	if !(cfg.FastPxPerSecond > 0) {
		cfg.FastPxPerSecond = defaultFastPxPerSecond
	}

	if cfg.Hold <= 0 {
		cfg.Hold = defaultHold
	}

	if cfg.Calm <= 0 {
		cfg.Calm = defaultCalm
	}

	cfg.Windows = append([]Window(nil), cfg.Windows...)

	return &Tracker{cfg: cfg}
}

// Config returns the effective configuration after normalisation.
func (t *Tracker) Config() Config { return t.cfg }

// InWindow reports whether any configured window contains now.
func (t *Tracker) InWindow(now time.Time) bool {
	for _, w := range t.cfg.Windows {
		if w.Contains(now) {
			return true
		}
	}

	return false
}

// Observe feeds one speed sample (pixels per second) taken at now and returns
// the state from now on.
func (t *Tracker) Observe(speed float64, now time.Time) State {
	if math.IsNaN(speed) {
		speed = 0
	}

	fast := speed >= t.cfg.FastPxPerSecond
	if t.hasLast && now.Before(t.last) {
		// A sample older than the newest accepted one is dropped whole so an
		// out of order feed cannot move last or lastFast backwards; only the
		// clock window can then show the ribbon.
		if t.InWindow(now) {
			return Idle
		}

		return Hidden
	}

	t.last = now

	t.hasLast = true
	if fast {
		t.lastFast = now
		t.fastSeen = true
	}

	sinceFast := now.Sub(t.lastFast)
	shownByMotion := t.fastSeen && sinceFast <= t.cfg.Hold

	shownByClock := t.InWindow(now)
	if !shownByMotion && !shownByClock {
		return Hidden
	}

	if fast || (t.fastSeen && sinceFast <= t.cfg.Calm) {
		return Flutter
	}

	return Idle
}

// DefaultWindows are the owner's clock windows: 19:00 to 21:00 and 01:00 to
// 03:00 local time.
func DefaultWindows() []Window {
	return []Window{
		{Start: 19 * 60, End: 21 * 60},
		{Start: 1 * 60, End: 3 * 60},
	}
}
