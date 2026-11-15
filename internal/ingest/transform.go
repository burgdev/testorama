// Transform hooks (spec 02 "Pipeline", phase-gated): M0 ships the hook step
// as a no-op placeholder — the interface exists from day one, transforms
// mutate the normalized view only (raw bytes stay unchanged), and every
// applied chain is recorded per testRun for deterministic replay.
package ingest

import (
	"context"
	"fmt"

	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/obs"
)

// Policy declares how a transform failure affects the batch (spec 02):
// fail-open passes results through (flag transform_skipped), fail-closed
// rejects the whole batch (409, retried as a unit, nothing indexed).
type Policy string

const (
	FailOpen   Policy = "fail-open"
	FailClosed Policy = "fail-closed"
)

// Transform is a hook in the declared chain. Implementations must be pure
// with respect to the normalized view: they may add labels/properties
// (recorded with source transform:<id>) but never touch raw bytes.
type Transform interface {
	// Kind is the lane: wasm | js-action | sidecar | noop (spec 07).
	Kind() string
	// ID identifies the transform within its lane.
	ID() string
	// Version is the transform's own version string.
	Version() string
	// Policy applies to Apply failures.
	Policy() Policy
	// Apply mutates the normalized results in place.
	Apply(ctx context.Context, results []model.Result) error
}

// ChainRecord is the provenance record stored per testRun (JSON):
// [{kind, id, version/config-hash}] — spec 02 "chain recorded".
type ChainRecord struct {
	Kind    string `json:"kind"`
	ID      string `json:"id"`
	Version string `json:"version"`
}

// Noop is the built-in identity transform. M0's default chain is empty
// ("nothing in M0 depends on a transform existing"); Noop exists so the
// hook step, chain recording, and fail-closed abort can be exercised.
type Noop struct {
	IDv string
}

// Kind implements Transform.
func (Noop) Kind() string { return "noop" }

// ID implements Transform.
func (n Noop) ID() string { return n.IDv }

// Version implements Transform.
func (Noop) Version() string { return "1" }

// Policy implements Transform: the identity transform cannot fail.
func (Noop) Policy() Policy { return FailOpen }

// Apply implements Transform (no-op).
func (Noop) Apply(context.Context, []model.Result) error { return nil }

// chainFrom mirrors the declared transforms into their record form.
func chainFrom(ts []Transform) []ChainRecord {
	recs := make([]ChainRecord, 0, len(ts))
	for _, t := range ts {
		recs = append(recs, ChainRecord{Kind: t.Kind(), ID: t.ID(), Version: t.Version()})
	}
	return recs
}

// applyChain runs the hooks in declared order. A fail-closed Apply error
// aborts the whole batch before any DB indexing (raw storage has already
// committed — it is append-only); a fail-open error flags and continues.
func applyChain(ctx context.Context, ts []Transform, results []model.Result) (skipped []string, err error) {
	for _, t := range ts {
		// transform:<id> child spans (spec 11): inline children today; the
		// 07 async worker links its span instead once wired.
		tctx, span := obs.StartIngestTransform(ctx, t.Kind()+"/"+t.ID())
		err := t.Apply(tctx, results)
		obs.EndErr(span, err)
		if err != nil {
			if t.Policy() == FailClosed {
				return nil, fmt.Errorf("transform %s/%s failed (fail-closed): %w", t.Kind(), t.ID(), err)
			}
			skipped = append(skipped, t.Kind()+"/"+t.ID())
		}
	}
	return skipped, nil
}

// applyChainOverParsed applies the chain over a parsed batch BEFORE the
// write transaction (fable B3-03). The chain sees the batch's FLAT
// result set — one applyChain call per batch, exactly as before the
// move (a counting transform's observable contract) — over a scratch
// view whose elements are written back into the parsed files
// afterwards, so the in-place mutations land on the arrays the commit
// reads. Noop files that dedupe at staging pay for a transform they did
// not need; the advisory read-pool registry pre-check that prunes them
// is a later lane. Runs OUTSIDE commitBatchRetryBusy: a busy restart
// re-lands rows, never re-invokes a plugin. The Postgres first-sighting
// race (IngestBatch's process() redo, service.go) DOES call plugins a
// second time — over a fresh parse, so a transform is never applied
// twice to the same results, but plugin Apply calls are not globally
// once-per-batch; "never re-invokes" holds for busy restarts only
// (pinned by TestBusyRestartDoesNotReinvokeTransforms).
func applyChainOverParsed(ctx context.Context, ts []Transform, parsed []parsedFile) (skipped []string, err error) {
	flat := make([]model.Result, 0)
	for i := range parsed {
		flat = append(flat, parsed[i].results...)
	}
	skipped, err = applyChain(ctx, ts, flat)
	if err != nil {
		return nil, err
	}
	pos := 0
	for i := range parsed {
		n := len(parsed[i].results)
		copy(parsed[i].results, flat[pos:pos+n])
		pos += n
	}
	return skipped, nil
}
