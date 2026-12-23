// Package metricread reads series off a Prometheus registry for a test:
// a counter's value, a counter's sum over its free labels, a histogram's
// sample count and mean — each matched by label name and value in pairs
// (a gather sorts the labels by name). A test-support package: no
// production code imports it.
package metricread

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
)

// series answers the one metric of name whose labels equal the pairs.
func series(t testing.TB, reg *prometheus.Registry, name string, labelPairs ...string) *dto.Metric {
	t.Helper()
	if len(labelPairs)%2 != 0 {
		t.Fatalf("%s: label pairs must come in name/value pairs: %v", name, labelPairs)
	}
	want := map[string]string{}
	for i := 0; i+1 < len(labelPairs); i += 2 {
		want[labelPairs[i]] = labelPairs[i+1]
	}
	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("gather: %v", err)
	}
	for _, mf := range families {
		if mf.GetName() != name {
			continue
		}
		for _, metric := range mf.GetMetric() {
			if len(metric.GetLabel()) != len(want) {
				continue
			}
			ok := true
			for _, l := range metric.GetLabel() {
				if v, found := want[l.GetName()]; !found || v != l.GetValue() {
					ok = false
					break
				}
			}
			if ok {
				return metric
			}
		}
	}
	return nil
}

// Counter answers one counter series' value; 0 when the series was never
// written.
func Counter(t testing.TB, reg *prometheus.Registry, name string, labelPairs ...string) float64 {
	m := series(t, reg, name, labelPairs...)
	if m == nil {
		return 0
	}
	return m.GetCounter().GetValue()
}

// CounterSum answers the sum of a counter's series carrying the label
// pairs given (its other labels free).
func CounterSum(t testing.TB, reg *prometheus.Registry, name string, labelPairs ...string) float64 {
	t.Helper()
	if len(labelPairs)%2 != 0 {
		t.Fatalf("%s: label pairs must come in name/value pairs: %v", name, labelPairs)
	}
	want := map[string]string{}
	for i := 0; i+1 < len(labelPairs); i += 2 {
		want[labelPairs[i]] = labelPairs[i+1]
	}
	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("gather: %v", err)
	}
	var sum float64
	for _, mf := range families {
		if mf.GetName() != name {
			continue
		}
		for _, metric := range mf.GetMetric() {
			ok := true
			for n, v := range want {
				found := false
				for _, l := range metric.GetLabel() {
					if l.GetName() == n && l.GetValue() == v {
						found = true
						break
					}
				}
				if !found {
					ok = false
					break
				}
			}
			if ok {
				sum += metric.GetCounter().GetValue()
			}
		}
	}
	return sum
}

// HistogramSamples answers one histogram series' sample count.
func HistogramSamples(t testing.TB, reg *prometheus.Registry, name string, labelPairs ...string) uint64 {
	m := series(t, reg, name, labelPairs...)
	if m == nil {
		return 0
	}
	return m.GetHistogram().GetSampleCount()
}

// HistogramMean answers one histogram series' sample mean (the value
// observed, when the series holds the one sample the test gave it).
func HistogramMean(t testing.TB, reg *prometheus.Registry, name string, labelPairs ...string) float64 {
	m := series(t, reg, name, labelPairs...)
	if m == nil || m.GetHistogram().GetSampleCount() == 0 {
		return 0
	}
	return m.GetHistogram().GetSampleSum() / float64(m.GetHistogram().GetSampleCount())
}
