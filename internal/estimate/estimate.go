// Package estimate keeps a dead-reckoned pointer position.
//
// The compositor integrates pointer deltas and clips the result to the
// output layout. A tracker that applies the same arithmetic to the same
// deltas ends up at the same position, except after the compositor moves the
// pointer on its own (focus warps, absolute devices). Such jumps are closed
// by a fix: an exact position read from outside.
package estimate

import (
	"math"
	"time"
)

// Point is a position in compositor coordinates, in logical pixels.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Output is one output of the layout, in compositor coordinates.
type Output struct {
	Name   string  `json:"name"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// Contains reports whether p lies inside the output. The right and the
// bottom edge are outside, matching the compositor's output lookup.
func (o Output) Contains(p Point) bool {
	return p.X >= o.X && p.X < o.X+o.Width && p.Y >= o.Y && p.Y < o.Y+o.Height
}

// Center returns the middle of the output.
func (o Output) Center() Point {
	return Point{X: o.X + o.Width/2, Y: o.Y + o.Height/2}
}

// Layout is the set of outputs.
type Layout []Output

// Under returns the output under p, or nil when there is none.
func (l Layout) Under(p Point) *Output {
	for i := range l {
		if l[i].Contains(p) {
			return &l[i]
		}
	}

	return nil
}

const (
	// SpeedWindow is how far back the speed looks.
	SpeedWindow = 120 * time.Millisecond

	// fixTolerance is the distance up to which a fix counts as a sub-pixel
	// correction. A farther fix is a jump, and a jump is not motion.
	fixTolerance = 4.0

	// minSpeedSamples is how many samples a speed needs: one alone has no
	// elapsed time to divide by.
	minSpeedSamples = 2
)

type sample struct {
	at time.Time
	p  Point
}

// Tracker is the dead-reckoned pointer. Every method is called from one
// goroutine; time is passed in so that the arithmetic is testable.
type Tracker struct {
	layout  Layout
	pos     Point
	output  string
	known   bool
	buttons map[uint32]bool
	samples []sample
}

// New returns a tracker without a position.
func New() *Tracker {
	return &Tracker{buttons: make(map[uint32]bool)}
}

// Layout returns the outputs the tracker clips against.
func (t *Tracker) Layout() Layout {
	return t.layout
}

// SetLayout replaces the outputs. A position that no longer lies on any
// output becomes unknown.
func (t *Tracker) SetLayout(layout Layout) {
	t.layout = append(Layout(nil), layout...)
	if !t.known {
		return
	}

	out := t.layout.Under(t.pos)
	if out == nil {
		t.Lost()

		return
	}

	t.output = out.Name
}

// Position returns the estimate, the name of the output it lies on, and
// whether an estimate exists.
func (t *Tracker) Position() (Point, string, bool) {
	return t.pos, t.output, t.known
}

// Fix applies an exact position read from outside.
func (t *Tracker) Fix(p Point, output string, now time.Time) {
	if !finite(p) {
		return
	}

	jump := !t.known || dist(t.pos, p) > fixTolerance
	if output == "" {
		if out := t.layout.Under(p); out != nil {
			output = out.Name
		}
	}

	t.pos = p
	t.output = output

	t.known = true
	if jump {
		t.samples = t.samples[:0]
	}

	t.push(now)
}

// Motion integrates one relative pointer delta.
func (t *Tracker) Motion(dx, dy float64, now time.Time) {
	if math.IsNaN(dx) || math.IsNaN(dy) || math.IsInf(dx, 0) || math.IsInf(dy, 0) {
		return
	}

	if !t.known || len(t.layout) == 0 {
		return
	}

	prev := t.pos

	next := Point{X: prev.X + dx, Y: prev.Y + dy}
	if t.layout.Under(next) == nil {
		if before := t.layout.Under(prev); before != nil {
			next.X = clamp(next.X, before.X, before.X+before.Width-1)
			next.Y = clamp(next.Y, before.Y, before.Y+before.Height-1)
		} else {
			next = t.layout[0].Center()
		}
	}

	t.pos = next
	if out := t.layout.Under(next); out != nil {
		t.output = out.Name
	}

	t.push(now)
}

// Lost marks the position unknown, after input the tracker cannot integrate
// (an absolute pointer, for instance).
func (t *Tracker) Lost() {
	t.known = false
	t.output = ""
	t.samples = t.samples[:0]
}

// Button records one button state change. Code is a Linux button code.
func (t *Tracker) Button(code uint32, down bool) {
	if down {
		t.buttons[code] = true

		return
	}

	delete(t.buttons, code)
}

// ButtonsDown returns how many pointer buttons are held.
func (t *Tracker) ButtonsDown() int {
	return len(t.buttons)
}

// Speed returns the pointer speed in pixels per second over the speed
// window, or zero when the pointer is still.
func (t *Tracker) Speed(now time.Time) float64 {
	if len(t.samples) < minSpeedSamples {
		return 0
	}

	last := t.samples[len(t.samples)-1]
	if now.Sub(last.at) >= SpeedWindow {
		return 0
	}

	first := t.samples[0]

	elapsed := last.at.Sub(first.at)
	if elapsed <= 0 {
		return 0
	}

	return dist(first.p, last.p) / elapsed.Seconds()
}

func (t *Tracker) push(now time.Time) {
	t.samples = append(t.samples, sample{at: now, p: t.pos})
	cutoff := now.Add(-SpeedWindow)

	drop := 0
	for drop < len(t.samples)-1 && t.samples[drop].at.Before(cutoff) {
		drop++
	}

	if drop > 0 {
		t.samples = append(t.samples[:0], t.samples[drop:]...)
	}
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}

	if v > hi {
		return hi
	}

	return v
}

func dist(a, b Point) float64 {
	return math.Hypot(a.X-b.X, a.Y-b.Y)
}

func finite(p Point) bool {
	return !math.IsNaN(p.X) && !math.IsNaN(p.Y) && !math.IsInf(p.X, 0) && !math.IsInf(p.Y, 0)
}
