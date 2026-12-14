//go:build unix

// lint_resources_z7_internal_test.go: the error-path tests of openspec
// fix-lint-resources, Z7 (internal/plugin's product files): design 7's
// M-R2 (R-LR-5, the kill after a plugin's exit) and the error-path
// text of a nil death cause (R-LR-6, the review's item 1). The kill's
// error is handled: the empty group, the usual exit, stays quiet; any
// other failure is logged with the host's logger.
package plugin

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestProcessGroupGone: the empty-group reading of the kill's error,
// through a wrap too (errors.Is), and nothing else.
func TestProcessGroupGone(t *testing.T) {
	if !processGroupGone(syscall.ESRCH) {
		t.Fatal("ESRCH (the empty group) must read as gone")
	}
	if !processGroupGone(errors.Join(errors.New("z7"), syscall.ESRCH)) {
		t.Fatal("a wrapped ESRCH must read as gone")
	}
	if processGroupGone(syscall.EPERM) {
		t.Fatal("EPERM is a real kill failure, not the empty group")
	}
	if processGroupGone(nil) {
		t.Fatal("nil is not a failure")
	}
}

// TestPluginExitKillsGroupQuietly: a plugin that exits normally leaves
// an EMPTY process group (the leader was reaped), so the group kill after
// the exit answers ESRCH and nothing is logged: the usual exit is not a
// warning. (TestHostStopKillsPluginChildren, beside this file, proves the
// kill reaches a group that is not empty.)
func TestPluginExitKillsGroupQuietly(t *testing.T) {
	root := t.TempDir()
	writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	var logbuf bytes.Buffer
	h := NewHost(Options{Enabled: true, Dir: root, Plugins: map[string]PluginOptions{
		"testorama.testplugin": {},
	}}, slog.New(slog.NewTextHandler(&logbuf, nil)), nil)
	t.Cleanup(func() { h.Stop(context.Background()) })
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
	h.Stop(context.Background())
	select {
	case <-pr.deadCh:
	case <-time.After(5 * time.Second):
		t.Fatal("the plugin did not exit on stop")
	}
	if strings.Contains(logbuf.String(), "process group kill after exit failed") {
		t.Fatalf("the usual exit (an empty group) was logged as a kill failure: %q", logbuf.String())
	}
}

// TestLintResourcesCleanExitDeathText (R-LR-6; host.go's death, the
// review of record's item 1): a plugin that exits with status 0 leaves
// deathErr NIL (cmd.Wait answers nil), and the %v to %w conversion of
// that line printed "%!w(<nil>)" where the text before read "<nil>".
// With the breaker set to one failure the death trips it, and
// publishDeath serves the text as the plugin's last error. Pinned: the
// operator reads the nil cause plainly, never a fmt marker.
func TestLintResourcesCleanExitDeathText(t *testing.T) {
	h := startDetectorHost(t, "exit-after-answer", nil, func(o *Options) { o.MaxConsecutiveFailures = 1 }, nil, false)
	prov := onlyProvider(t, h)
	if _, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs); err != nil {
		t.Fatalf("a call the plugin answered is the answer, got %T: %v", err, err)
	}
	waitUntil(t, 10*time.Second, func() bool { return detState(h) == StateDisabled },
		"the breaker to disable the plugin on the clean-exit death")
	lastErr := h.find(h.Statuses()[0].ID).errDetail()
	if strings.Contains(lastErr, "%!") {
		t.Fatalf("LASTERR=%q: the death text carries a fmt marker (a %%w of a nil deathErr)", lastErr)
	}
	if want := "process exited unexpectedly: <nil>"; lastErr != want {
		t.Fatalf("LASTERR=%q, want %q", lastErr, want)
	}
}
