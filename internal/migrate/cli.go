package migrate

import (
	"fmt"
	"os"
)

func HandleArgs(args []string) (handled bool, err error) {
	if len(args) == 0 {
		return false, nil
	}
	switch args[0] {
	case "migrate":
		if err := Run(args[1:]); err != nil {
			return true, err
		}
		fmt.Fprintln(os.Stdout, "migrate ok")
		return true, nil
	case "seed":
		if err := Seed(); err != nil {
			return true, err
		}
		fmt.Fprintln(os.Stdout, "seed ok")
		return true, nil
	default:
		return false, nil
	}
}
