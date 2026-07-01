package run

import (
	"context"
	"strings"
	"testing"
)

func TestExecRunnerCapturesStdout(t *testing.T) {
	res, err := ExecRunner{}.Run(context.Background(), "printf", "hello")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if res.Stdout != "hello" || res.ExitCode != 0 {
		t.Fatalf("got %+v", res)
	}
}

func TestExecRunnerNonZeroExitNotError(t *testing.T) {
	res, err := ExecRunner{}.RunShell(context.Background(), "/bin/sh", "echo oops 1>&2; exit 3")
	if err != nil {
		t.Fatalf("unexpected err = %v", err)
	}
	if res.ExitCode != 3 || !strings.Contains(res.Stderr, "oops") {
		t.Fatalf("got %+v", res)
	}
}
