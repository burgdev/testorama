//go:build unix

package vcs

// vcs_fifo_test.go — the readCapped IsRegular guard (add-analytics-
// foundations task 3.5a): a FIFO at a .git metadata path must be
// rejected BEFORE os.Open, because opening a FIFO for reading blocks
// until a writer appears — without the guard, a hostile or quirky tree
// (a FIFO at .git/HEAD or packed-refs) hangs the capture forever. Unix
// only: mkfifo has no portable counterpart.

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// hangGuard runs fn and fails the test when it does not return in
// time — the failure mode under test is a HANG, so the guard turns it
// into a diagnosable failure instead of a frozen suite.
func hangGuard(t *testing.T, what string, fn func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { fn(); close(done) }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatalf("%s: hung (the IsRegular guard is missing)", what)
	}
}

func TestReadCappedRejectsFIFO(t *testing.T) {
	root := t.TempDir()
	gitDir := filepath.Join(root, ".git")
	if err := os.MkdirAll(filepath.Join(gitDir, "refs", "heads"), 0o750); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"HEAD", "packed-refs"} {
		p := filepath.Join(gitDir, name)
		if err := syscall.Mkfifo(p, 0o600); err != nil {
			t.Skipf("mkfifo %s: %v (filesystem without FIFO support)", p, err)
		}
		t.Cleanup(func() { _ = os.Remove(p) })
	}

	t.Run("readCapped errors immediately", func(t *testing.T) {
		var gotErr error
		hangGuard(t, "readCapped on a FIFO HEAD", func() {
			_, gotErr = readCapped(filepath.Join(gitDir, "HEAD"), headCap)
		})
		if gotErr == nil {
			t.Fatal("readCapped on a FIFO must fail, got nil")
		}
	})

	t.Run("capture degrades to the empty context", func(t *testing.T) {
		var (
			got Context
			err error
		)
		hangGuard(t, "CaptureFromDir over a FIFO tree", func() {
			got, err = CaptureFromDir(root)
		})
		if err != nil {
			t.Fatalf("CaptureFromDir: %v", err)
		}
		if got != (Context{}) {
			t.Errorf("FIFO metadata must yield the zero context, got %+v", got)
		}
	})

	t.Run("fifo packed refs cannot poison a working head", func(t *testing.T) {
		// HEAD as a regular loose ref works even when packed-refs is a
		// FIFO: the packed read errors out and the loose ref answers.
		good := t.TempDir()
		writeTree(t, good, map[string]string{
			".git/HEAD":            "ref: refs/heads/main\n",
			".git/refs/heads/main": shaMain + "\n",
		})
		if err := syscall.Mkfifo(filepath.Join(good, ".git", "packed-refs"), 0o600); err != nil {
			t.Skipf("mkfifo: %v", err)
		}
		t.Cleanup(func() { _ = os.Remove(filepath.Join(good, ".git", "packed-refs")) })
		var (
			got Context
			err error
		)
		hangGuard(t, "CaptureFromDir with a FIFO packed-refs", func() {
			got, err = CaptureFromDir(good)
		})
		if err != nil {
			t.Fatalf("CaptureFromDir: %v", err)
		}
		if got.Branch != "main" || got.Commit != shaMain {
			t.Errorf("capture = %+v, want main/%s (loose ref answers, FIFO packed-refs skipped)",
				got, shaMain)
		}
	})
}
