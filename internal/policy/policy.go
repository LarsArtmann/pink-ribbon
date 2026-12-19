// Package policy turns pointer speed and the wall clock into a display state
// for the pink ribbon pointer decoration. It is pure: no globals, no I/O, and
// every time value is passed in by the caller.
package policy

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

// Parse errors, wrapped into the dynamic errors the parse functions return.
var (
	errWindowFormat = errors.New("want HH:MM-HH:MM")
	errClockFormat  = errors.New("is not HH:MM")
	errClockDigits  = errors.New("is not zero padded digits")
	errClockHour    = errors.New("has an hour after 23")
	errClockMinute  = errors.New("has a minute after 59")
)

const (
	// minutesPerHour is the conversion between clock hands and minutes since
	// midnight.
	minutesPerHour = 60

	// windowSides is how many HH:MM sides a window has.
	windowSides = 2

	// clockColon is the index of the colon inside HH:MM.
	clockColon = 2

	// digitBase is the place value of the second clock digit.
	digitBase = 10

	// The largest legal clock hands.
	maxHour   = 23
	maxMinute = 59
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
	return fmt.Sprintf(
		"%02d:%02d-%02d:%02d",
		w.Start/minutesPerHour,
		w.Start%minutesPerHour,
		w.End/minutesPerHour,
		w.End%minutesPerHour,
	)
}

// ParseWindow parses "HH:MM-HH:MM" (24h, zero padded, local time).
// Start == End means an empty window that never matches.
// End < Start is a window that crosses midnight (e.g. "23:30-01:00").
// Malformed input returns an error naming the input.
func ParseWindow(s string) (Window, error) {
	parts := strings.Split(s, "-")
	if len(parts) != windowSides {
		return Window{}, fmt.Errorf("policy: invalid window %q: %w", s, errWindowFormat)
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
func parseClock(text string) (int, error) {
	if len(text) != 5 || text[clockColon] != ':' {
		return 0, fmt.Errorf("clock %q: %w", text, errClockFormat)
	}

	for i := range len(text) {
		if i == clockColon {
			continue
		}

		if text[i] < '0' || text[i] > '9' {
			return 0, fmt.Errorf("clock %q: %w", text, errClockDigits)
		}
	}

	hour := int(text[0]-'0')*digitBase + int(text[1]-'0')

	minute := int(text[3]-'0')*digitBase + int(text[4]-'0')
	if hour > maxHour {
		return 0, fmt.Errorf("clock %q: %w", text, errClockHour)
	}

	if minute > maxMinute {
		return 0, fmt.Errorf("clock %q: %w", text, errClockMinute)
	}

	return hour*minutesPerHour + minute, nil
}

// Contains reports whether now falls in the window, using the minute of day
// in the location of now. Minutes keep the window half open: "19:00-21:00"
// contains 19:00:00.000 and 20:59:59.999 but not 21:00.
func (w Window) Contains(now time.Time) bool {
	minute := now.Hour()*minutesPerHour + now.Minute()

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
	// DefaultFastPxPerSecond is the pointer speed that counts as fast when
	// the config does not say.
	DefaultFastPxPerSecond = 1400.0
	// DefaultHold is how long the ribbon stays after the last fast sample
	// when the config does not say.
	DefaultHold = 600 * time.Millisecond
	// DefaultCalm is how long the fast animation runs after the last fast
	// sample when the config does not say.
	DefaultCalm = 400 * time.Millisecond
)

// The owner's clock windows, in minutes since midnight.
const (
	defaultEveningStart = 19 * minutesPerHour
	defaultEveningEnd   = 21 * minutesPerHour
	defaultNightStart   = 1 * minutesPerHour
	defaultNightEnd     = 3 * minutesPerHour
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
		cfg.FastPxPerSecond = DefaultFastPxPerSecond
	}

	if cfg.Hold <= 0 {
		cfg.Hold = DefaultHold
	}

	if cfg.Calm <= 0 {
		cfg.Calm = DefaultCalm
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
		{Start: defaultEveningStart, End: defaultEveningEnd},
		{Start: defaultNightStart, End: defaultNightEnd},
	}
}
