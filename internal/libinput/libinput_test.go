//go:build linux && cgo && libinput

package libinput

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestOpenAndRun binds the seat, lists its devices and ends a run by closing
// the seat. Reading devices needs access to /dev/input, so the test skips
// in a sandbox that has none.
func TestOpenAndRun(t *testing.T) {
	if _, err := os.Stat("/dev/input"); err != nil {
		t.Skip("skipping in a sandbox without /dev/input")
	}
	seat, err := Open("seat0")
	if err != nil {
		t.Skipf("cannot open the seat here: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- seat.Run(context.Background(), func(Event) {}) }()

	// Run registers its done channel first thing; wait for it so that the
	// close below hits a running loop and not one that has not started.
	deadline := time.Now().Add(5 * time.Second)
	for {
		seat.mu.Lock()
		started := seat.done != nil
		seat.mu.Unlock()
		if started {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("run did not start")
		}
		time.Sleep(5 * time.Millisecond)
	}

	names, err := seat.DeviceNames()
	if err != nil {
		t.Fatalf("device names: %v", err)
	}
	t.Logf("devices on the seat: %d", len(names))

	if err := seat.Close(); err != nil {
		t.Fatalf("close returned %v", err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("run ended with %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("run did not end after close")
	}
}

// TestOpenEmptySeat binds a seat that no device belongs to and lists nothing.
// Creating the context alone does not fail: libinput only refuses a missing
// udev, an unknown seat id simply has no devices.
func TestOpenEmptySeat(t *testing.T) {
	if _, err := os.Stat("/dev/input"); err != nil {
		t.Skip("skipping in a sandbox without /dev/input")
	}
	seat, err := Open("pink-ribbon-no-such-seat")
	if err != nil {
		t.Fatalf("open returned %v", err)
	}
	defer seat.Close()
	names, err := seat.DeviceNames()
	if err != nil {
		t.Fatalf("device names: %v", err)
	}
	if len(names) != 0 {
		t.Fatalf("a seat without devices listed %v", names)
	}
}
