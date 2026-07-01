# cfuck

A [thefuck](https://github.com/nvbn/thefuck)-style shell command corrector — but instead of a
hand-written rule set, it asks **Claude Haiku** to fix your last command. It runs through the
`claude` CLI, so it uses your **Claude subscription**, not pay-per-token API credits.

```
$ git psh origin main
git: 'psh' is not a git command. See 'git --help'.
$ fk
  Did you mean:  [Enter=run  ↑/↓=cycle  ^C=abort]
❯ git push origin main
  git push -u origin main
$ git push origin main        # runs on Enter, and lands in history
```

## Requirements

- The [`claude`](https://docs.claude.com/en/docs/claude-code) CLI, installed and **logged in**
  to a Claude subscription (`claude` → `/login`). cfuck shells out to it.
- macOS or Linux with zsh, bash, or fish.

## Install

```sh
brew install jukben/tap/cfuck
```

Then add the shell integration to your rc file:

```sh
# ~/.zshrc
eval "$(cfuck init zsh)"

# ~/.bashrc
eval "$(cfuck init bash)"

# ~/.config/fish/config.fish
cfuck init fish | source
```

Open a new shell (or `source` your rc file) and you're set. The integration defines a function
named `fk` (configurable — see below).

## Usage

Run a command. If it goes wrong, type `fk`:

- `fk` asks Claude Haiku for up to 3 corrections.
- `↑`/`↓` cycles candidates, `Enter` runs the highlighted one, `Ctrl+C` aborts.
- The accepted command is added to your shell history.

## How it works

1. The `fk` shell function passes your last command and its exit code to `cfuck correct`.
2. cfuck re-runs the failed command (guarded — see Safety) to capture its error output.
3. It sends the command + output + shell/OS/cwd context to `claude -p --model haiku`, using a
   **slim cold path** (`--strict-mcp-config --mcp-config '{"mcpServers":{}}' --disallowedTools '*'
   --setting-sources ''`) so no MCP servers, tools, or settings are loaded — this keeps latency
   down since a corrector needs none of them.
4. Claude returns a JSON array of candidate commands; cfuck renders the menu and prints your
   pick, which the shell function `eval`s.

## Safety

Because cfuck re-runs your failed command to read its error text, it guards against side effects:

- **Deny list:** commands matching destructive/side-effectful patterns (`rm`, `dd`, `git push`,
  `git commit`, `kubectl delete`, `curl -X POST|PUT|DELETE`, redirects, `mv`, …) are **not**
  re-run; cfuck sends only the command + exit code to Claude instead.
- **Confirm on danger:** if a *suggested* command matches those patterns, `Enter` asks for an
  explicit `y` before running it.

Both lists are configurable.

## Configuration

Optional file at `~/.config/cfuck/config.toml`. All keys are optional; omitted keys use the
built-in defaults. See [`config.example.toml`](config.example.toml).

| Key                        | Type       | Default        | Meaning                                        |
|----------------------------|------------|----------------|------------------------------------------------|
| `model`                    | string     | `haiku`        | Model passed to `claude -p --model`.           |
| `alias`                    | string     | `fk`           | Shell function name emitted by `cfuck init`.   |
| `max_candidates`           | int        | `3`            | Max suggestions requested/shown.               |
| `timeout_seconds`          | int        | `20`           | Timeout for the re-run and the `claude` call.  |
| `deny_patterns`            | [string]   | built-in list  | Regexes; matches skip the re-run.              |
| `require_confirm_patterns` | [string]   | built-in list  | Regexes; matched suggestions need `y` confirm. |

Setting `deny_patterns` or `require_confirm_patterns` **replaces** the built-in list entirely.

## License

MIT © Jakub Beneš
