package main

import (
	"fmt"
	"os"

	"groot/internal/tui"
)

func main() {
	if err := tui.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "groot: %v\n", err)
		os.Exit(1)
	}
}
