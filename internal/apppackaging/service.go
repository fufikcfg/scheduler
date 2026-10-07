//go:build service

package appackaging

import "github.com/fufikcfg/scheduler/internal/apppackaging/service"

func Main() error {
	return service.Main()
}
