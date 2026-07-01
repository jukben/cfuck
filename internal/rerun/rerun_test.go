package rerun

import (
	"context"
	"testing"
	"time"

	"github.com/jukben/cfuck/internal/run"
	"github.com/jukben/cfuck/internal/safety"
)

type fakeRunner struct {
	res    run.Result
	called bool
}

func (f *fakeRunner) Run(context.Context, string, ...string) (run.Result, error) {
	return run.Result{}, nil
}
func (f *fakeRunner) RunShell(context.Context, string, string) (run.Result, error) {
	f.called = true
	return f.res, nil
}

func newMatcher(t *testing.T) *safety.Matcher {
	m, err := safety.New([]string{`\brm\b`}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestCaptureReturnsStderr(t *testing.T) {
	fr := &fakeRunner{res: run.Result{Stderr: "boom", Stdout: "ignored"}}
	c := Capturer{Runner: fr, Matcher: newMatcher(t), Timeout: time.Second}
	out, ran := c.Capture(context.Background(), "zsh", "git psh")
	if !ran || out != "boom" {
		t.Fatalf("out=%q ran=%v", out, ran)
	}
}

func TestCaptureDeniedDoesNotRun(t *testing.T) {
	fr := &fakeRunner{}
	c := Capturer{Runner: fr, Matcher: newMatcher(t), Timeout: time.Second}
	out, ran := c.Capture(context.Background(), "zsh", "rm -rf /")
	if ran || out != "" || fr.called {
		t.Fatalf("denied command was re-run: called=%v", fr.called)
	}
}
