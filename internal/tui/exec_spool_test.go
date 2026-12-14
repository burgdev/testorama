package tui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// closeFails is a spool file whose Close fails after a successful write:
// the real file is closed underneath, the error reported is the test's.
type closeFails struct{ *os.File }

func (c *closeFails) Close() error {
	_ = c.File.Close()
	return errors.New("close: input/output error (the test's)")
}

// TestWriteSpoolSurfacesTheCloseError pins writeSpool's checked close
// (fix-lint-gosec, R-LG-2, oracle M-G3): the spool was WRITTEN, so a
// close that fails is the caller's error (the viewer must not open a file
// the TUI cannot vouch for). The mutant that swallows the close error
// (`_ = tmp.Close()`) turns the second row red; HEAD's `tmp.Close()`
// statement is that mutant.
func TestWriteSpoolSurfacesTheCloseError(t *testing.T) {
	dir := t.TempDir()
	newFile := func(t *testing.T) *os.File {
		t.Helper()
		f, err := os.CreateTemp(dir, "spool-*")
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	// The control: a real file writes and closes clean, its bytes on disk.
	f := newFile(t)
	name := f.Name()
	if err := writeSpool(f, []byte("log line\n")); err != nil {
		t.Fatalf("writeSpool on a real file: %v", err)
	}
	if raw, err := os.ReadFile(name); err != nil || string(raw) != "log line\n" { //nolint:gosec // G304: the test's own temp file (os.CreateTemp under its t.TempDir()), read back after the spool wrote it (fix-lint-gosec, R-LG-4)
		t.Fatalf("the spool's bytes: %q, %v", raw, err)
	}
	// The failing close: the write succeeded, the close's error surfaces.
	g := newFile(t)
	gname := filepath.Base(g.Name())
	err := writeSpool(&closeFails{g}, []byte("log line\n"))
	if err == nil || !strings.Contains(err.Error(), "close") || !strings.Contains(err.Error(), gname) {
		t.Fatalf("writeSpool swallowed the close error: got %v, want an error naming the close and %s", err, gname)
	}
	// The failing write: its own error surfaces (an already closed file).
	h := newFile(t)
	_ = h.Close()
	if err := writeSpool(h, []byte("x")); err == nil || !strings.Contains(err.Error(), "file already closed") {
		t.Fatalf("writeSpool swallowed the write error: got %v, want the write's error", err)
	}
}
