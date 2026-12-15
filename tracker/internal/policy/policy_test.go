package policy

import (
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

func at(hour, minute, second, nanos int) time.Time {
	tz := time.FixedZone("POLICYTEST", 0)
	return time.Date(2026, 12, 15, hour, minute, second, nanos, tz)
}

func clock(t time.Time) string { return t.Format("15:04:05.999999999") }

func stateName(s State) string {
	switch s {
	case Hidden:
		return "Hidden"
	case Idle:
		return "Idle"
	case Flutter:
		return "Flutter"
	default:
		return "State(" + strconv.Itoa(int(s)) + ")"
	}
}

func motionConfig() Config {
	return Config{
		FastPxPerSecond: 1000,
		Hold:            600 * time.Millisecond,
		Calm:            400 * time.Millisecond,
	}
}

func windowConfig() Config {
	cfg := motionConfig()
	cfg.Windows = []Window{{Start: 1140, End: 1260}}
	return cfg
}

type observeStep struct {
	speed  float64
	offset time.Duration
	want   State
}

func runSteps(t *testing.T, tr *Tracker, base time.Time, steps []observeStep) {
	t.Helper()
	for i, s := range steps {
		now := base.Add(s.offset)
		if got := tr.Observe(s.speed, now); got != s.want {
			t.Errorf("step %d Observe(%v, %s) = %s, want %s", i, s.speed, clock(now), stateName(got), stateName(s.want))
		}
	}
}

func TestStateOrdering(t *testing.T) {
	if Hidden != 0 || Idle != 1 || Flutter != 2 {
		t.Fatalf("const order changed: Hidden=%d Idle=%d Flutter=%d", Hidden, Idle, Flutter)
	}
}

func TestParseWindow(t *testing.T) {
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
			if got := tc.win.Contains(tc.now); got != tc.want {
				t.Errorf("(%+v).Contains(%s) = %v, want %v", tc.win, clock(tc.now), got, tc.want)
			}
		})
	}
}

func TestDefaultWindows(t *testing.T) {
	want := []Window{{Start: 1140, End: 1260}, {Start: 60, End: 180}}
	if got := DefaultWindows(); !reflect.DeepEqual(got, want) {
		t.Errorf("DefaultWindows() = %+v, want %+v", got, want)
	}
}

func TestTrackerInWindow(t *testing.T) {
	tr := New(Config{Windows: DefaultWindows()})
	cases := []struct {
		now  time.Time
		want bool
	}{
		{at(19, 30, 0, 0), true},
		{at(20, 59, 59, 999999999), true},
		{at(21, 0, 0, 0), false},
		{at(1, 30, 0, 0), true},
		{at(0, 59, 0, 0), false},
		{at(3, 0, 0, 0), false},
		{at(12, 0, 0, 0), false},
	}
	for _, tc := range cases {
		if got := tr.InWindow(tc.now); got != tc.want {
			t.Errorf("InWindow(%s) = %v, want %v", clock(tc.now), got, tc.want)
		}
	}
	if New(Config{}).InWindow(at(19, 30, 0, 0)) {
		t.Error("InWindow with no windows = true, want false")
	}
}

func TestNewNormalisesConfig(t *testing.T) {
	defaults := Config{
		FastPxPerSecond: 1400,
		Hold:            600 * time.Millisecond,
		Calm:            400 * time.Millisecond,
	}
	cases := []struct {
		name string
		in   Config
		want Config
	}{
		{"zero config takes all defaults", Config{}, defaults},
		{"negative values take defaults", Config{FastPxPerSecond: -3, Hold: -time.Second, Calm: -1}, defaults},
		{"NaN threshold takes default", Config{FastPxPerSecond: math.NaN()}, defaults},
		{"positive values are kept", Config{
			Windows:         []Window{{Start: 1140, End: 1260}},
			FastPxPerSecond: 800,
			Hold:            time.Second,
			Calm:            2 * time.Second,
		}, Config{
			Windows:         []Window{{Start: 1140, End: 1260}},
			FastPxPerSecond: 800,
			Hold:            time.Second,
			Calm:            2 * time.Second,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := New(tc.in).Config(); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Config() = %+v, want %+v", got, tc.want)
			}
		})
	}

	tr := New(Config{FastPxPerSecond: 0})
	base := at(12, 0, 0, 0)
	if got := tr.Observe(1399.9, base); got != Hidden {
		t.Errorf("Observe(1399.9) with defaulted threshold = %s, want Hidden", stateName(got))
	}
	if got := tr.Observe(1400, base.Add(time.Millisecond)); got != Flutter {
		t.Errorf("Observe(1400) with defaulted threshold = %s, want Flutter", stateName(got))
	}
}

func TestObserve(t *testing.T) {
	cases := []struct {
		name  string
		cfg   Config
		base  time.Time
		steps []observeStep
	}{
		{
			name: "slow sample alone stays hidden",
			cfg:  motionConfig(),
			base: at(12, 0, 0, 0),
			steps: []observeStep{
				{0, 0, Hidden},
				{0, time.Second, Hidden},
			},
		},
		{
			name:  "fast sample flutters immediately",
			cfg:   motionConfig(),
			base:  at(12, 0, 0, 0),
			steps: []observeStep{{2000, 0, Flutter}},
		},
		{
			name:  "speed at the threshold is fast",
			cfg:   motionConfig(),
			base:  at(12, 0, 0, 0),
			steps: []observeStep{{1000, 0, Flutter}},
		},
		{
			name:  "speed just below the threshold is not fast",
			cfg:   motionConfig(),
			base:  at(12, 0, 0, 0),
			steps: []observeStep{{999.999, 0, Hidden}},
		},
		{
			name:  "NaN speed counts as zero",
			cfg:   motionConfig(),
			base:  at(12, 0, 0, 0),
			steps: []observeStep{{math.NaN(), 0, Hidden}},
		},
		{
			name: "calm and hold expiry boundaries",
			cfg:  motionConfig(),
			base: at(12, 0, 0, 0),
			steps: []observeStep{
				{2000, 0, Flutter},
				{0, 200 * time.Millisecond, Flutter},
				{0, 400 * time.Millisecond, Flutter},
				{0, 400*time.Millisecond + time.Nanosecond, Idle},
				{0, 600 * time.Millisecond, Idle},
				{0, 600*time.Millisecond + time.Nanosecond, Hidden},
			},
		},
		{
			name: "slow samples do not refresh the hold",
			cfg:  motionConfig(),
			base: at(12, 0, 0, 0),
			steps: []observeStep{
				{2000, 0, Flutter},
				{0, 100 * time.Millisecond, Flutter},
				{0, 700 * time.Millisecond, Hidden},
			},
		},
		{
			name: "a later fast sample extends the hold",
			cfg:  motionConfig(),
			base: at(12, 0, 0, 0),
			steps: []observeStep{
				{2000, 0, Flutter},
				{2000, 10 * time.Second, Flutter},
				{0, 10*time.Second + 600*time.Millisecond, Idle},
				{0, 10*time.Second + 601*time.Millisecond, Hidden},
			},
		},
		{
			name: "clock window alone shows idle and never flutter",
			cfg:  windowConfig(),
			base: at(19, 0, 0, 0),
			steps: []observeStep{
				{0, 0, Idle},
				{0, 30 * time.Minute, Idle},
			},
		},
		{
			name: "fast motion flutters outside windows",
			cfg:  windowConfig(),
			base: at(12, 0, 0, 0),
			steps: []observeStep{
				{0, 0, Hidden},
				{2000, time.Millisecond, Flutter},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runSteps(t, New(tc.cfg), tc.base, tc.steps)
		})
	}
}

func TestMotionToClockHandover(t *testing.T) {
	tr := New(windowConfig())
	base := at(18, 59, 59, 0)
	runSteps(t, tr, base, []observeStep{
		{2000, 0, Flutter},
		{0, 100 * time.Millisecond, Flutter},
		{0, 500 * time.Millisecond, Idle},
		{0, 1100 * time.Millisecond, Idle},
		{0, 2*time.Hour + time.Second, Hidden},
	})
}

func TestObserveIsMonotonicInTime(t *testing.T) {
	tr := New(motionConfig())
	fast := at(12, 0, 10, 0)
	if got := tr.Observe(2000, fast); got != Flutter {
		t.Fatalf("Observe(2000, %s) = %s, want Flutter", clock(fast), stateName(got))
	}
	if got := tr.Observe(2000, fast.Add(-5*time.Second)); got != Hidden {
		t.Errorf("backwards sample at %s = %s, want Hidden", clock(fast.Add(-5*time.Second)), stateName(got))
	}
	if got := tr.Observe(0, fast.Add(-7*time.Second)); got != Hidden {
		t.Errorf("backwards sample at %s = %s, want Hidden", clock(fast.Add(-7*time.Second)), stateName(got))
	}
	for i := 1; i <= 100; i++ {
		now := fast.Add(-time.Duration(i) * time.Second)
		if got := tr.Observe(float64(i*10), now); got != Hidden {
			t.Errorf("backwards sample %d at %s = %s, want Hidden", i, clock(now), stateName(got))
		}
	}
	if got := tr.Observe(0, fast.Add(600*time.Millisecond)); got != Idle {
		t.Errorf("Observe(0, %s) = %s, want Idle, the dropped samples must not move the fast sample", clock(fast.Add(600*time.Millisecond)), stateName(got))
	}

	wtr := New(windowConfig())
	inWindow := at(20, 0, 0, 0)
	if got := wtr.Observe(2000, inWindow); got != Flutter {
		t.Fatalf("Observe(2000, %s) = %s, want Flutter", clock(inWindow), stateName(got))
	}
	if got := wtr.Observe(2000, at(19, 30, 0, 0)); got != Idle {
		t.Errorf("backwards sample inside a window = %s, want Idle", stateName(got))
	}
	if got := wtr.Observe(0, at(12, 0, 0, 0)); got != Hidden {
		t.Errorf("backwards sample outside windows = %s, want Hidden", stateName(got))
	}
	if got := wtr.Observe(2000, inWindow); got != Flutter {
		t.Errorf("equal timestamp after backwards samples = %s, want Flutter, only strictly earlier samples are dropped", stateName(got))
	}
}
