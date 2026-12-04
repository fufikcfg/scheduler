package service

import (
	taskcli "github.com/fufikcfg/scheduler/internal/tasks/transport/cli"
	"github.com/fufikcfg/scheduler/internal/transport/cli"
)

func HandleCLI(args []string) (bool, error) {
	if handled, err := taskcli.HandleArgs(args); handled {
		return true, err
	}
	if handled, err := cli.HandleArgs(args); handled {
		return true, err
	}
	if handled, err := Control(args); handled {
		return true, err
	}
	return false, nil
}
