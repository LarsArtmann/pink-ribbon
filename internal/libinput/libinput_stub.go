//go:build !(linux && cgo && libinput)

// Package libinput is the cgo-less stub: without cgo (or off Linux) the
// tracker cannot read libinput, so every entry point answers ErrNoCGO. The
// real implementation is libinput.go, selected by "//go:build linux && cgo".
// The stub exists so that go build, go vet and the linters run on a machine
// without the libinput and libudev development headers; the flake and the
// NixOS module always build with cgo.
package libinput

import (
	"context"
	"errors"
)

// ErrNoCGO reports a build without cgo.
var ErrNoCGO = errors.New("built without cgo: libinput is unavailable, build with CGO_ENABLED=1 against libinput")

// EventType names the pointer events a caller can integrate.
type EventType int

const (
	// Motion is a relative pointer delta.
	Motion EventType = iota
	// MotionAbsolute is a position the tracker cannot integrate.
	MotionAbsolute
	// Button is a pointer button state change.
	Button
)

// Event is one pointer event.
type Event struct {
	Type   EventType
	DX     float64
	DY     float64
	Code   uint32
	Down   bool
	Device string
}

// Seat would be a libinput context bound to a udev seat.
type Seat struct{}

// Open always fails without cgo.
func Open(seat string) (*Seat, error) {
	_ = seat

	return nil, ErrNoCGO
}

// Close is a no-op without cgo.
func (s *Seat) Close() error {
	_ = s

	return nil
}

// Run always fails without cgo.
func (s *Seat) Run(ctx context.Context, fn func(Event)) error {
	_ = s
	_ = ctx
	_ = fn

	return ErrNoCGO
}

// DeviceNames returns nothing without cgo.
func (s *Seat) DeviceNames() ([]string, error) {
	_ = s

	return nil, ErrNoCGO
}
