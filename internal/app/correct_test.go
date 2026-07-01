package app

import (
	"context"
	"testing"

	"github.com/jukben/cfuck/internal/claude"
	"github.com/jukben/cfuck/internal/config"
)

type fakeCorrector struct {
	cands  []string
	gotCtx claude.Context
	err    error
}

func (f *fakeCorrector) Correct(_ context.Context, c claude.Context) ([]string, error) {
	f.gotCtx = c
	return f.cands, f.err
}

type fakeCapturer struct{ out string }

func (f fakeCapturer) Capture(context.Context, string, string) (string, bool) {
	return f.out, f.out != ""
}

func TestCorrectHappyPath(t *testing.T) {
	fc := &fakeCorrector{cands: []string{"git push origin main", "git push -u origin main"}}
	d := Deps{
		Config:    config.Defaults(),
		Corrector: fc,
		Capturer:  fakeCapturer{out: "not a git command"},
		Select: func(cands []string, _ func(string) bool) (string, bool) {
			return cands[1], true // simulate cycling to 2nd
		},
	}
	got, ok, err := Correct(context.Background(), d, Input{Shell: "zsh", Last: "git psh origin main", ExitCode: 1})
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	if got != "git push -u origin main" {
		t.Fatalf("chosen = %q", got)
	}
	if fc.gotCtx.Output != "not a git command" || fc.gotCtx.Command != "git psh origin main" {
		t.Fatalf("context not populated: %+v", fc.gotCtx)
	}
}

func TestCorrectNoCandidates(t *testing.T) {
	d := Deps{
		Config:    config.Defaults(),
		Corrector: &fakeCorrector{cands: nil},
		Capturer:  fakeCapturer{},
		Select:    func([]string, func(string) bool) (string, bool) { return "", true },
	}
	_, ok, err := Correct(context.Background(), d, Input{Last: "foo"})
	if err != nil || ok {
		t.Fatalf("expected no-op: ok=%v err=%v", ok, err)
	}
}
