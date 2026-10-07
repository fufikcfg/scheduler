//go:build !service

package appackaging

import "github.com/fufikcfg/scheduler/internal/apppackaging/binary"

func Main() error {
	return binary.Main()
}
