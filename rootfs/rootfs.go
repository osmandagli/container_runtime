package rootfs

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

const (
	mountPath = "/home/osman/Downloads/ubuntufs"
)

func InitFs() error {
	// Mounting the / as MS_REC and MS_PRIVATE is redundant work since when we send the MS_NEWNS flag to the Unshareflags
	// golang sends the MS_REC and MS_PRIVATE flags beforehand.
	// if err := syscall.Mount("", "/", "", syscall.MS_REC|syscall.MS_PRIVATE, ""); err != nil {
	// 	return fmt.Errorf("err: %q, Mount ", err)
	// }
	if err := syscall.Mount(mountPath, mountPath, "", syscall.MS_BIND, ""); err != nil {
		return fmt.Errorf("err: %q, Mount ", err)
	}
	oldOldRoot, err := os.MkdirTemp(mountPath, "oldRoot")
	if err != nil {
		return fmt.Errorf("err: %q, Mkdir oldRoot: ", err)
	}
	newOldRoot := filepath.Join("/", filepath.Base(oldOldRoot))
	if err := syscall.PivotRoot(mountPath, oldOldRoot); err != nil {
		return fmt.Errorf("err: %q, Pivot root: ", err)
	}
	if err := os.Chdir("/"); err != nil {
		return fmt.Errorf("err: %q, Chdir ", err)
	}
	if err := syscall.Mount("proc", "proc", "proc", 0, ""); err != nil {
		return fmt.Errorf("err: %q, Mount proc ", err)
	}
	if err := syscall.Unmount(newOldRoot, syscall.MNT_DETACH); err != nil {
		return fmt.Errorf("err: %q, Unmount oldroot ", err)
	}
	if err := syscall.Rmdir(newOldRoot); err != nil {
		return fmt.Errorf("err: %q, Rmdir: ", err)
	}

	return nil
}
