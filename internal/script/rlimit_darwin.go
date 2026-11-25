//go:build darwin

package script

// rlimit_darwin.go — the child's process attributes on macOS: the
// serverless flavor ships Linux; this keeps a developer's build honest
// rather than silent. The limits themselves are limits_unix.go; macOS
// has no parent-death signal.

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
)

// sandboxSupported: macOS has the kernel limits the sandbox needs.
const sandboxSupported = true

func workerSysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setsid: true}
}

const workerExitCPU = 42

func watchCPULimit(stderr io.Writer) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGXCPU)
	go func() {
		<-ch
		_, _ = fmt.Fprintln(stderr, "sandbox-worker: RLIMIT_CPU reached")
		os.Exit(workerExitCPU)
	}()
}
