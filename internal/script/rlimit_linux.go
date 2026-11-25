//go:build linux

package script

// rlimit_linux.go — the child's kernel limits.
//
// The limits themselves and the handoff into them are limits_unix.go;
// this file is the process attributes.
//
// THE ADDRESSED-SPACE CORRECTION (the numbers are in limits.go): 1GiB
// is the tightest RLIMIT_AS a Go runtime starts under; the heap
// ceiling it yields is UNDER the design's 512MB.

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
)

// sandboxSupported: Linux has the kernel limits the sandbox needs.
const sandboxSupported = true

// workerSysProcAttr: the child runs in its own session (a signal to the
// parent's group never reaches it — the parent owns its life) and dies
// with its parent.
func workerSysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setsid: true, Pdeathsig: syscall.SIGKILL}
}

// workerExitCPU is the child's exit code when its soft RLIMIT_CPU is
// reached (the hard limit is the kernel's own SIGKILL).
const workerExitCPU = 42

// watchCPULimit turns the soft CPU limit into a prompt, classified
// exit: the Go runtime would otherwise ignore SIGXCPU.
func watchCPULimit(stderr io.Writer) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGXCPU)
	go func() {
		<-ch
		_, _ = fmt.Fprintln(stderr, "sandbox-worker: RLIMIT_CPU reached")
		os.Exit(workerExitCPU)
	}()
}
