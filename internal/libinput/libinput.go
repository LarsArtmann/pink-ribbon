//go:build linux && cgo && libinput

// Package libinput reads pointer events through libinput's udev seat
// backend, the same backend a compositor uses, so that a tracker sees the
// same deltas at the same time.
package libinput

/*
#cgo pkg-config: libinput libudev
#include <libinput.h>
#include <libudev.h>
#include <errno.h>
#include <fcntl.h>
#include <poll.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

static int pink_open_restricted(const char *path, int flags, void *user_data) {
	int fd = open(path, flags);
	return fd < 0 ? -errno : fd;
}

static void pink_close_restricted(int fd, void *user_data) {
	close(fd);
}

static const struct libinput_interface pink_interface = {
	.open_restricted = pink_open_restricted,
	.close_restricted = pink_close_restricted,
};

// pink_open creates a libinput context on a udev seat. On success libinput
// owns the udev handle.
static struct libinput *pink_open(const char *seat, int *err) {
	struct udev *udev = udev_new();
	if (!udev) {
		*err = -ENOMEM;
		return NULL;
	}
	struct libinput *li = libinput_udev_create_context(&pink_interface, NULL, udev);
	if (!li) {
		udev_unref(udev);
		*err = -ENOMEM;
		return NULL;
	}
	*err = libinput_udev_assign_seat(li, seat);
	if (*err != 0) {
		libinput_unref(li);
		return NULL;
	}
	return li;
}

// pink_wait blocks until libinput has work or the wake fd is written. It
// returns 1 when libinput_dispatch must be called, 0 when woken, and -1 on
// a poll error, with the poll errno in *out_errno.
static int pink_wait(struct libinput *li, int wake_fd, int *out_errno) {
	for (;;) {
		struct pollfd fds[2];
		fds[0].fd = libinput_get_fd(li);
		fds[0].events = POLLIN;
		fds[0].revents = 0;
		fds[1].fd = wake_fd;
		fds[1].events = POLLIN;
		fds[1].revents = 0;
		int r = poll(fds, 2, -1);
		if (r < 0) {
			if (errno == EINTR) {
				continue;
			}
			*out_errno = errno;
			return -1;
		}
		if (fds[1].revents) {
			return 0;
		}
		return 1;
	}
}
*/
import "C"

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"
	"unsafe"
)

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

// Seat is a libinput context bound to a udev seat.
type Seat struct {
	li    *C.struct_libinput
	wakeR *os.File
	wakeW *os.File

	mu     sync.Mutex
	closed bool
	done   chan struct{}
}

// Open binds a libinput context to a udev seat, usually "seat0". Reading the
// devices needs the right to open them (membership of the input group).
func Open(seat string) (*Seat, error) {
	cSeat := C.CString(seat)
	defer C.free(unsafe.Pointer(cSeat))
	var errNo C.int
	li := C.pink_open(cSeat, &errNo)
	if li == nil {
		if errNo != 0 {
			return nil, fmt.Errorf("libinput on seat %q: %w", seat, cError(errNo))
		}
		return nil, fmt.Errorf("libinput on seat %q: out of memory", seat)
	}
	wakeR, wakeW, err := os.Pipe()
	if err != nil {
		C.libinput_unref(li)
		return nil, fmt.Errorf("libinput wake pipe: %w", err)
	}
	return &Seat{li: li, wakeR: wakeR, wakeW: wakeW}, nil
}

// Close releases the seat. It stops a running Run first.
func (s *Seat) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	done := s.done
	s.mu.Unlock()

	_, _ = s.wakeW.Write([]byte("q"))
	if done != nil {
		<-done
	}
	C.libinput_unref(s.li)
	_ = s.wakeR.Close()
	return s.wakeW.Close()
}

// Run reads events until ctx ends or Close is called, and hands each pointer
// event to fn from the calling goroutine.
func (s *Seat) Run(ctx context.Context, fn func(Event)) error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return errors.New("libinput: the seat is closed")
	}
	done := make(chan struct{})
	s.done = done
	s.mu.Unlock()
	defer close(done)

	for {
		var pollErr C.int
		switch r := C.pink_wait(s.li, C.int(s.wakeR.Fd()), &pollErr); r {
		case 0:
			drain(s.wakeR)
			s.mu.Lock()
			closed := s.closed
			s.mu.Unlock()
			if closed {
				return nil
			}
			select {
			case <-ctx.Done():
				return nil
			default:
			}
		case -1:
			return fmt.Errorf("libinput: poll failed: %w", cErrno(pollErr))
		}
		if err := s.dispatch(); err != nil {
			return err
		}
		for {
			ev := C.libinput_get_event(s.li)
			if ev == nil {
				break
			}
			if event, ok := convert(ev); ok {
				fn(event)
			}
			C.libinput_event_destroy(ev)
		}
	}
}

// DeviceNames lists the devices libinput attached to the seat, or the error
// that stopped the listing. It consumes the device-added events of the first
// dispatch, so it must run before Run.
func (s *Seat) DeviceNames() ([]string, error) {
	var names []string
	if err := s.dispatch(); err != nil {
		return nil, err
	}
	for {
		ev := C.libinput_get_event(s.li)
		if ev == nil {
			break
		}
		if C.libinput_event_get_type(ev) == C.LIBINPUT_EVENT_DEVICE_ADDED {
			names = append(names, C.GoString(C.libinput_device_get_name(C.libinput_event_get_device(ev))))
		}
		C.libinput_event_destroy(ev)
	}
	return names, nil
}

// dispatch drains libinput's internal queue into its event queue.
func (s *Seat) dispatch() error {
	if err := C.libinput_dispatch(s.li); err != 0 {
		return fmt.Errorf("libinput: dispatch failed: %w", cError(err))
	}

	return nil
}

func convert(ev *C.struct_libinput_event) (Event, bool) {
	var event Event
	switch C.libinput_event_get_type(ev) {
	case C.LIBINPUT_EVENT_POINTER_MOTION:
		pe := C.libinput_event_get_pointer_event(ev)
		event.Type = Motion
		event.DX = float64(C.libinput_event_pointer_get_dx_unaccelerated(pe))
		event.DY = float64(C.libinput_event_pointer_get_dy_unaccelerated(pe))
	case C.LIBINPUT_EVENT_POINTER_MOTION_ABSOLUTE:
		event.Type = MotionAbsolute
	case C.LIBINPUT_EVENT_POINTER_BUTTON:
		pe := C.libinput_event_get_pointer_event(ev)
		event.Type = Button
		event.Code = uint32(C.libinput_event_pointer_get_button(pe))
		event.Down = C.libinput_event_pointer_get_button_state(pe) == C.LIBINPUT_BUTTON_STATE_PRESSED
	default:
		return Event{}, false
	}
	device := C.libinput_event_get_device(ev)
	if device != nil {
		event.Device = C.GoString(C.libinput_device_get_name(device))
	}
	return event, true
}

// cErrno turns a positive errno into the message strerror names for it.
func cErrno(err C.int) error {
	return errors.New(C.GoString(C.strerror(err)))
}

// cError turns a negative errno, as libinput reports one, into the message
// strerror names for it.
func cError(err C.int) error {
	return cErrno(-err)
}

// drain empties the wake pipe without blocking, so that a stale wake byte
// cannot turn the next wait into a busy loop.
func drain(wakeR *os.File) {
	_ = wakeR.SetReadDeadline(time.Now())
	_, _ = wakeR.Read(make([]byte, 8))
	_ = wakeR.SetReadDeadline(time.Time{})
}
