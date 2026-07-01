{{.Alias}}() {
  local exit_code=$?
  local last cmd
  last=$(fc -ln -1)
  cmd=$(cfuck correct --shell zsh --last "$last" --exit "$exit_code" </dev/tty)
  if [ -n "$cmd" ]; then
    print -s -- "$cmd"
    eval -- "$cmd"
  fi
}
