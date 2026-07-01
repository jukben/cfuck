// Package shell emits per-shell integration snippets (the `fk` function).
package shell

import (
	"embed"
	"fmt"
	"strings"
	"text/template"
)

//go:embed shims/cfuck.zsh shims/cfuck.bash shims/cfuck.fish
var shims embed.FS

var files = map[string]string{
	"zsh":  "shims/cfuck.zsh",
	"bash": "shims/cfuck.bash",
	"fish": "shims/cfuck.fish",
}

func Init(shell, alias string) (string, error) {
	name, ok := files[shell]
	if !ok {
		return "", fmt.Errorf("unsupported shell: %s (want zsh, bash, or fish)", shell)
	}
	raw, err := shims.ReadFile(name)
	if err != nil {
		return "", err
	}
	tmpl, err := template.New(shell).Parse(string(raw))
	if err != nil {
		return "", err
	}
	var b strings.Builder
	if err := tmpl.Execute(&b, struct{ Alias string }{alias}); err != nil {
		return "", err
	}
	return b.String(), nil
}
