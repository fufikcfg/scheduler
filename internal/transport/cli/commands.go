package cli

import (
	"fmt"
	"os"
)

// HandleArgs обрабатывает базовые команды приложения (migrate, seed, seed:adhoc, version).
// Возвращает handled=true, если команда распознана и выполнена.
func HandleArgs(args []string) (handled bool, err error) {
	if len(args) == 0 {
		return false, nil
	}
	if args[0] == "--version" || args[0] == "-v" {
		args = append([]string{"version"}, args[1:]...)
	}
	switch args[0] {
	case "migrate":
		if err := runMigrate(args[1:]); err != nil {
			return true, err
		}
		if _, err := fmt.Fprintln(os.Stdout, "migrate ok"); err != nil {
			return true, err
		}
		return true, nil
	case "seed":
		if err := Seed(); err != nil {
			return true, err
		}
		if _, err := fmt.Fprintln(os.Stdout, "seed ok"); err != nil {
			return true, err
		}
		return true, nil
	case "seed:adhoc":
		if err := runSeedAdhoc(args[1:]); err != nil {
			return true, err
		}
		if _, err := fmt.Fprintf(os.Stdout, "seed:adhoc %s ok\n", args[1]); err != nil {
			return true, err
		}
		return true, nil
	case "version":
		if _, err := fmt.Fprintln(os.Stdout, Version); err != nil {
			return true, err
		}
		return true, nil
	default:
		return false, nil
	}
}
