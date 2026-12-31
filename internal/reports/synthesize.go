package reports

import (
	"context"
	"crypto/md5" //nolint:gosec // G501: not a trust decision: the release's own identity hash (core-api's calculateParametersHash, an md5 of the canonical parameter string) that the viewer addresses env-group files by; it must equal the CLI's and protects nothing (update-vendored-allure-report, design §6)
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"path"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

// History policies (spec 06 "history synthesis"): the sanctioned input is
// the DB aggregates; the policy selects which prior testRuns feed the trend.
type HistoryPolicy string

const (
	PolicyBranch   HistoryPolicy = "branch"   // same branch only (CI parity)
	PolicyBaseline HistoryPolicy = "baseline" // branch + baseline branches merged in
	// PolicyAll spans EVERY project testRun (cross-branch). It is NOT the
	// spec's merged-shard "one report for the whole pipeline" — that needs
	// parent_testrun_id testRun grouping (add-ui-shell); see add-reports
	// tasks 2.2 for the deferred sub-item.
	PolicyAll HistoryPolicy = "all"
)

// historyPolicy reads the testRun's configured policy + baselines from testRun
// properties: `report.history` = branch|baseline|all (default branch) and
// `report.history.baselines` = JSON array of baseline branch names.
func historyPolicy(m *TestRunMeta) (HistoryPolicy, []string) {
	p := HistoryPolicy(m.Prop("report.history"))
	switch p {
	case PolicyBranch, PolicyBaseline, PolicyAll:
	default:
		p = PolicyBranch
	}
	baselines := []string{}
	if raw := m.Prop("report.history.baselines"); raw != "" {
		var list []string
		if json.Unmarshal([]byte(raw), &list) == nil {
			for _, b := range list {
				if b = strings.TrimSpace(b); b != "" {
					baselines = append(baselines, b)
				}
			}
		}
	}
	return p, baselines
}

// testRunBranch resolves the testRun's branch: testRun property first, else the
// majority branch label of its latest results, else "".
func testRunBranch(m *TestRunMeta, latest []ResultRow) string {
	if b := m.Prop("branch"); b != "" {
		return b
	}
	counts := map[string]int{}
	for i := range latest {
		if b := latest[i].Label("branch"); b != "" {
			counts[b]++
		}
	}
	best, n := "", 0
	for b, c := range counts {
		if c > n || (c == n && b < best) {
			best, n = b, c
		}
	}
	return best
}

// Synthesizer builds every data file the vendored Awesome shell fetches,
// from the DB + storage, per testRun, on demand (spec 06 embedded mode).
type Synthesizer struct {
	db    *db.DB
	blobs storage.Storage

	// memo caches the last build per testRun id (review F4): one viewer page
	// load fetches ~20 data files and re-running a full Build for each was
	// pure waste. Snapshots are immutable after Build, so sharing a cached
	// pointer across concurrent requests is safe.
	mu   sync.RWMutex
	memo map[string]*memoBuild
}

// memoBuild is one cached build: the snapshot plus the ETag inputs it was
// built from (testRun counters + result seq + case-stats version + policy +
// vendored version — exactly the Snapshot.ETag formula).
type memoBuild struct {
	etag string
	snap *Snapshot
}

// memoCap bounds the memo table (one entry per testRun ever viewed). At cap
// the whole table drops: a rare one-shot rebuild storm beats an unbounded
// map on a long-lived server.
const memoCap = 256

// NewSynthesizer wires the synthesizer. blobs may be nil (tests): every
// attachment then resolves to the explicit pruned placeholder.
func NewSynthesizer(d *db.DB, blobs storage.Storage) *Synthesizer {
	return &Synthesizer{db: d, blobs: blobs, memo: map[string]*memoBuild{}}
}

// Snapshot is one testRun's synthesized report data: immutable after build,
// safe for concurrent reads (the handler synthesizes per request — live
// testRuns re-synthesize on demand; there is no report cache to invalidate).
type Snapshot struct {
	Meta     *TestRunMeta
	Results  []ResultRow // every attempt (retries included)
	Latest   []ResultRow // the attempts the tree shows (is_latest)
	byID     map[string]*ResultRow
	retries  map[string]int // case id → non-latest attempt count
	Trend    []TrendPoint   // policy-filtered prior testRuns, oldest → newest
	CaseHist map[string][]CaseHistoryItem
	Policy   HistoryPolicy
	partial  bool // some attachment blobs are pruned/missing
	etag     string

	// MetricRefs maps result id → the metrics its attachments extracted
	// (add-metric-history slice 2): per-result details carry them as a
	// testorama block so the UI pane + tier-2 augmentation can offer
	// series views that survive raw pruning. Read-only by convention
	// (shared with derived per-result snapshots).
	MetricRefs map[string][]MetricRef

	// filtered marks a dims-derived view (Filtered, add-ui-refactor D6):
	// status aggregates then derive from Latest, not the testRun's own
	// counters (which describe the FULL run). Unfiltered snapshots keep
	// reading Meta — the default path is byte-identical.
	filtered bool

	// sharedStageIdx (fix-report-steps) maps a staged fixture window
	// (group|name|start|stop) to its run-wide census (see
	// sharedStageInfo): the count of DISTINCT results whose staged
	// carrier lists the window verbatim, plus the window's OWNER — the
	// one result that actually ran the fixture. That is the data
	// signature of a session/class fixture: adapters write the
	// fixture's ONE-TIME window and re-list it verbatim for every
	// child test, while a function-scoped fixture's window differs per
	// result. Built once at Build (the run-wide view); derived
	// snapshots (per-result, filtered) SHARE the map read-only — the
	// fade is a run-level property and must not degrade to the derived
	// subset. convStageList marks stage nodes `shared: true` from it
	// (≥2 results + not the owner + window outside the result's own
	// window).
	sharedStageIdx map[string]*sharedStageInfo

	// containers (openspec add-allure2-container-ingest, design §9) maps a
	// result's SOURCE uuid to the run's landed containers naming it, in
	// the registry's order: their befores/afters merge into the result's Set up
	// and Tear down (bodyStages) and count in the shared-fixture census.
	// Loaded once per Build; derived snapshots share it read-only.
	containers map[string][]*containerFixtures
}

// Partial reports whether synthesis had to degrade (pruned blobs) — the
// report status endpoint surfaces this as synthesis_ok: partial (spec 06
// failure table: render with what exists, never fabricate).
func (s *Snapshot) Partial() bool { return s.partial }

// ETag is the per-testRun entity tag: hash over the synthesizer's revision, the
// vendored version, testRun counters, result seq, case-stats freshness and
// history policy (spec 06:
// "ETag from (testRun counters + case stats hash)"). Any new result, counter
// change or aggregate maintenance moves it.
func (s *Snapshot) ETag() string { return s.etag }

// TestRunProjectID resolves a testRun's owning project with one indexed row
// read — the auth-before-build path for the viewer mount (review F3): the
// guard needs the project before any synthesis runs, and a full Build is
// several queries over the whole results set.
func (s *Synthesizer) TestRunProjectID(ctx context.Context, testRun string) (string, error) {
	return (&store{db: s.db}).testRunProjectID(ctx, testRun)
}

// SnapshotFor returns the testRun's snapshot, memoized on the ETag inputs
// (review F4). The freshness check is cheap — testRun row + props +
// case-stats version, the same inputs the ETag hashes — so an unchanged
// testRun serves the cached snapshot, and any new result, counter change or
// aggregate maintenance rebuilds immediately (no TTL guessing; live
// testRuns move their stamp with every ingest).
//
// PRUNED-BLOB CAVEAT: the ledger's flags are read at build time, so a
// retention prune whose sweep drops a tombstoned reference's row AFTER
// caching leaves stale Missing flags in the cached snapshot until the
// stamp next moves (a FLAG set or cleared moves it at once — the run's
// flagged set is an input, fix-storage-trust-registered-blobs, design
// §6's standing residue; so does a reference TOMBSTONED, its count and
// newest deleted_at an input too — add-ingest-batch-packs, so a tombstoned
// packed attachment is missed from its tombstone past a cached build). Streaming still degrades correctly (Attachment
// re-reads the blob and answers the placeholder on miss), but
// synthesis_ok health must reflect reality — the report-status endpoint
// therefore calls Build, not this memoized path.
func (s *Synthesizer) SnapshotFor(ctx context.Context, project, testRun string) (*Snapshot, error) {
	st := &store{db: s.db}
	meta, err := st.loadTestRun(ctx, project, testRun)
	if err != nil {
		return nil, err
	}
	statsV, err := st.statsVersion(ctx, testRun)
	if err != nil {
		return nil, err
	}
	attCount, attMax, flags, err := st.attStamp(ctx, testRun)
	if err != nil {
		return nil, err
	}
	ctrCount, ctrMax, err := st.containerStamp(ctx, testRun)
	if err != nil {
		return nil, err
	}
	policy, _ := historyPolicy(meta)
	stamp := etagFor(meta, statsV, policy, VendoredVersion, attCount, attMax, flags, ctrCount, ctrMax)

	s.mu.RLock()
	m, ok := s.memo[testRun]
	s.mu.RUnlock()
	if ok && m.snap != nil && m.etag == stamp {
		return m.snap, nil
	}
	snap, err := s.Build(ctx, project, testRun)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	if len(s.memo) >= memoCap {
		s.memo = make(map[string]*memoBuild, memoCap/4)
	}
	s.memo[testRun] = &memoBuild{etag: snap.etag, snap: snap}
	s.mu.Unlock()
	return snap, nil
}

// Build snapshots one testRun's report data (mode/status included).
func (s *Synthesizer) Build(ctx context.Context, project, testRun string) (*Snapshot, error) {
	st := &store{db: s.db}
	meta, err := st.loadTestRun(ctx, project, testRun)
	if err != nil {
		return nil, err
	}
	results, err := st.results(ctx, testRun)
	if err != nil {
		return nil, err
	}

	snap := &Snapshot{Meta: meta, Results: results, byID: map[string]*ResultRow{}, retries: map[string]int{}}
	for i := range results {
		snap.byID[results[i].ID] = &results[i]
		if results[i].IsLatest {
			snap.Latest = append(snap.Latest, results[i])
		} else {
			snap.retries[results[i].CaseID]++
		}
	}
	// openspec add-allure2-container-ingest (design §9 THE READ): the
	// run's container rows, one query, grouped by the child uuid.
	if snap.containers, err = st.containers(ctx, testRun); err != nil {
		return nil, err
	}
	// fix-report-steps: the run-wide shared-fixture window index (see
	// the field doc). Eager, once per build; classic arrays skip fast.
	// The containers' entries count as carrier stages do (design §9).
	snap.sharedStageIdx = buildSharedStageIndex(results, snap.containers)

	// Trend points per the history policy (the testRun's own project — the
	// viewer mount resolves testRuns by id alone, project "").
	policy, baselines := historyPolicy(meta)
	snap.Policy = policy
	branch := testRunBranch(meta, snap.Latest)
	priors, err := st.priorTestRuns(ctx, meta.ProjectID, testRun, 64)
	if err != nil {
		return nil, err
	}
	allowed := map[string]bool{branch: true}
	if policy == PolicyBaseline {
		for _, b := range baselines {
			allowed[b] = true
		}
	}
	for _, p := range priors {
		if policy != PolicyAll && !allowed[p.Branch] {
			continue
		}
		snap.Trend = append(snap.Trend, p)
	}
	sort.Slice(snap.Trend, func(i, j int) bool { return snap.Trend[i].CreatedAt < snap.Trend[j].CreatedAt })

	// Per-case history (bounded per case).
	caseIDs := make([]string, 0, len(snap.Latest))
	seen := map[string]bool{}
	for i := range snap.Latest {
		if !seen[snap.Latest[i].CaseID] {
			seen[snap.Latest[i].CaseID] = true
			caseIDs = append(caseIDs, snap.Latest[i].CaseID)
		}
	}
	if snap.CaseHist, err = st.caseHistory(ctx, caseIDs, 15); err != nil {
		return nil, err
	}

	// Metric refs from the metrics table (add-metric-history slice 2):
	// detection for the pane sparklines + tier-2 augmentation, independent
	// of attachment blobs (a metric row outlives its pruned blob).
	if snap.MetricRefs, err = st.metricsForTestRun(ctx, testRun); err != nil {
		return nil, err
	}

	// Missing attachments follow the registry (openspec
	// fix-storage-trust-registered-blobs, design §6): the ledger says
	// which attachments are missed (store.results reads each row's flag
	// beside it — the truth table), and synthesis issues NO storage
	// request: the per-ref presence probe that made a live run's page load
	// cost one HEAD per attachment per refresh is gone. Missed blobs
	// degrade to placeholders (explicit, never fabricated bytes).
	if s.blobs == nil {
		// No storage configured (tests): every attachment stays missing.
		for i := range snap.Results {
			for j := range snap.Results[i].Attachments {
				snap.Results[i].Attachments[j].Missing = true
			}
		}
		snap.partial = len(snap.Latest) > 0 && hasAttachments(snap.Results)
	} else {
		for i := range snap.Results {
			for j := range snap.Results[i].Attachments {
				if snap.Results[i].Attachments[j].Missing {
					snap.partial = true
				}
			}
		}
	}

	statsV, err := st.statsVersion(ctx, testRun)
	if err != nil {
		return nil, err
	}
	attCount, attMax, flags, err := st.attStamp(ctx, testRun)
	if err != nil {
		return nil, err
	}
	ctrCount, ctrMax, err := st.containerStamp(ctx, testRun)
	if err != nil {
		return nil, err
	}
	snap.etag = etagFor(meta, statsV, policy, VendoredVersion, attCount, attMax, flags, ctrCount, ctrMax)
	return snap, nil
}

func hasAttachments(rows []ResultRow) bool {
	for i := range rows {
		if len(rows[i].Attachments) > 0 {
			return true
		}
	}
	return false
}

// synthesizerRevision is raised by any change that alters a synthesized file's
// bytes for unchanged inputs (openspec
// fix-awesome-summary-donut-and-fail-icon, design R4): the ETag hashes it, so a
// client holding the older bytes gets the new ones, not a 304.
// TestSynthesizerRevisionFollowsTheBytes holds the raise.
const synthesizerRevision = 1

// etagFor hashes every synthesis input: the vendored version, testRun
// counters, result seq, case-stats freshness, history policy, the
// attachment stamp (count, max stored_at and the run's flagged set), the
// run's CONTAINER stamp (count and newest created_at: a late or changed
// container moves it where no counter and no result_seq does — openspec
// add-allure2-container-ingest, design §9 THE STAMP) — and
// the PROPERTIES DIGEST (propsStamp). The props digest closes the
// SnapshotFor memo-staleness gap: report.mode, report.url, report.links,
// build.*, executor.* — any testrun_properties edit — moves the stamp, so
// the memoized snapshot rebuilds instead of serving the pre-edit bytes
// until restart. And the synthesizer's own revision: the inputs alone would
// confirm the bytes an older binary wrote as current.
func etagFor(m *TestRunMeta, statsV int64, policy HistoryPolicy, version string, attCount, attMax int64, flags string, ctrCount, ctrMax int64) string {
	h := sha256.New()
	fmt.Fprintf(h, "syn:%d|%s|%d|%d|%d|%d|%d|%d|%d|%d|%d|%d|%d|%s|%s|att:%d:%d:%s|ctr:%d:%d|props:%s",
		synthesizerRevision, version, m.Total, m.Passed, m.Failed, m.Broken, m.Skipped, m.Unknown,
		m.Flaky, m.ResultSeq, statsV, m.CreatedAt, m.FinishedAt, policy, m.ID, attCount, attMax, flags,
		ctrCount, ctrMax, propsStamp(m.Props))
	return hex.EncodeToString(h.Sum(nil))[:20]
}

// propsStamp canonicalizes the testRun properties map into a stable
// digest: keys sorted, key and value length-prefixed so no delimiter
// collision inside one pair can forge another (a value containing
// "=1;" cannot impersonate the next key). Hashed — the stamp is an
// etag input, never rendered.
func propsStamp(props map[string]string) string {
	if len(props) == 0 {
		return "-"
	}
	keys := make([]string, 0, len(props))
	for k := range props {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := sha256.New()
	for _, k := range keys {
		v := props[k]
		fmt.Fprintf(h, "%d:%s=%d:%s;", len(k), k, len(v), v)
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// Status is the report-status answer for the API (spec 06 API surface — the
// UI routes on it: embedded viewer vs link-out). It carries the same
// verdict + fail-knowledge fields as run list/detail rows
// (add-run-verdict-known-fails): the snapshot verdict/counters, plus the
// live knownFailsResolvedSince badge (filled by the handler's fresh
// defect-plane read — StatusOf itself stays a pure snapshot function).
type Status struct {
	Mode                    string       `json:"mode"`         // link | embedded
	Available               bool         `json:"available"`    // anything to view?
	SynthesisOK             string       `json:"synthesis_ok"` // ok | partial | n/a
	VendoredVersion         string       `json:"vendored_version"`
	HistoryPolicy           string       `json:"history_policy"`
	Verdict                 string       `json:"verdict,omitempty"`                 // failed | unstable | passed | no-results (presented vocabulary)
	KnownFails              int64        `json:"knownFails"`                        // snapshot (always present, like run rows)
	NewFails                int64        `json:"newFails"`                          // snapshot
	KnownFailsResolvedSince int64        `json:"knownFailsResolvedSince,omitempty"` // live badge (absent = 0)
	URL                     string       `json:"url,omitempty"`                     // link mode: the external report
	Links                   []StatusLink `json:"links,omitempty"`                   // named links (label + URL)
	Viewer                  string       `json:"viewer,omitempty"`
}

// StatusLink is one named testRun link (label + URL — opaque user input,
// never fetched or validated; spec 06 link mode). Value (add-project-git-
// link, design §5.1) rides the repository-built links alone.
type StatusLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
	Value string `json:"value,omitempty"`
}

// TestRunLinks parses the testRun's named links from the `report.links`
// property (JSON [{label,url}]); malformed input yields no links (opaque
// user data degrades silently, never 500s).
func TestRunLinks(raw string) []StatusLink {
	if raw == "" {
		return nil
	}
	var parsed []struct {
		Label string `json:"label"`
		URL   string `json:"url"`
	}
	if json.Unmarshal([]byte(raw), &parsed) != nil {
		return nil
	}
	out := make([]StatusLink, 0, len(parsed))
	for _, l := range parsed {
		if l.URL = strings.TrimSpace(l.URL); l.URL == "" {
			continue
		}
		if l.Label = strings.TrimSpace(l.Label); l.Label == "" {
			l.Label = l.URL
		}
		out = append(out, StatusLink{Label: l.Label, URL: l.URL})
	}
	if len(out) > 32 { // bounded surface; excess is a user-input smell
		out = out[:32]
	}
	return out
}

// StatusOf derives the report status from a snapshot. Mode resolution:
// `report.mode=embedded` forces the embedded viewer; `report.mode=link`
// forces link-out; unset defaults to EMBEDDED when the testRun carries
// ingested results (total > 0) — the executor's self-hosted url
// (executor.json reportUrl) then rides along on Status.URL for the
// external-report chip — and to link only when there are no results and
// an url exists (fix-link-mode-default; spec 06 as amended).
func StatusOf(snap *Snapshot) Status {
	if snap == nil || snap.Meta == nil {
		return Status{Mode: "embedded", Available: false, SynthesisOK: "n/a", VendoredVersion: VendoredVersion}
	}
	st := Status{
		Mode:            "embedded",
		Available:       snap.Meta.Total > 0,
		SynthesisOK:     "ok",
		VendoredVersion: VendoredVersion,
		HistoryPolicy:   string(snap.Policy),
		Viewer:          "/testruns/" + snap.Meta.ID + "/report/",
		Links:           TestRunLinks(snap.Meta.Prop("report.links")),
		Verdict:         snap.Meta.Verdict,
		KnownFails:      snap.Meta.KnownFails,
		NewFails:        snap.Meta.NewFails,
	}
	if snap.Partial() {
		st.SynthesisOK = "partial"
	}
	url := snap.Meta.Prop("report.url")
	if url != "" {
		st.URL = url
	}
	switch snap.Meta.Prop("report.mode") {
	case "embedded":
		// explicit embedded: render even when an executor url exists
	case "link":
		st.Mode, st.Available = "link", url != ""
		st.SynthesisOK = "n/a"
	default:
		if url != "" && snap.Meta.Total == 0 {
			// no ingested results: the executor's own report is all there
			// is — link out (the --include-report-only path). A LIVE run
			// with zero results so far briefly shows link mode, then flips
			// to embedded when the first results land (benign, by design).
			st.Mode, st.Available, st.SynthesisOK = "link", true, "n/a"
		}
		// results exist (total > 0): embedded wins — the executor url
		// stays on Status.URL; the view renders it as the external chip.
	}
	// Report-snapshot negotiation (add-ui-refactor D0): an UPLOADED
	// pre-generated report (the report_snapshot artifact) wins at the
	// viewer mount — the bytes are local, the most specific intent. The
	// mount validates ownership before serving (ReportArtifact); this
	// signals the mode from the link property alone.
	if snap.Meta.Prop(ReportSnapshotProp) != "" {
		st.Mode, st.Available, st.URL = "artifact", true, st.Viewer
	}
	return st
}

// --- data-file routing --------------------------------------------------------

// ErrUnavailable marks a synthesis miss (the handler answers the clear
// "report unavailable" JSON — never a half-rendered report).
var ErrUnavailable = fmt.Errorf("reports: no synthesized data at path")

// Data synthesizes one data-file path (relative to the shell root). Returns
// ErrUnavailable when the shell would fetch something the synthesizer does
// not produce — that is the runtime gap the golden contract test pins at
// re-vendor time.
func (s *Snapshot) Data(p string) (json.RawMessage, error) {
	p = strings.TrimPrefix(path.Clean("/"+p), "/")
	dir, base := path.Split(p)
	switch {
	case dir == "":
		return s.rootFile(base)
	case dir == "widgets/":
		return s.widgetFile(base)
	case dir == "widgets/default/":
		return s.tabWidgetFile(base)
	case dir == "data/" && base == "history-trend.json":
		return marshal(s.historyTrend())
	case dir == "data/test-results/":
		return s.testResult(strings.TrimSuffix(base, ".json"))
	case dir == "data/test-env-groups/":
		return s.envGroup(strings.TrimSuffix(base, ".json"))
	default:
		return nil, ErrUnavailable
	}
}

func (s *Snapshot) rootFile(name string) (json.RawMessage, error) {
	switch name {
	case "summary.json":
		return marshal(s.summary())
	case "test-results.json":
		return marshal(s.testResultsIndex())
	default:
		return nil, ErrUnavailable
	}
}

// widgetFile serves the global widget files. Two of them are answered in the
// release's shape with no entries — data Testorama does not model (design
// §5, the fetch contract re-made at 3.34.1): `resolution-categories.json`
// (the CLI's generateResolutionCategories writes `{groups}`; ours carries no
// resolution groups, so the reader sees what the CLI's own no-resolutions
// report shows — no Resolutions surface, no error) and `metrics.json` (the
// viewer fetches it on every load whatever `sections` says; the CLI writes no
// file when it found no metrics — the keys are the release's, the emptiness
// ours; a 404 on every load was the alternative).
func (s *Snapshot) widgetFile(name string) (json.RawMessage, error) {
	switch name {
	case "globals.json":
		return marshal(map[string]any{"errors": []any{}, "attachments": []any{}})
	case "statistic.json":
		return marshal(s.statistic())
	case "environments.json":
		return marshal([]map[string]string{{"id": "default", "name": "default"}})
	case "allure_environment.json":
		return marshal(s.environment())
	case "tree-filters.json":
		return marshal(s.treeFilters())
	case "quality-gate.json":
		return marshal(map[string]any{})
	case "categories.json":
		return marshal(s.categories())
	case "nav.json":
		return marshal(s.nav())
	case "charts.json":
		return marshal(s.charts())
	case "variables.json":
		return marshal(map[string]any{})
	case "timeline.json":
		return marshal(s.timeline())
	case "search-index.json", "tree.json":
		// The CLI writes these two per environment only; the global files
		// are answered with the same documents so the whole recorded file
		// set of a report is synthesized (the viewer fetches the per-tab
		// ones; the offline export writes the set).
		return s.tabWidgetFile(name)
	case "pie_chart.json":
		return marshal(s.pieChart())
	case "resolution-categories.json":
		return marshal(map[string]any{"groups": []any{}})
	case "metrics.json":
		return marshal(map[string]any{"current": []any{}, "history": []any{}})
	default:
		return nil, ErrUnavailable
	}
}

// tabWidgetFile serves the per-tree-tab files. The vendored build addresses
// the tree tab as "default" (the CLI's single-tree layout); anything else is
// a contract gap, surfaced as ErrUnavailable. The per-environment resolution
// widget is answered like the global one (design §5).
func (s *Snapshot) tabWidgetFile(name string) (json.RawMessage, error) {
	switch name {
	case "tree.json":
		return marshal(s.tree())
	case "statistic.json":
		return marshal(s.statistic())
	case "search-index.json":
		return marshal(s.searchIndex())
	case "nav.json":
		return marshal(s.nav())
	case "categories.json":
		return marshal(s.categories())
	case "variables.json":
		return marshal(map[string]any{})
	case "pie_chart.json":
		return marshal(s.pieChart())
	case "resolution-categories.json":
		return marshal(map[string]any{"groups": []any{}})
	default:
		return nil, ErrUnavailable
	}
}

func marshal(v any) (json.RawMessage, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("reports: marshal: %w", err)
	}
	return b, nil
}

// --- shared shapes -------------------------------------------------------------

// statistic is the counters object (omitzero statuses, like the CLI build).
type statistic map[string]int64

// statusCounts returns the status aggregates for the dataset this
// snapshot serves: the testRun's own counters unfiltered, the filtered
// Latest set on a dims view (the run counters would over-count).
func (s *Snapshot) statusCounts() (failed, broken, passed, skipped, unknown int64) {
	if !s.filtered {
		return s.Meta.Failed, s.Meta.Broken, s.Meta.Passed, s.Meta.Skipped, s.Meta.Unknown
	}
	for i := range s.Latest {
		switch s.Latest[i].Status {
		case "failed":
			failed++
		case "broken":
			broken++
		case "passed":
			passed++
		case "skipped":
			skipped++
		default:
			unknown++
		}
	}
	return
}

func (s *Snapshot) statistic() statistic {
	m := statistic{}
	add := func(k string, v int64) {
		if v > 0 {
			m[k] = v
		}
	}
	m["total"] = int64(len(s.Latest))
	if n := s.retryCount(); n > 0 {
		m["retries"] = n
	}
	failed, broken, passed, skipped, unknown := s.statusCounts()
	add("failed", failed)
	add("broken", broken)
	add("passed", passed)
	add("skipped", skipped)
	add("unknown", unknown)
	return m
}

func (s *Snapshot) retryCount() int64 {
	var n int64
	for _, c := range s.retries {
		n += int64(c)
	}
	return n
}

// ReportName is the testRun's display name.
func (s *Snapshot) ReportName() string {
	if t := strings.TrimSpace(s.Meta.Title); t != "" {
		return t
	}
	if r := s.Meta.ExternalRef; r != "" {
		return r
	}
	return s.Meta.ID
}

func (s *Snapshot) summary() map[string]any {
	flaky, retry := []string{}, []string{}
	for i := range s.Latest {
		r := &s.Latest[i]
		if r.Flaky {
			flaky = append(flaky, r.ID)
		}
		if s.retries[r.CaseID] > 0 {
			retry = append(retry, r.ID)
		}
	}
	return map[string]any{
		"stats":      s.statistic(),
		"status":     s.reportStatus(),
		"newTests":   s.LatestIDs(),
		"flakyTests": flaky,
		"retryTests": retry,
		// The release's key set (allure@3.34.1): `checks` is gone (the 3.16.0
		// CLI wrote it), `hasComparisonHistory` arrived; the two CI hrefs stay
		// empty as the CLI leaves them without a CI. The multi-file viewer
		// fetches none of this file (zero references in the 3.34.1 bundles) —
		// it remains the root index the 3.16.0 contract recorded.
		"hasComparisonHistory": false,
		"name":                 s.ReportName(),
		"duration":             s.Duration(),
		"createdAt":            s.FinishedOrCreated(),
		"plugin":               "Awesome",
		"pluginId":             "awesome",
		"pullRequestHref":      "",
		"jobHref":              "",
		"meta":                 map[string]any{"reportId": s.Meta.ID, "singleFile": false, "withTestResultsLinks": true},
		// testorama block (same convention as the per-result doc — NOT
		// viewer data; the vendored build ignores unknown keys): the style
		// view's BOOT RESOLUTION — the deep-route mount carries no project
		// param, and every /api/v1 read below the report is project-scoped.
		// One data-file fetch (the style prefixes serve the same dataset)
		// resolves it for external deep links with zero app context.
		"testorama": map[string]any{"project": s.Meta.ProjectID},
	}
}

func (s *Snapshot) reportStatus() string {
	failed, broken, _, skipped, unknown := s.statusCounts()
	switch {
	case failed > 0:
		return "failed"
	case broken > 0:
		return "broken"
	case unknown > 0:
		return "unknown"
	case skipped > 0:
		return "skipped"
	default:
		return "passed"
	}
}

func (s *Snapshot) Duration() int64 {
	if s.Meta.EndedAt > s.Meta.StartedAt {
		return s.Meta.EndedAt - s.Meta.StartedAt
	}
	return 0
}

// FinishedOrCreated is the report's creation stamp (finish time when the
// testRun finished, else creation).
func (s *Snapshot) FinishedOrCreated() int64 {
	if s.Meta.FinishedAt > 0 {
		return s.Meta.FinishedAt
	}
	return s.Meta.CreatedAt
}

// LatestIDs orders the latest result ids by start (the nav order).
func (s *Snapshot) LatestIDs() []string {
	ordered := s.orderedLatest()
	out := make([]string, len(ordered))
	for i := range ordered {
		out[i] = ordered[i].ID
	}
	return out
}

func (s *Snapshot) nav() []string { return s.LatestIDs() }

func (s *Snapshot) orderedLatest() []ResultRow {
	out := make([]ResultRow, len(s.Latest))
	copy(out, s.Latest)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].StartMs != out[j].StartMs {
			return out[i].StartMs < out[j].StartMs
		}
		return out[i].Seq < out[j].Seq
	})
	return out
}

func (s *Snapshot) testResultsIndex() map[string]any {
	byID := map[string]any{}
	for i := range s.Latest {
		r := &s.Latest[i]
		byID[r.ID] = map[string]any{
			"id": r.ID, "name": r.Name, "duration": r.DurationMs, "status": r.Status,
			"environment": defaultEnvironment, // the release's key (3.34.1): one environment per report
		}
	}
	return map[string]any{"byId": byID}
}

func (s *Snapshot) environment() []map[string]any {
	keys := sortedKeys(s.Meta.Props)
	out := []map[string]any{}
	for _, k := range keys {
		if strings.HasPrefix(k, "_") || strings.HasPrefix(k, "report.") {
			continue // internal plumbing is not environment display
		}
		out = append(out, map[string]any{"name": k, "values": []string{s.Meta.Props[k]}})
	}
	return out
}

func (s *Snapshot) treeFilters() map[string]any {
	tagSet := map[string]bool{}
	for i := range s.Latest {
		for _, l := range s.Latest[i].Labels {
			if l.Name == "tag" && l.Value != "" {
				tagSet[l.Value] = true
			}
		}
	}
	tags := sortedKeys(tagSet)
	return map[string]any{"tags": tags, "categories": []string{}}
}

func (s *Snapshot) categories() map[string]any {
	return map[string]any{"roots": []any{}, "nodes": map[string]any{}}
}

// --- tree ---------------------------------------------------------------------

// groupNode is one tree group (suite path segment).
type groupNode struct {
	NodeID    string    `json:"nodeId"`
	Name      string    `json:"name"`
	Statistic statistic `json:"statistic"`
	Groups    []string  `json:"groups"`
	Leaves    []string  `json:"leaves"`
}

func hashID(prefix, s string) string {
	sum := sha256.Sum256([]byte(s))
	return prefix + hex.EncodeToString(sum[:12])
}

// suitePath returns the group path for a result (parentSuite, suite,
// subSuite — empty segments dropped).
func suitePath(r *ResultRow) []string {
	var path []string
	for _, label := range []string{"parentSuite", "suite", "subSuite"} {
		if v := r.Label(label); v != "" {
			path = append(path, v)
		}
	}
	return path
}

func (s *Snapshot) tree() map[string]any {
	// leafNode is the 3.34.1 leaf (plugin-awesome's leafFactory): the keys
	// the release writes always, and the ones it writes only when there is
	// a value (parameters, severity, tags, categories; resolutionStatus
	// only on an unresolved failure — ours never resolves, so "none").
	type leafNode struct {
		NodeID              string   `json:"nodeId"`
		ID                  string   `json:"id"`
		Name                string   `json:"name"`
		Status              string   `json:"status"`
		Duration            int64    `json:"duration"`
		Flaky               bool     `json:"flaky"`
		Start               int64    `json:"start"`
		Retry               bool     `json:"retry"`
		RetriesCount        int      `json:"retriesCount"`
		RetriesStatusChange bool     `json:"retriesStatusChange"`
		ResolutionStatus    string   `json:"resolutionStatus,omitempty"`
		Parameters          []string `json:"parameters,omitempty"`
		Severity            string   `json:"severity,omitempty"`
		Tags                []string `json:"tags,omitempty"`
		GroupOrder          int      `json:"groupOrder"`
	}

	groups := map[string]*groupNode{}
	leaves := map[string]*leafNode{}
	rootLeaves := []string{}
	rootGroups := []string{}
	// The earlier attempts of every case, by case: hasRetriesStatusChange
	// reads them per leaf (one pass over the attempts, not one per leaf).
	attemptStatuses := map[string][]string{}
	for i := range s.Results {
		if a := &s.Results[i]; !a.IsLatest {
			attemptStatuses[a.CaseID] = append(attemptStatuses[a.CaseID], a.Status)
		}
	}

	stat := func() *statistic { st := statistic{"total": 0}; return &st }
	bump := func(st *statistic, status string) {
		(*st)["total"]++
		if v, ok := (*st)[status]; ok {
			(*st)[status] = v + 1
		} else {
			(*st)[status] = 1
		}
	}

	ensureGroup := func(segs []string) *groupNode {
		id := ""
		var parent *groupNode
		for _, seg := range segs {
			id += "\x00" + seg
			nodeID := hashID("g", id)
			g, ok := groups[nodeID]
			if !ok {
				g = &groupNode{NodeID: nodeID, Name: seg, Statistic: *stat()}
				groups[nodeID] = g
				if parent != nil {
					parent.Groups = append(parent.Groups, nodeID)
				} else {
					rootGroups = append(rootGroups, nodeID)
				}
			}
			parent = g
		}
		return parent
	}

	for _, r := range s.orderedLatest() {
		leaf := &leafNode{
			NodeID:              r.ID,
			ID:                  firstNonEmpty(r.HistoryID, r.CaseID),
			Name:                firstNonEmpty(r.Name, r.CaseName),
			Status:              r.Status,
			Duration:            r.DurationMs,
			Flaky:               r.Flaky,
			Start:               r.StartMs,
			RetriesCount:        s.retries[r.CaseID],
			RetriesStatusChange: hasRetriesStatusChange(r.Status, attemptStatuses[r.CaseID]),
		}
		leaf.Retry = leaf.RetriesCount > 0
		// The release's optional leaf keys (3.20.1 parameters in the tree,
		// 3.18.0 the severity filter, 3.16.1 the resolution status).
		leaf.Parameters = append(leaf.Parameters, leafParameterValues(parseParams(r.Parameters))...)
		if sev := r.Label(severityLabelName); sev != "" {
			leaf.Severity = sev
		}
		for _, l := range r.Labels {
			if l.Name == "tag" && l.Value != "" {
				leaf.Tags = append(leaf.Tags, l.Value)
			}
		}
		if r.Status == "failed" || r.Status == "broken" {
			leaf.ResolutionStatus = "none" // unresolved failure: Testorama projects no resolutions (design §5)
		}
		leaves[r.ID] = leaf

		segs := suitePath(&r)
		if len(segs) == 0 {
			leaf.GroupOrder = len(rootLeaves) + 1
			rootLeaves = append(rootLeaves, r.ID)
			continue
		}
		g := ensureGroup(segs)
		leaf.GroupOrder = len(g.Leaves) + 1
		g.Leaves = append(g.Leaves, r.ID)
		// Bubble counters up the chain.
		id := ""
		for _, seg := range segs {
			id += "\x00" + seg
			if g2 := groups[hashID("g", id)]; g2 != nil {
				bump(&g2.Statistic, r.Status)
			}
		}
	}

	groupsJSON := map[string]any{}
	for id, g := range groups {
		groupsJSON[id] = map[string]any{
			"nodeId": g.NodeID, "name": g.Name, "statistic": g.Statistic,
			"groups": g.Groups, "leaves": g.Leaves,
		}
	}
	return map[string]any{
		"root":       map[string]any{"leaves": rootLeaves, "groups": rootGroups},
		"leavesById": leaves,
		"groupsById": groupsJSON,
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// --- search index ----------------------------------------------------------------

// searchableLabels is plugin-awesome@3.34.1's SEARCHABLE_LABELS: the only
// label kinds the search document indexes.
var searchableLabels = map[string]bool{
	"owner": true, "parentSuite": true, "suite": true, "subSuite": true,
	"package": true, "testClass": true, "testMethod": true,
	"epic": true, "feature": true, "story": true, "tag": true,
	"host": true, "thread": true,
}

// joinSearchValues is plugin-awesome@3.34.1's joinSearchValues: the unique
// trimmed non-empty values joined by one space; "" when there is none (the
// CLI omits the key — so does the caller).
func joinSearchValues(values []string) string {
	seen := map[string]bool{}
	var uniq []string
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v != "" && !seen[v] {
			seen[v] = true
			uniq = append(uniq, v)
		}
	}
	return strings.Join(uniq, " ")
}

// searchIndex is plugin-awesome@3.34.1's searchDocumentFactory, one document
// per latest result: the fields the viewer's search reads (3.21.0 aligned
// them with the indexed fields — the retry hash is searchable, the history
// id is gone).
func (s *Snapshot) searchIndex() []map[string]any {
	out := []map[string]any{}
	for _, r := range s.orderedLatest() {
		var labels, owner, tags []string
		for _, l := range r.Labels {
			switch {
			case l.Name == "tag" && l.Value != "":
				tags = append(tags, l.Value)
				if searchableLabels[l.Name] && l.Value != "" {
					labels = append(labels, l.Name+":"+l.Value, l.Value)
				}
			case l.Name == "owner" && l.Value != "":
				owner = append(owner, l.Value)
				labels = append(labels, l.Name+":"+l.Value, l.Value)
			case searchableLabels[l.Name] && l.Value != "":
				labels = append(labels, l.Name+":"+l.Value, l.Value)
			}
		}
		var params []string
		for _, p := range parseParams(r.Parameters) {
			if p.Hidden {
				continue
			}
			if p.Masked {
				params = append(params, p.Name)
				continue
			}
			v := jsString(p.Value)
			params = append(params, p.Name+":"+v, p.Name, v)
		}
		var links []string
		for _, l := range parseLinks(r.Links) {
			links = append(links, l.Name, l.URL, l.Type)
		}
		doc := map[string]any{
			"id": r.ID, "nodeId": r.ID,
			"name":      firstNonEmpty(r.Name, r.CaseName),
			"fullName":  firstNonEmpty(r.FullName, r.CaseFullName),
			"retryHash": identityOf(&r).retryHash,
		}
		// The joined fields: the CLI's joinSearchValues yields undefined for
		// an empty set and JSON.stringify omits the key — so does this.
		for field, values := range map[string][]string{
			"labels": labels, "owner": owner, "tags": tags, "parameters": params, "links": links,
		} {
			if v := joinSearchValues(values); v != "" {
				doc[field] = v
			}
		}
		if v := strings.TrimSpace(r.Message); v != "" {
			doc["statusMessage"] = v
		}
		out = append(out, doc)
	}
	return out
}

type paramView struct {
	Name     string `json:"name"`
	Value    any    `json:"value"`
	Hidden   bool   `json:"hidden"`
	Excluded bool   `json:"excluded"`
	Masked   bool   `json:"masked"`
}

func (p paramView) pvalue() string { return fmt.Sprint(p.Value) }

// The release's identity of one result (core-api@3.34.1's identity.js), in
// the keys the 3.34.1 viewer reads off the result detail and the search
// index: the env-group file's address (`testCaseHash.parametersHash`), the
// retry hash the result header shows a copy button for, and the search
// corpus. THE IDS DEVIATION STANDS: the CLI's testCaseHash is md5 of the
// adapter's testCaseId (else of the fullName) — a value our read model does
// not carry — so ours is our case id; the viewer treats it as an opaque key
// it echoes into fetch paths (conformanceDeviations["ids"]). The parameters
// hash IS the release's own derivation — content, not a row id.
type resultIdentity struct {
	testCaseHash   string
	parametersHash string
	retryHash      string
}

// defaultEnvironment is the one environment a Testorama report names — the
// CLI's DEFAULT_ENVIRONMENT; environmentHash is null for it, as the CLI's
// calculateEnvironmentHash leaves it.
const defaultEnvironment = "default"

// unknownParameterValue is core-api's UNKNOWN_PARAMETER_VALUE.
const unknownParameterValue = "#___unknown_value___#"

// maskedParameterValue is core-api's maskedParameterPlaceholder.
const maskedParameterValue = "<masked>"

// severityLabelName is core-api's severityLabelName.
const severityLabelName = "severity"

// testCaseOf is the result's testCase object as the release writes it
// (core@3.34.1's processTestCase): id, name and fullName always; allureId
// only when the result carries an ALLURE_ID label (the CLI omits the key
// when there is none). The id is our case id (the ids deviation); the
// CLI's externalId (the adapter's testCaseId) is not in our read model.
func testCaseOf(r *ResultRow) map[string]any {
	tc := map[string]any{
		"id": r.CaseID,
		// name falls back to the fullName's last segment, as the CLI's
		// UNKNOWN test case name does not apply to a named case.
		"name":     firstNonEmpty(r.CaseName, r.Name),
		"fullName": firstNonEmpty(r.CaseFullName, r.FullName),
	}
	if id := r.Label("ALLURE_ID"); id != "" {
		tc["allureId"] = id
	}
	return tc
}

// RetryHash is the release's retry hash of one result as Testorama writes it
// (resultIdentity): the address of its env-group file,
// data/test-env-groups/<retryHash>.json, for the 3.34.1 viewer and the
// offline export alike.
func RetryHash(r *ResultRow) string { return identityOf(r).retryHash }

func identityOf(r *ResultRow) resultIdentity {
	tc := r.CaseID
	ph := md5Hex(stringifyIdentityParameters(parseParams(r.Parameters)))
	return resultIdentity{testCaseHash: tc, parametersHash: ph, retryHash: tc + "." + ph}
}

// stringifyIdentityParameters is core-api@3.34.1's stringifyIdentityParameters:
// the parameters with a name that are not excluded, their value defaulted
// when absent, ordered by (name, value) in UTF-8 byte order, consecutive
// duplicates dropped, `name:value` joined by commas.
func stringifyIdentityParameters(params []paramView) string {
	type pair struct{ name, value string }
	var norm []pair
	for _, p := range params {
		if p.Name == "" || p.Excluded {
			continue
		}
		v := ""
		if p.Value != nil {
			v = jsString(p.Value)
		} else {
			v = unknownParameterValue
		}
		norm = append(norm, pair{p.Name, v})
	}
	sort.SliceStable(norm, func(i, j int) bool {
		if norm[i].name != norm[j].name {
			return norm[i].name < norm[j].name
		}
		return norm[i].value < norm[j].value
	})
	var parts []string
	for i, p := range norm {
		if i > 0 && p == norm[i-1] {
			continue
		}
		parts = append(parts, p.name+":"+p.value)
	}
	return strings.Join(parts, ",")
}

// leafParameterValues is the leaf's `parameters` (leafFactory): the values
// of the parameters that are not hidden — masked ones as the placeholder —
// keeping the truthy ones, as JS coerces them.
func leafParameterValues(params []paramView) []string {
	var out []string
	for _, p := range params {
		if p.Hidden {
			continue
		}
		if p.Masked {
			out = append(out, maskedParameterValue)
			continue
		}
		switch v := p.Value.(type) {
		case nil:
		case string:
			if v != "" {
				out = append(out, v)
			}
		case bool:
			if v {
				out = append(out, "true")
			}
		case float64:
			if v != 0 {
				out = append(out, jsString(v))
			}
		default:
			out = append(out, jsString(v))
		}
	}
	return out
}

// jsString renders a decoded JSON value the way a JS template literal would
// (`${value}`): strings as themselves, booleans, integers without a point,
// null as "null".
func jsString(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case string:
		return x
	case bool:
		if x {
			return "true"
		}
		return "false"
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1e21 {
			return strconv.FormatFloat(x, 'f', 0, 64)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	default:
		return fmt.Sprint(x)
	}
}

// hasRetriesStatusChange is core-api@3.34.1's hasRetriesStatusChange: the
// current status and some earlier attempt's status are both among failed,
// broken and passed — and differ.
func hasRetriesStatusChange(current string, attemptStatuses []string) bool {
	in := func(st string) bool { return st == "failed" || st == "broken" || st == "passed" }
	if !in(current) {
		return false
	}
	for _, st := range attemptStatuses {
		if in(st) && st != current {
			return true
		}
	}
	return false
}

func md5Hex(s string) string {
	sum := md5.Sum([]byte(s)) //nolint:gosec // G401: the same identity hash, never a credential or a signature: the release's parametersHash, mirrored so the viewer's env-group address resolves (update-vendored-allure-report, design §6)
	return hex.EncodeToString(sum[:])
}

func parseParams(raw string) []paramView {
	if raw == "" {
		return nil
	}
	var parsed []paramView
	if json.Unmarshal([]byte(raw), &parsed) != nil {
		return nil
	}
	return parsed
}

type linkView struct {
	Name string `json:"name,omitempty"`
	URL  string `json:"url"`
	Type string `json:"type,omitempty"`
}

func parseLinks(raw string) []linkView {
	if raw == "" {
		return nil
	}
	var parsed []linkView
	if json.Unmarshal([]byte(raw), &parsed) != nil {
		return nil
	}
	return parsed
}

// --- charts (history/trend injection) -----------------------------------------

func (s *Snapshot) charts() map[string]any {
	charts := map[string]any{}
	charts["status"] = map[string]any{
		"type": "currentStatus", "title": "Current status",
		"data": s.statistic(),
	}
	charts["dynamics"] = map[string]any{
		"type": "statusDynamics", "title": "Status dynamics",
		"data": s.trendSeries(),
	}
	charts["severities"] = map[string]any{
		"type": "testResultSeverities", "title": "Test results by severities",
		"data":     s.severities(),
		"levels":   []string{"blocker", "critical", "normal", "minor", "trivial", "unset"},
		"statuses": []string{"passed", "failed", "broken", "skipped", "unknown"},
	}
	charts["transitions"] = map[string]any{
		"type": "statusTransitions", "title": "Status transitions",
		"data": s.transitionsSeries(),
	}
	charts["growth"] = map[string]any{
		"type": "testBaseGrowthDynamics", "title": "Test base growth dynamics",
		"data":     s.growthSeries(),
		"statuses": []string{"failed", "broken", "passed", "skipped", "unknown"},
	}
	charts["coverage"] = map[string]any{
		"type": "coverageDiff", "title": "Coverage diff map",
		"treeMap": s.coverageTree(),
	}
	charts["successRate"] = map[string]any{
		"type": "successRateDistribution", "title": "Success rate distribution",
		"treeMap": s.successTree(),
	}
	charts["problems"] = map[string]any{
		"type": "problemsDistribution", "title": "Problems distribution by environment",
		"data": []any{},
	}
	for _, by := range []string{"features", "epics", "suites"} {
		charts["stability-"+by] = map[string]any{
			"type": "stabilityDistribution", "title": "Stability distribution by " + by,
			"data": []any{}, "keys": map[string]any{}, "threshold": 90,
		}
	}
	return charts
}

// trendSeries is the sanctioned history injection: one point per prior
// testRun (per the policy), newest last, current last-but-labeled. Points
// carry only aggregate counters — nothing fabricated.
func (s *Snapshot) trendSeries() []map[string]any {
	series := []map[string]any{}
	for _, p := range s.Trend {
		series = append(series, map[string]any{
			"statistic": pointStat(p.Total, p.Passed, p.Failed, p.Broken, p.Skipped, p.Unknown),
			"id":        p.TestRunID,
			"timestamp": p.CreatedAt,
			"name":      firstNonEmpty(p.ExternalRef, p.Title, p.TestRunID),
		})
	}
	series = append(series, map[string]any{
		"statistic": s.statistic(),
		"id":        "current",
		"timestamp": s.FinishedOrCreated(),
		"name":      "current",
	})
	return series
}

// historyTrend synthesizes data/history-trend.json: one point per prior
// testRun (the SAME policy-filtered Trend the dynamics chart reads), the
// current run last — the Allure-2 history-trend contract (buildOrder /
// reportName / statistic{...} / time{start,stop,duration}), the cross-
// version shape trend consumers key on. Every value stays a sanctioned
// aggregate: run counters, run window timestamps (created_at fallback),
// run refs/titles. The current vendored Awesome build does not fetch this
// path (verified 3.16.0 — click-through + bundle grep); it is served as a
// user-observed defensive contract so the mount stays self-contained for
// any Allure-2-style consumer, and pinned in the golden fetch set.
func (s *Snapshot) historyTrend() []map[string]any {
	out := make([]map[string]any, 0, len(s.Trend)+1)
	for i, p := range s.Trend {
		start := p.StartedAt
		if start == 0 {
			start = p.CreatedAt
		}
		stop := p.EndedAt
		if stop == 0 {
			stop = start
		}
		duration := stop - start
		if duration < 0 {
			duration = 0
		}
		entry := map[string]any{
			"buildOrder": i + 1, // ordinal, oldest first (newest = highest before current)
			"name":       firstNonEmpty(p.ExternalRef, p.Title, p.TestRunID),
			"reportName": firstNonEmpty(p.Title, p.ExternalRef, p.TestRunID),
			"statistic":  pointStat(p.Total, p.Passed, p.Failed, p.Broken, p.Skipped, p.Unknown),
			"time":       map[string]any{"start": start, "stop": stop, "duration": duration},
		}
		if p.ReportURL != "" {
			entry["reportUrl"] = p.ReportURL
		}
		out = append(out, entry)
	}
	// The current run closes the series (Allure-2 semantics: the report
	// itself is the final trend point).
	start := s.Meta.StartedAt
	if start == 0 {
		start = s.Meta.CreatedAt
	}
	stop := s.Meta.EndedAt
	if stop == 0 {
		stop = s.FinishedOrCreated()
	}
	duration := stop - start
	if duration < 0 {
		duration = 0
	}
	out = append(out, map[string]any{
		"buildOrder": len(s.Trend) + 1,
		"name":       "current",
		"reportName": s.ReportName(),
		"statistic":  s.statistic(),
		"time":       map[string]any{"start": start, "stop": stop, "duration": duration},
	})
	return out
}

func pointStat(total, passed, failed, broken, skipped, unknown int64) statistic {
	m := statistic{"total": total}
	for k, v := range map[string]int64{"passed": passed, "failed": failed, "broken": broken, "skipped": skipped, "unknown": unknown} {
		if v > 0 {
			m[k] = v
		}
	}
	return m
}

func (s *Snapshot) transitionsSeries() []map[string]any {
	// Per-case transition derivation across arbitrary trend testRuns is not
	// part of the aggregates the DB maintains; the CLI build itself emits
	// zero deltas when it cannot derive them. Omitted, never fabricated.
	series := []map[string]any{}
	var prevTS int64
	for _, p := range s.Trend {
		series = append(series, map[string]any{
			"id": p.TestRunID, "timestamp": p.CreatedAt, "prevItemTimestamp": prevTS,
			"fixed": 0, "regressed": 0, "malfunctioned": 0,
		})
		prevTS = p.CreatedAt
	}
	series = append(series, map[string]any{
		"id": "current", "timestamp": s.FinishedOrCreated(), "prevItemTimestamp": prevTS,
		"fixed": 0, "regressed": 0, "malfunctioned": 0,
	})
	return series
}

func (s *Snapshot) growthSeries() []map[string]any {
	series := []map[string]any{}
	entry := func(id string, ts int64) map[string]any {
		e := map[string]any{"id": id, "timestamp": ts}
		for _, st := range []string{"failed", "broken", "passed", "skipped", "unknown"} {
			e["new:"+st] = 0
			e["removed:"+st] = 0
		}
		return e
	}
	for _, p := range s.Trend {
		series = append(series, entry(p.TestRunID, p.CreatedAt))
	}
	series = append(series, entry("current", s.FinishedOrCreated()))
	return series
}

type treemapNode struct {
	ID            string         `json:"id"`
	Value         int64          `json:"value,omitempty"`
	NewCount      int64          `json:"newCount"`
	DeletedCount  int64          `json:"deletedCount"`
	DisabledCount int64          `json:"disabledCount"`
	EnabledCount  int64          `json:"enabledCount"`
	PassedTests   int64          `json:"passedTests,omitempty"`
	FailedTests   int64          `json:"failedTests,omitempty"`
	OtherTests    int64          `json:"otherTests,omitempty"`
	ColorValue    int64          `json:"colorValue"`
	Children      []*treemapNode `json:"children,omitempty"`
}

func (s *Snapshot) coverageTree() *treemapNode {
	root := &treemapNode{ID: "root", Children: []*treemapNode{}}
	bySuite := map[string]*treemapNode{}
	for i := range s.Latest {
		r := &s.Latest[i]
		suite := firstNonEmpty(r.Label("suite"), "__unknown")
		n, ok := bySuite[suite]
		if !ok {
			n = &treemapNode{ID: suite, Children: []*treemapNode{}}
			bySuite[suite] = n
			root.Children = append(root.Children, n)
		}
		child := &treemapNode{ID: firstNonEmpty(r.Name, r.CaseName), Value: 1, NewCount: 1, ColorValue: 1}
		n.Children = append(n.Children, child)
		n.NewCount++
		root.NewCount++
	}
	return root
}

func (s *Snapshot) successTree() *treemapNode {
	root := &treemapNode{ID: "root", Children: []*treemapNode{}}
	bySuite := map[string]*treemapNode{}
	isPass := func(st string) bool { return st == "passed" }
	isFail := func(st string) bool { return st == "failed" || st == "broken" }
	for i := range s.Latest {
		r := &s.Latest[i]
		suite := firstNonEmpty(r.Label("suite"), "__unknown")
		n, ok := bySuite[suite]
		if !ok {
			n = &treemapNode{ID: suite, Children: []*treemapNode{}}
			bySuite[suite] = n
			root.Children = append(root.Children, n)
		}
		child := &treemapNode{ID: firstNonEmpty(r.Name, r.CaseName), Value: 1, ColorValue: 1}
		switch {
		case isPass(r.Status):
			child.PassedTests, n.PassedTests, root.PassedTests = 1, n.PassedTests+1, root.PassedTests+1
		case isFail(r.Status):
			child.FailedTests, n.FailedTests, root.FailedTests = 1, n.FailedTests+1, root.FailedTests+1
		default:
			child.OtherTests, n.OtherTests, root.OtherTests = 1, n.OtherTests+1, root.OtherTests+1
		}
		n.Children = append(n.Children, child)
	}
	return root
}

func (s *Snapshot) severities() []map[string]int64 {
	levels := []string{"blocker", "critical", "normal", "minor", "trivial"}
	counts := map[string]map[string]int64{}
	for _, lvl := range levels {
		counts[lvl] = map[string]int64{}
	}
	unset := map[string]int64{}
	for i := range s.Latest {
		r := &s.Latest[i]
		sev := r.Label("severity")
		bucket := unset
		if sev != "" {
			if counts[sev] == nil {
				counts[sev] = map[string]int64{} // non-standard severity label reads as unset
				sev = ""
			} else {
				bucket = counts[sev]
			}
		}
		if sev != "" {
			bucket[r.Status]++
		} else {
			unset[r.Status]++
		}
	}
	out := make([]map[string]int64, 0, len(levels)+1)
	for _, lvl := range levels {
		out = append(out, map[string]int64{"id": 0, "passed": counts[lvl]["passed"], "failed": counts[lvl]["failed"],
			"broken": counts[lvl]["broken"], "skipped": counts[lvl]["skipped"], "unknown": counts[lvl]["unknown"]})
	}
	out = append(out, map[string]int64{"id": 0, "passed": unset["passed"], "failed": unset["failed"],
		"broken": unset["broken"], "skipped": unset["skipped"], "unknown": unset["unknown"]})
	return out
}

// --- pie chart (defensive CLI-parity file) --------------------------------------

type pieSlice struct {
	D      string `json:"d"`
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

// timeline is plugin-api@3.34.1's createTimelineData over every attempt:
// one item per result that started and stopped (a duration of 1 ms or
// more) and carries both a host and a thread label — the bars the Timeline
// tab draws. (The 3.16.0 timeline read the tree and this file stayed empty;
// the 3.34.1 timeline reads this file and shows its empty state without
// items — the gap the 3.34.1 conformance run closed.)
func (s *Snapshot) timeline() []map[string]any {
	out := []map[string]any{}
	for i := range s.Results {
		r := &s.Results[i]
		if r.StartMs <= 0 || r.StopMs <= 0 {
			continue
		}
		dur := r.DurationMs
		if dur == 0 {
			dur = r.StopMs - r.StartMs
		}
		if dur < 1 {
			continue
		}
		host, thread := r.Label("host"), r.Label("thread")
		if host == "" || thread == "" {
			continue
		}
		out = append(out, map[string]any{
			"id":              r.ID,
			"retryHash":       identityOf(r).retryHash,
			"name":            firstNonEmpty(r.Name, r.CaseName),
			"status":          r.Status,
			"flaky":           r.Flaky,
			"isRetry":         !r.IsLatest,
			"environment":     defaultEnvironment,
			"host":            host,
			"thread":          thread,
			"start":           r.StartMs,
			"duration":        dur,
			"environmentName": defaultEnvironment,
		})
	}
	return out
}

// pieChart renders the status ring: the CLI precomputes the SVG path data and
// the viewer draws it as served, so the slices are the release's own (statuses
// in its order, pie_arcs.go's paths; its one `__empty__` slice for a total of
// zero).
func (s *Snapshot) pieChart() map[string]any {
	order := []string{"failed", "broken", "passed", "skipped", "unknown"}
	failed, broken, passed, skipped, unknown := s.statusCounts()
	counts := map[string]int64{
		"failed": failed, "broken": broken, "passed": passed,
		"skipped": skipped, "unknown": unknown,
	}
	slices := []pieSlice{}
	var sizes []int64
	for _, st := range order {
		if c := counts[st]; c > 0 {
			slices = append(slices, pieSlice{Status: st, Count: c})
			sizes = append(sizes, c)
		}
	}
	if len(slices) == 0 {
		slices = []pieSlice{{D: emptyRing(), Status: "__empty__", Count: 1}}
	} else {
		for i, d := range pieArcs(sizes) {
			slices[i].D = d
		}
	}
	// percentage is the release's success rate (web-commons@3.34.1's
	// getPieChartValues: floor(rate * 10000 + 1e-7) / 100) over the statuses
	// core-api's success rate counts — passed, failed and broken (3.18.0
	// #937). The Awesome mount is the oracle's surface and shows the
	// oracle's number; OUR composed ring keeps passed over total, floored
	// (design §10's ruling — the two are recorded apart).
	included := failed + broken + passed
	rate := 0.0
	if included > 0 {
		rate = float64(passed) / float64(included)
	}
	pct := math.Floor(rate*10000+1e-7) / 100
	return map[string]any{"slices": slices, "percentage": pct}
}

// --- per-result detail -----------------------------------------------------------

func (s *Snapshot) testResult(id string) (json.RawMessage, error) {
	r, ok := s.byID[id]
	if !ok {
		return nil, ErrUnavailable
	}
	groupPath := suitePath(r)
	labels := make([]map[string]string, 0, len(r.Labels))
	grouped := map[string][]string{}
	for _, l := range r.Labels {
		labels = append(labels, map[string]string{"name": l.Name, "value": l.Value})
		grouped[l.Name] = append(grouped[l.Name], l.Value)
	}
	for k := range grouped {
		if len(grouped[k]) == 0 {
			grouped[k] = []string{}
		}
	}
	breadcrumbs := [][]string{}
	if len(groupPath) > 0 {
		breadcrumbs = append(breadcrumbs, groupPath)
	}
	attachments := s.attachmentLinks(r)
	bodySteps, setup, teardown := bodyStages(s, r, r.StepsJSON())
	identity := identityOf(r)
	var attemptStatuses []string
	for i := range s.Results {
		if a := &s.Results[i]; a.CaseID == r.CaseID && !a.IsLatest {
			attemptStatuses = append(attemptStatuses, a.Status)
		}
	}
	// CLI parity (pinned by the conformance corpus): the official build
	// folds the result-level attachments into the Test body AFTER the last
	// top-level step, so they render inline — the attachments array keeps
	// them for the Attachments tab too.
	bodySteps = append(bodySteps, attachments...)
	retries := []map[string]any{}
	for i := range s.Results {
		att := &s.Results[i]
		if att.CaseID == r.CaseID && !att.IsLatest {
			retries = append(retries, map[string]any{
				"id": att.ID, "name": att.Name, "status": att.Status,
				"duration": att.DurationMs, "start": att.StartMs, "stop": att.StopMs,
				"retry": true, "timestamp": att.StartMs,
			})
		}
	}
	// OLDEST FIRST, as the 3.34.1 release writes the history (allure3
	// #1034) and as its viewer renders the array — unsorted (the store
	// loads a case's prior runs newest first; walk them backwards).
	history := []map[string]any{}
	for i := len(s.CaseHist[r.CaseID]) - 1; i >= 0; i-- {
		h := s.CaseHist[r.CaseID][i]
		if h.TestRunID == s.Meta.ID {
			continue
		}
		// Time fields the vendored viewer's History tab derives its date
		// from (the history item's rule — synthesize_history_test.go's
		// citation): stop first, then start+duration — without either the
		// entry renders "Unknown date". Results that carry no start at all
		// fall back to the owning run's created_at (run-level timestamp:
		// always present, monotonic per run).
		start := h.StartMs
		if start == 0 {
			start = h.RunCreatedAt
		}
		stop := h.StopMs
		if stop == 0 {
			stop = start + h.DurationMs
		}
		history = append(history, map[string]any{
			"id": h.TestRunID, "name": h.TestRunID, "status": h.Status,
			"timestamp": h.CreatedAt, "duration": h.DurationMs,
			"start": start, "stop": stop,
		})
	}
	detail := map[string]any{
		"id":       r.ID,
		"name":     firstNonEmpty(r.Name, r.CaseName),
		"start":    r.StartMs,
		"stop":     r.StopMs,
		"duration": r.DurationMs,
		"status":   r.Status,
		"fullName": firstNonEmpty(r.FullName, r.CaseFullName),
		// historyId is OURS (the adapter's raw value, the key the 3.16.0
		// viewer read): the 3.34.1 release writes the identity below
		// instead and its viewer reads no historyId (zero references) —
		// conformanceDeviations["history-id"].
		"historyId":           firstNonEmpty(r.HistoryID, r.CaseID),
		"testCaseHash":        identity.testCaseHash,
		"parametersHash":      identity.parametersHash,
		"environmentHash":     nil,
		"retryHash":           identity.retryHash,
		"retriesStatusChange": hasRetriesStatusChange(r.Status, attemptStatuses),
		"flaky":               r.Flaky,
		"muted":               false,
		"known":               false,
		"isRetry":             !r.IsLatest,
		"labels":              labels,
		"groupedLabels":       grouped,
		"parameters":          parseParams(r.Parameters),
		"links":               parseLinks(r.Links),
		"steps":               bodySteps,
		"error":               errorOf(r),
		"testCase":            testCaseOf(r),
		"environment":         "default",
		"setup":               setup,
		"teardown":            teardown,
		"history":             history,
		"retries":             retries,
		"breadcrumbs":         breadcrumbs,
		"retry":               !r.IsLatest,
		"titlePath":           []string{},
		"retriesCount":        s.retries[r.CaseID],
		"attachments":         attachments,
		"order":               r.Seq,
		"categories":          []any{},
		// testorama block (add-metric-history slice 2): NOT viewer data —
		// the vendored build ignores unknown keys. Carries what the UI pane
		// and the tier-2 shell augmentation need to offer metric series for
		// THIS result (project + case for deep links; metric refs from the
		// metrics table, surviving attachment pruning).
		"testorama": map[string]any{
			"project": s.Meta.ProjectID,
			"caseId":  r.CaseID,
			"metrics": metricRefs(s.MetricRefs[r.ID]),
		},
	}
	return marshal(detail)
}

// metricRefs returns the result's metric refs as a JSON-safe non-nil
// slice (absent metrics marshal as [], never null — client code treats
// the field as always-present).
func metricRefs(refs []MetricRef) []MetricRef {
	if refs == nil {
		return []MetricRef{}
	}
	return refs
}

func errorOf(r *ResultRow) map[string]any {
	// CLI parity (conformance corpus): the official build surfaces
	// statusDetails as the error block for EVERY status that carries them
	// — a skip's reason ("Skipped: flaky infra") renders like a failure
	// message. Message-less results keep the empty object.
	if r.Message == "" && r.Trace == "" {
		return map[string]any{}
	}
	return map[string]any{"message": r.Message, "trace": r.Trace}
}

// attachmentLinks maps a result's attachment rows to the viewer's link
// shape (id = blob hash; the shell fetches data/attachments/<hash>).
// Conformance (pinned against the official allure@3 CLI build by
// TestConformanceAgainstReferenceReport): the item is {type:attachment,
// link: {…}} with `used` and `missed` INSIDE the link object (the CLI's
// AttachmentLink shape) — a previous flat shape crashed the vendored
// viewer's test-detail view ("Cannot read properties of undefined
// (reading 'contentType')" — every consumer reads item.link.contentType).
// Pruned blobs carry missed: true — explicit placeholders, never
// fabricated bytes.
//
// A FIXTURE'S ATTACHMENTS STAY UNDER THE FIXTURE (openspec
// add-allure2-container-ingest, design §7): this function feeds the
// document's top-level `attachments[]` (the body's aggregated links) and
// the Test body's inline fold, and both leave out every attachment a
// paired fixture of the result carries (openspec fix-attachments-swapped,
// design R3): every row the fixture's own refs resolve to through
// stepAttachmentRow (the address its node shows them by, by name AND
// hash: the result's own attachment of another name with the same bytes
// stays listed), and every row that keeps no source under a fixture's
// name (a run from before, or a replaced file's earlier row: the base's
// rule, by name). A note of the test's own under a fixture's name, of
// other contents, is listed again. The fixture's node carries its own as
// its child, and the composed detail's Attachments tab lists it through
// its own walk of the stage groups (origin setup/teardown).
func (s *Snapshot) attachmentLinks(r *ResultRow) []map[string]any {
	out := []map[string]any{}
	carried := map[attKey]bool{}
	fixtureNames := map[string]bool{}
	for _, ref := range s.fixtureAttachmentRefs(r) {
		fixtureNames[ref.name] = true
		if a := stepAttachmentRow(r, ref); a != nil {
			carried[attKey{result: a.ResultID, name: a.Name, hash: a.Hash}] = true
		}
	}
	for i := range r.Attachments {
		a := &r.Attachments[i]
		if carried[attKey{result: a.ResultID, name: a.Name, hash: a.Hash}] || (len(a.Sources) == 0 && fixtureNames[a.Name]) {
			continue
		}
		out = append(out, map[string]any{"type": "attachment", "link": attachmentLinkOf(a)})
	}
	return out
}

// attachmentLinkOf is one attachment row in the viewer's link shape (the
// CLI's AttachmentLink: `used` and `missed` inside the link object).
func attachmentLinkOf(a *AttachmentRow) map[string]any {
	return map[string]any{
		"used":             true,
		"missed":           a.Missing,
		"id":               a.Hash,
		"originalFileName": a.Name,
		"ext":              path.Ext(a.Name),
		"contentType":      a.Mime,
		"contentLength":    a.Size,
		"name":             a.Name,
	}
}

// attRef is an attachment ref as a stored step or a fixture entry
// declares it (openspec fix-attachments-swapped, design R2): the name
// every surface shows, and the source file it was uploaded under, as the
// adapter wrote it. The attachments table keeps (result, name, hash), so
// the name alone cannot say which same-named row is the ref's; the
// attachment_sources rows folded into AttachmentRow.Sources can.
type attRef struct {
	name   string
	source string
}

// refOf reads one raw attachment ref.
func refOf(m map[string]any) attRef {
	name, _ := m["name"].(string)
	source, _ := m["source"].(string)
	return attRef{name: name, source: source}
}

// fixtureAttachmentRefs answers the attachment refs a paired fixture of
// the result declares: every ref of every befores/afters entry's tree
// (the entry's own array, then its nested steps), in document order.
func (s *Snapshot) fixtureAttachmentRefs(r *ResultRow) []attRef {
	paired := s.containers[r.SourceUUID]
	if len(paired) == 0 {
		return nil
	}
	var refs []attRef
	var walk func(steps []any)
	walk = func(steps []any) {
		for _, raw := range steps {
			m, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if atts, ok := m["attachments"].([]any); ok {
				for _, ar := range atts {
					if am, ok := ar.(map[string]any); ok {
						if ref := refOf(am); ref.name != "" {
							refs = append(refs, ref)
						}
					}
				}
			}
			if sub, ok := m["steps"].([]any); ok {
				walk(sub)
			}
		}
	}
	for _, c := range paired {
		for _, group := range [][]map[string]any{c.Befores, c.Afters} {
			for _, e := range group {
				walk([]any{e})
			}
		}
	}
	return refs
}

// buildSharedStageIndex (fix-report-steps) counts staged fixture
// windows across a run's results: (group|name|start|stop) → the
// census of DISTINCT results listing that exact window plus the
// window's OWNER (sharedStageInfo). A window in ≥2 results is a
// session/class fixture's re-listed ONE-TIME window (verified against
// real allure-pytest output: the adapter writes the fixture's window
// once, verbatim, for every child test; a function-scoped fixture's
// window differs per result). Classic allure2 arrays contribute
// nothing — the staged OBJECT shape is the only carrier with stages.
//
// fix round (the review's perf concern): the decode is the TYPED
// window-only carrier (stagedCarrier), never map[string]any —
// encoding/json tokenizes past the nested steps/attachments/
// parameters bodies without allocating them. Build runs this over
// EVERY result of the run on the cold path;
// BenchmarkBuildSharedStageIndex4000 pins the difference (the full-map
// decode: ~175ms and ~93.5MB/1.34M allocs per 4000-result pass).
//
// The containers' entries count exactly as carrier stages do (openspec
// add-allure2-container-ingest, design §9): a session fixture a
// container re-lists for several tests of the run reaches the census
// through containers[child], so the standing two-witness rule fades it.
// The entries arrive decoded (containerFixtures); the typed window
// decode below is the carrier's own path.
func buildSharedStageIndex(results []ResultRow, containers map[string][]*containerFixtures) map[string]*sharedStageInfo {
	idx := map[string]*sharedStageInfo{}
	for i := range results {
		r := &results[i]
		// ONE voice per result per window: a result re-listing the same
		// window twice (nested carriers do, or a carrier and a container
		// both carrying it) is still one witness — the shared test counts
		// DISTINCT results, not occurrences.
		seen := map[string]bool{}
		if raw := r.StepsJSON(); raw != "" {
			var staged stagedCarrier
			if json.Unmarshal([]byte(raw), &staged) == nil {
				for k := range staged.BeforeStages {
					countStageWindow(idx, r, "before", &staged.BeforeStages[k], seen)
				}
				for k := range staged.AfterStages {
					countStageWindow(idx, r, "after", &staged.AfterStages[k], seen)
				}
			}
		}
		// The paired containers' entries: the same windows, the same voice.
		if paired := containers[r.SourceUUID]; len(paired) > 0 {
			for _, c := range paired {
				for _, g := range []struct {
					group   string
					entries []map[string]any
				}{{"before", c.Befores}, {"after", c.Afters}} {
					for k := range g.entries {
						w := stageWindowOf(g.entries[k])
						countStageWindow(idx, r, g.group, w, seen)
					}
				}
			}
		}
	}
	return idx
}

// stageWindowOf reads one decoded stage entry as the index's typed
// carrier (window()'s own precedence: the nested time object wins over
// the bare top-level fields).
func stageWindowOf(entry map[string]any) *stageWindowJSON {
	var w stageWindowJSON
	if b, err := json.Marshal(entry); err == nil {
		_ = json.Unmarshal(b, &w)
	}
	return &w
}

// stagedCarrier is the TYPED decode of a staged steps payload for the
// index: the stage IDENTITY + TIMING only. The render path still
// decodes the full generic tree per result (stagedBody); this carrier
// never materializes the nested step bodies — that is the perf fix.
type stagedCarrier struct {
	BeforeStages []stageWindowJSON `json:"beforeStages"`
	AfterStages  []stageWindowJSON `json:"afterStages"`
}

// stageWindowJSON is one stage's identity+timing, covering both
// adapter shapes: allure-pytest writes bare top-level start/stop on
// fixture stages; the java line writes the nested time object. The
// window() precedence mirrors stepTimes — nested wins, top-level
// fills only what it didn't set (fix round: stages timed via
// time:{start,stop} rendered durations but never entered the index,
// so they never faded).
type stageWindowJSON struct {
	Name  string `json:"name"`
	Start *int64 `json:"start"`
	Stop  *int64 `json:"stop"`
	Time  *struct {
		Start *int64 `json:"start"`
		Stop  *int64 `json:"stop"`
	} `json:"time"`
}

// window resolves the stage's timing window (both timestamps present
// or no claim — an untimed stage can never be marked shared).
func (st *stageWindowJSON) window() (start, stop int64, ok bool) {
	s, e := st.Start, st.Stop
	if st.Time != nil {
		if st.Time.Start != nil {
			s = st.Time.Start
		}
		if st.Time.Stop != nil {
			e = st.Time.Stop
		}
	}
	if s == nil || e == nil {
		return 0, 0, false
	}
	return *s, *e, true
}

// sharedStageInfo is one staged window's run-wide census.
type sharedStageInfo struct {
	// results = DISTINCT results listing the window verbatim (the
	// ≥2-witness test reads this; per-occurrence counting over-marked
	// a single result that re-listed its own window twice).
	results int
	// ownerID = the ONE result that RAN the fixture (the fix round's
	// owner-fade bug: only `stop < r.StartMs` was tested, so the FIRST
	// result — whose setup ends just before its own start, the real
	// data's fleet_session [702,703] vs result-start 705 — faded
	// too). For before windows the owner is the earliest-starting
	// witness (the run's first test); for after windows the
	// latest-stopping one (the last test). The fade applies to every
	// result EXCEPT the owner — the generator's own documented rule.
	ownerID string
	// ownerMs = the election key (start for befores, stop for
	// afters); 0 = no timed witness has stepped forward yet.
	ownerMs int64
}

// countStageWindow adds one result's voice for a window (deduped via
// seen) and elects the window's owner.
func countStageWindow(idx map[string]*sharedStageInfo, r *ResultRow, group string, st *stageWindowJSON, seen map[string]bool) {
	start, stop, ok := st.window()
	if !ok {
		return
	}
	key := stageWindowKey(group, st.Name, start, stop)
	if seen[key] {
		return // the same window twice inside ONE result = one witness
	}
	seen[key] = true
	info := idx[key]
	if info == nil {
		info = &sharedStageInfo{}
		idx[key] = info
	}
	info.results++
	// Owner election: earliest start (before) / latest stop (after)
	// among TIMED witnesses — an untimed result cannot own a window.
	ms := r.StartMs
	if group == "after" {
		ms = r.StopMs
	}
	if ms <= 0 {
		return
	}
	if info.ownerID == "" || (group == "before" && ms < info.ownerMs) || (group == "after" && ms > info.ownerMs) {
		info.ownerID = r.ID
		info.ownerMs = ms
	}
}

// stageWindowKey is the shared-fixture identity: same group, same
// name, the SAME one-time window. ms-resolution collisions between
// two distinct function fixtures are possible in principle (both at
// [X,X]) — the window-outside guard in convStageList keeps those from
// fading when they ran inside the result's own window.
func stageWindowKey(group, name string, start, stop int64) string {
	return group + "|" + name + "|" + strconv.FormatInt(start, 10) + "|" + strconv.FormatInt(stop, 10)
}

// stagedBody is the per-result test body split into its three stage
// groups (add-ui-refactor D0.4: the testorama style — and the vendored
// viewer's own Set up / Tear down sections — render all three): the RAW
// groups, before conversion, so the containers' entries merge into them
// under design §6's order rule.
//
// CARRIER CONVENTION (documented in docs/guides/testruns/): the
// stored raw steps JSON is either the classic allure2 result-file ARRAY
// (test-stage steps only — every existing upload) or the staged OBJECT
// {"testStage": […], "beforeStages": […], "afterStages": […]} where the
// stage entries carry the StageResult shape the Allure report entity
// uses (name/status/steps/attachments/parameters). The model layer has
// no before/after-stage concept, so producers that want stages (the
// demo suite's container-merge, any uploader adopting the convention)
// ride them through the raw steps column verbatim; classic arrays parse
// exactly as before — byte-identical snapshots for existing data.
func stagedBody(raw string) (test, before, after []map[string]any, isClassic bool) {
	var arr []map[string]any
	if raw != "" && json.Unmarshal([]byte(raw), &arr) == nil {
		return arr, nil, nil, true
	}
	var staged struct {
		TestStage    []map[string]any `json:"testStage"`
		BeforeStages []map[string]any `json:"beforeStages"`
		AfterStages  []map[string]any `json:"afterStages"`
	}
	if raw == "" || json.Unmarshal([]byte(raw), &staged) != nil {
		return []map[string]any{}, nil, nil, false
	}
	if staged.TestStage == nil {
		staged.TestStage = []map[string]any{}
	}
	return staged.TestStage, staged.BeforeStages, staged.AfterStages, false
}

// mergeStageGroup is THE ORDER RULE (openspec add-allure2-container-ingest,
// design §6): a stage group lists the result file's own carrier stages and
// every paired container's entries of that group together, ordered by
// start; ties and untimed entries keep document order — the file's own
// first, then the containers in registry (landing) order, then each
// container's entries as written. The oracle fixes it: its afters invert
// under file order. The clock places the TIMED entries among themselves
// (a stable sort over the timed subsequence: equal starts keep document
// order); an UNTIMED entry has no start to place and keeps its own document
// position while the timed ones sort around it — [700, untimed, 500] reads
// [500, untimed, 700], never the document's out-of-clock pair.
func mergeStageGroup(own []map[string]any, paired []*containerFixtures, group string) []map[string]any {
	out := make([]map[string]any, 0, len(own))
	out = append(out, own...)
	for _, c := range paired {
		entries := c.Befores
		if group == "after" {
			entries = c.Afters
		}
		out = append(out, entries...)
	}
	if len(out) < 2 {
		return out
	}
	timed := make([]int, 0, len(out))
	for i := range out {
		if _, ok := stageStart(out[i]); ok {
			timed = append(timed, i)
		}
	}
	sorted := make([]map[string]any, len(timed))
	for k, i := range timed {
		sorted[k] = out[i]
	}
	sort.SliceStable(sorted, func(i, j int) bool {
		a, _ := stageStart(sorted[i])
		b, _ := stageStart(sorted[j])
		return a < b
	})
	for k, i := range timed {
		out[i] = sorted[k]
	}
	return out
}

// stageStart reads a stage entry's start with stepTimes' precedence (the
// nested time object first, the top-level field filling what it didn't).
func stageStart(entry map[string]any) (int64, bool) {
	if t, ok := entry["time"].(map[string]any); ok {
		if v, ok := numAny(t["start"]); ok {
			return v, true
		}
	}
	return numAny(entry["start"])
}

// convStageList converts before/after stages into the viewer's step
// shape: one node per stage (its name carries the fixture identity),
// children = the stage's own steps recursion + attachment children —
// the exact node shape convStepList emits, so both report styles and
// StepRows render stages with the same machinery. The entries are the
// carrier's stage shape and the containers' fixture entries alike (the
// same wire shape: a TestBeforeResult/TestAfterResult IS an ExecutableItem).
//
// THE FIXTURE NODE (openspec add-allure2-container-ingest, design §9):
// name, status (an absent or unrecognized status renders `unknown`, the
// CLI's answer for the corpus's status-less afters — the document-level
// normalization the vendored viewer's fixture mapper and the composed
// detail's rows read alike), its steps, its attachments as children of
// the step that carries them, its own timing through stepTimes (a
// stop-less fixture carries no duration), its `statusDetails` (message,
// trace) when the entry carries them on the key the step node already
// types, and the same message and trace as `error` {message, trace}
// beside them — the key the vendored viewer's fixture mapper reads (the
// oracle's own node shape), so a failed fixture shows its message in the
// report as the oracle's does. Nothing is derived from a fixture onto
// the result: the test's status, timing and body are its file's own.
//
// fix-report-steps: a stage whose window is listed VERBATIM by ≥2
// DISTINCT results of the run (the shared-fixture signature — see
// buildSharedStageIndex), is not the window's OWNER, AND lies entirely
// OUTSIDE this result's own window is marked `shared: true`: the UI
// fades it (session/class fixtures re-listed per test were not re-run
// in THIS test). The window-outside guard alone proved insufficient
// against real allure-pytest output — function-scoped fixtures run
// ADJACENT to the result window (setup ends ms before the result's
// start, teardown starts ms after its stop) and would over-fade; the
// cross-result window identity is the honest discriminator. Untimed
// stages are never marked.
func convStageList(s *Snapshot, r *ResultRow, stages []map[string]any, group string) []map[string]any {
	out := []map[string]any{}
	for i, stage := range stages {
		name, _ := stage["name"].(string)
		if name == "" {
			name = group
		}
		status, _ := stage["status"].(string)
		if !model.ValidStatus(status) {
			status = "unknown" // absent or unrecognized: the CLI's answer for the corpus's status-less afters
		}
		stepID := hashID("s", group+"|"+strconv.Itoa(i)+"|"+name)
		children := []map[string]any{}
		if sub, ok := stage["steps"].([]any); ok {
			for _, raw := range sub {
				if m, ok := raw.(map[string]any); ok {
					children = append(children, m)
				}
			}
		}
		conv := convStepList(s, r, children, stepID)
		if atts, ok := stage["attachments"].([]any); ok {
			for _, raw := range atts {
				m, ok := raw.(map[string]any)
				if !ok {
					continue
				}
				if link := stepAttachmentLink(r, refOf(m)); link != nil {
					conv = append(conv, map[string]any{"link": link, "type": "attachment"})
				}
			}
		}
		node := map[string]any{
			"stepId": stepID, "name": name, "status": status,
			"steps": conv, "parameters": []paramView{}, "type": "step",
			"hasSimilarErrorInSubSteps": false,
		}
		stepTimes(stage, node)
		if sd, ok := stage["statusDetails"].(map[string]any); ok && len(sd) > 0 {
			message, _ := sd["message"].(string)
			trace, _ := sd["trace"].(string)
			if message != "" || trace != "" {
				details := map[string]any{}
				if message != "" {
					details["message"] = message
				}
				if trace != "" {
					details["trace"] = trace
				}
				node["statusDetails"] = details
				node["error"] = map[string]any(details)
			}
		}
		if isSharedStageWindow(s, r, group, name, stage) {
			node["shared"] = true
		}
		out = append(out, node)
	}
	return out
}

// isSharedStageWindow decides the shared-fixture mark: the window is
// re-listed by ≥2 DISTINCT results of the run, THIS result is not the
// window's OWNER (the one result that ran it — earliest start for
// befores, latest stop for afters; the fix round's owner-fade bug:
// the owner's own setup ends just before its start and must not
// fade), AND the window lies entirely outside THIS result's own
// window (before: ends before the result's start; after: starts
// after its stop — the symmetric teardown case).
//
// Timing resolution mirrors stepTimes: the nested time object first,
// the top-level fields filling what it didn't set (fix round: stages
// timed via time:{start,stop} render durations and must fade by the
// same window as the bare top-level shape).
func isSharedStageWindow(s *Snapshot, r *ResultRow, group, name string, stage map[string]any) bool {
	start, okStart := numAny(stage["start"])
	stop, okStop := numAny(stage["stop"])
	if t, ok := stage["time"].(map[string]any); ok {
		if v, ok := numAny(t["start"]); ok {
			start, okStart = v, true
		}
		if v, ok := numAny(t["stop"]); ok {
			stop, okStop = v, true
		}
	}
	if !okStart || !okStop {
		return false // untimed — no window, no claim
	}
	info := s.sharedStageIdx[stageWindowKey(group, name, start, stop)]
	if info == nil || info.results < 2 {
		return false
	}
	if info.ownerID == r.ID {
		return false // the owner RAN this fixture in its own test
	}
	if group == "before" {
		return r.StartMs > 0 && stop < r.StartMs
	}
	return r.StopMs > 0 && start > r.StopMs
}

// bodyStages splits the raw stored steps JSON into the three stage
// groups — and merges the paired containers' fixtures into Set up and
// Tear down (openspec add-allure2-container-ingest, design §6, §9): a
// classic array keeps the pre-stage contract (test steps only), with the
// containers' fixtures alone in the two groups; the staged object's own
// stages and the fixtures merge under mergeStageGroup's order rule. A
// result without paired containers renders byte as before.
func bodyStages(s *Snapshot, r *ResultRow, raw string) (steps, setup, teardown []map[string]any) {
	test, before, after, _ := stagedBody(raw)
	paired := s.containers[r.SourceUUID]
	return convStepList(s, r, test, ""),
		convStageList(s, r, mergeStageGroup(before, paired, "before"), "before"),
		convStageList(s, r, mergeStageGroup(after, paired, "after"), "after")
}

// convStepList converts one allure2 step list into the viewer's step
// shape: recursion over sub-steps, attachment links folded in as
// children, per-step parameters — the same layout the CLI build emits.
// Shared by the classic test-steps array and the staged carrier's three
// groups (identical node shape everywhere).
func convStepList(s *Snapshot, r *ResultRow, in []map[string]any, prefix string) []map[string]any {
	out := []map[string]any{}
	for i, st := range in {
		name, _ := st["name"].(string)
		status, _ := st["status"].(string)
		stepID := hashID("s", prefix+"|"+strconv.Itoa(i)+"|"+name)
		children := []map[string]any{}
		if sub, ok := st["steps"].([]any); ok {
			for _, raw := range sub {
				if m, ok := raw.(map[string]any); ok {
					children = append(children, m)
				}
			}
		}
		conv2 := convStepList(s, r, children, stepID)
		if atts, ok := st["attachments"].([]any); ok {
			for _, raw := range atts {
				m, ok := raw.(map[string]any)
				if !ok {
					continue
				}
				if link := stepAttachmentLink(r, refOf(m)); link != nil {
					conv2 = append(conv2, map[string]any{"link": link, "type": "attachment"})
				}
			}
		}
		params := []paramView{}
		if p, ok := st["parameters"].([]any); ok {
			for _, raw := range p {
				if m, ok := raw.(map[string]any); ok {
					n, _ := m["name"].(string)
					params = append(params, paramView{Name: n, Value: m["value"]})
				}
			}
		}
		node := map[string]any{
			"stepId": stepID, "name": name, "status": status,
			"steps": conv2, "parameters": params, "type": "step",
			"hasSimilarErrorInSubSteps": false,
		}
		stepTimes(st, node)
		out = append(out, node)
	}
	return out
}

// stepTimes carries a raw allure2 step's timing onto the converted node
// (user-reported fix: synthesis dropped step timings, so no viewer ever
// saw step durations even though adapters write them). The allure2
// carrier is the nested `time` object {start, stop, duration}; some
// adapters also write the three fields at the top level. Emission covers
// both consumers' shapes:
//   - `start`/`stop` top-level — the composed detail's stageDuration()
//     sums exactly these (the web lane's "server pickup" contract);
//   - `duration` top-level — the vendored viewer's TrStepInfo formats it
//     per step;
//   - `time` verbatim — the raw object kept byte-for-byte for any
//     consumer keying on it (the CLI build spreads raw steps verbatim,
//     `...tsr`, so its steps keep whatever the adapter wrote).
//
// Only fields actually present are set: a timing-less step adds nothing
// (the viewers' honest "unknown" rendering stays).
func stepTimes(raw map[string]any, node map[string]any) {
	if t, ok := raw["time"].(map[string]any); ok {
		node["time"] = t
		for k := range t {
			node[k] = t[k]
		}
	}
	// Top-level fields fill only what the nested object did not set (an
	// adapter writing both shapes is self-consistent either way).
	for _, k := range []string{"start", "stop", "duration"} {
		if v, ok := raw[k]; ok {
			if _, done := node[k]; !done {
				node[k] = v
			}
		}
	}
	// Derived duration, CLI parity: adapters that write bare start/stop
	// (allure-pytest) get duration = stop-start, clamped at 0 — the
	// official build emits the computed zero too.
	if _, has := node["duration"]; !has {
		start, sok := numAny(node["start"])
		stop, opok := numAny(node["stop"])
		if sok && opok {
			d := stop - start
			if d < 0 {
				d = 0
			}
			node["duration"] = d
		}
	}
}

// numAny reads a JSON number as int64 regardless of float decoding.
func numAny(v any) (int64, bool) {
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case int64:
		return n, true
	case int:
		return int64(n), true
	}
	return 0, false
}

// stepAttachmentLink resolves one attachment ref of the result's stored
// steps or fixtures to its row's link (openspec fix-attachments-swapped,
// design R2); nil when no row is the ref's, and the step carries no link.
func stepAttachmentLink(r *ResultRow, ref attRef) map[string]any {
	if a := stepAttachmentRow(r, ref); a != nil {
		return attachmentLinkOf(a)
	}
	return nil
}

// stepAttachmentRow resolves one attachment ref to its row. The rows of
// the ref's name (or of its hash, where a format names the hash) are the
// candidates. In this order: the candidate that keeps the ref's source as
// written; the one that keeps its base name (the ingest pairs a
// same-batch file by its base name); the first candidate that keeps no
// source at all (a row linked before the table: a run from before, the
// base's answer); for a ref that carries no source, the first candidate.
// A candidate that keeps only OTHER sources is no answer by itself: with
// the first step's file landed and the second's not, the second step's
// one candidate keeps another source, and the step carries no link, as a
// ref with no row at all does.
//
// A named limit (design R2): a replaced file's earlier row keeps no
// source, so the third step can answer it for a same-named ref whose own
// file has not arrived. Limiting that step to results that keep no
// source would take the link from a run half linked before the upgrade.
func stepAttachmentRow(r *ResultRow, ref attRef) *AttachmentRow {
	var first, byBase, noSource *AttachmentRow
	base := ""
	if ref.source != "" && path.Base(ref.source) != ref.source {
		base = path.Base(ref.source)
	}
	for i := range r.Attachments {
		a := &r.Attachments[i]
		if a.Name != ref.name && a.Hash != ref.name {
			continue
		}
		if first == nil {
			first = a
		}
		if ref.source != "" && a.keepsSource(ref.source) {
			return a
		}
		if byBase == nil && base != "" && a.keepsSource(base) {
			byBase = a
		}
		if noSource == nil && len(a.Sources) == 0 {
			noSource = a
		}
	}
	if byBase != nil {
		return byBase
	}
	if noSource != nil {
		return noSource
	}
	if ref.source == "" {
		return first
	}
	return nil
}

// keepsSource reports whether one of the refs that landed this row came
// under the given source file.
func (a *AttachmentRow) keepsSource(source string) bool {
	for _, s := range a.Sources {
		if s == source {
			return true
		}
	}
	return false
}

// envGroup maps a case to its latest result per environment (we run one
// environment, "default").
// envGroup serves the viewer's per-case environment grouping file. The
// uid the viewer carries is the CASE identity, but the tree leaf's `id`
// field is the history id when the upload carried one (historyId first by
// synthesis rule) — both must resolve to the same case (the review's
// uid-mapping gap: data/test-env-groups/{historyId}.json 404ed while the
// case file existed; any uid the tree names must address the case).
// envGroup answers data/test-env-groups/<id>.json. The 3.16.0 viewer asked
// for `testCase.id`; the 3.34.1 viewer asks for the result's
// `testCaseHash.parametersHash` (the retry hash — core-api's identity of a
// case under one parameter set) and asks for nothing when the result
// carries no testCaseHash, which is why the result detail carries the
// release's identity keys (resultIdentity). The first segment is our case
// id (the ids deviation); the parameters segment is accepted and dropped.
func (s *Snapshot) envGroup(id string) (json.RawMessage, error) {
	caseID := id
	if i := strings.IndexByte(id, '.'); i >= 0 {
		caseID = id[:i]
	}
	var latest *ResultRow
	for i := range s.Latest {
		r := &s.Latest[i]
		if (r.CaseID == caseID || firstNonEmpty(r.HistoryID, r.CaseID) == caseID || firstNonEmpty(r.HistoryID, r.CaseID) == id) &&
			(latest == nil || r.StartMs > latest.StartMs) {
			latest = r
		}
	}
	if latest == nil {
		return nil, ErrUnavailable
	}
	return marshal(map[string]any{
		"id":               caseID,
		"fullName":         firstNonEmpty(latest.FullName, latest.CaseFullName),
		"name":             firstNonEmpty(latest.Name, latest.CaseName),
		"status":           latest.Status,
		"testResultsByEnv": map[string]string{"default": latest.ID},
	})
}

// ErrAttachmentNotFound is the live read's own typed verdict: the testrun
// carries no attachment of that hash (no row, or a synthesizer built
// without a store). The store's own errors are never folded into it: the
// live read answers them whole (AttachmentLive), and the route tells the
// kinds apart by the typed errors, never by a message (openspec
// fix-attachment-read-failure-distinction).
var ErrAttachmentNotFound = fmt.Errorf("reports: no attachment of this hash in the testrun")

// Attachment streams one attachment's bytes from storage (decompress-on-get
// is the storage layer's contract). id is the blob hash the detail files
// reference; the matched row (file name + user-declared mime) rides along
// so the HTTP layer can apply the strict inline allowlist without trusting
// the declared type.
//
// LIVE-STATE CONTRACT (add-ui-complete fix): the lookup reads the CURRENT
// attachments row + storage, deliberately NOT the memoized snapshot —
// blobs may link to an already-counted result in a later batch (out-of-
// order tolerance, spec 02/05) without moving the testRun counters, and a
// memoized snapshot can carry stale Missing flags. The URL either streams
// real bytes or answers by the CAUSE of the failure.
//
// THE ERRORS ARE TYPED, never folded (openspec
// fix-attachment-read-failure-distinction): a testrun that carries no
// attachment of the hash answers ErrAttachmentNotFound; a store error is
// answered WHOLE, wrapped with %w, so the route reads the store's own
// verdict through it — errors.Is sees storage.ErrNotFound,
// storage.ErrCorrupt, storage.ErrPackVersion and the caller's context
// error, errors.As sees the *storage.SlowError (the busy and slow kinds:
// storage.IsVerdict). The route's table: the placeholder 404 for
// ErrAttachmentNotFound, storage.ErrNotFound and storage.ErrCorrupt (the
// reader's flags untouched); a request whose context ended writes nothing;
// everything else goes to the one error writer (the storage's slow verdict
// is its 503 storage-slow with Retry-After, any other error its opaque
// 500). A synthesizer built without a store (the tests') answers the
// not-found verdict.
func (s *Synthesizer) AttachmentLive(ctx context.Context, testRun, hash string) (rc io.ReadCloser, row *AttachmentRow, err error) {
	if s.blobs == nil {
		return nil, nil, fmt.Errorf("%w: hash %s, testRun %s (no store)", ErrAttachmentNotFound, hash, testRun)
	}
	a, found := (&store{db: s.db}).attachmentByHash(ctx, testRun, hash)
	if !found {
		return nil, nil, fmt.Errorf("%w: hash %s, testRun %s", ErrAttachmentNotFound, hash, testRun)
	}
	r, err := s.blobs.Get(ctx, a.Ref)
	if err != nil {
		// The store's own error whole: a pruned object (ErrNotFound), a
		// frame the decoder rejected (ErrCorrupt), a storage that did not
		// answer (its SlowError), a caller that left (its context error).
		return nil, nil, fmt.Errorf("reports: attachment %s of testRun %s: %w", hash, testRun, err)
	}
	return r, &a, nil
}
