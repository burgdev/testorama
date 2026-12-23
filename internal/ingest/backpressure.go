package ingest

// backpressure.go — the ingest's half of a slow or saturated object storage
// (openspec add-storage-backpressure, design sections 1 and 3): the
// admission (a reservation at the storage's write gate, taken BEFORE the
// batch's transaction opens so the writer is never parked on a slot), the
// one storage-slow 429 and its three stages, the batch outcome read off the
// transaction (never off the status), the batch tally and the testrun stamp
// on the batch's context, and the once-a-minute Warn per stage.

import (
	"context"
	"errors"
	"math"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/storage"
)

// DefaultBatchTimeout is [ingest] batch_timeout's default: ten minutes bound
// a detached batch's life, ride a twenty-fold slowdown of a 50-file batch and
// stay under the 15m lease grace (design section 3).
const DefaultBatchTimeout = 10 * time.Minute

// The three stages of the storage-slow 429, the label of
// testorama_storage_backpressure_total{stage}.
const (
	// StageAdmission: the reservation found no slots; the batch was not
	// accepted and nothing was written.
	StageAdmission = "admission"
	// StageGate: a write found no slot within inflight_wait (the gate's
	// ErrBusy).
	StageGate = "gate"
	// StageBudget: a write's retries ended in a slow verdict, or the batch
	// outlived its budget.
	StageBudget = "budget"
)

// The batch outcomes of a storage-slow 429 (ingest_batches_total{outcome}),
// decided by whether the write transaction rolled back.
const (
	outcomeCommitted  = "committed"
	outcomeRolledBack = "rolled_back"
	outcomeRejected   = "rejected"
)

// storageSlowGuidance names the retry on every storage-slow answer.
const storageSlowGuidance = "safe to retry the same batch (ingest is idempotent); the testo CLI waits the Retry-After automatically and sends smaller batches"

// slowPhase is where a storage error met the batch: before its transaction
// (the admission), inside it, or in the post-commit attachment pass.
type slowPhase int

const (
	beforeTx slowPhase = iota
	insideTx
	afterTx
)

// slowWarnState rate-limits the storage-slow Warn lines: one per stage per
// minute (the stage's counter carries the exact count).
type slowWarnState struct {
	mu sync.Mutex
	at map[string]time.Time
}

// StorageSlowError is the shared builder of the storage-slow 429 (ONE code,
// three stages): the message says what became of the batch, the guidance
// names the retry, RetryAfterSeconds is the wait rounded up to whole
// seconds (the Retry-After header), and the stage and the batch outcome
// ride for the counters (the outcome decided by the caller, off the
// transaction — never off the status).
func StorageSlowError(stage, message, guidance string, retryAfter time.Duration, outcome string) *APIError {
	secs := int(math.Ceil(retryAfter.Seconds()))
	if secs < 1 {
		secs = 1
	}
	return &APIError{
		Status: 429, Code: "storage-slow",
		Message: message, Guidance: guidance,
		RetryAfterSeconds: secs,
		storageStage:      stage,
		storageOutcome:    outcome,
	}
}

// storageSlow maps a storage verdict or the batch budget's expiry to the
// storage-slow 429: the stage read off the error (the gate's ErrBusy, a
// slow verdict, the budget's deadline), the message and the outcome off
// the phase, the stage counted and the Warn rate-limited. ok=false for
// every other error.
func (s *Service) storageSlow(err error, phase slowPhase, projectID, testRunID string) (aerr *APIError, ok bool) {
	stage, isSlow := slowStage(err)
	if !isSlow {
		return nil, false
	}
	if phase == beforeTx && stage == StageGate {
		// The reservation's refusal is THE ADMISSION, whatever the gate's
		// error class: the batch was not accepted, nothing was written.
		stage = StageAdmission
	}
	e := StorageSlowError(stage, storageSlowMessage(stage, phase), storageSlowGuidance, s.retryAfter(err), slowOutcome(phase))
	s.opt.Metrics.StorageBackpressureRefusal(stage)
	s.warnSlow(stage, err, projectID, testRunID, e.RetryAfterSeconds)
	return e, true
}

// slowStage reads the stage off the error: the gate's refusal (a
// *storage.BusyError), a slow verdict (storage.ErrSlow) or the batch
// budget's expiry (the context's deadline); false when the error is none
// of these.
func slowStage(err error) (stage string, ok bool) {
	var busy *storage.BusyError
	if errors.As(err, &busy) {
		return StageGate, true
	}
	if errors.Is(err, storage.ErrSlow) {
		return StageBudget, true
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return StageBudget, true
	}
	return "", false
}

// slowOutcome is the batch outcome of a 429 by where it met the batch: the
// admission counts rejected (nothing written), the inside of the
// transaction rolled_back, the post-commit attachment pass committed (the
// transaction did land).
func slowOutcome(phase slowPhase) string {
	switch phase {
	case beforeTx:
		return outcomeRejected
	case insideTx:
		return outcomeRolledBack
	default:
		return outcomeCommitted
	}
}

// storageSlowMessage says what became of the batch.
func storageSlowMessage(stage string, phase slowPhase) string {
	switch phase {
	case beforeTx:
		return "the object storage is slow or saturated; the batch was not accepted"
	case insideTx:
		if stage == StageGate {
			return "the object storage's write gate had no slot for a write of this batch; the transaction rolled back and nothing was indexed"
		}
		return "the object storage did not answer within its budget; the transaction rolled back and nothing was indexed — the raw objects already written stay and are reused by the retry"
	default:
		if stage == StageGate {
			return "the results were indexed, the attachments did not land: the object storage's write gate had no slot for a write of the attachment pass; re-sending the same batch completes them"
		}
		return "the results were indexed, the attachments did not land: the object storage did not answer within its budget; re-sending the same batch completes them"
	}
}

// retryAfter is the wait the client is asked for: the gate's own inflight_wait
// (the one number the operator tunes) — a refusal carries it; a slow
// verdict or the budget's expiry reads it off the service's gate, the
// default when there is none.
func (s *Service) retryAfter(err error) time.Duration {
	var busy *storage.BusyError
	if errors.As(err, &busy) && busy.Wait > 0 {
		return busy.Wait
	}
	if g := storage.GateOf(s.st); g != nil && g.Wait() > 0 {
		return g.Wait()
	}
	return storage.DefaultInflightWait
}

// warnSlow logs a storage-slow answer at Warn at most once a minute per
// stage.
func (s *Service) warnSlow(stage string, err error, projectID, testRunID string, retryAfter int) {
	now := time.Now()
	s.slowWarn.mu.Lock()
	if s.slowWarn.at == nil {
		s.slowWarn.at = map[string]time.Time{}
	}
	if last, seen := s.slowWarn.at[stage]; seen && now.Sub(last) < time.Minute {
		s.slowWarn.mu.Unlock()
		return
	}
	s.slowWarn.at[stage] = now
	s.slowWarn.mu.Unlock()

	keys := []any{"stage", stage, "project", projectID, "testRun", testRunID, "retryAfterSeconds", retryAfter, "err", err.Error()}
	var busy *storage.BusyError
	if errors.As(err, &busy) {
		keys = append(keys, "inflight", busy.Inflight, "maxInflight", busy.Limit)
	}
	var slow *storage.SlowError
	if errors.As(err, &slow) {
		keys = append(keys, "class", slow.Class)
	}
	switch {
	case stage == StageAdmission:
		s.log.Warn("ingest: batch refused at the admission; the object storage is slow or saturated", keys...)
	case stage == StageBudget && errors.Is(err, context.DeadlineExceeded):
		s.log.Warn("ingest: batch budget exhausted", keys...)
	case stage == StageBudget:
		s.log.Warn("ingest: storage slow after the retries", keys...)
	default:
		s.log.Warn("ingest: storage write refused at the gate mid-batch", keys...)
	}
}

// cancelledRetryAfterSeconds is the Retry-After on a shutdown's 503: the
// client re-sends the same batch once the server answers again (the
// shutdown's own bound is the HTTP server's 10s; 2s asks the client to
// look again soon without storming a server that is still closing).
const cancelledRetryAfterSeconds = 2

// contextAnswer answers a batch whose OWN context ended while an error
// surfaced — read off the context, never the error's text (a driver says
// "interrupted", a wire says "context canceled"): the budget's expiry is
// the storage-slow 429 of the budget stage, whatever surfaced; a
// cancellation is the shutdown's 503 (cancelled). nil when the context
// stands: the error is somebody else's to classify.
func (s *Service) contextAnswer(ctx context.Context, phase slowPhase, projectID, testRunID string) *APIError {
	err := ctx.Err()
	if err == nil {
		return nil
	}
	if errors.Is(err, context.DeadlineExceeded) {
		aerr, _ := s.storageSlow(err, phase, projectID, testRunID)
		return aerr
	}
	return s.cancelled(err, phase, projectID, testRunID)
}

// internalErrCtx is internalErr for a site of the batch flow that runs
// on the batch's own context before its transaction (the project lookup,
// the testrun resolve, the admission wait): a context that ended under
// the error answers as the context's — the budget's 429 or a shutdown's
// 503, never an internal error.
func (s *Service) internalErrCtx(ctx context.Context, projectID string, err error) *APIError {
	if aerr := s.contextAnswer(ctx, beforeTx, projectID, ""); aerr != nil {
		return aerr
	}
	return s.internalErr(err)
}

// cancelled answers a batch the server's lifecycle (or its caller)
// cancelled before it ended (the code review's Q6, the master's ruling): a
// shutdown is not an internal error — nothing failed — so no ERROR line
// and no 500: one Warn line, and a 503 `shutting-down` with Retry-After to
// a client still connected (the retry converges: inside the transaction
// nothing was indexed and the batch rolled back; after the commit the
// results stand and a re-send completes the attachments — the outcome
// rides for the counters by the phase, like the storage-slow 429's).
func (s *Service) cancelled(err error, phase slowPhase, projectID, testRunID string) *APIError {
	message, outcome := "the server is shutting down; the batch was cancelled and nothing was indexed", outcomeRolledBack
	line := "ingest: batch cancelled by the server's shutdown; the transaction rolled back and nothing was indexed"
	if phase == afterTx {
		message, outcome = "the server is shutting down; the results were indexed, the attachments did not land", outcomeCommitted
		line = "ingest: batch cancelled by the server's shutdown after its commit; the results stand, the attachments did not land"
	}
	s.log.Warn(line, "project", projectID, "testRun", testRunID, "err", err.Error())
	return &APIError{
		Status: 503, Code: "shutting-down",
		Message:           message,
		Guidance:          "safe to retry the same batch once the server answers (ingest is idempotent); the testo CLI waits the Retry-After automatically",
		RetryAfterSeconds: cancelledRetryAfterSeconds,
		storageOutcome:    outcome,
	}
}

// SetAdmission wires the storage write gate's admission (the server's
// construction, from storage.GateOf): a nil gate admits every batch without
// a reservation. Read once at boot, before the first batch.
func (s *Service) SetAdmission(gate *storage.Gate) {
	if gate == nil {
		s.opt.Admit = nil
		return
	}
	s.opt.Admit = gate.Admit
}

// admit reserves the batch's slots at the storage's write gate (design
// section 1): it answers the context the transaction's writes run under and
// the release, or the admission 429 when the gate cannot spare them in
// time (nothing written). k is the store's batch width — the S3 uploader's
// part concurrency under the gate, the most its own object writes run at
// once. A service with no gate (the fs backend, a bare constructor) admits
// without a reservation.
func (s *Service) admit(ctx context.Context, projectID, testRunID string) (context.Context, func(), *APIError) {
	if s.opt.Admit == nil {
		return ctx, nil, nil
	}
	actx, release, err := s.opt.Admit(ctx, storage.BatchWidthOf(s.st))
	if err == nil {
		return actx, release, nil
	}
	if aerr, ok := s.storageSlow(err, beforeTx, projectID, testRunID); ok {
		return ctx, nil, aerr
	}
	return ctx, nil, s.internalErrCtx(ctx, projectID, err)
}
