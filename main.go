package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	namespace "github.com/osmandagli/containerrt/namespace"
	rootfs "github.com/osmandagli/containerrt/rootfs"
)

func main() {
	switch os.Args[1] {
	case "run":
		runParent()
	case "child":
		child()
	default:
		panic("help")
	}
}

func runParent() {
	fmt.Printf("Running %v \n", os.Args[2:])
	shCmd := exec.Command("/proc/self/exe", append([]string{"child"}, os.Args[2:]...)...)

	shCmd.Stdin, shCmd.Stdout, shCmd.Stderr = os.Stdin, os.Stdout, os.Stderr

	shCmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags:   syscall.CLONE_NEWUTS | syscall.CLONE_NEWNS | syscall.CLONE_NEWPID,
		Unshareflags: syscall.CLONE_NEWNS,
	}

	if err := shCmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "error: ", err)
		os.Exit(1)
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

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGCHLD, syscall.SIGTERM, syscall.SIGINT)

	go receive(signals)

	if err := shCmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error: ", err)
		os.Exit(1)
	}
}

func receive(signals chan os.Signal) {
	for s := range signals {
		switch s {
		case syscall.SIGCHLD:
			for {
				pid, err := syscall.Wait4(-1, nil, syscall.WNOHANG, nil)
				if err != nil {
					fmt.Fprintln(os.Stderr, "error: ", err)
				}
				if pid <= 0 {
					fmt.Fprintln(os.Stdout, "Reaper fired and did nothing.")
					break
				}
				fmt.Fprintln(os.Stdout, "reaper fired and cleaned up PID ", pid)
			}
		case syscall.SIGINT, syscall.SIGTERM:
			os.Exit(0)
		default:
			fmt.Fprintln(os.Stdout, "other signal")
		}
	}
}
