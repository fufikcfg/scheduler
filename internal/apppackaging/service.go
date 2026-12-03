//go:build service

package apppackaging

import "github.com/fufikcfg/scheduler/internal/apppackaging/service"

func Main() error {
	return service.Main()
}
