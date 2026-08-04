package rootfs

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	unix "golang.org/x/sys/unix"
)

const (
	mountPath = "/home/osman/Downloads/ubuntufs"
	devPath   = "/dev"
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

	if err := syscall.Mount("tmpfs", "/dev", "tmpfs", 0, ""); err != nil {
		return fmt.Errorf("Error mounting dev: %v\n", err)
	}

	if err := syscall.Mknod(filepath.Join(devPath, "null"), syscall.S_IFCHR|0666, int(unix.Mkdev(1, 3))); err != nil {
		return fmt.Errorf("Error mknod null: %v\n", err)
	}

	if err := syscall.Mknod(filepath.Join(devPath, "zero"), syscall.S_IFCHR|0666, int(unix.Mkdev(1, 5))); err != nil {
		return fmt.Errorf("Error mknod null: %v\n", err)
	}

	if err := syscall.Mknod(filepath.Join(devPath, "full"), syscall.S_IFCHR|0666, int(unix.Mkdev(1, 7))); err != nil {
		return fmt.Errorf("Error mknod null: %v\n", err)
	}

	if err := syscall.Mknod(filepath.Join(devPath, "random"), syscall.S_IFCHR|0666, int(unix.Mkdev(1, 8))); err != nil {
		return fmt.Errorf("Error mknod null: %v\n", err)
	}

	if err := syscall.Mknod(filepath.Join(devPath, "tty"), syscall.S_IFCHR|0666, int(unix.Mkdev(5, 0))); err != nil {
		return fmt.Errorf("Error mknod null: %v\n", err)
	}

	return nil
}
