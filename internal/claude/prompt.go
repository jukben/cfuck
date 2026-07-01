// Package claude turns a failed-command context into candidate corrections
// by delegating to the `claude` CLI (subscription auth, Haiku model).
package claude

import (
	"fmt"
	"runtime"
	"strings"
)

type Context struct {
	Shell    string
	Cwd      string
	Command  string
	ExitCode int
	Output   string
	Max      int
}

func BuildPrompt(c Context) string {
	if c.Max <= 0 {
		c.Max = 3
	}
	var b strings.Builder
	fmt.Fprintf(&b, "You are a Unix shell command corrector. The user ran a command that failed. ")
	fmt.Fprintf(&b, "Output ONLY a JSON array of up to %d corrected command strings, best first. ", c.Max)
	fmt.Fprint(&b, "No prose, no explanation, no markdown code fences.\n\n")
	fmt.Fprintf(&b, "Shell: %s\n", c.Shell)
	fmt.Fprintf(&b, "OS: %s\n", runtime.GOOS)
	if c.Cwd != "" {
		fmt.Fprintf(&b, "CWD: %s\n", c.Cwd)
	}
	fmt.Fprintf(&b, "Failed command:\n%s\n", c.Command)
	fmt.Fprintf(&b, "Exit code: %d\n", c.ExitCode)
	if strings.TrimSpace(c.Output) != "" {
		fmt.Fprintf(&b, "Command output:\n%s\n", c.Output)
	}
	fmt.Fprint(&b, "\nJSON array:")
	return b.String()
}
