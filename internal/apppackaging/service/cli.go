package service

import (
	"github.com/fufikcfg/scheduler/internal/migrate"
	taskcli "github.com/fufikcfg/scheduler/internal/tasks/transport/cli"
)

func HandleCLI(args []string) (bool, error) {
	if handled, err := taskcli.HandleArgs(args); handled {
		return true, err
	}
	if handled, err := migrate.HandleArgs(args); handled {
		return true, err
	}
	if handled, err := Control(args); handled {
		return true, err
	}
	return false, nil
}
