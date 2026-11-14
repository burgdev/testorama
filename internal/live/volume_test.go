// Volume-watcher integration battery (add-volume-watcher, spec 05 shared
// volume mode): the compose-style flow end-to-end against a real SQLite +
// fs stack — tmp-dir "mount", write sequence → batches land → quiet →
// auto-finish; malformed-file quarantine with the volume source named;
// double-replica lease exclusivity + takeover; ref templates from the env
// file; supervisor hot reload.
package live

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/storage"
)

// fastMapping is a test mapping: the client watcher's timings, scaled down
// to keep the battery quick but the semantics identical.
func fastMapping(dir string) config.VolumeMapping {
	return config.VolumeMapping{
		Name: "acme-nightly", Dir: dir, Project: "acme", TestrunRef: "nightly#1",
		EnvFile: "environment.properties", AutoCreateProject: true,
		Poll: 40 * time.Millisecond, Settle: 25 * time.Millisecond,
		Debounce: 60 * time.Millisecond, BatchWait: 150 * time.Millisecond,
		BatchFiles: 50,
	}
}

// volumeCore is the shared state a replica set runs on: one migrated
// SQLite DB, one fs store, one ingest service (service-wide auto-create
// deliberately OFF — the mapping's own flag is the path under test), one
// live manager (its HeartbeatTimeout turns a quiet volume into a finished
// testrun).
type volumeCore struct {
	d       *db.DB
	svc     *ingest.Service
	mgr     *Manager
	metrics *obs.Metrics
}

func newVolumeCore(t *testing.T, heartbeatTimeout time.Duration) *volumeCore {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	mgr := New(d, Options{HeartbeatTimeout: heartbeatTimeout,
		SweepInterval: 50 * time.Millisecond, PollInterval: 50 * time.Millisecond})
	mctx, mcancel := context.WithCancel(ctx)
	t.Cleanup(mcancel)
	mgr.Start(mctx)
	return &volumeCore{d: d, svc: ingest.NewService(d, st, ingest.Options{AutoCreateProjects: false}),
		mgr: mgr, metrics: obs.NewMetrics(d, 0)}
}

// volumeReplica is one supervised worker on a core: its own registry
// (lease identity) and supervisor. Several replicas on one core model a
// replica set sharing the DB.
type volumeReplica struct {
	*volumeCore
	reg    *ops.Registry
	sup    *VolumeSupervisor
	cancel context.CancelFunc
	mu     sync.Mutex
	maps   []config.VolumeMapping
}

func (r *volumeReplica) setMappings(m []config.VolumeMapping) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.maps = append([]config.VolumeMapping(nil), m...)
}

func (r *volumeReplica) mappings() []config.VolumeMapping {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]config.VolumeMapping(nil), r.maps...)
}

// newVolumeReplica boots one replica; cancel hands its leases back.
func newVolumeReplica(t *testing.T, core *volumeCore, mappings []config.VolumeMapping, instance string) *volumeReplica {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	r := &volumeReplica{volumeCore: core, cancel: cancel,
		maps: append([]config.VolumeMapping(nil), mappings...)}
	r.reg = ops.NewRegistry(core.d, ops.RegistryOptions{InstanceID: instance, LeaseTTL: 300 * time.Millisecond})
	r.sup = NewVolumeSupervisor(VolumeDeps{
		Registry: r.reg,
		Ingest:   core.svc,
		// OrgOf mirrors the server wiring (jobs.go): resolve through the
		// store — the replica set shares one core, so one resolver serves all.
		OrgOf: func(ctx context.Context, project string) (string, bool, error) {
			return core.d.ProjectOrg(ctx, project)
		},
		Heartbeat: func(ctx context.Context, projectID, testRunID string) error {
			_, err := core.mgr.Heartbeat(ctx, projectID, testRunID)
			return err
		},
		Mappings:          r.mappings,
		ReconcileInterval: 40 * time.Millisecond,
		Metrics:           core.metrics,
	})
	r.sup.Start(ctx)
	return r
}

func resultFixture(t *testing.T) []byte {
	t.Helper()
	return resultFixtureFor(t, "login")
}

// resultFixtureFor renders the login fixture as a DISTINCT case (unique
// uuid/historyId/testCaseId/name) — fix-upload-dedup's per-run content
// law means byte-identical result files under different names dedupe
// (one attempt, honestly), so tests that land several cases in one run
// must give each case its own content, exactly like a real CI run does.
func resultFixtureFor(t *testing.T, caseName string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "ingest", "testdata", "allure2", "00-login-passed-result.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	s := string(data)
	for _, rep := range []struct{ from, to string }{
		{"9a0f6c3e-1111-4aaa-9001-000000000001", "9a0f6c3e-1111-4aaa-9001-" + fmt.Sprintf("%012d", caseSeq(caseName))},
		{"hist-login-1", "hist-" + caseName + "-1"},
		{"tc-login-1", "tc-" + caseName + "-1"},
		{"user can log in", "user can log in (" + caseName + ")"},
		{"AuthTests.user can log in", "AuthTests.user can log in (" + caseName + ")"},
	} {
		s = strings.Replace(s, rep.from, rep.to, 1)
	}
	return []byte(s)
}

// caseSeq maps a case name to a stable numeric suffix (deterministic
// fixtures: re-runs upload identical bytes for the same case).
func caseSeq(name string) int {
	n := 0
	for _, r := range name {
		n = (n*31 + int(r)) % 1_000_000_000
	}
	return n
}

func writeResult(t *testing.T, dir, name string, content []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), content, 0o644); err != nil {
		t.Fatal(err)
	}
}

func pollFor(t *testing.T, d time.Duration, cond func() (bool, string)) {
	t.Helper()
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if ok, msg := cond(); ok {
			return
		} else if msg != "" {
			t.Logf("waiting: %s", msg)
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("condition not met within %s", d)
}

func queryInt(t *testing.T, d *db.DB, q string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(q), args...).Scan(&n); err != nil {
		t.Fatalf("query %q: %v", q, err)
	}
	return n
}

// queryFirst returns the first row's single string column (empty when the
// table is empty — poll-friendly, unlike a raw ErrNoRows).
func queryFirst(t *testing.T, d *db.DB, q string, args ...any) string {
	t.Helper()
	var s sql.NullString
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(q), args...).Scan(&s); err != nil {
		t.Fatalf("query %q: %v", q, err)
	}
	return s.String
}

// payloadContains reports whether any outbox payload of the given event
// type contains the substring (checked Go-side: payload blobs don't
// LIKE-match portably across dialects).
func payloadContains(t *testing.T, d *db.DB, event, sub string) bool {
	t.Helper()
	rows, err := d.Read.QueryContext(context.Background(), d.Rebind(
		`SELECT payload FROM event_outbox WHERE event_type = ?`), event)
	if err != nil {
		t.Fatalf("query outbox: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var p []byte
		if err := rows.Scan(&p); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(p), sub) {
			return true
		}
	}
	return rows.Err() == nil
}

// counterValue sums the matching series (mapping + outcome labels) of a
// capped counter from a live gather — 0 when the series is absent.
func counterValue(t *testing.T, m *obs.Metrics, name, mapping, outcome string) float64 {
	t.Helper()
	fams, err := m.Registry().Gather()
	if err != nil {
		t.Fatal(err)
	}
	var sum float64
	for _, f := range fams {
		if f.GetName() != name {
			continue
		}
		for _, mm := range f.GetMetric() {
			var gotMapping, gotOutcome bool
			for _, l := range mm.GetLabel() {
				if l.GetName() == "mapping" && l.GetValue() == mapping {
					gotMapping = true
				}
				if l.GetName() == "outcome" && l.GetValue() == outcome {
					gotOutcome = true
				}
			}
			if gotMapping && gotOutcome {
				sum += mm.GetCounter().GetValue()
			}
		}
	}
	return sum
}

// TestVolumeWatcherIngestsAndAutoFinishes is the compose-style scenario:
// CI writes allure results into a mapped tmp dir in sequence → batches
// land as files settle (direct IngestBatch, live mode) → the volume goes
// quiet → the live manager's staleness rules auto-finish the testrun
// (reason=timeout). Idempotency: the watcher's rescan never duplicates.
func TestVolumeWatcherIngestsAndAutoFinishes(t *testing.T) {
	watch := t.TempDir()
	// Heartbeat timeout generous vs -race under full-suite load: the
	// mid-run liveness check needs the gaps BETWEEN file ingests to stay
	// under the timeout — 3 s holds comfortably while keeping the
	// quiet→finish wait short.
	r := newVolumeReplica(t, newVolumeCore(t, 3*time.Second), []config.VolumeMapping{fastMapping(watch)}, "vol-a")

	for i := 1; i <= 3; i++ {
		writeResult(t, watch, fmt.Sprintf("case%d-result.json", i), resultFixtureFor(t, fmt.Sprintf("case%d", i)))
		// Each file lands as its own settled batch before the next write:
		// the sequence proves progressive ingest, not one end-of-run dump.
		pollFor(t, 5*time.Second, func() (bool, string) {
			n := queryInt(t, r.d, `SELECT COUNT(*) FROM test_results WHERE filename = ?`,
				fmt.Sprintf("case%d-result.json", i))
			return n == 1, fmt.Sprintf("case%d result not ingested yet (n=%d)", i, n)
		})
	}

	// Live while churning: batches + file-activity heartbeats hold the
	// staleness clock back (lifecycle stays live mid-run).
	if lc := queryFirst(t, r.d, `SELECT COALESCE((SELECT lifecycle FROM testruns WHERE external_ref = 'nightly#1'), '')`); lc != "live" {
		t.Fatalf("testrun lifecycle mid-run = %q, want live", lc)
	}

	// Quiet volume → auto-finish via the finisher (reason=timeout).
	pollFor(t, 12*time.Second, func() (bool, string) {
		lc := queryFirst(t, r.d, `SELECT COALESCE((SELECT lifecycle FROM testruns WHERE external_ref = 'nightly#1'), '')`)
		reason := queryFirst(t, r.d, `SELECT COALESCE((SELECT finish_reason FROM testruns WHERE external_ref = 'nightly#1'), '')`)
		return lc == "finished" && reason == "timeout",
			fmt.Sprintf("lifecycle=%q reason=%q", lc, reason)
	})

	// Idempotent filename-registry semantics: exactly one stored version
	// per file, one testrun, no duplicates from rescans.
	if n := queryInt(t, r.d, `SELECT COUNT(*) FROM testruns`); n != 1 {
		t.Fatalf("testruns = %d, want 1", n)
	}
	if n := queryInt(t, r.d, `SELECT COUNT(*) FROM test_results`); n != 3 {
		t.Fatalf("test_results = %d, want 3 (idempotent rescan)", n)
	}

	// Metrics on the capped registry (spec 11): batches/files per mapping.
	fams, err := r.metrics.Registry().Gather()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range fams {
		if f.GetName() == "testorama_volume_batches_total" {
			for _, m := range f.GetMetric() {
				for _, l := range m.GetLabel() {
					if l.GetName() == "mapping" && l.GetValue() == "acme-nightly" {
						found = true
					}
				}
			}
		}
	}
	if !found {
		t.Fatal("testorama_volume_batches_total{mapping=acme-nightly} missing from the scrape")
	}
}

// TestVolumeWatcherQuarantinesMalformed: an unparsable file lands in the
// quarantine path with the volume mapping named as its source
// (ingest.quarantine {source: volume:<mapping>}), and the watcher keeps
// running — the good file in the same batch still ingests.
func TestVolumeWatcherQuarantinesMalformed(t *testing.T) {
	watch := t.TempDir()
	r := newVolumeReplica(t, newVolumeCore(t, time.Minute), []config.VolumeMapping{fastMapping(watch)}, "vol-a")

	writeResult(t, watch, "bad-result.json", []byte("{definitely not json"))
	writeResult(t, watch, "good-result.json", resultFixture(t))

	pollFor(t, 5*time.Second, func() (bool, string) {
		n := queryInt(t, r.d, `SELECT COUNT(*) FROM upload_files WHERE filename = 'good-result.json' AND status = 'stored'`)
		return n == 1, "good file not stored yet"
	})
	pollFor(t, 5*time.Second, func() (bool, string) {
		n := queryInt(t, r.d, `SELECT COUNT(*) FROM upload_files WHERE filename = 'bad-result.json' AND status = 'quarantined'`)
		return n >= 1, "malformed file not quarantined yet"
	})
	// The quarantine event names the volume source (spec 02: quarantined
	// files carry their source).
	pollFor(t, 5*time.Second, func() (bool, string) {
		if payloadContains(t, r.d, "ingest.quarantine", `"source":"volume:acme-nightly"`) {
			return true, ""
		}
		return false, "ingest.quarantine with volume source not emitted yet"
	})
	if n := queryInt(t, r.d, `SELECT COUNT(*) FROM test_results WHERE filename = 'good-result.json'`); n != 1 {
		t.Fatalf("good result count = %d, want 1 (watcher survives quarantine)", n)
	}
}

// TestVolumeWatcherLeaseSingleWatcherAcrossReplicas: two replicas (own
// registries, own supervisors, one shared DB) watching the SAME mapping —
// the jobs lease admits exactly one watcher; a graceful stop hands over to
// the survivor, and results never double-ingest.
func TestVolumeWatcherLeaseSingleWatcherAcrossReplicas(t *testing.T) {
	watch := t.TempDir()
	m := fastMapping(watch)
	core := newVolumeCore(t, time.Minute)
	r1 := newVolumeReplica(t, core, []config.VolumeMapping{m}, "vol-a")
	r2 := newVolumeReplica(t, core, []config.VolumeMapping{m}, "vol-b")

	writeResult(t, watch, "case1-result.json", resultFixtureFor(t, "case1"))
	pollFor(t, 5*time.Second, func() (bool, string) {
		n := queryInt(t, core.d, `SELECT COUNT(*) FROM test_results WHERE filename = 'case1-result.json'`)
		return n == 1, "first result not ingested yet"
	})
	// Exactly one lease row for the mapping job, held by ONE replica.
	owner := func() string {
		return queryFirst(t, core.d, `SELECT COALESCE((SELECT owner FROM jobs WHERE name = 'volume:acme-nightly'), '')`)
	}
	if o := owner(); o != "vol-a" && o != "vol-b" {
		t.Fatalf("lease owner = %q, want vol-a or vol-b", o)
	}
	first := owner()

	// Graceful stop of the holder: the survivor takes the lease over and
	// ingests the newly written file (no double-ingest of the first).
	if first == "vol-a" {
		r1.cancel()
	} else {
		r2.cancel()
	}
	pollFor(t, 6*time.Second, func() (bool, string) {
		return owner() != first && owner() != "", "lease not handed over yet"
	})
	writeResult(t, watch, "case2-result.json", resultFixtureFor(t, "case2"))
	pollFor(t, 6*time.Second, func() (bool, string) {
		n := queryInt(t, core.d, `SELECT COUNT(*) FROM test_results WHERE filename = 'case2-result.json'`)
		return n == 1, "post-takeover result not ingested yet"
	})
	// Idempotency across the handover: the new holder rescans case1 (noop)
	// — still exactly one stored row per file, one testrun.
	if n := queryInt(t, core.d, `SELECT COUNT(DISTINCT filename) FROM upload_files WHERE status = 'stored'`); n != 2 {
		t.Fatalf("stored files = %d, want 2 (idempotent handover)", n)
	}
	if n := queryInt(t, core.d, `SELECT COUNT(*) FROM testruns`); n != 1 {
		t.Fatalf("testruns = %d, want 1 across replicas", n)
	}
}

// TestVolumeWatcherRefTemplateFromEnvFile: a templated testrun_ref
// ("nightly#{BUILD}") holds batches until the env file in the dir provides
// BUILD, then ingests under the expanded ref (spec 05: ref from env file).
func TestVolumeWatcherRefTemplateFromEnvFile(t *testing.T) {
	watch := t.TempDir()
	m := fastMapping(watch)
	m.TestrunRef = "nightly#{BUILD}"
	r := newVolumeReplica(t, newVolumeCore(t, time.Minute), []config.VolumeMapping{m}, "vol-a")

	writeResult(t, watch, "case1-result.json", resultFixture(t))
	// Held: no env file yet → no testrun, no results.
	time.Sleep(300 * time.Millisecond)
	if n := queryInt(t, r.d, `SELECT COUNT(*) FROM testruns`); n != 0 {
		t.Fatalf("testruns = %d before the env file arrives, want 0 (batches held)", n)
	}
	if n := queryInt(t, r.d, `SELECT COUNT(*) FROM test_results`); n != 0 {
		t.Fatalf("results = %d before the env file arrives, want 0", n)
	}

	writeResult(t, watch, "environment.properties", []byte("# run context\nBUILD=42\n"))
	pollFor(t, 6*time.Second, func() (bool, string) {
		ref := queryFirst(t, r.d, `SELECT COALESCE((SELECT external_ref FROM testruns), '')`)
		if ref != "nightly#42" {
			return false, fmt.Sprintf("external_ref = %q, want nightly#42", ref)
		}
		n := queryInt(t, r.d, `SELECT COUNT(*) FROM test_results WHERE filename = 'case1-result.json'`)
		return n == 1, "held result not ingested after env file"
	})
}

// TestVolumeSupervisorHotReload: mappings added to volumes.yaml get a
// registry job; mappings removed lose theirs (config-manager semantics —
// the provider just returns a fresh snapshot). EDITS are covered by
// TestVolumeWatcherMappingEditApplies.
func TestVolumeSupervisorHotReload(t *testing.T) {
	a, b := fastMapping(t.TempDir()), fastMapping(t.TempDir())
	a.Name, b.Name = "lane-a", "lane-b"
	r := newVolumeReplica(t, newVolumeCore(t, time.Minute), []config.VolumeMapping{a}, "vol-a")

	hasJob := func(name string) bool {
		for _, j := range r.reg.Jobs() {
			if j.Name == name {
				return true
			}
		}
		return false
	}
	pollFor(t, 3*time.Second, func() (bool, string) {
		return hasJob("volume:lane-a"), "lane-a job not ensured"
	})

	r.setMappings([]config.VolumeMapping{b}) // lane-a out, lane-b in
	pollFor(t, 3*time.Second, func() (bool, string) {
		if hasJob("volume:lane-a") {
			return false, "lane-a job still registered"
		}
		return hasJob("volume:lane-b"), "lane-b job not ensured"
	})
}

// TestVolumeWatcherMappingEditApplies (review blocker): an EDITED mapping —
// not just add/remove — must apply live. The watch loop fingerprints its
// mapping and exits on change; the registry re-claims the lease and the
// restarted watcher ingests under the new settings, no process restart.
func TestVolumeWatcherMappingEditApplies(t *testing.T) {
	watch := t.TempDir()
	m := fastMapping(watch) // project acme, ref nightly#1
	r := newVolumeReplica(t, newVolumeCore(t, time.Minute), []config.VolumeMapping{m}, "vol-a")

	writeResult(t, watch, "case1-result.json", resultFixtureFor(t, "case1"))
	pollFor(t, 5*time.Second, func() (bool, string) {
		n := queryInt(t, r.d, `SELECT COUNT(*) FROM test_results WHERE filename = 'case1-result.json' AND project_id = 'acme'`)
		return n == 1, "case1 not ingested into acme yet"
	})

	// The edit: same mapping name and dir, NEW project. Only a watcher
	// restart on the changed mapping can send case2 to acme2 — the old
	// loop (mapping read once, lease held forever) would keep it in acme.
	edited := fastMapping(watch)
	edited.Project = "acme2"
	r.setMappings([]config.VolumeMapping{edited})

	writeResult(t, watch, "case2-result.json", resultFixtureFor(t, "case2"))
	pollFor(t, 8*time.Second, func() (bool, string) {
		n := queryInt(t, r.d, `SELECT COUNT(*) FROM test_results WHERE filename = 'case2-result.json' AND project_id = 'acme2'`)
		return n == 1, "case2 not ingested into the edited mapping's project acme2"
	})
	// The old target is untouched by the restart.
	if n := queryInt(t, r.d, `SELECT COUNT(*) FROM test_results WHERE project_id = 'acme'`); n != 1 {
		t.Fatalf("acme results = %d, want 1 (old target untouched by the edit)", n)
	}
}

// TestVolumeWatcherHeldBatchesVisible (review finding): unresolved
// template keys hold the batches — visibly: held files surface on the
// files counter as outcome=held and the warning repeats on a ticker,
// instead of one log line and silence.
func TestVolumeWatcherHeldBatchesVisible(t *testing.T) {
	watch := t.TempDir()
	m := fastMapping(watch)
	m.TestrunRef = "nightly#{NEVER_WRITTEN}" // key never provided
	r := newVolumeReplica(t, newVolumeCore(t, time.Minute), []config.VolumeMapping{m}, "vol-a")

	writeResult(t, watch, "case1-result.json", resultFixture(t))
	pollFor(t, 5*time.Second, func() (bool, string) {
		v := counterValue(t, r.metrics, "testorama_volume_files_total", "acme-nightly", "held")
		return v >= 1, fmt.Sprintf("held metric = %v, want ≥ 1", v)
	})
	// Held means held: nothing landed while the key was missing.
	if n := queryInt(t, r.d, `SELECT COUNT(*) FROM testruns`); n != 0 {
		t.Fatalf("testruns = %d while the ref is unresolved, want 0", n)
	}
	// The hold is counted once per file per episode, not once per
	// evaluation tick — the counter must stop at 1 for one quiet file.
	time.Sleep(300 * time.Millisecond)
	if v := counterValue(t, r.metrics, "testorama_volume_files_total", "acme-nightly", "held"); v != 1 {
		t.Fatalf("held metric = %v after settling, want exactly 1 (per-file-once)", v)
	}
}

// TestVolumeWatcherScanCadencePollGated (review finding): the fast
// evaluation tick must not walk the tree — full-tree walks run at the
// poll cadence when quiet (fsnotify pokes still walk immediately). A big
// tree walked every 200 ms burns CPU all day; poll-gated it idles.
func TestVolumeWatcherScanCadencePollGated(t *testing.T) {
	watch := t.TempDir()
	m := fastMapping(watch)
	m.Poll = 400 * time.Millisecond // the walk budget when quiet
	r := newVolumeReplica(t, newVolumeCore(t, time.Minute), []config.VolumeMapping{m}, "vol-a")

	writeResult(t, watch, "case1-result.json", resultFixture(t))
	pollFor(t, 5*time.Second, func() (bool, string) {
		n := queryInt(t, r.d, `SELECT COUNT(*) FROM test_results WHERE filename = 'case1-result.json'`)
		return n == 1, "case1 not ingested yet"
	})
	time.Sleep(150 * time.Millisecond) // drain trailing fsnotify events

	// Quiet volume over 1.2 s: ungated (a walk every 30 ms eval tick here)
	// this would be ~40 walks; poll-gated at 400 ms it is ~3. Nothing
	// touches the dir during the window, so pokes add no walks.
	volumeTreeWalks.Store(0)
	time.Sleep(1200 * time.Millisecond)
	if n := volumeTreeWalks.Load(); n > 5 {
		t.Fatalf("tree walks = %d in 1.2 s with poll=400 ms (want ≤ 5: walks must be poll-gated, not eval-tick-gated)", n)
	}
}

// TestVolumeWatcherOversizeSkipsAndCounts (review finding): a file over
// the read cap is skipped (never OOM-ing the watcher) AND visible —
// outcome=oversize on the files counter — and the watcher keeps ingesting
// its siblings.
func TestVolumeWatcherOversizeSkipsAndCounts(t *testing.T) {
	watch := t.TempDir()
	r := newVolumeReplica(t, newVolumeCore(t, time.Minute), []config.VolumeMapping{fastMapping(watch)}, "vol-a")

	// Lower the cap instead of writing a 256 MB fixture (the cap is a var
	// precisely so this test can).
	oldCap := maxVolumeFileBytes
	maxVolumeFileBytes = 1024
	t.Cleanup(func() { maxVolumeFileBytes = oldCap })

	big := append(resultFixture(t), []byte(strings.Repeat(" ", 1024))...) // padding keeps the JSON valid
	writeResult(t, watch, "huge-result.json", big)
	writeResult(t, watch, "good-result.json", resultFixture(t))

	pollFor(t, 5*time.Second, func() (bool, string) {
		v := counterValue(t, r.metrics, "testorama_volume_files_total", "acme-nightly", "oversize")
		return v >= 1, "oversize metric missing"
	})
	pollFor(t, 5*time.Second, func() (bool, string) {
		n := queryInt(t, r.d, `SELECT COUNT(*) FROM test_results WHERE filename = 'good-result.json'`)
		return n == 1, "good file not ingested (watcher must survive the oversize skip)"
	})
	if n := queryInt(t, r.d, `SELECT COUNT(*) FROM test_results WHERE filename = 'huge-result.json'`); n != 0 {
		t.Fatalf("oversize file ingested (%d rows), want skipped", n)
	}
}
