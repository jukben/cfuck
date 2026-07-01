# cfuck — Design Spec

**Status:** Approved (2026-07-01)
**Author:** jukben + Claude

## Summary

`cfuck` is a [thefuck](https://github.com/nvbn/thefuck)-style shell command corrector. You
run a command, it fails, you type `fk`, and cfuck asks **Claude Haiku** — via your Claude
**subscription** through the `claude -p` CLI — for the corrected command, shows candidate
fixes, and runs the one you pick on Enter.

It is a single self-contained **Go** binary plus thin per-shell shims (zsh, bash, fish),
distributed via a **Homebrew tap**.

The key difference from thefuck: correction logic is delegated to an LLM instead of a large
hand-written rule set.

## Goals

- Faithful thefuck ergonomics: fail → `fk` → suggestion → Enter runs it.
- Use the user's Claude **subscription** (not pay-per-token API), by shelling out to `claude -p`.
- Native, brew-installable single binary; works in any terminal/IDE that hosts zsh/bash/fish.
- Robust across zsh, bash, and fish from day one.
- Safe by default: don't blindly re-run or auto-run destructive commands.

## Non-goals (MVP)

- Warm-daemon latency optimization (documented below as a later escape hatch).
- "Instant mode" PTY output capture.
- Per-project / per-directory custom rules.
- Telemetry.
- Distribution beyond a Homebrew tap.

## User experience

```
$ git psh origin main
git: 'psh' is not a git command. See 'git --help'.
$ fk
  Did you mean:
❯ git push origin main
  git push -u origin main
  [Enter=run  ↑/↓=cycle  ^C=abort]
$ git push origin main        ← runs on Enter, and lands in shell history
```

- `fk` is the default alias (configurable); `cfuck` is the underlying binary.
- Up to **3 candidates** returned in one Haiku call; `↑/↓` cycles, `Enter` runs the
  highlighted candidate, `Ctrl+C` aborts.
- If the highlighted candidate matches a "dangerous" pattern, Enter requires an explicit
  `y` confirmation instead of running immediately.

## Architecture

Three components with narrow interfaces:

```
  fk  ─►  cfuck (Go binary)  ─►  claude -p --model haiku (slim cold path)
   ▲            │
   │            ├─ re-run last cmd (guarded) to capture stderr
   └─ evals ────┤
   chosen cmd   └─ draws interactive menu on /dev/tty,
                   prints ONLY the chosen command to stdout
```

### 1. Shell shims — `cfuck.zsh` / `cfuck.bash` / `cfuck.fish`

Tiny, per-shell glue. Responsibilities:

- Define the `fk` function (name from config/default).
- Capture the last command: zsh/bash `fc -ln -1`; fish `$history[1]`.
- Capture the last exit code (`$?` / `$status`).
- Invoke the binary: `cfuck correct --shell <shell> --last <cmd> --exit <code>`.
- The binary draws its UI on `/dev/tty` and prints only the chosen command to **stdout**;
  the shim captures stdout via command substitution, `eval`s it, and pushes it into history
  (`print -s` in zsh, `history -s` in bash, `commandline`/`builtin history` in fish).
- If the binary exits non-zero (no suggestion / aborted), the shim does nothing.

Installed via `eval "$(cfuck init zsh)"` (etc.) in the user's rc file. `cfuck init <shell>`
prints the correct shim to stdout.

### 2. cfuck binary (Go)

Subcommands:

- `cfuck correct` — the main path (see flow below).
- `cfuck init <shell>` — prints the shim for the given shell.
- `cfuck config` — prints resolved config / config path (helper).
- `cfuck version`.

`correct` flow:

1. Parse `--shell`, `--last`, `--exit` args; load config.
2. Decide whether to re-run the failed command (re-run safety, below). If allowed, re-run via
   `$SHELL -c "<cmd>"`, capturing combined stdout+stderr, truncated to ~4 KB.
3. Build the prompt (context: command, exit code, captured output, shell, OS, cwd).
4. Call the Claude adapter → get an ordered list of candidate commands.
5. If empty/parse failure → print nothing to stdout, exit non-zero.
6. Draw the interactive menu on `/dev/tty`; on accept, print the chosen command to stdout and
   exit 0.

### 3. Claude adapter

Wraps the `claude -p` invocation behind a Go interface (so tests inject a fake — no network in
unit tests).

**Slim cold path** (latency mitigation without a daemon — a corrector needs no tools/MCP):

```
claude -p --model haiku \
  --strict-mcp-config --mcp-config /dev/null \   # no MCP servers loaded
  --disallowedTools '*' \                          # no tool setup
  --setting-sources ''                             # skip project/settings scan
```

- `--model haiku` uses the Haiku alias; config may pin a full id
  (e.g. `claude-haiku-4-5-20251001`) as an override/fallback.
- Exact flag names/values are verified against the installed `claude` version during
  implementation; the adapter degrades gracefully (drops an unsupported flag rather than
  failing) and any unrecognized flag path falls back to a plain `claude -p --model haiku`.

**Prompt contract:** system+user prompt instructs Haiku to return **only** a JSON array of
candidate command strings (best-first, no prose), e.g. `["git push origin main", "git push -u origin main"]`.
The adapter parses and validates JSON; on failure it retries once with a stricter reminder,
then gives up (→ no suggestion).

## Error capture & re-run safety

We re-run the failed command to capture its stderr (thefuck's default approach). This is
generally safe because the corrector is invoked **after** a command failed, and a failed
command usually never completed its side effect — re-running just reproduces the same error.

Guards:

- **Re-run denylist:** never re-run commands matching destructive/side-effectful patterns
  (`rm`, `dd`, `mkfs`, `git push`, `git commit`, `kubectl delete`, `curl -X POST|PUT|DELETE`,
  shell redirects `>`/`>>`, `mv`, etc.). For those, skip the re-run and send only
  *command + exit code* to Haiku. Patterns are configurable.
- **Dangerous-suggestion guard:** if the *suggested* command matches the destructive patterns,
  the menu requires an explicit `y` confirm rather than bare Enter.
- Re-run uses a bounded timeout (config `timeout_seconds`).

## Latency strategy

**MVP (this spec):** the **slim cold path** above. Most `claude -p` latency is startup
(Node boot + settings + MCP), not Haiku inference. Disabling MCP, tools, and settings scans
cuts a large chunk of the 2–5s cold cost with zero extra infrastructure. We ship this, then
**measure** real latency.

**Later escape hatch (documented, not built):** a warm daemon `cfuckd` that keeps one
`claude` process hot in stream-json mode and serves the thin `cfuck` client over a Unix domain
socket (`~/.cfuck/sock`, 0600), with lazy start, idle shutdown, subprocess recycling every ~N
requests to bound context, and graceful fallback to the cold path when absent. Only build this
if measured slim-cold-path latency is still unacceptable.

## Configuration

`~/.config/cfuck/config.toml`:

| key                        | type       | default                       | meaning                                          |
|----------------------------|------------|-------------------------------|--------------------------------------------------|
| `model`                    | string     | `haiku`                       | Model passed to `claude -p --model`.             |
| `alias`                    | string     | `fk`                          | Shell function name emitted by `cfuck init`.     |
| `max_candidates`           | int        | `3`                           | Max suggestions requested/shown.                 |
| `timeout_seconds`          | int        | `20`                          | Timeout for re-run and for the `claude` call.    |
| `deny_patterns`            | [string]   | built-in list                 | Regexes; matches skip re-run.                    |
| `require_confirm_patterns` | [string]   | built-in list                 | Regexes; matched suggestions need `y` confirm.   |

Sensible built-in defaults ship in the binary; the config file only overrides.

## Distribution

- `brew install jukben/tap/cfuck` via a Homebrew tap.
- Go build → Intel + ARM bottles.
- README documents adding `eval "$(cfuck init zsh)"` (or bash/fish) to the rc file.
- The tap/formula and CI bottling are part of the plan but pushing the tap is the user's action.

## Testing strategy

- Table-driven unit tests (Go's strength) for: last-command handling, deny/confirm pattern
  matching, prompt building, and Haiku-response (JSON) parsing incl. malformed input.
- The Claude adapter is behind an interface; unit tests inject a fake — no network.
- Shim smoke: a documented manual integration check (real typo → real correction) per shell,
  plus scripted assertions where feasible.

## MVP scope

**In:** the UX flow above; all 3 shells; guarded re-run + denylist; dangerous-suggestion
confirm; 3-candidate menu on `/dev/tty`; slim cold path; TOML config; Homebrew tap + formula;
README.

**Out (later):** warm daemon `cfuckd`; instant-mode PTY capture; per-project rules; telemetry;
non-tap packaging.

## Open questions / future

- Confirm exact `claude` CLI flag support for the slim cold path on the installed version.
- Whether to also add `fuck` as an optional alias for thefuck muscle memory.
- Whether re-run should source the user's rc to resolve aliases/functions (thefuck limitation).
