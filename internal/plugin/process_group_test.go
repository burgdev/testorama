//go:build unix

package plugin

// process_group_test.go — POSIX-only: proves a plugin's children die
// with it on every stop path (spec 07 isolation). The spawnchild mode
// leaves an orphan ON PURPOSE: the plugin exits 0 on shutdown without
// killing its child, so only the host's process-group kill reaches it —
// the old single-PID kill orphaned it.

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

var childPIDRe = regexp.MustCompile(`TESTPLUGIN-CHILD-PID (\d+)`)

// pidAlive reports whether pid names a live process. A killed child
// reparented away can linger as a zombie until a reaper collects it; a
// zombie is dead for this test's purposes.
func pidAlive(pid int) bool {
	if syscall.Kill(pid, 0) != nil {
		return false
	}
	raw, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "stat"))
	if err != nil {
		return true // no /proc (non-Linux POSIX): the signal probe is the best we have
	}
	if i := strings.LastIndexByte(string(raw), ')'); i >= 0 && i+2 < len(raw) {
		return string(raw[i+2]) != "Z" // stat: "pid (comm) S …" — state follows the comm
	}
	return true
}

// TestHostStopKillsPluginChildren: spawnchild starts a long-lived child
// and exits gracefully on shutdown without reaping it; the child must
// still die with the plugin (group kill after the leader's exit).
func TestHostStopKillsPluginChildren(t *testing.T) {
	h := newHost(t, map[string]PluginOptions{
		"testorama.testplugin": {Env: map[string]string{"TESTPLUGIN_MODE": "spawnchild"}},
	}, func(root string) {
		writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	})
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	p := h.find("testorama.testplugin")
	if p == nil {
		t.Fatal("plugin not found")
	}
	pr := p.getProc()
	if pr == nil {
		t.Fatal("no live process")
	}
	var pid int
	waitUntil(t, 5*time.Second, func() bool {
		if m := childPIDRe.FindStringSubmatch(pr.StderrTail()); m != nil {
			pid, _ = strconv.Atoi(m[1])
			return true
		}
		return false
	}, "spawnchild to report its child pid on stderr")
	if !pidAlive(pid) {
		t.Fatalf("child %d is not running before stop", pid)
	}
	// Graceful stop: the plugin exits 0 and leaves its child behind —
	// the host's group kill must still take the child down.
	h.Stop(context.Background())
	waitUntil(t, 5*time.Second, func() bool { return !pidAlive(pid) },
		"orphaned plugin child to die with the plugin")
}
