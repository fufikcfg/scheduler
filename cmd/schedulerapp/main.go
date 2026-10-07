package main

import (
	"fmt"
	"os"

	"github.com/fufikcfg/scheduler/internal/app"
)

func main() {
	if err := app.Main(); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}
