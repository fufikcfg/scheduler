package main

import (
	"fmt"
	"os"

	"github.com/fufikcfg/scheduler/internal/launcher"
)

func main() {
	if err := launcher.Main(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}
