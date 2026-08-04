package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"

	namespace "github.com/osmandagli/containerrt/namespace"
	rootfs "github.com/osmandagli/containerrt/rootfs"
)

const (
	waitAnyChild = -1
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stdout, "Usage: sudo go run ./main.go run /bin/bash")
		os.Exit(1)
	}
	switch os.Args[1] {
	case "run":
		runParent()
	case "child":
		child()
	default:
		fmt.Fprintln(os.Stdout, "Usage: sudo go run ./main.go run /bin/bash")
		os.Exit(1)
	}
}

func runParent() {
	fmt.Printf("Running %v \n", os.Args[2:])
	shCmd := exec.Command("/proc/self/exe", append([]string{"child"}, os.Args[2:]...)...)

	shCmd.Stdin, shCmd.Stdout, shCmd.Stderr = os.Stdin, os.Stdout, os.Stderr

	shCmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags:   syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID,
		Unshareflags: syscall.CLONE_NEWNS,
	}

	readPipe, writePipe, err := os.Pipe()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error creating Pipe: ", err)
		os.Exit(1)
	}

	shCmd.ExtraFiles = []*os.File{readPipe}

	if err := shCmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "error: ", err)
		os.Exit(1)
	}
	readPipe.Close()

	cgroupPath := "/sys/fs/cgroup/containerrt"

	if err := os.MkdirAll(cgroupPath, 0755); err != nil {
		fmt.Fprintln(os.Stderr, "Error creating cgroup dir: ", err)
		os.Exit(1)
	}

	// Add the cgroup definitions
	// if err := os.WriteFile(filepath.Join(cgroupPath, "memory.max"), fmt.Appendf(nil, "%d", 1183700), 0644); err != nil {
	// 	fmt.Fprintln(os.Stderr, "Error writing proc to cgroup: ", err)
	// 	os.Exit(1)
	// }

	if err := os.WriteFile(filepath.Join(cgroupPath, "cgroup.procs"), fmt.Appendf(nil, "%d", shCmd.Process.Pid), 0644); err != nil {
		fmt.Fprintln(os.Stderr, "Error writing proc to cgroup: ", err)
		os.Exit(1)
	}

	_, err = fmt.Fprintln(writePipe, "P")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error writing to write pipe: ", err)
		os.Exit(1)
	}
	writePipe.Close()

	exitCode := 0
	if err := shCmd.Wait(); err != nil {
		fmt.Fprintln(os.Stderr, "error: ", err)
		if ws, ok := shCmd.ProcessState.Sys().(syscall.WaitStatus); ok {
			exitCode = exitCodeFromStatus(ws)
		} else {
			exitCode = 1
		}
	}

	cleanup(cgroupPath)
	os.Exit(exitCode)
}

func cleanup(cgroupPath string) {
	if err := os.Remove(cgroupPath); err != nil {
		fmt.Fprintf(os.Stderr, "Error deleting the cgroup: %v, path: %v", err, cgroupPath)
	}
}

func child() {
	shCmd := exec.Command(os.Args[2], os.Args[3:]...)
	shCmd.Stdin, shCmd.Stdout, shCmd.Stderr = os.Stdin, os.Stdout, os.Stderr

	if err := namespace.ChangeHostname("container"); err != nil {
		fmt.Fprintln(os.Stderr, "error: ", err)
		os.Exit(1)
	}

	if err := rootfs.InitFs(); err != nil {
		fmt.Fprintln(os.Stderr, "error: ", err)
		os.Exit(1)
	}

	pipe := os.NewFile(3, "syncpipe")
	if _, err := io.ReadAll(pipe); err != nil {
		fmt.Fprintln(os.Stderr, "Error unable to read from read pipe: ", err)
	}

	signals := make(chan os.Signal, 1)
	doneCh := make(chan syscall.WaitStatus, 1)
	signal.Notify(signals, syscall.SIGCHLD, syscall.SIGTERM, syscall.SIGINT)

	if err := shCmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "error: ", err)
		os.Exit(1)
	}

	// Start receiving signals
	// Has to be after the Start func. Start func sets the Process
	go receive(signals, doneCh, shCmd.Process)

	ws := <-doneCh
	os.Exit(exitCodeFromStatus(ws))
}

func exitCodeFromStatus(ws syscall.WaitStatus) int {
	if ws.Signaled() {
		fmt.Fprintln(os.Stdout, "SIGNAL is: ", ws.Signal())
		return 128 + int(ws.Signal())
	} else if ws.Exited() {
		return ws.ExitStatus()
	}

	return 0
}

func receive(signals chan os.Signal, doneCh chan syscall.WaitStatus, shellProc *os.Process) {
	for s := range signals {
		switch s {
		case syscall.SIGCHLD:
			for {
				var wsStatus syscall.WaitStatus
				pid, err := syscall.Wait4(waitAnyChild, &wsStatus, syscall.WNOHANG, nil)
				if err != nil {
					if errors.Is(err, syscall.ECHILD) {
						break
					}
					fmt.Fprintln(os.Stderr, "error: ", err)
				}
				if pid <= 0 {
					break
				}
				fmt.Fprintln(os.Stdout, "reaper fired and cleaned up PID ", pid)
				if pid == shellProc.Pid {
					doneCh <- wsStatus
				}
			}
		case syscall.SIGINT, syscall.SIGTERM:
			if err := shellProc.Signal(s); err != nil {
				fmt.Fprintln(os.Stderr, "Couldn't forward the signal: ", err)
			}
		default:
			fmt.Fprintln(os.Stdout, "other signal")
		}
	}
}
