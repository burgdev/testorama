//go:build !unix

package plugin

// process_other.go — non-POSIX fallback: no process-group primitives,
// so kills stay single-PID (children a plugin spawned are the OS's
// problem there). Testorama's deployment lane is POSIX; this keeps the
// package compilable elsewhere.

import (
	"os"
	"os/exec"
)

func setNewProcessGroup(*exec.Cmd) {}

func killProcessGroup(p *os.Process) error { return p.Kill() }
