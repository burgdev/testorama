package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ingestRow is one measured ingest: a shape, its wall time, throughput
// and the peak RSS of both processes (client = the testo lane, server =
// the scratch testorama serve).
type ingestRow struct {
	Shape    string // human name
	Ref      string // testrun external ref
	Files    int64
	Bytes    int64 // fixture bytes on disk
	Wall     time.Duration
	ClientPK int64 // client peak RSS (bytes)
	ServerPK int64 // server peak RSS during the window (bytes)
	Budget   time.Duration
	Note     string
	Pass     bool
}

// shapeSpec describes one generator shape.
type shapeSpec struct {
	name  string
	ref   string
	args  []string // gen flags (beyond -out)
	live  bool     // wrap via `testo run` (streaming) instead of upload
	fixed bool     // keep the generated dir after upload (reused later)
	reuse string   // reuse another shape's fixture dir (never re-genned, never removed)
}

// seed builds the three audit shapes (proposal.md):
//
//  1. single 4000/1GB + its twin (compare pair) + the byte-identical
//     re-upload (storage dedup at the twin fraction),
//  2. the -results 10000 budget run,
//  3. a 6-run -series (the recurring-defect world) with retry chains,
//     plus the live-vs-batch pair at 600 cases.
//
// The series confirms its first suggestions after run 1 so runs 2..N
// attach occurrences to real defects (the defect-world surfaces need
// them). Returns the ingest table rows.
func (a *audit) seed(ctx context.Context) error {
	h := a.h
	sfx := randSuffix()
	fmt.Printf("audit: seeding scratch %s (project %s, suffix %s)\n", h.dir, h.project, sfx)

	seriesArgs := func(run int) []string {
		if a.tiny {
			return []string{"-seed", "5", "-series", "audit-nightly-" + sfx, "-run", fmt.Sprint(run),
				"-results", "150", "-budget", "8388608", "-failrate", "0.15", "-retries", "3"}
		}
		return []string{"-seed", "5", "-series", "audit-nightly-" + sfx, "-run", fmt.Sprint(run),
			"-results", "2000", "-budget", "100663296", "-failrate", "0.15", "-retries", "3"}
	}
	shapes := []shapeSpec{
		{name: "live-600", ref: "audit-live-600-" + sfx, args: a.tinyShape("-seed", "9", "-results", "600", "-budget", "33554432", "-retries", "1"), live: true, fixed: true},
		{name: "batch-600", ref: "audit-batch-600-" + sfx, reuse: "live-600"}, // same bytes, the batch lane
		{name: "series-run-1", ref: "audit-nightly-1-" + sfx, args: seriesArgs(1), fixed: true},
		{name: "single-4000", ref: "audit-single-4000-" + sfx, args: a.tinyShape("-seed", "1"), fixed: true},
		{name: "single-4000-twin", ref: "audit-single-4000b-" + sfx, args: a.tinyShape("-seed", "11")},
		{name: "dedupe-reupload", ref: "audit-dedupe-" + sfx, reuse: "single-4000"}, // byte-identical re-upload
		{name: "budget-10000", ref: "audit-budget-10000-" + sfx, args: a.tinyShape("-seed", "2", "-results", "10000")},
	}

	genDirs := map[string]string{}
	for i := range shapes {
		spec := shapes[i]
		if !a.ingested(ctx, spec.ref) {
			dir, generated := "", false
			switch {
			case spec.reuse != "":
				dir = genDirs[spec.reuse] // a shared fixture — never deleted by this shape
			case spec.live:
				// The generator runs INSIDE `testo run` (results stream as
				// they are written); the dir just needs to exist.
				dir = filepath.Join(h.dir, "gen", sanitize(spec.name))
				_ = os.MkdirAll(dir, 0o700)
			default:
				d, err := h.gen(ctx, spec.name, spec.args...)
				if err != nil {
					return err
				}
				dir, generated = d, true
			}
			genDirs[spec.name] = dir
			if err := a.ingest(ctx, spec, dir, generated); err != nil {
				return err
			}
		} else {
			fmt.Printf("  %-22s already ingested (%s)\n", spec.name, spec.ref)
		}
		// The recurring-defect world: after series run 1 lands, confirm
		// the top suggestions into defects so runs 2..N attach to them.
		if spec.name == "series-run-1" && !a.confirmedOnce {
			if err := a.confirmFirstSuggestions(ctx, 3); err != nil {
				return err
			}
		}
	}

	// Runs 2..N of the series (same universe; defects now matchable).
	for n := 2; n <= a.seriesRuns; n++ {
		name := fmt.Sprintf("series-run-%d", n)
		ref := fmt.Sprintf("audit-nightly-%d-%s", n, sfx)
		if a.ingested(ctx, ref) {
			fmt.Printf("  %-22s already ingested (%s)\n", name, ref)
			continue
		}
		dir, err := h.gen(ctx, name, seriesArgs(n)...)
		if err != nil {
			return err
		}
		if err := a.ingest(ctx, shapeSpec{name: name, ref: ref}, dir, true); err != nil {
			return err
		}
	}
	return a.adopt(ctx)
}

// tinyShape swaps a full shape's flags for the dev-mode tiny twin
// (keeps the non-tiny flags when not tiny).
func (a *audit) tinyShape(full ...string) []string {
	if !a.tiny {
		return full
	}
	return []string{"-seed", "1", "-results", "150", "-budget", "8388608"}
}

// ingest runs one shape through its lane (upload batch vs `testo run`
// live wrapping) with wall + peak-RSS capture on both sides.
// generated reports whether this shape owns dir (and may remove it
// after the ingest; shared fixtures are kept for their owners).
func (a *audit) ingest(ctx context.Context, spec shapeSpec, dir string, generated bool) error {
	h := a.h
	// dirStats AFTER the ingest for the live lane (the wrapped generator
	// fills the dir while the run streams it); before for the batch lane
	// (the fixture is complete up front).
	files, bytes := dirStats(dir)
	lane := "upload"
	args := []string{h.binServer, "upload", "-a", h.baseURL, "-p", h.project, "-R", spec.ref, "-d", dir}
	env := []string(nil)
	if spec.live {
		lane = "run-live"
		args = append([]string{h.binServer, "run", "-a", h.baseURL, "-p", h.project, "-R", spec.ref, "-d", dir, "--"}, h.binGen)
		args = append(args, "-out", dir) // the wrapped generator writes into the watched dir
		args = append(args, spec.args...)
		args = append(args, "-force") // the streaming dir is created up front
		env = []string{"TESTORAMA_RESULTS=" + dir}
	}
	h.serverMon.Begin("ingest:" + spec.name)
	wall, clientPK, err := h.runTimed(ctx, spec.name+"-"+lane, env, args...)
	winPK, _ := h.serverMon.End()
	if err != nil {
		return err
	}
	if spec.live {
		files, bytes = dirStats(dir)
	}
	row := ingestRow{Shape: spec.name + " [" + lane + "]", Ref: spec.ref, Files: files, Bytes: bytes,
		Wall: wall, ClientPK: clientPK, ServerPK: winPK}
	a.budgetIngest(&row)
	a.ingests = append(a.ingests, row)
	rate := float64(bytes) / (1024 * 1024) / wall.Seconds()
	fmt.Printf("  %-22s %6.1fs  %5.1f MiB/s  client-peak %4.0f MiB  server-peak %4.0f MiB\n",
		row.Shape, wall.Seconds(), rate, mib(clientPK), mib(winPK))
	if generated && !spec.fixed {
		_ = os.RemoveAll(dir)
	}
	return nil
}

// budgetIngest applies the ingest wall budgets (soft, from the
// generator README's measured baselines: ~1 GiB upload ≈ 2.5 min,
// 600-case live stream ≈ 22 s — audit budget: 2x those baselines).
func (a *audit) budgetIngest(r *ingestRow) {
	switch {
	case strings.Contains(r.Shape, "single-4000") && !strings.Contains(r.Shape, "twin"):
		r.Budget = 5 * time.Minute
	case strings.Contains(r.Shape, "dedupe"):
		r.Budget = 5 * time.Minute
	case strings.Contains(r.Shape, "budget-10000"):
		r.Budget = 5 * time.Minute
	case strings.Contains(r.Shape, "series"):
		r.Budget = 2 * time.Minute
	case strings.Contains(r.Shape, "600"):
		r.Budget = 90 * time.Second
	default:
		r.Budget = 5 * time.Minute
	}
	r.Pass = r.Wall <= r.Budget
}

// adopt discovers the seeded run ids (and the defect/case/entities the
// probes need) from the live scratch state — used both after seeding
// and on -skip-seed re-runs.
func (a *audit) adopt(ctx context.Context) error {
	runs, err := a.h.listRuns(ctx)
	if err != nil {
		return err
	}
	a.runs = runs
	byPrefix := func(p string) *runRef {
		for i := range runs {
			if strings.HasPrefix(runs[i].Ref, p) {
				return &runs[i]
			}
		}
		return nil
	}
	a.single = byPrefix("audit-single-4000-")
	a.twin = byPrefix("audit-single-4000b-")
	a.budget = byPrefix("audit-budget-10000-")
	a.live = byPrefix("audit-live-600-")
	a.dedupe = byPrefix("audit-dedupe-")
	if a.single == nil || a.budget == nil {
		return fmt.Errorf("scratch state is missing the single-4000/budget-10000 runs — re-seed without -skip-seed")
	}
	// The series runs (ordered by index) + the latest one.
	var series []runRef
	for _, r := range runs {
		if strings.HasPrefix(r.Ref, "audit-nightly-") {
			series = append(series, r)
		}
	}
	sort.Slice(series, func(i, j int) bool { return series[i].Ref < series[j].Ref })
	a.series = series
	if len(series) > 0 {
		a.seriesLast = &series[len(series)-1]
	}
	return a.adoptEntities(ctx)
}

type runRef struct {
	ID  string `json:"id"`
	Ref string `json:"externalRef"`
}

func (h *harness) listRuns(ctx context.Context) ([]runRef, error) {
	var env struct {
		Data []runRef `json:"data"`
	}
	if err := h.getJSON(ctx, fmt.Sprintf("/api/v1/projects/%s/testruns?limit=200", h.project), &env); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (h *harness) getJSON(ctx context.Context, path string, out any) error {
	// Identity encoding: the JSON decodes straight off the wire.
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, h.baseURL+path, nil)
	resp, err := h.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("GET %s: %s", path, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// ingested reports whether a shape with this ref (or its prefix — a
// re-run carries a fresh suffix) already exists, so re-runs skip done
// shapes instead of re-seeding the whole world.
func (a *audit) ingested(ctx context.Context, ref string) bool {
	base := ref
	if i := strings.LastIndex(ref, "-"); i > 0 {
		base = ref[:i+1]
	}
	match := func(runs []runRef) bool {
		for _, r := range runs {
			if r.Ref == ref || strings.HasPrefix(r.Ref, base) {
				return true
			}
		}
		return false
	}
	if a.runs != nil {
		return match(a.runs)
	}
	qctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	runs, err := a.h.listRuns(qctx)
	if err != nil {
		return false
	}
	a.runs = runs
	return match(runs)
}

func dirStats(dir string) (files int64, bytes int64) {
	_ = filepath.Walk(dir, func(_ string, info os.FileInfo, err error) error {
		if err != nil || info == nil {
			return nil
		}
		if !info.IsDir() {
			files++
			bytes += info.Size()
		}
		return nil
	})
	return files, bytes
}

// confirmFirstSuggestions confirms the n biggest open suggestions into
// defects (world-building for the series; also the confirm-into probe's
// first timed sample). Skips when the defect world already exists (a
// re-run over a seeded scratch).
func (a *audit) confirmFirstSuggestions(ctx context.Context, n int) error {
	var existing struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := a.h.getJSON(ctx, fmt.Sprintf("/api/v1/projects/%s/defects?state=open&limit=1", a.h.project), &existing); err == nil && len(existing.Data) > 0 {
		a.confirmedOnce = true
		fmt.Printf("  defect world already built (%s+) — confirming skipped\n", existing.Data[0].ID)
		return nil
	}
	var q struct {
		Data []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"data"`
	}
	if err := a.h.getJSON(ctx, fmt.Sprintf("/api/v1/projects/%s/triage/queue?state=open&limit=50", a.h.project), &q); err != nil {
		return fmt.Errorf("queue list before confirm: %w", err)
	}
	if len(q.Data) == 0 {
		return fmt.Errorf("no open suggestions after series run 1 — the defect world cannot be built (ingest or matcher regression?)")
	}
	confirmed := 0
	for i := range q.Data {
		if confirmed >= n {
			break
		}
		start := time.Now()
		var out struct {
			DefectID string `json:"defectId"`
		}
		if err := a.h.postJSON(ctx, fmt.Sprintf("/api/v1/projects/%s/triage/queue/%s/confirm", a.h.project, q.Data[i].ID), map[string]any{}, &out); err != nil {
			fmt.Printf("  confirm %s failed: %v (trying the next)\n", q.Data[i].ID, err)
			continue
		}
		confirmed++
		fmt.Printf("  confirm-into defect %-12s %6.0fms (%s)\n", out.DefectID, float64(time.Since(start).Microseconds())/1000, trunc(q.Data[i].Title, 60))
	}
	a.confirmedOnce = confirmed > 0
	if !a.confirmedOnce {
		return fmt.Errorf("every confirm failed — see logs/")
	}
	return nil
}

func trunc(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}
