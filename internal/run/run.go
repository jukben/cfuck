// Package run wraps external process execution behind an interface so
// callers can be unit-tested with fakes.
package run

import (
	"bytes"
	"context"
	"os/exec"
)

type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

type Runner interface {
	Run(ctx context.Context, name string, args ...string) (Result, error)
	RunShell(ctx context.Context, shell, line string) (Result, error)
}

type ExecRunner struct{}

func (ExecRunner) Run(ctx context.Context, name string, args ...string) (Result, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := cmd.Run()
	res := Result{Stdout: out.String(), Stderr: errb.String()}
	if cmd.ProcessState != nil {
		res.ExitCode = cmd.ProcessState.ExitCode()
	}
	if _, ok := err.(*exec.ExitError); ok {
		return res, nil // non-zero exit is expected, not a failure
	}
	return res, err
}

func (r ExecRunner) RunShell(ctx context.Context, shell, line string) (Result, error) {
	if shell == "" {
		shell = "/bin/sh"
	}
	return r.Run(ctx, shell, "-c", line)
}
