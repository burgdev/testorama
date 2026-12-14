package plugin

// process.go — the subprocess lane: spawn, JSON-RPC over stdio, crash
// detection, bounded stderr capture. Restart policy and the circuit
// breaker live in host.go's supervisor; this file is transport only.
//
// Isolation model (spec 07 trust tiers): a plugin runs as its own OS
// process — crash isolation by construction — with a CLEAN environment:
// nothing from the host's environment is inherited. The host injects
// only TESTORAMA_PLUGIN_* identity variables plus explicitly configured,
// non-secret-shaped per-plugin entries (config validation enforces that).

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"
)

// readLoopAfterLine is a TEST hook: called after every line the read loop
// has handled and before it reads the next. A test sets it to deschedule
// the loop between reads (the answered-then-exited row's delayed variant,
// F-5). Nil in production; atomic because the loop reads it while a test
// clears it.
var readLoopAfterLine atomic.Pointer[func()]

// maxWireLine is the per-message cap on the stdio wire (64 MiB — result
// batches are the largest payloads). An overlong line is a protocol
// error: the host kills the process (framing is unrecoverable).
const maxWireLine = 64 << 20

// stderrTailCap bounds the captured plugin stderr used in error messages.
const stderrTailCap = 8 << 10

// proc is one live plugin process + its JSON-RPC client.
type proc struct {
	pluginID string
	log      *slog.Logger

	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stderr *tailBuffer

	writeMu sync.Mutex // serializes line writes
	mu      sync.Mutex // guards nextID/pending/dead
	nextID  int64
	pending map[int64]chan *rpcResponse

	deadOnce sync.Once
	deadCh   chan struct{}
	deathErr error
	onNotif  func(method string, params json.RawMessage)
	// drained closes once the read loop has finished the pipe (EOF, or a
	// framing failure it killed the process for): every answer the process
	// wrote before it died is then in its caller's channel, so a caller that
	// finds the death channel closed reads the answer first (the sent
	// contract, design 2.1).
	drained chan struct{}
	// exited closes once cmd.Wait has reaped the process, before the group
	// kill and markDead: the moment the process is really gone, after
	// whatever exit latency the plugin itself had.
	exited chan struct{}
	// readErr is why the read loop stopped short of EOF: the framing
	// failure it killed the process for. nil once drained has closed means
	// the loop read the pipe to a REAL EOF — the parent's copy of the write
	// end was closed after Start, or no EOF could ever come. Guarded by mu,
	// written before drained closes.
	readErr error
	// stopCause is set when the HOST ends this process deliberately (an
	// operator's disable, a reload, the server's stop: markStopping). A
	// written call the stop abandons answers ErrStopped then, never
	// ErrPluginDead, which an unplanned death alone earns. Guarded by mu.
	stopCause error

	// negotiated is the plugin API version agreed at handshake (0 = not
	// handshaken yet). Guarded by mu.
	negotiated semver
	// longResets maps request ids of in-flight long calls (format.convert)
	// to their deadline-reset funcs — a progress notification for that id
	// resets the deadline. Guarded by mu.
	longResets map[int64]func()
}

// envForPlugin builds the clean subprocess environment: identity vars
// first (sorted, deterministic), then explicitly configured entries.
// The host's own environment — including every server secret — is
// deliberately NOT inherited.
func envForPlugin(id, dir string, extra map[string]string) []string {
	env := []string{
		"TESTORAMA_PLUGIN_ID=" + id,
		"TESTORAMA_PLUGIN_API=" + PluginAPI,
		"TESTORAMA_PLUGIN_DIR=" + dir,
	}
	for k, v := range extra {
		env = append(env, k+"="+v)
	}
	return env
}

// spawnProcess starts the plugin executable and wires its stdio.
func spawnProcess(pluginID, exe string, args []string, env []string, log *slog.Logger, onNotif func(string, json.RawMessage)) (*proc, error) {
	p := &proc{
		pluginID:   pluginID,
		log:        log,
		pending:    map[int64]chan *rpcResponse{},
		longResets: map[int64]func(){},
		deadCh:     make(chan struct{}),
		drained:    make(chan struct{}),
		exited:     make(chan struct{}),
		onNotif:    onNotif,
	}
	p.cmd = exec.Command(exe, args...) //nolint:noctx,gosec // the plugin process is ended by its owner's group kill (start's reaper after Wait, and kill on a host stop), never by a context, which would end the child alone (fix-lint-context, R-LC-4); G204: exe is the validated manifest's entrypoint (validateEntrypoint pins a clean ./-relative path with no ..) inside the plugin directory the operator configured (the host's own subprocess), the args the host's own and a clean env, no shell (fix-lint-gosec, R-LG-6)
	p.cmd.Env = env                    // clean env: no os.Environ() anywhere
	setNewProcessGroup(p.cmd)          // own process group: kills take the whole tree
	// The plugin's stdout is OUR pipe, not exec's StdoutPipe. StdoutPipe
	// registers BOTH ends with the command, and Wait closes them when the
	// process exits: the read end under the read loop (its next read fails
	// "file already closed") and an answer the plugin wrote before exiting,
	// still in the pipe, is lost (F-5). Here the read loop OWNS the read end
	// and reads to a real EOF; the parent's write end is closed right after
	// Start (F-8 pins it: left open, no EOF could ever come and the loop
	// would leak with both descriptors, once per spawn), so the pipe reaches
	// EOF once the plugin (and, after the group kill, any grandchild holding
	// it) is gone; Wait touches neither. Made BEFORE the stdin pipe, so a
	// failure here leaves nothing to clean up.
	stdout, stdoutW, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("plugin %s: stdout pipe: %w", pluginID, err)
	}
	p.cmd.Stdout = stdoutW
	stdin, err := p.cmd.StdinPipe()
	if err != nil {
		_, _ = stdout.Close(), stdoutW.Close()
		return nil, fmt.Errorf("plugin %s: stdin pipe: %w", pluginID, err)
	}
	p.stdin = stdin
	p.stderr = newTailBuffer(stderrTailCap)
	p.cmd.Stderr = p.stderr
	if err := p.cmd.Start(); err != nil {
		_, _ = stdout.Close(), stdoutW.Close()
		_ = stdin.Close()
		return nil, fmt.Errorf("plugin %s: start %s: %w", pluginID, exe, err)
	}
	_ = stdoutW.Close() // the child holds its own copy now; ours would keep the pipe from EOF
	go p.readLoop(stdout)
	go func() {
		err := p.cmd.Wait() // reaps and reports the exit status
		close(p.exited)
		// Orphaned grandchildren: a plugin's children must not outlive
		// it (spec 07 isolation). The leader is dead; anything still in
		// its group gets killed before callers observe the death. The
		// kill is best effort (killProcessGroup's contract): an empty
		// group, the usual exit, is the success shape and stays quiet;
		// any other failure is logged with the host's logger, never silent.
		if kerr := killProcessGroup(p.cmd.Process); kerr != nil && !processGroupGone(kerr) {
			p.log.Warn("plugin: process group kill after exit failed", "plugin", p.pluginID, "err", kerr.Error())
		}
		p.markDead(err)
	}()
	return p, nil
}

// readLoop pumps stdout lines into pending calls. Notifications from
// the plugin ("log" and "progress") go to onNotif / the long-call
// deadline reset; unknown notifications are logged at debug. A scan
// error (oversized line, I/O) kills the process: framing cannot recover.
// The loop owns the read end: it closes it when the pipe is finished
// (EOF, or the framing failure it killed the process for), and only then
// reports drained — a real EOF, never a descriptor closed under it.
func (p *proc) readLoop(r *os.File) {
	defer close(p.drained) // the pipe is finished and its read end released: markDead may fail the pending calls
	defer func() { _ = r.Close() }()
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 256<<10), maxWireLine)
	for sc.Scan() {
		if len(sc.Bytes()) > 0 && !p.handleLine(sc.Bytes()) {
			return
		}
		if hook := readLoopAfterLine.Load(); hook != nil {
			(*hook)()
		}
	}
	if err := sc.Err(); err != nil {
		p.mu.Lock()
		p.readErr = err
		p.mu.Unlock()
		p.kill(fmt.Errorf("stdout framing failed: %w", err))
	}
}

// handleLine dispatches one stdout line; false means the loop must stop
// (the process was killed for a framing violation). The line's bytes are
// the scanner's buffer: everything is consumed before the next read.
func (p *proc) handleLine(line []byte) bool {
	var msg struct {
		JSONRPC string          `json:"jsonrpc"`
		ID      *int64          `json:"id"`
		Method  string          `json:"method"`
		Params  json.RawMessage `json:"params"` // notifications carry their payload here
		Result  json.RawMessage `json:"result"` // responses carry it here
		Error   *rpcError       `json:"error"`
	}
	if err := json.Unmarshal(line, &msg); err != nil {
		p.log.Warn("plugin: unreadable stdout line", "plugin", p.pluginID, "err", err.Error())
		p.mu.Lock()
		p.readErr = fmt.Errorf("wrote a non-JSON stdout line: %w", err)
		p.mu.Unlock()
		p.kill(fmt.Errorf("wrote a non-JSON stdout line"))
		return false
	}
	if msg.Method != "" && msg.ID == nil { // notification
		if msg.Method == NotifProgress {
			p.resetProgressDeadline(msg.Params)
			return true
		}
		if p.onNotif != nil {
			p.onNotif(msg.Method, msg.Params)
		}
		return true
	}
	if msg.ID == nil {
		return true // a stray frame is ignored
	}
	p.mu.Lock()
	ch, ok := p.pending[*msg.ID]
	delete(p.pending, *msg.ID)
	p.mu.Unlock()
	if ok {
		ch <- &rpcResponse{JSONRPC: msg.JSONRPC, ID: *msg.ID, Result: msg.Result, Error: msg.Error}
	}
	return true
}

// resetProgressDeadline handles one plugin→host progress notification:
// the in-flight long call with the matching id gets its deadline pushed
// out (a healthy long convert must never trip the hang breaker).
// Unknown ids and malformed params are ignored — progress is best-effort
// liveness, not protocol.
func (p *proc) resetProgressDeadline(params json.RawMessage) {
	var pp ProgressParams
	if err := json.Unmarshal(params, &pp); err != nil || pp.ID == 0 {
		return
	}
	p.mu.Lock()
	reset := p.longResets[pp.ID]
	p.mu.Unlock()
	if reset != nil {
		reset()
	}
}

// NegotiatedAPI returns the plugin API version negotiated at handshake
// ("" before the handshake completes).
func (p *proc) NegotiatedAPI() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.negotiated == (semver{}) {
		return ""
	}
	return p.negotiated.String()
}

// writeLine frames nothing — it writes one marshaled line (already
// newline-terminated) to the plugin's stdin under writeMu, bounded by
// ctx. An OS pipe write to a live-but-not-reading plugin blocks
// FOREVER; without the bound, one wedged plugin would hold writeMu for
// the process's lifetime, hang every caller past their budgets, and
// keep even the breaker's kill path hostage. The abandoned goroutine
// stays blocked until the process dies (the breaker kill or Stop) and
// the pipe breaks — bounded by the breaker threshold, not infinity.
//
// When the process dies with a write in flight, the write's own outcome
// is what the caller may report (see the death arm below): a write that
// completed was SENT, a failed or unreported one was not.
func (p *proc) writeLine(ctx context.Context, line []byte) error {
	done := make(chan error, 1)
	go func() {
		// Lock INSIDE the goroutine: the mutex can be held indefinitely
		// by a wedged writer, so acquiring it on the caller's goroutine
		// would re-introduce the very hang this bounds.
		p.writeMu.Lock()
		_, err := p.stdin.Write(line)
		p.writeMu.Unlock()
		done <- err
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	case <-p.deadCh:
		// The process died with this write in flight or its result not
		// yet read. The WRITE's own outcome decides what the caller may
		// report: a write that completed was sent — the process died
		// after it, ErrPluginDead's one lawful case — while a failed one,
		// or one the pipe never reports within the abandon grace, never
		// provably reached the plugin.
		select {
		case err := <-done:
			return err
		case <-time.After(writeAbandonGrace):
			return errWriteAbandoned
		}
	}
}

// call sends one JSON-RPC request and waits for its response or ctx.
// On ctx cancellation the pending entry is removed (a late response is
// dropped); the process keeps running — one timeout is not a kill.
//
// THE SENTINEL LAW (the triage seam's contract; longCall obeys it too):
// ErrPluginDead is returned only AFTER the request was written, by a
// process that then died before it answered. Every failure before that
// — a process already dead when the call arrived, a write that failed or
// was abandoned — is ErrNotSent: nothing reached the plugin, so nothing
// is its doing.
func (p *proc) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	p.mu.Lock()
	if p.deathErr != nil {
		dead := p.deathErr
		p.mu.Unlock()
		return nil, p.notSent(method, fmt.Errorf("the process already exited (%w)", dead))
	}
	p.nextID++
	id := p.nextID
	ch := make(chan *rpcResponse, 1)
	p.pending[id] = ch
	p.mu.Unlock()

	line, err := json.Marshal(rpcRequest{JSONRPC: "2.0", ID: id, Method: method, Params: params})
	if err != nil {
		p.unpend(id)
		return nil, fmt.Errorf("plugin %s: encode %s: %w", p.pluginID, method, err)
	}
	if werr := p.writeLine(ctx, append(line, '\n')); werr != nil {
		p.unpend(id)
		if errors.Is(werr, context.DeadlineExceeded) || errors.Is(werr, context.Canceled) {
			return nil, werr
		}
		p.kill(fmt.Errorf("stdin write failed: %w", werr))
		return nil, p.notSent(method, werr)
	}

	select {
	case resp := <-ch:
		if raw, err, ok := p.settle(method, resp); ok {
			return raw, err
		}
		return nil, p.deadErr(method)
	case <-ctx.Done():
		p.unpend(id)
		return nil, ctx.Err()
	case <-p.deadCh:
		return p.deadSettle(method, ch)
	}
}

// notify sends a notification (no id, no response). Bounded by ctx for
// the same reason as call: a deaf plugin must not wedge the caller.
func (p *proc) notify(ctx context.Context, method string, params any) error {
	line, err := json.Marshal(rpcRequest{JSONRPC: "2.0", Method: method, Params: params})
	if err != nil {
		return fmt.Errorf("plugin %s: encode %s: %w", p.pluginID, method, err)
	}
	if err := p.writeLine(ctx, append(line, '\n')); err != nil {
		return fmt.Errorf("plugin %s: send %s: %w", p.pluginID, method, err)
	}
	return nil
}

// longCall sends one request whose deadline can be RESET by plugin
// progress notifications (format.convert's large budget) and can be
// CANCELED from the host side. Semantics:
//
//   - budget is the per-method timeout (NOT DefaultCallTimeout — a slow
//     healthy convert must not trip the hang breaker and disable the
//     plugin).
//   - every NotifProgress for this call's id pushes the deadline out
//     to now+budget again (liveness proof).
//   - when ctx ends (caller gave up or the outer deadline hit), the
//     host sends NotifCancel{ID} so a well-behaved plugin aborts, and
//     returns ctx.Err() without waiting for the (canceled) response.
func (p *proc) longCall(ctx context.Context, method string, params any, budget time.Duration) (json.RawMessage, error) {
	if budget <= 0 {
		budget = DefaultCallTimeout
	}
	p.mu.Lock()
	if p.deathErr != nil {
		dead := p.deathErr
		p.mu.Unlock()
		return nil, p.notSent(method, fmt.Errorf("the process already exited (%w)", dead))
	}
	p.nextID++
	id := p.nextID
	ch := make(chan *rpcResponse, 1)
	p.pending[id] = ch
	// Deadline machinery: a fresh timer per window; progress resets it.
	timer := time.NewTimer(budget)
	reset := func() {
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(budget)
	}
	p.longResets[id] = reset
	p.mu.Unlock()
	unregister := func() {
		p.mu.Lock()
		delete(p.pending, id)
		delete(p.longResets, id)
		p.mu.Unlock()
		timer.Stop()
	}
	defer unregister()

	line, err := json.Marshal(rpcRequest{JSONRPC: "2.0", ID: id, Method: method, Params: params})
	if err != nil {
		return nil, fmt.Errorf("plugin %s: encode %s: %w", p.pluginID, method, err)
	}
	wctx, wcancel := context.WithTimeout(ctx, minDuration(budget, DefaultCallTimeout))
	werr := p.writeLine(wctx, append(line, '\n'))
	wcancel()
	if werr != nil {
		if errors.Is(werr, context.DeadlineExceeded) || errors.Is(werr, context.Canceled) {
			return nil, werr
		}
		p.kill(fmt.Errorf("stdin write failed: %w", werr))
		return nil, p.notSent(method, werr)
	}

	select {
	case resp := <-ch:
		if raw, err, ok := p.settle(method, resp); ok {
			return raw, err
		}
		return nil, p.deadErr(method)
	case <-timer.C:
		// No progress within the window: genuinely hung (or a plugin that
		// never sends progress on a very long convert — the budget is the
		// contract; send cancel so the plugin can stop).
		unregister()
		p.notifyCancel(id) //nolint:contextcheck // cancel rides its own bounded deadline; the caller's ctx is done or expired here
		return nil, &TimeoutError{PluginID: p.pluginID, Method: method, Timeout: budget}
	case <-ctx.Done():
		unregister()
		p.notifyCancel(id) //nolint:contextcheck // cancel rides its own bounded deadline; this ctx is done by definition
		return nil, ctx.Err()
	case <-p.deadCh:
		return p.deadSettle(method, ch)
	}
}

// notSent answers ErrNotSent for a request that never reached the
// process; why names what stopped it.
func (p *proc) notSent(method string, why error) error {
	return fmt.Errorf("plugin %s: %w: %s: %w", p.pluginID, ErrNotSent, method, why)
}

// diedWaiting answers the one lawful ErrPluginDead: the request was
// written and the process died before it answered, unplanned.
func (p *proc) diedWaiting(method string) error {
	return fmt.Errorf("plugin %s: %w: waiting for %s", p.pluginID, ErrPluginDead, method)
}

// settle reads a WRITTEN call's answer: the plugin's own answer, or the
// JSON-RPC error it answered with. ok is false for the host's death
// marker, which is not an answer.
func (p *proc) settle(method string, resp *rpcResponse) (json.RawMessage, error, bool) {
	if resp.died {
		return nil, nil, false
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("plugin %s: %s failed: %s", p.pluginID, method, resp.Error.Error()), true
	}
	return resp.Result, nil, true
}

// deadSettle answers a WRITTEN call that finds the process dead. The
// answer comes first: a plugin that answered and then exited is answered,
// never dead — with both channels ready, Go's select would otherwise pick
// between them at random (the sent contract, design 2.1). Without an
// answer, the death's kind: the host's own deliberate stop (ErrStopped) or
// an unplanned death (ErrPluginDead).
func (p *proc) deadSettle(method string, ch <-chan *rpcResponse) (json.RawMessage, error) {
	select {
	case resp := <-ch:
		if raw, err, ok := p.settle(method, resp); ok {
			return raw, err
		}
	default:
	}
	return nil, p.deadErr(method)
}

// deadErr answers a written call whose process died without answering it:
// ErrStopped when the host stopped the process deliberately (which is
// ErrNotSent for a breaker's purposes: nothing is the plugin's doing), and
// only for an unplanned death ErrPluginDead.
func (p *proc) deadErr(method string) error {
	p.mu.Lock()
	cause := p.stopCause
	p.mu.Unlock()
	if cause != nil {
		return fmt.Errorf("plugin %s: %w: %w: waiting for %s (the host stopped the process: %w)", p.pluginID, ErrStopped, ErrNotSent, method, cause)
	}
	return p.diedWaiting(method)
}

// markStopping records that the HOST is ending this process deliberately
// (an operator's disable, a reload, the server's stop). From here on a
// written call the stop abandons answers ErrStopped, never ErrPluginDead.
// Idempotent: the first cause stays.
func (p *proc) markStopping(cause error) {
	p.mu.Lock()
	if p.stopCause == nil {
		p.stopCause = cause
	}
	p.mu.Unlock()
}

// stoppedByHost reports whether the HOST ended this process deliberately:
// markStopping recorded a cause (an operator's disable, a reload, the
// server's stop). Its death or its failed handshake is then the stop it
// is, never a crash (design 2.1, THE SENT CONTRACT).
func (p *proc) stoppedByHost() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.stopCause != nil
}

// errWriteAbandoned is writeLine's answer when the process died with a
// write in flight and the pipe did not report the write's fate within
// the abandon grace. Real processes almost never reach it: the kernel
// fails a pipe write at once once the dead process's end is closed, and
// exec.Cmd.Wait closes the host's end of stdin before markDead runs,
// which unblocks a pending write at once. The grace is the fallback for a
// pipe some other process still holds open; then the request may not have
// reached the plugin, and is reported as not sent.
var errWriteAbandoned = errors.New("the process exited while the request was being written")

// writeAbandonGrace bounds that wait.
const writeAbandonGrace = time.Second

// notifyCancel best-effort sends the cancel notification for one call
// id (bounded: a deaf plugin must not wedge the cancel path — the
// process kill / breaker remains the hard stop).
func (p *proc) notifyCancel(id int64) {
	// Deliberately DETACHED: the caller's context is already done when
	// a cancel fires (that is WHY it fires) — a fresh bounded context
	// is the only one that could ever carry the write.
	cctx, cancel := context.WithTimeout(context.Background(), DefaultShutdownGrace)
	defer cancel()
	_ = p.notify(cctx, NotifCancel, CancelParams{ID: id})
}

func (p *proc) unpend(id int64) {
	p.mu.Lock()
	delete(p.pending, id)
	p.mu.Unlock()
}

// markDead transitions the process to dead exactly once. The read loop
// gets its moment to finish the pipe FIRST (drained): every answer the
// process wrote before dying is then in its caller's channel, and the
// caller reads the answer before the death (the sent contract — a
// answered call is never a death). Swapping the pending table before the
// loop ran would drop an answer still sitting in the pipe. The wait is
// bounded: a pipe some other process still holds open never reaches EOF.
// Then every pending call fails with the death's kind — ErrStopped for a
// deliberate stop, ErrPluginDead for an unplanned death — and the
// supervisor learns via deadCh.
func (p *proc) markDead(err error) {
	p.deadOnce.Do(func() {
		select {
		case <-p.drained:
		case <-time.After(writeAbandonGrace):
		}
		p.mu.Lock()
		p.deathErr = err
		pending := p.pending
		p.pending = map[int64]chan *rpcResponse{}
		p.mu.Unlock()
		close(p.deadCh)
		for id, ch := range pending {
			// The marker rides only into an empty slot: a slot that holds the
			// plugin's real answer keeps it (the caller reads the answer
			// first, deadSettle), and a caller that already left by another
			// arm would otherwise leave this send waiting forever.
			select {
			case ch <- &rpcResponse{ID: id, died: true, Error: &rpcError{Code: rpcCodeInternal, Message: ErrPluginDead.Error()}}:
			default:
			}
		}
	})
}

// kill terminates the process (host-initiated: framing error or circuit
// breaker). The whole process GROUP dies — a plugin's children must
// never outlive it (spec 07 isolation). Idempotent.
func (p *proc) kill(cause error) {
	p.log.Warn("plugin: killing process", "plugin", p.pluginID, "cause", cause.Error())
	if p.cmd.Process != nil {
		if err := killProcessGroup(p.cmd.Process); err != nil {
			_ = p.cmd.Process.Kill() // no group support / empty group: single pid
		}
	}
}

// Dead exposes the death channel (closed when the process exited).
func (p *proc) Dead() <-chan struct{} { return p.deadCh }

// StderrTail returns the captured stderr tail.
func (p *proc) StderrTail() string { return p.stderr.String() }

// tailBuffer keeps the LAST n bytes written to it (stderr diagnostics).
type tailBuffer struct {
	mu  sync.Mutex
	buf []byte
	max int
}

func newTailBuffer(max int) *tailBuffer { return &tailBuffer{max: max} }

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf = append(t.buf, p...)
	if len(t.buf) > t.max {
		t.buf = t.buf[len(t.buf)-t.max:]
	}
	return len(p), nil
}

func (t *tailBuffer) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.buf)
}

// handshakeDeadline derives the budget label for a deadline-exceeded
// error (clamped at 0: an already-expired deadline has no meaningful
// remaining budget, not a negative one).
func handshakeDeadline(ctx context.Context) time.Duration {
	if d, ok := ctx.Deadline(); ok {
		if r := time.Until(d); r > 0 {
			return r
		}
	}
	return 0
}

// handshake performs the initialize/initialized exchange and validates
// the plugin's answer against the manifest (version + identity + caps).
// All mismatches return errors naming both sides.
//
// Version law (api field, 1.1.0): the plugin returns the version it
// will speak; the host accepts any answer inside BOTH ranges (the
// host's supported range ∩ the manifest's declared range) and records
// the negotiated version — 1.0.0's exact-echo requirement is gone. A
// 1.0.0-era plugin naturally answers "1.0.0" (it only knows that),
// which is inside both ranges: both directions of the compat gate
// ride this rule.
//
// Capability law: capabilities normalize (bare 1.0.0 aliases → canonical
// grammar names) on BOTH sides. The process must implement at least
// what the manifest declares; EXTRA capabilities in the handshake are
// tolerated with a warning (wire-tolerant) while the manifest itself
// stays strict (unknown names there fail at load).
func (p *proc) handshake(ctx context.Context, m Manifest, host HostInfo) error {
	res := InitializeResult{}
	raw, err := p.call(ctx, MethodInitialize, InitializeParams{
		Host:         host,
		API:          PluginAPI,
		Capabilities: []string{CapResultsFormat, CapDefectsTemplate, CapResultsTransform, CapRequestsGate},
		APIRange:     PluginAPIRange,
	})
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return &TimeoutError{PluginID: m.ID, Method: MethodInitialize, Timeout: handshakeDeadline(ctx)}
		}
		return fmt.Errorf("plugin %s: initialize: %w", m.ID, err)
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return &ProtocolError{PluginID: m.ID, Detail: fmt.Sprintf("initialize result is not valid JSON for the contract: %v", err), Stderr: p.StderrTail()}
	}
	// Identity: the process must be the plugin the manifest claims.
	if res.Plugin.ID != m.ID {
		return &ProtocolError{PluginID: m.ID, Detail: fmt.Sprintf("manifest id %q but process reports %q — wrong entrypoint?", m.ID, res.Plugin.ID), Stderr: p.StderrTail()}
	}
	// Version: the answer must parse and sit inside BOTH ranges (the
	// manifest's declared range and the host's supported range).
	got, perr := parseSemver(res.API)
	if perr != nil {
		return &ProtocolError{PluginID: m.ID, Detail: fmt.Sprintf("initialize result api %q: %v", res.API, perr), Stderr: p.StderrTail()}
	}
	hostRange, _ := parseSemRange(PluginAPIRange)
	manifestRange, _ := parseSemRange(m.API)
	if !hostRange.matches(got) || !manifestRange.matches(got) {
		return &IncompatibleError{
			PluginID: m.ID, PluginName: m.Name, PluginVersion: m.Version,
			PluginRange: manifestRange.String(), GotVersion: got.String(),
			HostAPI: PluginAPI, HostRange: PluginAPIRange,
		}
	}
	p.mu.Lock()
	p.negotiated = got
	p.mu.Unlock()
	// Capabilities: the process must implement everything the manifest
	// declares; extras are tolerated (warning) — unknown future
	// capabilities ride the wire-tolerant side of the strictness split.
	// Both sides speak canonical grammar names (alpha: no aliases).
	declared := uniqueCapabilities(m.Capabilities)
	reported := uniqueCapabilities(res.Capabilities)
	for _, want := range declared {
		if !containsStr(reported, want) {
			return &ProtocolError{PluginID: m.ID, Detail: fmt.Sprintf(
				"manifest declares capability %q but the process does not report it (reports %v)",
				want, res.Capabilities), Stderr: p.StderrTail()}
		}
	}
	for _, got0 := range reported {
		if _, known := capabilityByGrammar(got0); !known && !containsStr(declared, got0) {
			p.log.Warn("plugin: handshake reports unknown capability (tolerated; declare it in a future manifest)",
				"plugin", m.ID, "capability", got0)
		}
	}
	return p.notify(ctx, NotifInitialized, map[string]any{})
}

// uniqueCapabilities deduplicates one capability list in order.
// Canonicalization is gone with the aliases (alpha law): a name is
// either the registry spelling or the caller's tolerance decision —
// manifest declarations were already validated at load, and reported
// handshake capabilities pass through so the caller can warn.
func uniqueCapabilities(caps []string) []string {
	out := make([]string, 0, len(caps))
	for _, c := range caps {
		if !containsStr(out, c) {
			out = append(out, c)
		}
	}
	return out
}

func containsStr(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// waitGone waits until the process exited or the grace period elapses.
func (p *proc) waitGone(grace time.Duration) {
	select {
	case <-p.deadCh:
	case <-time.After(grace):
		p.kill(errors.New("shutdown grace exceeded"))
		<-p.deadCh
	}
}
