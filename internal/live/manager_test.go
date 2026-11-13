// Boundary tests for the SSE topic matcher (spec 05): the shapes the auth
// middleware denies to scoped keys (mixed "*" sets) must ALSO be safe here —
// Subscribe normalizes them so no regression at either layer can widen a
// scoped subscription into a cross-project leak.
package live

import "testing"

func TestSubscribeStarMixedWithExplicitIsScoped(t *testing.T) {
	m := New(nil, Options{}) // Subscribe/matches never touch the DB
	for _, shape := range []struct {
		topics []string
		owns   []string // explicit projects that must keep matching
	}{
		{[]string{"*", "project.mine"}, []string{"mine"}}, // star first
		{[]string{"project.mine", "*"}, []string{"mine"}}, // star last
		{[]string{"*", "project.mine", "project.other"}, []string{"mine", "other"}},
		{[]string{"*", "", "project.mine"}, []string{"mine"}}, // empty part dropped
	} {
		sub := m.Subscribe(shape.topics, "")
		if sub.matches(Frame{ProjectID: "foreign", Event: "testrun.started"}) {
			t.Fatalf("Subscribe(%q) matched a FOREIGN project frame — mixed star set widened to match-all", shape.topics)
		}
		for _, own := range shape.owns {
			if !sub.matches(Frame{ProjectID: own}) {
				t.Fatalf("Subscribe(%q) dropped the explicit project %q", shape.topics, own)
			}
		}
	}
}

func TestSubscribeStarOnlyMatchesAll(t *testing.T) {
	// "*" alone is the documented global-stream shape; the auth middleware
	// only lets unrestricted principals reach it, but the manager must keep
	// honoring it for them.
	m := New(nil, Options{})
	sub := m.Subscribe([]string{"*"}, "")
	if !sub.matches(Frame{ProjectID: "any-project"}) {
		t.Fatal("star-only set stopped matching all frames")
	}
}

func TestSubscribeEmptyTopicsMatchesAll(t *testing.T) {
	m := New(nil, Options{})
	if sub := m.Subscribe(nil, ""); !sub.matches(Frame{ProjectID: "any"}) {
		t.Fatal("no topics must mean match-all (all-projects principals)")
	}
	if sub := m.Subscribe([]string{"", ""}, ""); !sub.matches(Frame{ProjectID: "any"}) {
		t.Fatal("all-empty topic parts must mean match-all (all-projects principals)")
	}
}

// TestSubscribeExplicitTopicsStayScoped (restored by the review's
// coverage MUST): the IT subsumption holds (TestSSETopicFiltering),
// but Tier 2 instruments non-server lines only from unit suites — the
// drop cost matches' explicit-topic branches (100% → 81.8%).
func TestSubscribeExplicitTopicsStayScoped(t *testing.T) {
	m := New(nil, Options{})
	sub := m.Subscribe([]string{"project.a", "testrun.l1"}, "")
	if sub.matches(Frame{ProjectID: "b"}) {
		t.Fatal("explicit-only set matched a foreign project frame")
	}
	if sub.matches(Frame{TestRunID: "l2"}) {
		t.Fatal("explicit-only set matched an unsubscribed testRun")
	}
	if !sub.matches(Frame{ProjectID: "a"}) {
		t.Fatal("explicit project topic did not match its own project")
	}
	if !sub.matches(Frame{TestRunID: "l1"}) {
		t.Fatal("explicit testRun topic did not match its own testRun")
	}
}
