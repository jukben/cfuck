# Integration smoke test

Manual end-to-end checks (the unit tests fake the `claude` and re-run calls; this exercises the
real paths). Requires the `claude` CLI installed and logged into a subscription.

## Setup

```sh
make install            # or: go build -o bin/cfuck .
eval "$(cfuck init zsh)" # bash: eval "$(cfuck init bash)" | fish: cfuck init fish | source
```

## Checks

1. **Happy path.** Run a typo and invoke the corrector:
   ```sh
   git psh
   fk
   ```
   Expect a menu of suggestions. `↑`/`↓` cycles, `Enter` runs the highlighted one, `Ctrl+C`
   aborts. The accepted command should appear in your shell history.

2. **Deny list (no re-run of dangerous commands).** After a failed destructive command, `fk`
   must not re-execute it (no duplicated side effects):
   ```sh
   rm -rf /tmp/definitely-not-here
   fk
   ```
   cfuck should still suggest a fix, but it sends only the command + exit code to Claude (it does
   not re-run `rm`).

3. **Confirm on dangerous suggestion.** If a suggested command matches the confirm patterns
   (e.g. one containing `git push`), `Enter` should prompt `run "..."? [y/N]` before executing.

## claude CLI flags

cfuck calls:

```sh
claude -p "<prompt>" --model haiku \
  --strict-mcp-config --mcp-config '{"mcpServers":{}}' \
  --disallowedTools '*' --setting-sources ''
```

If your installed `claude` rejects one of the slim-cold-path flags, check
`claude -p --help` and remove the unsupported flag from
`internal/claude/adapter.go` (`CLICorrector.args`), then re-run `go test ./...`. The minimum
that must work is `claude -p "<prompt>" --model haiku`.
