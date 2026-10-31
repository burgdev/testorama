package triage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Invalid exclude regexes fail at LOAD (config-load posture), naming the
// pattern — a silently dropped exclusion silently changes every
// fingerprint, and thereby defect identity.
func TestSettingsInvalidExcludeRegexFailsLoad(t *testing.T) {
	dir := t.TempDir()
	yaml := "fingerprint:\n  exclude:\n    - \"[unclosed\"\n"
	if err := os.WriteFile(filepath.Join(dir, "triage.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := LoadSettings(dir)
	if err == nil {
		t.Fatal("invalid exclude pattern must fail load")
	}
	if !strings.Contains(err.Error(), "[unclosed") || !strings.Contains(err.Error(), "exclude") {
		t.Fatalf("error must name the pattern and the knob: %v", err)
	}
}

func TestSettingsValidExcludeLoads(t *testing.T) {
	dir := t.TempDir()
	yaml := "fingerprint:\n  exclude:\n    - \"node_modules\"\n"
	if err := os.WriteFile(filepath.Join(dir, "triage.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := LoadSettings(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Fingerprint.Exclude) != 1 {
		t.Fatalf("valid pattern dropped: %+v", s.Fingerprint.Exclude)
	}
}

// Malformed env knobs fail loudly, naming the variable (same posture as
// the shared config loader) — never a silent fall-back to defaults.
func TestSettingsEnvKnobsFailLoudly(t *testing.T) {
	cases := []struct {
		name, key, val string
	}{
		{"int", "TESTORAMA_TRIAGE_FP_LINES", "twelve"},
		{"days", "TESTORAMA_TRIAGE_VERIFY_DAYS", "soon"},
		{"poll", "TESTORAMA_TRIAGE_POLL_MS", "fast"},
		{"sweep", "TESTORAMA_TRIAGE_SWEEP_MS", "-x"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv(c.key, c.val)
			_, err := LoadSettings("")
			if err == nil {
				t.Fatalf("%s=%q must fail load", c.key, c.val)
			}
			if !strings.Contains(err.Error(), c.key) {
				t.Fatalf("error must name the variable %s: %v", c.key, err)
			}
		})
	}
}

func TestSettingsEnvBoolFailsLoudly(t *testing.T) {
	t.Setenv("TESTORAMA_TRIAGE_AUTO_MUTE", "maybe")
	_, err := LoadSettings("")
	if err == nil {
		t.Fatal("malformed boolean must fail load")
	}
	if !strings.Contains(err.Error(), "TESTORAMA_TRIAGE_AUTO_MUTE") {
		t.Fatalf("error must name the variable: %v", err)
	}
}

func TestSettingsEnvValidBoolAcceptsSynonyms(t *testing.T) {
	for _, v := range []string{"0", "false", "no", "off"} {
		t.Setenv("TESTORAMA_TRIAGE_AUTO_MUTE", v)
		s, err := LoadSettings("")
		if err != nil {
			t.Fatalf("%q must parse: %v", v, err)
		}
		if s.AutoMuteKnown {
			t.Fatalf("%q must parse false", v)
		}
	}
}

func TestSettingsEnvExcludeInvalidRegexFailsLoad(t *testing.T) {
	t.Setenv("TESTORAMA_TRIAGE_FP_EXCLUDE", "ok-pattern; (broken")
	_, err := LoadSettings("")
	if err == nil {
		t.Fatal("invalid env exclude pattern must fail load")
	}
	if !strings.Contains(err.Error(), "(broken") {
		t.Fatalf("error must name the pattern: %v", err)
	}
}
