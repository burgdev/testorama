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
	"os/exec"
	"sync"
	"time"
)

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
		pluginID: pluginID,
		log:      log,
		pending:  map[int64]chan *rpcResponse{},
		deadCh:   make(chan struct{}),
		onNotif:  onNotif,
	}
	p.cmd = exec.Command(exe, args...)
	p.cmd.Env = env           // clean env: no os.Environ() anywhere
	setNewProcessGroup(p.cmd) // own process group: kills take the whole tree
	stdin, err := p.cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("plugin %s: stdin pipe: %w", pluginID, err)
	}
	stdout, err := p.cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("plugin %s: stdout pipe: %w", pluginID, err)
	}
	p.stdin = stdin
	p.stderr = newTailBuffer(stderrTailCap)
	p.cmd.Stderr = p.stderr
	if err := p.cmd.Start(); err != nil {
		return nil, fmt.Errorf("plugin %s: start %s: %w", pluginID, exe, err)
	}
	go p.readLoop(stdout)
	go func() {
		err := p.cmd.Wait() // reaps and reports the exit status
		// Orphaned grandchildren: a plugin's children must not outlive
		// it (spec 07 isolation). The leader is dead; anything still in
		// its group gets killed before callers observe the death.
		killProcessGroup(p.cmd.Process)
		p.markDead(err)
	}()
	return p, nil
}

// readLoop pumps stdout lines into pending calls. Notifications from the
// plugin (only "log" exists in v1) go to onNotif; unknown notifications
// are logged at debug. A scan error (oversized line, I/O) kills the
// process: framing cannot recover.
func (p *proc) readLoop(r io.Reader) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 256<<10), maxWireLine)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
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
			p.kill(fmt.Errorf("wrote a non-JSON stdout line"))
			return
		}
		if msg.Method != "" && msg.ID == nil { // notification
			if p.onNotif != nil {
				p.onNotif(msg.Method, msg.Params)
			}
			continue
		}
		if msg.ID == nil {
			continue // stray frame — ignore
		}
		p.mu.Lock()
		ch, ok := p.pending[*msg.ID]
		delete(p.pending, *msg.ID)
		p.mu.Unlock()
		if ok {
			ch <- &rpcResponse{JSONRPC: msg.JSONRPC, ID: *msg.ID, Result: msg.Result, Error: msg.Error}
		}
	}
	if err := sc.Err(); err != nil {
		p.kill(fmt.Errorf("stdout framing failed: %w", err))
	}
}

// writeLine frames nothing — it writes one marshaled line (already
// newline-terminated) to the plugin's stdin under writeMu, bounded by
// ctx. An OS pipe write to a live-but-not-reading plugin blocks
// FOREVER; without the bound, one wedged plugin would hold writeMu for
// the process's lifetime, hang every caller past their budgets, and
// keep even the breaker's kill path hostage. The abandoned goroutine
// stays blocked until the process dies (the breaker kill or Stop) and
// the pipe breaks — bounded by the breaker threshold, not infinity.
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
		return ErrPluginDead
	}
}

// call sends one JSON-RPC request and waits for its response or ctx.
// On ctx cancellation the pending entry is removed (a late response is
// dropped); the process keeps running — one timeout is not a kill.
func (p *proc) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	p.mu.Lock()
	if p.deathErr != nil {
		dead := p.deathErr
		p.mu.Unlock()
		return nil, fmt.Errorf("plugin %s: %w (last exit: %v)", p.pluginID, ErrPluginDead, dead)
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
		return nil, fmt.Errorf("plugin %s: %w: sending %s: %v", p.pluginID, ErrPluginDead, method, werr)
	}

	select {
	case resp := <-ch:
		if resp.Error != nil {
			return nil, fmt.Errorf("plugin %s: %s failed: %s", p.pluginID, method, resp.Error.Error())
		}
		return resp.Result, nil
	case <-ctx.Done():
		p.unpend(id)
		return nil, ctx.Err()
	case <-p.deadCh:
		return nil, fmt.Errorf("plugin %s: %w: waiting for %s", p.pluginID, ErrPluginDead, method)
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

func (p *proc) unpend(id int64) {
	p.mu.Lock()
	delete(p.pending, id)
	p.mu.Unlock()
}

// markDead transitions the process to dead exactly once: all pending
// calls fail with ErrPluginDead. The supervisor learns via deadCh.
func (p *proc) markDead(err error) {
	p.deadOnce.Do(func() {
		p.mu.Lock()
		p.deathErr = err
		pending := p.pending
		p.pending = map[int64]chan *rpcResponse{}
		p.mu.Unlock()
		close(p.deadCh)
		for id, ch := range pending {
			ch <- &rpcResponse{ID: id, Error: &rpcError{Code: rpcCodeInternal, Message: ErrPluginDead.Error()}}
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
func (p *proc) handshake(ctx context.Context, m Manifest, host HostInfo) error {
	res := InitializeResult{}
	raw, err := p.call(ctx, MethodInitialize, InitializeParams{
		Host:         host,
		API:          PluginAPI,
		Capabilities: []string{CapTransform, CapImportFormat, CapIssueTemplate, CapRequestEvent},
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
	// Version: v1 requires an exact echo of the host's API version, and
	// the echoed version must sit inside the manifest's declared range.
	got, perr := parseSemver(res.API)
	if perr != nil {
		return &ProtocolError{PluginID: m.ID, Detail: fmt.Sprintf("initialize result api %q: %v", res.API, perr), Stderr: p.StderrTail()}
	}
	hostRange, _ := parseSemRange(PluginAPIRange)
	manifestRange, _ := parseSemRange(m.API)
	if !hostRange.matches(got) || !manifestRange.matches(got) || res.API != PluginAPI {
		return &IncompatibleError{
			PluginID: m.ID, PluginName: m.Name, PluginVersion: m.Version,
			PluginRange: manifestRange.String(), GotVersion: got.String(),
			HostAPI: PluginAPI, HostRange: PluginAPIRange,
		}
	}
	// Capabilities: the process must implement exactly what the manifest
	// declares (sorted comparison — declaration order is not semantic).
	if !sameSet(res.Capabilities, m.Capabilities) {
		return &ProtocolError{PluginID: m.ID, Detail: fmt.Sprintf(
			"manifest declares capabilities %v but process reports %v — they must match",
			m.Capabilities, res.Capabilities), Stderr: p.StderrTail()}
	}
	return p.notify(ctx, NotifInitialized, map[string]any{})
}

// sameSet compares two string slices ignoring order and duplicates.
func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	seen := map[string]int{}
	for _, s := range a {
		seen[s]++
	}
	for _, s := range b {
		seen[s]--
		if seen[s] < 0 {
			return false
		}
	}
	return true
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
