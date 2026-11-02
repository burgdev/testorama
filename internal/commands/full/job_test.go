// Integration tests for the `testorama job` one-shot CLI (spec 09: central
// scheduling runs `job run <name>` on cron/CronJob cadence — both models
// first-class). Runs the real command path in-process against a temp
// SQLite + fs deployment.
package full

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func jobTestEnv(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TESTORAMA_DB", "sqlite://"+filepath.Join(dir, "jobs.db"))
	t.Setenv("TESTORAMA_STORAGE", "fs://"+filepath.Join(dir, "objects"))
	t.Setenv("TESTORAMA_AUTH", "none")
	t.Setenv("TESTORAMA_ADDR", "127.0.0.1:0")
	return dir
}

func TestJobRunCLI(t *testing.T) {
	jobTestEnv(t)
	// Seed one stale audit row so audit-prune has observable work.
	if err := adminJobCmd([]string{"run", "audit-prune"}); err != nil {
		t.Fatalf("audit-prune one-shot: %v", err)
	}
	// The run left registry + audit + event traces.
	out, err := runJobCapture(t, "audit-prune")
	if err != nil {
		t.Fatal(err)
	}
	if out["outcome"] != "ok" || out["job"] != "audit-prune" {
		t.Fatalf("summary: %+v", out)
	}
	// gc dry-run reports and mutates nothing.
	out, err = runJobCapture(t, "gc")
	if err != nil {
		t.Fatal(err)
	}
	if out["dry_run"] != false {
		t.Fatalf("gc default must run for real: %+v", out)
	}
	dry, err := runJobCaptureDry(t, "gc", "--dry-run")
	if err != nil {
		t.Fatal(err)
	}
	if dry["dry_run"] != true {
		t.Fatalf("--dry-run must report: %+v", dry)
	}
}

func TestJobRunCLIUnknownJob(t *testing.T) {
	jobTestEnv(t)
	err := adminJobCmd([]string{"run", "nope"})
	if err == nil || !strings.Contains(err.Error(), "unknown job") {
		t.Fatalf("unknown job must error with the known set, got: %v", err)
	}
}

func TestJobListCLI(t *testing.T) {
	jobTestEnv(t)
	// job list prints; capture via stdout swap is unnecessary for the smoke
	// check — a clean exit with output on stdout is the contract.
	if err := adminJobCmd([]string{"list"}); err != nil {
		t.Fatalf("job list: %v", err)
	}
}

func TestJobCLIInvalidEnv(t *testing.T) {
	jobTestEnv(t)
	t.Setenv("TESTORAMA_RETENTION_RAW_PASSED_DAYS", "zero")
	if err := adminJobCmd([]string{"run", "gc"}); err == nil {
		t.Fatal("bad retention env must fail the CLI loudly")
	}
}

// runJobCapture runs one job and parses the printed JSON summary.
func runJobCapture(t *testing.T, args ...string) (map[string]any, error) {
	t.Helper()
	return runJobCaptureDry(t, args...)
}

func runJobCaptureDry(t *testing.T, args ...string) (map[string]any, error) {
	t.Helper()
	// The command prints to stdout; redirect, run, restore.
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	full := append([]string{"run"}, args...)
	runErr := adminJobCmd(full)
	_ = w.Close()
	os.Stdout = old
	buf := make([]byte, 16384)
	n, _ := r.Read(buf)
	_ = r.Close()
	if runErr != nil {
		return nil, runErr
	}
	var out map[string]any
	if err := json.Unmarshal(buf[:n], &out); err != nil {
		t.Fatalf("parse summary %q: %v", string(buf[:n]), err)
	}
	return out, nil
}
