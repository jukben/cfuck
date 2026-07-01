package claude

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jukben/cfuck/internal/run"
)

func TestBuildPromptIncludesContext(t *testing.T) {
	p := BuildPrompt(Context{Shell: "zsh", Command: "git psh", ExitCode: 1, Output: "not a git command", Max: 3})
	for _, want := range []string{"git psh", "zsh", "not a git command", "JSON"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt missing %q:\n%s", want, p)
		}
	}
}

func TestParseCandidates(t *testing.T) {
	got, err := ParseCandidates("sure!\n[\"git push origin main\", \"git push -u origin main\"]\n")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(got) != 2 || got[0] != "git push origin main" {
		t.Fatalf("got %v", got)
	}
}

func TestParseCandidatesGarbage(t *testing.T) {
	if _, err := ParseCandidates("no array here"); err != ErrNoCandidates {
		t.Fatalf("err = %v, want ErrNoCandidates", err)
	}
}

type fakeRunner struct {
	gotArgs []string
	stdout  string
}

func (f *fakeRunner) Run(_ context.Context, _ string, args ...string) (run.Result, error) {
	f.gotArgs = args
	return run.Result{Stdout: f.stdout}, nil
}
func (f *fakeRunner) RunShell(context.Context, string, string) (run.Result, error) {
	return run.Result{}, nil
}

func TestCLICorrectorUsesSlimFlagsAndParses(t *testing.T) {
	fr := &fakeRunner{stdout: `["git push origin main"]`}
	cc := CLICorrector{Runner: fr, Model: "haiku", Timeout: time.Second}
	got, err := cc.Correct(context.Background(), Context{Command: "git psh", Max: 3})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(got) != 1 || got[0] != "git push origin main" {
		t.Fatalf("candidates = %v", got)
	}
	joined := strings.Join(fr.gotArgs, " ")
	for _, want := range []string{"-p", "--model haiku", "--strict-mcp-config", `--mcp-config {"mcpServers":{}}`, "--disallowedTools", "--setting-sources"} {
		if !strings.Contains(joined, want) {
			t.Errorf("args missing %q: %v", want, fr.gotArgs)
		}
	}
}
