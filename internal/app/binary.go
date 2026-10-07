//go:build !service

package app

func Main() error {
	return RunInteractive()
}
