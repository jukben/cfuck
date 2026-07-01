// Package rerun re-executes a failed command to capture its output, unless
// the command is judged too dangerous to run again.
package rerun

import (
	"context"
	"strings"
	"time"

	"github.com/jukben/cfuck/internal/run"
	"github.com/jukben/cfuck/internal/safety"
)

const maxOutput = 4096

type Capturer struct {
	Runner  run.Runner
	Matcher *safety.Matcher
	Timeout time.Duration
}

func (c Capturer) Capture(ctx context.Context, shell, line string) (string, bool) {
	if c.Matcher.ShouldSkipRerun(line) {
		return "", false
	}
	if c.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.Timeout)
		defer cancel()
	}
	res, err := c.Runner.RunShell(ctx, shell, line)
	if err != nil {
		return "", false
	}
	out := res.Stderr
	if strings.TrimSpace(out) == "" {
		out = res.Stdout
	}
	if len(out) > maxOutput {
		out = out[:maxOutput]
	}
	return out, true
}
