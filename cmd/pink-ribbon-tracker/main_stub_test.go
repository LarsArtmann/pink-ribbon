//go:build !(linux && cgo && libinput)

// Stub-build tests: the real libinput Open succeeds for a seat that does
// not exist, so the seat-refusal path only exists in the stub.

package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/LarsArtmann/pink-ribbon/internal/libinput"
)

func TestRunRejectsASeatWithoutCGO(t *testing.T) {
	t.Parallel()

	err := run(&bytes.Buffer{}, &bytes.Buffer{}, &bytes.Buffer{}, []string{"--seat", "seat1"})
	if err == nil {
		t.Fatal("run with a seat must fail in a stub build")
	}

	if !strings.Contains(err.Error(), "seat1") || !errors.Is(err, libinput.ErrNoCGO) {
		t.Fatalf("run error = %v, want the seat name wrapped around ErrNoCGO", err)
	}
}
