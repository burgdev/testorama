package reports

import (
	"reflect"
	"testing"
)

// The pins of openspec fix-awesome-summary-donut-and-fail-icon P2 and P3. Every
// string here is what the vendored release's own getPieChartValues
// (@allurereport/web-commons 3.34.1) writes for the same counts: taken from
// that function, never from this package.

// pieOf synthesizes the ring of a testrun with the given counters.
func pieOf(t *testing.T, failed, broken, passed, skipped int64) ([]pieSlice, any) {
	t.Helper()
	s := &Snapshot{Meta: &TestRunMeta{Failed: failed, Broken: broken, Passed: passed, Skipped: skipped}}
	doc := s.pieChart()
	slices, ok := doc["slices"].([]pieSlice)
	if !ok {
		t.Fatalf("pie_chart slices are a %T", doc["slices"])
	}
	return slices, doc["percentage"]
}

// fullRingPath is the release's whole ring: no pad, no corners.
const fullRingPath = "M0,-50A50,50,0,1,1,0,50A50,50,0,1,1,0,-50M0,-40A40,40,0,1,0,0,40A40,40,0,1,0,0,-40Z"

// P2: the owner's mix. A slice over half the circle (passed) and two equal
// counts beside larger ones: the large-arc flag, the ascending order and the
// ties in status order all show in these four strings.
func TestPieChartOwnerMix(t *testing.T) {
	t.Parallel()
	got, pct := pieOf(t, 2, 1, 5, 1)
	want := []pieSlice{
		{Status: "failed", Count: 2, D: "M47.567,-5.791A2,2,0,0,1,49.842,-3.97A50,50,0,0,1,18.272,46.542A2,2,0,0,1,15.638,45.295L13.79,39.573A2,2,0,0,1,14.946,37.103A40,40,0,0,0,39.9,-2.824A2,2,0,0,1,41.614,-4.945Z"},
		{Status: "broken", Count: 1, D: "M0.96,-47.909A2,2,0,0,1,3.084,-49.905A50,50,0,0,1,30.382,-39.711A2,2,0,0,1,30.677,-36.811L26.736,-32.27A2,2,0,0,1,24.024,-31.982A40,40,0,0,0,2.819,-39.901A2,2,0,0,1,0.96,-41.896Z"},
		{Status: "passed", Count: 5, D: "M13.81,45.885A2,2,0,0,1,12.403,48.437A50,50,0,1,1,-3.084,-49.905A2,2,0,0,1,-0.96,-47.909L-0.96,-41.896A2,2,0,0,1,-2.819,-39.901A40,40,0,1,0,9.58,38.836A2,2,0,0,1,11.962,40.163Z"},
		{Status: "skipped", Count: 1, D: "M32.128,-35.552A2,2,0,0,1,35.04,-35.668A50,50,0,0,1,48.974,-10.076A2,2,0,0,1,47.297,-7.693L41.343,-6.847A2,2,0,0,1,39.107,-8.407A40,40,0,0,0,28.283,-28.286A2,2,0,0,1,28.186,-31.011Z"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("slices:\n got %+v\nwant %+v", got, want)
	}
	if pct != 62.5 {
		t.Errorf("percentage = %v, want 62.5", pct)
	}
}

// P3: the edges. The half-and-half mix sits exactly on the release's
// half-circle test, where one fused multiply-add takes the other side: it
// holds under GOAMD64=v3 too, where the compiler fuses the walk's sums as
// arm64 does (arm64 fuses differences too).
func TestPieChartEdges(t *testing.T) {
	t.Parallel()

	t.Run("one status", func(t *testing.T) {
		got, _ := pieOf(t, 0, 0, 5, 0)
		want := []pieSlice{{Status: "passed", Count: 5, D: fullRingPath}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("slices = %+v, want %+v", got, want)
		}
	})

	t.Run("none", func(t *testing.T) {
		got, pct := pieOf(t, 0, 0, 0, 0)
		want := []pieSlice{{Status: "__empty__", Count: 1, D: fullRingPath}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("slices = %+v, want %+v", got, want)
		}
		if pct != float64(0) {
			t.Errorf("percentage = %v, want 0", pct)
		}
	})

	t.Run("thinner than its pad", func(t *testing.T) {
		got, _ := pieOf(t, 1, 0, 999, 0)
		if len(got) != 2 {
			t.Fatalf("%d slices, want 2", len(got))
		}
		const hairline = "M0.906,-49.992L0.724,-39.993Z"
		if got[0].Status != "failed" || got[0].D != hairline {
			t.Errorf("%s slice = %s, want failed %s", got[0].Status, got[0].D, hairline)
		}
	})

	// A corner whose radius rounds to nothing, over half a turn between two
	// points that read alike: the release writes it as two halves.
	t.Run("a corner of no radius", func(t *testing.T) {
		got, _ := pieOf(t, 3, 2058, 131, 2)
		const want = "M2.74,-49.925A0,0,0,0,1,2.74,-49.925A0,0,0,0,1,2.74,-49.925L2.192,-39.94Z"
		if got[0].Status != "failed" || got[0].D != want {
			t.Errorf("%s slice = %s, want failed %s", got[0].Status, got[0].D, want)
		}
	})

	// A thin slice, its two corners merged into one arc at each edge: the
	// shape of a few failures among many passes.
	t.Run("corners merged", func(t *testing.T) {
		got, _ := pieOf(t, 1, 0, 99, 0)
		const want = "M0.96,-48.663A1.285,1.285,0,1,1,3.526,-48.545L2.809,-40.797A0.926,0.926,0,0,1,0.96,-40.883Z"
		if got[0].Status != "failed" || got[0].D != want {
			t.Errorf("%s slice = %s, want failed %s", got[0].Status, got[0].D, want)
		}
	})

	// The equal pair on the other side of the half-circle test: one against
	// one keeps its rounded corners, five against five (below) does not.
	t.Run("one and one", func(t *testing.T) {
		got, _ := pieOf(t, 1, 0, 1, 0)
		want := []pieSlice{
			{Status: "failed", Count: 1, D: "M0.96,-47.909A2,2,0,0,1,3.084,-49.905A50,50,0,0,1,3.084,49.905A2,2,0,0,1,0.96,47.909L0.96,41.896A2,2,0,0,1,2.819,39.901A40,40,0,0,0,2.819,-39.901A2,2,0,0,1,0.96,-41.896Z"},
			{Status: "passed", Count: 1, D: "M-0.96,47.909A2,2,0,0,1,-3.084,49.905A50,50,0,0,1,-3.084,-49.905A2,2,0,0,1,-0.96,-47.909L-0.96,-41.896A2,2,0,0,1,-2.819,-39.901A40,40,0,0,0,-2.819,39.901A2,2,0,0,1,-0.96,41.896Z"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("slices:\n got %+v\nwant %+v", got, want)
		}
	})

	t.Run("half and half", func(t *testing.T) {
		got, _ := pieOf(t, 5, 0, 5, 0)
		want := []pieSlice{
			{Status: "failed", Count: 5, D: "M0.96,-49.991A50,50,0,0,1,0.96,49.991L0.96,39.988A40,40,0,0,0,0.96,-39.988Z"},
			{Status: "passed", Count: 5, D: "M-0.96,49.991A50,50,0,0,1,-0.96,-49.991L-0.96,-39.988A40,40,0,0,0,-0.96,39.988Z"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("slices:\n got %+v\nwant %+v", got, want)
		}
	})
}
