function {{.Alias}}
    set -l exit_code $status
    set -l last $history[1]
    set -l cmd (cfuck correct --shell fish --last "$last" --exit $exit_code </dev/tty)
    if test -n "$cmd"
        eval $cmd
    end
end
