//go:build unix

package plugin

// process_unix.go — POSIX process-group support: a plugin runs as its
// OWN process group (setpgid at spawn) so every kill path can take the
// whole tree with a negative-pid signal — children a plugin spawned
// must never outlive it (spec 07 isolation), and a plain single-PID
// kill would orphan them.

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// setNewProcessGroup puts the plugin subprocess in a fresh process
// group (the plugin becomes the group leader).
func setNewProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// killProcessGroup SIGKILLs the plugin's whole process group. Best
// effort: an empty group (everyone already dead) is ESRCH.
func killProcessGroup(p *os.Process) error {
	return syscall.Kill(-p.Pid, syscall.SIGKILL)
}

// processGroupGone reports whether killProcessGroup's error means the
// group was already empty (ESRCH): the leader is reaped, nothing was
// left to kill, which is the usual exit and not a failure.
func processGroupGone(err error) bool { return errors.Is(err, syscall.ESRCH) }
