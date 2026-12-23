package obs

// labels_test.go — THE LABEL LAW of the backpressure series, read off each
// vector itself (openspec add-storage-backpressure, "Storage backpressure
// is measured and its p95 warned": "No testrun id, key or filename SHALL be
// a label"; the code review's Q4): the variable labels of every series the
// change adds are exactly the declared ones, and none of them names a
// testrun, a key or a file. Until this pin the law was enforced by the
// vectors' cardinality alone — the review's R-LABEL (StorageS3Requests
// gaining `testrun`) reds a window pin through client_golang's panic, not
// through an assertion on the labels; here it reds by name.

import (
	"slices"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

// theLabelNames spell a testrun id, a key or a filename.
var theLabelNames = []string{"testrun", "testrun_id", "run", "run_id", "test_run", "key", "object", "object_key", "file", "filename", "file_name", "path", "name", "id"}

func TestTheBackpressureSeriesCarryNoTestrunKeyOrFileLabel(t *testing.T) {
	m := NewMetrics(nil, 0)
	// One child per series (a vec describes through its children).
	children := map[string]prometheus.Metric{
		"testorama_storage_op_duration_seconds":         mustChild(t, m.StorageOpDur.vec.MetricVec, "fs", "put"),
		"testorama_storage_op_bytes_total":              mustChild(t, m.StorageOpBytes.vec.MetricVec, "fs", "put"),
		"testorama_storage_op_errors_total":             mustChild(t, m.StorageOpErrors.vec.MetricVec, "fs", "put", "client"),
		"testorama_storage_s3_requests_total":           mustChild(t, m.StorageS3Requests.vec.MetricVec, "put", "ok"),
		"testorama_storage_s3_request_duration_seconds": mustChild(t, m.StorageS3Duration.vec.MetricVec, "put"),
		"testorama_storage_s3_retries_total":            mustChild(t, m.StorageS3Retries.vec.MetricVec, "put"),
		"testorama_storage_s3_inflight":                 mustChild(t, m.StorageS3Inflight.vec.MetricVec, "write"),
		"testorama_storage_backpressure_total":          mustChild(t, m.StorageBackpressure.vec.MetricVec, "admission"),
		"testorama_ingest_batch_objects_written":        mustChild(t, m.IngestBatchObjects.vec.MetricVec, "proj", "committed"),
		"testorama_ingest_batch_bytes_written":          mustChild(t, m.IngestBatchBytes.vec.MetricVec, "proj", "committed"),
	}
	want := map[string][]string{
		"testorama_storage_op_duration_seconds":         {"backend", "op"},
		"testorama_storage_op_bytes_total":              {"backend", "op"},
		"testorama_storage_op_errors_total":             {"backend", "op", "class"},
		"testorama_storage_s3_requests_total":           {"method", "outcome"},
		"testorama_storage_s3_request_duration_seconds": {"method"},
		"testorama_storage_s3_retries_total":            {"method"},
		"testorama_storage_s3_inflight":                 {"class"},
		"testorama_storage_backpressure_total":          {"stage"},
		"testorama_ingest_batch_objects_written":        {"project", "outcome"},
		"testorama_ingest_batch_bytes_written":          {"project", "outcome"},
	}
	if len(children) != len(want) {
		t.Fatalf("%d series read, %d declared", len(children), len(want))
	}
	for name, child := range children {
		desc := child.Desc()
		got := variableLabelsOf(desc)
		slices.Sort(got)
		declared := slices.Clone(want[name])
		slices.Sort(declared)
		if !slices.Equal(got, declared) {
			t.Errorf("%s's variable labels = %v, want exactly %v (a testrun id, a key or a filename added as a label)", name, got, declared)
		}
		for _, l := range got {
			if slices.Contains(theLabelNames, l) {
				t.Errorf("%s carries the label %q: no testrun id, key or filename is a label", name, l)
			}
			if strings.Contains(l, "testrun") || strings.Contains(l, "file") {
				t.Errorf("%s carries the label %q: no testrun id, key or filename is a label", name, l)
			}
		}
		// The child's own descriptor names the series.
		if fq := fqNameOf(desc); fq != name {
			t.Errorf("the vector registered as %s reads %q (%s)", name, fq, desc.String())
		}
	}
}

// mustChild is one child of a vec (its descriptor carries the labels). A
// vec whose label count moved panics here: reported as the pin's own
// failure, never as client_golang's.
func mustChild(t *testing.T, vec *prometheus.MetricVec, values ...string) (m prometheus.Metric) {
	t.Helper()
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("a child of %d labels panicked (%v): the series' label set moved — a testrun id, a key or a filename added?", len(values), p)
		}
	}()
	var err error
	m, err = vec.GetMetricWithLabelValues(values...)
	if err != nil {
		t.Fatalf("the child %v: %v", values, err)
	}
	return m
}

// variableLabelsOf reads a descriptor's variable labels off its String
// (the Desc type keeps them unexported): the comma-separated names inside
// `variableLabels: {…}`.
func variableLabelsOf(d *prometheus.Desc) []string {
	s := d.String()
	const marker = "variableLabels: {"
	i := strings.Index(s, marker)
	if i < 0 {
		return nil
	}
	rest := s[i+len(marker):]
	j := strings.Index(rest, "}")
	if j < 0 {
		return nil
	}
	rest = strings.TrimSpace(rest[:j])
	if rest == "" {
		return nil
	}
	return strings.Fields(strings.ReplaceAll(rest, ",", " "))
}

// fqNameOf reads a descriptor's metric name off its String.
func fqNameOf(d *prometheus.Desc) string {
	s := d.String()
	const marker = `fqName: "`
	i := strings.Index(s, marker)
	if i < 0 {
		return ""
	}
	rest := s[i+len(marker):]
	j := strings.Index(rest, `"`)
	if j < 0 {
		return ""
	}
	return rest[:j]
}
