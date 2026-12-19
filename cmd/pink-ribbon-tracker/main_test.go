package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LarsArtmann/pink-ribbon/internal/app"
	"github.com/LarsArtmann/pink-ribbon/internal/libinput"
)

// Static errors, so the tests never build dynamic ones.
var (
	errOverlayGone  = errors.New("the overlay's pipe is gone")
	errOverlayInput = errors.New("the overlay's input is broken")
	errCloseSeat    = errors.New("device busy")
)

// lockedBuffer is a bytes.Buffer the tests may poll while the serve
// goroutine writes it; the race detector requires the lock.
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()

	return l.b.String()
}

func (l *lockedBuffer) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()

	return l.b.Len()
}

// pollable is the stdout surface waitFor inspects.
type pollable interface {
	String() string
}

func TestParseOptionsDefaults(t *testing.T) {
	t.Parallel()

	parsed, err := parseOptions(&bytes.Buffer{}, nil)
	if err != nil {
		t.Fatalf("defaults: %v", err)
	}

	if len(parsed.windows) != 2 {
		t.Fatalf("no --window must mean the two default windows, got %v", parsed.windows)
	}

	if parsed.windows[0].String() != "19:00-21:00" || parsed.windows[1].String() != "01:00-03:00" {
		t.Fatalf("unexpected default windows %v", parsed.windows)
	}

	if parsed.seat != "seat0" || parsed.fast != 1400 || parsed.hold != 600*time.Millisecond ||
		parsed.calm != 400*time.Millisecond {
		t.Fatalf("unexpected defaults %+v", parsed)
	}
}

func TestParseOptionsCustom(t *testing.T) {
	t.Parallel()

	parsed, err := parseOptions(&bytes.Buffer{}, []string{
		"--fast", "900", "--hold", "1.5s", "--calm", "250ms", "--disarm", "700",
		"--window", "17:00-18:00", "-window", "03:30-04:00", "-v", "-seat", "seat1",
	})
	if err != nil {
		t.Fatalf("custom: %v", err)
	}

	if parsed.fast != 900 || parsed.hold != 1500*time.Millisecond || parsed.calm != 250*time.Millisecond ||
		parsed.disarm != 700 {
		t.Fatalf("custom values not applied: %+v", parsed)
	}

	if len(parsed.windows) != 2 || parsed.windows[0].String() != "17:00-18:00" ||
		parsed.windows[1].String() != "03:30-04:00" {
		t.Fatalf("windows not applied: %v", parsed.windows)
	}

	if !parsed.verbose || parsed.seat != "seat1" {
		t.Fatalf("verbose or seat not applied: %+v", parsed)
	}
}

func TestParseOptionsRejectsBadInput(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{
		{"--window", "25:00-26:00"},
		{"--hold", "soon"},
		{"--fast", "quick"},
		{"--no-such-flag"},
	} {
		if _, err := parseOptions(&bytes.Buffer{}, args); err == nil {
			t.Errorf("%v must be refused", args)
		}
	}
}

// failingWriter fails every write, as an overlay whose pipe has gone away.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errOverlayGone
}

// failingReader fails every read, as a broken overlay input would.
type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errOverlayInput
}

func TestNoteReportsOnlyFailures(t *testing.T) {
	t.Parallel()

	var stderr bytes.Buffer
	note("closing the seat", errCloseSeat, &stderr)

	got := stderr.String()
	if !strings.Contains(got, "closing the seat") || !strings.Contains(got, "device busy") {
		t.Fatalf("note wrote %q, want the step and the cause", got)
	}

	note("flushing the output", nil, &stderr)
	note("writing to the overlay", errOverlayGone, &stderr)

	got = stderr.String()
	if !strings.Contains(got, "writing to the overlay") || !strings.Contains(got, "the overlay's pipe is gone") {
		t.Fatalf("note wrote %q, want the step and the cause", got)
	}

	if lines := strings.Count(got, "\n"); lines != 2 {
		t.Fatalf("two failures over three notes: %d line(s)", lines)
	}
}

func TestOverlayOutNotesOnceAndCancels(t *testing.T) {
	t.Parallel()

	cancelled := false
	notes := 0

	out := &overlayOut{
		w:      bufio.NewWriterSize(failingWriter{}, writeBuffer),
		cancel: func() { cancelled = true },
		note:   func(err error) { notes++ },
	}

	out.write(`{"type":"pos"}`)
	out.write(`{"type":"pos"}`)
	out.flush()

	if !cancelled {
		t.Fatal("a failing output did not cancel the job")
	}

	if notes != 1 {
		t.Fatalf("a failing output was noted %d times, want one note", notes)
	}
}

func TestServeWritesTheFixedPosition(t *testing.T) {
	t.Parallel()

	tracker := app.New(app.Config{})
	stdin := bytes.NewBufferString(`{"type":"fix","x":10,"y":20}` + "\n")
	stdout := &lockedBuffer{}
	stderr := &lockedBuffer{}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- serve(
			ctx, cancel, tracker, stdin, stdout, log.New(stderr, "", 0),
			func(err error) { note("writing to the overlay", err, stderr) },
			nil, nil, app.DefaultEmitEvery,
		)
	}()

	waitFor(t, stdout, `"known":true`, "the fix report")

	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve returned %v, want nil on cancel", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("serve did not return after cancel")
	}

	if t.Failed() {
		t.Logf("stderr: %q", stderr.String())
	}
}

// waitFor polls stdout for want for up to two seconds, so the tests follow
// the loop's real timing instead of sleeping fixed amounts.
func waitFor(t *testing.T, stdout pollable, want, what string) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(stdout.String(), want) {
			return
		}

		time.Sleep(time.Millisecond)
	}

	t.Fatalf("%s never appeared within the deadline, stdout = %q", what, stdout.String())
}

func TestServeEmitsTheHeldBackReport(t *testing.T) {
	t.Parallel()

	tracker := app.New(app.Config{})
	pr, pw := io.Pipe()
	stdout := &lockedBuffer{}
	stderr := &lockedBuffer{}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	events := make(chan libinput.Event, 1)

	done := make(chan error, 1)
	go func() {
		done <- serve(
			ctx, cancel, tracker, pr, stdout, log.New(stderr, "", 0),
			func(err error) { note("writing to the overlay", err, stderr) },
			events, nil, 60*time.Millisecond,
		)
	}()

	if _, err := pw.Write(
		[]byte(`{"type":"outputs","outputs":[{"name":"DP-1","x":0,"y":0,"width":3072,"height":1728}]}` + "\n" +
			`{"type":"fix","x":10,"y":20}` + "\n"),
	); err != nil {
		t.Fatalf("write the overlay lines: %v", err)
	}

	waitFor(t, stdout, `"known":true`, "the fix report")

	events <- libinput.Event{Type: libinput.Motion, DX: 30, DY: 0}

	waitFor(t, stdout, `"x":40`, "the held-back report after the emit timer")

	cancel()

	_ = pw.Close()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve returned %v, want nil on cancel", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("serve did not return after cancel")
	}

	if t.Failed() {
		t.Logf("stderr: %q", stderr.String())
	}
}

func TestServeStopsWhenTheOutputFails(t *testing.T) {
	t.Parallel()

	tracker := app.New(app.Config{})
	stdin := bytes.NewBufferString(`{"type":"fix","x":1,"y":2}` + "\n")
	stderr := &lockedBuffer{}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- serve(
			ctx, cancel, tracker, stdin, failingWriter{}, log.New(stderr, "", 0),
			func(err error) { note("writing to the overlay", err, stderr) },
			nil, nil, app.DefaultEmitEvery,
		)
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve returned %v, want nil when the output fails", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("serve kept running after the output failed")
	}

	if got := stderr.String(); strings.Count(got, "\n") != 1 ||
		!strings.Contains(got, "writing to the overlay") ||
		!strings.Contains(got, "the overlay's pipe is gone") {
		t.Fatalf("a failing output wrote %q, want exactly one note with the cause", got)
	}
}

func TestReadLinesReportsReadErrors(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	lines := make(chan []byte, lineBuffer)
	failures := make(chan error, 1)

	go readLines(ctx, cancel, failingReader{}, lines, failures)

	select {
	case err := <-failures:
		if !strings.Contains(err.Error(), "overlay input") || !strings.Contains(err.Error(), "broken") {
			t.Fatalf("failure = %v, want the overlay input note and the cause", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("a failing overlay input produced no failure")
	}
}

func TestReadLinesCancelsWhenTheOverlayLeaves(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	lines := make(chan []byte, lineBuffer)
	failures := make(chan error, 1)

	go readLines(ctx, cancel, &bytes.Buffer{}, lines, failures)

	select {
	case <-ctx.Done():
	case err := <-failures:
		t.Fatalf("a clean end of input reported %v", err)
	case <-time.After(2 * time.Second):
		t.Fatal("a closed overlay input did not end the job")
	}
}
