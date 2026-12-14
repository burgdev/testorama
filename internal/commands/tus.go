// tus client lane (openspec: add-tus-uploads, task 1.3) — byte-resumable
// uploads for large artifacts (videos, traces, dumps) over flaky links,
// where retry-the-batch means re-sending everything.
//
// ROUTING: files above a size threshold (default 10 MB, --tus-threshold,
// 0 = never) upload through tus one-by-one; smaller files stay on the
// batch POST (one request, per-file acks, journal retry — correct for
// small/many). Both `testo upload` and `testo watch` (and `testo run`,
// which embeds the watch agent) route identically.
//
// ORDERING: result JSONs land BEFORE their big attachments. The tus
// completion consumer links an upload only to results already ingested
// (the batch lane tolerates both orders; the tus lane does not — a video
// completing before its result JSON is dropped). The flush order in watch
// and the small-batch-first order in upload guarantee it; watch defers a
// big file whose referencing result JSON has not landed yet.
//
// Residual race, ACCEPTED (review finding): the server promotes tus
// completions through a bounded worker pool, so client-side JSON-first
// ordering among BIG files cannot guarantee server-side promotion order.
// Accepted with reasoning: the only pairing that could reorder — a
// >threshold result JSON followed by a big file referencing it — is
// already structurally lossy one level deeper, because the tus consumer
// only ever writes ATTACHMENT rows (it never ingests a result): the big
// JSON itself is dropped as unlinked whatever the order, so there is no
// server-side state a client-side poll could wait for. Real-world result
// JSONs are KB-sized and land on the synchronous batch lane before any
// tus transfer starts (the batch response carries the ingested counters).
// The server-side net (ingesting result-shaped tus completions, or a late
// re-scan of unlinked attachments) is a tracked follow-up in the change's
// tasks.md (3.4).
//
// CHECKSUM: tusd v2 dropped the tus 1.0.0 checksum extension (deprecated
// by the protocol); integrity rides the Upload-Metadata sha256 key — the
// RAW digest bytes (the wire format base64s them; the server hexes the
// decoded value against the finished file). End-to-end across resume
// boundaries, verified by the server at completion.
//
// RESUME: two layers. In-process: every transfer attempt starts with a
// HEAD Sync and continues from the server offset, so retryable failures
// (5xx/429/network) never re-send confirmed bytes. Across processes: the
// location of every created upload is journaled IMMEDIATELY after creation
// (before the first PATCH) in the same offline journal the batch lane
// uses — a SIGKILLed `testo upload`/`watch` restart finds the entry,
// Syncs, and continues instead of re-uploading from zero. Swept/expired
// staged uploads (ErrUploadDoesNotExist) fall back to a fresh create.
//
// LIVENESS: the server auto-finishes a live testrun whose last activity
// (batch, heartbeat) is older than its heartbeat timeout (default 15m).
// Both agent lanes are single-goroutine, so a multi-minute transfer would
// starve their heartbeat tick — every long tus call runs under a side
// heartbeater instead (whileHeartbeat; the 2 GB-video flagship case).
// The server-side belt — counting in-flight PATCH activity toward
// testrun freshness so non-Testorama clients survive too — is a tracked
// follow-up in the change's tasks.md (3.3).
package commands

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/bdragon300/tusgo"
)

// tusDefaultThreshold mirrors the proposal's routing point (>10MB → tus).
const tusDefaultThreshold = "10MB"

// parseTusThreshold parses a size token — "0" (never tus), bare bytes
// ("1048576"), or unit-suffixed ("512KB", "10MB", "1.5GiB", "2 GB").
// Binary (KiB…) and decimal (KB…) units keep their distinct meanings.
func parseTusThreshold(s string) (int64, error) {
	t := strings.TrimSpace(s)
	if t == "" {
		return 0, fmt.Errorf("empty size")
	}
	num, unit := t, ""
	if i := strings.IndexFunc(t, func(r rune) bool {
		return (r < '0' || r > '9') && r != '.'
	}); i >= 0 {
		num, unit = t[:i], strings.TrimSpace(t[i:])
	}
	f, err := strconv.ParseFloat(num, 64)
	if err != nil || f < 0 {
		return 0, fmt.Errorf("bad size %q", s)
	}
	mult := map[string]float64{
		"": 1, "b": 1,
		"kb": 1e3, "kib": 1 << 10,
		"mb": 1e6, "mib": 1 << 20,
		"gb": 1e9, "gib": 1 << 30,
		"tb": 1e12, "tib": 1 << 40,
	}[strings.ToLower(unit)]
	if mult == 0 {
		return 0, fmt.Errorf("unknown unit %q (B, KB/KiB, MB/MiB, GB/GiB, TB/TiB)", unit)
	}
	v := f * mult
	// Overflow guard (review fix): int64(out-of-range float) is
	// implementation-defined and wraps NEGATIVE on amd64 — a negative
	// threshold silently disables tus forever ("threshold > 0" routes
	// everything to batch with no hint). Fail loudly instead. The bound is
	// 1<<63, not MaxInt64: MaxInt64 is not representable as float64 (it
	// rounds UP to 2^63), so the largest safe float is strictly below 2^63.
	if math.IsNaN(v) || v >= 1<<63 {
		return 0, fmt.Errorf("size %q overflows int64", s)
	}
	return int64(v), nil
}

// tusThresholdFromFlag resolves the --tus-threshold value (env-backed
// default like every lane flag).
func tusThresholdFromFlag(v string) (int64, error) {
	if strings.TrimSpace(v) == "" {
		return 0, nil
	}
	n, err := parseTusThreshold(v)
	if err != nil {
		return 0, fmt.Errorf("--tus-threshold: %w", err)
	}
	return n, nil
}

// tusLane is one testRun's tus mount client. Zero-value is unusable; the
// agents build it in prepare (testRunID known there), Upload after
// resolving the testRun.
type tusLane struct {
	base      string // API origin, e.g. http://127.0.0.1:8080
	apiKey    string
	project   string
	testRunID string
	pg        *progress         // nil = silent
	journal   *journal          // nil = no cross-process resume (tests)
	tty       bool              // text mode: \r progress line on a terminal
	retries   int               // total attempts per retryable failure; 0 = tusDefaultAttempts. The upload lane wires --retries here (review fix: the budget was a hardcoded 8 before, invisible to the flag)
	tr        http.RoundTripper // lazily built per lane (*http.Transport, see transport); an http.RoundTripper so a test can record Close through it (fix-lint-resources M-R4)
}

// tusDefaultAttempts preserves the pre-flag budget for the lanes without
// a --retries flag (watch/run); `testo upload` wires its --retries.
const tusDefaultAttempts = 9

// attemptBudget resolves the retry budget (total attempts, retryable
// failures only — permanent 4xx never consumes one).
func (t *tusLane) attemptBudget() int {
	if t.retries > 0 {
		return t.retries
	}
	return tusDefaultAttempts
}

// client builds a tusgo client bound to the testRun's mount. The HTTP
// client carries NO overall timeout — a slow 2 GB PATCH chain is
// legitimate, and --timeout (5m default on upload) must NOT bound it;
// the whole transfer is bounded by the command context + retry budget.
// Per-REQUEST deadlines ride the lane transport instead (tusTransport:
// dial/TLS 30s, response headers 120s): a silently stalled peer fails
// into the retry budget instead of hanging the attempt forever (a
// black-holed connection never trips the context). Body streaming stays
// unbounded — the transport is per-LANE so connections persist across
// the run's files. auth rides tusgo's ExtraHeaders.
// transport builds the lane transport once and wraps it in
// DebugTransport (review fix — the lane previously passed the bare
// clone straight into the http.Client, bypassing the debug wrapping
// newClient gives every other client: -vv/-vvv never saw tus traffic,
// the one place wire debugging matters most — PATCH chains, offsets,
// retries). The underlying *http.Transport persists on the lane so
// connections survive across the run's files.
func (t *tusLane) transport() http.RoundTripper {
	if t.tr == nil {
		t.tr = tusTransport()
	}
	return DebugTransport{Base: t.tr}
}

func (t *tusLane) client(ctx context.Context) *tusgo.Client {
	hc := &http.Client{Transport: t.transport()}
	mount, err := url.Parse(strings.TrimRight(t.base, "/") +
		"/api/v1/projects/" + url.PathEscape(t.project) +
		"/testruns/" + url.PathEscape(t.testRunID) + "/attachments/upload")
	if err != nil { // unreachable in practice (PathEscape'd parts)
		mount = &url.URL{}
	}
	tc := tusgo.NewClient(hc, mount)
	if t.apiKey != "" {
		tc.ExtraHeaders.Set("Authorization", "Bearer "+t.apiKey)
	}
	return tc.WithContext(ctx)
}

// tusTransport is the lane's per-request deadline set (review fix: the
// previous code shared http.DefaultTransport — no timeouts at all, so a
// silently stalled TCP peer hung the transfer forever; the context only
// fires on cancel and a black-holed connection never trips it).
// Dial+TLS 30s and response headers 120s are generous: a slow-but-live
// link stays inside the budget; only silent stalls trip it. Request BODY
// writes stay unbounded by design — one legit chunk may take arbitrarily
// long to push on a bad link, and 30s TCP keepalives catch a peer that
// dies mid-body.
func tusTransport() *http.Transport {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DialContext = (&net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}).DialContext
	tr.TLSHandshakeTimeout = 30 * time.Second
	tr.ResponseHeaderTimeout = 120 * time.Second
	tr.IdleConnTimeout = 90 * time.Second
	return tr
}

// progress reporting ----------------------------------------------------------

// emit fires one progress event (json lanes get the structured form; text
// lanes a compact line).
func (t *tusLane) emit(rel string, offset, total int64, extra ...any) {
	if t.pg == nil {
		return
	}
	kv := append([]any{"file", rel, "offset", offset, "total", total, "via", "tus"}, extra...)
	t.pg.event("tus", kv...)
}

// progressLine paints an in-place \r line on a TTY (text mode only; the
// text lane lives on stderr since add-cli-verbosity).
func (t *tusLane) progressLine(rel string, offset, total int64) {
	if !t.tty || t.pg == nil || t.pg.format == "json" {
		return
	}
	pct := 0.0
	if total > 0 {
		pct = float64(offset) / float64(total) * 100
	}
	fmt.Fprintf(t.pg.textw(), "\r%s: tus %s %s/%s (%.0f%%)", t.pg.prefix, path.Base(rel),
		humanBytes(offset), humanBytes(total), pct)
	if offset >= total {
		fmt.Fprint(t.pg.textw(), "\n")
	}
}

func humanBytes(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1fGiB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1fMiB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1fKiB", float64(n)/(1<<10))
	default:
		return strconv.FormatInt(n, 10) + "B"
	}
}

// countingReader streams the section above the server offset and reports
// progress (absolute offset = base + read) every tusProgressEvery bytes
// (aligned with the 2 MiB chunk cadence) — plus the completion event.
type countingReader struct {
	r        io.Reader
	base     int64
	read     int64
	lastEmit int64
	lane     *tusLane
	rel      string
	total    int64
}

const tusProgressEvery = 2 << 20

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.read += int64(n)
	if off := c.base + c.read; off-c.lastEmit >= tusProgressEvery || off >= c.total {
		c.lastEmit = off
		if c.lane != nil {
			c.lane.emit(c.rel, off, c.total)
			c.lane.progressLine(c.rel, off, c.total)
		}
	}
	return n, err
}

// uploadFile drives one file through the tus lane end-to-end: hash →
// create-or-resume (journal first) → transfer loop with per-attempt Sync
// → journal cleanup. resultFile is the optional explicit result linkage
// (the result JSON's path; the server resolves it to the result row).
func (t *tusLane) uploadFile(ctx context.Context, root, rel, resultFile string) error {
	abs := filepath.Join(root, filepath.FromSlash(rel))
	f, err := os.Open(abs) //nolint:gosec // G304: the user's own results dir (root) joined with rel, a walked path under it (fix-lint-gosec, R-LG-4)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	size := info.Size()
	base := path.Base(filepath.ToSlash(rel))

	// End-to-end checksum, streamed (large artifacts never buffer whole).
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	sum := h.Sum(nil)
	meta := map[string]string{
		"filename": base,
		"mime":     mimeByName(base),
		// RAW digest bytes: the tus metadata format base64s values on the
		// wire and the server hexes the decoded value against the file.
		"sha256": string(sum),
	}
	if resultFile != "" {
		meta["resultfile"] = resultFile
	}

	t.emit(rel, 0, size)
	if t.pg != nil && t.pg.format != "json" {
		t.progressLine(rel, 0, size)
	}

	// Location: journal first (cross-process resume), else fresh create.
	// The journal entry lands BEFORE the first byte leaves, so a kill at
	// any point restarts from the server offset instead of zero. The
	// lookup re-runs per attempt: a swept entry is dropped by location on
	// its DoesNotExist path, which can surface a fresher twin recorded
	// after the swept one.
	location := ""
	tc := t.client(ctx)
	budget := t.attemptBudget()

	// Adopt-or-create, then transfer; every attempt re-Syncs so confirmed
	// bytes are never re-sent. Swept staged uploads fall back to a fresh
	// create (TTL expiry, server wipe, changed file).
	delay := 500 * time.Millisecond
	for attempt := 0; ; attempt++ {
		if location == "" && t.journal != nil {
			if _, loc, ok := t.journal.tusEntry(rel); ok {
				location = loc
			}
		}
		if location == "" {
			up := tusgo.Upload{}
			resp, cerr := tc.CreateUpload(&up, size, false, meta)
			if resp != nil {
				// The caller owns the body of a returned *http.Response. tusgo's
				// tusRequest already read it to its end and closed the real body
				// (it hands back an io.NopCloser), so this is the convention's
				// close, a no-op today: one per attempt, bounded by the budget.
				defer resp.Body.Close()
			}
			if cerr != nil {
				if attempt < budget-1 && tusRetryable(cerr, resp) {
					sleep(ctx, delay)
					delay = nextBackoff(delay)
					continue
				}
				return tusFail("create", rel, cerr, resp)
			}
			location = up.Location
			if t.journal != nil {
				t.journal.addLocated(rel, location)
			}
		}

		up := tusgo.Upload{Location: location, RemoteSize: size}
		st := tusgo.NewUploadStream(tc, &up)
		sresp, serr := st.Sync()
		if sresp != nil {
			defer sresp.Body.Close() // Sync's answer, the object st.LastResponse holds: the convention's close, as above
		}
		if serr != nil {
			if errors.Is(serr, tusgo.ErrUploadDoesNotExist) {
				// Swept/expired (TTL, server wipe): drop the DEAD journal entry
				// by location so a fresher twin can surface, then recreate.
				if t.journal != nil {
					t.journal.dropLocated(location)
				}
				location = ""
				continue
			}
			if attempt < budget-1 && tusSyncRetryable(serr) {
				sleep(ctx, delay)
				delay = nextBackoff(delay)
				continue
			}
			return tusFail("resume", rel, serr, st.LastResponse)
		}
		if up.RemoteSize != 0 && up.RemoteSize != size {
			// Local file changed under us (size differs from the staged
			// upload): abandon the stale location, create fresh.
			location = ""
			continue
		}
		if up.RemoteOffset >= size {
			// Completed in a prior process; only the journal cleanup was
			// missing. Server-side promotion is idempotent.
			t.finishUp(rel, size, sum)
			return nil
		}
		if up.RemoteOffset > 0 {
			t.emit(rel, up.RemoteOffset, size, "resumed", true)
		}
		if _, cerr := st.ReadFrom(&countingReader{
			r:    io.NewSectionReader(f, up.RemoteOffset, size-up.RemoteOffset),
			base: up.RemoteOffset, lane: t, rel: rel, total: size,
		}); cerr != nil {
			resp := st.LastResponse
			if errors.Is(cerr, tusgo.ErrUploadDoesNotExist) {
				// Mid-transfer sweep: drop the dead located entry too.
				if t.journal != nil {
					t.journal.dropLocated(location)
				}
				location = ""
				continue
			}
			if attempt < budget-1 && tusRetryable(cerr, resp) {
				sleep(ctx, delay)
				delay = nextBackoff(delay)
				continue
			}
			return tusFail("transfer", rel, cerr, resp)
		}
		if st.Upload.RemoteOffset < size { // server confirmed less than sent
			if attempt < budget-1 {
				sleep(ctx, delay)
				delay = nextBackoff(delay)
				continue
			}
			return fmt.Errorf("tus: %s: server stalled at %d/%d bytes",
				rel, st.Upload.RemoteOffset, size)
		}
		t.finishUp(rel, size, sum)
		return nil
	}
}

// finishUp reports completion and drops the journal entry.
func (t *tusLane) finishUp(rel string, size int64, sum []byte) {
	if t.journal != nil {
		t.journal.removeTUS(rel)
	}
	if t.pg != nil {
		t.pg.event("tus.done", "file", rel, "offset", size, "total", size,
			"sha256", hex.EncodeToString(sum), "via", "tus")
		if t.pg.format != "json" {
			t.progressLine(rel, size, size)
		}
	}
}

// tusRetryable classifies transfer/create failures: network errors and
// 5xx/429 consume retry attempts (the next attempt Syncs and continues
// from the server offset); anything else is permanent (4xx protocol
// rejections like a closed testrun surface immediately).
func tusRetryable(err error, resp *http.Response) bool {
	if resp == nil {
		return err != nil // no response = transport-level failure
	}
	return resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests
}

// tusSyncRetryable is the Sync variant: no response at all means the HEAD
// failed at the transport level — retryable like any network blip.
func tusSyncRetryable(err error) bool {
	var te tusgo.TusError
	if errors.As(err, &te) {
		return false // protocol-level answer: not a blip
	}
	return true
}

// tusFail maps a tus error to the lane's error surface — implemented,
// not just claimed (review fix): a known response status becomes an
// *apiError so the upload lane's fail() classifies exit codes EXACTLY like
// the batch lane (1 for API failures, 2 for unreachable-after-retries);
// transport-level failures (no response ever arrived) stay plain errors
// and classify as unreachable.
func tusFail(phase, rel string, err error, resp *http.Response) error {
	if resp != nil {
		return fmt.Errorf("tus: %s %s: %w", phase, rel,
			&apiError{Status: resp.StatusCode, Code: http.StatusText(resp.StatusCode), Message: err.Error()})
	}
	return fmt.Errorf("tus: %s %s: %w", phase, rel, err)
}

// whileHeartbeat runs fn while a side goroutine fires beat(ctx) every
// interval — the long-transfer liveness guard (review fix, the flagship
// case): the server's staleness finisher auto-finishes a live testrun
// whose last activity (batch, heartbeat) is older than its heartbeat
// timeout (default 15m), and the agent lanes are single-goroutine — a
// multi-minute tus transfer blocks their heartbeat tick mid-flight, so a
// 2 GB video over a slow link would get its own testrun finished
// underneath it (later attachments then land on a finished run, or 409
// once closed). The goroutine is JOINED before whileHeartbeat returns:
// beats never outlive the operation they protect, and the loop's own
// ticker can never race the side one (the loop is blocked inside fn).
// interval ≤ 0 disables the guard.
func whileHeartbeat(ctx context.Context, interval time.Duration, beat func(context.Context), fn func()) {
	if interval <= 0 || beat == nil {
		fn()
		return
	}
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		tk := time.NewTicker(interval)
		defer tk.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-stop: // fn returned: the guard retires with it
				return
			case <-tk.C:
				beat(ctx)
			}
		}
	}()
	fn()
	close(stop)
	<-done
}

// tusHeartbeatInterval is the upload lane's liveness cadence during tus
// transfers. watch/run reuse their --heartbeat flag; upload has no
// heartbeat flag (its batch POST is bounded by --timeout — only the
// unbounded tus transfers need the side signal), so the default mirrors
// the watch default. Env TESTORAMA_TUS_HEARTBEAT overrides ("0" disables)
// — the e2e liveness test drives the cadence through it.
func tusHeartbeatInterval() time.Duration {
	if v := strings.TrimSpace(os.Getenv("TESTORAMA_TUS_HEARTBEAT")); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return 60 * time.Second
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

func nextBackoff(d time.Duration) time.Duration {
	d *= 2
	if d > 30*time.Second {
		d = 30 * time.Second
	}
	return d
}

// mimeByName is the batch lane's content-type table in miniature: common
// artifact types by extension (built-in table first — deterministic wire
// metadata independent of the host's /etc/mime.types), then the system
// table, sniffed default application/octet-stream.
func mimeByName(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	builtin := map[string]string{
		".log": "text/plain", ".txt": "text/plain", ".webm": "video/webm",
		".mov": "video/quicktime", ".har": "application/json",
	}
	if m, ok := builtin[ext]; ok {
		return m
	}
	if m := mime.TypeByExtension(ext); m != "" {
		return m
	}
	return "application/octet-stream"
}

// scanAllResultRefs indexes every result JSON's attachment declarations
// in ONE walk: attachment base name → sorted, deduped referencing result
// paths (slash-relative). One index answers the ref question for a whole
// flush round — the previous per-file scanResultRefs re-walked and
// re-parsed the tree PER BIG FILE PER evaluation tick (O(files×jsons):
// a 10k-result tree with one 2 GB video rescanned the entire tree every
// ~200 ms). Tolerant by design: unreadable or unparsable candidates are
// skipped, never fatal.
func scanAllResultRefs(root string) map[string][]string {
	idx := map[string][]string{}
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() || !strings.HasSuffix(p, ".json") {
			return nil
		}
		if info, ierr := d.Info(); ierr != nil || info.Size() > 4<<20 {
			return nil // pathological result JSON: not an attachment carrier
		}
		data, rerr := os.ReadFile(p) //nolint:gosec // G122: the walk is the user's own results dir, the root the tus lane was handed (the attachment-ref index); G304: p is the walk's own path under that root (fix-lint-gosec, R-LG-4, R-LG-5)
		if rerr != nil {
			return nil
		}
		var doc struct {
			Attachments []struct {
				Source string `json:"source"`
			} `json:"attachments"`
		}
		if json.Unmarshal(data, &doc) != nil {
			return nil
		}
		rp, rerr := filepath.Rel(root, p)
		if rerr != nil {
			return nil
		}
		rp = filepath.ToSlash(rp)
		for _, att := range doc.Attachments {
			if att.Source != "" {
				base := path.Base(filepath.ToSlash(att.Source))
				idx[base] = append(idx[base], rp)
			}
		}
		return nil
	})
	for base, refs := range idx {
		sort.Strings(refs)
		out := refs[:0]
		for i, r := range refs {
			if i == 0 || r != out[len(out)-1] {
				out = append(out, r)
			}
		}
		idx[base] = out
	}
	return idx
}

// scanResultRefs is the single-file form (tests, one-off lookups): the
// result JSONs (slash-relative, sorted, deduped) whose declared
// attachments reference rel.
func scanResultRefs(root, rel string) []string {
	return scanAllResultRefs(root)[path.Base(filepath.ToSlash(rel))]
}

// resolveTestRun is the idempotent testrun create both watch (prepare) and
// the tus-routed upload lane use: 201 fresh / 200 existing (the status is
// the reuse signal). executor is the wrapper's context: it pins AT RUN
// CREATION — before any results import — so every finish path inherits it.
// space is the push-time space segment (openspec add-push-space-default):
// this create is often a push's FIRST call and can MINT the project, so
// the explicit choice must ride it exactly like the batch lanes.
func resolveTestRun(ctx context.Context, cl *client, project, ref, title string, executor map[string]any, space string) (testRunView, int, error) {
	var lv testRunView
	body, _ := json.Marshal(pushSpaceBody(map[string]any{"external_ref": ref, "title": title, "executor": executor}, space))
	status := 0
	err := Retry(ctx, 5, time.Second, func() error {
		var data []byte
		var err error
		status, data, err = cl.CallRawStatus(ctx, "POST",
			"/api/v1/projects/"+url.PathEscape(project)+"/testruns",
			"application/json", strings.NewReader(string(body)), nil)
		if err == nil {
			err = json.Unmarshal(data, &lv)
		}
		return err
	})
	return lv, status, err
}

// pushSpaceBody adds the space segment to a create-testrun body when one
// was chosen ("" = no explicit choice — the field stays absent, and the
// server's identity tier decides).
func pushSpaceBody(body map[string]any, space string) map[string]any {
	if space != "" {
		body["space"] = space
	}
	return body
}
