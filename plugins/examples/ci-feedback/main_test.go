package main

// main_test.go — pins the default state-path resolution: the host-set
// plugin dir wins; an UNSET dir falls back to the working directory —
// never the bare "/state.json" on the root filesystem (an empty
// TESTORAMA_PLUGIN_DIR concatenated with a path separator used to land
// exactly there).

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultStatePathResolution(t *testing.T) {
	cases := []struct {
		name      string
		pluginDir string // TESTORAMA_PLUGIN_DIR value ("": unset-ish)
	}{
		{"host-set plugin dir", "/srv/plugins/ci-feedback"},
		{"plugin dir with padding", "  /srv/plugins/cif  "},
		{"empty plugin dir", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("TESTORAMA_PLUGIN_DIR", c.pluginDir)
			got := defaultStatePath()
			if got == "/state.json" || got == "state.json" {
				t.Fatalf("resolved %q: root-filesystem fallback guard failed", got)
			}
			trim := strings.TrimSpace(c.pluginDir)
			if trim != "" {
				want := filepath.Join(trim, "state.json")
				if got != want {
					t.Fatalf("plugin dir set: got %q, want %q", got, want)
				}
				return
			}
			// Empty dir: under the working directory, not the root.
			wd, err := os.Getwd()
			if err != nil {
				t.Fatal(err)
			}
			want := filepath.Join(wd, "state.json")
			if got != want {
				t.Fatalf("empty dir: got %q, want cwd fallback %q", got, want)
			}
			if !strings.HasPrefix(got, wd) {
				t.Fatalf("empty dir: %q escapes the working directory %q", got, wd)
			}
		})
	}
}

// TestStateRoundTripAndCorruption pins the store: round-trip, corrupt
// file → fresh (never fatal — the probe re-derives posted runs), and
// the FIFO run-record cap.
func TestStateRoundTripAndCorruption(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	store := &fileStateStore{path: path}

	st := newState()
	st.seen("ev-1")
	r := st.run("demo", "run-1")
	r.settle(targetGitHub, targetPosted, "")
	r.Attempts[targetGitLab] = 2
	if err := store.Save(st); err != nil {
		t.Fatal(err)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !got.hasSeen("ev-1") {
		t.Fatal("seen ring lost")
	}
	if o, ok := got.run("demo", "run-1").settled(targetGitHub); !ok || o != targetPosted {
		t.Fatalf("settle lost: %v %v", o, ok)
	}
	if got.run("demo", "run-1").Attempts[targetGitLab] != 2 {
		t.Fatal("attempts lost")
	}

	// Corrupt file: fresh, never fatal.
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	fresh, err := store.Load()
	if err != nil || fresh.hasSeen("ev-1") {
		t.Fatalf("corrupt state must start fresh: %v %v", fresh, err)
	}

	// FIFO cap: the oldest records fall out at runRecordCap.
	st2 := newState()
	for i := 0; i < runRecordCap+10; i++ {
		st2.run("p", fmt.Sprintf("run-%d", i))
	}
	if len(st2.Runs) > runRecordCap {
		t.Fatalf("run records = %d, want ≤ %d", len(st2.Runs), runRecordCap)
	}
	if _, ok := st2.Runs[runKey("p", "run-0")]; ok {
		t.Fatal("oldest record survived the cap")
	}
	if _, ok := st2.Runs[runKey("p", fmt.Sprintf("run-%d", runRecordCap+9))]; !ok {
		t.Fatal("newest record pruned")
	}
}
