package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestPayloadRefPathConfinement (review finding: arbitrary file read)
// pins that a ref drawn from a CRAFTED bundle's database can never
// resolve outside the bundle's Data directory — no separator traversal,
// no dot-dot, no drive letter, and no symlink escape. Every refused
// ref yields "" (the caller treats that as no attachment, never a
// read), and the byte-level assertions pin the exact behavior.
func TestPayloadRefPathConfinement(t *testing.T) {
	dir := t.TempDir()
	dataDir := filepath.Join(dir, "Data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// a legitimate store file exists
	legit := filepath.Join(dataDir, "data.0~abc123")
	if err := os.WriteFile(legit, []byte("payload"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("a valid single-element ref resolves inside Data", func(t *testing.T) {
		got := payloadRefPath(dir, "0~abc123")
		if got != legit {
			t.Fatalf("got %q, want %q", got, legit)
		}
	})

	refusals := map[string]string{
		"separator traversal (unix)":  "x/../../../etc/passwd",
		"separator traversal (win)":   `x\..\..\..\windows\win.ini`,
		"bare dot-dot":                "..",
		"dot-dot inside the element":  "0~..evil",
		"dot as ref":                  ".",
		"empty ref":                   "",
		"drive letter (win)":          "C:evil",
		"leading slash (absolute)":    "/etc/passwd",
		"embedded null-ish separator": "a/b",
	}
	for name, ref := range refusals {
		t.Run("refused: "+name, func(t *testing.T) {
			if got := payloadRefPath(dir, ref); got != "" {
				t.Fatalf("ref %q resolved to %q, want \"\" (refused)", ref, got)
			}
		})
	}

	t.Run("a symlink planted in Data cannot escape", func(t *testing.T) {
		outside := filepath.Join(t.TempDir(), "secret.txt")
		if err := os.WriteFile(outside, []byte("secret"), 0o644); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(dataDir, "data.0~link")
		if err := os.Symlink(outside, link); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		defer os.Remove(link)
		if got := payloadRefPath(dir, "0~link"); got != "" {
			t.Fatalf("symlink escape resolved to %q, want \"\" (refused)", got)
		}
	})
}
