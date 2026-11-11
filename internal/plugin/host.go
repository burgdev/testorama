package plugin

// host.go — the plugin host: discovery from the configured dir, load
// (manifest validation + version negotiation), start (subprocess +
// handshake), health, crash-restart with backoff, circuit breaker, and
// unload. This is the slice-1 core; the server wires it into reload
// hooks and the ingest/event pipelines in slice 2.
//
// Lifecycle states per plugin:
//
//	discovered → loaded → starting → running ⇄ restarting → stopped
//	                                    ↘ (permanent refusal or N
//	                                       consecutive failures) → disabled

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/version"
)

// State is a plugin's lifecycle state.
type State string

// Lifecycle states.
const (
	StateLoaded     State = "loaded"     // manifest validated, never started
	StateStarting   State = "starting"   // process spawning / handshaking
	StateRunning    State = "running"    // handshake complete
	StateRestarting State = "restarting" // crashed, in backoff
	StateDisabled   State = "disabled"   // refused (permanent) or circuit-open
	StateStopped    State = "stopped"    // host unloaded it
)

// settled reports states Start/Stop wait for.
func (s State) settled() bool { return s == StateRunning || s == StateDisabled || s == StateStopped }

// PluginOptions are per-plugin overrides (from plugins.yaml; unknown-id
// overrides are logged, not fatal).
type PluginOptions struct {
	Enabled *bool
	Args    []string
	Env     map[string]string
	Timeout time.Duration  // 0 → host default
	Fail    FailPolicyName // "" → manifest → default
	Digest  string         // "sha256:<hex>" entrypoint pin; "" = unpinned
}

// Options configures the Host.
type Options struct {
	// Enabled gates the whole subsystem (plugins.yaml `enabled`).
	Enabled bool
	// Dir is the plugin root directory (absolute).
	Dir string
	// Timeout is the default per-call budget (0 → DefaultCallTimeout).
	Timeout time.Duration
	// Fail is the default transform fail policy ("" → fail-open).
	Fail FailPolicyName
	// HandshakeTimeout bounds each initialize exchange (0 → default).
	HandshakeTimeout time.Duration
	// Backoff is the first restart delay (0 → default; doubles up to
	// MaxBackoff per consecutive crash).
	Backoff time.Duration
	// MaxConsecutiveFailures is the circuit-breaker threshold (0 → 3).
	MaxConsecutiveFailures int
	// Plugins holds per-id overrides.
	Plugins map[string]PluginOptions
	// RequiredIDs names plugins that MUST reach running at Start (the
	// bundled first-party plugins — junit/OTR are required functionality;
	// a missing/broken one fails startup loudly instead of degrading).
	RequiredIDs []string
	// ConvertTimeout is the format.convert budget (0 → default). NOT the
	// generic call budget: a slow healthy convert must not trip the hang
	// breaker; progress notifications reset this deadline.
	ConvertTimeout time.Duration
	// DetectTimeout is the format.detect budget (0 → default).
	DetectTimeout time.Duration
	// Scratch caps for format.convert output validation (0 → defaults).
	ScratchMaxFiles      int
	ScratchMaxFileBytes  int64
	ScratchMaxTotalBytes int64
	// Credential resolves a plugin's named credential (plugins.yaml
	// `credential: <name>` — the imports.yaml pattern). Called at spawn;
	// the values ride the private stdio wire via config.deliver, never
	// the subprocess environment, never the manifest. Nil = no credential.
	Credential func(pluginID string) (name string, values map[string]string)
}

// Host owns every plugin process. Construct with NewHost, then Load,
// Start; Stop unloads everything. Safe for concurrent use.
type Host struct {
	opts    Options
	log     *slog.Logger
	auditFn AuditFunc

	mu      sync.Mutex
	plugins []*pluginState // sorted by id (Load)

	// heartbeats: the fan-out loop runs at most once per host.
	heartbeating bool

	wg      sync.WaitGroup
	stopped bool
}

// worstCaseSettle bounds Start's settle wait: the longest path to a
// settled state is MaxConsecutiveFailures handshake attempts (each ≤
// HandshakeTimeout) separated by the full backoff ladder, plus slack
// for spawn/reap overhead. With defaults that is 3×10 s + 250 ms +
// 500 ms = 30.75 s — a fixed 30 s settle window would race it.
func (o Options) worstCaseSettle() time.Duration {
	n := o.MaxConsecutiveFailures
	if n < 1 {
		n = 1
	}
	total := time.Duration(n) * o.HandshakeTimeout
	b := o.Backoff
	for i := 1; i < n; i++ {
		total += b
		b = minDuration(b*2, MaxBackoff)
	}
	return total + 5*time.Second
}

// NewHost builds a host. log may be nil (slog default); audit may be nil.
func NewHost(opts Options, log *slog.Logger, audit AuditFunc) *Host {
	if log == nil {
		log = slog.Default()
	}
	if opts.Timeout <= 0 {
		opts.Timeout = DefaultCallTimeout
	}
	if opts.ConvertTimeout <= 0 {
		opts.ConvertTimeout = DefaultConvertTimeout
	}
	if opts.DetectTimeout <= 0 {
		opts.DetectTimeout = DefaultDetectTimeout
	}
	if opts.ScratchMaxFiles <= 0 {
		opts.ScratchMaxFiles = DefaultScratchMaxFiles
	}
	if opts.ScratchMaxFileBytes <= 0 {
		opts.ScratchMaxFileBytes = DefaultScratchMaxFileBytes
	}
	if opts.ScratchMaxTotalBytes <= 0 {
		opts.ScratchMaxTotalBytes = DefaultScratchMaxTotalBytes
	}
	if opts.Fail == "" {
		opts.Fail = FailOpen
	}
	if opts.Fail != FailOpen && opts.Fail != FailClosed {
		opts.Fail = FailOpen
	}
	if opts.HandshakeTimeout <= 0 {
		opts.HandshakeTimeout = DefaultHandshakeTO
	}
	if opts.Backoff <= 0 {
		opts.Backoff = DefaultBackoff
	}
	if opts.MaxConsecutiveFailures <= 0 {
		opts.MaxConsecutiveFailures = DefaultMaxConsecutive
	}
	if opts.Plugins == nil {
		opts.Plugins = map[string]PluginOptions{}
	}
	return &Host{opts: opts, log: log, auditFn: audit}
}

// pluginState is one managed plugin.
type pluginState struct {
	manifest Manifest
	opts     PluginOptions
	host     *Host

	mu       sync.Mutex
	state    State
	lastErr  string
	lastErrV error // terminal failure (keeps the errors.As chain alive)
	restarts int
	consec   int // consecutive crash/handshake failures (stable-uptime reset)
	consecTO int // consecutive call timeouts (reset by any success)
	proc     *proc
	upSince  time.Time // when the current process came up (streak reset)
	formats  []ImportFormat
	// descriptors are the format.describe answers (plugin API ≥ 1.1);
	// for 1.0.x plugins they stay nil and `formats` carries the legacy
	// importFormats.list shapes instead (one-cycle compat adapter).
	descriptors []FormatDescriptor
	// negotiated is the plugin API version agreed at handshake ("" =
	// 1.0.0-era / not yet handshaken).
	negotiated string
	// Dispatch accounting (slice 2a): pending = transform jobs admitted
	// but not completed; dropped = dead-lettered at admission. Surfaced
	// in Statuses — the operator-visible DLQ signal.
	pending int
	dropped int
	// lastHealth is the most recent health.check view (heartbeat fan-out
	// or an explicit Health call), with its wall-clock time.
	lastHealth   HealthResult
	lastHealthAt time.Time
	changed      chan struct{} // closed+recreated on every state change
	stopOnce     sync.Once
	stopCh       chan struct{}
}

// Load discovers and validates plugins (no processes started). It is the
// version-negotiation gate: a manifest whose api range excludes the host
// plugin API is refused here, with the error naming both sides.
func (h *Host) Load(ctx context.Context) error {
	if !h.opts.Enabled {
		return nil
	}
	if h.opts.Dir == "" {
		return fmt.Errorf("plugin: dir is required when plugins are enabled")
	}
	if !filepath.IsAbs(h.opts.Dir) {
		return fmt.Errorf("plugin: dir %q must be an absolute path", h.opts.Dir)
	}
	ents, err := os.ReadDir(h.opts.Dir)
	if err != nil {
		return fmt.Errorf("plugin: read dir: %w", err)
	}

	var loaded []*pluginState
	for _, e := range ents {
		if !e.IsDir() {
			continue // READMEs, dot-dirs, stray files are not plugins
		}
		dir := filepath.Join(h.opts.Dir, e.Name())
		mf := filepath.Join(dir, ManifestFile)
		if _, err := os.Stat(mf); err != nil {
			h.log.Debug("plugin: skipping dir without manifest", "dir", dir)
			continue
		}
		m, err := LoadManifest(dir)
		if err != nil {
			return err // loud: a broken manifest fails the load (spec 09)
		}
		h.audit(AuditDiscovered, m.ID, "", string(StateLoaded), "manifest found in "+dir)
		rng, err := parseSemRange(m.API)
		if err != nil {
			return fmt.Errorf("plugin manifest %s: api: %w", mf, err)
		}
		// Load gate (1.1.0 law): the manifest range must INTERSECT the
		// host range — the exact common version is pinned at handshake
		// (a "=1.0.0" plugin runs against a 1.1.0 host speaking 1.0.0;
		// both directions of the compat gate ride this).
		hostRange, _ := parseSemRange(PluginAPIRange)
		if !rng.intersects(hostRange) {
			inc := &IncompatibleError{
				PluginID: m.ID, PluginName: m.Name, PluginVersion: m.Version,
				PluginRange: rng.String(), HostAPI: PluginAPI, HostRange: PluginAPIRange,
			}
			h.audit(AuditRejected, m.ID, string(StateLoaded), string(StateDisabled), inc.Error())
			return inc
		}
		// Supply-chain pin (spec 07): hash the entrypoint when pinned.
		ov := h.opts.Plugins[m.ID]
		if err := checkEntrypoint(m, ov.Digest); err != nil {
			h.audit(AuditRejected, m.ID, string(StateLoaded), string(StateDisabled), err.Error())
			return err
		}
		loaded = append(loaded, &pluginState{
			manifest: m,
			opts:     ov,
			host:     h,
			state:    StateLoaded,
			changed:  make(chan struct{}),
			stopCh:   make(chan struct{}),
		})
		h.audit(AuditLoaded, m.ID, string(StateLoaded), string(StateLoaded), "version "+m.Version+" api "+m.API)
	}
	// Overrides for ids that no dir provides: stale config, log loudly.
	known := map[string]bool{}
	for _, p := range loaded {
		known[p.manifest.ID] = true
	}
	for id := range h.opts.Plugins {
		if !known[id] {
			h.log.Warn("plugin: config override for unknown plugin id (no such dir/manifest)", "id", id, "dir", h.opts.Dir)
		}
	}
	sort.Slice(loaded, func(i, j int) bool { return loaded[i].manifest.ID < loaded[j].manifest.ID })
	h.mu.Lock()
	h.plugins = loaded
	h.mu.Unlock()
	return nil
}

// checkEntrypoint is the supply-chain gate (D-S1.6), run at load AND
// before every spawn: symlinked entrypoints are refused outright (a
// re-pointable symlink is the cheap TOCTOU vector between digest read
// and exec), and a pinned entrypoint must hash to its pin.
func checkEntrypoint(m Manifest, pin string) error {
	if fi, err := os.Lstat(m.EntrypointPath()); err == nil {
		if fi.Mode()&os.ModeSymlink != 0 {
			return &EntrypointError{PluginID: m.ID, Path: m.EntrypointPath(),
				Reason: "symlinked entrypoints are refused (a symlink can be re-pointed between the digest check and exec — hard-link or copy the binary)"}
		}
	} else if pin != "" {
		return &DigestError{PluginID: m.ID, Path: m.EntrypointPath(), Want: pin, Got: "unreadable: " + err.Error()}
	}
	if pin == "" {
		return nil
	}
	want := strings.TrimPrefix(pin, "sha256:")
	raw, err := os.ReadFile(m.EntrypointPath())
	if err != nil {
		return &DigestError{PluginID: m.ID, Path: m.EntrypointPath(), Want: pin, Got: "unreadable: " + err.Error()}
	}
	sum := sha256.Sum256(raw)
	got := hex.EncodeToString(sum[:])
	if got != want {
		return &DigestError{PluginID: m.ID, Path: m.EntrypointPath(), Want: pin, Got: "sha256:" + got}
	}
	return nil
}

// Start brings up every enabled plugin and waits for each to settle
// (running or disabled). It returns a joined error of every plugin that
// refused — transient first-boot failures are retried with backoff and
// end in the circuit breaker (disabled), so Start errors are terminal
// states, not races.
func (h *Host) Start(ctx context.Context) error {
	if !h.opts.Enabled {
		return nil
	}
	h.mu.Lock()
	if h.stopped {
		h.mu.Unlock()
		return nil
	}
	ps := append([]*pluginState(nil), h.plugins...)
	h.mu.Unlock()

	var errs []error
	for _, p := range ps {
		if !p.enabledByConfig() {
			p.setState(StateDisabled, "disabled by config (plugins.yaml)")
			continue
		}
		h.wg.Add(1)
		go func(p *pluginState) {
			p.supervise() // supervise owns its own wg.Done
		}(p)
	}
	// Wait for every started plugin to settle (running/disabled/stopped)
	// or the context to give up. A settled-disabled plugin fails Start.
	// The budget is DERIVED from the worst breaker path (N handshake
	// attempts + the full backoff ladder): a hard-coded window below that
	// would race the breaker and surface a generic deadline error where
	// the typed disable belongs.
	settleCtx, cancel := context.WithTimeout(ctx, h.opts.worstCaseSettle())
	defer cancel()
	for _, p := range ps {
		if err := p.waitSettled(settleCtx); err != nil {
			errs = append(errs, err)
		}
	}
	// Required plugins (bundled first-party functionality): anything the
	// operator marked required that did not reach running fails Start
	// loudly — a missing/broken bundled plugin is a startup error, never
	// a silently degraded format set (review round 1).
	for _, id := range h.opts.RequiredIDs {
		p := h.find(id)
		if p == nil {
			errs = append(errs, &RequiredPluginError{PluginID: id, State: StateLoaded, LastErr: "not discovered in the plugin dir"})
			continue
		}
		if st := p.curState(); st != StateRunning {
			errs = append(errs, &RequiredPluginError{PluginID: id, State: st, LastErr: p.errDetail()})
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("plugin: start failed: %w", errors.Join(errs...))
	}
	return nil
}

// Stop unloads every plugin: shutdown notification, grace period, kill,
// state stopped. Idempotent.
func (h *Host) Stop(ctx context.Context) {
	h.mu.Lock()
	if h.stopped {
		h.mu.Unlock()
		return
	}
	h.stopped = true
	ps := append([]*pluginState(nil), h.plugins...)
	h.mu.Unlock()

	for _, p := range ps {
		p.stopOnce.Do(func() { close(p.stopCh) })
	}
	done := make(chan struct{})
	go func() { h.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-ctx.Done():
		h.mu.Lock()
		for _, p := range h.plugins {
			if pr := p.getProc(); pr != nil {
				pr.kill(fmt.Errorf("stop deadline exceeded"))
			}
		}
		h.mu.Unlock()
		<-done
	}
}

// supervise is the per-plugin lifecycle loop: spawn → handshake → serve;
// on crash, backoff and retry; after MaxConsecutiveFailures consecutive
// failures (or a permanent refusal) disable the plugin (circuit breaker,
// spec 07) and stop.
func (p *pluginState) supervise() {
	defer p.host.wg.Done()
	h := p.host
	backoff := h.opts.Backoff
	crashed := false // this process is a crash recovery
	for {
		select {
		case <-p.stopCh:
			p.setState(StateStopped, "")
			h.audit(AuditStopped, p.manifest.ID, string(StateLoaded), string(StateStopped), "host unload before start")
			return
		default:
		}
		if p.curState() == StateDisabled {
			// An operator disable landed while this loop slept in backoff
			// (admin API, slice 2b): stop supervising — DisablePlugin already
			// audited the transition and cleared any attached process.
			return
		}
		pr, err := p.spawnAndHandshake()
		if err != nil {
			p.noteCrashFailure(err)
			if isPermanent(err) {
				h.audit(AuditRejected, p.manifest.ID, string(StateStarting), string(StateDisabled), err.Error())
				p.disable(err)
				return
			}
			if p.failuresReachedLimit() {
				h.audit(AuditCircuitOpened, p.manifest.ID, string(StateStarting), string(StateDisabled),
					p.streakDetail("start"))
				p.disable(err)
				return
			}
			p.setState(StateRestarting, err.Error())
			if !p.sleep(backoff) {
				p.setState(StateStopped, "")
				h.audit(AuditStopped, p.manifest.ID, string(StateRestarting), string(StateStopped), "host unload during backoff")
				return
			}
			backoff = minDuration(backoff*2, MaxBackoff)
			crashed = true // the next spawn is a retry, not a first start
			continue
		}
		// Up: reset the backoff ladder; audit start/restart. An operator
		// disable can also land mid-spawn (admin API, slice 2b): the atomic
		// check-then-set below refuses the Running transition in that case —
		// kill the fresh process and leave the state exactly where the API
		// put it (the audit trail carries the API row, not a restart row).
		backoff = h.opts.Backoff
		if crashed {
			p.noteRestart()
		}
		if !p.setRunningIfNotDisabled() {
			pr.kill(fmt.Errorf("disabled while starting"))
			p.detach()
			return
		}
		if crashed {
			h.audit(AuditRestarted, p.manifest.ID, string(StateRestarting), string(StateRunning),
				fmt.Sprintf("restart #%d after %s", p.restartCount(), pr.deathDetail()))
		} else {
			h.audit(AuditStarted, p.manifest.ID, string(StateStarting), string(StateRunning),
				"version "+p.manifest.Version)
		}
		// Serve until death or stop.
		select {
		case <-p.stopCh:
			// Graceful unload: shutdown notification → grace → kill. The
			// notify is bounded (a deaf plugin must not wedge the loop
			// before the grace-period kill can run).
			nctx, nc := context.WithTimeout(context.Background(), DefaultShutdownGrace)
			_ = pr.notify(nctx, NotifShutdown, map[string]any{})
			nc()
			pr.waitGone(DefaultShutdownGrace)
			p.detach()
			p.setState(StateStopped, "")
			h.audit(AuditStopped, p.manifest.ID, string(StateRunning), string(StateStopped), "host unload")
			return
		case <-pr.Dead():
		}
		p.detach()
		if p.curState() == StateDisabled || p.curState() == StateStopped {
			return // killed by the breaker/stop path
		}
		// A plugin that ran stably keeps a clean slate: only crashes within
		// StableUptime of coming up chain into a breaker-opening streak.
		if p.stableUptimeElapsed() {
			p.resetCrashStreak()
		}
		p.noteCrashFailure(fmt.Errorf("process exited unexpectedly: %v", pr.deathErr))
		h.audit(AuditCrashed, p.manifest.ID, string(StateRunning), string(StateRestarting), pr.deathDetail())
		if p.failuresReachedLimit() {
			h.audit(AuditCircuitOpened, p.manifest.ID, string(StateRunning), string(StateDisabled),
				p.streakDetail("crash"))
			p.disable(fmt.Errorf("process exited unexpectedly: %v", pr.deathErr))
			return
		}
		p.setState(StateRestarting, pr.deathDetail())
		if !p.sleep(backoff) {
			p.setState(StateStopped, "")
			h.audit(AuditStopped, p.manifest.ID, string(StateRestarting), string(StateStopped), "host unload during backoff")
			return
		}
		backoff = minDuration(backoff*2, MaxBackoff)
		crashed = true
	}
}

// spawnAndHandshake runs one attempt: clean-env subprocess, initialize
// exchange, capability-specific registration calls (import formats).
func (p *pluginState) spawnAndHandshake() (*proc, error) {
	h := p.host
	p.setState(StateStarting, "")
	if err := checkEntrypoint(p.manifest, p.opts.Digest); err != nil {
		return nil, err // pinned binary changed under us — permanent
	}
	env := envForPlugin(p.manifest.ID, p.manifest.Dir(), p.opts.Env)
	pr, err := spawnProcess(p.manifest.ID, p.manifest.EntrypointPath(), p.opts.Args, env, h.log, p.onNotification)
	if err != nil {
		return nil, err
	}
	p.attach(pr) // visible to Stop's force-kill path mid-handshake
	fail := func(err error) (*proc, error) {
		pr.kill(err)
		<-pr.Dead()
		p.detach()
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), h.opts.HandshakeTimeout)
	defer cancel()
	if err := pr.handshake(ctx, p.manifest, HostInfo{Name: "testorama", Version: version.String()}); err != nil {
		return fail(err)
	}
	p.setNegotiated(pr.NegotiatedAPI())
	// Registration hooks: import formats are collected once at start.
	// Plugin API ≥ 1.1 speaks format.describe (the descriptor surface:
	// id, name, priority, hints); 1.0.x plugins keep the deprecated
	// importFormats.list (one-cycle adapter, removed at 1.3.0).
	if p.manifest.HasCapability(CapResultsFormat) {
		if pr.NegotiatedAPI() != "" && NegotiatedAtLeast(pr.NegotiatedAPI(), "1.1.0") {
			raw, err := pr.call(ctx, MethodFormatDescribe, map[string]any{})
			if err != nil {
				return fail(fmt.Errorf("plugin %s: %s: %w", p.manifest.ID, MethodFormatDescribe, err))
			}
			var out formatDescribeResult
			if err := json.Unmarshal(raw, &out); err != nil {
				return fail(&ProtocolError{PluginID: p.manifest.ID, Detail: fmt.Sprintf("%s result is not valid JSON: %v", MethodFormatDescribe, err), Stderr: pr.StderrTail()})
			}
			if len(out.Formats) == 0 {
				return fail(&ProtocolError{PluginID: p.manifest.ID, Detail: fmt.Sprintf("%s returned no formats — a provider:results.format plugin must serve at least one", MethodFormatDescribe), Stderr: pr.StderrTail()})
			}
			seen := map[string]bool{}
			legacy := make([]ImportFormat, 0, len(out.Formats))
			for _, d := range out.Formats {
				if d.ID == "" || d.Name == "" {
					return fail(&ProtocolError{PluginID: p.manifest.ID, Detail: fmt.Sprintf("%s returned a format with an empty id or name", MethodFormatDescribe), Stderr: pr.StderrTail()})
				}
				if seen[d.ID] {
					return fail(&ProtocolError{PluginID: p.manifest.ID, Detail: fmt.Sprintf("%s returned format %q twice", MethodFormatDescribe, d.ID), Stderr: pr.StderrTail()})
				}
				// The manifest is the load-time declaration (formats:): the
				// runtime descriptor set must stay WITHIN it — a plugin may
				// not invent formats the operator never approved at load.
				if len(p.manifest.Formats) > 0 && !p.manifest.DeclaresFormat(d.ID) {
					return fail(&ProtocolError{PluginID: p.manifest.ID, Detail: fmt.Sprintf("%s returned format %q which the manifest does not declare (formats: %v)", MethodFormatDescribe, d.ID, p.manifest.Formats), Stderr: pr.StderrTail()})
				}
				seen[d.ID] = true
				legacy = append(legacy, ImportFormat{ID: d.ID, Name: d.Name})
			}
			p.setDescriptors(out.Formats)
			p.setFormats(legacy)
		} else {
			raw, err := pr.call(ctx, MethodImportFormatsList, map[string]any{})
			if err != nil {
				return fail(fmt.Errorf("plugin %s: %s: %w", p.manifest.ID, MethodImportFormatsList, err))
			}
			var out importFormatsResult
			if err := json.Unmarshal(raw, &out); err != nil {
				return fail(&ProtocolError{PluginID: p.manifest.ID, Detail: fmt.Sprintf("%s result is not valid JSON: %v", MethodImportFormatsList, err), Stderr: pr.StderrTail()})
			}
			p.setFormats(out.Formats)
		}
	}
	// Named credential (add-notifications): resolve and push over the wire.
	// A missing named credential is load-fatal-equivalent at spawn: the
	// plugin would run half-configured — refuse loudly instead (permanent:
	// config fix requires a reload/restart anyway).
	if h.opts.Credential != nil {
		if name, values := h.opts.Credential(p.manifest.ID); name != "" {
			if values == nil {
				values = map[string]string{}
			}
			if err := pr.notify(ctx, NotifConfigDeliver, map[string]any{"name": name, "values": values}); err != nil {
				return fail(fmt.Errorf("plugin %s: %s: %w", p.manifest.ID, NotifConfigDeliver, err))
			}
		}
	}
	return pr, nil
}

// onNotification handles plugin→host notifications ("log" only in v1).
func (p *pluginState) onNotification(method string, params json.RawMessage) {
	if method != NotifLog {
		p.host.log.Debug("plugin: unknown notification", "plugin", p.manifest.ID, "method", method)
		return
	}
	var entry struct {
		Level   string `json:"level"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(params, &entry); err != nil || entry.Message == "" {
		return
	}
	lvl := slog.LevelInfo
	switch strings.ToLower(entry.Level) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	}
	p.host.log.Log(context.Background(), lvl, "plugin: "+entry.Message, "plugin", p.manifest.ID)
}

// callHook is the adapter path: per-call budget, timeout accounting
// (TimeoutError counts toward the breaker), success resets the streak.
func (p *pluginState) callHook(ctx context.Context, method string, params any) (json.RawMessage, error) {
	pr := p.getProc()
	if pr == nil {
		if p.curState() == StateDisabled {
			return nil, fmt.Errorf("plugin %s: %w: %s", p.manifest.ID, ErrCircuitOpen, p.errDetail())
		}
		return nil, fmt.Errorf("plugin %s: %w", p.manifest.ID, ErrPluginDead)
	}
	timeout := p.callTimeout()
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	raw, err := pr.call(callCtx, method, params)
	if err != nil {
		if isOwnDeadline(err, ctx, callCtx) {
			te := &TimeoutError{PluginID: p.manifest.ID, Method: method, Timeout: timeout}
			p.breakOnTimeout(pr, te)
			return nil, te
		}
		return nil, err
	}
	p.resetTimeoutStreak() // a healthy call clears the hang streak only
	return raw, nil
}

// breakOnTimeout records one timed-out call (hook, detect or convert)
// on the hang streak, audits it, and opens the circuit breaker —
// disable + process kill — when the streak trips the threshold. Every
// call surface feeds this (format.convert included: a silent plugin is
// disabled exactly like a hook-hanger; only caller cancellations do
// not reach here).
func (p *pluginState) breakOnTimeout(pr *proc, te *TimeoutError) {
	p.noteTimeoutFailure()
	p.host.audit(AuditTimedOut, p.manifest.ID, string(StateRunning), string(StateRunning), te.Error())
	if p.failuresReachedLimit() {
		p.host.audit(AuditCircuitOpened, p.manifest.ID, string(StateRunning), string(StateDisabled),
			p.streakDetail("timeout"))
		p.disable(te)
		pr.kill(te)
	}
}

// --- pluginState accessors ------------------------------------------------------

func (p *pluginState) enabledByConfig() bool {
	if p.opts.Enabled == nil {
		return true
	}
	return *p.opts.Enabled
}

func (p *pluginState) failPolicy() FailPolicyName {
	if p.opts.Fail != "" && p.opts.Fail.Valid() {
		return p.opts.Fail
	}
	if fp := p.manifest.DefaultFailPolicy(); fp != "" {
		return fp
	}
	return p.host.opts.Fail
}

func (p *pluginState) callTimeout() time.Duration {
	if p.opts.Timeout > 0 {
		return p.opts.Timeout
	}
	return p.host.opts.Timeout
}

func (p *pluginState) curState() State {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.state
}

// disable transitions to StateDisabled remembering the error VALUE so
// Start/Stop callers can errors.As into typed refusals. It also detaches
// the process: the breaker's kill is already in flight, and a caller in
// that window must see circuit-open (state-based), not a dead-process
// race (proc-based).
func (p *pluginState) disable(err error) {
	p.mu.Lock()
	p.state = StateDisabled
	p.lastErr = err.Error()
	p.lastErrV = err
	p.proc = nil
	close(p.changed)
	p.changed = make(chan struct{})
	p.mu.Unlock()
}

func (p *pluginState) setState(s State, detail string) {
	p.mu.Lock()
	p.state = s
	p.lastErr = detail
	close(p.changed)
	p.changed = make(chan struct{})
	p.mu.Unlock()
}

func (p *pluginState) errDetail() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.lastErr
}

// waitSettled blocks until the plugin reaches a settled state or ctx ends.
// A plugin the operator disabled by config is settled-success, not a
// start failure.
func (p *pluginState) waitSettled(ctx context.Context) error {
	for {
		p.mu.Lock()
		st, lastErr, lastErrV := p.state, p.lastErr, p.lastErrV
		ch := p.changed
		p.mu.Unlock()
		if st.settled() {
			if st == StateDisabled && p.enabledByConfig() {
				if lastErrV != nil {
					return fmt.Errorf("plugin %s disabled: %w", p.manifest.ID, lastErrV)
				}
				return fmt.Errorf("plugin %s disabled: %s", p.manifest.ID, lastErr)
			}
			return nil
		}
		select {
		case <-ch:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (p *pluginState) getProc() *proc {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.proc
}

func (p *pluginState) attach(pr *proc) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.proc = pr
	p.upSince = time.Now()
}

func (p *pluginState) detach() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.proc = nil
}

func (p *pluginState) setFormats(f []ImportFormat) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.formats = f
}

// noteCrashFailure records a crash or handshake failure on the crash
// streak (stable-uptime gated — see supervise).
func (p *pluginState) noteCrashFailure(err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.consec++
	p.lastErr = err.Error()
}

// noteTimeoutFailure records a timed-out hook call on the hang streak.
func (p *pluginState) noteTimeoutFailure() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.consecTO++
	p.lastErr = "hook call timed out"
}

// resetCrashStreak clears the crash streak (stable uptime observed).
func (p *pluginState) resetCrashStreak() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.consec = 0
}

// resetTimeoutStreak clears the hang streak after a healthy call.
func (p *pluginState) resetTimeoutStreak() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.consecTO = 0
}

// failuresReachedLimit: EITHER streak tripping the threshold opens the
// breaker (spec 07: 3 consecutive failures).
func (p *pluginState) failuresReachedLimit() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	max := p.host.opts.MaxConsecutiveFailures
	return p.consec >= max || p.consecTO >= max
}

// streakDetail names the streak that opened the breaker (audit detail).
func (p *pluginState) streakDetail(kind string) string {
	p.mu.Lock()
	c, ct := p.consec, p.consecTO
	p.mu.Unlock()
	return fmt.Sprintf("%s streak: %d crash/handshake failures, %d call timeouts (limit %d)",
		kind, c, ct, p.host.opts.MaxConsecutiveFailures)
}

// noteRestart counts one crash recovery.
func (p *pluginState) noteRestart() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.restarts++
}

func (p *pluginState) restartCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.restarts
}

// stableUptimeElapsed reports whether the current process ran at least
// StableUptime before its death (checked by supervise after detach).
func (p *pluginState) stableUptimeElapsed() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return !p.upSince.IsZero() && time.Since(p.upSince) >= StableUptime
}

// sleep waits d or until stopped; false = stop requested.
func (p *pluginState) sleep(d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-p.stopCh:
		return false
	case <-t.C:
		return true
	}
}

func (p *proc) deathDetail() string {
	if p.deathErr != nil {
		return p.deathErr.Error() + " " + p.StderrTail()
	}
	return p.StderrTail()
}

// --- host surface ---------------------------------------------------------------

// PluginStatus is the observable state of one plugin (health surfaces,
// admin UI in slice 2).
type PluginStatus struct {
	ID        string
	Name      string
	Version   string
	API       string
	State     State
	Enabled   bool
	Caps      []string
	Restarts  int
	LastError string
	Formats   []ImportFormat
	// DigestPin is the plugins.yaml entrypoint pin ("sha256:<hex>"; " =
	// unpinned) — the supply-chain admin surface (spec 07).
	DigestPin string
	// Pending/Dropped: transform-dispatcher dead-letter accounting
	// (slice 2a). Pending counts admitted-not-completed jobs; Dropped
	// counts jobs dead-lettered at admission (queue full / stopped).
	Pending int
	Dropped int
	// LastHealth is the latest health.check result (zero Status = never
	// probed), LastHealthAt when it was observed.
	LastHealth   HealthResult
	LastHealthAt time.Time
}

// Statuses snapshots every plugin, id-sorted.
func (h *Host) Statuses() []PluginStatus {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]PluginStatus, 0, len(h.plugins))
	for _, p := range h.plugins {
		p.mu.Lock()
		out = append(out, PluginStatus{
			ID: p.manifest.ID, Name: p.manifest.Name, Version: p.manifest.Version,
			API: p.manifest.API, State: p.state, Enabled: p.enabledByConfig(),
			Caps: p.manifest.Capabilities, Restarts: p.restarts, LastError: p.lastErr,
			Formats: p.formats, DigestPin: p.opts.Digest,
			Pending: p.pending, Dropped: p.dropped,
			LastHealth: p.lastHealth, LastHealthAt: p.lastHealthAt,
		})
		p.mu.Unlock()
	}
	return out
}

// Health probes one plugin (live wire round-trip, not just state). The
// observed result feeds the Statuses surface (LastHealth), shared with
// the heartbeat fan-out.
func (h *Host) Health(ctx context.Context, id string) (HealthResult, error) {
	p := h.find(id)
	if p == nil {
		return HealthResult{}, ErrNotFound
	}
	if st := p.curState(); st != StateRunning {
		return HealthResult{}, fmt.Errorf("plugin %s: %w (state %s)", id, ErrNotRunning, st)
	}
	raw, err := p.callHook(ctx, MethodHealthCheck, map[string]any{})
	if err != nil {
		p.noteHealth(HealthResult{Status: "unreachable", Detail: err.Error()})
		return HealthResult{}, err
	}
	var res HealthResult
	if err := json.Unmarshal(raw, &res); err != nil {
		err = &ProtocolError{PluginID: id, Detail: fmt.Sprintf("health.check result is not valid JSON: %v", err)}
		p.noteHealth(HealthResult{Status: "unreachable", Detail: err.Error()})
		return HealthResult{}, err
	}
	p.noteHealth(res)
	return res, nil
}

// noteHealth records the latest health view (Statuses surface). No
// health-failure streak here by design: probe failures already feed the
// hang streak through the callHook path (a plugin that only ever fails
// health checks still reaches the breaker), so a second, softer
// health-streak gate would only duplicate the breaker with weaker
// signal (decision recorded in the change's design notes).
func (p *pluginState) noteHealth(res HealthResult) {
	p.mu.Lock()
	p.lastHealth = res
	p.lastHealthAt = time.Now().UTC()
	p.mu.Unlock()
}

// dispatchPending adjusts the plugin's admitted-job counter (transform
// dispatcher accounting; delta is +1/-1).
func (h *Host) dispatchPending(id string, delta int) {
	if p := h.find(id); p != nil {
		p.mu.Lock()
		p.pending += delta
		p.mu.Unlock()
	}
}

// dispatchDropped counts one dead-lettered transform job.
func (h *Host) dispatchDropped(id string) {
	if p := h.find(id); p != nil {
		p.mu.Lock()
		p.dropped++
		p.mu.Unlock()
	}
}

func (h *Host) find(id string) *pluginState {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, p := range h.plugins {
		if p.manifest.ID == id {
			return p
		}
	}
	return nil
}

// TransformHooks returns adapters for every RUNNING plugin with the
// transform capability, id-sorted (deterministic chain order).
func (h *Host) TransformHooks() []Transform {
	return collect(h, func(p *pluginState) bool {
		return p.curState() == StateRunning && p.manifest.HasCapability(CapResultsTransform)
	}, func(p *pluginState) Transform { return transformHook{p: p} })
}

// IssueTemplateHooks returns running issue-template plugins.
func (h *Host) IssueTemplateHooks() []IssueTemplate {
	return collect(h, func(p *pluginState) bool {
		return p.curState() == StateRunning && p.manifest.HasCapability(CapDefectsTemplate)
	}, func(p *pluginState) IssueTemplate { return issueTemplateHook{p: p} })
}

// RequestEventHooks returns running request-event plugins.
func (h *Host) RequestEventHooks() []RequestEventHook {
	return collect(h, func(p *pluginState) bool {
		return p.curState() == StateRunning && p.manifest.HasCapability(CapRequestsGate)
	}, func(p *pluginState) RequestEventHook { return requestEventHook{p: p} })
}

// EventSubscribers returns running events-capable plugins whose manifest
// subscribed to eventType, id-sorted (deterministic delivery order).
func (h *Host) EventSubscribers(eventType string) []EventHook {
	return collect(h, func(p *pluginState) bool {
		return p.curState() == StateRunning &&
			p.manifest.HasCapability(CapEventsObserve) && p.manifest.SubscribesTo(eventType)
	}, func(p *pluginState) EventHook { return eventHook{p: p} })
}

// EventCapabilityPlugins returns every running events-capable plugin
// (id-sorted), regardless of subscription — the router's channel registry
// (a subscription names a channel plugin id; delivery checks the plugin is
// up AND subscribed before pushing).
func (h *Host) EventCapabilityPlugins() []EventHook {
	return collect(h, func(p *pluginState) bool {
		return p.curState() == StateRunning && p.manifest.HasCapability(CapEventsObserve)
	}, func(p *pluginState) EventHook { return eventHook{p: p} })
}

// ImportFormats aggregates the formats registered at start (cached from
// the importFormats.list registration call).
func (h *Host) ImportFormats() []ImportFormatRegistration {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []ImportFormatRegistration
	for _, p := range h.plugins {
		p.mu.Lock()
		for _, f := range p.formats {
			out = append(out, ImportFormatRegistration{PluginID: p.manifest.ID, Format: f})
		}
		p.mu.Unlock()
	}
	return out
}

func collect[T any](h *Host, match func(*pluginState) bool, wrap func(*pluginState) T) []T {
	h.mu.Lock()
	ps := append([]*pluginState(nil), h.plugins...)
	h.mu.Unlock()
	var out []T
	for _, p := range ps {
		if match(p) {
			out = append(out, wrap(p))
		}
	}
	return out
}

func minDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}
