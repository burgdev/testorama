package triage

// override_cache.go: the consumer's per-batch override-matcher cache
// (fix-suggestion-lifecycle S1, the design's observed hot spot:
// overriddenDefectsTx reloaded and recompiled every override defect
// PER FAILURE EVENT; on a project with many overrides that reload costs
// more than the whole rest of the matching order).
//
// Scope law: ONE cache per poll batch (up to 500 events), created at
// the top of pollOnce and dropped when the batch ends. A pattern save
// that lands mid-batch is visible from the NEXT batch, never later in
// the same one; every pattern save already kicks a re-triage pass that
// heals any miss the stale window caused (the save's own detach +
// absorb pass runs in its own transaction on fresh state). The cache is
// NOT shared with the synchronous ingest stamp (MatchFailureTx: one
// load per ingest transaction is the only honest scope there) nor with
// the detach/retriage paths (they must observe fresh writes).

import (
	"sync"
)

// overrideBatchCache memoizes each project's compiled override
// candidates for one consumer poll batch. The zero value is ready; a
// nil *overrideBatchCache means "no cache, load fresh" at every call
// site that has no batch scope.
//
// TIER-0 (add-custom-patterns): the same batch scope memoizes the
// project's custom-pattern candidates — the customs pass runs before
// the override tier on every failure, so it carries the identical
// per-batch discipline (one load per project per batch; a pattern
// change is visible from the next batch — the cache invalidation
// hook the spec names is the batch boundary itself, the same one the
// override tier rides).
type overrideBatchCache struct {
	mu            sync.Mutex
	customsByProj map[string][]customCandidate
}

// snapshotCustoms answers the project's cached tier-0 candidates
// (ok=false: this batch has not loaded them yet).
func (c *overrideBatchCache) snapshotCustoms(project string) ([]customCandidate, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	cands, ok := c.customsByProj[project]
	return cands, ok
}

// storeCustoms memoizes the project's tier-0 candidates for the rest
// of the batch.
func (c *overrideBatchCache) storeCustoms(project string, cands []customCandidate) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.customsByProj == nil {
		c.customsByProj = map[string][]customCandidate{}
	}
	c.customsByProj[project] = cands
}
