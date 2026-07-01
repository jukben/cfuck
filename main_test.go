package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestDispatchVersion(t *testing.T) {
	var out bytes.Buffer
	code := dispatch([]string{"version"}, &out)
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if !strings.Contains(out.String(), "cfuck") {
		t.Fatalf("output %q does not contain %q", out.String(), "cfuck")
	}
}

func TestDispatchUnknown(t *testing.T) {
	var out bytes.Buffer
	if code := dispatch([]string{"bogus"}, &out); code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
}
