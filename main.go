package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/jukben/cfuck/internal/app"
	"github.com/jukben/cfuck/internal/claude"
	"github.com/jukben/cfuck/internal/config"
	"github.com/jukben/cfuck/internal/rerun"
	"github.com/jukben/cfuck/internal/run"
	"github.com/jukben/cfuck/internal/safety"
	"github.com/jukben/cfuck/internal/shell"
	"github.com/jukben/cfuck/internal/ui"
)

var version = "0.1.0-dev"

func dispatch(args []string, stdout io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stdout, "usage: cfuck <correct|init|config|version>")
		return 2
	}
	switch args[0] {
	case "version":
		fmt.Fprintf(stdout, "cfuck %s\n", version)
		return 0
	case "correct":
		return runCorrect(args[1:], stdout)
	case "init":
		return runInit(args[1:], stdout)
	default:
		fmt.Fprintf(stdout, "unknown command: %s\n", args[0])
		return 2
	}
}

func runCorrect(args []string, stdout io.Writer) int {
	fs := flag.NewFlagSet("correct", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	shell := fs.String("shell", "", "calling shell")
	last := fs.String("last", "", "last command line")
	exit := fs.Int("exit", 0, "exit code of last command")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *last == "" {
		return 1
	}

	cfg, _ := config.Load()
	matcher, err := safety.New(cfg.DenyPatterns, cfg.RequireConfirmPatterns)
	if err != nil {
		return 1
	}
	runner := run.ExecRunner{}
	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	cwd, _ := os.Getwd()

	// Progress spinner renders on /dev/tty (never stdout, which the shim
	// captures). If the tty can't be opened, Progress stays nil and Correct
	// simply skips it.
	var progress app.Progress
	if tty, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0); err == nil {
		defer tty.Close()
		progress = ui.NewSpinner(tty, "asking claude…")
	}

	deps := app.Deps{
		Config:      cfg,
		Corrector:   claude.CLICorrector{Runner: runner, Model: cfg.Model, Timeout: timeout},
		Capturer:    rerun.Capturer{Runner: runner, Matcher: matcher, Timeout: timeout},
		NeedConfirm: matcher.NeedsConfirm,
		Select:      ui.Select,
		Progress:    progress,
	}
	chosen, ok, err := app.Correct(context.Background(), deps, app.Input{
		Shell: *shell, Last: *last, ExitCode: *exit, Cwd: cwd,
	})
	if err != nil || !ok {
		return 1
	}
	fmt.Fprintln(stdout, chosen)
	return 0
}

func runInit(args []string, stdout io.Writer) int {
	if len(args) < 1 {
		fmt.Fprintln(stdout, "usage: cfuck init <zsh|bash|fish>")
		return 2
	}
	cfg, _ := config.Load()
	out, err := shell.Init(args[0], cfg.Alias)
	if err != nil {
		fmt.Fprintln(stdout, err.Error())
		return 2
	}
	fmt.Fprint(stdout, out)
	return 0
}

func main() {
	os.Exit(dispatch(os.Args[1:], os.Stdout))
}
