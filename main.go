package main

import (
	"fmt"
	"io"
	"os"
)

var version = "0.1.0-dev"

func dispatch(args []string, stdout io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stdout, "usage: cfuck <correct|init|config|version>")
		return 2
	}
	switch args[0] {
	case "version":
		fmt.Fprintf(stdout, "cfuck %s\n", version)
		return 0
	default:
		fmt.Fprintf(stdout, "unknown command: %s\n", args[0])
		return 2
	}
}

func main() {
	os.Exit(dispatch(os.Args[1:], os.Stdout))
}
