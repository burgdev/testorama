package server_test

// it_remoteimport_refsalt_test.go — the ref_salt_url collision split
// (steer): with the knob ON, executor-derived refs gain '@<8hex>' (the
// normalized-URL hash — the same one behind the UP- assignment), so two
// branch jobs sharing buildName and buildOrder but publishing at
// different URLs land on distinct runs, while same-URL re-imports still
// converge. Explicit refs and UP- assignments are never salted, and a
// per-project project_settings row (imports.ref_salt_url, read through
// the existing settings GET seam) overrides the global knob.

import (
	"regexp"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
)

// saltOnCfg flips the global [imports] ref_salt_url knob for one env.
func saltOnCfg(cfg *config.Config) { cfg.Imports.RefSaltURL = true }

// saltedRefPattern pins the salted executor-ref shape: the executor's
// job#order plus '@' and exactly 8 lowercase hex (the URL hash).
var saltedRefPattern = regexp.MustCompile(`^late-job#9@[0-9a-f]{8}$`)

// setProjectRefSalt writes the per-project override row through the same
// storage the settings plane uses (JSON value), for the seam read in
// the tier resolution.
func setProjectRefSalt(t *testing.T, e *env, project, jsonValue string) {
	t.Helper()
	if _, err := e.dbh.Write.Exec(
		`INSERT INTO project_settings (project_id, key, value, updated_at, updated_by)
		 VALUES (?, 'imports.ref_salt_url', ?, ?, 'test')
		 ON CONFLICT(project_id, key) DO UPDATE SET value = excluded.value`,
		project, jsonValue, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
}

// executorSource builds a listing source whose executor.json derives
// the ref late-job#9.
func executorSource(t *testing.T, dir string) string {
	t.Helper()
	genIdentityResultsDir(t, dir, "aaa-%04d-result.json", 3,
		`{"buildName":"late-job","buildOrder":9,"type":"jenkins"}`)
	src, _ := listingSource(t, dir)
	return src.URL + "/"
}

// TestRemoteImportRefSaltExecutorDerived: global knob ON — the
// executor-derived ref carries the URL hash suffix, the run row's
// external_ref matches it (the salted ref rode every batch), and
// (folded from the deleted TestRemoteImportRefSaltSameURLConvergence)
// re-imports of the SAME URL still converge on ONE run: the salt is
// deterministic — same hash → same salted ref → resolve-or-create hits
// the existing run.
func TestRemoteImportRefSaltExecutorDerived(t *testing.T) {
	t.Parallel()
	e, c := streamingEnv(t, func(cfg *config.Config) {
		allowPrivateCfg(cfg)
		saltOnCfg(cfg)
	})
	createIdentityProject(t, e, "imp")
	src := executorSource(t, t.TempDir())

	jobID, _ := enqueueProjectImport(t, c, "imp", `{"url":"`+src+`"}`)
	final := projectImportStatus(t, c, "imp", jobID, "done", 30*time.Second)
	ref, _ := final["ref"].(string)
	if !saltedRefPattern.MatchString(ref) {
		t.Fatalf("ref = %q, want late-job#9@<8hex> (salted executor tier): %v", ref, final)
	}
	runID, _ := final["testrunId"].(string)
	if runID == "" {
		t.Fatalf("no testrunId: %v", final)
	}
	status, _, body := getJSON(t, e, "/api/v1/projects/imp/testruns/"+runID)
	if status != 200 {
		t.Fatalf("run detail: %d %v", status, body)
	}
	if got, _ := listData(t, body)["externalRef"].(string); got != ref {
		t.Errorf("run externalRef = %q, want the salted %q", got, ref)
	}

	// Convergence under salt (folded leg): a second import of the SAME
	// URL derives the identical ref and lands on the SAME run.
	job2, _ := enqueueProjectImport(t, c, "imp", `{"url":"`+src+`"}`)
	second := projectImportStatus(t, c, "imp", job2, "done", 30*time.Second)
	if r2, _ := second["ref"].(string); r2 != ref {
		t.Fatalf("same URL derived refs %q vs %q — salt must be deterministic", r2, ref)
	}
	if t2, _ := second["testrunId"].(string); t2 != runID {
		t.Errorf("same URL landed on runs %q vs %q — want convergence on one run", t2, runID)
	}
	var n int
	if err := e.dbh.Read.QueryRow(
		`SELECT COUNT(*) FROM testruns WHERE project_id = ?`, "imp").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("testruns = %d, want 1 (convergence)", n)
	}
}

// TestRemoteImportRefSaltExplicitAndAssignedUnsalted: the salt knob
// must not touch the OTHER two tiers (merged from the deleted
// ExplicitUnsalted/AssignedUnchanged pair — one env, both tiers): an
// executor-bearing source imported with an explicit ref binds under
// that ref verbatim, and an executor-less source keeps the bare
// UP-<8hex> assignment (which already carries the URL hash).
func TestRemoteImportRefSaltExplicitAndAssignedUnsalted(t *testing.T) {
	t.Parallel()
	e, c := streamingEnv(t, func(cfg *config.Config) {
		allowPrivateCfg(cfg)
		saltOnCfg(cfg)
	})
	createIdentityProject(t, e, "imp")

	// Explicit tier: salt never touches it.
	src := executorSource(t, t.TempDir())
	jobID, _ := enqueueProjectImport(t, c, "imp", `{"url":"`+src+`", "ref":"ci-manual#7"}`)
	final := projectImportStatus(t, c, "imp", jobID, "done", 30*time.Second)
	if got, _ := final["ref"].(string); got != "ci-manual#7" {
		t.Fatalf("explicit ref = %q, want ci-manual#7 unsalted: %v", got, final)
	}

	// Assigned tier: the bare UP-<8hex> shape (which already carries the
	// URL hash — salting it would be a no-op twice over).
	dir := t.TempDir()
	genIdentityResultsDir(t, dir, "aaa-%04d-result.json", 3, "")
	src2, _ := listingSource(t, dir)
	jobID2, _ := enqueueProjectImport(t, c, "imp", `{"url":"`+src2.URL+`/"}`)
	final2 := projectImportStatus(t, c, "imp", jobID2, "done", 30*time.Second)
	ref2, _ := final2["ref"].(string)
	if !upRefPattern.MatchString(ref2) {
		t.Fatalf("assigned ref = %q, want a bare UP-<8hex> (never salted): %v", ref2, final2)
	}
}

// TestRemoteImportRefSaltDistinctURLsSplit: the collision the knob
// exists for — two sources with the SAME executor (late-job#9) at
// DIFFERENT URLs land on two distinct runs under salt, where the
// unsalted semantics would collapse them onto one.
func TestRemoteImportRefSaltDistinctURLsSplit(t *testing.T) {
	t.Parallel()
	e, c := streamingEnv(t, func(cfg *config.Config) {
		allowPrivateCfg(cfg)
		saltOnCfg(cfg)
	})
	createIdentityProject(t, e, "imp")
	exec := `{"buildName":"late-job","buildOrder":9,"type":"jenkins"}`

	runRef := func() (string, string) {
		dir := t.TempDir()
		genIdentityResultsDir(t, dir, "aaa-%04d-result.json", 3, exec)
		src, _ := listingSource(t, dir)
		jobID, _ := enqueueProjectImport(t, c, "imp", `{"url":"`+src.URL+`/"}`)
		final := projectImportStatus(t, c, "imp", jobID, "done", 30*time.Second)
		ref, _ := final["ref"].(string)
		runID, _ := final["testrunId"].(string)
		if ref == "" || runID == "" {
			t.Fatalf("no ref/run from import: %v", final)
		}
		return ref, runID
	}
	ref1, run1 := runRef()
	ref2, run2 := runRef()
	if ref1 == ref2 {
		t.Fatalf("distinct URLs derived the same salted ref %q — the split is broken", ref1)
	}
	if run1 == run2 {
		t.Fatalf("distinct salted refs collapsed onto one run %s", run1)
	}
	// Both refs still derive from the same executor base: same prefix,
	// different hash tails.
	base := "late-job#9@"
	if len(ref1) <= len(base) || ref1[:len(base)] != base || ref2[:len(base)] != base {
		t.Errorf("salted refs %q / %q lost the executor base %q", ref1, ref2, base)
	}
}

// TestRemoteImportRefSaltPerProjectOverride: the project_settings row
// wins in BOTH directions over the global knob — project A salts with
// the global knob OFF, project B stays unsalted with the global knob ON.
// The read goes through the existing settings GET seam (no query/ edits).
func TestRemoteImportRefSaltPerProjectOverride(t *testing.T) {
	t.Parallel()
	e, c := streamingEnv(t, func(cfg *config.Config) {
		allowPrivateCfg(cfg)
		saltOnCfg(cfg)
	})
	createIdentityProject(t, e, "imp")
	createIdentityProject(t, e, "imp-plain")
	setProjectRefSalt(t, e, "imp-plain", "false") // per-project opt-out

	// imp: global ON, no project row → salted.
	srcA := executorSource(t, t.TempDir())
	jobA, _ := enqueueProjectImport(t, c, "imp", `{"url":"`+srcA+`"}`)
	finalA := projectImportStatus(t, c, "imp", jobA, "done", 30*time.Second)
	if ref, _ := finalA["ref"].(string); !saltedRefPattern.MatchString(ref) {
		t.Fatalf("project imp ref = %q, want salted (global on, no override): %v", ref, finalA)
	}
	// imp-plain: global ON, project row false → unsalted job#order.
	srcB := executorSource(t, t.TempDir())
	jobB, _ := enqueueProjectImport(t, c, "imp-plain", `{"url":"`+srcB+`"}`)
	finalB := projectImportStatus(t, c, "imp-plain", jobB, "done", 30*time.Second)
	if ref, _ := finalB["ref"].(string); ref != "late-job#9" {
		t.Fatalf("project imp-plain ref = %q, want unsalted late-job#9 (project override): %v", ref, finalB)
	}
}

// TestRemoteImportRefSaltProjectRowEnablesUnderGlobalOff: the override
// also enables where the global knob is off — the collision-split fleet
// pattern (global stays canonical, only the colliding projects opt in).
func TestRemoteImportRefSaltProjectRowEnablesUnderGlobalOff(t *testing.T) {
	t.Parallel()
	e, c := streamingEnv(t, allowPrivateCfg) // global OFF
	createIdentityProject(t, e, "imp")
	setProjectRefSalt(t, e, "imp", "true")

	src := executorSource(t, t.TempDir())
	jobID, _ := enqueueProjectImport(t, c, "imp", `{"url":"`+src+`"}`)
	final := projectImportStatus(t, c, "imp", jobID, "done", 30*time.Second)
	if ref, _ := final["ref"].(string); !saltedRefPattern.MatchString(ref) {
		t.Fatalf("ref = %q, want salted (project row enables under global off): %v", ref, final)
	}
}
