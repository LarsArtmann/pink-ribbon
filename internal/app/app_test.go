package app

import (
	"encoding/json/v2"
	"math"
	"testing"
	"time"

	"github.com/LarsArtmann/pink-ribbon/internal/libinput"
	"github.com/LarsArtmann/pink-ribbon/internal/policy"
	"github.com/LarsArtmann/pink-ribbon/internal/wire"
)

// testZone stands in for time.Local: the policy reads the hour of whatever
// location now carries, and a fixed zone keeps the tests deterministic.
var testZone = time.FixedZone("PINKRIBBONTEST", 0)

var t0 = time.Date(2026, 12, 15, 13, 0, 0, 0, testZone)

func newApp(t *testing.T) *App {
	t.Helper()

	app := New(Config{
		Policy: policy.Config{Windows: policy.DefaultWindows()},
		Log:    t.Logf,
	})
	if _, err := app.Line(
		[]byte(
			`{"type":"outputs","outputs":[{"name":"DP-1","x":0,"y":0,"width":3072,"height":1728},{"name":"DP-2","x":3072,"y":0,"width":1920,"height":1080}]}`,
		),
		t0,
	); err != nil {
		t.Fatalf("outputs line: %v", err)
	}

	return app
}

func fixAt(t *testing.T, app *App, x, y float64, now time.Time) {
	t.Helper()

	fixed, err := app.Line([]byte(`{"type":"fix","x":`+jsonNumber(t, x)+`,"y":`+jsonNumber(t, y)+`}`), now)
	if err != nil || !fixed {
		t.Fatalf("fix line: fixed=%v err=%v", fixed, err)
	}
}

func jsonNumber(t *testing.T, v float64) string {
	t.Helper()

	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal %v: %v", v, err)
	}

	return string(raw)
}

func decode(t *testing.T, line string) wire.Pos {
	t.Helper()

	var pos wire.Pos
	if err := json.Unmarshal([]byte(line), &pos); err != nil {
		t.Fatalf("line %q: %v", line, err)
	}

	return pos
}

func TestUnknownPositionProbesFull(t *testing.T) {
	t.Parallel()

	app := newApp(t)

	got := app.Report(t0)
	if got.Known || got.Probe != wire.ProbeFull || got.State != int(policy.Hidden) {
		t.Fatalf("report = %+v, want unknown with a full probe", got)
	}
}

func TestUnknownWithButtonHeldDoesNotProbe(t *testing.T) {
	t.Parallel()

	app := newApp(t)
	app.Event(libinput.Event{Type: libinput.Button, Code: 0x110, Down: true}, t0)

	if got := app.Report(t0).Probe; got != wire.ProbeOff {
		t.Fatalf("probe = %q, want off while a button is held", got)
	}
}

func TestFixEnablesHoleProbe(t *testing.T) {
	t.Parallel()

	app := newApp(t)
	fixAt(t, app, 100, 200, t0)

	got := app.Report(t0)
	if !got.Known || got.Output != "DP-1" || got.X != 100 || got.Y != 200 || got.Probe != wire.ProbeHole {
		t.Fatalf("report = %+v, want the fixed position with a hole probe", got)
	}
}

func TestFastMotionDisarmsAndFlutters(t *testing.T) {
	t.Parallel()

	app := newApp(t)
	fixAt(t, app, 100, 200, t0)

	now := t0
	for range 20 {
		now = now.Add(time.Millisecond)
		app.Event(libinput.Event{Type: libinput.Motion, DX: 3, DY: 0}, now)
	}

	got := app.Report(now)
	if got.Probe != wire.ProbeOff || got.State != int(policy.Flutter) {
		t.Fatalf("report = %+v, want no probe and flutter during fast motion", got)
	}

	if math.Abs(got.X-160) > 1e-9 {
		t.Fatalf("x = %v, want 160", got.X)
	}
}

func TestSlowMotionKeepsHoleProbe(t *testing.T) {
	t.Parallel()

	app := newApp(t)
	fixAt(t, app, 100, 200, t0)

	now := t0
	for range 20 {
		now = now.Add(10 * time.Millisecond)
		app.Event(libinput.Event{Type: libinput.Motion, DX: 1, DY: 0}, now)
	}

	got := app.Report(now)
	if got.Probe != wire.ProbeHole || got.State != int(policy.Hidden) {
		t.Fatalf("report = %+v, want the hole probe and a hidden ribbon during slow motion", got)
	}
}

func TestRibbonStaysThenHides(t *testing.T) {
	t.Parallel()

	app := newApp(t)
	fixAt(t, app, 100, 200, t0)

	now := t0
	for range 10 {
		now = now.Add(time.Millisecond)
		app.Event(libinput.Event{Type: libinput.Motion, DX: 3, DY: 0}, now)
	}

	if got := app.Report(now).State; got != int(policy.Flutter) {
		t.Fatalf("state = %d right after fast motion, want flutter", got)
	}

	calm := now.Add(300 * time.Millisecond)
	if got := app.Report(calm).State; got != int(policy.Flutter) {
		t.Fatalf("state = %d 300ms later, want flutter inside the calm time", got)
	}

	still := now.Add(500 * time.Millisecond)
	if got := app.Report(still).State; got != int(policy.Idle) {
		t.Fatalf("state = %d 500ms later, want idle (calm over, hold not)", got)
	}

	gone := now.Add(601 * time.Millisecond)
	if got := app.Report(gone).State; got != int(policy.Hidden) {
		t.Fatalf("state = %d 601ms later, want hidden", got)
	}
}

func TestClockWindowShowsIdle(t *testing.T) {
	t.Parallel()

	app := newApp(t)

	evening := time.Date(2026, 12, 15, 19, 30, 0, 0, testZone)
	if got := app.Report(evening).State; got != int(policy.Idle) {
		t.Fatalf("state at 19:30 = %d, want idle", got)
	}

	night := time.Date(2026, 12, 16, 2, 0, 0, 0, testZone)
	if got := app.Report(night).State; got != int(policy.Idle) {
		t.Fatalf("state at 02:00 = %d, want idle", got)
	}

	noon := time.Date(2026, 12, 15, 12, 0, 0, 0, testZone)
	if got := app.Report(noon).State; got != int(policy.Hidden) {
		t.Fatalf("state at noon = %d, want hidden", got)
	}
}

func TestButtonDisarmsProbe(t *testing.T) {
	t.Parallel()

	app := newApp(t)
	fixAt(t, app, 100, 200, t0)
	app.Event(libinput.Event{Type: libinput.Button, Code: 0x110, Down: true}, t0)

	got := app.Report(t0)
	if got.Probe != wire.ProbeOff || got.Buttons != 1 {
		t.Fatalf("report = %+v, want no probe and one button down", got)
	}

	app.Event(libinput.Event{Type: libinput.Button, Code: 0x110, Down: false}, t0)

	if got := app.Report(t0); got.Probe != wire.ProbeHole || got.Buttons != 0 {
		t.Fatalf("report = %+v, want the probe back and no button", got)
	}
}

func TestAbsolutePointerLosesPosition(t *testing.T) {
	t.Parallel()

	app := newApp(t)
	fixAt(t, app, 100, 200, t0)
	app.Event(libinput.Event{Type: libinput.MotionAbsolute, Device: "Tablet"}, t0)

	if got := app.Report(t0); got.Known || got.Probe != wire.ProbeFull {
		t.Fatalf("report = %+v, want unknown with a full probe", got)
	}
}

func TestMotionCrossesOutput(t *testing.T) {
	t.Parallel()

	app := newApp(t)
	fixAt(t, app, 3071.5, 10, t0)
	app.Event(libinput.Event{Type: libinput.Motion, DX: 2, DY: 0}, t0)

	if got := app.Report(t0); got.Output != "DP-2" || got.X != 3073.5 {
		t.Fatalf("report = %+v, want DP-2 at x=3073.5", got)
	}
}

func TestSyncEmitsOnChangeOnly(t *testing.T) {
	t.Parallel()

	app := newApp(t)
	fixAt(t, app, 100, 200, t0)

	first, pending := app.Sync(t0, false)
	if first == "" || pending {
		t.Fatalf("first sync = %q pending=%v, want a line", first, pending)
	}

	if pos := decode(t, first); pos.Seq != 1 || pos.Type != "pos" {
		t.Fatalf("first line decodes to %+v", pos)
	}

	if again, _ := app.Sync(t0, false); again != "" {
		t.Fatalf("unchanged state emitted %q", again)
	}

	app.Event(libinput.Event{Type: libinput.Motion, DX: 1, DY: 0}, t0.Add(time.Millisecond))

	if held, pending := app.Sync(t0.Add(time.Millisecond), false); held != "" || !pending {
		t.Fatalf("sync inside the interval = %q pending=%v, want held back", held, pending)
	}

	line, pending := app.Sync(t0.Add(time.Millisecond+DefaultEmitEvery), false)
	if line == "" || pending {
		t.Fatalf("sync after the interval = %q pending=%v, want a line", line, pending)
	}

	if pos := decode(t, line); pos.Seq != 2 {
		t.Fatalf("second line has seq %d, want 2", pos.Seq)
	}
}

func TestForceSkipsInterval(t *testing.T) {
	t.Parallel()

	app := newApp(t)
	app.Sync(t0, false)
	fixAt(t, app, 5, 5, t0)

	line, _ := app.Sync(t0, true)
	if line == "" {
		t.Fatal("a forced sync inside the interval emitted nothing")
	}
}

func TestLineReportsFixAndRejectsGarbage(t *testing.T) {
	t.Parallel()

	app := New(Config{Log: t.Logf})

	fixed, err := app.Line([]byte(`{"type":"fix","x":1,"y":2}`), t0)
	if err != nil || !fixed {
		t.Fatalf("fix: fixed=%v err=%v", fixed, err)
	}

	for _, bad := range []string{`not json`, `{"type":"nope"}`, `{"type":"fix","x":"a"}`, `{"type":"outputs","outputs":3}`} {
		if _, err := app.Line([]byte(bad), t0); err == nil {
			t.Errorf("line %q was accepted", bad)
		}
	}

	if _, _, known := app.estimate.Position(); !known {
		t.Fatal("the fix before the bad lines must have landed")
	}

	fixed, err = app.Line([]byte(`{"type":"outputs","outputs":[]}`), t0)
	if err != nil || fixed {
		t.Fatalf("outputs: fixed=%v err=%v", fixed, err)
	}

	if _, _, known := app.estimate.Position(); known {
		t.Fatal("a position off every output must become unknown")
	}
}

func TestLineCarriesOutputName(t *testing.T) {
	t.Parallel()

	app := New(Config{Log: t.Logf})

	fixed, err := app.Line([]byte(`{"type":"fix","x":5000,"y":10,"output":"DP-9"}`), t0)
	if err != nil || !fixed {
		t.Fatalf("fix: fixed=%v err=%v", fixed, err)
	}

	if got := app.Report(t0).Output; got != "DP-9" {
		t.Fatalf("output = %q, want DP-9", got)
	}
}

func TestDefaultsFillConfig(t *testing.T) {
	t.Parallel()

	app := New(Config{})
	if app.disarm != DefaultDisarmPxPerSecond || app.emitEvery != DefaultEmitEvery {
		t.Fatalf("defaults not applied: disarm=%v emit=%v", app.disarm, app.emitEvery)
	}

	app.Event(libinput.Event{Type: libinput.Motion, DX: math.NaN(), DY: 0}, t0)

	if got := app.Report(t0); got.Known || got.Probe != wire.ProbeFull {
		t.Fatalf("report = %+v, want still unknown with a full probe", got)
	}
}
