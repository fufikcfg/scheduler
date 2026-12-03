//go:build !service

package launcher

import "github.com/fufikcfg/scheduler/internal/launcher/binary"

func Main() error {
	return binary.Main()
}
