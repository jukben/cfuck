{{.Alias}}() {
  local exit_code=$?
  local last cmd
  last=$(fc -ln -1)
  cmd=$(cfuck correct --shell bash --last "$last" --exit "$exit_code" </dev/tty)
  if [ -n "$cmd" ]; then
    history -s "$cmd"
    eval "$cmd"
  fi
}
