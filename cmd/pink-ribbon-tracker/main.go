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
		return err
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
	flags.Float64Var(&parsed.fast, "fast", 1400, "pointer speed in pixels per second from which motion counts as fast")
	flags.DurationVar(
		&parsed.hold,
		"hold",
		600*time.Millisecond,
		"how long the ribbon stays after the last fast sample",
	)
	flags.DurationVar(
		&parsed.calm,
		"calm",
		400*time.Millisecond,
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
		return options{}, err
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
		return err
	}
	defer func() {
		if closeErr := seat.Close(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "pink-ribbon: closing the seat: %v\n", closeErr)
		}
	}()

	tracker.Devices(seat)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	events := make(chan libinput.Event, 256)

	failures := make(chan error, 2)
	go func() {
		failures <- seat.Run(ctx, func(event libinput.Event) {
			select {
			case events <- event:
			case <-ctx.Done():
			}
		})
	}()

	lines := make(chan []byte, 64)

	go func() {
		scanner := bufio.NewScanner(stdin)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

		for scanner.Scan() {
			lines <- append([]byte(nil), scanner.Bytes()...)
		}

		if err := scanner.Err(); err != nil {
			failures <- fmt.Errorf("overlay input: %w", err)

			return
		}
		// The overlay closed its end: it is gone, and so is this job.
		cancel()
	}()

	out := bufio.NewWriterSize(stdout, 32*1024)
	defer func() {
		if flushErr := out.Flush(); flushErr != nil {
			fmt.Fprintf(os.Stderr, "pink-ribbon: flushing the output: %v\n", flushErr)
		}
	}()

	clock := time.NewTicker(20 * time.Millisecond)
	defer clock.Stop()

	var emit <-chan time.Time

	write := func(line string) {
		if line == "" {
			return
		}

		if _, err := out.WriteString(line + "\n"); err != nil {
			cancel()

			return
		}

		if err := out.Flush(); err != nil {
			cancel()
		}
	}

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
				write(line)

				continue
			}
		case <-emit:
			emit = nil
		case <-clock.C:
		}

		line, pending := tracker.Sync(time.Now(), false)
		if line != "" {
			write(line)
		} else if pending && emit == nil {
			emit = time.After(parsed.emitEvery)
		}
	}
}
