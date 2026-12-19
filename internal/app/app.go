// Package app joins the pointer estimate, the display policy and the probe
// decision into the report an overlay needs.
package app

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/LarsArtmann/pink-ribbon/internal/estimate"
	"github.com/LarsArtmann/pink-ribbon/internal/libinput"
	"github.com/LarsArtmann/pink-ribbon/internal/policy"
	"github.com/LarsArtmann/pink-ribbon/internal/wire"
)

// errUnknownLineType is wrapped into the error a line of no known type gets.
var errUnknownLineType = errors.New("unknown type")

const (
	// DefaultDisarmPxPerSecond is the speed from which the probe turns off:
	// at that pace the estimate lags the pointer by more than the hole is
	// wide, and a probe would grab the pointer on every event.
	DefaultDisarmPxPerSecond = 1000.0

	// DefaultEmitEvery bounds the report rate to the overlay.
	DefaultEmitEvery = 4 * time.Millisecond

	// speedOneDecimal is the rounding quantum of the reported speed: the
	// report carries speed to one decimal place.
	speedOneDecimal = 10.0
)

// Config sets up an App.
type Config struct {
	Policy            policy.Config
	DisarmPxPerSecond float64
	EmitEvery         time.Duration
	// Log receives diagnostics; nil drops them.
	Log func(format string, args ...any)
}

// App is the tracker's state. Every method is called from one goroutine.
type App struct {
	policy    *policy.Tracker
	estimate  *estimate.Tracker
	disarm    float64
	emitEvery time.Duration

	seq      uint64
	last     wire.Pos
	lastEmit time.Time
	haveLast bool
	log      func(format string, args ...any)
}

// New returns an app with an unknown position.
func New(cfg Config) *App {
	disarm := cfg.DisarmPxPerSecond
	if disarm <= 0 || math.IsNaN(disarm) {
		disarm = DefaultDisarmPxPerSecond
	}

	emitEvery := cfg.EmitEvery
	if emitEvery <= 0 {
		emitEvery = DefaultEmitEvery
	}

	logger := cfg.Log
	if logger == nil {
		logger = func(string, ...any) {}
	}

	return &App{
		policy:    policy.New(cfg.Policy),
		estimate:  estimate.New(),
		disarm:    disarm,
		emitEvery: emitEvery,
		log:       logger,
	}
}

// Devices logs what libinput attached, so that a silent tracker can be
// diagnosed from the journal.
func (a *App) Devices(seat *libinput.Seat) {
	names, err := seat.DeviceNames()
	if err != nil {
		a.log("devices: %v", err)

		return
	}

	a.log("devices: %v", names)
}

// Event applies one pointer event taken at now.
func (a *App) Event(event libinput.Event, now time.Time) {
	switch event.Type {
	case libinput.Motion:
		a.estimate.Motion(event.DX, event.DY, now)
	case libinput.MotionAbsolute:
		if _, _, known := a.estimate.Position(); known {
			a.log("absolute pointer %q: position unknown until the next fix", event.Device)
		}

		a.estimate.Lost()
	case libinput.Button:
		a.estimate.Button(event.Code, event.Down)
	}
}

// Line applies one overlay line, taken at now. It reports whether the line
// carried a fix.
func (a *App) Line(line []byte, now time.Time) (bool, error) {
	var kind struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(line, &kind); err != nil {
		return false, fmt.Errorf("overlay line %q: %w", string(line), err)
	}

	switch kind.Type {
	case "outputs":
		var outputs wire.Outputs
		if err := json.Unmarshal(line, &outputs); err != nil {
			return false, fmt.Errorf("outputs line %q: %w", string(line), err)
		}

		a.estimate.SetLayout(estimate.Layout(outputs.Outputs))
		a.log("layout: %d output(s)", len(outputs.Outputs))
	case "fix":
		var fix wire.Fix
		if err := json.Unmarshal(line, &fix); err != nil {
			return false, fmt.Errorf("fix line %q: %w", string(line), err)
		}

		before, _, known := a.estimate.Position()
		a.estimate.Fix(estimate.Point{X: fix.X, Y: fix.Y}, fix.Output, now)

		after, output, _ := a.estimate.Position()
		if known {
			a.log(
				"fix %s: %.1f,%.1f (was %.1f,%.1f, %.1f px off)",
				output,
				after.X,
				after.Y,
				before.X,
				before.Y,
				math.Hypot(after.X-before.X, after.Y-before.Y),
			)
		} else {
			a.log("first fix %s: %.1f,%.1f", output, after.X, after.Y)
		}

		return true, nil
	default:
		return false, fmt.Errorf("overlay line %q: %w", string(line), errUnknownLineType)
	}

	return false, nil
}

// Report describes the current state at now.
func (a *App) Report(now time.Time) wire.Pos {
	position, output, known := a.estimate.Position()
	speed := a.estimate.Speed(now)
	probe := wire.ProbeOff

	switch {
	case !known:
		if a.estimate.ButtonsDown() == 0 {
			probe = wire.ProbeFull
		}
	case a.estimate.ButtonsDown() > 0 || speed >= a.disarm:
		probe = wire.ProbeOff
	default:
		probe = wire.ProbeHole
	}

	return wire.Pos{
		Type:    "pos",
		X:       position.X,
		Y:       position.Y,
		Output:  output,
		Known:   known,
		Speed:   math.Round(speed*speedOneDecimal) / speedOneDecimal,
		Buttons: a.estimate.ButtonsDown(),
		State:   int(a.policy.Observe(speed, now)),
		Probe:   probe,
	}
}

// Sync returns the JSON line to write to the overlay, or "" when nothing is
// due. A changed report is written at once with force, otherwise no sooner
// than the emit interval after the previous one; pending then says that a
// changed report waits for that moment.
func (a *App) Sync(now time.Time, force bool) (string, bool) {
	report := a.Report(now)
	if a.haveLast && report == a.last {
		return "", false
	}

	if !force && now.Sub(a.lastEmit) < a.emitEvery {
		return "", true
	}

	a.seq++
	report.Seq = a.seq
	a.last = report
	a.last.Seq = 0
	a.haveLast = true
	a.lastEmit = now

	encoded, err := json.Marshal(report)
	if err != nil {
		a.log("marshal: %v", err)

		return "", false
	}

	return string(encoded), false
}
