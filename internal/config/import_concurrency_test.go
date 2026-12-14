package config

// import_concurrency_test.go — TESTORAMA_IMPORT_CONCURRENCY (openspec
// add-import-parallel): the walk-pool knob rides the Imports view,
// validated loudly at boot like the house env knobs (bounds 1..16,
// default 6).

import (
	"strings"
	"testing"
)

// TestImportConcurrencyEnvKnob pins resolution + loud validation: the
// env overlays the Imports view; garbage and out-of-range values fail
// FromEnv with the knob's name in the error.
func TestImportConcurrencyEnvKnob(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		c, err := FromEnv()
		if err != nil {
			t.Fatal(err)
		}
		if got := c.Imports.WithDefaults().Concurrency; got != 6 {
			t.Fatalf("default Imports.Concurrency = %d, want 6", got)
		}
	})

	t.Run("env applies", func(t *testing.T) {
		t.Setenv("TESTORAMA_IMPORT_CONCURRENCY", "4")
		c, err := FromEnv()
		if err != nil {
			t.Fatal(err)
		}
		if got := c.Imports.WithDefaults().Concurrency; got != 4 {
			t.Fatalf("env-overridden Imports.Concurrency = %d, want 4", got)
		}
	})

	t.Run("bounds", func(t *testing.T) {
		t.Setenv("TESTORAMA_IMPORT_CONCURRENCY", "1")
		if _, err := FromEnv(); err != nil {
			t.Fatalf("lower bound 1 rejected: %v", err)
		}
		t.Setenv("TESTORAMA_IMPORT_CONCURRENCY", "16")
		if _, err := FromEnv(); err != nil {
			t.Fatalf("upper bound 16 rejected: %v", err)
		}
		for _, v := range []string{"0", "17", "-2", "soon"} {
			t.Setenv("TESTORAMA_IMPORT_CONCURRENCY", v)
			_, err := FromEnv()
			if err == nil {
				t.Fatalf("TESTORAMA_IMPORT_CONCURRENCY=%q accepted, want loud boot error", v)
			}
			if !strings.Contains(err.Error(), "TESTORAMA_IMPORT_CONCURRENCY") {
				t.Fatalf("error must name the knob: %v", err)
			}
		}
	})

	t.Run("hand-built views clamp", func(t *testing.T) {
		if got := (Imports{Concurrency: 99}).WithDefaults().Concurrency; got != 16 {
			t.Fatalf("hand-built 99 → %d, want clamp to 16", got)
		}
		if got := (Imports{Concurrency: -3}).WithDefaults().Concurrency; got != 1 {
			t.Fatalf("hand-built -3 → %d, want clamp to 1", got)
		}
		if got := (Imports{}).WithDefaults().Concurrency; got != 6 {
			t.Fatalf("zero view → %d, want default 6", got)
		}
	})
}
