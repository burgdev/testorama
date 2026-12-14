// Upload lease — the CLI side of the uploader handshake (openspec
// add-upload-lease). The lanes resolve their run first (resolveTestRun),
// then begin the lease; while the session runs, a side keeper refreshes
// it so arbitrarily long quiet phases (remote fetch, zip build, pauses
// between batches longer than every server timeout) keep the run
// honestly "uploading"; the lane's explicit finish closes the session
// and the lease goes with it (a finished run is not live, so nothing
// needs to be "released" — Close just stops the keeper).
//
// DEGRADATION LAW: the handshake is additive. A server without the
// endpoint (older deployment, 404), a run the finisher already lapsed
// (409), or any transient failure of the BEGIN itself answers a nil
// lease and the lane runs exactly as before (implicit finish on the
// last batch) — the handshake never fails an otherwise-successful
// upload.
package commands

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// uploadLease is one armed lease session. The zero value is inert; a
// nil *uploadLease is the degraded (leaseless) mode and every method
// tolerates it, so lanes thread one pointer with no mode branches.
type uploadLease struct {
	cl      *client
	project string
	runID   string
	grace   time.Duration // the server's own window (from the begin response)
	stop    chan struct{}
	done    chan struct{}
}

// leaseRefresh parses the server's grace into the keeper cadence:
// grace/3 (three missed beats before the lease reads cold), clamped to
// [1s, 60s] — the floor keeps tiny test windows honest, the cap keeps
// production (15m grace → 5m/3) from ever going quiet longer than a
// minute.
func leaseRefreshInterval(grace time.Duration) time.Duration {
	if grace <= 0 {
		return 0 // unknown window: no keeper (batches still refresh)
	}
	d := grace / 3
	if d < time.Second {
		d = time.Second
	}
	if d > time.Minute {
		d = time.Minute
	}
	return d
}

// leaseKeeperInterval resolves the keeper cadence: the server's grace/3
// (clamped by leaseRefreshInterval), overridable by
// TESTORAMA_UPLOAD_LEASE_HEARTBEAT ("0" disables the side keeper — the
// per-batch header refresh remains; the env mirrors TESTORAMA_TUS_
// HEARTBEAT's shape so liveness e2es can drive it). Returns (cadence,
// enabled).
func leaseKeeperInterval(grace time.Duration) (time.Duration, bool) {
	if v := strings.TrimSpace(os.Getenv("TESTORAMA_UPLOAD_LEASE_HEARTBEAT")); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			if d <= 0 {
				return 0, false
			}
			return d, true
		}
	}
	d := leaseRefreshInterval(grace)
	return d, d > 0
}

// uploadLeaseDisabled reports the operator escape hatch: TESTORAMA_UPLOAD_LEASE=0
// (|false|off) skips the whole handshake — no begin, no header, no
// keeper — exactly the pre-lease CLI behavior against servers (or
// proxies) that misbehave under it. The liveness e2e's control arm
// drives the same shape: the old-client regression lane.
func uploadLeaseDisabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("TESTORAMA_UPLOAD_LEASE"))) {
	case "0", "false", "off":
		return true
	}
	return false
}

// beginUploadLease arms a lease session on an already-resolved run.
// Returns (nil, nil) on every degradation shape — callers proceed
// leaseless, never fail. Retryless by design: the begin is one cheap
// POST whose loss only costs the badge, and the lane's first batch
// would open the lease anyway through its header.
func beginUploadLease(ctx context.Context, cl *client, project, runID string, note func(format string, a ...any)) (*uploadLease, error) {
	if uploadLeaseDisabled() {
		note("upload lease disabled (TESTORAMA_UPLOAD_LEASE) — running the classic lane")
		return nil, nil
	}
	var out struct {
		Data struct {
			LeaseRefreshedAt int64 `json:"leaseRefreshedAt"`
			GraceMs          int64 `json:"graceMs"`
		} `json:"data"`
	}
	path := "/api/v1/projects/" + url.PathEscape(project) +
		"/testruns/" + url.PathEscape(runID) + "/upload-lease"
	if err := cl.CallBytes(ctx, http.MethodPost, path, "", nil, &out, nil); err != nil {
		var ae *apiError
		if errors.As(err, &ae) {
			switch ae.Status {
			case http.StatusNotFound:
				note("upload lease unsupported by this server — continuing without the handshake")
			case http.StatusConflict:
				// The finisher already lapsed the run (a --resume pointed
				// at an old session): batches land as stragglers, the
				// explicit finish is idempotent. Honest, not a failure.
				note("upload lease refused (testRun not live) — continuing as a leaseless upload")
			default:
				note("upload lease begin failed (%v) — continuing without the handshake", err)
			}
		} else {
			note("upload lease begin failed (%v) — continuing without the handshake", err)
		}
		return nil, nil
	}
	l := &uploadLease{cl: cl, project: project, runID: runID,
		grace: time.Duration(out.Data.GraceMs) * time.Millisecond,
		stop:  make(chan struct{}), done: make(chan struct{})}
	note("upload lease begun (grace %s) — the testRun reads uploading for the session", l.grace)
	go l.keep(ctx)
	return l, nil
}

// keep is the side refresh loop: one POST per interval through the whole
// session (fetch, zip, between batches — the phases with no batch to
// carry the refresh). Failures are noted and retried on the next tick —
// a lost refresh costs nothing until a full grace passes, and any
// landing batch re-warms the lease with its header.
func (l *uploadLease) keep(ctx context.Context) {
	defer close(l.done)
	d, enabled := leaseKeeperInterval(l.grace)
	if !enabled {
		return
	}
	tk := time.NewTicker(d)
	defer tk.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-l.stop: // the session closed (finish landed)
			return
		case <-tk.C:
			path := "/api/v1/projects/" + url.PathEscape(l.project) +
				"/testruns/" + url.PathEscape(l.runID) + "/upload-lease"
			_ = l.cl.CallBytes(ctx, http.MethodPost, path, "", nil, nil, nil)
		}
	}
}

// Close stops the keeper and joins it (nil-safe). Idempotent.
func (l *uploadLease) Close() {
	if l == nil {
		return
	}
	select {
	case <-l.stop:
	default:
		close(l.stop)
	}
	<-l.done
}

// leaseHeader is the per-batch refresh: the header map handed to the
// batch POST when a session is armed (nil-safe — a degraded lane sends
// no header and the server never opens a lease for it).
func (l *uploadLease) batchHeaders() map[string]string {
	if l == nil {
		return nil
	}
	return map[string]string{"X-Testrun-Lease": "1"}
}

// finishRunView closes a lease session with the explicit finish and
// returns the finished view (the lanes print from it — output parity
// with the implicit finish it replaces: same lifecycle word, same
// post-finish counters). A 409 (closed or already finished) answers
// the fallback view: the lifecycle is complete, nothing to redo.
// Shared by the batch lane and the URL stream lane's close.
func finishRunView(ctx context.Context, cl *client, project, runID string, executor map[string]any, fallback testRunView) (testRunView, error) {
	fbody, _ := json.Marshal(map[string]any{"executor": executor})
	var fin testRunView
	if err := Retry(ctx, 5, time.Second, func() error {
		return cl.CallBytes(ctx, http.MethodPost,
			"/api/v1/projects/"+url.PathEscape(project)+
				"/testruns/"+url.PathEscape(runID)+"/finish",
			"application/json", fbody, &fin, nil)
	}); err != nil {
		var ae *apiError
		if errors.As(err, &ae) && ae.Status == http.StatusConflict {
			return fallback, nil // closed or already-finished: complete
		}
		return fin, err
	}
	return fin, nil
}
