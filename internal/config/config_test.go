package config

import (
	"strings"
	"testing"
)

// TestFromEnvRejectsMalformedInts pins fail-loudly config: a malformed
// integer knob is an error, not a silent fallback to the default (matching
// TESTORAMA_DISK_CAP's behavior).
func TestFromEnvRejectsMalformedInts(t *testing.T) {
	cases := []struct{ key, value string }{
		{"TESTORAMA_MAX_BODY", "lots"},
		{"TESTORAMA_MAX_FILE", "50MB"},
		{"TESTORAMA_MAX_PARTS", "many"},
		{"TESTORAMA_ZIP_FACTOR", "10x"},
	}
	// Valid values for the other knobs so the malformed one is the sole cause.
	valid := map[string]string{
		"TESTORAMA_MAX_BODY":   "100",
		"TESTORAMA_MAX_FILE":   "50",
		"TESTORAMA_MAX_PARTS":  "20000",
		"TESTORAMA_ZIP_FACTOR": "10",
	}
	for _, tc := range cases {
		t.Run(tc.key, func(t *testing.T) {
			for k, v := range valid {
				t.Setenv(k, v)
			}
			t.Setenv(tc.key, tc.value)
			if _, err := FromEnv(); err == nil {
				t.Errorf("%s=%q accepted, want a loud error", tc.key, tc.value)
			} else if !strings.Contains(err.Error(), tc.key) {
				t.Errorf("error does not name the bad knob %s: %v", tc.key, err)
			}
		})
	}
}

// TestFromEnvAcceptsValidInts covers the happy path (including the new
// parts/zip-factor knobs) and rejects non-positive values.
func TestFromEnvAcceptsValidInts(t *testing.T) {
	t.Setenv("TESTORAMA_MAX_BODY", "1")
	t.Setenv("TESTORAMA_MAX_FILE", "2")
	t.Setenv("TESTORAMA_MAX_PARTS", "7")
	t.Setenv("TESTORAMA_ZIP_FACTOR", "3")
	c, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	if c.Limits.MaxBodyBytes != 1<<20 || c.Limits.MaxFileBytes != 2<<20 ||
		c.Limits.MaxMultipartParts != 7 || c.Limits.ZipBombFactor != 3 {
		t.Fatalf("limits = %+v", c.Limits)
	}

	t.Setenv("TESTORAMA_MAX_PARTS", "0")
	if _, err := FromEnv(); err == nil {
		t.Fatal("TESTORAMA_MAX_PARTS=0 accepted, want positive-limits error")
	}
}

// TestFromEnvRejectsMalformedDiskCap keeps the DISK_CAP contract visible.
func TestFromEnvRejectsMalformedDiskCap(t *testing.T) {
	t.Setenv("TESTORAMA_DISK_CAP", "1.5")
	if _, err := FromEnv(); err == nil {
		t.Fatal("TESTORAMA_DISK_CAP=1.5 accepted, want error")
	}
}

// TestPublicAttachmentsFlag pins the server.public_attachments knob: the
// default is OFF (every response private — attachments can be sensitive),
// the env var turns it on, and the TOML file key works with env still
// winning.
func TestPublicAttachmentsFlag(t *testing.T) {
	c, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if c.PublicAttachments {
		t.Fatal("default PublicAttachments = true, want false (private everywhere)")
	}

	t.Setenv("TESTORAMA_PUBLIC_ATTACHMENTS", "1")
	c, err = FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if !c.PublicAttachments {
		t.Fatal("TESTORAMA_PUBLIC_ATTACHMENTS=1 did not flip the flag")
	}
}

// TestPublicAttachmentsFileKey pins the TOML spelling: [server]
// public_attachments = true reaches the resolved config.
func TestPublicAttachmentsFileKey(t *testing.T) {
	path := writeConfigFile(t, "flag.toml", `
[server]
public_attachments = true
`)
	useConfigFile(t, path)
	c, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if !c.PublicAttachments {
		t.Fatal("server.public_attachments = true did not reach the resolved config")
	}
}

// TestMigrateOnBootKnob pins the server.migrate_on_boot knob (controlled
// migrations): the default is TRUE — serve migrates at boot, the zero-ops
// single-binary contract — and the env spelling accepts the
// strconv.ParseBool forms in both directions (0/false opts out, 1/true
// back on).
func TestMigrateOnBootKnob(t *testing.T) {
	c, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if !c.MigrateOnBoot {
		t.Fatal("default MigrateOnBoot = false, want true (the zero-ops boot migrates)")
	}
	for env, want := range map[string]bool{
		"0": false, "false": false,
		"1": true, "true": true,
	} {
		t.Setenv("TESTORAMA_MIGRATE_ON_BOOT", env)
		c, err := FromEnv()
		if err != nil {
			t.Fatal(err)
		}
		if c.MigrateOnBoot != want {
			t.Errorf("TESTORAMA_MIGRATE_ON_BOOT=%s: MigrateOnBoot = %v, want %v", env, c.MigrateOnBoot, want)
		}
	}
}

// TestMigrateOnBootFileKey pins the TOML spelling: [server]
// migrate_on_boot = false reaches the resolved config with FileSet
// attribution, and env still wins over the file (the layering contract).
func TestMigrateOnBootFileKey(t *testing.T) {
	path := writeConfigFile(t, "flag.toml", `
[server]
migrate_on_boot = false
`)
	useConfigFile(t, path)
	c, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if c.MigrateOnBoot {
		t.Fatal("server.migrate_on_boot = false did not reach the resolved config")
	}
	if !c.FileSet["TESTORAMA_MIGRATE_ON_BOOT"] {
		t.Fatal("server.migrate_on_boot not attributed in FileSet")
	}
	// Env beats the file (12-factor layering).
	t.Setenv("TESTORAMA_MIGRATE_ON_BOOT", "1")
	c, err = FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if !c.MigrateOnBoot {
		t.Fatal("TESTORAMA_MIGRATE_ON_BOOT=1 must win over server.migrate_on_boot = false")
	}
}

// TestValidateOrgRoutingRejectsProtocolRelative pins fix-codeql-first-sweep M7:
// protocol-relative // and /\ prefixes are refused while valid /o passes.
func TestValidateOrgRoutingRejectsProtocolRelative(t *testing.T) {
	for _, bad := range []string{"//o", `/\o`, "//", `/\`, "o", "/"} {
		if err := ValidateOrgRouting("", bad); err == nil {
			t.Errorf("ValidateOrgRouting(\"\", %q) = nil, want error", bad)
		}
	}
	if err := ValidateOrgRouting("", "/o"); err != nil {
		t.Errorf("ValidateOrgRouting(\"\", \"/o\") = %v, want nil", err)
	}
}
