// sse.go — the TUI's live lane: a client for the server's multiplexed
// SSE stream (GET /api/v1/events — the exact endpoint the web live store
// consumes, spec 05): topic-scoped subscribe, Last-Event-ID resume,
// resume:reset handling (window overflow ⇒ refetch state), comment
// pings ignored, exponential reconnect with the web store's cadence.
//
// The reader owns ONE goroutine and reports through a channel; the
// Bubble Tea model bridges it via a waiting command (listenSSE), so all
// state mutation stays on the Update loop (the ELM law).
package tui

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// sseKind tags one channel message: a decoded frame or a status change.
type sseKind int

const (
	sseFrame sseKind = iota
	sseStatus
)

// sseMsg is what crosses the channel into the model.
type sseMsg struct {
	kind   sseKind
	status string // connecting | live | reconnecting

	// frame payload (kind == sseFrame)
	id      string
	event   string
	payload ssePayload
}

// ssePayload is the union of every event shape the dashboard consumes:
// routing fields are merged into the data by the server (testrun,
// project, type), lifecycle events carry ref/title or verdict/counters,
// result.ingested carries the result identity, testrun.progress carries
// flattened counters.
type ssePayload struct {
	TestRun     string `json:"testrun"`
	ExternalRef string `json:"externalRef"`
	Title       string `json:"title"`

	ResultID string `json:"resultId"`
	CaseID   string `json:"caseId"`
	Name     string `json:"name"`
	Status   string `json:"status"`

	Reason  string `json:"reason"`
	Verdict string `json:"verdict"`
	// Counters reads testrun.finished's nested {"counters": {…}} object.
	Counters *Counts `json:"counters"`

	// progress fields (flattened in the frame data)
	Seq     int64 `json:"seq"`
	Passed  int64 `json:"passed"`
	Failed  int64 `json:"failed"`
	Broken  int64 `json:"broken"`
	Skipped int64 `json:"skipped"`
	Unknown int64 `json:"unknown"`
	Total   int64 `json:"total"`
}

// progressCounts lifts a testrun.progress frame's flattened counters
// into the Counts shape (progress frames have no flaky/known split —
// those refresh at the next list fetch).
func (p ssePayload) progressCounts() Counts {
	return Counts{Passed: p.Passed, Failed: p.Failed, Broken: p.Broken,
		Skipped: p.Skipped, Unknown: p.Unknown, Total: p.Total}
}

// resumeReset is the SSE event name for window-overflow resume.
const resumeReset = "resume:reset"

// sseReader streams one server's events into out until ctx is canceled.
type sseReader struct {
	base    string // server origin
	project string // topic scope: project.<id>
	apiKey  string
	out     chan<- sseMsg

	// lastID is the resume cursor (Last-Event-ID header). Guarded by the
	// single reader goroutine; reset on resume:reset.
	lastID string

	// live marks whether the CURRENT connection reached live (frames
	// flowed). Guarded by the single reader goroutine; run() consumes it
	// to reset the backoff ladder after a healthy connection.
	live bool

	// refetch signals a resume:reset (the model must refetch state — the
	// stream gap predates the retained event window).
	refetch chan struct{}
}

// newSSEReader builds the reader; run() owns its lifecycle.
func newSSEReader(base, project, apiKey string, out chan<- sseMsg) *sseReader {
	return &sseReader{
		base:    strings.TrimRight(base, "/"),
		project: project,
		apiKey:  apiKey,
		out:     out,
		refetch: make(chan struct{}, 1),
	}
}

// sseManager owns the reader lifecycle across PROJECT SWITCHES: one
// stable channel pair (frames + refetch signal) that survives reader
// restarts, so the model's parked bridge goroutines stay valid when
// :projects re-roots the session. Not safe for concurrent use — the
// model drives it on the Update loop only.
type sseManager struct {
	base, apiKey string
	project      string
	out          chan sseMsg
	refetch      chan struct{}
	cancel       context.CancelFunc
	stopped      bool
}

func newSSEManager(base, apiKey, project string) *sseManager {
	return &sseManager{
		base: base, apiKey: apiKey, project: project,
		out:     make(chan sseMsg, 64),
		refetch: make(chan struct{}, 1),
	}
}

// start spawns the first reader (idempotent).
func (m *sseManager) start() {
	if m.cancel != nil || m.stopped {
		return
	}
	m.spawn()
}

func (m *sseManager) spawn() {
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	rd := newSSEReader(m.base, m.project, m.apiKey, m.out)
	// reportPanic degrades a crashed lane instead of killing the
	// program: the status bar tells the truth, the crash log carries
	// the panic (crash.go — the bug-3 law).
	reportPanic := func(where string) func(r interface{}) {
		return func(r interface{}) {
			select {
			case m.out <- sseMsg{kind: sseStatus, status: "error: " + where + " crashed — " + fmt.Sprint(r)}:
			default: // the consumer is gone; the log already has it
			}
		}
	}
	// The reader's refetch signal crosses into the manager's shared
	// channel: a small forwarder goroutine per reader, parked until the
	// reader signals or its context dies (switch/stop reaps it).
	go func() {
		defer recoverCrash("sse refetch forwarder", reportPanic("sse forwarder"))
		sig := rd.Refetch()
		for {
			select {
			case <-ctx.Done():
				return
			case <-sig:
				select {
				case m.refetch <- struct{}{}:
				default:
				}
			}
		}
	}()
	go func() {
		defer recoverCrash("sse reader", reportPanic("sse reader"))
		rd.run(ctx)
	}()
}

// switchProject cancels the current reader and starts one scoped to the
// new project (the channel pair stays — bridges keep working).
func (m *sseManager) switchProject(project string) {
	if m.project == project && m.cancel != nil {
		return
	}
	m.project = project
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	if !m.stopped {
		m.spawn()
	}
}

// stop tears everything down (Run's defer).
func (m *sseManager) stop() {
	m.stopped = true
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
}

// Refetch exposes the resume:reset signal to the model bridge.
func (r *sseReader) Refetch() <-chan struct{} { return r.refetch }

const (
	sseBackoffBase = 300 * time.Millisecond
	sseBackoffMax  = 4 * time.Second
	sseReadCap     = 1 << 20 // 1 MiB max SSE line (frames are small; a cap, not a target)
)

// run drives connect → stream → reconnect until ctx dies. Status changes
// precede every phase so the status bar always tells the truth.
func (r *sseReader) run(ctx context.Context) {
	// send is the only way out: ctx-aware so a stopped consumer (the
	// program exited) can never leave the reader blocked on a full
	// channel — it observes the cancel and returns.
	send := func(msg sseMsg) bool {
		select {
		case r.out <- msg:
			return true
		case <-ctx.Done():
			return false
		}
	}
	backoff := sseBackoffBase
	for {
		if !send(sseMsg{kind: sseStatus, status: "connecting"}) {
			return
		}
		err := r.stream(ctx, send)
		if ctx.Err() != nil {
			return
		}
		// A connection that reached live was healthy: its drop is a FRESH
		// outage, not a continuation of a broken one — restart the backoff
		// ladder (otherwise a stream that lived for hours would reconnect
		// at the escalated wait forever).
		if r.live {
			backoff = sseBackoffBase
		}
		r.live = false
		if err == nil {
			err = errors.New("stream closed")
		}
		// Auth/config errors never heal by retrying — surface and stop.
		var aeErr *apiErrStatus
		if errors.As(err, &aeErr) && !aeErr.retryable {
			send(sseMsg{kind: sseStatus, status: "error: " + err.Error()})
			return
		}
		if !send(sseMsg{kind: sseStatus, status: "reconnecting"}) {
			return
		}
		wait := backoff + time.Duration(rand.Int63n(int64(200*time.Millisecond))) //nolint:gosec // G404: a reconnect backoff's jitter: spread over the window is all it does, unpredictability is never wanted (math/rand is fine) (fix-lint-gosec, R-LG-8)
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		backoff *= 2
		if backoff > sseBackoffMax {
			backoff = sseBackoffMax
		}
	}
}

// apiErrStatus carries the HTTP status of a failed stream open so run()
// can classify it (4xx except 429 = stop; the spec 02 retry law).
type apiErrStatus struct {
	status    int
	retryable bool
}

func (e *apiErrStatus) Error() string { return "events HTTP " + itoa(e.status) }

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// stream opens one SSE connection and dispatches frames until it dies.
// It returns nil on clean EOF (server closed — reconnect with resume),
// the context error when canceled, or the open/stream failure. send is
// run's ctx-aware channel send.
func (r *sseReader) stream(ctx context.Context, send func(sseMsg) bool) error {
	u := r.base + "/api/v1/events?topics=" + url.QueryEscape("project."+r.project)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "text/event-stream")
	if r.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+r.apiKey)
	}
	if r.lastID != "" {
		req.Header.Set("Last-Event-ID", r.lastID)
	}
	// NO timeout on the client (server pings every 15s keep it healthy);
	// ctx cancellation owns the lifecycle. The shared apiclient.Client's
	// per-request timeout would kill idle-but-healthy streams, so the
	// reader carries its own transport.
	hc := &http.Client{}
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		// Drain what's buffered (connection reuse) then close.
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
	}()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		retryable := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500
		return &apiErrStatus{status: resp.StatusCode, retryable: retryable}
	}
	if !send(sseMsg{kind: sseStatus, status: "live"}) {
		return ctx.Err()
	}
	r.live = true

	br := bufio.NewReaderSize(resp.Body, 16*1024)
	var event, data strings.Builder
	var id string
	dispatch := func() {
		defer func() { event.Reset(); data.Reset(); id = "" }()
		name := strings.TrimSpace(event.String())
		body := data.String()
		if name == "" && body == "" {
			return
		}
		if name == resumeReset {
			// Window overflow: the gap predates the outbox retention —
			// drop the cursor, refetch state, keep streaming.
			r.lastID = ""
			select {
			case r.refetch <- struct{}{}:
			default:
			}
			return
		}
		if id != "" {
			r.lastID = id
		}
		var p ssePayload
		if err := json.Unmarshal([]byte(body), &p); err != nil && body != "" {
			return // malformed frame: skip, the reconnect path re-syncs
		}
		if !send(sseMsg{kind: sseFrame, id: id, event: name, payload: p}) {
			return
		}
	}
	for {
		line, err := br.ReadString('\n')
		if len(line) > sseReadCap {
			return errors.New("sse line exceeds cap")
		}
		if line != "" {
			trimmed := strings.TrimRight(line, "\r\n")
			switch {
			case trimmed == "":
				dispatch() // blank line terminates one frame
			case strings.HasPrefix(trimmed, ":"):
				// comment (": connected", ": ping") — keepalive, ignored
			case strings.HasPrefix(trimmed, "event:"):
				event.WriteString(strings.TrimSpace(strings.TrimPrefix(trimmed, "event:")))
			case strings.HasPrefix(trimmed, "data:"):
				if data.Len() > 0 {
					data.WriteByte('\n')
				}
				data.WriteString(strings.TrimPrefix(strings.TrimRight(trimmed[5:], " \t"), " "))
			case strings.HasPrefix(trimmed, "id:"):
				id = strings.TrimSpace(strings.TrimPrefix(trimmed, "id:"))
			}
		}
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err == io.EOF {
				// A server that ends mid-frame still delivered its lines —
				// dispatch the tail before the reconnect takes over.
				dispatch()
				return nil // clean close: reconnect with Last-Event-ID
			}
			return err
		}
	}
}
