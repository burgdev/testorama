package triage

// jsbreaker_key_test.go — THE BREAKER'S KEY IS THE ROW'S, read at the
// PRODUCTION record site (openspec add-js-detector-runtime, task 12's
// oracle sweep). The sweep's mutation proof found the gap: the scenario's
// named oracle (TestJSRowIDIsTheIdentityEndToEnd) opens org A's circuit
// BY HAND under the row id and then reads it back — so a regression
// that keyed the production breaker by the ADAPTER's registry id
// (jsrun.go's breakerRecord) went unseen by it. This pin drives a real
// consumer run and reads the breaker map itself: after the run the
// circuits exist under (org, ROW id) — org A's counting its breach —
// and the adapter's registry id is no key at all; the map holds exactly
// the two rows' keys and nothing else.

import (
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/script"
)

func TestJSBreakerIsKeyedByTheRowNotTheAdapter(t *testing.T) {
	e := newParkEnv(t)
	orgA := jsOrgDefault
	runner := &fakeJSRunner{
		key: keyOfMessage,
		breach: func(job script.Job, i int) bool {
			return job.Org == orgA && strings.Contains(job.Inputs[i], "spin")
		},
	}
	w := e.twoOrgWorld(t, runner)
	trace := "at Key.Code (k.ts:1)\nat Key.Code (k.ts:2)"
	e.seedResultInOrg(t, "p1", "l1", "k1", "kc1", "failed", "spin one", trace)
	e.seedResultInOrg(t, "p1", "l1", "k2", "kc2", "failed", "boom two", trace)
	e.seedResultInOrg(t, "q1", "lq1", "g1", "gc1", "failed", "boom two", trace)
	e.poll(t)

	// org A's breach counted ONCE under (org A, row A) — the production key
	if c, open, exists := e.breakerStateOf(w.orgA, w.rowA); !exists || c != 1 || open {
		t.Fatalf("org A's circuit must count its breach under (org A, ROW A): consecutive=%d open=%v exists=%v", c, open, exists)
	}
	// org B's healthy run left its circuit closed under (org B, row B)
	if c, open, exists := e.breakerStateOf(w.orgB, w.rowB); !exists || c != 0 || open {
		t.Fatalf("org B's circuit stays closed under (org B, ROW B): consecutive=%d open=%v exists=%v", c, open, exists)
	}

	// THE MAP ITSELF: exactly the two rows' keys — the adapter's registry id
	// is never a producer key (read at the record site, not by a hand-opened
	// circuit)
	e.svc.breakerMu.Lock()
	keys := make([]string, 0, len(e.svc.breakers))
	for k := range e.svc.breakers {
		keys = append(keys, k.org+"|"+k.producer)
	}
	e.svc.breakerMu.Unlock()
	sort.Strings(keys)
	want := []string{w.orgA + "|" + w.rowA, w.orgB + "|" + w.rowB}
	if !reflect.DeepEqual(keys, want) {
		t.Fatalf("the breaker map must hold exactly the two rows' keys:\n got  %v\nwant %v", keys, want)
	}
	for _, k := range keys {
		if strings.Contains(k, JSAdapterID) {
			t.Fatalf("the adapter's registry id %q is a breaker key: %v — one org's bad detector could trip another's", JSAdapterID, keys)
		}
	}
}
