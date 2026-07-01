package claude

import (
	"context"
	"time"

	"github.com/jukben/cfuck/internal/run"
)

type Corrector interface {
	Correct(ctx context.Context, c Context) ([]string, error)
}

type CLICorrector struct {
	Runner  run.Runner
	Model   string
	Timeout time.Duration
}

// emptyMCPConfig is an inline MCP config with no servers. Combined with
// --strict-mcp-config it prevents any MCP server from being loaded, trimming
// claude's startup cost (the corrector needs no MCP). An empty file such as
// /dev/null is rejected as invalid JSON, so we pass an explicit object.
const emptyMCPConfig = `{"mcpServers":{}}`

func (cc CLICorrector) args(prompt string) []string {
	return []string{
		"-p", prompt,
		"--model", cc.Model,
		"--strict-mcp-config", "--mcp-config", emptyMCPConfig,
		"--disallowedTools", "*",
		"--setting-sources", "",
	}
}

func (cc CLICorrector) Correct(ctx context.Context, c Context) ([]string, error) {
	if cc.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, cc.Timeout)
		defer cancel()
	}
	res, err := cc.Runner.Run(ctx, "claude", cc.args(BuildPrompt(c))...)
	if err != nil {
		return nil, err
	}
	return ParseCandidates(res.Stdout)
}
