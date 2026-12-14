//go:build !linux && !darwin

package script

// sandbox_other.go — there is no kernel limit to apply here, so the
// sandbox FAILS CLOSED: a detector never runs without its limits.

import (
	"io"
	"syscall"
	"time"
)

// sandboxSupported is false here: every entry point fails closed.
const sandboxSupported = false

func workerSysProcAttr() *syscall.SysProcAttr { return nil }

const workerExitCPU = 42

func watchCPULimit(io.Writer) {}

func enterSandbox() error { return ErrSandboxUnsupported }

func sandboxLimitsInEffect() bool { return false }

// The wire's shapes exist here too, answering "nothing is in force".
func currentLimits() kernelLimits { return kernelLimits{NoFile: -1, FileSize: -1} }

func cpuTime() time.Duration { return 0 }

func applyWorkerLimits() error { return ErrSandboxUnsupported }
