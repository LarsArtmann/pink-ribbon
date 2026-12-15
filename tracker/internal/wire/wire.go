// Package wire defines the JSON lines exchanged between the tracker and
// the overlay.
package wire

import "github.com/LarsArtmann/pink-ribbon/tracker/internal/estimate"

// Probe modes tell the overlay how its input region must look.
const (
	// ProbeOff is no input region at all: every click passes through.
	ProbeOff = "off"
	// ProbeHole is an input region with a hole around the estimated
	// position. The overlay gains pointer focus only when the estimate is
	// wrong, which is how it reads the true position.
	ProbeHole = "hole"
	// ProbeFull is an input region over the whole output. It is used while
	// the position is unknown, so that the next pointer event delivers it.
	ProbeFull = "full"
)

// Pos is the tracker's report to the overlay.
type Pos struct {
	Type    string  `json:"type"`
	Seq     uint64  `json:"seq"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Output  string  `json:"output,omitempty"`
	Known   bool    `json:"known"`
	Speed   float64 `json:"speed"`
	Buttons int     `json:"buttons"`
	State   int     `json:"state"`
	Probe   string  `json:"probe"`
}

// Outputs is the overlay's report of the layout.
type Outputs struct {
	Type    string            `json:"type"`
	Outputs []estimate.Output `json:"outputs"`
}

// Fix is an exact position the overlay read while it had pointer focus.
type Fix struct {
	Type   string  `json:"type"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Output string  `json:"output,omitempty"`
}
