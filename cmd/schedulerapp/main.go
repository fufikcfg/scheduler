package main

import (
	"fmt"
	"os"

	"github.com/fufikcfg/scheduler/internal/apppackaging"
)

func main() {
	if err := apppackaging.Main(); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}
