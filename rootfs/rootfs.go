package rootfs

import (
	"fmt"
	"os"
	"syscall"
)

func InitFs() error {
	if err := syscall.Mount("", "/", "", syscall.MS_REC|syscall.MS_PRIVATE, ""); err != nil {
		return fmt.Errorf("err: %q, Mount", err)
	}
	if err := syscall.Chroot("/home/osman/Downloads/ubuntufs"); err != nil {
		return fmt.Errorf("err: %q, Chroot", err)
	}
	if err := os.Chdir("/"); err != nil {
		return fmt.Errorf("err: %q, Chdir", err)
	}
	if err := syscall.Mount("proc", "proc", "proc", 0, ""); err != nil {
		return fmt.Errorf("err: %q, Mount proc", err)
	}

	return nil
}
