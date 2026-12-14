// Trackers config tests (fix-b4-musts B4-02): the [trackers] TOML
// section — the operator egress allowlist for the outbound tracker
// fetch lane (the SSRF guard itself is ALWAYS on; on-prem Jira Data
// Center at private addresses is admitted host by host), the strict
// key set, and the default posture a file-less boot keeps. The old
// `netguard` opt-in is RETIRED: the default flipped to guarded, so the
// knob no longer exists and old configs fail loudly at the strict
// decode (with the nearest-key suggestion).
package config

import (
	"reflect"
	"strings"
	"testing"
)

// TestTrackersSectionApplies: [trackers] allow_private_hosts resolves
// through the full file layer onto Config.
func TestTrackersSectionApplies(t *testing.T) {
	useConfigFile(t, writeConfigFile(t, "testorama.toml", `
[trackers]
allow_private_hosts = ["jira.corp.local", "10.0.0.0/8"]
`))
	c, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	want := []string{"jira.corp.local", "10.0.0.0/8"}
	if !reflect.DeepEqual(c.Trackers.AllowPrivateHosts, want) {
		t.Fatalf("trackers.allow_private_hosts must apply, got %+v", c.Trackers)
	}
	if !c.FileSet["trackers.allow_private_hosts"] {
		t.Fatal("trackers.allow_private_hosts must be FileSet-marked (source attribution)")
	}
}

// TestTrackersAllowlistDefaultEmpty: the knob's zero value is the
// shipped posture — no [trackers] section (or an empty list) boots with
// NO private hosts admitted: every outbound tracker dial stays behind
// the default-deny guard.
func TestTrackersAllowlistDefaultEmpty(t *testing.T) {
	for name, file := range map[string]string{
		"no section":     "",
		"explicit empty": "[trackers]\nallow_private_hosts = []\n",
	} {
		if file == "" {
			continue // bare FromEnv below covers the absent-section arm
		}
		useConfigFile(t, writeConfigFile(t, "testorama.toml", file))
		c, err := FromEnv()
		if err != nil {
			t.Fatalf("%s: FromEnv: %v", name, err)
		}
		if len(c.Trackers.AllowPrivateHosts) != 0 {
			t.Fatalf("%s: allowlist must stay empty", name)
		}
	}
	// Absent section: bare resolution (no pinned file) keeps zero value.
	c, err := FromEnv()
	if err != nil {
		t.Fatalf("bare FromEnv: %v", err)
	}
	if len(c.Trackers.AllowPrivateHosts) != 0 {
		t.Fatal("absent [trackers] section must boot with an empty allowlist")
	}
}

// TestTrackersSectionStrict: the closed key set — unknown keys refuse
// with a suggestion, and the RETIRED netguard key fails the strict
// decode too (the flip is not silent: an old config names its dead
// knob and the nearest live key).
func TestTrackersSectionStrict(t *testing.T) {
	for _, tc := range []struct{ name, file, want string }{
		{"typo key", "[trackers]\nallow_private_hsts = [\"x\"]\n", "allow_private_hosts"},
		{"retired netguard key", "[trackers]\nnetguard = true\n", "netguard"},
		{"wrong type", "[trackers]\nallow_private_hosts = \"yes\"\n", "testorama.toml"},
	} {
		path := writeConfigFile(t, "testorama.toml", tc.file)
		_, err := loadConfigFile(path)
		if err == nil {
			t.Errorf("%s: accepted, want error containing %q", tc.name, tc.want)
			continue
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %q missing %q", tc.name, err, tc.want)
		}
	}
}
