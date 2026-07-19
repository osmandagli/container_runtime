package namespace

import (
	"syscall"
)

func ChangeHostname(name string) error {
	if err := syscall.Sethostname([]byte(name)); err != nil {
		return err
	}
	return nil
}
