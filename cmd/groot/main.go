package main

import (
	"flag"
	"fmt"
	"os"

	"groot/internal/tui"
)

var version = "0.1.0-dev"

func main() {
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() {
		out := flag.CommandLine.Output()
		fmt.Fprintln(out, "Usage: groot [flags]")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Opens Groot in the current repository.")
		fmt.Fprintln(out)
		flag.PrintDefaults()
	}
	flag.Parse()

	if *showVersion {
		fmt.Println("groot", version)
		return
	}
	if flag.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "groot: unknown command %q\n", flag.Arg(0))
		flag.Usage()
		os.Exit(2)
	}
	if err := tui.Run(tui.Options{Version: version}); err != nil {
		fmt.Fprintf(os.Stderr, "groot: %v\n", err)
		os.Exit(1)
	}
}
