package main

// main_test.go — pins the default state-path resolution: the host-set
// plugin dir wins; an UNSET dir falls back to the working directory —
// never the bare "/state.json" on the root filesystem (an empty
// TESTORAMA_PLUGIN_DIR concatenated with a path separator used to land
// exactly there).

import (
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
		{"host-set plugin dir", "/srv/plugins/defect-automation"},
		{"plugin dir with padding", "  /srv/plugins/da  "},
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
