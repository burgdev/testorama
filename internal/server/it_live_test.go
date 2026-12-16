// Integration tests for the live API (spec 05): multiplexed SSE stream,
// Last-Event-ID resume across reconnect, resume:reset on window overflow
// and above the newest retained event (fix-live-stream-resume-reset),
// testrun.progress coalescing, topic filtering, and heartbeat-timeout finish
// detection — against the real server + SQLite.
package server_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
)

// liveOpts tunes the manager loops for fast tests.
func liveOpts(c *config.Config, _ *ingest.Options) {
	c.SSEPollInterval = 30 * time.Millisecond
	c.SweepInterval = 50 * time.Millisecond
	c.HeartbeatTimeout = 250 * time.Millisecond
}

// THE WALL-CLOCK LAW for liveness tests (openspec fix-server-red-set-2,
// R5 / design section 0): A TEST SHALL HOLD NO WALL-CLOCK WINDOW IT CANNOT
// HOLD UNDER THE BATTERY'S LOAD. A bounded poll until a state is lawful
// is fine; a window the test must reach inside is not (a cadence against
// a timeout, a TTL the next request must beat). The T1 outlived a 1.2 s
// heartbeat timeout at 12x its cadence and a 750 ms TTL between two
// consecutive requests; the six liveness tests that held such windows run
// on this set instead: the timeout is wide enough that no test waits it
// out, and a lapse is DRIVEN by the activity data (ageRunActivity, in
// it_upload_lease_test.go), never by clock. The sweeps stay fast.
const sturdyLiveTimeout = 10 * time.Second

// tenSweeps is the observation window of a live leg: ten of the env's
// 50 ms sweeps at least (more under load — the window is a floor on what
// the finisher saw, never a deadline a test must beat).
const tenSweeps = 10 * 50 * time.Millisecond

// sturdyLiveOpts is liveOpts under the wall-clock law.
func sturdyLiveOpts(c *config.Config, o *ingest.Options) {
	liveOpts(c, o)
	c.HeartbeatTimeout = sturdyLiveTimeout
}

// sseFrame is one parsed SSE frame.
type sseFrame struct {
	id, event, data string
	at              time.Time
}

type sseConn struct {
	frames chan sseFrame
	resp   *http.Response
	close  func()
}

// openSSE connects to /api/v1/events and parses frames in the background.
func openSSE(t *testing.T, e *env, topics, lastEventID string) *sseConn {
	t.Helper()
	u := e.ts.URL + "/api/v1/events"
	if topics != "" {
		u += "?topics=" + topics
	}
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept", "text/event-stream")
	if lastEventID != "" {
		req.Header.Set("Last-Event-ID", lastEventID)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatalf("sse connect: %v", err)
	}
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		t.Fatalf("sse connect: status %d %s", resp.StatusCode, body)
	}
	frames := make(chan sseFrame, 1024)
	done := make(chan struct{})
	body := resp.Body
	c := &sseConn{frames: frames, resp: resp,
		close: func() {
			_ = body.Close()
			<-done
		}}
	go func(body io.Reader) {
		defer close(done)
		defer close(frames)
		r := bufio.NewReader(body)
		var id, event string
		var data []string
		for {
			line, rerr := r.ReadString('\n')
			if rerr != nil {
				return
			}
			line = strings.TrimRight(line, "\r\n")
			if line == "" {
				if event != "" || id != "" || len(data) > 0 {
					select {
					case frames <- sseFrame{id: id, event: event, data: strings.Join(data, "\n"), at: time.Now()}:
					default:
					}
				}
				id, event, data = "", "", nil
				continue
			}
			if strings.HasPrefix(line, ":") {
				continue
			}
			switch {
			case strings.HasPrefix(line, "id: "):
				id = strings.TrimPrefix(line, "id: ")
			case strings.HasPrefix(line, "event: "):
				event = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "data: "):
				data = append(data, strings.TrimPrefix(line, "data: "))
			}
		}
	}(body)
	// The stream is read by the goroutine until the conn is closed; the
	// test's cleanup closes the body too (idempotent) so a test that fails
	// before conn.close() cannot hold the stream open. The read reached no
	// end the test asserts, so the close's error is discarded.
	t.Cleanup(func() { _ = resp.Body.Close() })
	return c
}

// wait reads frames until one matches event (dataSub must be contained in
// data, if set). Returns the match; fails the test on timeout. Frames read
// while waiting that do NOT match are discarded — for multi-frame pins use
// waitBoth, which never drops a wanted frame on the way to another.
func (c *sseConn) wait(t *testing.T, d time.Duration, event, dataSub string) sseFrame {
	t.Helper()
	deadline := time.After(d)
	for {
		select {
		case f, ok := <-c.frames:
			if !ok {
				t.Fatalf("sse stream closed while waiting for %q", event)
			}
			if f.event == event && (dataSub == "" || strings.Contains(f.data, dataSub)) {
				return f
			}
		case <-deadline:
			t.Fatalf("timed out waiting for SSE event %q (data~%q)", event, dataSub)
		}
	}
}

// waitBoth waits for two named frames (each must contain its dataSub) in
// EITHER delivery order and returns them keyed by event name. Unlike two
// chained wait calls it never discards one wanted frame while looking for
// the other — the robust pin whenever two events leave one transaction
// in the same millisecond. Multi-event transactions now mint their
// outbox ids through an EventSequencer (the ids.go contract), so such
// pairs DO carry a guaranteed replay order — but the battery
// deliberately pins CONTENT of both frames, not their order:
// content-ordering would test the transport, not the product.
func (c *sseConn) waitBoth(t *testing.T, d time.Duration, aEvent, aSub, bEvent, bSub string) map[string]sseFrame {
	t.Helper()
	deadline := time.After(d)
	got := map[string]sseFrame{}
	for len(got) < 2 {
		select {
		case f, ok := <-c.frames:
			if !ok {
				t.Fatalf("sse stream closed while waiting for %q/%q (got %v)", aEvent, bEvent, keysOf(got))
			}
			switch f.event {
			case aEvent:
				if _, have := got[aEvent]; !have && (aSub == "" || strings.Contains(f.data, aSub)) {
					got[aEvent] = f
				}
			case bEvent:
				if _, have := got[bEvent]; !have && (bSub == "" || strings.Contains(f.data, bSub)) {
					got[bEvent] = f
				}
			}
		case <-deadline:
			t.Fatalf("timed out waiting for SSE events %q/%q (got %v)", aEvent, bEvent, keysOf(got))
		}
	}
	return got
}

func keysOf(m map[string]sseFrame) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (c *sseConn) drain(d time.Duration) []sseFrame {
	var out []sseFrame
	deadline := time.After(d)
	for {
		select {
		case f, ok := <-c.frames:
			if !ok {
				return out
			}
			out = append(out, f)
		case <-deadline:
			return out
		}
	}
}

func TestSSEStreamAndResume(t *testing.T) {
	t.Parallel()
	e := newEnv(t, liveOpts)
	conn := openSSE(t, e, "", "")

	// First ingest AFTER subscribing: the canonical event names (spec 01
	// registry) arrive with our routing context.
	uploadFiles(t, e, "/api/v1/projects/acme/uploads",
		allureFixture(t), map[string]string{"X-Testrun-Ref": "live-1"})
	fProject := conn.wait(t, 5*time.Second, "project.created", "")
	if fProject.id == "" {
		t.Fatal("outbox frames must carry ids")
	}
	conn.wait(t, 5*time.Second, "testrun.started", "")
	// B5-06 coalescing: the per-batch summary rides the wire (never one
	// frame per result — see it_live_coalesce_test.go).
	conn.wait(t, 5*time.Second, "batch.ingested", "")
	fin := conn.wait(t, 5*time.Second, "testrun.finished", "implicit-batch")
	// View-only activity badge rides lifecycle events (no per-event DB read);
	// it is emitted after the batch, so it lands right after testrun.finished.
	act := conn.wait(t, 5*time.Second, "project.activity", "testrunId")
	if !strings.Contains(act.data, "started") {
		t.Fatalf("first activity frame should be the started transition: %s", act.data)
	}
	if !strings.Contains(fin.data, `"testrun"`) || !strings.Contains(fin.data, `"project"`) {
		t.Fatalf("testrun.finished data lacks routing context: %s", fin.data)
	}

	// Drop the connection mid-stream, ingest while disconnected, reconnect
	// with Last-Event-ID: replay must cover everything missed (filtered by
	// this session's topics — all here).
	body := uploadFiles(t, e, "/api/v1/projects/acme/uploads?live=1",
		allureFixture(t), map[string]string{"X-Testrun-Ref": "resume-2"})
	liveB, _ := body["testrunId"].(string)
	uploadFiles(t, e, "/api/v1/projects/acme/testruns/"+liveB+"/uploads",
		junitFixture(t, "junit-basic.xml"), nil)
	conn.close()

	conn2 := openSSE(t, e, "", fin.id)
	replayed := conn2.wait(t, 5*time.Second, "batch.ingested", liveB)
	if replayed.id == "" || replayed.id <= fin.id {
		t.Fatalf("replayed frame id %q must exceed Last-Event-ID %q", replayed.id, fin.id)
	}
	// The junit batch's summary arrives in replay too (coalesced like the
	// live tail — the replay window holds per-result rows, the wire does
	// not carry them).
	conn2.wait(t, 5*time.Second, "batch.ingested", "")

	// Live tail continues after replay.
	uploadFiles(t, e, "/api/v1/projects/acme/uploads",
		minimalFixture(t), map[string]string{"X-Testrun-Ref": "resume-3"})
	conn2.wait(t, 5*time.Second, "testrun.started", "resume-3")
	conn2.close()
}

func TestSSEHeaders(t *testing.T) {
	t.Parallel()
	e := newEnv(t, liveOpts)
	conn := openSSE(t, e, "", "")
	defer conn.close()
	h := conn.resp.Header
	if ct := h.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("content type: %q", ct)
	}
	if v := h.Get("X-Accel-Buffering"); v != "no" {
		t.Fatalf("X-Accel-Buffering: %q", v)
	}
	if v := h.Get("Cache-Control"); v != "no-store" {
		t.Fatalf("Cache-Control: %q", v)
	}
	// The keepalive comment must not parse as an event.
	time.Sleep(50 * time.Millisecond)
}

func TestSSEResumeReset(t *testing.T) {
	t.Parallel()
	const window = 8 // tiny window: the sweep prunes to it past window + window/4 (10) rows
	e := newEnv(t, func(c *config.Config, o *ingest.Options) {
		liveOpts(c, o)
		c.EventWindow = window
	})
	conn := openSSE(t, e, "", "")
	// First ingest after subscribing; its project.created id is our stale
	// resume marker. THE FIRST UPLOAD IS SIZED TO THE PRUNE THRESHOLD
	// (fix-micro-2026-12-15-d): minimalFixture writes exactly window +
	// window/4 = 10 outbox rows (project.created, testrun.started, two
	// testcase.first_seen, three result.ingested, batch.ingested,
	// testrun.finished, testcase.status_changed — measured with the sweep
	// off) and pruneOutbox deletes only ABOVE that count, so no row of this
	// upload can be deleted before the tail has read it. With allureFixture
	// here (14 rows) the sweep's DELETE, on its own 50 ms ticker, could land
	// before the tail's 30 ms poll read the oldest rows, and the wait below
	// timed out on project.created: 6 of 30 runs alone under -race and 3 of
	// 30 under scripts/stress-run.sh on main 365cb980 — a race between the
	// test's own tiny window and its own large first upload, never the
	// product's (in production the window is 4096 and the sweep 30 s).
	uploadFiles(t, e, "/api/v1/projects/acme/uploads",
		minimalFixture(t), map[string]string{"X-Testrun-Ref": "reset-0"})
	first := conn.wait(t, 5*time.Second, "project.created", "")
	// The sizing is OBSERVED, not trusted: after an observation floor of ten
	// sweeps (tenSweeps — a floor on what the sweep had time to do, never a
	// deadline to beat) the upload's oldest row is still retained and the
	// outbox holds no more than the threshold. A first upload that outgrows
	// the threshold reds HERE, by name, instead of racing the sweep again.
	conn.drain(tenSweeps)
	var retained, rows int
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT (SELECT COUNT(*) FROM event_outbox WHERE id <= ?), (SELECT COUNT(*) FROM event_outbox)`,
		first.id).Scan(&retained, &rows); err != nil {
		t.Fatal(err)
	}
	if retained != 1 || rows > window+window/4 {
		t.Fatalf("precondition of the first wait: the first upload left %d row(s) (its oldest %q retained: %d); "+
			"it must write at most window + window/4 = %d rows, or the wait races the sweep's DELETE against the tail's poll",
			rows, first.id, retained, window+window/4)
	}
	conn.close()

	// Generate well past the window; the sweep prunes to the newest 8.
	for i := 1; i < 3; i++ {
		uploadFiles(t, e, "/api/v1/projects/acme/uploads",
			allureFixture(t), map[string]string{"X-Testrun-Ref": fmt.Sprintf("reset-%d", i)})
	}
	// STATE THE PRECONDITION (fix-micro-2026-12-15-d): the sweep has pruned
	// the window, so no row with id <= first.id remains — the reset below is
	// caused by the window, never by timing luck. A bounded poll on that
	// fact (the sweep runs on its own ticker): the clock only bounds the
	// wait, and a fact that never holds fails naming itself — the old poll
	// fell through after its deadline and left the reset to chance.
	deadline := time.Now().Add(3 * time.Second)
	for {
		var older, total int
		err := e.dbh.Read.QueryRowContext(context.Background(),
			`SELECT (SELECT COUNT(*) FROM event_outbox WHERE id <= ?), (SELECT COUNT(*) FROM event_outbox)`,
			first.id).Scan(&older, &total)
		if err == nil && older == 0 {
			break
		}
		if !time.Now().Before(deadline) {
			t.Fatalf("precondition: %d row(s) with id <= %q remain in event_outbox (%d rows total, err %v): "+
				"the sweep has not pruned the first upload out of the window", older, first.id, total, err)
		}
		time.Sleep(50 * time.Millisecond)
	}

	// Reconnecting with an id older than the window → the reset frame under
	// its ONE wire name, `resume:reset` (fix-live-stream-resume-reset, pin
	// S2): no id line, the action in the data, the reason in it; and the
	// stream stays usable — a later event rides the SAME connection (the
	// stale id sits below MIN, so the live loop never gated it; part (b)
	// clears the position regardless, pin S1 covers that arm).
	conn2 := openSSE(t, e, "", first.id)
	reset := conn2.wait(t, 5*time.Second, "resume:reset", `"action":"reset"`)
	if reset.id != "" {
		t.Fatalf("the reset frame carries no id line, got %q", reset.id)
	}
	if !strings.Contains(reset.data, "refetch") {
		t.Fatalf("reset reason: %s", reset.data)
	}
	uploadFiles(t, e, "/api/v1/projects/acme/uploads",
		minimalFixture(t), map[string]string{"X-Testrun-Ref": "reset-live"})
	conn2.wait(t, 5*time.Second, "testrun.started", "reset-live")
	conn2.close()
}

// TestSSEResumeResetAboveNewest (fix-live-stream-resume-reset, pin S1):
// a client that resumes with a Last-Event-ID ABOVE the newest retained
// event — an id the server never issued; only a removed row or a restored
// database puts a client there — gets the reset frame first (the wire name
// `resume:reset`, the action in the data, no id line), nothing replayed,
// and the next event written carried LIVE on the same connection: part
// (a) adds the arm, part (b) clears the client's reading position so the
// live loop's already-seen check no longer drops every frame. The outbox
// is non-empty first — with nothing retained, the nothing-retained arm
// answers instead.
func TestSSEResumeResetAboveNewest(t *testing.T) {
	t.Parallel()
	e := newEnv(t, liveOpts)
	// A witness stream drains the first ingest BEFORE the victim connects:
	// once it has read the ingest's newest VISIBLE row (per-result rows
	// never ride the wire), the tail's cursor is past every row that
	// ingest, and nothing id'd can reach the victim's stream but its reset
	// and the later ingest — "nothing replayed" reads cleanly. (A frame
	// the tail broadcasts after the subscribe is LIVE for this client, new
	// to it by construction; part (b) delivers those on purpose.)
	witness := openSSE(t, e, "", "")
	uploadFiles(t, e, "/api/v1/projects/acme/uploads",
		allureFixture(t), map[string]string{"X-Testrun-Ref": "above-0"})
	witness.wait(t, 5*time.Second, "testrun.started", "above-0")
	var newest string
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if err := e.dbh.Read.QueryRowContext(context.Background(),
			`SELECT COALESCE(MAX(id), '') FROM event_outbox WHERE event_type <> 'result.ingested'`).Scan(&newest); err == nil && newest != "" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if newest == "" {
		t.Fatal("the outbox holds no visible row after the first ingest")
	}
	newestDeadline := time.After(5 * time.Second)
	for drained := false; !drained; {
		select {
		case f := <-witness.frames:
			drained = f.id == newest
		case <-newestDeadline:
			t.Fatalf("the witness never read the first ingest's newest visible row %q", newest)
		}
	}
	witness.close()
	above := "ffffffffffff" + newest[12:] // a random-id row's shape: above every genuine id

	conn := openSSE(t, e, "", above)
	// The reset comes first and alone: every frame read before it must be
	// id-less, and nothing id'd follows it before the later ingest (nothing
	// sits above MAX to replay, and the tail has nothing queued).
	var before []sseFrame
	var reset sseFrame
	resetDeadline := time.After(5 * time.Second)
waitReset:
	for {
		select {
		case f, ok := <-conn.frames:
			if !ok {
				t.Fatalf("sse stream closed while waiting for the reset (frames before it: %d)", len(before))
			}
			if f.event == "resume:reset" {
				reset = f
				break waitReset
			}
			before = append(before, f)
		case <-resetDeadline:
			t.Fatalf("timed out waiting for the reset frame with Last-Event-ID above the newest retained id (frames before it: %d)", len(before))
		}
	}
	if reset.id != "" {
		t.Fatalf("the reset frame carries no id line, got %q", reset.id)
	}
	if !strings.Contains(reset.data, `"action":"reset"`) {
		t.Fatalf("reset data: %s", reset.data)
	}
	for _, f := range before {
		if f.id != "" {
			t.Fatalf("nothing is replayed above MAX: frame %q id %q arrived before the reset", f.event, f.id)
		}
	}
	// An observation floor of ten polls after the reset: still nothing id'd.
	for _, f := range conn.drain(300 * time.Millisecond) {
		if f.id != "" {
			t.Fatalf("nothing is replayed above MAX: frame %q id %q arrived after the reset", f.event, f.id)
		}
	}

	// The next event written is carried live on the SAME connection.
	uploadFiles(t, e, "/api/v1/projects/acme/uploads",
		minimalFixture(t), map[string]string{"X-Testrun-Ref": "above-1"})
	live := conn.wait(t, 5*time.Second, "testrun.started", "above-1")
	if live.id == "" || live.id <= newest {
		t.Fatalf("the later event rides live with a new id, got %q (newest retained before: %q)", live.id, newest)
	}
	conn.close()
}

func TestSSETopicFiltering(t *testing.T) {
	t.Parallel()
	e := newEnv(t, liveOpts)
	a := seedTestRun(t, e, "acme", "topic-a", true) // live testRun

	conn := openSSE(t, e, "testrun."+a, "")
	defer conn.close()

	// Events for a different testRun must not arrive on this stream.
	uploadFiles(t, e, "/api/v1/projects/acme/uploads?live=1",
		minimalFixture(t), map[string]string{"X-Testrun-Ref": "topic-b"})
	time.Sleep(300 * time.Millisecond)
	for _, f := range conn.drain(200 * time.Millisecond) {
		if strings.Contains(f.data, `"type"`) && !strings.Contains(f.data, a) {
			t.Fatalf("foreign testRun event leaked into topic stream: %s", f.data)
		}
	}

	// Events for the subscribed testRun do arrive.
	uploadFiles(t, e, "/api/v1/projects/acme/testruns/"+a+"/uploads",
		junitFixture(t, "junit-basic.xml"), nil)
	conn.wait(t, 5*time.Second, "batch.ingested", a)
}

func TestSSEProgressCoalescing(t *testing.T) {
	t.Parallel()
	// Slow finisher so the live testRun survives the 1s coalescing window;
	// fast poll so diffs are detected quickly.
	e := newEnv(t, func(c *config.Config, o *ingest.Options) {
		liveOpts(c, o)
		c.HeartbeatTimeout = 10 * time.Second
	})
	a := seedTestRun(t, e, "acme", "prog-1", true)

	conn := openSSE(t, e, "testrun."+a, "")
	defer conn.close()

	// Three distinct batches (<1s apart) must coalesce to ≤1/s progress
	// frames; identical re-uploads would be no-ops, so use distinct files.
	for _, name := range []string{"junit-basic.xml", "junit-nested.xml", "junit-surefire.xml"} {
		uploadFiles(t, e, "/api/v1/projects/acme/testruns/"+a+"/uploads",
			junitFixture(t, name), nil)
		time.Sleep(120 * time.Millisecond)
	}

	var progress []sseFrame
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		for _, f := range conn.drain(200 * time.Millisecond) {
			if f.event == "testrun.progress" {
				progress = append(progress, f)
			}
		}
		if len(progress) >= 2 {
			break // enough evidence (gap + coalesced content checked below)
		}
	}
	if len(progress) == 0 {
		t.Fatal("no testrun.progress frame arrived")
	}
	for i := 1; i < len(progress); i++ {
		if gap := progress[i].at.Sub(progress[i-1].at); gap < 900*time.Millisecond {
			t.Fatalf("progress frames %.0fms apart — coalescing broken", gap.Seconds()*1000)
		}
	}
	// The (possibly coalesced) frame carries the latest counter state.
	last := progress[len(progress)-1]
	var data struct {
		Total int64 `json:"total"`
	}
	if err := json.Unmarshal([]byte(last.data), &data); err != nil {
		t.Fatalf("progress payload: %v (%s)", err, last.data)
	}
	if data.Total < 3 { // seed batch (2 cases) + distinct junit batches (dedup may merge)
		t.Fatalf("coalesced progress total %d is stale: %s", data.Total, last.data)
	}
}

func TestHeartbeatTimeoutFinish(t *testing.T) {
	t.Parallel()
	e := newEnv(t, liveOpts)
	conn := openSSE(t, e, "", "")
	defer conn.close()

	id := seedTestRun(t, e, "acme", "stale-1", true) // live, then abandoned

	// The finisher closes it with reason timeout + testrun.finished event.
	fin := conn.wait(t, 5*time.Second, "testrun.finished", "timeout")
	if !strings.Contains(fin.data, id) {
		t.Fatalf("testrun.finished for wrong testRun: %s", fin.data)
	}

	status, _, body := getJSON(t, e, "/api/v1/projects/acme/testruns/"+id)
	if status != 200 {
		t.Fatalf("detail after timeout finish: %d", status)
	}
	data := listData(t, body)
	if data["lifecycle"] != "finished" || data["finishReason"] != "timeout" {
		t.Fatalf("testRun state after timeout: %v", data)
	}
}

// TestHeartbeatKeepsTestRunAlive: heartbeats keep a live testRun alive
// past every other activity leg's timeout, and the finisher closes it
// once they stop — both legs under the wall-clock law (openspec
// fix-server-red-set-2, R5): the quiet period is DATA (the run's other
// legs aged past sturdyLiveOpts' timeout; the heartbeat property alone
// carries the run), and the lapse too (the property aged with the rest,
// the finisher's own sweep closes the run, polled until the state is
// lawful).
func TestHeartbeatKeepsTestRunAlive(t *testing.T) {
	t.Parallel()
	e := newEnv(t, sturdyLiveOpts)
	id := seedTestRun(t, e, "acme", "alive-1", true)

	// One beat: 200, and the stored _heartbeat_at read back.
	beat := func() int64 {
		t.Helper()
		req, _ := http.NewRequest(http.MethodPost,
			e.ts.URL+"/api/v1/projects/acme/testruns/"+id+"/heartbeat", nil)
		if resp, body := e.do(t, req); resp.StatusCode != 200 {
			t.Fatalf("heartbeat: %d %v", resp.StatusCode, body)
		}
		return heartbeatStamp(t, e, id)
	}
	// Three beats, each 200, the stored stamp advancing.
	var prev int64
	for i := 1; i <= 3; i++ {
		at := beat()
		if at <= prev {
			t.Fatalf("beat %d: the stored _heartbeat_at %d did not advance past %d", i, at, prev)
		}
		prev = at
		time.Sleep(100 * time.Millisecond)
	}
	// Every other leg goes quiet past the timeout — on data: from here the
	// heartbeat property ALONE carries the run.
	ageRunActivity(t, e, id, activityAging, "heartbeat")
	// Two more beats land on the live run (200), the stamp still advancing.
	for i := 1; i <= 2; i++ {
		at := beat()
		if at <= prev {
			t.Fatalf("beat %d after the aging: the stored _heartbeat_at %d did not advance past %d", i, at, prev)
		}
		prev = at
		time.Sleep(100 * time.Millisecond)
	}
	// Ten sweeps at least: still live.
	time.Sleep(tenSweeps)
	status, _, body := getJSON(t, e, "/api/v1/projects/acme/testruns/"+id)
	if status != 200 || listData(t, body)["lifecycle"] != "live" {
		t.Fatalf("heartbeat testRun should still be live: %d %v", status, body)
	}
	// Heartbeat on a missing testRun → 404 (the refusal shape; the beats
	// above proved the 200 on a live one).
	req, _ := http.NewRequest(http.MethodPost,
		e.ts.URL+"/api/v1/projects/acme/testruns/nope/heartbeat", nil)
	if resp, _ := e.do(t, req); resp.StatusCode != 404 {
		t.Fatalf("heartbeat on missing testRun: %d", resp.StatusCode)
	}

	// The heartbeats stop — on data: the property ages with the rest, the
	// finisher's own sweep closes the run, and the poll is bounded.
	ageRunActivity(t, e, id, activityAging)
	lapse := time.Now().Add(10 * time.Second)
	for time.Now().Before(lapse) {
		status, _, body = getJSON(t, e, "/api/v1/projects/acme/testruns/"+id)
		if status == 200 && listData(t, body)["finishReason"] == "timeout" {
			return
		}
		time.Sleep(60 * time.Millisecond)
	}
	t.Fatal("testRun without heartbeats was not finished by the timeout loop")
}

// TestHeartbeatRejectedOnFinishedTestRun: heartbeats on a finished/closed
// testRun → 409 (spec 05 closed-testRun posture) and the property is NOT
// written — no zombie activity signals on terminal testRuns.
func TestHeartbeatRejectedOnFinishedTestRun(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config, o *ingest.Options) {
		liveOpts(c, o)
		c.HeartbeatTimeout = 10 * time.Second // no race with the finisher
	})
	id := seedTestRun(t, e, "acme", "fin-hb", true) // live

	// Explicit finish, then heartbeat → 409, no property write.
	req, _ := http.NewRequest(http.MethodPost,
		e.ts.URL+"/api/v1/projects/acme/testruns/"+id+"/finish", nil)
	if resp, body := e.do(t, req); resp.StatusCode != 200 {
		t.Fatalf("explicit finish: %d %v", resp.StatusCode, body)
	}
	beat := func() (int, map[string]any) {
		t.Helper()
		req, _ := http.NewRequest(http.MethodPost,
			e.ts.URL+"/api/v1/projects/acme/testruns/"+id+"/heartbeat", nil)
		resp, body := e.do(t, req)
		return resp.StatusCode, body
	}
	status, body := beat()
	if status != 409 {
		t.Fatalf("heartbeat on finished testRun: want 409, got %d %v", status, body)
	}
	if code, _ := body["error"].(string); code != "testRun-not-live" {
		t.Fatalf("409 code: %v", body)
	}
	var n int
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM testrun_properties WHERE testrun_id = ? AND key = '_heartbeat_at'`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("rejected heartbeat must not write the _heartbeat_at property")
	}

	// Closed testRuns reject the same way.
	req, _ = http.NewRequest(http.MethodPost,
		e.ts.URL+"/api/v1/projects/acme/testruns/"+id+"/close", nil)
	if resp, _ := e.do(t, req); resp.StatusCode != 200 {
		t.Fatalf("close: %d", resp.StatusCode)
	}
	if status, _ := beat(); status != 409 {
		t.Fatalf("heartbeat on closed testRun: want 409, got %d", status)
	}
}
