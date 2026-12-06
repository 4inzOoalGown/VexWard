package instant

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Wer nach dem Loslassen zuerst läuft

var (
	kernel32                      = windows.NewLazySystemDLL("kernel32.dll")
	procQueryThreadCycleTime      = kernel32.NewProc("QueryThreadCycleTime")
	procQueryPerformanceCounter   = kernel32.NewProc("QueryPerformanceCounter")
	procQueryPerformanceFrequency = kernel32.NewProc("QueryPerformanceFrequency")
)

// qpc is the precise clock: Go's own steps by about half a millisecond on Windows.
func qpc() int64 {
	var c int64
	procQueryPerformanceCounter.Call(uintptr(unsafe.Pointer(&c)))
	return c
}

var qpcFreq = func() int64 {
	var f int64
	procQueryPerformanceFrequency.Call(uintptr(unsafe.Pointer(&f)))
	if f <= 0 {
		f = 1
	}
	return f
}()

func sinceQPC(t0 int64) time.Duration {
	d := qpc() - t0
	return time.Duration(d/qpcFreq)*time.Second + time.Duration(d%qpcFreq)*time.Second/time.Duration(qpcFreq)
}

const (
	// runMargin: the opener must have run at least this much before any
	// other program that woke, or it isn't clear enough to tell them apart.
	runMargin = 50 * time.Microsecond
	// runFirstWithin: letting go wakes the opener at once; a program that
	// first runs later than this is too late to say it was first.
	runFirstWithin = time.Millisecond
)

// runWatch notes, for the threads stuck at the open, when each first ran
// after VexWard let go. Letting go is what wakes the opener, so it runs at
// once; a program reacting to what the opener does next (OneDrive syncing
// the file it writes) can only run after it.
type runWatch struct {
	threads []Thread
	h       []windows.Handle // 0: couldn't be watched
	base    []uint64
	ran     []time.Duration // after letting go; -1: not seen running
}

func threadCycles(h windows.Handle) (uint64, bool) {
	var c uint64
	r, _, _ := procQueryThreadCycleTime.Call(uintptr(h), uintptr(unsafe.Pointer(&c)))
	return c, r != 0
}

// watchRuns opens the stuck threads and notes how far each has run so far.
// Called while the opener is still paused.
func watchRuns(stuck []Thread) *runWatch {
	rw := &runWatch{threads: stuck, h: make([]windows.Handle, len(stuck)),
		base: make([]uint64, len(stuck)), ran: make([]time.Duration, len(stuck))}
	for i, t := range stuck {
		rw.ran[i] = -1
		h, err := windows.OpenThread(windows.THREAD_QUERY_LIMITED_INFORMATION, false, t.TID)
		if err != nil {
			continue
		}
		c, ok := threadCycles(h)
		if !ok {
			windows.CloseHandle(h)
			continue
		}
		rw.h[i], rw.base[i] = h, c
	}
	return rw
}

// release lets go through let while watching, on a thread of its own and for
// up to d, which stuck thread runs when. Letting go itself takes a moment, so
// the watching starts before it. With a single CPU the watching would only
// hold the opener up: nothing is watched then.
func (rw *runWatch) release(let func(), d time.Duration) {
	if runtime.NumCPU() < 2 {
		for i, h := range rw.h {
			if h != 0 {
				windows.CloseHandle(h)
				rw.h[i] = 0
			}
		}
		let()
		return
	}
	t0 := qpc()
	ready, done := make(chan struct{}), make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)
		rw.follow(t0, d, ready)
	}()
	<-ready
	let()
	<-done
}

// follow watches, for up to d after t0, which thread runs when. It stops
// early once every thread was seen running; ready is closed after the first
// look.
func (rw *runWatch) follow(t0 int64, d time.Duration, ready chan struct{}) {
	first := true
	for {
		now := sinceQPC(t0)
		waiting := false
		for i, h := range rw.h {
			if h == 0 {
				waiting = true // can't be seen: wait the whole time
				continue
			}
			if rw.ran[i] >= 0 {
				continue
			}
			if c, ok := threadCycles(h); ok && c != rw.base[i] {
				rw.ran[i] = now
			} else {
				waiting = true
			}
		}
		if first {
			first = false
			close(ready)
		}
		if !waiting || now >= d {
			return
		}
	}
}

// times says when each of pids' threads first ran, for the log.
func (rw *runWatch) times(pids []uint32) string {
	var b strings.Builder
	for i, t := range rw.threads {
		if !slices.Contains(pids, t.PID) {
			continue
		}
		switch {
		case rw.h[i] == 0:
			fmt.Fprintf(&b, " %d/%d: not watched", t.PID, t.TID)
		case rw.ran[i] < 0:
			fmt.Fprintf(&b, " %d/%d: didn't run", t.PID, t.TID)
		default:
			fmt.Fprintf(&b, " %d/%d: %v", t.PID, t.TID, rw.ran[i])
		}
	}
	return strings.TrimSpace(b.String())
}

func (rw *runWatch) close() {
	for i, h := range rw.h {
		if h != 0 {
			windows.CloseHandle(h)
			rw.h[i] = windows.InvalidHandle // still "watched" for first
		}
	}
}

// first is the one of pids whose thread ran first after letting go, clearly
// (runMargin) before any other's and soon (runFirstWithin); 0 when that isn't
// certain: a thread of theirs couldn't be watched, or two ran too close.
func (rw *runWatch) first(pids []uint32) uint32 {
	at := map[uint32]time.Duration{}
	for _, p := range pids {
		at[p] = -1
	}
	watched := map[uint32]bool{}
	for i, t := range rw.threads {
		if _, ok := at[t.PID]; !ok {
			continue
		}
		if rw.h[i] == 0 {
			return 0
		}
		watched[t.PID] = true
		if r := rw.ran[i]; r >= 0 && (at[t.PID] < 0 || r < at[t.PID]) {
			at[t.PID] = r
		}
	}
	var best uint32
	bestAt := time.Duration(-1)
	for _, p := range pids {
		if !watched[p] {
			return 0
		}
		if a := at[p]; a >= 0 && (bestAt < 0 || a < bestAt) {
			best, bestAt = p, a
		}
	}
	if best == 0 || bestAt > runFirstWithin {
		return 0
	}
	for _, p := range pids {
		if p != best && at[p] >= 0 && at[p] < bestAt+runMargin {
			return 0
		}
	}
	return best
}
