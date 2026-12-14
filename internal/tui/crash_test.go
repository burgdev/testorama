package tui

// crash_test.go — the crash lane (bug 3): a panic lands in the crash
// log (never stdout-only, never scrolled away), TUI-owned goroutines
// degrade through recoverCrash instead of dying, and the log path
// follows the state file's dir.

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCrashLogPathFollowsStateDir(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TESTORAMA_TUI_STATE", filepath.Join(dir, "tui.json"))
	if got, want := crashLogPath(), filepath.Join(dir, "crash.log"); got != want {
		t.Fatalf("crash log path: %q want %q", got, want)
	}
}

func TestLogCrashAppendsReport(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TESTORAMA_TUI_STATE", filepath.Join(dir, "tui.json"))
	logCrash("unit test lane", "boom: index out of range [7]", []byte("goroutine 1 [running]:\nfake stack"))

	data, err := os.ReadFile(crashLogPath())
	if err != nil {
		t.Fatalf("crash log written: %v", err)
	}
	s := string(data)
	for _, want := range []string{"unit test lane", "boom: index out of range", "goroutine 1 [running]"} {
		if !strings.Contains(s, want) {
			t.Errorf("crash log must contain %q:\n%s", want, s)
		}
	}
	// append, not overwrite: a second report keeps the first
	logCrash("second lane", "bang", nil)
	data2, err := os.ReadFile(crashLogPath())
	if err != nil || !strings.Contains(string(data2), "unit test lane") {
		t.Fatalf("crash log must append: err=%v", err)
	}
}

func TestRecoverCrashDegrades(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TESTORAMA_TUI_STATE", filepath.Join(dir, "tui.json"))

	// a panicking goroutine wrapped by recoverCrash must (a) survive,
	// (b) hand the panic to onRecover, (c) log it — the SSE lane's law.
	var wg sync.WaitGroup
	got := make(chan interface{}, 1)
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer recoverCrash("test lane", func(r interface{}) { got <- r })
		panic("kaboom")
	}()
	wg.Wait()
	select {
	case r := <-got:
		if r != "kaboom" {
			t.Fatalf("onRecover payload: %v", r)
		}
	case <-time.After(time.Second):
		t.Fatal("onRecover must fire")
	}
	data, err := os.ReadFile(crashLogPath())
	if err != nil || !strings.Contains(string(data), "kaboom") {
		t.Fatalf("the panic must reach the crash log: err=%v", err)
	}
}

// TestSSESpawnWiresTheCrashLane — the real spawn(): the reader lane
// starts (a connecting status flows) against an unreachable server,
// and stop() reaps it cleanly — the recoverCrash wrapping (pinned by
// the helper tests above) is what stands between a reader panic and
// the pre-fix fatal exit-2 goroutine dump.
func TestSSESpawnWiresTheCrashLane(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TESTORAMA_TUI_STATE", filepath.Join(dir, "tui.json"))
	mgr := newSSEManager("http://127.0.0.1:1", "demo", "")
	mgr.start()
	defer mgr.stop()
	select {
	case msg := <-mgr.out:
		if msg.kind != sseStatus || msg.status != "connecting" {
			t.Fatalf("first lane status: %+v", msg)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("spawn must start the reader lane")
	}
	mgr.stop() // cancel; the lane drains without a crash
}
