// Package app wires the correction pipeline together: capture output, ask
// claude, let the user pick.
package app

import (
	"context"

	"github.com/jukben/cfuck/internal/claude"
	"github.com/jukben/cfuck/internal/config"
)

type Capturer interface {
	Capture(ctx context.Context, shell, line string) (string, bool)
}

// Progress is an optional "working" indicator shown while cfuck re-runs the
// command and waits on the (slow) claude call. Stopped before the menu draws.
type Progress interface {
	Start()
	Stop()
}

type Input struct {
	Shell    string
	Last     string
	ExitCode int
	Cwd      string
}

type Deps struct {
	Config      config.Config
	Corrector   claude.Corrector
	Capturer    Capturer
	NeedConfirm func(string) bool
	Select      func(cands []string, needConfirm func(string) bool) (string, bool)
	Progress    Progress
}

// Correct returns (chosenCommand, accepted, error). accepted is false when
// there is no suggestion or the user aborts.
func Correct(ctx context.Context, d Deps, in Input) (string, bool, error) {
	if d.Progress != nil {
		d.Progress.Start()
	}
	output, _ := d.Capturer.Capture(ctx, in.Shell, in.Last)
	cands, err := d.Corrector.Correct(ctx, claude.Context{
		Shell:    in.Shell,
		Cwd:      in.Cwd,
		Command:  in.Last,
		ExitCode: in.ExitCode,
		Output:   output,
		Max:      d.Config.MaxCandidates,
	})
	if d.Progress != nil {
		d.Progress.Stop() // clear the spinner before any output or the menu
	}
	if err != nil {
		return "", false, err
	}
	if len(cands) == 0 {
		return "", false, nil
	}
	chosen, ok := d.Select(cands, d.NeedConfirm)
	return chosen, ok, nil
}
