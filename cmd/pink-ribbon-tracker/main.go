// Command pink-ribbon-tracker reports the pointer position to the pink
// ribbon overlay.
//
// It reads the pointer through libinput, integrates the deltas the way the
// compositor does, and writes one JSON line per change to stdout. The overlay
// answers with the output layout and with exact positions it read while it
// had pointer focus. The overlay owns this process: when its stdin closes,
// the tracker exits.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"

	"github.com/LarsArtmann/pink-ribbon/internal/app"
	"github.com/LarsArtmann/pink-ribbon/internal/libinput"
	"github.com/LarsArtmann/pink-ribbon/internal/policy"
)

const (
	// eventBuffer is how many pointer events may queue while the loop is
	// busy with a report.
	eventBuffer = 256

	// failureBuffer is one error for each source that can fail: the seat
	// and the overlay input.
	failureBuffer = 2

	// lineBuffer is how many overlay lines may queue behind the loop.
	lineBuffer = 64

	// scanStart is the overlay input scanner's initial buffer.
	scanStart = 64 * 1024

	// scanLimit is the longest overlay line the scanner accepts.
	scanLimit = 1024 * 1024

	// writeBuffer is the size of the buffered stdout writer.
	writeBuffer = 32 * 1024

	// clockTick is how often the report is refreshed without events, so a
	// clock window opens within one tick.
	clockTick = 20 * time.Millisecond
)

func main() {
	if err := run(os.Stdin, os.Stdout, os.Stderr, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "pink-ribbon-tracker: "+err.Error())
		os.Exit(1)
	}
}

type windowFlags []policy.Window

func (w *windowFlags) String() string {
	parts := make([]string, 0, len(*w))
	for _, window := range *w {
		parts = append(parts, window.String())
	}

	return strings.Join(parts, ",")
}

func (w *windowFlags) Set(value string) error {
	window, err := policy.ParseWindow(value)
	if err != nil {
		return fmt.Errorf("--window: %w", err)
	}

	*w = append(*w, window)

	return nil
}

// options is the command line in parsed form.
type options struct {
	seat      string
	fast      float64
	hold      time.Duration
	calm      time.Duration
	disarm    float64
	emitEvery time.Duration
	verbose   bool
	windows   []policy.Window
}

// parseOptions reads the command line. No --window means the default clock
// windows.
func parseOptions(stderr io.Writer, args []string) (options, error) {
	defaultSeat := os.Getenv("XDG_SEAT")
	if defaultSeat == "" {
		defaultSeat = "seat0"
	}

	flags := flag.NewFlagSet("pink-ribbon-tracker", flag.ContinueOnError)
	flags.SetOutput(stderr)

	parsed := options{}
	flags.StringVar(&parsed.seat, "seat", defaultSeat, "udev seat whose pointer devices are read")
	flags.Float64Var(
		&parsed.fast,
		"fast",
		policy.DefaultFastPxPerSecond,
		"pointer speed in pixels per second from which motion counts as fast",
	)
	flags.DurationVar(
		&parsed.hold,
		"hold",
		policy.DefaultHold,
		"how long the ribbon stays after the last fast sample",
	)
	flags.DurationVar(
		&parsed.calm,
		"calm",
		policy.DefaultCalm,
		"how long after the last fast sample a shown ribbon keeps its fast animation",
	)
	flags.Float64Var(
		&parsed.disarm,
		"disarm",
		app.DefaultDisarmPxPerSecond,
		"pointer speed from which the overlay must not probe",
	)
	flags.DurationVar(&parsed.emitEvery, "emit", app.DefaultEmitEvery, "minimum time between two position lines")
	flags.BoolVar(&parsed.verbose, "v", false, "log fixes and layout changes to stderr")
	flags.Var(
		(*windowFlags)(&parsed.windows),
		"window",
		"clock window HH:MM-HH:MM in which the ribbon is always shown; repeatable, none means the defaults 19:00-21:00 and 01:00-03:00",
	)

	if err := flags.Parse(args); err != nil {
		return options{}, fmt.Errorf("flags: %w", err)
	}

	if len(parsed.windows) == 0 {
		parsed.windows = policy.DefaultWindows()
	}

	return parsed, nil
}

func run(stdin io.Reader, stdout, stderr io.Writer, args []string) error {
	parsed, err := parseOptions(stderr, args)
	if err != nil {
		return err
	}

	logger := log.New(stderr, "", 0)

	var diag func(string, ...any)
	if parsed.verbose {
		diag = logger.Printf
	} else {
		diag = func(string, ...any) {}
	}

	tracker := app.New(app.Config{
		Policy: policy.Config{
			Windows:         parsed.windows,
			FastPxPerSecond: parsed.fast,
			Hold:            parsed.hold,
			Calm:            parsed.calm,
		},
		DisarmPxPerSecond: parsed.disarm,
		EmitEvery:         parsed.emitEvery,
		Log:               diag,
	})

	seat, err := libinput.Open(parsed.seat)
	if err != nil {
		return fmt.Errorf("open seat %q: %w", parsed.seat, err)
	}
	defer func() { note("closing the seat", seat.Close(), stderr) }()

	tracker.Devices(seat)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	events := make(chan libinput.Event, eventBuffer)

	failures := make(chan error, failureBuffer)
	go func() {
		failures <- seat.Run(ctx, func(event libinput.Event) {
			select {
			case events <- event:
			case <-ctx.Done():
			}
		})
	}()

	return serve(ctx, cancel, tracker, stdin, stdout, logger,
		func(err error) { note("writing to the overlay", err, stderr) },
		events, failures, parsed.emitEvery)
}

// overlayOut writes report lines to the overlay's buffered stdout, notes the
// first failure, and cancels the job when the overlay's pipe fails.
type overlayOut struct {
	w      *bufio.Writer
	cancel context.CancelFunc
	note   func(err error)
	noted  bool
}

// fail notes the first output failure and cancels the job: the loop must not
// keep writing into a dead pipe, nor flood stderr with the same broken pipe
// on every line.
func (o *overlayOut) fail(err error) {
	if o.noted {
		return
	}

	o.noted = true
	o.note(err)
	o.cancel()
}

func (o *overlayOut) write(line string) {
	if line == "" {
		return
	}

	if _, err := o.w.WriteString(line + "\n"); err != nil {
		o.fail(err)

		return
	}

	if err := o.w.Flush(); err != nil {
		o.fail(err)
	}
}

// flush writes any lines still buffered and notes a failure, so the last
// position lines are not lost to an exit without a word.
func (o *overlayOut) flush() {
	if err := o.w.Flush(); err != nil {
		o.fail(err)
	}
}

// serve runs the tracker loop: it reads overlay lines from stdin, applies
// pointer events from events, and writes every changed report to out. It
// returns when ctx ends, a source fails, or stdin closes; cancel stops the
// seat's event pump when a write fails.
func serve(
	ctx context.Context,
	cancel context.CancelFunc,
	tracker *app.App,
	stdin io.Reader,
	stdout io.Writer,
	logger *log.Logger,
	noteOutput func(err error),
	events <-chan libinput.Event,
	failures chan error,
	emitEvery time.Duration,
) error {
	lines := make(chan []byte, lineBuffer)

	go readLines(ctx, cancel, stdin, lines, failures)

	out := &overlayOut{
		w:      bufio.NewWriterSize(stdout, writeBuffer),
		cancel: cancel,
		note:   noteOutput,
	}
	defer out.flush()

	loop := &reportLoop{
		tracker:   tracker,
		out:       out,
		emitEvery: emitEvery,
	}

	clock := time.NewTicker(clockTick)
	defer clock.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-failures:
			return err
		case event := <-events:
			tracker.Event(event, time.Now())
		case line, ok := <-lines:
			if !ok {
				return nil
			}

			fixed, err := tracker.Line(line, time.Now())
			if err != nil {
				logger.Print(err)
			}

			if fixed {
				line, _ := tracker.Sync(time.Now(), true)
				loop.out.write(line)

				continue
			}
		case <-loop.emit:
			loop.emit = nil
		case <-clock.C:
		}

		loop.sync(time.Now())
	}
}

// reportLoop folds report writing and the emit timer: a changed report goes
// out at once when forced, else at the emit interval, and a held-back
// report arms the timer.
type reportLoop struct {
	tracker   *app.App
	out       *overlayOut
	emitEvery time.Duration
	emit      <-chan time.Time
}

// sync writes the report that is due at now, if any.
func (l *reportLoop) sync(now time.Time) {
	line, pending := l.tracker.Sync(now, false)
	if line != "" {
		l.out.write(line)
	} else if pending && l.emit == nil {
		l.emit = time.After(l.emitEvery)
	}
}

// readLines copies stdin into lines until it closes, then cancels: the
// overlay is gone, and so is this job. A read error is reported as a failure.
func readLines(
	ctx context.Context,
	cancel context.CancelFunc,
	stdin io.Reader,
	lines chan<- []byte,
	failures chan<- error,
) {
	scanner := bufio.NewScanner(stdin)
	scanner.Buffer(make([]byte, 0, scanStart), scanLimit)

	for scanner.Scan() {
		select {
		case lines <- append([]byte(nil), scanner.Bytes()...):
		case <-ctx.Done():
			return
		}
	}

	if err := scanner.Err(); err != nil {
		failures <- fmt.Errorf("overlay input: %w", err)

		return
	}

	cancel()
}

// note reports a failed cleanup step on stderr. The failure is not fatal:
// the process is on its way out, but losing the diagnostics would hide it.
func note(what string, err error, stderr io.Writer) {
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "pink-ribbon: %s: %v\n", what, err)
	}
}
