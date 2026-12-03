//go:build !service

package apppackaging

import "github.com/fufikcfg/scheduler/internal/apppackaging/binary"

func Main() error {
	return binary.Main()
}
