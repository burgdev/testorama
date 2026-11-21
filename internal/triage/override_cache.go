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
type overrideBatchCache struct {
	mu     sync.Mutex
	byProj map[string][]overrideCandidate
}

// snapshot answers the project's cached candidates (ok=false: this
// batch has not loaded them yet).
func (c *overrideBatchCache) snapshot(project string) ([]overrideCandidate, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	cands, ok := c.byProj[project]
	return cands, ok
}

// store memoizes the project's candidates for the rest of the batch.
func (c *overrideBatchCache) store(project string, cands []overrideCandidate) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.byProj == nil {
		c.byProj = map[string][]overrideCandidate{}
	}
	c.byProj[project] = cands
}
