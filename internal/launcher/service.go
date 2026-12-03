//go:build service

package launcher

import "github.com/fufikcfg/scheduler/internal/launcher/service"

func Main() error {
	return service.Main()
}
