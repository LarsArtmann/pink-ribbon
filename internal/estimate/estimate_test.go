package estimate

import (
	"math"
	"testing"
	"time"
)

var (
	t0     = time.Unix(1_000_000, 0)
	width  = 3072.0
	height = 1728.0
)

func single() Layout {
	return Layout{{Name: "DP-1", X: 0, Y: 0, Width: width, Height: height}}
}

func dual() Layout {
	return Layout{
		{Name: "DP-1", X: 0, Y: 0, Width: width, Height: height},
		{Name: "DP-2", X: width, Y: 0, Width: 1920, Height: 1080},
	}
}

func seeded(t *testing.T, layout Layout, p Point) *Tracker {
	t.Helper()

	tracker := New()
	tracker.SetLayout(layout)
	tracker.Fix(p, "", t0)

	return tracker
}

func TestUnknownUntilFix(t *testing.T) {
	t.Parallel()

	tracker := New()
	tracker.SetLayout(single())

	if _, _, known := tracker.Position(); known {
		t.Fatal("a new tracker must not have a position")
	}

	tracker.Motion(10, 10, t0)

	if _, _, known := tracker.Position(); known {
		t.Fatal("motion without a seed must not create a position")
	}

	tracker.Fix(Point{X: 100, Y: 200}, "", t0)

	pos, output, known := tracker.Position()
	if !known || pos != (Point{X: 100, Y: 200}) || output != "DP-1" {
		t.Fatalf("after a fix: pos=%v output=%q known=%v", pos, output, known)
	}
}

func TestMotionIntegrates(t *testing.T) {
	t.Parallel()

	tracker := seeded(t, single(), Point{X: 100, Y: 100})
	tracker.Motion(0.6, -0.4, t0)
	tracker.Motion(0.6, -0.4, t0)
	pos, output, known := tracker.Position()

	want := Point{X: 101.2, Y: 99.2}
	if !known || output != "DP-1" || math.Abs(pos.X-want.X) > 1e-9 || math.Abs(pos.Y-want.Y) > 1e-9 {
		t.Fatalf("pos=%v output=%q known=%v, want %v", pos, output, known, want)
	}
}

func TestMotionClipsToPreviousOutput(t *testing.T) {
	t.Parallel()

	tracker := seeded(t, single(), Point{X: width - 1, Y: 10})
	tracker.Motion(40, 0, t0)

	pos, _, _ := tracker.Position()
	if pos.X != width-1 {
		t.Fatalf("x=%v, want clipped at %v", pos.X, width-1)
	}

	tracker.Motion(-5000, -5000, t0)

	pos, _, _ = tracker.Position()
	if pos.X != 0 || pos.Y != 0 {
		t.Fatalf("pos=%v, want the top-left corner", pos)
	}
}

func TestMotionCrossesIntoAdjacentOutput(t *testing.T) {
	t.Parallel()

	tracker := seeded(t, dual(), Point{X: width - 1, Y: 10})
	tracker.Motion(3, 0, t0)

	pos, output, _ := tracker.Position()
	if pos.X != width+2 || output != "DP-2" {
		t.Fatalf("pos=%v output=%q, want x=%v on DP-2", pos, output, width+2)
	}
}

func TestMotionClipsAtGapBetweenOutputs(t *testing.T) {
	t.Parallel()

	layout := Layout{
		{Name: "DP-1", X: 0, Y: 0, Width: 100, Height: 100},
		{Name: "DP-2", X: 200, Y: 0, Width: 100, Height: 100},
	}
	tracker := seeded(t, layout, Point{X: 98, Y: 50})
	tracker.Motion(60, 0, t0)

	pos, output, _ := tracker.Position()
	if pos.X != 99 || output != "DP-1" {
		t.Fatalf("pos=%v output=%q, want the right edge of DP-1", pos, output)
	}
}

func TestMotionIgnoresNaN(t *testing.T) {
	t.Parallel()

	tracker := seeded(t, single(), Point{X: 50, Y: 50})
	tracker.Motion(math.NaN(), 1, t0)

	if pos, _, _ := tracker.Position(); pos != (Point{X: 50, Y: 50}) {
		t.Fatalf("a NaN delta moved the pointer to %v", pos)
	}
}

func TestSpeed(t *testing.T) {
	t.Parallel()

	tracker := seeded(t, single(), Point{X: 0, Y: 0})
	if got := tracker.Speed(t0); got != 0 {
		t.Fatalf("speed without motion = %v", got)
	}

	now := t0
	for range 10 {
		now = now.Add(10 * time.Millisecond)
		tracker.Motion(5, 0, now)
	}

	if got := tracker.Speed(now); math.Abs(got-500) > 1 {
		t.Fatalf("speed = %v, want 500", got)
	}

	if got := tracker.Speed(now.Add(SpeedWindow)); got != 0 {
		t.Fatalf("speed long after the last sample = %v, want 0", got)
	}
}

func TestSpeedIsZeroWhenClipped(t *testing.T) {
	t.Parallel()

	tracker := seeded(t, single(), Point{X: width - 1, Y: 10})
	for i := range 5 {
		tracker.Motion(7, 0, t0.Add(time.Duration(i)*time.Millisecond))
	}

	if got := tracker.Speed(t0.Add(5 * time.Millisecond)); got != 0 {
		t.Fatalf("speed against the edge = %v, want 0", got)
	}
}

func TestFixJumpResetsSpeed(t *testing.T) {
	t.Parallel()

	tracker := seeded(t, single(), Point{X: 0, Y: 0})
	now := t0.Add(50 * time.Millisecond)
	tracker.Motion(100, 0, now)
	tracker.Fix(Point{X: 2000, Y: 1000}, "", now)

	if got := tracker.Speed(now); got != 0 {
		t.Fatalf("speed right after a jump = %v, want 0", got)
	}
}

func TestFixNearbyKeepsSpeed(t *testing.T) {
	t.Parallel()

	tracker := seeded(t, single(), Point{X: 0, Y: 0})
	now := t0.Add(50 * time.Millisecond)
	tracker.Motion(100, 0, now)
	tracker.Fix(Point{X: 100.5, Y: 0}, "", now)

	if got := tracker.Speed(now); math.Abs(got-2010) > 1 {
		t.Fatalf("speed after a sub-pixel fix = %v, want about 2010", got)
	}
}

func TestFixOutsideLayoutKeepsNamedOutput(t *testing.T) {
	t.Parallel()

	tracker := seeded(t, single(), Point{X: 10, Y: 10})
	tracker.Fix(Point{X: -500, Y: -500}, "OTHER", t0)

	_, output, known := tracker.Position()
	if !known || output != "OTHER" {
		t.Fatalf("output=%q known=%v, want the fix's own name", output, known)
	}
}

func TestLostAndLayoutChange(t *testing.T) {
	t.Parallel()

	tracker := seeded(t, dual(), Point{X: width + 10, Y: 10})
	tracker.Lost()

	if _, _, known := tracker.Position(); known {
		t.Fatal("Lost must clear the position")
	}

	tracker.Fix(Point{X: width + 10, Y: 10}, "", t0)
	tracker.SetLayout(single())

	if _, _, known := tracker.Position(); known {
		t.Fatal("a position off every output must become unknown")
	}
}

func TestSetLayoutNamesTheOutput(t *testing.T) {
	t.Parallel()

	tracker := seeded(t, single(), Point{X: 10, Y: 10})
	tracker.SetLayout(dual())

	if _, output, _ := tracker.Position(); output != "DP-1" {
		t.Fatalf("output=%q, want DP-1", output)
	}
}

func TestButtons(t *testing.T) {
	t.Parallel()

	tracker := New()
	tracker.Button(0x110, true)
	tracker.Button(0x112, true)

	if got := tracker.ButtonsDown(); got != 2 {
		t.Fatalf("buttons down = %d, want 2", got)
	}

	tracker.Button(0x110, false)
	tracker.Button(0x110, false)

	if got := tracker.ButtonsDown(); got != 1 {
		t.Fatalf("buttons down = %d, want 1", got)
	}
}

func TestSamplesStayBounded(t *testing.T) {
	t.Parallel()

	tracker := seeded(t, single(), Point{X: 100, Y: 100})

	now := t0
	for range 1000 {
		now = now.Add(time.Millisecond)
		tracker.Motion(0.1, 0.1, now)
	}

	if len(tracker.samples) > int(SpeedWindow/time.Millisecond)+2 {
		t.Fatalf("samples kept: %d", len(tracker.samples))
	}
}

func TestLayoutCopyIsDefensive(t *testing.T) {
	t.Parallel()

	layout := single()
	tracker := New()
	tracker.SetLayout(layout)

	layout[0].Name = "changed"
	if got := tracker.Layout()[0].Name; got != "DP-1" {
		t.Fatalf("layout was not copied: %q", got)
	}
}
