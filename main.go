package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

func main() {
	shCmd := exec.Command("/bin/sh")

	shCmd.Stdin = os.Stdin
	shCmd.Stdout = os.Stdout
	shCmd.Stderr = os.Stderr
	shCmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS,
	}
	if err := shCmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error: ", err)
		os.Exit(1)
	}
}
