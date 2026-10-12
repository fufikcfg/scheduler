//go:build !service

package binary

import (
	"os"

	"github.com/fufikcfg/scheduler/internal/app"
	"github.com/fufikcfg/scheduler/internal/apppackaging/service"
	"github.com/fufikcfg/scheduler/internal/migrate"
)

func Main() error {
	if handled, err := migrate.HandleArgs(os.Args[1:]); handled {
		return err
	}
	if handled, err := service.Control(os.Args[1:]); handled {
		return err
	}
	return app.RunInteractive()
}
