// FIX-review regression tests (change add-auth-config): unreadable config
// files fail the load (last-good, not silent skip), admin-token rotation
// stores a digest, export redacts DSN credentials, import reports dir-only
// keys it would drop.
package config

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func skipIfRoot(t *testing.T) {
	t.Helper()
	// chmod is not a permission barrier for root (root reads 0000 files).
	if os.Geteuid() == 0 {
		t.Skip("running as root: chmod-0000 does not block reads")
	}
}

// --- 3: unreadable-but-present file fails the load ---------------------------------

func TestLoadDirUnreadableFileFails(t *testing.T) {
	skipIfRoot(t)
	dir := writeTree(t, map[string]string{"testorama.yaml": "auth:\n  mode: keys\n"})
	if err := os.Chmod(filepath.Join(dir, "testorama.yaml"), 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(dir, "testorama.yaml"), 0o600) })
	_, err := LoadDir(dir)
	if err == nil {
		t.Fatal("unreadable-but-present file silently skipped (degraded load)")
	}
	if !strings.Contains(err.Error(), "unreadable") {
		t.Fatalf("error must name the unreadable file: %v", err)
	}
}

func TestManagerReloadUnreadableKeepsLastGood(t *testing.T) {
	skipIfRoot(t)
	dir := writeTree(t, map[string]string{"testorama.yaml": "limits:\n  max_body_mb: 20\n"})
	t.Setenv("TESTORAMA_MAX_BODY", "")
	t.Setenv("TESTORAMA_AUTH", "")
	env, _ := FromEnv()
	m, err := NewManager(env, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(dir, "testorama.yaml"), 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(dir, "testorama.yaml"), 0o600) })
	snap, err := m.Reload()
	if err == nil {
		t.Fatal("reload with unreadable config accepted")
	}
	if snap.Err == nil {
		t.Fatal("last-good alarm not raised")
	}
	if m.Effective().Limits.MaxBodyBytes != 20<<20 {
		t.Fatalf("last good not kept: %d", m.Effective().Limits.MaxBodyBytes)
	}
}

// --- 2: admin-token rotation stores a digest ---------------------------------------

func TestSetAdminTokenStoresDigestNotPlaintext(t *testing.T) {
	s := NewSettings(settingsDB(t), nil)
	ctx := context.Background()
	token := "tor_rotatedadmintoken4567890123456789"
	if _, err := s.SetAdminToken(ctx, token, "admin", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	stored, ok, err := s.AdminTokenDigest(ctx)
	if err != nil || !ok {
		t.Fatalf("digest read: %q %v %v", stored, ok, err)
	}
	if stored == token || strings.Contains(stored, "tor_") {
		t.Fatalf("RAW token stored, not a digest: %q", stored)
	}
	// the digest must be the bootstrap-compatible sha256 hex
	sum := sha256.Sum256([]byte(token))
	if stored != hex.EncodeToString(sum[:]) {
		t.Fatalf("stored digest is not sha256(token) hex: %q", stored)
	}
	if _, err := hex.DecodeString(stored); err != nil {
		t.Fatalf("stored digest is not hex-decodable (bootstrap would lock out): %v", err)
	}
	// secret-typed: never rendered back
	view, _, err := s.Get(ctx, "auth.admin_token")
	if err != nil {
		t.Fatal(err)
	}
	if !view.Secret || view.Value != "" {
		t.Fatalf("rotated token rendered back: %+v", view)
	}
}

// --- 7: export redacts DSN/storage credentials -------------------------------------

func TestExportRedactsURLCredentials(t *testing.T) {
	snap := &Snapshot{
		Eff: &Config{ //nolint:gosec // G101: the redaction test's fixture: a DSN or URL with a password (a secret key), which the export and the redactor must mask; never deployed (fix-lint-gosec, R-LG-9)
			DBURL:      "postgres://testorama:supersecretpw@db.internal:5432/testorama",
			StorageURL: "s3://reports?region=eu-west-1&secret_key=AKIAEXAMPLE",
			AuthMode:   AuthKeys,
		},
		Sources: map[string]string{},
	}
	out := string(ExportYAML(snap, false))
	if strings.Contains(out, "supersecretpw") || strings.Contains(out, "AKIAEXAMPLE") {
		t.Fatalf("export leaked DSN/storage credentials:\n%s", out)
	}
	// shape survives for drift triage (scheme + host + path)
	if !strings.Contains(out, "postgres://testorama:REDACTED@db.internal:5432/testorama") {
		t.Fatalf("db URL shape not preserved:\n%s", out)
	}
	if !strings.Contains(out, "secret_key=REDACTED") {
		t.Fatalf("secret query param not masked:\n%s", out)
	}
}

func TestRedactURLNonURLsPassThrough(t *testing.T) {
	for _, in := range []string{
		"fs:///var/lib/testorama/objects",
		"sqlite:///srv/testorama/test.db",
		"s3://reports?region=eu-west-1&pathstyle=1",
	} {
		if got := RedactURL(in); got != in {
			t.Fatalf("cred-less URL %q rewritten to %q", in, got)
		}
	}
	if got := RedactURL("mysql://u:hush@h:3306/x"); got != "mysql://u:REDACTED@h:3306/x" { //nolint:gosec // G101: the redaction test's fixture: a DSN or URL with a password (a secret key), which the export and the redactor must mask; never deployed (fix-lint-gosec, R-LG-9)
		t.Fatalf("password not masked: %q", got)
	}
}

// --- 8: import reports dir-only keys it drops --------------------------------------

func TestImportReportsDirOnlyDroppedKeys(t *testing.T) {
	dir := writeTree(t, map[string]string{"testorama.yaml": "limits:\n  max_body_mb: 20\n"})
	t.Setenv("TESTORAMA_MAX_BODY", "")
	t.Setenv("TESTORAMA_AUTH", "")
	env, _ := FromEnv()
	m, err := NewManager(env, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	// import WITHOUT limits: the dir-only max_body_mb would silently
	// regress to the default on the next reload — the diff must say so
	// instead of reporting "no change".
	diff, err := ImportFile(dir, []byte("auth:\n  mode: keys\n"), m.Current())
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(diff, "\n")
	if !strings.Contains(joined, "limits.max_body_mb") || !strings.Contains(joined, "dropped") {
		t.Fatalf("dir-only drop not reported: %v", diff)
	}
	// a full import (carrying the key) reports nothing dropped
	diff, err = ImportFile(dir, []byte("auth:\n  mode: keys\nlimits:\n  max_body_mb: 20\n"), m.Current())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(diff, "\n"), "dropped") {
		t.Fatalf("false drop report: %v", diff)
	}
}

// dbOverrideKeys / secretsCheck are pinned by cmd/testorama/doctor_test.go
// (they live in package main with the doctor wiring).
