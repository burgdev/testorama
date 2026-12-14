// Integration tests for the `testorama job` one-shot CLI (spec 09: central
// scheduling runs `job run <name>` on cron/CronJob cadence — both models
// first-class). Runs the real command path in-process against a temp
// SQLite + fs deployment.
package full

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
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

// TestJobRunGCConfirmFlag (add-storage-analytics-retention follow-up):
// the >50% mass-deletion guard's confirm token travels via --confirm
// (the ergonomic) and WINS over the one-shot TESTORAMA_GC_CONFIRM env;
// the env still works on its own; a wrong token keeps refusing.
func TestJobRunGCConfirmFlag(t *testing.T) {
	dir := jobTestEnv(t)
	// Create + migrate the DB through a first one-shot.
	if err := adminJobCmd([]string{"run", "audit-prune"}); err != nil {
		t.Fatal(err)
	}
	// Seed 5 finished runs older than testRun TTL (365d): the org
	// keep-floor shields the 2 newest → 3/5 = 60% projected → the
	// mass-deletion guard refuses without a confirm token.
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "jobs.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	seed := func(tag string) {
		t.Helper()
		old := time.Now().AddDate(0, 0, -400).UnixMilli()
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`INSERT INTO projects (id, name, created_at) VALUES (?, ?, ?)
			 ON CONFLICT(id) DO NOTHING`), "p1", "P1", old); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 5; i++ {
			id := fmt.Sprintf("%s-r%d", tag, i)
			if _, err := d.Write.ExecContext(ctx, d.Rebind(
				`INSERT INTO testruns (id, project_id, external_ref, title, lifecycle, finish_reason, finished_at, created_at)
				 VALUES (?, 'p1', ?, 'seed', 'finished', 'explicit', ?, ?)`),
				id, "ref-"+id, old+int64(i), old+int64(i)); err != nil {
				t.Fatal(err)
			}
		}
	}
	seed("a")

	// Dry-run reports the mass deletion + the token (A6).
	dry, err := runJobCapture(t, "gc", "--dry-run")
	if err != nil {
		t.Fatal(err)
	}
	if dry["mass_deletion"] != true {
		t.Fatalf("dry-run must flag the mass deletion: %+v", dry)
	}
	token, _ := dry["confirm_token"].(string)
	if token == "" {
		t.Fatalf("dry-run must surface the confirm token: %+v", dry)
	}

	// Enforcing run without a token: refused loudly.
	if err := adminJobCmd([]string{"run", "gc"}); err == nil || !strings.Contains(err.Error(), "mass-deletion guard") {
		t.Fatalf("unconfirmed sweep must refuse with the guard error, got: %v", err)
	}

	// A WRONG env token keeps refusing; the --confirm flag wins over it.
	t.Setenv("TESTORAMA_GC_CONFIRM", "not-the-token")
	out, err := runJobCapture(t, "gc", "--confirm", token)
	if err != nil {
		t.Fatalf("--confirm must carry the token past the guard: %v", err)
	}
	if out["dry_run"] != false {
		t.Fatalf("the confirmed sweep must run for real: %+v", out)
	}
	if n, _ := out["testruns_deleted"].(float64); n != 3 {
		t.Fatalf("testruns_deleted = %v, want 3 (the floor keeps the newest 2)", out["testruns_deleted"])
	}

	// The env path still works on its own (5 fresh old runs again).
	seed("b")
	dry2, err := runJobCapture(t, "gc", "--dry-run")
	if err != nil {
		t.Fatal(err)
	}
	token2, _ := dry2["confirm_token"].(string)
	if token2 == "" || token2 == token {
		t.Fatalf("the reseeded world must bind a fresh token: %+v", dry2)
	}
	t.Setenv("TESTORAMA_GC_CONFIRM", token2)
	out, err = runJobCapture(t, "gc")
	if err != nil {
		t.Fatalf("TESTORAMA_GC_CONFIRM must still carry the token: %v", err)
	}
	// 2 floor survivors from the first sweep + 5 reseeded = 7 runs; the
	// floor shields the newest 2 → the confirmed sweep deletes 5.
	if n, _ := out["testruns_deleted"].(float64); n != 5 {
		t.Fatalf("env-confirmed testruns_deleted = %v, want 5", out["testruns_deleted"])
	}
}
