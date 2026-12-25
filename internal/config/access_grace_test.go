package config

// access_grace_test.go — the access-grace key's load pins (openspec
// add-access-aware-retention, design §3.1, task 4.2): the key loads from
// retention.yaml (0 legal, negative refused with the file named), and the
// per-project override validates the same non-negative law with the
// project file named.

import (
	"testing"
)

func TestAccessGraceKeyLoads(t *testing.T) {
	// The key loads (0 is legal: the grace OFF).
	dir := writeTree(t, map[string]string{"retention.yaml": "access_grace_days: 0\n"})
	dc, err := LoadDir(dir)
	if err != nil {
		t.Fatalf("access_grace_days: 0 must load: %v", err)
	}
	if dc.Retention == nil || dc.Retention.AccessGraceDays == nil || *dc.Retention.AccessGraceDays != 0 {
		t.Fatalf("retention = %+v", dc.Retention)
	}
	// A positive value loads.
	dir = writeTree(t, map[string]string{"retention.yaml": "access_grace_days: 30\n"})
	dc, err = LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := *dc.Retention.AccessGraceDays; got != 30 {
		t.Fatalf("access_grace_days = %d, want 30", got)
	}
}

func TestAccessGraceNegativeRefused(t *testing.T) {
	// The global key: refused at load, the file named (the config
	// precedence law — the last-good snapshot stands on a reload).
	dir := writeTree(t, map[string]string{"retention.yaml": "access_grace_days: -1\n"})
	_, err := LoadDir(dir)
	if err == nil || !contains(err.Error(), "retention.yaml") {
		t.Fatalf("a negative access_grace_days must be refused naming the file, got: %v", err)
	}
	// The per-project override: the same law, the project file named.
	dir = writeTree(t, map[string]string{"projects/ci.yaml": "retention:\n  access_grace_days: -7\n"})
	_, err = LoadDir(dir)
	if err == nil || !contains(err.Error(), "projects/ci.yaml") {
		t.Fatalf("a negative project access_grace_days must be refused naming the file, got: %v", err)
	}
	// The project key's 0 is legal too.
	dir = writeTree(t, map[string]string{"projects/ci.yaml": "retention:\n  access_grace_days: 0\n"})
	if _, err := LoadDir(dir); err != nil {
		t.Fatalf("a project access_grace_days of 0 must load: %v", err)
	}
}
