package query

import (
	"container/list"
	"sync"
)

// Tree response cache (fable B5-08, measured in the block-5 Postgres
// re-run): the grouped tree is O(run latest rows) per request per
// viewer — 19ms @2.7k (demo), 390ms @50k-latest on Postgres and
// ~1.0s on SQLite, uncached — and every write that can change a
// classic-grouped tree already bumps the run's event_outbox marker
// (TestRunETag): ingest events, result hide/unhide, run hide/unhide
// (a hidden run 404s at the gate before the cache is even consulted);
// flaky marks ride the ingest tx. The cache therefore keys the BUILT
// response on that marker — invalidation IS the outbox, with no new
// write-seam hooks to maintain.
//
// Deliberately NOT cached (per-request computes, unchanged):
//   - the DEFECT grouping (group=defect / group_by=defect): defect
//     state changes emit project-scoped defect.updated events (empty
//     testrun_id — triage/defects.go), so no run marker moves when the
//     defect tree reshapes;
//   - custom grouping tokens (custom:<id>): their levels resolve
//     through project settings, which bump no marker either;
//   - filters referencing a milestone ENTITY dimension
//     (testrun.milestone / testrun.milestone.status —
//     filterMilestoneEntityDim): milestone renames, status flips and
//     the per-request @current/@previous token resolution move no run
//     marker (fix-pg2-markers). The assignment-tracked fields stay
//     cacheable: testrun.milestone.isnull and testrun.verdict follow
//     writes that all emit run-scoped events (emitMstEvent carries the
//     run; ingest/finish+gate/hide/repair/quota-row-delete all move
//     the marker).
//
// Entries are immutable *TreeResult pointers shared across requests
// (the handler only marshals); a cold miss under concurrency may build
// twice — correct, just duplicate cold-start work. Multi-instance
// deployments (serverless flavor) keep per-instance copies: still
// correct, each instance self-invalidates on the marker.
const defaultTreeCacheEntries = 16

// treeCacheKey is the full identity of one cached tree level: the
// request shape AFTER normalization (mode resolved, limit clamped) plus
// the run's outbox marker. Same key ⇒ byte-identical response.
type treeCacheKey struct {
	org, project, run string
	groupBy, mode     string // resolved group mode ("none" here — defect never caches)
	node, filter      string
	limit             int
	marker            string // MAX(event_outbox.id) for the run — the invalidation clock
}

// filterMilestoneEntityDim reports whether the filter AST references a
// milestone ENTITY dimension — a run-level field whose semantics move
// with milestone entity state (a rename, a status flip) or the
// per-request @current/@previous token resolution, none of which bumps
// any run marker. Trees filtered on such dimensions bypass the
// response cache (fix-pg2-markers): their invalidation clock does not
// exist. testrun.milestone.isnull and testrun.verdict are deliberately
// NOT here — assignment and verdict writes all emit run-scoped events,
// so their clocks exist and their shapes stay cacheable.
func filterMilestoneEntityDim(n node) bool {
	switch t := n.(type) {
	case *andNode:
		for _, ch := range t.children {
			if filterMilestoneEntityDim(ch) {
				return true
			}
		}
	case *orNode:
		for _, ch := range t.children {
			if filterMilestoneEntityDim(ch) {
				return true
			}
		}
	case *cmpNode:
		switch t.field {
		case "testrun.milestone", "testrun.milestone.status":
			return true
		}
	}
	return false
}

// treeLRU is a bounded LRU of built tree responses. The marker in the
// key makes entries self-invalidating; the LRU bound exists only to
// cap memory (each entry holds the children payloads, leaves included
// — a 1000-limit expansion is the fat end).
type treeLRU struct {
	mu      sync.Mutex
	cap     int
	entries map[treeCacheKey]*list.Element
	order   *list.List // front = most recent
	hits    uint64
	misses  uint64
}

type treeLRUEntry struct {
	key treeCacheKey
	res *TreeResult
}

func newTreeLRU(capacity int) *treeLRU {
	if capacity <= 0 {
		capacity = defaultTreeCacheEntries
	}
	return &treeLRU{cap: capacity, entries: map[treeCacheKey]*list.Element{}, order: list.New()}
}

// get returns the cached response and promotes it to most-recent.
func (c *treeLRU) get(k treeCacheKey) *TreeResult {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.entries[k]
	if !ok {
		c.misses++
		return nil
	}
	c.order.MoveToFront(el)
	c.hits++
	return el.Value.(*treeLRUEntry).res
}

// put stores the response, evicting the least-recent entry over cap.
func (c *treeLRU) put(k treeCacheKey, res *TreeResult) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.entries[k]; ok {
		el.Value.(*treeLRUEntry).res = res
		c.order.MoveToFront(el)
		return
	}
	c.entries[k] = c.order.PushFront(&treeLRUEntry{key: k, res: res})
	for c.order.Len() > c.cap {
		old := c.order.Back()
		if old == nil {
			return
		}
		c.order.Remove(old)
		delete(c.entries, old.Value.(*treeLRUEntry).key)
	}
}

// len reports the entry count (tests).
func (c *treeLRU) len() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}
