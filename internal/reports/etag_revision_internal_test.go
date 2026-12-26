package reports

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

// P6 (openspec fix-awesome-summary-donut-and-fail-icon, design R4): the ETag
// of the synthesized files moves with the synthesizer, and a change that moves
// their bytes cannot ship without raising synthesizerRevision.

// revisionDigests records, per synthesizer revision, the digest of the files
// synthesized for revisionSnapshot. A digest that moves is a file whose bytes
// changed for unchanged inputs: raise synthesizerRevision and add its line;
// never rewrite a line that shipped.
var revisionDigests = map[int]string{
	1: "f47a025054aaf3dc16dd",
}

// etagBeforeRevisions is the ETag written for revisionSnapshot's inputs by the
// synthesizer that hashed no revision: a browser may still hold it beside the
// broken pie_chart.json.
const etagBeforeRevisions = "099bd124eceaf0ecbf8b"

// revisionSnapshot is one fixed testrun: every status, a retry, steps,
// labels, parameters, links, a present and a pruned attachment, a metric ref,
// a prior run in the trend and in one case's history.
func revisionSnapshot() *Snapshot {
	var rows []ResultRow
	for i, status := range []string{"failed", "failed", "broken", "passed", "passed", "passed", "passed", "passed", "skipped", "unknown"} {
		n := string(rune('a' + i))
		rows = append(rows, ResultRow{
			ID: "res-" + n, CaseID: "case-" + n, Seq: int64(i + 1), Status: status,
			Name: "test " + n, FullName: "pkg.mod.test_" + n, Stage: "finished",
			StartMs: int64(1000 + i), StopMs: int64(2000 + i), DurationMs: 1000,
			IsLatest: true, HistoryID: "hist-" + n, CreatedAt: 1000,
			CaseName: "test " + n, CaseFullName: "pkg.mod.test_" + n, CaseStableKey: "key-" + n,
			Labels: []Label{
				{Name: "suite", Value: "S"}, {Name: "severity", Value: "critical"}, {Name: "tag", Value: "t"},
				{Name: "host", Value: "h"}, {Name: "thread", Value: "w"},
			},
		})
	}
	rows[0].Message, rows[0].Trace = "assert 1 == 2", "Traceback"
	rows[0].Parameters = `[{"name":"x","value":"1"}]`
	rows[0].Links = `[{"name":"bug","url":"https://example.invalid/1","type":"issue"}]`
	rows[0].StepsRaw = []byte(`[{"name":"step one","status":"failed","start":1000,"stop":1500}]`)
	rows[0].Flaky = true
	rows[0].Attachments = []AttachmentRow{
		{ResultID: "res-a", Name: "log.txt", Mime: "text/plain", Size: 3, Hash: "aaaa", Ref: "blobs/aaaa"},
		{ResultID: "res-a", Name: "shot.png", Mime: "image/png", Size: 9, Hash: "bbbb", Ref: "blobs/bbbb", Missing: true},
	}
	retry := rows[0]
	retry.ID, retry.Seq, retry.IsLatest, retry.Status = "res-a0", 0, false, "broken"
	retry.Attachments = nil

	s := &Snapshot{
		Meta: &TestRunMeta{
			ID: "RUN", ProjectID: "PRJ", Title: "fixed", Lifecycle: "finished", Verdict: "failed",
			CreatedAt: 1000, StartedAt: 1000, EndedAt: 3000, FinishedAt: 3000, ResultSeq: 11,
			Total: 10, Passed: 5, Failed: 2, Broken: 1, Skipped: 1, Unknown: 1, Flaky: 1,
			Props: map[string]string{"build.name": "b", "build.order": "7", "build.url": "https://example.invalid/b"},
		},
		Results:    append([]ResultRow{retry}, rows...),
		Latest:     rows,
		Policy:     PolicyBranch,
		Trend:      []TrendPoint{{TestRunID: "OLD", Title: "old", Branch: "main", CreatedAt: 500, StartedAt: 500, EndedAt: 600, Total: 10, Passed: 10}},
		CaseHist:   map[string][]CaseHistoryItem{"case-a": {{CaseID: "case-a", ResultID: "res-old", TestRunID: "OLD", Status: "passed", DurationMs: 5, StartMs: 500, StopMs: 505, CreatedAt: 500, RunCreatedAt: 500}}},
		MetricRefs: map[string][]MetricRef{"res-a": {{ResultID: "res-a", Name: "p95", Unit: "ms", Type: "scalar"}}},
		byID:       map[string]*ResultRow{},
		retries:    map[string]int{"case-a": 1},
	}
	for i := range s.Results {
		s.byID[s.Results[i].ID] = &s.Results[i]
	}
	return s
}

// synthesizedDigest hashes every synthesized file of the snapshot, path and
// bytes: the report-wide set the offline export writes, then each result's and
// each case's own documents.
func synthesizedDigest(t *testing.T, s *Snapshot) string {
	t.Helper()
	paths := []string{
		"summary.json", "test-results.json",
		"widgets/globals.json", "widgets/statistic.json", "widgets/environments.json",
		"widgets/allure_environment.json", "widgets/tree-filters.json", "widgets/quality-gate.json",
		"widgets/categories.json", "widgets/nav.json", "widgets/charts.json", "widgets/variables.json",
		"widgets/timeline.json", "widgets/pie_chart.json", "widgets/resolution-categories.json",
		"widgets/metrics.json", "widgets/search-index.json", "widgets/tree.json",
		"widgets/default/tree.json", "widgets/default/statistic.json", "widgets/default/search-index.json",
		"widgets/default/nav.json", "widgets/default/categories.json", "widgets/default/variables.json",
		"widgets/default/pie_chart.json", "widgets/default/resolution-categories.json",
		"data/history-trend.json",
	}
	for i := range s.Results {
		paths = append(paths, "data/test-results/"+s.Results[i].ID+".json",
			"data/test-env-groups/"+s.Results[i].CaseID+".json")
	}
	h := sha256.New()
	for _, p := range paths {
		b, err := s.Data(p)
		if err != nil {
			t.Fatalf("synthesize %s: %v", p, err)
		}
		h.Write([]byte(p + "\n"))
		h.Write(b)
		h.Write([]byte("\n"))
	}
	return hex.EncodeToString(h.Sum(nil))[:20]
}

func TestSynthesizerRevisionFollowsTheBytes(t *testing.T) {
	t.Parallel()
	got := synthesizedDigest(t, revisionSnapshot())
	if want := revisionDigests[synthesizerRevision]; got != want {
		t.Errorf("the synthesized bytes read %s, revision %d records %q: raise the revision and record the new digest",
			got, synthesizerRevision, want)
	}
}

func TestSynthesizerRevisionMovesTheETag(t *testing.T) {
	t.Parallel()
	m := revisionSnapshot().Meta
	got := etagFor(m, 1, PolicyBranch, "3.34.1", 2, 1000, "bbbb", 0, 0)
	if got == etagBeforeRevisions {
		t.Errorf("the ETag is the one written before the synthesizer had a revision: %s", got)
	}
}
