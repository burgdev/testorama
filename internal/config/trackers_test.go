// Trackers config tests (catch-up review #4 F2): the [trackers] TOML
// section — the netguard hardening opt-in for the outbound tracker
// fetch lane (default OFF: on-prem Jira Data Center at private
// addresses is a legitimate target), the strict key set, and the
// default posture a file-less boot keeps.
package config

import (
	"strings"
	"testing"
)

// TestTrackersSectionApplies: [trackers] netguard = true resolves
// through the full file layer onto Config.
func TestTrackersSectionApplies(t *testing.T) {
	useConfigFile(t, writeConfigFile(t, "testorama.toml", `
[trackers]
netguard = true
`))
	c, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	if !c.Trackers.Netguard {
		t.Fatalf("trackers.netguard must apply, got %+v", c.Trackers)
	}
	if !c.FileSet["trackers.netguard"] {
		t.Fatal("trackers.netguard must be FileSet-marked (source attribution)")
	}
}

// TestTrackersNetguardDefaultOff: the knob's zero value is the shipped
// posture — no [trackers] section (or an explicit false) boots
// unguarded, because private tracker targets are legitimate by default.
func TestTrackersNetguardDefaultOff(t *testing.T) {
	for name, file := range map[string]string{
		"no section":   "",
		"explicit off": "[trackers]\nnetguard = false\n",
	} {
		if file == "" {
			continue // bare FromEnv below covers the absent-section arm
		}
		useConfigFile(t, writeConfigFile(t, "testorama.toml", file))
		c, err := FromEnv()
		if err != nil {
			t.Fatalf("%s: FromEnv: %v", name, err)
		}
		if c.Trackers.Netguard {
			t.Fatalf("%s: netguard must stay off", name)
		}
	}
	// Absent section: bare resolution (no pinned file) keeps zero value.
	c, err := FromEnv()
	if err != nil {
		t.Fatalf("bare FromEnv: %v", err)
	}
	if c.Trackers.Netguard {
		t.Fatal("absent [trackers] section must boot unguarded")
	}
}

// TestTrackersSectionStrict: the closed key set and the bool contract —
// unknown keys refuse with a suggestion, non-bool values fail the TOML
// decode with file context (strict validation at the source).
func TestTrackersSectionStrict(t *testing.T) {
	for _, tc := range []struct{ name, file, want string }{
		{"typo key", "[trackers]\nnetgaurd = true\n", "netguard"},
		{"unknown key", "[trackers]\nallow_private_hosts = true\n", "unknown key"},
		{"string not bool", "[trackers]\nnetguard = \"yes\"\n", "testorama.toml"},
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
