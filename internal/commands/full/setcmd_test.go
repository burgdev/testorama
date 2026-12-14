// setcmd_test.go — unit tests for the set group's helpers (review
// findings): the binary quota parser (gb = gib = gi = GiB semantics),
// the unknown-field probe that protects operator YAML from a silent
// normalize-drop, and the set project write path end to end in-process —
// refuse-without---force, --force normalize, --retention-days=0 clears,
// and the staged LoadDir validation that must refuse BEFORE any write
// lands on the operator's dir.
package full

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
)

func TestParseQuotaSize(t *testing.T) {
	gib, mib, kib := int64(1)<<30, int64(1)<<20, int64(1)<<10
	cases := []struct {
		in   string
		want int64
	}{
		{"10gb", 10 * gib},
		{"10GiB", 10 * gib},
		{"10gib", 10 * gib},
		{"10gi", 10 * gib},
		{"10Gi", 10 * gib},
		{"500mb", 500 * mib},
		{"512MiB", 512 * mib},
		{"512mi", 512 * mib},
		{"2kb", 2 * kib},
		{"2KiB", 2 * kib},
		{"1tb", int64(1) << 40},
		{"1TiB", int64(1) << 40},
		{"1ti", int64(1) << 40},
		{"1073741824", 1073741824},
		{"0", 0},
		{"1b", 1},
		{" 8GB ", 8 * gib}, // case + surrounding whitespace
	}
	for _, tc := range cases {
		got, err := parseQuotaSize(tc.in)
		if err != nil || got != tc.want {
			t.Errorf("parseQuotaSize(%q) = %d, %v; want %d", tc.in, got, err, tc.want)
		}
	}
	for _, bad := range []string{"", "gb", "-5gb", "10zb", "1.5gb", "ten gb"} {
		if n, err := parseQuotaSize(bad); err == nil {
			t.Errorf("parseQuotaSize(%q) = %d, want an error", bad, n)
		}
	}
}

func TestUnknownYAMLFields(t *testing.T) {
	known := []byte("retention:\n  days: 5\nstorage:\n  quota_bytes: 10737418240\n")
	if got := unknownYAMLFields(known, &config.ProjectFile{}); len(got) != 0 {
		t.Fatalf("known fields flagged as unknown: %v", got)
	}
	extra := []byte("retention:\n  days: 5\nfrobnicate: true\nstorage:\n  quota_bytes: 1\n")
	got := unknownYAMLFields(extra, &config.ProjectFile{})
	if len(got) != 1 || got[0] != "frobnicate" {
		t.Fatalf("unknown fields = %v, want [frobnicate]", got)
	}
}

// setProjectHarness points TESTORAMA_CONFIG_DIR at a scratch dir and
// returns the projects/<id>.yaml path for the given project id.
func setProjectHarness(t *testing.T, id string) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TESTORAMA_CONFIG_DIR", dir)
	return filepath.Join(dir, "projects", id+".yaml")
}

func TestSetProjectRefusesUnknownFieldsWithoutForce(t *testing.T) {
	path := setProjectHarness(t, "acme")
	original := []byte("# operator-managed\nfrobnicate: true\nretention:\n  days: 5\n")
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}

	err := setProjectCmd([]string{"acme", "--quota", "10gb"})
	if err == nil || !strings.Contains(err.Error(), "--force") || !strings.Contains(err.Error(), "frobnicate") {
		t.Fatalf("want refusal naming the unknown field and --force, got: %v", err)
	}
	after, rerr := os.ReadFile(path) //nolint:gosec // G304: the test's own path, a child of t.TempDir() (fix-lint-gosec, R-LG-4)
	if rerr != nil || string(after) != string(original) {
		t.Fatalf("refused write must leave the file byte-identical:\n%q\nerr=%v", after, rerr)
	}

	// --force normalizes: unknown field dropped, quota recorded (binary GiB)
	if err := setProjectCmd([]string{"acme", "--quota", "10gb", "--force"}); err != nil {
		t.Fatalf("force write: %v", err)
	}
	normalized, _ := os.ReadFile(path) //nolint:gosec // G304: the test's own path, a child of t.TempDir() (fix-lint-gosec, R-LG-4)
	if strings.Contains(string(normalized), "frobnicate") {
		t.Fatalf("--force kept the unknown field:\n%s", normalized)
	}
	if !strings.Contains(string(normalized), "10737418240") { // 10 GiB
		t.Fatalf("quota not recorded as 10 GiB bytes:\n%s", normalized)
	}
	if !strings.Contains(string(normalized), "days: 5") {
		t.Fatalf("--force dropped a KNOWN field:\n%s", normalized)
	}
}

func TestSetProjectRetentionZeroClears(t *testing.T) {
	path := setProjectHarness(t, "acme")
	if err := setProjectCmd([]string{"acme", "--retention-days", "30"}); err != nil {
		t.Fatalf("set retention: %v", err)
	}
	set, _ := os.ReadFile(path) //nolint:gosec // G304: the test's own path, a child of t.TempDir() (fix-lint-gosec, R-LG-4)
	if !strings.Contains(string(set), "days: 30") {
		t.Fatalf("retention not written:\n%s", set)
	}
	if err := setProjectCmd([]string{"acme", "--retention-days", "0"}); err != nil {
		t.Fatalf("clear retention: %v", err)
	}
	cleared, _ := os.ReadFile(path) //nolint:gosec // G304: the test's own path, a child of t.TempDir() (fix-lint-gosec, R-LG-4)
	if strings.Contains(string(cleared), "days: 30") {
		t.Fatalf("--retention-days=0 must clear the override:\n%s", cleared)
	}
	if _, err := config.LoadDir(filepath.Dir(filepath.Dir(path))); err != nil {
		t.Fatalf("cleared file no longer loads: %v", err)
	}
	// 0 must still count as "a flag was passed" (not "nothing to do")
	if err := setProjectCmd([]string{"acme", "--retention-days", "0"}); err != nil {
		t.Fatalf("bare --retention-days=0 on an unset file: %v", err)
	}
}

func TestSetProjectRefusesWhenDirWouldNotValidate(t *testing.T) {
	path := setProjectHarness(t, "acme")
	broken := filepath.Join(filepath.Dir(path), "other.yaml")
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	// a pre-existing INVALID project file: the staged LoadDir must fail
	// and the write must not land — for acme.yaml OR anything else.
	if err := os.WriteFile(broken, []byte("storage:\n  quota_bytes: -7\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := setProjectCmd([]string{"acme", "--quota", "10gb"}); err == nil {
		t.Fatal("write must be refused when the staged dir does not validate")
	}
	if _, serr := os.Stat(path); !os.IsNotExist(serr) {
		t.Fatalf("refused write landed on disk anyway: %v", serr)
	}
}
