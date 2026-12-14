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
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"

	"github.com/santhosh-tekuri/jsonschema/v6"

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
	// OnDetectorDescribe, when set, is called once per process spawn
	// that REACHED RUNNING with a valid describe, after the credential
	// step and the state transition (never for a spawn that fails at
	// the handshake, the describe or the credential step, and never on
	// a refusal, which is AuditDetectorDescribeRejected): the seam the
	// server's generation bookkeeping rides (design section 9 compares
	// EVERY describe, respawns included, against the persisted
	// last-described generation). It runs on the plugin's supervise
	// goroutine and must not block.
	OnDetectorDescribe func(DetectorDescribeEvent)
	// OnDetectorRules, when set, is called once per process spawn that
	// REACHED RUNNING with a validated detector.rules answer (an empty
	// list included: a plugin that proposes nothing this spawn is booked
	// as the no-op it is), after the describe hook and the state
	// transition — never for a spawn that fails at any step, and never on
	// a refused answer, which is AuditRulesRejected: the seam the
	// server's per-project proposal booking rides (add-plugin-supplied-
	// rules, R-R2 and R-R8). It runs on the plugin's supervise goroutine
	// and must not block (a non-blocking hand-off to a drainer).
	OnDetectorRules func(DetectorRulesEvent)
}

// Host owns every plugin process. Construct with NewHost, then Load,
// Start; Stop unloads everything. Safe for concurrent use.
type Host struct {
	opts    Options
	log     *slog.Logger
	auditFn AuditFunc

	mu      sync.Mutex
	plugins []*pluginState // sorted by id (Load)
	// detOwners / detKeys are the detector ownership tables of the LOADED
	// manifest set (design 2.2), recomputed by every Load: type name →
	// owning plugin id, derived config key → owning producer id. Guarded
	// by mu. A first Load starts empty; a reload generation inherits the
	// previous table through InheritDetectorOwners.
	detOwners map[string]string
	detKeys   map[string]string
	// detDeclarers is, per declared type, the sorted ids of every loaded
	// manifest that declares it (design 2.2: the id-sorted first owns it,
	// the others read conflict). It is what the conflict audit row is
	// written from: a conflict is worth a row at first sight, and again on
	// each change of its winner or its loser set against the PREVIOUS load
	// (a conflict that resolves and returns is a new event, a second row;
	// P-13). It is handed to the next host generation with the owner
	// table, so a reload can tell a changed conflict from an unchanged
	// one. Guarded by mu.
	detDeclarers map[string][]string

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
	// formats carries every registered format as its id/name pair (the
	// Host.ImportFormats aggregation); descriptors are the full
	// format.describe answers (plugin API ≥ 1.1.0 — the only registration
	// surface since 1.3.0: a format plugin negotiating below 1.1.0 is
	// refused at spawn, the removed 1.0.x adapter's replacement).
	formats     []ImportFormat
	descriptors []FormatDescriptor
	// negotiated is the plugin API version agreed at handshake ("" =
	// 1.0.0-era / not yet handshaken).
	negotiated string
	// detectors is the CURRENT process's validated detector.describe, each
	// with the schema the host compiled for it (nil before it answers,
	// after a refusal and once the process is gone): a describe belongs
	// to the process that answered it.
	detectors []describedDetector
	// lastDescribe holds the DISPLAY fields of the last valid describe
	// (design 2.1: the last valid describe is kept for display). It is
	// written with the live describe (setDetectors) and outlives it:
	// while the plugin is down, restarting, disabled or stopped the
	// snapshot answers these fields in Desc, with Described false. It goes
	// with the plugin state — a removed plugin or a changed manifest is a
	// new state on reload — and the next valid describe replaces it.
	lastDescribe []DetectorDescriptor
	// rules is the CURRENT process's validated detector.rules answer
	// (add-plugin-supplied-rules): nil before the answer, after a refusal
	// and once the process is gone — a rules set belongs to the process
	// that answered it, like the describe. An empty, non-nil slice is a
	// plugin that answered {"rules": []} (a valid answer: it proposes
	// nothing this spawn); nil is "not asked or refused".
	rules []RuleProposal
	// stopping is set the moment the HOST begins ending this plugin's
	// process deliberately (design 2.1, THE SENT CONTRACT: an operator's
	// disable, a reload, the server's stop) — BEFORE the shutdown notice
	// or the kill. From then on every call surface refuses new calls as
	// not sent, a written call the stop abandons answers ErrStopped, the
	// declared types read down (the table's stopping row), and no breaker
	// counts anything. Cleared when the plugin is re-armed: a stopped host
	// never starts again, so a reload's new state begins unmarked.
	// stopCause rides into the error. Guarded by mu.
	stopping  bool
	stopCause error
	// epoch numbers this plugin's latest spawn (SpawnEpoch).
	epoch int64
	// loopGen numbers the plugin's supervise loops. Start and EnablePlugin
	// — the only two places a loop begins — take the next value under mu
	// BEFORE the loop's goroutine exists, and the loop carries its value for
	// its life. A loop that finds the value moved is STALE: an operator's
	// disable ended its process and a re-arm began a newer loop before this
	// one observed either (design 2.1, THE SENT CONTRACT: a deliberate stop
	// is not a crash). Every transition a loop makes on this state is one
	// locked step that first checks the value — and, where a process is
	// involved, that the process is the one the loop supervised — so a stale
	// loop touches nothing: no state, no streak, no process. It ends at its
	// next step. Guarded by mu.
	loopGen uint64
	// logLim bounds the plugin's log notifications (G14); logDropped
	// counts what it refused; logSummaryAt paces the summary line.
	logLim       logLimiter
	logDropped   int64
	logSummaryAt time.Time
	// garbageAt paces the content-garbage log lines (5.3); garbageHeld
	// counts the lines a pace window folded into the next one.
	garbageAt   time.Time
	garbageHeld int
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
	// Detector ownership is a function of the LOADED manifest set (design
	// 2.2): for each declared type the id-sorted first plugin owns it and
	// the others read conflict — deterministic, so a reload never flips
	// owners; each derived config key gets its owner the same way. The
	// diff against the previous table writes detector.plugin.owner_changed
	// (a first sight writes nothing).
	typeOwners, keyOwners := detectorOwners(loaded)
	declarers := detectorDeclarers(loaded)
	h.mu.Lock()
	prevOwners, prevDeclarers := h.detOwners, h.detDeclarers
	h.plugins = loaded
	h.detOwners, h.detKeys, h.detDeclarers = typeOwners, keyOwners, declarers
	h.mu.Unlock()
	loadedIDs := make(map[string]bool, len(loaded))
	for _, p := range loaded {
		loadedIDs[p.manifest.ID] = true
	}
	h.auditOwnerChanges(prevOwners, typeOwners, loadedIDs)
	h.auditDetectorConflicts(prevOwners, typeOwners, prevDeclarers, declarers)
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
		gen := p.nextLoop()
		h.wg.Add(1)
		go func(p *pluginState, gen uint64) { //nolint:contextcheck // the supervisor's lifetime is the host's, ended by Stop's stopCh; Start's ctx bounds only the settle wait (fix-lint-context, R-LC-4)
			p.supervise(gen) // supervise owns its own wg.Done
		}(p, gen)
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
		// Marked stopping BEFORE the stop channel closes: the supervise
		// loop's shutdown notice follows the close, and from the mark on no
		// call is written to the process being ended (design 2.1). The
		// server's reload swap ends the previous generation through here too.
		p.markStopping(errors.New("host stop"))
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
//
// gen is this loop's generation (pluginState.loopGen). Every transition
// the loop makes on the plugin — starting, the attach, running, a failed
// spawn, a death, is one locked step that is decided against the loop's
// generation AND, where a process is involved, against the process the
// loop supervises AND never for a plugin that was stopped or disabled
// meanwhile: never against the plugin's current state alone. A loop a
// re-arm replaced (an operator's disable and its enable, both landed
// before this loop observed either) therefore ends at its next step
// having touched nothing — no detach, no crash count, no restart, no
// second process; and so does a loop whose plugin a plain disable or a
// stop ended between two of its steps (design 2.1, THE SENT CONTRACT: a
// deliberate stop is not a crash).
func (p *pluginState) supervise(gen uint64) {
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
		// The gate before a spawn, one locked step: an operator disable that
		// landed while this loop slept in backoff (admin API, slice 2b) ends
		// it here instead of respawning — DisablePlugin already audited the
		// transition and cleared any attached process — and so does a re-arm
		// that began a newer loop before this one saw the disable.
		if !p.beginSpawn(gen) {
			return
		}
		pr, err := p.spawnAndHandshake(gen)
		if err != nil {
			var aside *spawnSetAside
			if errors.As(err, &aside) {
				// The HOST ended this attempt — an operator's disable marked
				// and killed its process, or a re-arm replaced this loop while
				// the process was starting — so nothing is the plugin's to
				// answer for: no count, no restart, the state stays where the
				// stop put it. The loop top decides what is next: a stopped
				// host, a disable that still stands, or a stale loop each end
				// it there.
				continue
			}
			counted, out := p.countSpawnFailure(gen, err)
			if !counted {
				return // a re-arm replaced this loop between the failure and the count
			}
			// The rows precede the state they describe — waitSettled and the
			// readers of Statuses wake on the state, so the audit trail is
			// complete before the transition is published.
			if out.disabled {
				if out.permanent {
					h.audit(AuditRejected, p.manifest.ID, string(StateStarting), string(StateDisabled), err.Error())
				} else {
					p.auditDescribeRefusal(err, StateDisabled)
					h.audit(AuditCircuitOpened, p.manifest.ID, string(StateStarting), string(StateDisabled),
						p.streakDetail("start"))
				}
			} else {
				p.auditDescribeRefusal(err, StateRestarting)
			}
			if !p.publishSpawnFailure(gen, err, out.disabled) {
				return // a re-arm, a disable or a stop landed between the count and the transition
			}
			if out.disabled {
				return
			}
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
		// disable — or a disable and its re-arm — can also land mid-spawn
		// (admin API, slice 2b): the Running transition below is one locked
		// step checked against the loop and the state, and it refuses in
		// that case: kill the fresh process and leave the state exactly
		// where the API put it (the audit trail carries the API row, not a
		// restart row).
		backoff = h.opts.Backoff
		if !p.setRunningIfCurrent(gen, crashed) {
			pr.kill(fmt.Errorf("disabled or re-armed while starting"))
			p.detachIfCurrent(pr)
			return
		}
		if crashed {
			h.audit(AuditRestarted, p.manifest.ID, string(StateRestarting), string(StateRunning),
				fmt.Sprintf("restart #%d after %s", p.restartCount(), pr.deathDetail()))
		} else {
			h.audit(AuditStarted, p.manifest.ID, string(StateStarting), string(StateRunning),
				"version "+p.manifest.Version)
		}
		// The describe hook fires HERE and only here: the spawn succeeded
		// and the plugin is Running, so the generation bookkeeping never
		// runs for a spawn that failed at any step. The rules hook follows
		// it under the same law (notifyDetectorRules).
		p.notifyDetectorDescribe()
		p.notifyDetectorRules()
		// Serve until death or stop.
		select {
		case <-p.stopCh:
			// Graceful unload: shutdown notification → grace → kill. The
			// notify is bounded (a deaf plugin must not wedge the loop
			// before the grace-period kill can run). Stopping was marked
			// when the stop began (Stop closes the channel after marking);
			// marked again here for a stop channel closed by any other path.
			p.markStopping(errors.New("host unload"))
			nctx, nc := context.WithTimeout(context.Background(), DefaultShutdownGrace)
			_ = pr.notify(nctx, NotifShutdown, map[string]any{})
			nc()
			pr.waitGone(DefaultShutdownGrace)
			p.detachIfCurrent(pr)
			p.setState(StateStopped, "")
			h.audit(AuditStopped, p.manifest.ID, string(StateRunning), string(StateStopped), "host unload")
			return
		case <-pr.Dead():
		}
		// THE INVARIANT (the re-arm races the watcher): a death is recorded
		// only against the process the loop supervises, while that process
		// is still the plugin's current process and this loop is still the
		// plugin's loop — decided in one locked step (countDeath), never
		// against the plugin's current state alone; the audit rows follow,
		// and the transition is published by a second step guarded the same
		// way (publishDeath). A re-arm that landed
		// before the watcher woke has already taken the dead process away
		// (DisablePlugin clears it before the kill) and begun a newer loop;
		// when this loop wakes on the old process's death, pr is no longer
		// p.proc: the death is recorded as NOTHING — no detach (so the new
		// process stays attached), no crash count, no restart, no state
		// change — and this loop ends here, leaving the one loop the re-arm
		// began. What stays real: the unplanned death of the CURRENT process
		// counts one crash and restarts with backoff (or opens the breaker);
		// a stop or a plain disable still ends the loop without a crash.
		detail := pr.deathDetail()
		// deathErr is nil on a clean exit (status 0), and %w of nil prints
		// "%!w(<nil>)": the wrap is taken only for a real cause, so the text
		// stays byte-identical in both cases.
		death := fmt.Errorf("process exited unexpectedly: %v", pr.deathErr) //nolint:errorlint // R-LR-6: a nil deathErr (a clean exit) has no cause to wrap; the real-cause branch below wraps
		if pr.deathErr != nil {                                             // read after Dead: ordered by the channel close
			death = fmt.Errorf("process exited unexpectedly: %w", pr.deathErr)
		}
		counted, tripped := p.countDeath(gen, pr, death)
		if !counted {
			return // stale, or killed by the breaker/disable/stop path
		}
		// The rows precede the state they describe (the failed-spawn
		// branch's law): the trail is complete before the transition.
		h.audit(AuditCrashed, p.manifest.ID, string(StateRunning), string(StateRestarting), detail)
		if tripped {
			h.audit(AuditCircuitOpened, p.manifest.ID, string(StateRunning), string(StateDisabled),
				p.streakDetail("crash"))
		}
		if !p.publishDeath(gen, detail, death, tripped) {
			return // a re-arm, a disable or a stop landed between the count and the transition
		}
		if tripped {
			return // the breaker disabled the plugin
		}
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
// exchange, capability-specific registration calls (import formats). The
// caller has taken the Starting transition (beginSpawn); the process is
// attached only while the loop gen is still the plugin's loop, and an
// attempt that fails answers spawnSetAside when the HOST ended it — a
// deliberate stop, never a crash (design 2.1) — or the plugin's own error.
func (p *pluginState) spawnAndHandshake(gen uint64) (*proc, error) {
	h := p.host
	if err := checkEntrypoint(p.manifest, p.opts.Digest); err != nil {
		return nil, err // pinned binary changed under us — permanent
	}
	env := envForPlugin(p.manifest.ID, p.manifest.Dir(), p.opts.Env)
	pr, err := spawnProcess(p.manifest.ID, p.manifest.EntrypointPath(), p.opts.Args, env, h.log, p.onNotification)
	if err != nil {
		return nil, err
	}
	testHold(&testHoldBeforeAttach, p, pr)
	if !p.attachIfCurrent(pr, gen) {
		// A re-arm replaced this loop while the process was starting, or the
		// plugin was disabled or stopped after beginSpawn: the process is
		// nobody's. Killed here and never attached, so no call reaches it,
		// no handshake is spent on a plugin that is already down, and no
		// stale detach can orphan it; its own read loop and reap goroutines
		// end with it.
		pr.kill(errLoopReplaced)
		return nil, &spawnSetAside{err: errLoopReplaced}
	}
	fail := func(err error) (*proc, error) {
		pr.kill(err)
		<-pr.Dead()
		// The detach is the loop's only while pr IS still the plugin's
		// process: an operator's disable cleared it before the kill, and a
		// re-arm may have attached another — neither may be detached here.
		if pr.stoppedByHost() || !p.detachIfCurrent(pr) {
			return nil, &spawnSetAside{err: err}
		}
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), h.opts.HandshakeTimeout)
	defer cancel()
	if err := pr.handshake(ctx, p.manifest, HostInfo{Name: "testorama", Version: version.String()}); err != nil {
		return fail(err)
	}
	p.setNegotiated(pr.NegotiatedAPI())
	// Registration hooks: import formats are collected once at start.
	// Plugin API ≥ 1.1.0 speaks format.describe (the descriptor surface:
	// id, name, priority, hints) — the ONLY registration surface since
	// 1.3.0: the 1.0.x adapter for the deprecated id/name call is gone
	// (the deprecation law's due removal, MethodDeprecationsRemovedIn),
	// and a format plugin that negotiates below 1.1.0 is refused here,
	// permanently, with the removal named.
	if p.manifest.HasCapability(CapResultsFormat) {
		if NegotiatedAtLeast(pr.NegotiatedAPI(), "1.1.0") {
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
			// The deprecation's due removal (add-plugin-supplied-rules,
			// R-R2): the host no longer serves the 1.0.x id/name
			// registration call, so a format plugin that negotiated below
			// 1.1.0 can never register — refused permanently, the removal
			// named (errors.go), never a call to a method that is gone.
			return fail(&DeprecatedMethodRemovedError{
				PluginID: p.manifest.ID, Capability: CapResultsFormat,
				Method: "importFormats.list", RemovedIn: MethodDeprecationsRemovedIn,
				Negotiated: pr.NegotiatedAPI(), Needs: "1.1.0",
			})
		}
	}
	// Detector registration (plugin API >= 1.2.0, once per spawn): the
	// describe must equal the manifest and pass design 2.2's validation.
	// A refusal is a ProtocolError that is NOT permanent (errors.go), so
	// the supervisor restarts the plugin and the host breaker disables it
	// on the third consecutive refusal — design 2.1's arc, never an
	// expiry fallback. A plugin that declares the capability but
	// negotiated below 1.2.0 is never asked: its types stay declared but
	// not described (unavailable, transient).
	if p.manifest.HasCapability(CapTriageDetector) {
		if NegotiatedAtLeast(pr.NegotiatedAPI(), "1.2.0") {
			if err := p.registerDetectors(ctx, pr); err != nil {
				return fail(err)
			}
		} else {
			h.log.Warn("plugin: declares provider:triage.detector but negotiated a plugin API below 1.2.0; detector.describe is never called, and its types stay unavailable until it speaks 1.2.0",
				"plugin", p.manifest.ID, "api", pr.NegotiatedAPI())
		}
	}
	// Rules (plugin API >= 1.3.0, once per spawn, after the detector
	// block: add-plugin-supplied-rules, R-R2). A plugin that declares the
	// capability but negotiated below 1.3.0 is never asked (a warning,
	// the detector block's shape): it proposes nothing until it speaks
	// 1.3.0. A refused answer NEVER fails the spawn (registerRules audits
	// it and stores nothing): the plugin keeps its other capabilities.
	if p.manifest.HasCapability(CapTriageRules) {
		if NegotiatedAtLeast(pr.NegotiatedAPI(), "1.3.0") {
			p.registerRules(ctx, pr)
		} else {
			h.log.Warn("plugin: declares provider:triage.rules but negotiated a plugin API below 1.3.0; detector.rules is never called, and it proposes nothing until it speaks 1.3.0",
				"plugin", p.manifest.ID, "api", pr.NegotiatedAPI())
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
	testHold(&testHoldBeforeRunning, p, pr)
	return pr, nil
}

// onNotification handles plugin→host notifications ("log" only in v1).
//
// G14 (design 5.3): a plugin may flood log lines — thousands per second
// during a call — and the read loop hands every one to this function, so
// the per-plugin token bucket sits BEFORE the parse and the log write:
// 20 lines per second after a burst of 40, the excess dropped and
// counted (Statuses.LogDropped), one summary line per second at most.
// The call's deadline, its answer and the host's log memory stay bounded
// by the bucket, never by the plugin's chattiness.
func (p *pluginState) onNotification(method string, params json.RawMessage) {
	if method != NotifLog {
		p.host.log.Debug("plugin: unknown notification", "plugin", p.manifest.ID, "method", method)
		return
	}
	now := time.Now()
	if !p.takeLogToken(now) {
		p.summarizeDroppedLogs(now)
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
// The process and the state are read under one lock, and a call that
// finds no live process is refused BEFORE any write — never
// ErrPluginDead, which is reserved for a process that died after the
// write (the triage seam's contract; ErrNotSent).
func (p *pluginState) callHook(ctx context.Context, method string, params any) (json.RawMessage, error) {
	pr, st, stopping := p.stopGate()
	if pr == nil || stopping {
		return nil, p.refusedWithoutProcess(method, st, stopping)
	}
	return p.callProc(ctx, pr, method, params)
}

// stopGate is a call surface's gate: the live process, the state and the
// stopping mark, read under one lock. A caller refuses as not sent when the
// process is nil or the mark is set (design 2.1, THE SENT CONTRACT: from the
// mark on, no call is written to the process being ended, whatever the state
// still says through the shutdown grace).
func (p *pluginState) stopGate() (pr *proc, st State, stopping bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.proc, p.state, p.stopping
}

// refusedWithoutProcess answers a call that found no live process, or a
// plugin the host is stopping deliberately, with both read under the same
// lock (stopGate): the breaker's refusal when the plugin is disabled,
// otherwise ErrNotSent — nothing was written, whatever the state (loaded,
// starting, restarting, stopping, stopped).
func (p *pluginState) refusedWithoutProcess(method string, st State, stopping bool) error {
	if st == StateDisabled {
		return fmt.Errorf("plugin %s: %w: %s", p.manifest.ID, ErrCircuitOpen, p.errDetail())
	}
	if stopping {
		return fmt.Errorf("plugin %s: %w: %s: the plugin is stopping (the host is ending it deliberately)", p.manifest.ID, ErrNotSent, method)
	}
	return fmt.Errorf("plugin %s: %w: %s: the plugin is %s", p.manifest.ID, ErrNotSent, method, st)
}

// callProc is callHook's budget and accounting half over a process the
// caller already holds. detector.detect pins the process AND the
// describe it read under one lock, so a respawn between the two can
// never send one process's generation to another's.
func (p *pluginState) callProc(ctx context.Context, pr *proc, method string, params any) (json.RawMessage, error) {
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
	p.detectors = nil // the process that answered the describe is gone
	p.rules = nil     // and the one that answered the rules
	close(p.changed)
	p.changed = make(chan struct{})
	p.mu.Unlock()
}

// setState publishes a state change. Any transition OUT of running
// drops the current describe AND the current rules: both belong to the
// process that answered them, and a state change off running means that
// process is going or gone (crash, stop, the breaker, an operator
// disable through the admin API) — the snapshot then reads
// declared-but-not-described, keeping the last valid describe's display
// fields (lastDescribe), whatever the reason the plugin is not serving.
func (p *pluginState) setState(s State, detail string) {
	p.mu.Lock()
	p.state = s
	p.lastErr = detail
	if s != StateRunning {
		p.detectors = nil
		p.rules = nil
	}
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

// signalLocked wakes every waiter on the plugin's state (waitSettled);
// the caller holds p.mu and has just changed it.
func (p *pluginState) signalLocked() {
	close(p.changed)
	p.changed = make(chan struct{})
}

// nextLoop takes the next loop generation for a supervise loop that is
// about to begin (Start and EnablePlugin are the only callers), under the
// same lock as the re-arm's own transition, so two loops begun in quick
// succession — a disable and its enable before the first loop ran a line
// — carry their BEGIN order whatever the scheduler does: the later begin
// is the plugin's loop, the earlier one is stale from its first step.
func (p *pluginState) nextLoop() uint64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.loopGen++
	return p.loopGen
}

// beginSpawn is supervise's gate before a spawn, one locked step: the
// plugin moves to starting only while this loop is still the plugin's
// loop and no operator disable or stop stands. An API disable that landed
// while the loop slept in backoff ends it here instead of respawning, and
// so does a re-arm that began a newer loop. false ends the loop — stale,
// disabled or stopped — and is the reason the re-arm's enable is never
// refused on a `starting` state a replaced loop wrote over the disable.
func (p *pluginState) beginSpawn(gen uint64) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.loopGen != gen || p.state == StateDisabled || p.state == StateStopped {
		return false
	}
	p.state = StateStarting
	p.lastErr = ""
	p.signalLocked()
	return true
}

// attachIfCurrent is attach for a loop that has just spawned pr: the
// process becomes the plugin's current process (visible to Stop's
// force-kill path mid-handshake, numbered with the next spawn epoch) only
// while that loop is still the plugin's loop and no operator disable or
// stop stands, the gate every step of the loop shares. A re-arm that began
// another loop while this one was starting a process leaves the process
// nobody's (false), and so does a plain disable that landed after
// beginSpawn wrote `starting`: the disable found nothing attached to
// clear or kill, so the loop must not attach a process over it and
// handshake it (a handshake that then failed would count against a
// disabled plugin). The caller kills it, and it is never attached, so
// no call reaches it, and no stale detach can orphan it.
func (p *pluginState) attachIfCurrent(pr *proc, gen uint64) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.loopGen != gen || p.state == StateDisabled || p.state == StateStopped {
		return false
	}
	p.proc = pr
	p.upSince = time.Now()
	p.epoch = spawnEpochSeq.Add(1)
	return true
}

// detachIfCurrent is detach for a loop whose process pr ended: the
// plugin's process is cleared only while pr IS that process, under the
// same lock. false: the process was already taken away — an operator's
// disable clears it before the kill, a re-arm's loop attached another —
// and the caller must not touch the plugin on that process's behalf again.
func (p *pluginState) detachIfCurrent(pr *proc) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.proc != pr {
		return false
	}
	p.proc = nil
	p.detectors = nil // a describe belongs to the process that answered it
	p.rules = nil     // and so does a rules set
	return true
}

func (p *pluginState) setFormats(f []ImportFormat) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.formats = f
}

// spawnOutcome is countSpawnFailure's decision beside the count.
type spawnOutcome struct {
	// disabled: the plugin ends disabled — permanently, or because the
	// crash or hang streak tripped the breaker.
	disabled bool
	// permanent: the refusal can never be fixed by restarting (isPermanent).
	permanent bool
}

// countSpawnFailure is the counting half of supervise's failed-spawn
// branch, for a failure that is the plugin's own (spawnSetAside is
// everything the host ended): ONE locked step, decided against the loop,
// in which the crash streak takes one count and the branch's outcome is
// read off the streaks. The plugin's state is NOT changed here —
// publishSpawnFailure writes it, after the audit rows. A loop a re-arm
// replaced before the count records nothing and ends (counted false); its
// dead process was already detached under the same law (detachIfCurrent).
func (p *pluginState) countSpawnFailure(gen uint64, err error) (counted bool, out spawnOutcome) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.loopGen != gen {
		return false, spawnOutcome{}
	}
	p.consec++
	p.lastErr = err.Error()
	max := p.host.opts.MaxConsecutiveFailures
	out.permanent = isPermanent(err)
	out.disabled = out.permanent || p.consec >= max || p.consecTO >= max
	return true, out
}

// publishSpawnFailure is the branch's other half: the transition the
// audit rows just described — disabled, or restarting — written only
// while this loop is still the plugin's loop and no operator disable or
// stop landed meanwhile (their state stands, and the loop ends). false:
// nothing was published.
func (p *pluginState) publishSpawnFailure(gen uint64, err error, disabled bool) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.loopGen != gen || p.state == StateDisabled || p.state == StateStopped {
		return false
	}
	if disabled {
		p.state = StateDisabled
		p.lastErrV = err
	} else {
		p.state = StateRestarting
	}
	p.signalLocked()
	return true
}

// noteTimeoutFailure records a timed-out hook call on the hang streak.
func (p *pluginState) noteTimeoutFailure() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.consecTO++
	p.lastErr = "hook call timed out"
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

// restartCount is the crash recoveries that reached running: counted by
// setRunningIfCurrent when a crash recovery comes up, as the
// plugin.restarted row is written there.
func (p *pluginState) restartCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.restarts
}

// countDeath is the counting half of supervise's death branch, ONE locked
// step decided against the process the loop supervises — never against
// the plugin's current state alone (the invariant is stated at the
// branch). The unplanned death of the CURRENT process, while this loop is
// still the plugin's loop, detaches it and counts one crash — a plugin
// that ran stably for StableUptime starts the streak over first: only
// crashes within that uptime chain into a breaker-opening streak — and
// answers whether either streak tripped the breaker. Nothing is counted,
// and the loop ends, when pr is no longer the plugin's current process or
// this loop is no longer the plugin's loop (a re-arm raced the watcher),
// or when the state already says the breaker, an operator's disable or a
// stop took the process (they clear it first). The plugin's state is NOT
// changed here: publishDeath writes it, after the audit rows.
func (p *pluginState) countDeath(gen uint64, pr *proc, death error) (counted, tripped bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.proc != pr || p.loopGen != gen || p.state == StateDisabled || p.state == StateStopped {
		return false, false
	}
	p.proc = nil
	p.detectors = nil // a describe belongs to the process that answered it
	p.rules = nil     // and a rules set too
	if !p.upSince.IsZero() && time.Since(p.upSince) >= StableUptime {
		p.consec = 0
	}
	p.consec++
	p.lastErr = death.Error()
	max := p.host.opts.MaxConsecutiveFailures
	return true, p.consec >= max || p.consecTO >= max
}

// publishDeath is the death branch's other half: the transition the audit
// rows just described — disabled when the breaker tripped, else
// restarting — written only while this loop is still the plugin's loop
// and no operator disable or stop landed meanwhile (their state stands,
// and the loop ends: a disable that raced a crash is never resurrected
// by a stale `restarting`). false: nothing was published.
func (p *pluginState) publishDeath(gen uint64, detail string, death error, tripped bool) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.loopGen != gen || p.state == StateDisabled || p.state == StateStopped {
		return false
	}
	if tripped {
		p.state = StateDisabled
		p.lastErr, p.lastErrV = death.Error(), death
	} else {
		p.state = StateRestarting
		p.lastErr = detail
	}
	p.signalLocked()
	return true
}

// setRunningIfCurrent is supervise's Starting→Running transition, one
// locked step (host_admin.go's stance: an API disable that lands mid-spawn
// is never clobbered by a Running state): it happens only while this loop
// is still the plugin's loop and no operator disable or stop stands. A
// crash recovery is counted as a restart here and only here — when the
// plugin is up again, as the plugin.restarted row says. Reports whether
// the transition happened; false means stale, disabled or stopped won, and
// the caller must kill its process.
func (p *pluginState) setRunningIfCurrent(gen uint64, crashed bool) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.loopGen != gen || p.state == StateDisabled || p.state == StateStopped {
		return false
	}
	p.state = StateRunning
	p.lastErr = ""
	if crashed {
		p.restarts++
	}
	p.signalLocked()
	return true
}

// errLoopReplaced is the kill cause of a process a loop spawned for a
// plugin that was then re-armed, disabled or stopped while the process
// was starting: the process is nobody's.
var errLoopReplaced = errors.New("the plugin was re-armed, disabled or stopped while this process was starting")

// spawnSetAside is the outcome of a spawn attempt that is not the
// plugin's to answer for: the HOST ended its process (an operator's
// disable marked and killed it — design 2.1, a deliberate stop is not a
// crash), or a re-arm replaced the loop, or the plugin was disabled or
// stopped, while the process was starting, so the process was never the
// plugin's. supervise counts no failure for it and goes back to its loop
// top, where a stopped host, a disable that still stands, or a stale loop
// each end it; the plugin's state is left exactly where the stop put it.
type spawnSetAside struct{ err error }

func (e *spawnSetAside) Error() string { return e.err.Error() }

func (e *spawnSetAside) Unwrap() error { return e.err }

// testHoldBeforeAttach and testHoldBeforeRunning are TEST-ONLY
// interleaving points of spawnAndHandshake (supervise_window_test.go): a
// test stores a function to hold the supervise loop at that point until it
// releases it, so a re-arm lands deterministically in a window the loop's
// guards protect: between beginSpawn and the attach (the first point,
// attachIfCurrent's window) and after the handshake, before the loop's
// move to running (the second, setRunningIfCurrent's window). Nil in
// production, where each point costs ONE atomic pointer load compared
// against nil: no allocation, no lock, no call; and both sit on the spawn
// path, which runs once per process and never on a call. Atomic because a
// test stores and clears a hook while a loop may be running (the
// convertBetweenGates precedent, format.go). Nothing outside a test
// stores them.
var (
	testHoldBeforeAttach  atomic.Pointer[func(p *pluginState, pr *proc)]
	testHoldBeforeRunning atomic.Pointer[func(p *pluginState, pr *proc)]
)

// testHold runs the hook a test stored at one interleaving point, if any.
func testHold(slot *atomic.Pointer[func(*pluginState, *proc)], p *pluginState, pr *proc) {
	if fn := slot.Load(); fn != nil {
		(*fn)(p, pr)
	}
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

// deathDetail renders why a process died, with its stderr tail. It is
// read for a dead process (after Dead, ordered by the channel) AND for a
// live one (the restart audit row names the process that just came up),
// so deathErr is read under the mutex it is written under: a process that
// dies while that row is being written must not race the read.
func (p *proc) deathDetail() string {
	p.mu.Lock()
	err := p.deathErr
	p.mu.Unlock()
	if err != nil {
		return err.Error() + " " + p.StderrTail()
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
	// LogDropped counts the plugin log notifications the per-plugin rate
	// limit dropped (design 5.3, G14).
	LogDropped int64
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
			Pending: p.pending, Dropped: p.dropped, LogDropped: p.logDropped,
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

// IsPluginRunning reports whether plugin id is a loaded plugin whose
// state is Running — the one read the triage candidates load makes once
// per batch to silence the `auto_merged` rules of a plugin that is not
// running (add-plugin-supplied-rules, R-R6: an operator disable, an
// opened breaker, a stop or a reload that removed the plugin silences
// its rules with it, no row changed). false for an unknown id, for a
// plugin that is loaded but not started, restarting, disabled or
// stopped. A live read of the state (find + curState), never a cached
// one: the host swaps on every reload and the bridge re-reads per batch.
func (h *Host) IsPluginRunning(id string) bool {
	p := h.find(id)
	if p == nil {
		return false
	}
	return p.curState() == StateRunning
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

// --- detector provider surface (add-detector-plugin-protocol) --------------------
//
// THE MODEL. A plugin detector is DECLARED in the manifest (ids, type
// names, roles — known before any process speaks), DESCRIBED once per
// spawn at registration (design 2.2's full validation) and answered
// through detector.detect (hooks.go). The host keeps two things:
//
//   - THE OWNERSHIP TABLES (Load, above): among the LOADED manifests the
//     id-sorted first plugin owns a type name and the others read
//     conflict; each derived config key gets its owner the same way.
//   - THE DESCRIBE SNAPSHOT: an immutable view built on demand from the
//     live plugin states (cheap — O(plugins × detectors)). A caller that
//     needs a stable view holds the value it got and re-reads on host
//     events; the triage adapter swaps its own pointer on every host
//     load, reload, enable and disable (design section 3).
//
// Liveness is never cached in the snapshot: its state column is read
// from the plugin state at build time, and the bridge reads the state
// again on every call.

// spawnEpochSeq numbers every process spawn in THIS process, across
// host generations: the server builds a NEW host per reload, and a
// per-host counter would hand a reloaded plugin's first spawn the same
// epoch its previous generation had — a consumer diffing epochs to
// decide "same process, keep its record" would keep a dead process's.
var spawnEpochSeq atomic.Int64

// DetectorTypeState is the state vocabulary the park classifier and the
// candidates read share — design 2.1's table, one value per declared
// plugin type.
type DetectorTypeState string

const (
	DetectorStateRunning     DetectorTypeState = "running"     // running and validly described
	DetectorStateStarting    DetectorTypeState = "starting"    // loaded, never started / starting
	DetectorStateDown        DetectorTypeState = "down"        // restarting (crash backoff) / stopped
	DetectorStateDisabled    DetectorTypeState = "disabled"    // operator, config, a permanent error or the host breaker
	DetectorStateConflict    DetectorTypeState = "conflict"    // another loaded plugin owns the name or the key
	DetectorStateUnavailable DetectorTypeState = "unavailable" // running without a valid describe
)

// DetectorDescribeEvent is what Options.OnDetectorDescribe receives:
// the plugin and the describe its fresh process just answered
// (validated, in the manifest's declared order).
type DetectorDescribeEvent struct {
	PluginID  string
	Detectors []DetectorDescriptor
}

// DetectorRulesEvent is what Options.OnDetectorRules receives (plugin
// API 1.3.0, add-plugin-supplied-rules): the plugin, the VALIDATED rule
// set its fresh process just answered (in the plugin's order; empty when
// it answered {"rules": []}, never nil for a spawn that was asked) and
// the spawn's epoch (SpawnEpoch: strictly increasing per spawn, so a
// consumer that books per process can tell a respawn's answer from a
// duplicate delivery of the same spawn's). The booking rides it per
// project (R-R8); nothing here names a project, an org or a case.
type DetectorRulesEvent struct {
	PluginID string
	Rules    []RuleProposal
	Epoch    int64
}

// DetectorRegistration is one declared detector of one LOADED plugin in
// the describe snapshot, whatever the plugin's state. The manifest's
// half (ids, types, roles, the derived key, ownership) is known before
// any process speaks; the described half is the live describe while the
// process that answered it is alive (Described, the whole Desc, Compiled)
// and, once that process is gone, the display fields of the LAST VALID
// describe kept in Desc alone (design 2.1) — see Desc.
type DetectorRegistration struct {
	PluginID   string
	DetectorID string
	// ProducerID is THE one producer id, <pluginId>/<detectorId>: the
	// stored detector_id, the host-hash domain tag and the breaker and
	// health key (design section 3). A plugin id is dotted lowercase
	// with neither "/" nor "_", so it can never equal a js det_ row id.
	ProducerID string
	// ConfigKey is the derived policy key (design 2.2): p- plus 16 hex.
	ConfigKey string
	// State is the plugin's host state (loaded | starting | running |
	// restarting | disabled | stopped).
	State State
	// KeyOwner is false when another loaded plugin's detector derives
	// the same key (the id-sorted later one reads conflict).
	KeyOwner bool
	// Described: a valid describe answered and its process is alive — the
	// only state in which Desc is the WHOLE descriptor and Compiled is set.
	Described bool
	// Desc is the live describe while Described is set. While it is not —
	// the plugin is loaded, starting, down, restarting, disabled or
	// stopped — Desc carries the DISPLAY fields of the last valid describe
	// (design 2.1, kept for display): the detector's name and description,
	// and per type its confidence, strictness and warning; the id and the
	// type names are kept to find them by. Generation, needs, configSchema
	// and the types' role are empty: a kept copy is text for a reader (the
	// candidates read), never a formula or a schema, and the role always
	// comes from the manifest (Types). The copy is replaced by the next
	// valid describe and goes with the plugin state — gone when the plugin
	// is removed or its manifest changes (a reload rebuilds the state). A
	// detector never described has an empty Desc: the editor shows the
	// type name alone.
	Desc DetectorDescriptor
	// Compiled is the configSchema as the HOST compiled it (hermetic, one
	// dialect, bounded in expansion; nil when the detector declares no
	// schema). It is what a save-time path validates a config against;
	// Host.DetectorCompiledSchema answers it for a running plugin.
	Compiled *jsonschema.Schema
	Types    []DetectorTypeRegistration
}

// DetectorTypeRegistration is one declared type in the snapshot.
type DetectorTypeRegistration struct {
	Name string
	// Role is the MANIFEST's role — known before any describe answers.
	Role string
	// Owner is false when another loaded plugin owns the name.
	Owner bool
	State DetectorTypeState
}

// DetectorSnapshot is the immutable describe snapshot over every loaded
// plugin. The same value answers the three readers of design section 3:
// the family adapter (Types and roles, before any process speaks), the
// candidates read (the state column) and the save-time config path (the
// derived-key table). A plugin that is not running — loaded, starting,
// down, restarting, disabled or stopped — keeps the DISPLAY fields of its
// last valid describe in each registration's Desc (the detector's name and
// description, per type its confidence, strictness and warning), and only
// those: Described stays false and Compiled is nil, so a kept copy is text
// for a reader, never a live describe (DetectorRegistration).
type DetectorSnapshot struct {
	Detectors []DetectorRegistration // plugin id, then manifest order
	byKey     map[string]int         // derived key → the index of its OWNER
}

// Type answers the registration and the type entry owning name. When
// two loaded plugins declare the name, the OWNER answers (the id-sorted
// first), never the conflict loser.
func (s *DetectorSnapshot) Type(name string) (DetectorRegistration, DetectorTypeRegistration, bool) {
	var first DetectorRegistration
	var firstType DetectorTypeRegistration
	found := false
	for _, d := range s.Detectors {
		for _, t := range d.Types {
			if t.Name != name {
				continue
			}
			if t.Owner {
				return d, t, true
			}
			if !found {
				first, firstType, found = d, t, true
			}
		}
	}
	return first, firstType, found
}

// ByConfigKey resolves a derived policy key back to its detector
// (design 2.2's table). A colliding loser is not resolvable through it,
// and neither is a key whose plugin is gone: that one validates by
// grammar alone and stays inert, like a removed type's name.
func (s *DetectorSnapshot) ByConfigKey(key string) (DetectorRegistration, bool) {
	if i, ok := s.byKey[key]; ok {
		return s.Detectors[i], true
	}
	return DetectorRegistration{}, false
}

// DetectorSnapshot builds the current describe snapshot (immutable once
// returned). It reads the host's plugin list and ownership tables under
// h.mu and each plugin's describe and state under its own lock.
func (h *Host) DetectorSnapshot() *DetectorSnapshot {
	h.mu.Lock()
	ps := append([]*pluginState(nil), h.plugins...)
	typeOwners, keyOwners := h.detOwners, h.detKeys
	h.mu.Unlock()
	snap := &DetectorSnapshot{byKey: map[string]int{}}
	for _, p := range ps {
		p.mu.Lock()
		descs := append([]describedDetector(nil), p.detectors...)
		kept := append([]DetectorDescriptor(nil), p.lastDescribe...)
		st, stopping := p.state, p.stopping
		p.mu.Unlock()
		for _, d := range p.manifest.Detectors {
			producer := p.manifest.ID + "/" + d.ID
			key := DetectorConfigKey(p.manifest.ID, d.ID)
			reg := DetectorRegistration{
				PluginID:   p.manifest.ID,
				DetectorID: d.ID,
				ProducerID: producer,
				ConfigKey:  key,
				State:      st,
				KeyOwner:   keyOwners[key] == producer,
				Types:      make([]DetectorTypeRegistration, 0, len(d.Types)),
			}
			for i := range descs {
				if descs[i].Desc.ID == d.ID {
					reg.Described, reg.Desc, reg.Compiled = true, descs[i].Desc, descs[i].Compiled
					break
				}
			}
			if !reg.Described {
				// Not live: the display fields of the LAST VALID describe this
				// plugin state held, if it ever held one (design 2.1).
				for i := range kept {
					if kept[i].ID == d.ID {
						reg.Desc = kept[i]
						break
					}
				}
			}
			for _, t := range d.Types {
				owner := typeOwners[t.Name] == p.manifest.ID
				reg.Types = append(reg.Types, DetectorTypeRegistration{
					Name:  t.Name,
					Role:  t.Role,
					Owner: owner,
					State: detectorTypeState(st, owner, reg.KeyOwner, reg.Described, stopping),
				})
			}
			if reg.KeyOwner {
				snap.byKey[key] = len(snap.Detectors)
			}
			snap.Detectors = append(snap.Detectors, reg)
		}
	}
	return snap
}

// detectorTypeState is design 2.1's table: the host state, the
// ownership, "has this process a valid describe" and the stopping mark →
// the one state a reader sees. A conflict loser reads conflict whatever
// its process does. The stopping row stands in while the host state still
// says running (the shutdown notice and its grace): a plugin the host is
// stopping deliberately reads down (transient, producer_down) before the
// stop completes. Once it completes, the state's own row reads: an
// operator's disable is disabled (deterministic, plugin_disabled — the
// immediate fallback, so the mark must never soften it) and a stop reads
// down. A running plugin without a valid describe reads unavailable
// (transient); loaded and starting read starting; restarting and stopped
// read down.
func detectorTypeState(host State, owner, keyOwner, described, stopping bool) DetectorTypeState {
	if !owner || !keyOwner {
		return DetectorStateConflict
	}
	if stopping && host == StateRunning {
		return DetectorStateDown
	}
	switch host {
	case StateRunning:
		if described {
			return DetectorStateRunning
		}
		return DetectorStateUnavailable
	case StateLoaded, StateStarting:
		return DetectorStateStarting
	case StateRestarting, StateStopped:
		return DetectorStateDown
	case StateDisabled:
		return DetectorStateDisabled
	}
	return DetectorStateDown
}

// DetectorProviders returns one provider per RUNNING plugin with a
// valid describe, plugin id order. A loaded, starting, restarting,
// stopped or disabled plugin exposes none — its types stay OWNED in the
// snapshot (the bridge attaches a hook for every declaring plugin) and
// the call refuses through the state the bridge reads per call.
func (h *Host) DetectorProviders() []DetectorProvider {
	return collect(h, func(p *pluginState) bool {
		return p.curState() == StateRunning && p.manifest.HasCapability(CapTriageDetector) && p.describedCount() > 0
	}, func(p *pluginState) DetectorProvider { return detectorProvider{p: p} })
}

// SpawnEpoch answers the plugin's latest spawn epoch: positive once the
// plugin spawned, strictly increasing on every spawn (a crash and its
// respawn, an operator re-arm, a new host generation), 0 for an unknown
// plugin. A consumer that caches per-process state keys it on the epoch
// and resets when it moves (design section 3: a fresh process earns a
// fresh record).
func (h *Host) SpawnEpoch(pluginID string) int64 {
	p := h.find(pluginID)
	if p == nil {
		return 0
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.epoch
}

// InheritDetectorOwners hands the previous host generation's detector
// ownership table — and its declarer sets — to this one, so its next
// Load diffs against them: it writes detector.plugin.owner_changed when
// the reload changed an owner, and detector.plugin.conflict for every
// conflict whose winner or loser set differs from the previous load's
// (one that resolves and returns is written again; the server
// builds a NEW host per reload; without the hand-off every load would be
// a first sight). Call it before Load. A host that already owns a table
// keeps its own.
func (h *Host) InheritDetectorOwners(prev *Host) {
	if prev == nil || prev == h {
		return
	}
	prev.mu.Lock()
	table, declarers := prev.detOwners, prev.detDeclarers
	prev.mu.Unlock()
	if len(table) == 0 {
		return
	}
	h.mu.Lock()
	if len(h.detOwners) == 0 {
		h.detOwners = maps.Clone(table)
		h.detDeclarers = maps.Clone(declarers)
	}
	h.mu.Unlock()
}

// auditDetectorConflicts writes detector.plugin.conflict for every type
// this load finds declared by more than one manifest: a conflict is
// worth a row at FIRST SIGHT, unlike a generation, which is not a change
// (P-13, the master's ruling on the docs lane's finding — before it a
// first boot with two plugins declaring one type wrote nothing). The row
// names the owner (the id-sorted first) and the losers. It is written
// again whenever the winner or the loser set of that type differs from
// the PREVIOUS LOAD's (its declarer sets and owner table, handed over
// with the table): a reload that changes nothing writes nothing, and a
// conflict that resolves and returns is a new event, written again (the
// master's ruling: each change against the previous load is a row).
func (h *Host) auditDetectorConflicts(prevOwners, owners map[string]string, prevDeclarers, declarers map[string][]string) {
	for _, typ := range sortedMapKeys(declarers) {
		losers := conflictLosers(declarers[typ], owners[typ])
		if len(losers) == 0 {
			continue // one declarer: not a conflict
		}
		owner := owners[typ]
		if prev, had := prevDeclarers[typ]; had && prevOwners[typ] == owner && slices.Equal(conflictLosers(prev, owner), losers) {
			continue // the same conflict as the previous load declared for this type
		}
		h.audit(AuditDetectorConflict, owner, strings.Join(losers, ", "), typ,
			fmt.Sprintf("detector type %s: %s owns it (the id-sorted first among the loaded manifests); also declared by %s, which read conflict (facts stored under a loser's producer ids never match: a plugin can never write another producer's identity)",
				typ, owner, strings.Join(losers, ", ")))
	}
}

// conflictLosers lists, sorted, the declarers of a type other than its
// owner (a type with one declarer has none).
func conflictLosers(declarers []string, owner string) []string {
	losers := make([]string, 0, len(declarers))
	for _, id := range declarers {
		if id != owner {
			losers = append(losers, id)
		}
	}
	return losers
}

// DetectorConfigKey derives the policy key a plugin detector's config is
// stored under (design 2.2): p- plus the first 16 lowercase hex
// characters of sha256("<pluginId>/<detectorId>") — 18 characters inside
// the policy's [a-z0-9-] grammar, so no migration and no edit to the
// grammar check. A one-way label: the host resolves it back through the
// snapshot's key table, never by parsing.
func DetectorConfigKey(pluginID, detectorID string) string {
	sum := sha256.Sum256([]byte(pluginID + "/" + detectorID))
	return "p-" + hex.EncodeToString(sum[:])[:16]
}

// detectorDeclarers lists, per declared type, the sorted ids of the
// loaded manifests that declare it: the set a conflict row is about.
func detectorDeclarers(loaded []*pluginState) map[string][]string {
	out := map[string][]string{}
	for _, p := range loaded {
		for _, d := range p.manifest.Detectors {
			for _, t := range d.Types {
				if !slices.Contains(out[t.Name], p.manifest.ID) {
					out[t.Name] = append(out[t.Name], p.manifest.ID)
				}
			}
		}
	}
	for typ := range out {
		sort.Strings(out[typ])
	}
	return out
}

// detectorOwners computes both ownership tables over the loaded
// manifests (id-sorted): type name → owning plugin id, derived key →
// owning producer id. The first declarer owns; the others read conflict.
func detectorOwners(loaded []*pluginState) (types, keys map[string]string) {
	keys = detectorKeyTable(loaded, DetectorConfigKey)
	types = map[string]string{}
	for _, p := range loaded {
		for _, d := range p.manifest.Detectors {
			for _, t := range d.Types {
				if _, taken := types[t.Name]; !taken {
					types[t.Name] = p.manifest.ID
				}
			}
		}
	}
	return types, keys
}

// detectorKeyTable derives the config-key table over the loaded
// manifests: key → owning producer id. The id-sorted first detector
// deriving a key owns it and a later one reads conflict — a safety net
// at 64 bits, not an expected event (the collision pin injects keyFn).
func detectorKeyTable(loaded []*pluginState, keyFn func(pluginID, detectorID string) string) map[string]string {
	ps := append([]*pluginState(nil), loaded...)
	sort.SliceStable(ps, func(i, j int) bool { return ps[i].manifest.ID < ps[j].manifest.ID })
	keys := map[string]string{}
	for _, p := range ps {
		for _, d := range p.manifest.Detectors {
			key := keyFn(p.manifest.ID, d.ID)
			if _, taken := keys[key]; !taken {
				keys[key] = p.manifest.ID + "/" + d.ID
			}
		}
	}
	return keys
}

// auditOwnerChanges writes detector.plugin.owner_changed for every type
// whose owner changed between the previous table and this load, in the
// words that fit the cause (design 2.2's ruling): a REMOVAL when the
// former owner's manifest is gone, an ADDITION when a newly loaded
// plugin sorts first and takes the type while the former owner still
// declares it (and reads conflict). A first sight is not a change.
func (h *Host) auditOwnerChanges(prev, next map[string]string, loaded map[string]bool) {
	for _, typ := range sortedMapKeys(next) {
		old, had := prev[typ]
		owner := next[typ]
		if !had || old == owner {
			continue
		}
		detail := fmt.Sprintf("detector type %s: %s no longer declares it; %s owns it among the loaded manifests (facts stored under %s's producer ids never match under the new owner's)",
			typ, old, owner, old)
		if loaded[old] {
			detail = fmt.Sprintf("detector type %s: %s is newly loaded and sorts first among the loaded manifests, so it takes the type; %s still declares it and reads conflict (facts stored under %s's producer ids never match under the new owner's)",
				typ, owner, old, old)
		}
		h.audit(AuditDetectorOwnerChanged, owner, old, owner, detail)
	}
}

func sortedMapKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// --- registration: the describe at handshake --------------------------------------

// auditDescribeRefusal writes plugin.detector_describe_rejected when err
// is a refused detector.describe — once per refused spawn, naming the
// state the plugin takes next (restarting, or disabled when this refusal
// opened the breaker). Any other start failure is not audited here.
func (p *pluginState) auditDescribeRefusal(err error, next State) {
	var dse *DetectorDescribeError
	if !errors.As(err, &dse) {
		return
	}
	p.host.audit(AuditDetectorDescribeRejected, p.manifest.ID, string(StateStarting), string(next), dse.ProtocolError.Detail)
}

// registerDetectors calls detector.describe once for this spawn and
// stores the validated set. Every failure is a DetectorDescribeError —
// a ProtocolError, never permanent (errors.go) — carrying the plugin's
// stderr tail; the supervisor restarts the plugin and the host breaker
// disables it on the third consecutive refusal (design 2.1's arc).
// registerDetectors calls detector.describe once for this spawn and
// stores the validated set, each detector with the schema the host
// compiled for it. Every failure is a DetectorDescribeError, a
// ProtocolError that is never permanent (errors.go), carrying the
// plugin's stderr tail; the supervisor restarts the plugin and the host
// breaker disables it on the third consecutive refusal (design 2.1's
// arc). The describe hook is NOT fired here: see notifyDetectorDescribe.
func (p *pluginState) registerDetectors(ctx context.Context, pr *proc) error {
	refuse := func(detail string) error {
		return &DetectorDescribeError{ProtocolError: &ProtocolError{
			PluginID: p.manifest.ID,
			Detail:   capDetail(fmt.Sprintf("%s refused: %s", MethodDetectorDescribe, detail)),
			Stderr:   pr.StderrTail(),
		}}
	}
	raw, err := pr.call(ctx, MethodDetectorDescribe, map[string]any{})
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return refuse(fmt.Sprintf("no answer within the handshake budget (%s)", p.host.opts.HandshakeTimeout))
		}
		return refuse(err.Error())
	}
	descs, verr := validateDetectorDescribe(p.manifest, raw, pr.StderrTail())
	if verr != nil {
		var pe *ProtocolError
		if errors.As(verr, &pe) {
			return &DetectorDescribeError{ProtocolError: pe}
		}
		return refuse(verr.Error())
	}
	p.setDetectors(descs)
	return nil
}

// notifyDetectorDescribe fires Options.OnDetectorDescribe for a spawn
// that just reached Running with a valid describe. It runs on the
// supervise goroutine AFTER the credential step and the state
// transition (the review of record, W-4: fire after success), so the
// generation bookkeeping never runs for a spawn that failed at any step
// (handshake, describe, credential) or lost a disable that landed
// mid-spawn. The hook must not block.
func (p *pluginState) notifyDetectorDescribe() {
	fn := p.host.opts.OnDetectorDescribe
	if fn == nil {
		return
	}
	p.mu.Lock()
	descs := make([]DetectorDescriptor, 0, len(p.detectors))
	for _, d := range p.detectors {
		descs = append(descs, d.Desc)
	}
	p.mu.Unlock()
	if len(descs) == 0 {
		return
	}
	fn(DetectorDescribeEvent{PluginID: p.manifest.ID, Detectors: descs})
}

// DetectorCompiledSchema answers the schema the host compiled for one
// described detector of a RUNNING plugin: the very schema the host's own
// compile produced (the refusing loader, the hierarchical base, the one
// dialect and the expansion bound), so a save-time path validates a
// config against it without compiling the text a second time (the
// triage lane's second hermetic compile would drift from this one).
// ok is false for an unknown plugin, a plugin that is not running with
// a valid describe, or a detector it does not describe; ok is true with
// a nil schema for a described detector that declares no config schema.
// The value is immutable and safe for concurrent use (the validator
// keeps a validation's state in its own validator value, never in the
// schema) and it stays valid after the plugin respawns or the host
// stops: a later describe answers a new value, the old one still works.
func (h *Host) DetectorCompiledSchema(pluginID, detectorID string) (*jsonschema.Schema, bool) {
	p := h.find(pluginID)
	if p == nil {
		return nil, false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.state != StateRunning {
		return nil, false
	}
	for _, d := range p.detectors {
		if d.Desc.ID == detectorID {
			return d.Compiled, true
		}
	}
	return nil, false
}

// --- registration: the rules at handshake (add-plugin-supplied-rules) ----------

// registerRules calls detector.rules once for this spawn (plugin API
// 1.3.0, R-R2) under the CALL budget — never the handshake's: one
// advisory call must not hold the spawn past DefaultCallTimeout — and
// stores the validated set. It NEVER fails the spawn: a refused answer
// (a call that errored or timed out, structural garbage, a refused
// field, an answer whose every entry was dropped) costs the plugin its
// rules for this spawn and NOTHING else — no restart, no breaker count
// (there is no breaker for rules: the surface is advisory and inert,
// and the three-strike law stays with the capabilities that act). One
// plugin.rules_rejected row per refused spawn names the field, bounded
// by capDetail with every echoed value through echo. Content garbage
// drops the ENTRY and is counted in one rate-limited log line per plugin
// per second (logGarbage). The rules hook is NOT fired here: see
// notifyDetectorRules.
func (p *pluginState) registerRules(ctx context.Context, pr *proc) {
	budget := p.callTimeout()
	// refuse writes the spawn's one row and one log line; detail is the
	// whole sentence, already bounded (a validation refusal arrives as
	// the ProtocolError's own capped detail; a call error is bounded here).
	refuse := func(detail string) {
		p.host.audit(AuditRulesRejected, p.manifest.ID, string(StateStarting), string(StateStarting), detail)
		p.host.log.Warn("plugin: "+detail, "plugin", p.manifest.ID)
	}
	// The spawn's own context, narrowed to the call budget: the smaller of
	// the two bounds the call, and a spawn the host is ending takes the
	// call with it.
	rctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	raw, err := pr.call(rctx, MethodDetectorRules, map[string]any{})
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			refuse(capDetail(fmt.Sprintf("%s refused: no answer within the call budget (%s)", MethodDetectorRules, budget)))
			return
		}
		refuse(capDetail(fmt.Sprintf("%s refused: %s", MethodDetectorRules, err)))
		return
	}
	rules, drops, verr := validateRules(p.manifest, raw, pr.StderrTail())
	if verr != nil {
		var pe *ProtocolError
		if errors.As(verr, &pe) {
			refuse(pe.Detail) // "detector.rules refused (<field>): ...", capped and echoed by the validator
			return
		}
		refuse(capDetail(fmt.Sprintf("%s refused: %s", MethodDetectorRules, verr)))
		return
	}
	if len(drops) > 0 {
		p.logGarbage(fmt.Sprintf("detector.rules: dropped %d of %d answered entries as content garbage (%s)",
			len(drops), len(drops)+len(rules), strings.Join(drops, "; ")))
	}
	p.setRules(rules)
}

// notifyDetectorRules fires Options.OnDetectorRules for a spawn that
// reached Running with a validated detector.rules answer, an empty list
// included (the describe hook's law, notifyDetectorDescribe): on the
// supervise goroutine AFTER the state transition, never for a refused
// answer (that is AuditRulesRejected, which stores nothing), a spawn
// the host set aside, or a plugin that was never asked (below 1.3.0, or
// without the capability: its rules stay nil). The event carries the
// spawn's epoch (p.epoch, the value SpawnEpoch answers) so a consumer
// can tell a respawn's answer from a redelivery of the same spawn's.
// The hook must not block.
func (p *pluginState) notifyDetectorRules() {
	fn := p.host.opts.OnDetectorRules
	if fn == nil {
		return
	}
	p.mu.Lock()
	rules, epoch := p.rules, p.epoch
	p.mu.Unlock()
	if rules == nil {
		return // never asked or refused: nothing to book (an empty answer is non-nil)
	}
	copy := append(make([]RuleProposal, 0, len(rules)), rules...)
	fn(DetectorRulesEvent{PluginID: p.manifest.ID, Rules: copy, Epoch: epoch})
}

// setRules stores the current process's validated rules (nil = none).
func (p *pluginState) setRules(r []RuleProposal) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.rules = r
}

// markStopping marks the plugin and its current process with the cause,
// the moment the host begins ending it deliberately (design 2.1, THE SENT
// CONTRACT): before the shutdown notice or the kill. Idempotent — the
// first cause stays. From the mark on, new calls are refused as not sent
// (ErrNotSent; the detector surface wraps ErrDetectorUnavailable) and a
// written call the stop abandons answers ErrStopped, never ErrPluginDead.
func (p *pluginState) markStopping(cause error) {
	p.mu.Lock()
	if !p.stopping {
		p.stopping, p.stopCause = true, cause
	}
	pr := p.proc
	p.mu.Unlock()
	if pr != nil {
		pr.markStopping(cause)
	}
}

// clearStopping unmarks a re-armed plugin: its next process starts clean.
func (p *pluginState) clearStopping() {
	p.mu.Lock()
	p.stopping, p.stopCause = false, nil
	p.mu.Unlock()
}

func (p *pluginState) setDetectors(d []describedDetector) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.detectors = d
	p.lastDescribe = displayDescribe(d)
}

// displayDescribe reduces a validated describe to its display fields —
// the detector's id, name and description, and per type its name,
// confidence, strictness and warning — and nothing else: a kept copy is
// text a reader sees, never a formula (generation, needs) or a schema
// (configSchema, compiled), and the role always comes from the manifest.
func displayDescribe(d []describedDetector) []DetectorDescriptor {
	out := make([]DetectorDescriptor, 0, len(d))
	for _, dd := range d {
		keep := DetectorDescriptor{ID: dd.Desc.ID, Name: dd.Desc.Name, Description: dd.Desc.Description}
		for _, t := range dd.Desc.Types {
			keep.Types = append(keep.Types, DetectorTypeDescriptor{Name: t.Name, Confidence: t.Confidence, Strictness: t.Strictness, Warning: t.Warning})
		}
		out = append(out, keep)
	}
	return out
}

// describedCount answers how many detectors the current process
// described (0 before the answer, after a refusal, once it is gone).
func (p *pluginState) describedCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.detectors)
}

// wireDetector and wireDetectorType are the describe's decode shapes.
// refines is decoded RAW so its mere presence can be refused; every
// other unknown field is tolerated (the wire-tolerant side).
type wireDetector struct {
	ID           string             `json:"id"`
	Name         string             `json:"name"`
	Description  string             `json:"description"`
	Generation   string             `json:"generation"`
	Needs        []string           `json:"needs"`
	Types        []wireDetectorType `json:"types"`
	ConfigSchema json.RawMessage    `json:"configSchema"`
}

type wireDetectorType struct {
	Name       string          `json:"name"`
	Role       string          `json:"role"`
	Confidence string          `json:"confidence"`
	Strictness string          `json:"strictness"`
	Warning    string          `json:"warning"`
	Refines    json.RawMessage `json:"refines"`
}

// detectorGenerationRe pins the formula generation (DetectorGenerationCap
// is its length — keep the two in step).
var detectorGenerationRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,32}$`)

var detectorNeeds = map[string]bool{
	DetectorNeedStatus: true, DetectorNeedMessage: true, DetectorNeedTrace: true, DetectorNeedStableKey: true,
}

var detectorStrictnesses = map[string]bool{
	DetectorStrictnessMessage: true, DetectorStrictnessWindow: true,
	DetectorStrictnessCase: true, DetectorStrictnessAssertion: true,
}

// validateDetectorDescribe is design 2.2's full validation of one
// detector.describe answer against the manifest. Any failure is a
// ProtocolError naming the field; the plugin never reaches running for
// detection on a refused describe. The detector set and every type set
// must EQUAL the manifest's declaration (extra AND missing refuse);
// the role repeats the manifest's; confidence, strictness, needs and
// the generation are the vocabularies; the three rendered strings are
// capped and clean; the schema compiles hermetically, in the one
// dialect, bounded in expansion; a plugin cannot claim refines. The
// answer is the validated set in the manifest's declared order, each
// detector with the schema the host compiled for it.
//
// Every plugin-supplied value a refusal repeats goes through echo
// (quoted, 64 bytes) and every detail through capDetail (the review of
// record, W-2): a plugin's bytes never ride into the audit table
// unbounded, and a value that is only named (refines) is not echoed.
func validateDetectorDescribe(m Manifest, raw json.RawMessage, stderr string) ([]describedDetector, error) {
	perr := func(field, format string, a ...any) error {
		return &ProtocolError{PluginID: m.ID, Stderr: stderr,
			Detail: capDetail(fmt.Sprintf("%s refused (%s): %s", MethodDetectorDescribe, field, fmt.Sprintf(format, a...)))}
	}
	declared := func() string {
		ids := make([]string, 0, len(m.Detectors))
		for _, d := range m.Detectors {
			ids = append(ids, d.ID)
		}
		return strings.Join(ids, ", ")
	}
	if len(raw) > DetectorMaxResponseBytes {
		return nil, perr("result", "%d bytes, over the %d MiB cap", len(raw), DetectorMaxResponseBytes>>20)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		return nil, perr("result", "not a JSON object: %v", err)
	}
	listed, ok := top["detectors"]
	if !ok || string(listed) == "null" {
		return nil, perr("detectors", "the describe lists no detectors; the manifest declares %s", declared())
	}
	var wire []wireDetector
	if err := json.Unmarshal(listed, &wire); err != nil {
		return nil, perr("detectors", "not a detector list (%v); the manifest declares %s", err, declared())
	}
	if len(wire) == 0 {
		return nil, perr("detectors", "the describe lists no detectors; the manifest declares %s", declared())
	}
	byID := map[string]describedDetector{}
	for i, d := range wire {
		where := fmt.Sprintf("detectors[%d]", i)
		if _, dup := byID[d.ID]; dup {
			return nil, perr(where+".id", "detector %s is listed twice", echo(d.ID))
		}
		decl, ok := m.DeclaresDetector(d.ID)
		if !ok {
			return nil, perr(where+".id", "detector %s is not declared in the manifest (declares %s)", echo(d.ID), declared())
		}
		if err := cleanDetectorText(perr, where+".name", d.Name, DetectorNameCap, true); err != nil {
			return nil, err
		}
		if err := cleanDetectorText(perr, where+".description", d.Description, DetectorDescriptionCap, false); err != nil {
			return nil, err
		}
		if !detectorGenerationRe.MatchString(d.Generation) {
			return nil, perr(where+".generation", "%s must be 1 to 32 characters of [A-Za-z0-9._-] (the formula generation)", echo(d.Generation))
		}
		needs := make([]string, 0, len(d.Needs))
		for _, n := range d.Needs {
			if !detectorNeeds[n] {
				return nil, perr(where+".needs", "%s is not one of status | message | trace | stable_key", echo(n))
			}
			if !containsStr(needs, n) {
				needs = append(needs, n)
			}
		}
		compiled, cerr := compileDetectorSchemaCompiled(d.ConfigSchema)
		if cerr != nil {
			return nil, perr(where+".configSchema", "%v", cerr)
		}
		seenType := map[string]bool{}
		types := make([]DetectorTypeDescriptor, 0, len(d.Types))
		for j, t := range d.Types {
			tw := fmt.Sprintf("%s.types[%d]", where, j)
			declT, ok := m.DeclaredDetectorType(t.Name)
			if !ok || declT.DetectorID() != d.ID {
				return nil, perr(tw+".name", "type %s is not declared by detector %s in the manifest", echo(t.Name), echo(d.ID))
			}
			if t.Role != DetectorRolePrimary && t.Role != DetectorRoleSuggest {
				return nil, perr(tw+".role", "%s is not primary or suggest", echo(t.Role))
			}
			if t.Role != declT.Role {
				return nil, perr(tw+".role", "%s differs from the manifest's %q for %s", echo(t.Role), declT.Role, t.Name)
			}
			if t.Confidence != DetectorConfidenceHigh && t.Confidence != DetectorConfidenceMedium {
				return nil, perr(tw+".confidence", "%s is not high or medium", echo(t.Confidence))
			}
			if !detectorStrictnesses[t.Strictness] {
				return nil, perr(tw+".strictness", "%s is not one of message | window | case+window | assertion", echo(t.Strictness))
			}
			if err := cleanDetectorText(perr, tw+".warning", t.Warning, DetectorWarningCap, false); err != nil {
				return nil, err
			}
			if len(t.Refines) > 0 && string(t.Refines) != "null" {
				return nil, perr(tw+".refines", "a plugin cannot claim refinement edges (RULING R6)")
			}
			seenType[t.Name] = true
			types = append(types, DetectorTypeDescriptor{Name: t.Name, Role: t.Role, Confidence: t.Confidence, Strictness: t.Strictness, Warning: t.Warning})
		}
		for _, declT := range decl.Types {
			if !seenType[declT.Name] {
				return nil, perr(where+".types", "the manifest declares type %s for this detector but the describe does not list it (extra or missing entries refuse)", declT.Name)
			}
		}
		schema := d.ConfigSchema
		if len(schema) == 0 || string(schema) == "null" {
			schema = nil
		}
		byID[d.ID] = describedDetector{
			Desc:     DetectorDescriptor{ID: d.ID, Name: d.Name, Description: d.Description, Generation: d.Generation, Needs: needs, Types: types, ConfigSchema: schema},
			Compiled: compiled,
		}
	}
	out := make([]describedDetector, 0, len(m.Detectors))
	for _, d := range m.Detectors {
		dd, ok := byID[d.ID]
		if !ok {
			return nil, perr("detectors", "the manifest declares detector %q but the describe does not list it (extra or missing entries refuse)", d.ID)
		}
		out = append(out, dd)
	}
	return out, nil
}

// cleanDetectorText is design 2.2's text law for the three rendered
// strings: a byte cap (bytes, not runes) and NO control character
// (Unicode Cc, newline and tab included: these are single-line labels),
// NO line or paragraph separator (U+2028, U+2029), NO zero-width
// character (U+200B to U+200D, U+2060 to U+2064, U+FEFF) and NO
// bidirectional override, isolate or mark, so a plugin can never break,
// reorder or hide the text an operator's tenants read.
func cleanDetectorText(perr func(field, format string, a ...any) error, field, s string, max int, required bool) error {
	if s == "" {
		if required {
			return perr(field, "is empty (a single-line label)")
		}
		return nil
	}
	if d := detectorTextDefect(s, max); d != "" {
		return perr(field, "%s", d)
	}
	return nil
}

// detectorTextDefect is the text law itself, as a verdict: the FIRST
// defect of s under cleanDetectorText's law (the byte cap, then each
// character class in the law's order), or "" when s is clean. One law,
// two callers: the describe refuses through cleanDetectorText, and a
// proposed rule's text (validateRules) is judged here so content garbage
// can DROP the entry instead of refusing the answer.
func detectorTextDefect(s string, max int) string {
	if len(s) > max {
		return fmt.Sprintf("%d bytes, over the %d-byte cap", len(s), max)
	}
	for i, r := range s {
		switch {
		case unicode.IsControl(r):
			return fmt.Sprintf("control character U+%04X at byte %d (these are single-line labels)", r, i)
		case r == 0x2028 || r == 0x2029:
			return fmt.Sprintf("line or paragraph separator U+%04X at byte %d (these are single-line labels)", r, i)
		case detectorZeroWidth(r):
			return fmt.Sprintf("zero-width character U+%04X at byte %d (a plugin cannot break, reorder or hide the text its readers see)", r, i)
		case detectorBidiControl(r):
			return fmt.Sprintf("bidirectional character U+%04X at byte %d (a plugin cannot reorder or hide the text its readers see)", r, i)
		}
	}
	return ""
}

// --- detector.rules: the proposed rules (add-plugin-supplied-rules, R-R2) ---------

// Rules wire caps (R-R2).
const (
	// RulesMaxPerAnswer bounds the entries one detector.rules answer may
	// carry: more refuses the whole answer (structural garbage).
	RulesMaxPerAnswer = 100
	// RulesRegexCap bounds each proposed regex in bytes: Go RE2 cannot
	// backtrack, so a regex cannot stall the host — the cap bounds the
	// compile and the stored text. An over-long regex drops its ENTRY
	// (content garbage).
	RulesRegexCap = 2 << 10
)

// wireRule is one proposed rule's decode shape. The eight refused-by-
// presence fields are decoded RAW so their mere PRESENCE can be refused
// (the describe's refines precedent); every other unknown field is
// tolerated and ignored (the version law's wire tolerance).
type wireRule struct {
	Key            string          `json:"key"`
	Name           json.RawMessage `json:"name"`
	Description    json.RawMessage `json:"description"`
	MessageRe      string          `json:"messageRe"`
	TraceRe        string          `json:"traceRe"`
	TargetDefectID json.RawMessage `json:"targetDefectId"`
	Target         json.RawMessage `json:"target"`
	DefectID       json.RawMessage `json:"defectId"`
	Mode           json.RawMessage `json:"mode"`
	AutoMerge      json.RawMessage `json:"autoMerge"`
	Priority       json.RawMessage `json:"priority"`
}

// The refusal's two reasons, by field class.
const (
	// ruleWhyHuman: the fields guards 1 to 3 are about.
	ruleWhyHuman = "a proposal is standalone by construction, and a target, a mode, the routing flag and a priority are the human's at accept, never the plugin's"
	// ruleWhyUnkept: the fields the host accepts nowhere — neither is
	// stored or shown, so neither is taken (the code review of record,
	// item 6, RULED: a field is accepted as metadata only if the host
	// stores and shows it).
	ruleWhyUnkept = "the host keeps no name and no description for a rule: a proposal is known by its key and shown by its plugin id and key"
)

// ruleRefusedFields names, in refusal order, the fields whose presence
// on an entry refuses the whole answer: exactly what a proposal must
// never carry. A name and a description are accepted nowhere (neither
// stored nor shown: refused rather than validated and dropped). A
// target, a mode, the routing flag and a priority are the human's at
// accept; refusing them here makes design 3's guards 2 and 3
// structural (R-R3, R-R4): what the wire cannot say, no row can hold.
var ruleRefusedFields = []struct {
	name string
	get  func(*wireRule) json.RawMessage
	why  string
}{
	{"name", func(w *wireRule) json.RawMessage { return w.Name }, ruleWhyUnkept},
	{"description", func(w *wireRule) json.RawMessage { return w.Description }, ruleWhyUnkept},
	{"targetDefectId", func(w *wireRule) json.RawMessage { return w.TargetDefectID }, ruleWhyHuman},
	{"target", func(w *wireRule) json.RawMessage { return w.Target }, ruleWhyHuman},
	{"defectId", func(w *wireRule) json.RawMessage { return w.DefectID }, ruleWhyHuman},
	{"mode", func(w *wireRule) json.RawMessage { return w.Mode }, ruleWhyHuman},
	{"autoMerge", func(w *wireRule) json.RawMessage { return w.AutoMerge }, ruleWhyHuman},
	{"priority", func(w *wireRule) json.RawMessage { return w.Priority }, ruleWhyHuman},
}

// validateRules validates one detector.rules answer (R-R2's law,
// CLASSIFIED like the detect wire: structural garbage refuses the WHOLE
// answer, content garbage drops the ENTRY). Structural: the result over
// DetectorMaxResponseBytes or not an object, `rules` absent, null or
// not a list (an entry that does not decode included), more than
// RulesMaxPerAnswer entries, a malformed key (the detector id shape) or
// one proposed twice, a REFUSED FIELD by presence (a name or a
// description among them: the host keeps neither), and an answer whose
// every entry was dropped (the plugin is broken, not declining — an
// EMPTY list is a valid answer and is never that). Any structural
// failure is a *ProtocolError naming the field (the detail bounded by
// capDetail; every plugin value it repeats through echo; a refused
// field's VALUE is named, never echoed). Content: an over-long or
// non-compiling regex, an empty pair — the entry is dropped and named
// in drops (the rate-limited log line), the rest stands. The answer is
// the validated set in the plugin's order (non-nil: empty for
// {"rules": []}).
func validateRules(m Manifest, raw json.RawMessage, stderr string) (rules []RuleProposal, drops []string, err error) {
	perr := func(field, format string, a ...any) error {
		return &ProtocolError{PluginID: m.ID, Stderr: stderr,
			Detail: capDetail(fmt.Sprintf("%s refused (%s): %s", MethodDetectorRules, field, fmt.Sprintf(format, a...)))}
	}
	if len(raw) > DetectorMaxResponseBytes {
		return nil, nil, perr("result", "%d bytes, over the %d MiB cap", len(raw), DetectorMaxResponseBytes>>20)
	}
	var top map[string]json.RawMessage
	if uerr := json.Unmarshal(raw, &top); uerr != nil || top == nil {
		return nil, nil, perr("result", "not a JSON object: the answer is {\"rules\": [...]}")
	}
	listed, ok := top["rules"]
	if !ok {
		return nil, nil, perr("rules", "absent: the answer is {\"rules\": [...]} (an empty list when the plugin proposes nothing)")
	}
	if string(listed) == "null" {
		return nil, nil, perr("rules", "null: the answer is {\"rules\": [...]} (an empty list when the plugin proposes nothing)")
	}
	var wire []wireRule
	if uerr := json.Unmarshal(listed, &wire); uerr != nil {
		return nil, nil, perr("rules", "not a rules list (%v)", uerr)
	}
	if len(wire) > RulesMaxPerAnswer {
		return nil, nil, perr("rules", "%d entries, over the %d-entry cap", len(wire), RulesMaxPerAnswer)
	}
	seen := map[string]bool{}
	rules = make([]RuleProposal, 0, len(wire))
	for i := range wire {
		w := &wire[i]
		where := fmt.Sprintf("rules[%d]", i)
		for _, f := range ruleRefusedFields {
			if v := f.get(w); len(v) > 0 && string(v) != "null" {
				return nil, nil, perr(where+"."+f.name, "a rule cannot carry %s: %s; the field's presence refuses the answer", f.name, f.why)
			}
		}
		if !detectorIDShapeRe.MatchString(w.Key) {
			return nil, nil, perr(where+".key", "%s must be 1 to 64 characters of [a-z0-9-] starting with a letter or a digit (the detector id shape)", echo(w.Key))
		}
		if seen[w.Key] {
			return nil, nil, perr(where+".key", "rule %s is proposed twice in one answer", echo(w.Key))
		}
		seen[w.Key] = true
		// Content garbage from here: the ENTRY is dropped and named, the
		// rest of the answer stands.
		if d := rulePairDefect(w.MessageRe, w.TraceRe); d != "" {
			drops = append(drops, where+"."+d)
			continue
		}
		rules = append(rules, RuleProposal{Key: w.Key, MessageRe: w.MessageRe, TraceRe: w.TraceRe})
	}
	if len(wire) > 0 && len(drops) == len(wire) {
		return nil, nil, perr("rules", "every one of the %d entries was dropped as content garbage (a non-compiling or over-long regex, an empty pair): the plugin is broken, not declining", len(wire))
	}
	return rules, drops, nil
}

// rulePairDefect judges a proposal's regex pair under the human path's
// law (triage's validatePatternPair: never both empty, each compiling
// under the host's engine) with R-R2's byte cap in front: the first
// defect, as "<field>: <why>" ("" when the pair is lawful).
func rulePairDefect(messageRe, traceRe string) string {
	if messageRe == "" && traceRe == "" {
		return "pair: empty (a rule needs at least one of messageRe or traceRe)"
	}
	for _, f := range []struct{ name, re string }{{"messageRe", messageRe}, {"traceRe", traceRe}} {
		if f.re == "" {
			continue
		}
		if len(f.re) > RulesRegexCap {
			return fmt.Sprintf("%s: %d bytes, over the %d-byte cap", f.name, len(f.re), RulesRegexCap)
		}
		if _, err := regexp.Compile(f.re); err != nil {
			return fmt.Sprintf("%s: %s does not compile (%v)", f.name, echo(f.re), err)
		}
	}
	return ""
}

// detectorZeroWidth reports the zero-width characters of design 2.2's
// list: U+200B to U+200D, U+2060 to U+2064 and U+FEFF.
func detectorZeroWidth(r rune) bool {
	return (r >= 0x200B && r <= 0x200D) || (r >= 0x2060 && r <= 0x2064) || r == 0xFEFF
}

// detectorBidiControl reports the bidirectional overrides, isolates and
// marks of design 2.2's list: U+202A to U+202E, U+2066 to U+2069,
// U+200E, U+200F and U+061C.
func detectorBidiControl(r rune) bool {
	switch {
	case r >= 0x202A && r <= 0x202E, r >= 0x2066 && r <= 0x2069:
		return true
	case r == 0x200E, r == 0x200F, r == 0x061C:
		return true
	}
	return false
}

// --- the per-plugin log rate limit (G14) --------------------------------------------

// takeLogToken draws one token from the plugin's log bucket; a refused
// draw is counted as a dropped line.
func (p *pluginState) takeLogToken(now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.logLim.allow(now) {
		return true
	}
	p.logDropped++
	return false
}

// summarizeDroppedLogs writes "plugin log lines dropped: N" at most once
// per second per plugin (the first drop is announced at once).
func (p *pluginState) summarizeDroppedLogs(now time.Time) {
	p.mu.Lock()
	if !p.logSummaryAt.IsZero() && now.Sub(p.logSummaryAt) < time.Second {
		p.mu.Unlock()
		return
	}
	p.logSummaryAt = now
	n := p.logDropped
	p.mu.Unlock()
	p.host.log.Warn("plugin: log lines dropped: "+itoa64(n), "plugin", p.manifest.ID)
}

// logLimiter is the per-plugin token bucket for log notifications
// (design 5.3, G14): a burst of 40 lines, then 20 per second. The zero
// value is a full bucket.
type logLimiter struct {
	tokens float64
	last   time.Time // zero = never drawn from
}

const (
	logBurst     = 40
	logPerSecond = 20
)

func newLogLimiter() *logLimiter { return &logLimiter{} }

// allow answers whether one line may be logged at now, refilling from
// the time elapsed since the last draw (never past the burst).
func (l *logLimiter) allow(now time.Time) bool {
	if l.last.IsZero() {
		l.tokens = logBurst
	} else {
		l.tokens = math.Min(logBurst, l.tokens+now.Sub(l.last).Seconds()*logPerSecond)
	}
	l.last = now
	if l.tokens < 1 {
		return false
	}
	l.tokens--
	return true
}

// logGarbage writes one rate-limited line per plugin per second for
// content garbage the host dropped (design 5.3: "logs rate-limited") —
// a plugin answering garbage on every batch must not flood the log. The
// next line carries how many it folded in.
func (p *pluginState) logGarbage(detail string) {
	now := time.Now()
	p.mu.Lock()
	if !p.garbageAt.IsZero() && now.Sub(p.garbageAt) < time.Second {
		p.garbageHeld++
		p.mu.Unlock()
		return
	}
	held := p.garbageHeld
	p.garbageHeld = 0
	p.garbageAt = now
	p.mu.Unlock()
	p.host.log.Warn("plugin: "+detail, "plugin", p.manifest.ID, "held", held)
}
