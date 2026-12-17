// tus_e2e_test.go — real-server e2e for the tus client slice (openspec
// add-tus-uploads, task 1.3): threshold routing across the upload, watch
// and run lanes (via:tus vs via:batch events, blob + attachment row +
// SSE attachment.stored), threshold=0 forcing the batch lane, and the
// mid-upload SIGKILL → restart resume — offset evidence from the resumed
// event, the server's staging bytes, and a byte-counting throttling proxy
// (no full re-upload).
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"github.com/burgdev/testorama/internal/commands"
	"github.com/burgdev/testorama/internal/testutil/wait"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// tusVideoFixture writes one result JSON declaring a big attachment plus
// the attachment itself (incompressible random bytes — real video shape).
func tusVideoFixture(t *testing.T, dir, videoName string, size int64) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "00-video-result.json"), []byte(fmt.Sprintf(
		`{"name":"records the session","fullName":"Video.session","status":"passed",
		  "start":1767139200000,"stop":1767139202000,
		  "attachments":[{"name":"session video","source":%q,"type":"video/mp4"}]}`,
		videoName)), 0o600); err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewSource(42)) //nolint:gosec // fixture bytes, not crypto
	buf := make([]byte, 1<<20)
	f, err := os.Create(filepath.Join(dir, videoName)) //nolint:gosec // G304: the test's own path, a child of t.TempDir() under the constant video name (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	var written int64
	for written < size {
		n := len(buf)
		if rem := size - written; rem < int64(n) {
			n = int(rem)
		}
		_, _ = rng.Read(buf[:n]) // math/rand's Rand.Read never fails (len(p) bytes, a nil error)
		if _, err := f.Write(buf[:n]); err != nil {
			t.Fatal(err)
		}
		written += int64(n)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

// tusSSEWatch subscribes to the server's event stream and forwards every
// `event:` frame line on the channel — subscribe BEFORE the action and
// assert async completions (the tus consumer fires after the last PATCH).
// The topic filter is the star: routing keys (testrun.<id>) are not known
// before the run creates the testrun; frames are matched by type line.
func tusSSEWatch(t *testing.T, base string) <-chan string {
	t.Helper()
	return tusSSEWatchTopic(t, base, "*")
}

func tusSSEWatchTopic(t *testing.T, base, topic string) <-chan string {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		base+"/api/v1/events?topics="+url.QueryEscape(topic), nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		cancel()
		t.Fatalf("SSE connect: %v", err)
	}
	ch := make(chan string, 16)
	// The body travels as an argument, never as a capture: a goroutine
	// capturing the response hides it from bodyclose, whatever closes it
	// (the cleanup below closes it, after the cancel ends the scan).
	go func(body io.Reader) {
		defer close(ch)
		sc := bufio.NewScanner(body)
		for sc.Scan() {
			if line := sc.Text(); strings.HasPrefix(line, "event: ") {
				ch <- line
			}
		}
	}(resp.Body)
	t.Cleanup(func() {
		cancel()
		_ = resp.Body.Close()
	})
	return ch
}

// tusWaitFrame waits for an event line on ch, failing on timeout.
func tusWaitFrame(t *testing.T, ch <-chan string, want string, timeout time.Duration) {
	t.Helper()
	deadline := time.After(timeout)
	for {
		select {
		case line, ok := <-ch:
			if !ok {
				t.Fatalf("SSE stream closed before %q", want)
			}
			if strings.Contains(line, want) {
				t.Logf("SSE frame: %s", line)
				return
			}
		case <-deadline:
			t.Fatalf("no %q SSE frame within %s", want, timeout)
		}
	}
}

// startE2EServerEnvStorage boots the real server like startE2EServer but
// returns the storage root too, with extra env layered on top (the
// heartbeat-starvation e2e drives the staleness finisher on test cadence
// via TESTORAMA_HEARTBEAT_TIMEOUT/TESTORAMA_SWEEP_INTERVAL).
func startE2EServerEnvStorage(t *testing.T, extraEnv ...string) (base, storage string) {
	t.Helper()
	bin := testoramaBin(t)
	tmp := t.TempDir()
	storage = filepath.Join(tmp, "store")
	p := newE2EProc(bin, "serve", "--addr", "127.0.0.1:0")
	p.cmd.Env = append(e2eBaseEnv(),
		"TESTORAMA_AUTH=none",
		"TESTORAMA_DB=sqlite://"+filepath.Join(tmp, "db.sqlite"),
		"TESTORAMA_STORAGE=fs://"+storage,
		"TESTORAMA_DISK_CAP=1",
	)
	p.cmd.Env = append(p.cmd.Env, extraEnv...)
	var logs syncBuf
	p.cmd.Stdout = &logs
	p.cmd.Stderr = &logs
	// The server's cleanup is the helper's (design 6.1): the group is ended
	// and the one Wait observed.
	p.start(t)
	base = waitForServeBanner(t, &logs, p.exited)
	waitE2EHealth(t, base, "", &logs, p.exited)
	return base, storage
}

// startE2EServerStorage boots the real server like startE2EServer but
// returns the storage root too (the resume test observes the tus staging
// dir: partial bytes = the server's offset, empty = promoted + cleaned).
func startE2EServerStorage(t *testing.T) (base, storage string) {
	t.Helper()
	return startE2EServerEnvStorage(t)
}

// e2ePeekTestRun reads the testrun's current view ONCE (no polling, no
// failure) — the mid-flight liveness asserts use it.
func e2ePeekTestRun(t *testing.T, base, project, ref string) (e2eTestRunItem, bool) {
	t.Helper()
	resp, err := http.Get(base + "/api/v1/projects/" + project + "/testruns?limit=50")
	if err != nil {
		return e2eTestRunItem{}, false
	}
	defer resp.Body.Close()
	var list struct {
		Data []e2eTestRunItem `json:"data"`
	}
	if json.NewDecoder(resp.Body).Decode(&list) != nil {
		return e2eTestRunItem{}, false
	}
	for _, l := range list.Data {
		if l.ExternalRef == ref {
			return l, true
		}
	}
	return e2eTestRunItem{}, false
}

// stagedSizes reports the byte sizes of the files currently staged in the
// server's tus staging dir (the raw partial upload = the server offset).
func stagedSizes(t *testing.T, staging string) []int64 {
	t.Helper()
	ents, err := os.ReadDir(staging)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatal(err)
	}
	var out []int64
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), ".info") {
			continue // the tusd sidecar, not bytes
		}
		if info, err := e.Info(); err == nil {
			out = append(out, info.Size())
		}
	}
	return out
}

// throttleTUSProxy fronts the server, throttling tus PATCH bodies (step
// bytes per pause — a "slow link" slow enough to outlast the test-lowered
// heartbeat timeout, fast enough to finish) and counting the body bytes it
// forwarded (full-re-upload detection: a resumed run must not re-send
// confirmed bytes).
func throttleTUSProxy(t *testing.T, base string, step int, pause time.Duration) (proxyURL string, patchBytes *atomic.Int64) {
	t.Helper()
	target, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	var count atomic.Int64
	proxy := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			if r.Out.Method == http.MethodPatch && strings.Contains(r.Out.URL.Path, "/attachments/upload/") {
				r.Out.Body = &slowBody{rc: r.Out.Body, count: &count, step: step, pause: pause}
			}
		},
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: proxy} //nolint:gosec // test harness, loopback only
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })
	return "http://" + ln.Addr().String(), &count
}

// slowTUSProxy is throttleTUSProxy's 256 KiB/50 ms preset (≈5 MB/s — the
// resume test's "flaky link").
func slowTUSProxy(t *testing.T, base string) (proxyURL string, patchBytes *atomic.Int64) {
	t.Helper()
	return throttleTUSProxy(t, base, 256<<10, 50*time.Millisecond)
}

type slowBody struct {
	rc    io.ReadCloser
	count *atomic.Int64
	step  int
	pause time.Duration
	read  int64
}

func (b *slowBody) Read(p []byte) (int, error) {
	if len(p) > b.step {
		p = p[:b.step]
	}
	n, err := b.rc.Read(p)
	b.read += int64(n)
	b.count.Add(int64(n))
	if b.read >= int64(b.step) {
		b.read = 0
		time.Sleep(b.pause)
	}
	return n, err
}

func (b *slowBody) Close() error { return b.rc.Close() }

// TestE2ETusUploadRouting: an 11 MB attachment declared by a result JSON
// routes through tus (progress events, via:tus, done with sha256), the
// small batch lands first, the blob + attachment row appear (SSE
// attachment.stored), and the testrun finishes with the batch-lane output
// shape (last JSON line = commands.BatchResult, post-finish lifecycle).
func TestE2ETusUploadRouting(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	const video = "video-1-attachment.mp4"
	const size = 11<<20 + 12345
	tusVideoFixture(t, dir, video, size)
	sse := tusSSEWatch(t, base)

	stdout, stderr, err := e2eRun(t, bin, "upload",
		"--api-url", base, "--project", "e2e-tus", "--testrun-ref", "tus#1",
		"--results-dir", dir, "--format", "json")
	if err != nil {
		t.Fatalf("upload: %v\nstdout:\n%s\nstderr:\n%s", err, stdout, stderr)
	}
	got := stdout
	for _, want := range []string{
		`"event":"tus"`, `"file":"` + video + `"`, `"via":"tus"`, `"total":` + strconv.Itoa(size),
		`"event":"tus.done"`, `"sha256":"`,
		`"event":"finish"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q\nstdout:\n%s", want, got)
		}
	}
	// The last JSON line is the commands.BatchResult-shaped object, post-finish.
	lines := strings.Split(strings.TrimSpace(got), "\n")
	var res commands.BatchResult
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &res); err != nil {
		t.Fatalf("last line not a commands.BatchResult: %v\n%s", err, lines[len(lines)-1])
	}
	if res.Lifecycle != "finished" || res.TestRunID == "" || res.BatchID == "" {
		t.Errorf("final object = %+v; want finished testrun with a batch id", res)
	}
	if res.Counts.Total != 1 {
		t.Errorf("counters = %s; want the one result ingested", res.Counts)
	}
	// Blob + attachment row via the completion pipeline's SSE event.
	tusWaitFrame(t, sse, "attachment.stored", 15*time.Second)
	e2eWaitTestRun(t, base, "e2e-tus", "tus#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" && l.Counts.Total == 1 },
		10*time.Second)
}

// TestE2ETusThresholdZeroForcesBatch: --tus-threshold 0 keeps an 11 MB
// file on the batch POST (no tus events; the attachment still lands —
// same SSE event, batch lane).
func TestE2ETusThresholdZeroForcesBatch(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	const video = "video-batch-attachment.mp4"
	tusVideoFixture(t, dir, video, 11<<20)
	sse := tusSSEWatch(t, base)

	stdout, stderr, err := e2eRun(t, bin, "upload",
		"--api-url", base, "--project", "e2e-tus", "--testrun-ref", "tus#0",
		"--results-dir", dir, "--format", "json", "--tus-threshold", "0")
	if err != nil {
		t.Fatalf("upload: %v\nstdout:\n%s\nstderr:\n%s", err, stdout, stderr)
	}
	if strings.Contains(stdout, `"event":"tus"`) || strings.Contains(stdout, `"via":"tus"`) {
		t.Errorf("threshold 0 must never route to tus:\n%s", stdout)
	}
	tusWaitFrame(t, sse, "attachment.stored", 15*time.Second)
	e2eWaitTestRun(t, base, "e2e-tus", "tus#0",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 10*time.Second)
}

// TestE2ETusWatchOnceRouting: the watch lane routes the same way — small
// files as via:batch batches (the pre-existing batch event, now tagged),
// the big file via tus, finish last.
func TestE2ETusWatchOnceRouting(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	const video = "video-watch-attachment.mp4"
	tusVideoFixture(t, dir, video, 11<<20)
	sse := tusSSEWatch(t, base)

	stdout, stderr, err := e2eRun(t, bin, "watch", "--once",
		"--api-url", base, "--project", "e2e-tus", "--testrun-ref", "watch#1",
		"--results-dir", dir, "--format", "json",
		"--debounce", "150ms", "--settle", "100ms", "--poll", "250ms")
	if err != nil {
		t.Fatalf("watch --once: %v\nstdout:\n%s\nstderr:\n%s", err, stdout, stderr)
	}
	got := stdout
	for _, want := range []string{
		`"event":"batch"`, `"via":"batch"`, // the small lane is tagged
		`"event":"tus"`, `"via":"tus"`, // the big file routed
		`"event":"tus.done"`,
		`"event":"finish"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q\nstdout:\n%s", want, got)
		}
	}
	tusWaitFrame(t, sse, "attachment.stored", 15*time.Second)
	e2eWaitTestRun(t, base, "e2e-tus", "watch#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" && l.Counts.Total == 1 },
		10*time.Second)
}

// TestE2ETusRunInheritsWatch: `testo run` embeds the watch agent — the
// same routing applies while the wrapped command runs, and the child's
// exit code still propagates.
func TestE2ETusRunInheritsWatch(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	const video = "video-run-attachment.mp4"
	tusVideoFixture(t, dir, video, 11<<20)
	sse := tusSSEWatch(t, base)

	out := &syncBuf{}
	cmd := e2eCommand(bin, "run",
		"--api-url", base, "--project", "e2e-tus", "--testrun-ref", "run#1",
		"--results-dir", dir, "--format", "json",
		"--debounce", "150ms", "--settle", "100ms", "--poll", "250ms",
		"--", "bash", bashScriptFile(t, "sleep 2; exit 0"))
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Run(); err != nil {
		t.Fatalf("testo run: %v\noutput:\n%s", err, out.String())
	}
	got := out.String()
	if !strings.Contains(got, `"via":"tus"`) || !strings.Contains(got, `"event":"tus.done"`) {
		t.Errorf("testo run did not route the big file through tus:\n%s", got)
	}
	tusWaitFrame(t, sse, "attachment.stored", 15*time.Second)
	e2eWaitTestRun(t, base, "e2e-tus", "run#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" && l.Counts.Total == 1 },
		10*time.Second)
}

// TestE2ETusResumeAfterKill — the resume contract end-to-end: SIGKILL the
// client mid-transfer, restart the SAME command, and prove it resumes from
// the server offset instead of re-uploading:
//
//   - the offline journal holds the upload location across the kill;
//   - the server's staging dir holds exactly the confirmed bytes (offset);
//   - the restarted run emits resumed:true at exactly that offset;
//   - the throttling proxy's byte count for the resumed run covers only
//     the remaining bytes (a full re-upload would re-send everything).
func TestE2ETusResumeAfterKill(t *testing.T) {
	base, storage := startE2EServerStorage(t)
	proxy, patchBytes := slowTUSProxy(t, base)
	bin := testoramaBin(t)
	dir := t.TempDir()
	tmp := t.TempDir() // the CHILD's TMPDIR — the journal lives there
	const video = "video-resume-attachment.mp4"
	const total = int64(24 << 20)
	tusVideoFixture(t, dir, video, total)
	sse := tusSSEWatch(t, base)

	upArgs := []string{"upload",
		"--api-url", proxy, "--project", "e2e-tus", "--testrun-ref", "resume#1",
		"--results-dir", dir, "--format", "json"}

	// Run 1: die mid-transfer once ~2 chunks (4 MiB) are confirmed.
	out1 := &syncBuf{}
	p := newE2EProc(bin, upArgs...)
	p.cmd.Stdout, p.cmd.Stderr = out1, out1
	p.cmd.Env = append(e2eBaseEnv(), "TMPDIR="+tmp)
	p.start(t)
	// Run 1's cue: the client has read 4 MiB. Its progress event is its
	// READ position (countingReader emits as the bytes leave the file, before
	// the chunk's PATCH is even sent), so it says the transfer is under way
	// and nothing about what the server holds.
	waitOutput(t, out1, `"offset":4194304`, 30*time.Second)
	// THE KILL'S GATE IS THE SERVER'S FACT (fix-test-mechanics-batch-8, item
	// 2): the staged bytes have reached the floor. The event's offset and
	// the server's staged bytes are two facts that the throttling proxy
	// keeps apart — at the event the server held 2.2 MiB (the probe's
	// reading: the chunk read into the client's buffer is sent only after
	// the event); what the server settles at after the kill is whatever the
	// client had WRITTEN into the socket by then, which the socket's buffers
	// decide (this box drains the whole chunk after the kill and settles at
	// exactly 4 MiB; CI's runner settled at 3,706,549 bytes on PR #27's
	// run). A kill gated on the event asserts the runner's socket
	// buffers, not the resume. Gated on the staged fact, the floor holds by
	// construction (the staging file only grows), on any runner.
	staging := filepath.Join(storage, "tus-staging")
	wait.For(t, tusStagedFloorBound, func() bool { return stagedTotal(t, staging) >= 4<<20 })
	_ = p.cmd.Process.Kill() // SIGKILL: no cleanup, no journal flush beyond what persisted
	// The body observes the helper's one Wait under a bound (task 4.1b). Law
	// L3: 30 s proves the killed upload's one Wait returned, so the process
	// is reaped and its journal at rest before it is read. The kill's quiet
	// time is 1 to 2 ms (a kill's own reading among e2eCleanupBound's record
	// lines), a multiple of 15,000; the number is the fixture's other exit
	// selects' (e2e_test.go), for uniformity, and not a time oracle: the kill
	// cannot be ignored, and a pipe held past the exit is the wait delay's
	// to bound (1 s).
	select {
	case err := <-p.exited: // the kill's own result: "signal: killed"
		t.Logf("the killed upload's one Wait returned: %v", err)
	case <-time.After(30 * time.Second):
		t.Fatalf("the killed upload's one Wait did not return within 30s of the kill; output:\n%s", out1.String())
	}

	// The journal persisted the upload location (it is written at creation,
	// before the first PATCH — a kill can never lose it). The journal lives
	// in the CHILD's TMPDIR — read the exact file, not the test's TempDir.
	journalPath := filepath.Join(tmp, "testorama-agent-"+url.QueryEscape("resume#1")+".jsonl")
	jdata, err := os.ReadFile(journalPath) //nolint:gosec // G304: the child process's own journal under the test's temp dir (its TMPDIR), its name built as the product builds it (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatalf("journal file: %v", err)
	}
	if !strings.Contains(string(jdata), video) || !strings.Contains(string(jdata), "\"location\":\"/api/v1/") {
		t.Fatalf("journal has no located entry for %s: %s", video, jdata)
	}

	// The server staged the confirmed bytes; let the aborted in-flight chunk
	// settle first (the dead connection needs a moment). The kill landed
	// at or after the floor, so the settle can only add bytes: the floor
	// below holds by construction and stays as the record of it.
	offset := stagedStable(t, staging)
	if offset < 4<<20 || offset >= total {
		t.Fatalf("staged offset = %d; want ≥4MiB and < total (%d)", offset, total)
	}

	// Run 2: the same command resumes from the recorded location.
	patchBytes.Store(0)
	out2 := &syncBuf{}
	cmd2 := e2eCommand(bin, upArgs...)
	cmd2.Stdout, cmd2.Stderr = out2, out2
	cmd2.Env = append(e2eBaseEnv(), "TMPDIR="+tmp)
	if err := cmd2.Run(); err != nil {
		t.Fatalf("resume run: %v\noutput:\n%s", err, out2.String())
	}
	got := out2.String()

	// resumed:true at exactly the pre-kill server offset — not zero.
	re := regexp.MustCompile(`"offset":(\d+)[^}]*"resumed":true`)
	m := re.FindStringSubmatch(got)
	if m == nil {
		t.Fatalf("no resumed:true event in output:\n%s", got)
	}
	resumedAt, _ := strconv.ParseInt(m[1], 10, 64)
	if resumedAt != offset {
		t.Errorf("resumed offset = %d; want the staged offset %d", resumedAt, offset)
	}
	if !strings.Contains(got, `"event":"tus.done"`) {
		t.Errorf("resumed run did not complete:\n%s", got)
	}

	// No full re-upload: the proxy forwarded only the remaining bytes
	// (plus one in-flight chunk of slack) on the resumed run.
	if b := patchBytes.Load(); b > (total-offset)+(2<<20) {
		t.Errorf("resumed run re-sent %d bytes (offset %d, total %d) — full re-upload?",
			b, offset, total)
	}

	// Completion promoted the staged bytes — the consumer is async, so
	// gate on its SSE event first, THEN poll staging empty (removeStaged is
	// deferred inside the same finish() pass).
	tusWaitFrame(t, sse, "attachment.stored", 15*time.Second)
	deadline := time.Now().Add(10 * time.Second)
	for {
		if s := stagedSizes(t, staging); len(s) == 0 {
			break
		} else if time.Now().After(deadline) {
			t.Errorf("staging not cleaned after completion: %v", s)
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	e2eWaitTestRun(t, base, "e2e-tus", "resume#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" && l.Counts.Total == 1 },
		10*time.Second)
}

// tusStagedFloorBound bounds the resume test's wait for the server to have
// staged the kill's floor (law L3, through the helper of add-test-strategy
// task 3.0). What it proves: the server holds 4 MiB of the 24 MiB upload
// when the client is killed, so the resumed run starts from that floor.
//
// quiet box: 2026-12-17, this box at a one-minute load of 1.2, the test
// under -race (the proxy throttles in the test process; the server and the
// client are separate binaries). From the client's `offset: 4194304`
// event (its 4 MiB read) to the server's staging file reaching 4 MiB:
// 356 ms (`20-item2-probe-timeline-1.log`: the event at 420.7 ms, the
// 4 MiB mark at 776.8 ms, the proxy's 256 KiB per 50 ms step; the fixed
// run read 273.5 ms). Under the rig (20 hogs, cpu-busy 99 %): 284 to
// 420 ms over 100 runs, mean 339 ms. Declared at 400 ms, above the
// quiet reading, times the e2e package's multiple (e2eCleanupBound's
// 50): 20 s. The wait is a new one's bound, declared from its own
// measurement; no deadline of the test moves.
var tusStagedFloorBound = wait.Bound{
	What:     "the server has staged the kill's floor",
	Quiet:    400 * time.Millisecond,
	Multiple: 50,
}

// stagedTotal sums the bytes currently staged in the server's tus staging
// dir (stagedSizes, summed): the raw partial upload = the server offset.
func stagedTotal(t *testing.T, staging string) int64 {
	t.Helper()
	var sum int64
	for _, s := range stagedSizes(t, staging) {
		sum += s
	}
	return sum
}

// stagedStable waits until the staged byte count stops moving (the dead
// client's in-flight chunk aborts asynchronously) and returns it.
func stagedStable(t *testing.T, staging string) int64 {
	t.Helper()
	var last int64 = -1
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		sum := stagedTotal(t, staging)
		if sum == last {
			return sum
		}
		last = sum
		time.Sleep(400 * time.Millisecond)
	}
	return last
}

// TestE2ETusHeartbeatKeepsRunLiveDuringSlowUpload — the flagship
// starvation case (review fix): a tus transfer slower than the server's
// heartbeat timeout must not get its testrun auto-finished mid-flight.
// The upload lane heartbeats from a side goroutine while its
// single-threaded flow is blocked inside the transfer; the finish then
// carries the attachment. The negative arm (guard disabled via
// TESTORAMA_TUS_HEARTBEAT=0) proves the staleness finisher actually fires
// in this setup, so the positive arm's liveness assert is not vacuous.
func TestE2ETusHeartbeatKeepsRunLiveDuringSlowUpload(t *testing.T) {
	base, _ := startE2EServerEnvStorage(t,
		"TESTORAMA_HEARTBEAT_TIMEOUT=2s",
		"TESTORAMA_SWEEP_INTERVAL=250ms")
	proxy, _ := throttleTUSProxy(t, base, 128<<10, 100*time.Millisecond) // ≈1.25 MB/s
	bin := testoramaBin(t)
	dir := t.TempDir()
	const video = "video-slow-attachment.mp4"
	const size = 8 << 20 // ≈6.7 s through the throttle — well past the 2 s timeout
	tusVideoFixture(t, dir, video, size)
	sse := tusSSEWatch(t, base)

	// arm runs one upload through the throttled proxy, polling the
	// testrun's lifecycle every 200 ms from the first tus progress event
	// (transfer underway) until the process exits. Reports whether any
	// mid-run poll saw the run leave "live" (the auto-finish firing under
	// the transfer).
	arm := func(ref string, hbEnv ...string) (nonLiveMid bool, out string, runErr error) {
		outBuf := &syncBuf{}
		p := newE2EProc(bin, "upload",
			"--api-url", proxy, "--project", "e2e-hb", "--testrun-ref", ref,
			"--results-dir", dir, "--format", "json", "--tus-threshold", "1MB")
		p.cmd.Stdout, p.cmd.Stderr = outBuf, outBuf
		p.cmd.Env = append(e2eBaseEnv(), append([]string{"TMPDIR=" + t.TempDir()}, hbEnv...)...)
		// The helper's cleanup is the belt (never leak a hung child): it ends
		// the group and observes the one Wait under e2eCleanupBound, also when
		// the deadline below killed the upload and nobody observed it.
		p.start(t)
		waitOutput(t, outBuf, `"via":"tus"`, 20*time.Second) // transfer underway
		// Hard deadline: a hung child fails loudly (with its output) instead
		// of stalling the test forever.
		armDeadline := time.After(75 * time.Second)
		for done := false; !done; {
			select {
			case runErr = <-p.exited:
				done = true
			case <-armDeadline:
				_ = p.cmd.Process.Kill()
				runErr = fmt.Errorf("upload did not exit within 75s")
				done = true
			case <-time.After(200 * time.Millisecond):
				// LEASE-ERA GATE (add-upload-lease): leaving "live" counts
				// only MID-TRANSFER. The session's explicit finish lands
				// before process exit (the lease keeper joins after it), so
				// a poll in that window sees the legitimate close — once the
				// transfer completed (tus.done) or the finish landed, stop
				// counting; only a departure while bytes still flow is the
				// starved-liveness bug.
				closed := strings.Contains(outBuf.String(), `"event":"tus.done"`) ||
					strings.Contains(outBuf.String(), `"event":"finish"`)
				if !closed {
					if l, ok := e2ePeekTestRun(t, base, "e2e-hb", ref); ok && l.Lifecycle != "live" {
						nonLiveMid = true
					}
				}
			}
		}
		return nonLiveMid, outBuf.String(), runErr
	}

	// Positive arm: the side heartbeater keeps the run live through the
	// whole >timeout transfer; the finish carries the attachment.
	nonLive, out, runErr := arm("hb-live#1", "TESTORAMA_TUS_HEARTBEAT=300ms")
	if runErr != nil {
		t.Fatalf("heartbeating upload failed: %v\noutput:\n%s", runErr, out)
	}
	if nonLive {
		t.Errorf("testrun left 'live' mid-transfer despite heartbeats (starved liveness)\n%s", out)
	}
	if !strings.Contains(out, `"event":"heartbeat"`) {
		t.Errorf("no heartbeat events in output:\n%s", out)
	}
	if !strings.Contains(out, `"event":"tus.done"`) {
		t.Errorf("transfer did not complete:\n%s", out)
	}
	tusWaitFrame(t, sse, "attachment.stored", 15*time.Second)
	e2eWaitTestRun(t, base, "e2e-hb", "hb-live#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" && l.Counts.Total == 1 },
		10*time.Second)

	// Negative arm (the control): EVERY liveness signal off — no tus
	// heartbeats AND no upload lease (TESTORAMA_UPLOAD_LEASE=0, the
	// old-client shape the handshake must never change) — so the
	// staleness finisher fires mid-transfer (non-live observed while the
	// process was still uploading). With the lease ON this can no longer
	// happen by design: PATCH activity refreshes an open lease (the tus
	// lane's server-side liveness belt, landed with add-upload-lease),
	// which is exactly what the positive arm now proves. The exit code
	// is NOT asserted: the explicit finish racing an already-finished
	// run may legitimately fail — that is the bug being demonstrated.
	nonLive, out, _ = arm("hb-quiet#1", "TESTORAMA_TUS_HEARTBEAT=0", "TESTORAMA_UPLOAD_LEASE=0")
	if !nonLive {
		t.Errorf("disabled-heartbeat control arm: testrun stayed live through a >timeout quiet transfer — the finisher never fired (positive arm would be vacuous)\n%s", out)
	}
}
