package ui

import (
	"bytes"
	"strings"
	"testing"
)

func TestSpinnerFrameCycles(t *testing.T) {
	if spinnerFrame(0) != spinnerFrames[0] {
		t.Fatalf("frame 0 = %q", spinnerFrame(0))
	}
	if spinnerFrame(len(spinnerFrames)) != spinnerFrames[0] {
		t.Fatalf("frame did not wrap: %q", spinnerFrame(len(spinnerFrames)))
	}
}

func TestWriteFrameAndClear(t *testing.T) {
	var b bytes.Buffer
	writeFrame(&b, "⠹", "asking claude…")
	if got := b.String(); got != "\r⠹ asking claude…" {
		t.Fatalf("writeFrame = %q", got)
	}
	b.Reset()
	clearSpinner(&b)
	if got := b.String(); got != "\r\033[K" {
		t.Fatalf("clearSpinner = %q", got)
	}
}

func TestSpinnerStartStopWritesAndClears(t *testing.T) {
	var b bytes.Buffer
	s := NewSpinner(&b, "working")
	s.Start()
	s.Stop()
	out := b.String()
	if !strings.Contains(out, "working") {
		t.Fatalf("expected a frame with the label, got %q", out)
	}
	if !strings.HasSuffix(out, "\r\033[K") {
		t.Fatalf("expected cleared line at end, got %q", out)
	}
}

func TestSpinnerNilWriterNoop(t *testing.T) {
	s := NewSpinner(nil, "x")
	s.Start()
	s.Stop() // must not panic
}
