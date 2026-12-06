package instant

import (
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// The one that ran first is chosen only when that's clear: first by
// runMargin, soon after letting go, and every thread of theirs watched.
func TestFirstToRun(t *testing.T) {
	const us = time.Microsecond
	watch := func(ran ...time.Duration) *runWatch {
		rw := &runWatch{}
		for i, r := range ran {
			rw.threads = append(rw.threads, Thread{PID: uint32(10 * (i + 1)), TID: uint32(i + 1)})
			rw.h = append(rw.h, windows.InvalidHandle)
			rw.base = append(rw.base, 0)
			rw.ran = append(rw.ran, r)
		}
		return rw
	}
	for _, c := range []struct {
		name string
		rw   *runWatch
		pids []uint32
		want uint32
	}{
		{"the reader, then OneDrive", watch(50*us, 200*us), []uint32{10, 20}, 10},
		{"either order", watch(250*us, 40*us), []uint32{10, 20}, 20},
		{"too close together", watch(50*us, 80*us), []uint32{10, 20}, 0},
		{"first too late", watch(2*time.Millisecond, 3*time.Millisecond), []uint32{10, 20}, 0},
		{"only one ran", watch(60*us, -1), []uint32{10, 20}, 10},
		{"nobody ran", watch(-1, -1), []uint32{10, 20}, 0},
		{"a thread that didn't wake doesn't count", watch(60*us, 70*us, 300*us), []uint32{10, 30}, 10},
	} {
		if got := c.rw.first(c.pids); got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
	// One that couldn't be watched: can't tell.
	rw := watch(50*us, 200*us)
	rw.h[1] = 0
	if got := rw.first([]uint32{10, 20}); got != 0 {
		t.Errorf("unwatched thread: %d, want 0", got)
	}
	// Two threads of one program: its earliest counts.
	rw = watch(300*us, 200*us, 40*us)
	rw.threads[2].PID = 20
	if got := rw.first([]uint32{10, 20}); got != 20 {
		t.Errorf("two threads: %d, want 20", got)
	}
}
