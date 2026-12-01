//go:build !service

package binary

import (
	"os"

	"github.com/fufikcfg/scheduler/internal/app"
	"github.com/fufikcfg/scheduler/internal/apppackaging/service"
)

func Main() error {
	if handled, err := service.HandleCLI(os.Args[1:]); handled {
		return err
	}
	return app.RunInteractive()
}
