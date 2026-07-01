package ui

import (
	"fmt"
	"io"
	"sync"
	"time"
)

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func spinnerFrame(i int) string {
	return spinnerFrames[i%len(spinnerFrames)]
}

func writeFrame(w io.Writer, frame, msg string) {
	fmt.Fprintf(w, "\r%s %s", frame, msg)
}

func clearSpinner(w io.Writer) {
	fmt.Fprint(w, "\r\033[K")
}

// Spinner animates a single-line "working" indicator on w until Stop is
// called. w MUST NOT be stdout — the shell shim captures stdout as the
// command to run; use /dev/tty (or a nil writer for a no-op).
type Spinner struct {
	w        io.Writer
	msg      string
	interval time.Duration
	stop     chan struct{}
	done     chan struct{}
	once     sync.Once
}

func NewSpinner(w io.Writer, msg string) *Spinner {
	return &Spinner{w: w, msg: msg, interval: 80 * time.Millisecond}
}

// Start begins animating on a background goroutine. No-op if the writer is
// nil, so callers need not special-case non-interactive environments.
func (s *Spinner) Start() {
	if s == nil || s.w == nil {
		return
	}
	s.stop = make(chan struct{})
	s.done = make(chan struct{})
	go func() {
		defer close(s.done)
		i := 0
		writeFrame(s.w, spinnerFrame(i), s.msg) // draw immediately
		t := time.NewTicker(s.interval)
		defer t.Stop()
		for {
			select {
			case <-s.stop:
				return
			case <-t.C:
				i++
				writeFrame(s.w, spinnerFrame(i), s.msg)
			}
		}
	}()
}

// Stop halts the animation, waits for the goroutine to exit, and clears the
// line. Safe to call once; guarded against a nil/never-started spinner.
func (s *Spinner) Stop() {
	if s == nil || s.w == nil || s.stop == nil {
		return
	}
	s.once.Do(func() {
		close(s.stop)
		<-s.done
		clearSpinner(s.w)
	})
}
