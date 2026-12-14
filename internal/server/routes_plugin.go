// Plugin plane (openspec: add-plugin-system, slice 2b): the server wiring
// the slice-2a primitives were built for — the registration/token API, the
// host + transform-dispatcher lifecycle on server start/stop, the periodic
// health heartbeat, and the config-reload rebuild. Mounted from
// Server.initPlugins (one call in NewWithOptions); everything the plane
// owns lives in this file.
//
// Surface (all admin-global; plugins is an ADMIN resource in the auth
// suite's role table — read:* never unlocks it, registration mints
// credentials):
//
//	POST   /api/v1/plugins                register / rotate (token shown ONCE)
//	GET    /api/v1/plugins                merged status: host + registrations
//	POST   /api/v1/plugins/verify         resolve a token (admin utility)
//	GET    /api/v1/plugins/{id}           one plugin's status
//	GET    /api/v1/plugins/{id}/health    live health.check probe
//	POST   /api/v1/plugins/{id}/disable   stop the process (fail policy still owns in-flight work)
//	POST   /api/v1/plugins/{id}/enable    re-arm a disabled plugin
//	POST   /api/v1/plugins/{id}/token     rotate the token (scopes kept when omitted)
//	DELETE /api/v1/plugins/{id}/token     revoke the token
//	DELETE /api/v1/plugins/{id}           unregister: revoke + disable
//
// Zero overhead when off: no plugins.yaml (or enabled: false) mounts the
// plane but constructs NOTHING — no host, no dispatcher, no pepper lookup;
// every route answers 503 with the reason (the keysAvailable pattern).
package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/jsdetector"
	"github.com/burgdev/testorama/internal/live"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/plugin"
	"github.com/burgdev/testorama/internal/triage"
)

// Pepper / heartbeat configuration (the config conventions: env wins,
// settings DB second, generated-once as the bootstrap fallback).
const (
	// pluginPepperEnvVar locks the token pepper like TESTORAMA_ADMIN_TOKEN
	// locks the admin token (env always wins, spec 09 precedence).
	pluginPepperEnvVar = "TESTORAMA_PLUGIN_PEPPER"
	// pluginPepperSettingName holds the generated pepper (secret-shaped
	// name: the settings surface forces write-only storage and never
	// renders it).
	pluginPepperSettingName = "plugins.token_pepper"
	// pluginHeartbeatEnvVar / pluginHeartbeatSettingName configure the
	// periodic health.check fan-out (D-S2a.4: OFF unless set — the key
	// lands with this slice). Values are Go durations ("30s") or plain
	// seconds ("30").
	pluginHeartbeatEnvVar      = "TESTORAMA_PLUGIN_HEARTBEAT"
	pluginHeartbeatSettingName = "plugins.heartbeat_interval"
)

// pluginPlane is the server-owned plugin subsystem state. The zero plane
// (subsystem off) still answers HTTP — with 503 + reason.
type pluginPlane struct {
	mu        sync.Mutex // guards runtime/offReason/lastGen swap
	runtime   *pluginRuntime
	tokens    *plugin.TokenStore // plane-stable: rebuilds never re-pepper
	offReason string             // "" while a runtime is attached

	// lastGen is the newest generation startPluginRuntime published, kept
	// after it detached (p.runtime clears at the detach, BEFORE the
	// generation's teardown runs; this never clears). The idle watcher waits
	// for its done before it stops the drainers (fix-env-planes-close, code
	// review round 2: otherwise it finds the plane "idle" in the window
	// between the detach and the end of stopRuntime, stops the drainers under
	// the running teardown, and the teardown rows emitted afterwards —
	// plugin.stopped — stay buffered for good). Guarded by mu.
	lastGen *pluginRuntime

	// runCtx is the plane's lifecycle context: derived through lifecycleCtx
	// from Options.JobsCtx (or Background) AND the server's own lifecycle
	// (Close cancels baseCtx; the AfterFunc bridges it), so EITHER ends the
	// plane. release drops that derivation (the AfterFunc registration and
	// the context; idempotent) once the plane settled (planeDone): a
	// settled plane holds nothing.
	// everRan records whether a generation ever attached — together they
	// let the audit drainer settle on teardown.
	runCtx  context.Context
	release func()
	everRan bool

	// auditCh carries lifecycle audit rows to the drainer goroutine (see
	// pluginAuditSink for why the emitting path must never write). Drops
	// are counted in auditDropped (surfaced in the plugin list view).
	auditCh      chan auth.AuditEntry
	auditDropped int64

	// auditStop is closed when the plane's final teardown has begun —
	// the last generation fully reaped, or the lifecycle context died on
	// a plane that never ran one. The drainer then performs a BOUNDED
	// drain of whatever is still buffered (each write on its own
	// deadline) and exits, closing auditDone. The channel itself is
	// NEVER closed: a late emitter at process death can at worst leave a
	// row unwritten, never panic on a send to a closed channel.
	auditStop     chan struct{}
	auditDone     chan struct{}
	auditStopOnce sync.Once

	// genCh carries the detector describes the host reports (its
	// Options.OnDetectorDescribe hook: once per process spawn, on the
	// plugin's supervise goroutine, which must not block) to the
	// generation drainer, the one writer of the persisted last-described
	// generation and of the audit row and the events a change fires
	// (design section 9; recordPluginGeneration). genDone closes when
	// that drainer drained and exited (on the same auditStop signal), so
	// a describe racing the teardown is still booked before anything
	// closes the database. planeDone closes when the three drainers are gone
	// (the audit drainer, the generation drainer, the rules drainer).
	genCh     chan plugin.DetectorDescribeEvent
	genDone   chan struct{}
	planeDone chan struct{}

	// rulesCh carries the rule sets the host reports (its
	// Options.OnDetectorRules hook: once per process spawn that reached
	// running with a validated detector.rules answer, an empty list
	// included, on the plugin's supervise goroutine, which must not block)
	// to the rules drainer, the one writer of the proposals
	// (add-plugin-supplied-rules, R-R8: one idempotent booking per real
	// project). rulesDone closes when that drainer drained and exited (on
	// the same auditStop signal), so a rules event racing the teardown is
	// still booked before anything closes the database. rulesBook IS the
	// booking (bookDetectorRules; a test substitutes a failing or a slowed
	// one). The retry ladder's tuning is the generation drainer's (genFirst,
	// genMax, genSlice): one ladder for both drainers.
	rulesCh   chan plugin.DetectorRulesEvent
	rulesDone chan struct{}
	rulesBook func(ctx context.Context, ev plugin.DetectorRulesEvent) error

	// genFirst / genMax bound the generation booking's retry backoff
	// (pluginGenRetryFirst / pluginGenRetryMax; a test shortens them),
	// genSlice is the backoff's stop-signal slice (pluginGenStopSlice),
	// book IS the booking (bookDetectorDescribe; a test substitutes a
	// failing one). log is the drainer's logger.
	genFirst, genMax time.Duration
	genSlice         time.Duration
	book             func(ctx context.Context, ev plugin.DetectorDescribeEvent) error
	log              *slog.Logger

	// rebuildMu serializes config-reload rebuilds (stop → start) so two
	// reloads can never interleave two host generations.
	rebuildMu sync.Mutex
}

// pluginRuntime is one generation of host + dispatcher + heartbeat.
type pluginRuntime struct {
	host     *plugin.Host
	disp     *plugin.TransformDispatcher
	settings *config.PluginsSettings // the settings this generation built from
	dir      string                  // configured plugin root (registration dir validation)
	// dirFP fingerprints the plugin root's discovered CONTENTS at this
	// generation's load (pluginDirFingerprint): a plain reload rebuilds
	// when the directory changed under the same settings (design 2.2's
	// reload ruling).
	dirFP  string
	cancel context.CancelFunc // cancels heartbeat + the watcher
	done   chan struct{}      // closed when the watcher finished teardown
}

// initPlugins constructs the plane: settings → pepper → host → dispatcher
// → heartbeat → lifecycle watcher. Called once from NewWithOptions.
func (s *Server) initPlugins() {
	// THE DERIVED LIFECYCLE (fix-env-planes-close R-E2): the one helper,
	// lifecycleCtx — the same parent as before (Options.JobsCtx; nil =
	// Background) AND the server's own lifecycle: Close cancels s.baseCtx,
	// and the AfterFunc cancels runCtx a moment later in its own goroutine.
	// The caller's JobsCtx cancel keeps ending the plane exactly as it did;
	// Close now ends it too. The derivation is released (the AfterFunc's
	// registration and the context) once the plane settled (the planeDone
	// closer below), the internal/script/pool.go slotRun idiom.
	runCtx, release := s.lifecycleCtx(s.opt.JobsCtx)
	p := &pluginPlane{
		auditCh:   make(chan auth.AuditEntry, 256),
		auditStop: make(chan struct{}),
		auditDone: make(chan struct{}),
		genCh:     make(chan plugin.DetectorDescribeEvent, 256),
		genDone:   make(chan struct{}),
		rulesCh:   make(chan plugin.DetectorRulesEvent, 256),
		rulesDone: make(chan struct{}),
		planeDone: make(chan struct{}),
		genFirst:  pluginGenRetryFirst,
		genMax:    pluginGenRetryMax,
		genSlice:  pluginGenStopSlice,
		book:      s.bookDetectorDescribe,
		rulesBook: s.bookDetectorRules,
		log:       s.log,
		runCtx:    runCtx,
		release:   release,
	}
	s.plugins = p
	// Lifecycle-audit drainer: rows are handed off through the buffered
	// channel and written from THIS goroutine — never from the emitting
	// path (pluginAuditSink explains the SQLite constraint). On final
	// teardown it drains what is still buffered and exits, so teardown
	// rows never race the test DB close (WaitPluginTeardown awaits it).
	go func() {
		defer close(p.auditDone)
		for {
			select {
			case e := <-p.auditCh:
				s.audit.Record(context.Background(), e)
			case <-p.auditStop:
				// Bounded drain: everything still buffered is written, each
				// on its own deadline (a stuck writer cannot hang teardown
				// forever), then the drainer exits.
				for {
					select {
					case e := <-p.auditCh:
						wctx, wcancel := context.WithTimeout(context.Background(), 5*time.Second)
						s.audit.Record(wctx, e)
						wcancel()
					default:
						return
					}
				}
			}
		}
	}()
	// THE GENERATION DRAINER (add-detector-plugin-protocol, design section
	// 9): every describe the host reports is compared against the persisted
	// last-described generation; a change books the settings row, the audit
	// row and the events in ONE write transaction, off the supervise
	// goroutine. A failed booking is RETRIED with backoff until it lands
	// (the booking is idempotent, and a describe after an upgrade and a
	// restart comes once: giving up would lose the change). It settles on
	// the same signal as the audit drainer, books what is still buffered
	// with one bounded attempt each (drainBuffered), and only then exits
	// (genDone).
	go p.runGenerationDrainer()
	// THE RULES DRAINER (add-plugin-supplied-rules, R-R8): every validated
	// detector.rules answer the host reports is booked — one idempotent
	// transaction per real project — off the supervise goroutine, through
	// the generation drainer's own ladder (retries until it lands, one
	// bounded attempt at the teardown). It settles on the same signal and
	// exits (rulesDone) after its drain; planeDone waits for it too, so a
	// booking in flight at Close lands before the database closes, or not
	// at all (each project's transaction is whole), and the plane settles.
	go p.runRulesDrainer()
	go func() {
		<-p.auditDone
		<-p.genDone
		<-p.rulesDone
		close(p.planeDone)
		// The plane settled: release the derived lifecycle (the AfterFunc's
		// registration and the context's resources), whichever side ended
		// it — the caller's JobsCtx or Close. Idempotent.
		p.release()
	}()
	// A plane that is OFF when the lifecycle context dies still settles.
	// With a runtime attached, its own watcher tears it down and stops the
	// drainers (the watcher goroutine below startPluginRuntime). With
	// NONE attached, nobody else will: that is a plane that never booted
	// (no emitter ever existed), and equally a plane that a reload turned
	// off or left off after a failed rebuild once one or more generations
	// ran: their watchers exited at the rebuild swap, while the lifecycle
	// context was still alive, so the drainers they did not stop would
	// otherwise keep WaitPluginTeardown open forever. A reload racing the
	// shutdown cannot attach a late generation: rebuildPlugins re-checks
	// the lifecycle under rebuildMu AFTER the previous generation's reap
	// and BEFORE anything is written or spawned (the reload guard), so a
	// rebuild that passed its own check and blocked in the reap resumes
	// into nothing. The watcher takes rebuildMu BEFORE it reads p.runtime
	// so its idle decision is ordered with a rebuild in flight: either the
	// rebuild attached a generation (its own watcher tears it down) or it
	// did not (this watcher stops the drainers — after the last generation's
	// done when one detached and is still tearing down: THE DETACH RACE, the
	// comment at the wait). No deadlock: a rebuild's reap (<-rt.done) never
	// needs rebuildMu, the runtime watcher takes only p.mu (released before
	// stopRuntime), and the wait on a generation's done holds neither lock.
	// This path runs for every closed server, production included: Close
	// ends the lifecycle for all of them.
	go func() {
		<-p.runCtx.Done()
		p.rebuildMu.Lock()
		p.mu.Lock()
		idle, last := p.runtime == nil, p.lastGen
		p.mu.Unlock()
		p.rebuildMu.Unlock()
		if idle {
			// THE DETACH RACE (code review round 2, item 1): "idle" can mean
			// the last generation DETACHED and is still tearing down —
			// detachRuntime clears p.runtime before stopRuntime runs the
			// dispatcher drain, host.Stop and the plugin.stopped rows it emits
			// — and that generation's own watcher stops the drainers only after
			// all of that. Stopping them here would close planeDone under the
			// running teardown: Close would return, and the rows emitted
			// afterwards would never be written. So wait for that generation's
			// done, which closes after its watcher's own stopAuditDrainer. The
			// wait holds neither lock (both released above), and the watcher it
			// waits for takes only p.mu, inside detachRuntime, before its
			// teardown: it always proceeds, and a generation an earlier reload
			// reaped has its done closed already. No generation ever attached
			// (last == nil): nothing to wait for, the drainers stop at once.
			if last != nil {
				<-last.done
			}
			p.stopAuditDrainer()
		}
	}()
	if s.cfgMgr != nil {
		// Rebuild-on-change (reload integration): the hook compares the
		// effective plugins.yaml and swaps generations when it changed.
		s.cfgMgr.OnReload(s.onPluginsReload)
	}
	ps := s.pluginsSettings()
	if ps == nil || !ps.Enabled {
		p.offReason = "plugins are not enabled (no plugins.yaml in the config dir, or enabled: false)"
		return
	}
	pepper, source, err := s.resolvePluginPepper(context.Background())
	if err != nil {
		// Fail-safe, loud, visible: never mint tokens under a pepper that
		// cannot persist — they would all die on the next restart (the
		// exact footgun the 2a review flagged for per-boot randoms).
		s.log.Error("plugins: token pepper unavailable; plugin subsystem stays off", "err", err.Error())
		p.offReason = "token pepper unavailable: " + err.Error()
		s.pluginsOffAlarm(p.offReason)
		return
	}
	p.tokens = plugin.NewTokenStore(s.db, pepper)
	if source == pluginPepperSrcGenerated {
		// Not the VALUE — the value never reaches a log (it is a hashing
		// key, not a credential anyone presents anywhere; printing it would
		// only mint secret material into logs). One line, once, ever.
		s.log.Info("plugins: token pepper generated and stored as settings row " +
			pluginPepperSettingName + " (secret; tokens survive restarts; the value is never printed)")
	}
	if err := s.startPluginRuntime(ps, nil); err != nil {
		s.log.Error("plugins: host load failed; plugin subsystem stays off", "err", err.Error())
		p.offReason = "host load failed: " + err.Error()
		s.pluginsOffAlarm(p.offReason)
	}
}

// pluginsOffAlarm surfaces a subsystem-off transition on the event
// stream (the rejected-reload pattern: the audit log alone is invisible
// at 3am). Best-effort by EmitAlarm's contract; the off reason is always
// also in offReason, where the 503s carry it.
func (s *Server) pluginsOffAlarm(reason string) {
	actx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	live.EmitAlarm(actx, s.db, s.log, "plugins.off", map[string]any{
		"reason": reason, "kept": "subsystem off"})
}

// stopAuditDrainer begins the audit drainer's final drain (idempotent).
func (p *pluginPlane) stopAuditDrainer() {
	p.auditStopOnce.Do(func() { close(p.auditStop) })
}

// WaitPluginTeardown returns a channel closed once the plugin plane has
// fully settled after the server lifecycle ended — the caller's
// Options.JobsCtx cancelled, or Server.Close (the plane's context is
// derived from both): the last generation torn down (dispatcher drained,
// host stopped, processes reaped), every buffered lifecycle audit row
// written and every reported detector describe booked. Tests use it to
// close the DB without racing the drainers; Close itself waits on it,
// bounded (pluginCloseWait). A nil plane (servers built outside
// NewWithOptions) reports an already-settled channel.
func (s *Server) WaitPluginTeardown() <-chan struct{} {
	if s.plugins == nil {
		done := make(chan struct{})
		close(done)
		return done
	}
	return s.plugins.planeDone
}

// startPluginRuntime builds one generation and attaches it to the ingest
// seam and to the triage service's plugin detectors. Host start is
// ASYNC: plugins settle in the background (a broken plugin would
// otherwise hold server boot hostage for its full breaker ladder), and a
// late plugin simply joins on the next batch (D-S2a.2). It REFUSES to
// run without a resolved token store: a generation whose admin surface
// would 503 while processes spawn and transforms attach is the
// half-on state — rebuildPlugins re-resolves the pepper before it
// gets here, so this guard is defense in depth, not the fix.
//
// prev is the PREVIOUS host generation on a config reload (nil at
// boot): its detector ownership table is handed over BEFORE this
// host's Load, so the reload's ownership diff writes
// detector.plugin.owner_changed (design 2.2; the server builds a new
// host per reload, and without the hand-over every load would be a
// first sight).
func (s *Server) startPluginRuntime(ps *config.PluginsSettings, prev *plugin.Host) error {
	p := s.plugins
	p.mu.Lock()
	tokens := p.tokens
	p.mu.Unlock()
	if tokens == nil {
		return errors.New("token store unresolved (pepper): refusing to start a half-on generation")
	}
	opts := config.OptionsFromSettings(ps)
	// THE DESCRIBE SEAM (add-detector-plugin-protocol, design section 9):
	// every validated describe, the first after a boot included, is
	// compared against the persisted last-described generation.
	opts.OnDetectorDescribe = p.describeObserved
	// THE RULES SEAM (add-plugin-supplied-rules, R-R8): every validated
	// detector.rules answer, an empty list included, is booked per project
	// by the rules drainer.
	opts.OnDetectorRules = p.rulesObserved
	host := plugin.NewHost(opts, s.log, s.pluginAuditSink())
	host.InheritDetectorOwners(prev)
	// The directory's contents as this generation discovers them: the
	// fingerprint a later plain reload compares against (rebuildPlugins).
	dirFP, err := pluginDirFingerprint(ps.Dir)
	if err != nil {
		return fmt.Errorf("plugin dir %s: %w", ps.Dir, err)
	}
	if err := host.Load(context.Background()); err != nil {
		return err // broken manifest: load-fatal (D-S1.8)
	}
	// THE PRODUCTION SEAM (design section 3): one bridge hook per
	// detector of every loaded plugin, whatever its state, so a type of
	// a down or starting plugin is OWNED and never reads unregistered.
	// THE SERVER'S CALL, at every host load.
	s.attachPluginDetectors(host)
	disp := plugin.NewTransformDispatcher(host, plugin.TransformDispatcherOptions{}, s.log)
	s.svc.AttachPluginTransforms(disp) // activation on; zero overhead was while nothing is running
	rt := &pluginRuntime{host: host, disp: disp, settings: ps, dir: ps.Dir, dirFP: dirFP}

	// Lifecycle: the plane rides the server's background-loops context
	// (runCtx: Options.JobsCtx — the same test-lifecycle role TriageCtx
	// plays — derived with the server's own lifecycle, so Close ends it
	// for every server). Teardown runs when either ends: plugin
	// subprocesses exit on stdin EOF when the host dies, and the
	// process-group kill covers deaf ones.
	hbCtx, hbCancel := context.WithCancel(p.runCtx)
	watchCtx, watchCancel := context.WithCancel(p.runCtx)
	rt.cancel = watchCancel
	rt.done = make(chan struct{})
	if iv := s.pluginHeartbeatInterval(); iv > 0 {
		host.StartHeartbeats(hbCtx, iv)
	} else {
		hbCancel()
	}
	p.mu.Lock()
	p.runtime = rt
	p.lastGen = rt // kept past the detach: the idle watcher waits for its done (pluginPlane.lastGen)
	p.everRan = true
	p.offReason = ""
	p.mu.Unlock()
	// THE PUBLISH PRECEDES THE SPAWN (the final seam review's finding
	// 4). Only host.Start starts the supervise goroutines whose
	// describes the generation booking reads the live host's owner table
	// under (ownedPluginTypes), so with the spawn begun after the
	// runtime is published, a describe is never booked while its own host
	// is still unpublished — the booking would otherwise fall back to the
	// describe's own types in a window that is real, however short.
	go func() {
		// Per-plugin terminal refusals surface in the statuses (disabled),
		// not in server boot; the settle wait is bounded by the host's own
		// derived budget (worst breaker path), not a hard-coded window.
		if err := host.Start(context.Background()); err != nil {
			s.log.Error("plugins: host start reported plugin failures (kept disabled individually; see /api/v1/plugins)",
				"err", err.Error())
		}
	}()
	go func() {
		defer close(rt.done)
		defer hbCancel()
		<-watchCtx.Done()
		// The generation's own context is dead by now (the lifecycle
		// ended, or a rebuild swapped this generation out): the teardown
		// takes it and drops its cancellation inside stopRuntime, so the
		// drain and the host's graceful stop still run to their budget.
		s.detachRuntime(watchCtx, rt)
		if p.runCtx.Err() != nil {
			// The server lifecycle (not a rebuild swap) ended this
			// generation: it was the final one, so settle the audit drainer
			// only AFTER the teardown rows stopRuntime just emitted — they
			// are still in the buffer and must be written before anything
			// closes the database under us.
			p.stopAuditDrainer()
		}
	}()
	return nil
}

// detachRuntime removes ONE generation from the plane (idempotent — a
// generation already swapped out by a rebuild is left alone) and tears
// its components down. The 503 the handlers then serve is correct: the
// lifecycle context cancelled, the host is stopped, nothing may ride it.
// The runtime clears BEFORE the teardown runs, and that order is safe:
// the idle watcher waits for the generation's done (p.lastGen) before it
// stops the drainers, so they outlive stopRuntime and the teardown rows
// it emits are written (pluginPlane.lastGen, the detach race).
func (s *Server) detachRuntime(ctx context.Context, rt *pluginRuntime) {
	p := s.plugins
	p.mu.Lock()
	if p.runtime == rt {
		p.runtime = nil
		if p.runCtx.Err() != nil {
			p.offReason = "plugins stopped (server lifecycle context cancelled)"
		} else {
			// Rebuild swap: the previous generation is being reaped to make
			// room for the next — a request landing in this window gets a
			// truthful transient reason, not a shutdown claim.
			p.offReason = "plugins are restarting after a config reload"
		}
	}
	p.mu.Unlock()
	s.stopRuntime(ctx, rt)
}

// stopRuntime tears one generation down in the safe order: detach the
// ingest source first (no new batch resolves plugin hooks), drain the
// dispatcher (admitted jobs settle on their per-call budgets), then stop
// the host (graceful shutdown → grace → kill).
func (s *Server) stopRuntime(ctx context.Context, rt *pluginRuntime) {
	if rt == nil {
		return
	}
	s.svc.AttachPluginTransforms(nil)
	// The detector hooks are NOT unwired here: a rebuild's next generation
	// replaces them with its own host right after (AttachFingerprintHooks
	// swaps the plugin-hook entries), and in the window between the two a
	// bridge hook still owning the type reads it through the stopped host
	// as DOWN and transient (design 2.1's stopped row), never unregistered
	// (which would be an immediate fallback). The nil unwire belongs where
	// the plane ends up OFF with a host it must not keep (rebuildPlugins's
	// two off exits: plugins disabled, and a failed rebuild).
	// The teardown runs after the context that triggered it has died (the
	// lifecycle ended, or a rebuild swapped this generation out), so the
	// drain keeps that context's values and drops its cancellation: a dead
	// context would end the dispatcher drain and the host's graceful stop
	// at once, before either ran (fix-lint-context, R-LC-2). Bounded at
	// the same 30 s as before.
	ctx, cancel := cleanupContext(ctx, 30*time.Second)
	defer cancel()
	if err := rt.disp.Stop(ctx); err != nil {
		s.log.Warn("plugins: dispatcher drain timed out; deferred reaper finishing teardown", "err", err.Error())
	}
	rt.host.Stop(ctx)
}

// cleanupContext is the detach's cleanup form (fix-lint-context, R-LC-2,
// design 3.2's no-seam helper): a teardown that runs after, or while, the
// context that triggered it dies keeps that context's values, drops its
// cancellation and its deadline, and runs under its own budget. Shared by
// stopRuntime and the notify plane's old-generation drain.
func cleanupContext(parent context.Context, budget time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(parent), budget)
}

// rebuildPlugins swaps generations on a config reload that CHANGED the
// effective plugins.yaml (unchanged reloads are no-ops). Tokens and the
// pepper are reload-stable by design: the pepper is deployment identity
// (env > settings > generated-once) and changing it requires a restart.
func (s *Server) rebuildPlugins(next *config.PluginsSettings) {
	s.plugins.rebuildMu.Lock()
	defer s.plugins.rebuildMu.Unlock()
	p := s.plugins
	// THE RELOAD GUARD, entry check (fix-env-planes-close R-E2; defense in
	// depth — the load-bearing check is the one after the reap below,
	// which this never replaces): a reload that arrives after the server's
	// lifecycle ended starts nothing.
	if p.lifecycleEnded(s) {
		return
	}
	p.mu.Lock()
	rt := p.runtime
	p.mu.Unlock()
	// A reload is a no-op only when BOTH the effective plugins settings
	// and the discovered plugin directory's contents are unchanged
	// (design 2.2's reload ruling: a plugin directory that changed under
	// the same settings rebuilds the host, so an owner that left the
	// directory is seen on a plain reload).
	if rt != nil && reflect.DeepEqual(currentPluginSettings(rt), next) && !s.pluginDirChanged(rt, next) {
		return
	}
	var prevHost *plugin.Host
	if rt != nil {
		prevHost = rt.host
		rt.cancel()
		<-rt.done // previous generation fully reaped before the next spawns
	}
	// THE RELOAD GUARD (fix-env-planes-close R-E2), under rebuildMu, AFTER
	// the previous generation's reap and BEFORE ensurePluginTokens, the
	// off branch's writes and any spawn: a reload that passed the entry
	// check and then blocked in the reap (up to 30 s while the old
	// generation stopped) while Close ran must not resume into a new host,
	// transforms and processes started after Close returned, their
	// teardown rows going to a drainer that already exited. Both terms:
	// the AfterFunc cancels runCtx a moment after s.stop(), so runCtx
	// alone leaves a window. The idle watcher takes rebuildMu before it
	// decides, so it runs after this return and finds no runtime: it stops
	// the drainers. Nothing was written or spawned; the reaped generation
	// was detached by its own watcher.
	if p.lifecycleEnded(s) {
		p.mu.Lock()
		p.runtime = nil
		p.offReason = "plugins stopped (server lifecycle context cancelled)"
		p.mu.Unlock()
		// the nil host unwires the stopped generation's hooks (the off
		// exits' rule): its types read unregistered, not down.
		s.attachPluginDetectors(nil)
		s.log.Info("plugins: reload after the server's lifecycle ended; nothing started")
		return
	}
	if next == nil || !next.Enabled {
		p.mu.Lock()
		p.runtime = nil
		p.offReason = "plugins are not enabled (no plugins.yaml in the config dir, or enabled: false)"
		p.mu.Unlock()
		// off means unwired on the triage side too (the previous generation
		// was stopped by its watcher; a nil host unwires its hooks)
		s.attachPluginDetectors(nil) // the off exit 1 of 2
		s.log.Info("plugins: subsystem off after config reload")
		return
	}
	// Fresh generation over the fresh settings: new host (new plugin
	// states), new dispatcher (lanes pin hooks — D-S2a.1's stale-hook trap
	// is closed by rebuilding both, never reusing lanes across hosts).
	// The pepper is RETRIED here when boot left the plane token-less
	// (unpersistable pepper at boot, or a plane that booted disabled and
	// was enabled by this reload): succeed → fully on (the boot-time
	// plugins.off alarm is superseded by plugins.on); fail → fully off
	// with the alarm. A generation attaching while tokens are nil —
	// processes spawning, transforms live, every admin route 503ing — is
	// the half-on state, and must be impossible.
	if err := s.ensurePluginTokens(); err != nil {
		// No unwire is needed on this exit: a pepper that is still
		// unavailable means no generation ever attached (a running
		// generation implies a resolved token store, startPluginRuntime's
		// guard), so the triage side holds no host here.
		p.mu.Lock()
		p.runtime = nil
		p.offReason = "token pepper unavailable: " + err.Error()
		p.mu.Unlock()
		s.log.Error("plugins: pepper still unavailable after reload; subsystem stays off", "err", err.Error())
		s.pluginsOffAlarm(p.offReason)
		return
	}
	if err := s.startPluginRuntime(next, prevHost); err != nil {
		p.mu.Lock()
		p.runtime = nil
		p.offReason = "host load failed: " + err.Error()
		p.mu.Unlock()
		// The previous generation was stopped by its watcher and this
		// one never loaded: a nil host unwires the stopped one's hooks,
		// so its types read unregistered, not down.
		s.attachPluginDetectors(nil) // the off exit 2 of 2
		s.log.Error("plugins: rebuild failed after reload; subsystem off", "err", err.Error())
		return
	}
	s.log.Info("plugins: subsystem rebuilt after config reload")
}

// ensurePluginTokens guarantees the plane carries a token store before
// any generation attaches. A nil store means boot never resolved the
// pepper; the reload path re-resolves it (env → settings → generate and
// persist-once). On success the boot-time off state is superseded: the
// plugins.off alarm gets its plugins.on counterpart and the plane is
// fully on. Tokens, once set, are plane-stable — later reloads skip this.
func (s *Server) ensurePluginTokens() error {
	p := s.plugins
	p.mu.Lock()
	tokens := p.tokens
	p.mu.Unlock()
	if tokens != nil {
		return nil
	}
	pepper, source, err := s.resolvePluginPepper(context.Background())
	if err != nil {
		return err
	}
	p.mu.Lock()
	if p.tokens == nil {
		p.tokens = plugin.NewTokenStore(s.db, pepper)
	}
	p.mu.Unlock()
	actx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	live.EmitAlarm(actx, s.db, s.log, "plugins.on", map[string]any{
		"pepper_source": string(source), "kept": "subsystem on"})
	s.log.Info("plugins: token pepper resolved after reload; token plane up", "source", string(source))
	return nil
}

// pluginDirFingerprint fingerprints a plugin root's DISCOVERED CONTENTS
// with the host's own discovery rule (host.Load: one subdirectory per
// plugin, a subdirectory without a manifest is not a plugin): the
// sorted set of plugin directory names and each manifest's bytes. It is
// cheap (a directory listing and one small read per plugin) and says
// nothing about the processes; a changed fingerprint means the load
// would discover something different than the running host did.
func pluginDirFingerprint(root string) (string, error) {
	ents, err := os.ReadDir(root)
	if err != nil {
		return "", err
	}
	names := make([]string, 0, len(ents))
	for _, e := range ents {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		manifest, err := os.ReadFile(filepath.Join(root, n, plugin.ManifestFile)) //nolint:gosec // G304: the operator's configuration: root is plugins.yaml's dir (an absolute path validated at load), n a directory entry's own single-segment name, the manifest a constant name (fix-lint-gosec, R-LG-4)
		if err != nil {
			if os.IsNotExist(err) {
				continue // not a plugin directory (the host skips it too)
			}
			return "", err
		}
		fmt.Fprintf(h, "%s\x00%d\x00", n, len(manifest))
		_, _ = h.Write(manifest)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// pluginDirChanged answers whether the plugin directory the settings
// name differs in contents from the one the running host loaded. An
// unreadable directory counts as changed: the rebuild then runs the
// host's own loud load failure instead of serving a stale generation.
// Only called for a runtime that is running and settings that stay on.
func (s *Server) pluginDirChanged(rt *pluginRuntime, next *config.PluginsSettings) bool {
	if next == nil || !next.Enabled || rt == nil {
		return false
	}
	fp, err := pluginDirFingerprint(next.Dir)
	if err != nil {
		s.log.Warn("plugins: the plugin directory cannot be read on reload; rebuilding so the host reports it",
			"dir", next.Dir, "err", err.Error())
		return true
	}
	return fp != rt.dirFP
}

// PluginProducerRecords answers the per-org triage records held for one
// plugin's producers (<pluginId>/<detectorId>): each org's health
// outcome, consecutive-failure count and circuit. Read-only, for the
// oracles of design section 3's two reset moments (a host load or reload,
// an operator's enable); a server without the triage service answers nil.
func (s *Server) PluginProducerRecords(pluginID string) []triage.PluginProducerRecord {
	if s.tri == nil {
		return nil
	}
	return s.tri.PluginProducerRecords(pluginID)
}

// currentPluginSettings returns the settings a runtime was built from.
func currentPluginSettings(rt *pluginRuntime) *config.PluginsSettings {
	if rt == nil {
		return nil
	}
	return rt.settings
}

// pluginsSettings resolves the effective plugins.yaml through the config
// manager (nil = no manager/no dir/no file).
func (s *Server) pluginsSettings() *config.PluginsSettings {
	if s.cfgMgr == nil {
		return nil
	}
	snap := s.cfgMgr.Current()
	if snap == nil || snap.Dir == nil {
		return nil
	}
	return snap.Dir.Plugins
}

// lifecycleEnded reports whether the server's lifecycle ended under the
// plane's two terms: its derived context (the caller's JobsCtx or Close's
// bridge) or the server's base context (Close's own cancel, a moment
// before the bridge runs). Called under rebuildMu.
func (p *pluginPlane) lifecycleEnded(s *Server) bool {
	return p.runCtx.Err() != nil || s.baseCtx.Err() != nil
}

// onPluginsReload is the manager hook: rebuild only when the effective
// plugins settings changed (the manager already kept the last-good
// snapshot on a rejected reload — fresh.Err != nil — so only the accepted
// path rebuilds).
func (s *Server) onPluginsReload(old, fresh *config.Snapshot) {
	if fresh.Err != nil {
		return // rejected: last-good runtime keeps serving
	}
	var next *config.PluginsSettings
	if fresh.Dir != nil {
		next = fresh.Dir.Plugins
	}
	s.rebuildPlugins(next)
}

// pluginPepperSource names where the pepper came from (log/audit detail).
type pluginPepperSource string

const (
	pluginPepperSrcEnv       pluginPepperSource = "env"
	pluginPepperSrcSetting   pluginPepperSource = "settings"
	pluginPepperSrcGenerated pluginPepperSource = "generated"
)

// resolvePluginPepper follows the suite's config conventions: locked env
// wins (TESTORAMA_PLUGIN_PEPPER), then the settings row (secret-typed,
// write-only), else generate once and PERSIST — a per-boot random pepper
// would invalidate every plugin token on restart (the 2a-review footgun;
// this deliberately deviates from the older auth.KeyPepper ephemeral
// fallback, which warns precisely because keys die that way).
func (s *Server) resolvePluginPepper(ctx context.Context) ([]byte, pluginPepperSource, error) {
	if v := strings.TrimSpace(os.Getenv(pluginPepperEnvVar)); v != "" {
		return []byte(v), pluginPepperSrcEnv, nil
	}
	// Raw settings read (the Settings service never renders secret values;
	// hand SQL on core tables is the resolveUploadProject precedent).
	var val string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT value FROM settings WHERE name = ?`), pluginPepperSettingName).Scan(&val)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, "", fmt.Errorf("read %s: %w", pluginPepperSettingName, err)
	}
	if val != "" {
		return []byte(val), pluginPepperSrcSetting, nil
	}
	// Generate + persist-if-absent (raw hand SQL, the resolveUploadProject
	// precedent for touching core tables outside the settings service).
	// INSERT … ON CONFLICT DO NOTHING + re-read: two server processes
	// racing the FIRST boot must CONVERGE on one pepper — a blind upsert
	// would be last-write-wins and silently invalidate every token the
	// loser already minted (the same restart-invalidation footgun the
	// persist requirement exists to close). Failure remains fatal for the
	// subsystem: minting under an unpersistable pepper guarantees restart
	// invalidation.
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return nil, "", fmt.Errorf("pepper entropy: %w", err)
	}
	gen := base64.StdEncoding.EncodeToString(buf)
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO settings (name, value, secret, updated_at, updated_by)
		VALUES (?, ?, 1, ?, 'system')
		ON CONFLICT (name) DO NOTHING`),
		pluginPepperSettingName, gen, time.Now().UTC().UnixMilli()); err != nil {
		return nil, "", fmt.Errorf("persist %s: %w", pluginPepperSettingName, err)
	}
	// Re-read: the row that ACTUALLY won — ours, or a concurrent
	// process's that was there first.
	var stored string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT value FROM settings WHERE name = ?`), pluginPepperSettingName).Scan(&stored); err != nil {
		return nil, "", fmt.Errorf("read back %s: %w", pluginPepperSettingName, err)
	}
	if stored != gen {
		// Lost the first-boot race: the winner's pepper governs this
		// process too — tokens minted under it (by the other process)
		// keep verifying everywhere; our generated value never minted
		// anything and is discarded.
		return []byte(stored), pluginPepperSrcSetting, nil
	}
	// Audited as a secret through the same shape Settings.Set would have
	// written (we won the insert; the value never appears anywhere).
	s.audit.Record(ctx, auth.AuditEntry{
		Actor: "system", Action: "settings.set", Target: pluginPepperSettingName,
		After: "<secret>",
	})
	return []byte(gen), pluginPepperSrcGenerated, nil
}

// pluginHeartbeatInterval resolves the heartbeat cadence (D-S2a.4: OFF
// unless configured). Env wins over the settings row; values are Go
// durations or plain seconds; invalid values keep the heartbeat off with
// one loud line. The clamp to MinHeartbeatInterval mirrors the host's.
func (s *Server) pluginHeartbeatInterval() time.Duration {
	raw, source := strings.TrimSpace(os.Getenv(pluginHeartbeatEnvVar)), "env"
	if raw == "" {
		var val string
		err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
			`SELECT value FROM settings WHERE name = ?`), pluginHeartbeatSettingName).Scan(&val)
		if err != nil || strings.TrimSpace(val) == "" {
			return 0
		}
		raw, source = strings.TrimSpace(val), "settings"
	}
	d, err := parseHeartbeatInterval(raw)
	if err != nil || d <= 0 {
		s.log.Warn("plugins: heartbeat interval invalid; heartbeat stays off",
			"value", raw, "source", source, "err", fmt.Sprint(err))
		return 0
	}
	if d < plugin.MinHeartbeatInterval {
		d = plugin.MinHeartbeatInterval
	}
	return d
}

func parseHeartbeatInterval(raw string) (time.Duration, error) {
	if d, err := time.ParseDuration(raw); err == nil {
		return d, nil
	}
	if secs, err := strconv.Atoi(raw); err == nil {
		return time.Duration(secs) * time.Second, nil
	}
	return 0, fmt.Errorf("want a duration like 30s or plain seconds")
}

// pluginAuditSink bridges host lifecycle events into the server audit
// writer (D-S1.9's slice-2 wiring): one audit row per lifecycle
// transition, action strings already carry the plugin. namespace.
//
// ASYNC BY NECESSITY: transform hooks run INSIDE the ingest write
// transaction (ingest commitBatch begins the tx, then applies the chain),
// and lifecycle rows like plugin.timed_out fire from those very call
// paths — a synchronous DB write there deadlocks SQLite's single writer
// (the tx waits for the transform, the transform's audit waits for the
// writer). The sink therefore hands rows to a buffered channel drained by
// a dedicated goroutine; a lagging drainer drops (and counts) rows —
// lifecycle audit is observability, never correctness, and a stuck
// writer is already a loud incident.
func (s *Server) pluginAuditSink() plugin.AuditFunc {
	return func(ev plugin.AuditEvent) {
		entry := auth.AuditEntry{
			Actor:  "system",
			Action: ev.Action,
			Target: "plugin:" + ev.PluginID,
			Before: map[string]any{"state": ev.From},
			After:  map[string]any{"state": ev.To, "detail": ev.Detail},
		}
		select {
		case s.plugins.auditCh <- entry:
		default:
			// Buffer full (writer stuck): drop rather than block a plugin
			// worker — counted (auditDropped, surfaced as audit.dropped in
			// the plugin list view), and one warn per drop event window.
			// Recorded decision (review finding 4): the drop stays — a
			// stuck audit writer must never stall plugin execution; the
			// counter makes it visible.
			n := atomic.AddInt64(&s.plugins.auditDropped, 1)
			if n%100 == 1 {
				s.log.Warn("plugins: lifecycle audit rows dropped (audit writer lagging)", "dropped", n)
			}
		}
	}
}

// --- route handlers ---------------------------------------------------------------

func (s *Server) routesPlugin(m *http.ServeMux) {
	m.HandleFunc("POST /api/v1/plugins", s.handlePluginRegister)
	m.HandleFunc("GET /api/v1/plugins", s.handlePluginList)
	m.HandleFunc("POST /api/v1/plugins/verify", s.handlePluginTokenVerify)
	m.HandleFunc("GET /api/v1/plugins/{id}", s.handlePluginGet)
	m.HandleFunc("GET /api/v1/plugins/{id}/health", s.handlePluginHealth)
	m.HandleFunc("POST /api/v1/plugins/{id}/disable", s.handlePluginDisable)
	m.HandleFunc("POST /api/v1/plugins/{id}/enable", s.handlePluginEnable)
	m.HandleFunc("POST /api/v1/plugins/{id}/token", s.handlePluginTokenRotate)
	m.HandleFunc("DELETE /api/v1/plugins/{id}/token", s.handlePluginTokenRevoke)
	m.HandleFunc("DELETE /api/v1/plugins/{id}", s.handlePluginUnregister)
}

// pluginsActive guards the surface (the keysAvailable pattern): the plane
// exists but its runtime may be off (disabled config, pepper failure,
// failed load) — every route then answers 503 + reason.
func (s *Server) pluginsActive(w http.ResponseWriter) (*pluginRuntime, *plugin.TokenStore, bool) {
	p := s.plugins
	if p == nil { // hand-built servers that bypass NewWithOptions
		s.writeJSON(w, http.StatusServiceUnavailable, &ingest.APIError{
			Status: 503, Code: "plugins-unavailable",
			Message:  "the plugin subsystem is not wired on this server",
			Guidance: "plugins require a server built through NewWithOptions",
		})
		return nil, nil, false
	}
	p.mu.Lock()
	rt, off, tokens := p.runtime, p.offReason, p.tokens
	p.mu.Unlock()
	if rt == nil || tokens == nil {
		// A 503 must always carry a reason: rt != nil with tokens == nil
		// (or an empty offReason) is the half-on state the start guard
		// makes impossible — if it is ever observed anyway, say THAT
		// instead of an empty string.
		if off == "" {
			off = "no reason recorded — the plane never completed setup (an empty off-state is a bug; see the server log)"
		}
		s.writeJSON(w, http.StatusServiceUnavailable, &ingest.APIError{
			Status: 503, Code: "plugins-unavailable",
			Message:  "the plugin subsystem is off: " + off,
			Guidance: "set enabled: true in plugins.yaml (config dir) and restart; check the server log for boot errors",
		})
		return nil, nil, false
	}
	return rt, tokens, true
}

type pluginRegisterBody struct {
	ID     string   `json:"id"`
	Scopes []string `json:"scopes"`
	Dir    string   `json:"dir"` // optional manifest dir (validated: under the plugin root)
}

// handlePluginRegister mints (or rotates) a registration token: the raw
// token is shown EXACTLY ONCE, here. Re-registering rotates — the old
// token stops verifying immediately (D-S2a.3).
func (s *Server) handlePluginRegister(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW, before any wiring check or body parse
	// (fix-round MUST-1): registering MINTS plugin credentials — the
	// keys-lane class, never reachable by an org-stamped delegation.
	if !s.instancePlaneGate(w, r, "plugin credentials") {
		return
	}
	rt, tokens, ok := s.pluginsActive(w)
	if !ok {
		return
	}
	var body pluginRegisterBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	body.ID = strings.TrimSpace(body.ID)
	if body.ID == "" {
		// The id IS the registration — the token binds it. Requiring it up
		// front keeps a dir-only body from validating a manifest and only
		// then dying at the mint gate (validated-then-rejected).
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-registration",
			Message: "id is required (the manifest id this token binds; with dir set it must match the manifest)"})
		return
	}
	if body.Dir != "" {
		if err := s.validatePluginDir(rt, body.ID, body.Dir); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-plugin-dir", Message: err.Error()})
			return
		}
	}
	tok, rec, rotated, err := tokens.Mint(r.Context(), body.ID, body.Scopes, p.Actor())
	if err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-registration", Message: err.Error()})
		return
	}
	action := "plugin.register"
	if rotated {
		action = "plugin.rotate"
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: action, Target: "plugin:" + rec.ID,
		After: map[string]any{"scopes": rec.Scopes, "rotated": rotated,
			"dir_validated": body.Dir != ""}, SourceIP: s.clientIP(r),
	})
	// The token exists exactly once: here, never again.
	s.writeJSON(w, http.StatusCreated, map[string]any{"data": map[string]any{
		"id": rec.ID, "scopes": rec.Scopes, "rotated": rotated,
		"issued_at": rec.IssuedAt.UTC().Format(time.RFC3339), "token": tok,
	}})
}

// validatePluginDir constrains API registrations to the operator-owned
// plugin directory (D-S1.6's supply-chain posture): absolute, INSIDE the
// configured root, manifest loads + version-negotiates, entrypoint passes
// the symlink/digest gate. The API must never aim the host at arbitrary
// executables. Starting the process still belongs to boot/reload — a
// registered dir that is not yet loaded reports "unloaded" until then.
func (s *Server) validatePluginDir(rt *pluginRuntime, id, dir string) error {
	if !filepath.IsAbs(dir) {
		return fmt.Errorf("dir must be an absolute path (got %q)", dir)
	}
	root := rt.dir
	if root == "" {
		return fmt.Errorf("no plugin root configured (plugins.yaml dir)")
	}
	rel, err := filepath.Rel(root, dir)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("dir %q must live under the configured plugin root %s", dir, root)
	}
	// Resolve symlinks on BOTH root and candidate dir so a symlinked plugin
	// root (e.g. macOS /var -> /private/var) admits real subdirs while a
	// symlink directory inside root pointing outside root is refused
	// (fix-codeql-first-sweep R3).
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("plugin root %s: %w", root, err)
	}
	realRoot = filepath.Clean(realRoot)
	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return fmt.Errorf("dir %q: %w", dir, err)
	}
	realRel, err := filepath.Rel(realRoot, realDir)
	if err != nil || realRel == "." || realRel == ".." || strings.HasPrefix(realRel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("dir %q must live under the configured plugin root %s", dir, root)
	}
	safeDir := filepath.Join(realRoot, realRel)
	prefix := realRoot
	if !strings.HasSuffix(prefix, string(filepath.Separator)) {
		prefix += string(filepath.Separator)
	}
	if !strings.HasPrefix(safeDir, prefix) {
		return fmt.Errorf("dir %q must live under the configured plugin root %s", dir, root)
	}
	m, err := plugin.LoadManifest(safeDir)
	if err != nil {
		return fmt.Errorf("manifest: %w", err)
	}
	if id != "" && m.ID != id {
		return fmt.Errorf("manifest id %q does not match the registered id %q", m.ID, id)
	}
	pin := ""
	if e, ok := rt.settings.PluginByID(m.ID); ok {
		pin = e.Digest
	}
	if _, err := plugin.ValidateRegistrationDir(safeDir, pin); err != nil {
		return err
	}
	return nil
}

// pluginStatusView is the merged admin view of one plugin: host state +
// registration token binding. Raw tokens and digests never appear.
type pluginStatusView struct {
	ID           string     `json:"id"`
	Name         string     `json:"name,omitempty"`
	Version      string     `json:"version,omitempty"`
	API          string     `json:"api,omitempty"`
	State        string     `json:"state"` // host lifecycle state, or "unloaded"
	Enabled      bool       `json:"enabled"`
	Capabilities []string   `json:"capabilities,omitempty"`
	Restarts     int        `json:"restarts"`
	LastError    string     `json:"last_error,omitempty"`
	DigestPin    string     `json:"digest_pin,omitempty"`
	Dispatch     *dispatch  `json:"dispatch,omitempty"`
	Health       *health    `json:"health,omitempty"`
	Token        *tokenView `json:"token,omitempty"`
}

type dispatch struct {
	Pending int `json:"pending"`
	Dropped int `json:"dropped"`
}

type health struct {
	Status string `json:"status"`
	Detail string `json:"detail,omitempty"`
	At     string `json:"at"`
}

type tokenView struct {
	Scopes     []string `json:"scopes"`
	IssuedAt   string   `json:"issued_at"`
	IssuedBy   string   `json:"issued_by,omitempty"`
	LastUsedAt string   `json:"last_used_at,omitempty"` // "" = never verified
}

func (s *Server) buildPluginViews(ctx context.Context, rt *pluginRuntime, tokens *plugin.TokenStore) ([]pluginStatusView, error) {
	byID := map[string]*pluginStatusView{}
	order := []string{}
	for _, st := range rt.host.Statuses() {
		v := &pluginStatusView{
			ID: st.ID, Name: st.Name, Version: st.Version, API: st.API,
			State: string(st.State), Enabled: st.Enabled, Capabilities: st.Caps,
			Restarts: st.Restarts, LastError: st.LastError, DigestPin: st.DigestPin,
			Dispatch: &dispatch{Pending: st.Pending, Dropped: st.Dropped},
		}
		if !st.LastHealthAt.IsZero() {
			v.Health = &health{Status: st.LastHealth.Status, Detail: st.LastHealth.Detail,
				At: st.LastHealthAt.UTC().Format(time.RFC3339)}
		}
		byID[st.ID] = v
		order = append(order, st.ID)
	}
	// The registrations are read on the request's context: the listing is
	// the requester's work, and a client that went away stops the read
	// (fix-lint-context, R-LC-1).
	recs, err := tokens.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, rec := range recs {
		v, ok := byID[rec.ID]
		if !ok {
			// Registered but not loaded (host off for it, subdir appeared
			// post-boot, or waiting for a reload): the registration is the
			// only known state.
			v = &pluginStatusView{ID: rec.ID, State: "unloaded", Enabled: true}
			byID[rec.ID] = v
			order = append(order, rec.ID)
		}
		v.Token = &tokenView{Scopes: rec.Scopes, IssuedBy: rec.IssuedBy,
			IssuedAt: rec.IssuedAt.UTC().Format(time.RFC3339)}
		if !rec.LastUsedAt.IsZero() {
			v.Token.LastUsedAt = rec.LastUsedAt.UTC().Format(time.RFC3339)
		}
	}
	out := make([]pluginStatusView, 0, len(order))
	for _, id := range order {
		out = append(out, *byID[id])
	}
	return out, nil
}

func (s *Server) handlePluginList(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1): the registry lists every
	// plugin's scopes, tokens and health — instance wiring, not tenant
	// data.
	if !s.instancePlaneGate(w, r, "plugin registry") {
		return
	}
	rt, tokens, ok := s.pluginsActive(w)
	if !ok {
		return
	}
	views, err := s.buildPluginViews(r.Context(), rt, tokens)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	// Plane-level audit health: lifecycle rows the async bridge dropped
	// because the drainer lagged (observability, never correctness — but
	// an operator must be able to SEE the counter climbing).
	s.writeJSON(w, http.StatusOK, map[string]any{
		"data":  views,
		"audit": map[string]any{"dropped": atomic.LoadInt64(&s.plugins.auditDropped)},
	})
}

func (s *Server) handlePluginGet(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1).
	if !s.instancePlaneGate(w, r, "plugin registry") {
		return
	}
	rt, tokens, ok := s.pluginsActive(w)
	if !ok {
		return
	}
	id := r.PathValue("id")
	views, err := s.buildPluginViews(r.Context(), rt, tokens)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	for _, v := range views {
		if v.ID == id {
			s.writeJSON(w, http.StatusOK, map[string]any{"data": v})
			return
		}
	}
	s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "plugin-not-found", Message: "no such plugin"})
}

// handlePluginHealth runs a live health.check probe (the same wire path
// the heartbeat fan-out uses) and returns the observed result.
func (s *Server) handlePluginHealth(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1).
	if !s.instancePlaneGate(w, r, "plugin registry") {
		return
	}
	rt, _, ok := s.pluginsActive(w)
	if !ok {
		return
	}
	id := r.PathValue("id")
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	res, err := rt.host.Health(ctx, id)
	switch {
	case errors.Is(err, plugin.ErrNotFound):
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "plugin-not-found", Message: "no such plugin"})
		return
	case err != nil:
		// Not running / call failure: the state IS the answer.
		s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "health-unavailable",
			Message: err.Error(), Guidance: "the plugin must be running to probe it (see GET /api/v1/plugins/" + id + ")"})
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": res})
}

func (s *Server) handlePluginDisable(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1): disabling a plugin stops
	// its lanes for EVERY org at once.
	if !s.instancePlaneGate(w, r, "plugin registry") {
		return
	}
	rt, _, ok := s.pluginsActive(w)
	if !ok {
		return
	}
	id := r.PathValue("id")
	p := auth.PrincipalFromContext(r.Context())
	if err := rt.host.DisablePlugin(id, "disabled via API by "+p.Actor()); err != nil {
		s.writePluginHostErr(w, id, err)
		return
	}
	// No re-attach on a disable: the bridge reads the disabled state live
	// through the host (attachPluginDetectors's comment).
	s.audit.Record(r.Context(), auth.AuditEntry{Actor: p.Actor(), Action: "plugin.disable",
		Target: "plugin:" + id, After: map[string]any{"state": "disabled"}, SourceIP: s.clientIP(r)})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"id": id, "state": "disabled"}})
}

func (s *Server) handlePluginEnable(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1).
	if !s.instancePlaneGate(w, r, "plugin registry") {
		return
	}
	rt, _, ok := s.pluginsActive(w)
	if !ok {
		return
	}
	id := r.PathValue("id")
	p := auth.PrincipalFromContext(r.Context())
	if err := rt.host.EnablePlugin(id); err != nil { //nolint:contextcheck // the re-armed plugin's supervisor is the host's, ended by Stop or a disable through supervise's own loop, as Start's is; EnablePlugin takes no context, and the one inside the chain (spawnAndHandshake's timeout) bounds only the handshake (fix-lint-context, R-LC-4)
		s.writePluginHostErr(w, id, err)
		return
	}
	// THE SECOND RESET MOMENT (design section 3, ruled at 2515dd4e): an
	// operator's re-arm is a deliberate fresh start, as the host clears
	// its own state. The producers' per-org triage records (health
	// outcomes, consecutive-failure counts, open circuits) start over
	// here, synchronously, once the host has accepted the enable and
	// before this handler returns, so the record reads clean the moment
	// it does. NEVER from the describe hook or any other spawn: a crash
	// respawn must keep each org's count, or one org's poison would ride
	// the host breaker to a disable for every tenant.
	if s.tri != nil {
		s.tri.ResetPluginProducer(r.Context(), id)
	}
	s.audit.Record(r.Context(), auth.AuditEntry{Actor: p.Actor(), Action: "plugin.enable",
		Target: "plugin:" + id, After: map[string]any{"state": "re-armed"}, SourceIP: s.clientIP(r)})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"id": id, "state": "starting"}})
}

// writePluginHostErr maps host admin refusals onto HTTP shapes.
func (s *Server) writePluginHostErr(w http.ResponseWriter, id string, err error) {
	if errors.Is(err, plugin.ErrNotFound) {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "plugin-not-found", Message: "no such plugin"})
		return
	}
	s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "plugin-state-conflict",
		Message: err.Error()})
}

type pluginRotateBody struct {
	Scopes []string `json:"scopes"` // omitted → keep the current grant
}

// handlePluginTokenRotate re-mints (rotates) one plugin's token; the raw
// token is shown exactly once. Omitted scopes keep the current grant —
// rotation does not silently widen or narrow it.
func (s *Server) handlePluginTokenRotate(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW, before any wiring check (fix-round MUST-1):
	// rotating MINTS a credential the response shows exactly once.
	if !s.instancePlaneGate(w, r, "plugin credentials") {
		return
	}
	_, tokens, ok := s.pluginsActive(w)
	if !ok {
		return
	}
	id := r.PathValue("id")
	var body pluginRotateBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	scopes := body.Scopes
	if scopes == nil {
		// Keep the current grant — but only when one exists. The existence
		// check runs BEFORE any mint: minting a token this response then
		// refuses to show would orphan a live token nobody has seen.
		rec, found, err := tokens.Get(r.Context(), id)
		if err != nil {
			s.writeErr(w, err)
			return
		}
		if !found {
			s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "token-not-found",
				Message: "no live token for this plugin (register first)"})
			return
		}
		scopes = rec.Scopes
	}
	tok, rec, _, err := tokens.Mint(r.Context(), id, scopes, p.Actor())
	if err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-registration", Message: err.Error()})
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{Actor: p.Actor(), Action: "plugin.token.rotate",
		Target: "plugin:" + id, After: map[string]any{"scopes": rec.Scopes}, SourceIP: s.clientIP(r)})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"id": id, "scopes": rec.Scopes, "token": tok,
	}})
}

func (s *Server) handlePluginTokenRevoke(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1): revoking a plugin's
	// credential stops its lanes instance-wide.
	if !s.instancePlaneGate(w, r, "plugin credentials") {
		return
	}
	_, tokens, ok := s.pluginsActive(w)
	if !ok {
		return
	}
	id := r.PathValue("id")
	revoked, err := tokens.Revoke(r.Context(), id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	if !revoked {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "token-not-found",
			Message: "no live token for this plugin"})
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{Actor: p.Actor(), Action: "plugin.token.revoke",
		Target: "plugin:" + id, After: map[string]any{"revoked": true}, SourceIP: s.clientIP(r)})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"id": id, "revoked": true}})
}

// handlePluginUnregister removes a registration entirely: the token is
// revoked and a loaded plugin is disabled (its process stops; the manifest
// stays discovered — a re-register or enable brings it back).
func (s *Server) handlePluginUnregister(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1).
	if !s.instancePlaneGate(w, r, "plugin registry") {
		return
	}
	rt, tokens, ok := s.pluginsActive(w)
	if !ok {
		return
	}
	id := r.PathValue("id")
	revoked, err := tokens.Revoke(r.Context(), id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	// Disable whenever the host knows the plugin (not only when a token
	// existed): unregister means "no identity, no process".
	disabled := false
	if derr := rt.host.DisablePlugin(id, "unregistered via API"); derr == nil {
		disabled = true
	} else if !errors.Is(derr, plugin.ErrNotFound) {
		s.log.Warn("plugins: unregister could not disable the process", "plugin", id, "err", derr.Error())
	}
	if !revoked && !disabled {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "plugin-not-found",
			Message: "no registration or loaded plugin under this id"})
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{Actor: p.Actor(), Action: "plugin.unregister",
		Target: "plugin:" + id, After: map[string]any{"revoked": revoked, "disabled": disabled},
		SourceIP: s.clientIP(r)})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"id": id, "revoked": revoked, "disabled": disabled}})
}

type pluginVerifyBody struct {
	Token string `json:"token"`
}

// handlePluginTokenVerify resolves a presented token to its identity —
// the admin-facing wrapper over the same verification path a future
// plugin→server callback lane will use (shape gate → peppered digest
// lookup → identity + scopes).
func (s *Server) handlePluginTokenVerify(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1): verification resolves any
	// presented plugin credential to its identity + scopes — a mint-plane
	// oracle, not a tenant surface.
	if !s.instancePlaneGate(w, r, "plugin credentials") {
		return
	}
	_, tokens, ok := s.pluginsActive(w)
	if !ok {
		return
	}
	var body pluginVerifyBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	id, err := tokens.Verify(r.Context(), strings.TrimSpace(body.Token))
	if err != nil {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "invalid-token",
			Message: "unknown, rotated or revoked token", Guidance: "register or rotate to mint a fresh one"})
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"id": id.ID, "scopes": id.Scopes, "issued_at": id.IssuedAt.UTC().Format(time.RFC3339),
	}})
}

// --- the detector protocol's production wiring (add-detector-plugin-protocol, task 6) ---
//
// THE SEAM (design section 3). The server calls the triage service's
// AttachPluginDetectors at EVERY plugin host load, reload, enable and
// disable (attachPluginDetectors); a nil host unwires. One bridge hook
// per detector of every loaded plugin, whatever its state, so a type of
// a plugin that is down or starting is OWNED and classifies through the
// plugin_disabled or the transient arm, never unregistered.
//
// THE GENERATIONS (design section 9, round-2 SPOT 2). The host reports
// every VALIDATED describe through Options.OnDetectorDescribe (once per
// process spawn, the first after a boot included). Each producer's
// last-described generation lives in a settings row keyed by
// triage.PluginGenRowPrefix (seed_job.go: the ONE spelling, which the
// booking and the seed discovery both read); a differing value
// is a change and books, in ONE write transaction, the settings row, the
// audit row detector.plugin.generation_changed and one
// detector.generation.activated outbox row per org whose projects
// enable one of the detector's types (the JS Activate precedent), so
// the event fires exactly once: neither lost nor duplicated. An absent
// row is a first sight: it records the generation and fires nothing. The
// same generation reappearing fires nothing. The event's displayId is
// the PRODUCER ID itself (<pluginId>/<detectorId>): the display law
// covers ULIDs and a plugin id is not one; its tier is the free field
// "instance".

// auditPluginGenerationChanged is the audit row a changed generation
// writes (design section 9).
const auditPluginGenerationChanged = "detector.plugin.generation_changed"

// pluginGenerationTier is the activation event's tier for a plugin
// producer: the plugin is operator-deployed instance wiring.
const pluginGenerationTier = "instance"

// pluginGenInsert / pluginGenFlip are the two settings writes of the
// bookkeeping. The flip is a compare-and-set on the stored value: a
// concurrent writer that moved the row first wins, and its transaction
// is the one that fired.
const (
	pluginGenInsert = `INSERT INTO settings (name, value, secret, updated_at, updated_by)
		VALUES (?, ?, 0, ?, ?)
		ON CONFLICT(name) DO NOTHING`
	pluginGenFlip = `UPDATE settings SET value = ?, updated_at = ?, updated_by = ?
		WHERE name = ? AND value = ?`
	// auditInsertTx is AuditWriter.Record's own row (internal/auth:
	// InsertAudit), written INSIDE the transaction; the stamp is the
	// default org, as Record stamps an instance-scope actor.
	auditInsertTx = `INSERT INTO audit_log (id, org_id, actor, action, target, old_value, new_value, source_ip, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, '', ?)`
	// eventInsertTx is the org-scoped outbox row, the JS Activate
	// precedent's insert (project "" and run "": the re-seed spans every
	// project the enabling org names).
	eventInsertTx = `INSERT INTO event_outbox (id, org_id, event_type, project_id, testrun_id, actor, payload, created_at)
		VALUES (?, ?, ?, '', '', ?, ?, ?)`
)

// attachPluginDetectors is THE SERVER'S CALL (design section 3): the
// triage service wires the host's describe snapshot and its bridge
// hooks at every host load and reload, and unwires (a nil host) where
// the plane ends up off. A nil typed pointer must arrive as nil here,
// never as a non-nil interface holding one.
//
// THE ADMIN ENABLE AND DISABLE DO NOT RE-ATTACH, on purpose. The triage
// side reads the host LIVE (the snapshot is rebuilt per read, liveness
// per call), so with the same host pointer a re-attach can change only
// one thing: the reset of a plugin producer's health records when its
// spawn epoch moved since the previous attach. A disable moves no epoch
// (nothing to reset). An enable moves it, but only when the re-armed
// process SPAWNS, which happens asynchronously after EnablePlugin
// returns (host.go sets the epoch inside the spawn): a re-attach here
// would read the OLD epoch and reset nothing. That fresh-record reset
// at a re-arm is delivered where the ruling of 2515dd4e puts it: an
// explicit, synchronous ResetPluginProducer in handlePluginEnable (the
// second reset moment), never an attach and never a spawn.
func (s *Server) attachPluginDetectors(h *plugin.Host) {
	if s.tri == nil {
		return
	}
	if h == nil {
		s.tri.AttachPluginDetectors(nil)
		return
	}
	s.tri.AttachPluginDetectors(h)
}

// describeObserved is the host's Options.OnDetectorDescribe hook. It
// runs on the plugin's supervise goroutine, which must not block, so it
// hands the describe to the generation drainer (one buffered slot per
// spawn; the buffer is never expected to fill, and a full one waits
// rather than drops, since a lost describe would lose a change).
func (p *pluginPlane) describeObserved(ev plugin.DetectorDescribeEvent) {
	select {
	case p.genCh <- ev:
		return
	default:
	}
	select {
	case p.genCh <- ev:
	case <-p.auditStop: // the plane is down: nothing books a describe after teardown
	}
}

// Booking retries (the ladder BOTH drainers share: the generation's and
// the rules'): the first retry waits a quarter of a second, the wait
// doubles up to half a minute, the attempt itself is bounded, and
// pluginGenStopSlice bounds how long a retry's backoff waits before it
// looks at the stop signal again (so a teardown is seen within a slice,
// and at once by an attempt still waiting on the database).
const (
	pluginGenRetryFirst = 250 * time.Millisecond
	pluginGenRetryMax   = 30 * time.Second
	pluginGenAttemptTTL = 15 * time.Second
	pluginGenLastTryTTL = 5 * time.Second
	pluginGenStopSlice  = 250 * time.Millisecond
)

// runGenerationDrainer is the generation drainer's loop: it books every
// describe the host reports until the plane's teardown begins, then
// books what is still buffered with one bounded attempt each, and exits
// (closing genDone after the last of it). A CLOSED stop always wins over
// buffered work: the loop looks at the stop signal without blocking
// before it waits, so an event that sits in the buffer when the teardown
// begins goes through drainBuffered's last attempt by construction rather
// than through the select's random choice. The old select did not lose
// the event either (an attempt whose context the stop had already
// cancelled fell through to its own last attempt): the change makes the
// path deterministic, it repairs no loss, and no oracle can tell the two
// loops apart. An event that arrives after the drain's last read is lost,
// which is accepted at teardown: the host and its supervise goroutines
// are stopped by then, and booking is idempotent against the persisted
// row, so the next spawn's describe re-reports it.
func (p *pluginPlane) runGenerationDrainer() {
	defer close(p.genDone)
	for {
		select {
		case <-p.auditStop:
			p.drainBuffered()
			return
		default:
		}
		select {
		case ev := <-p.genCh:
			p.bookWithRetry(p.auditStop, ev)
		case <-p.auditStop:
			p.drainBuffered()
			return
		}
	}
}

// drainBuffered books every event still in the buffer at teardown, one
// bounded attempt each (bookLastAttempt): a bump that was reported
// before the plane went down must still fire.
func (p *pluginPlane) drainBuffered() {
	for {
		select {
		case ev := <-p.genCh:
			p.bookLastAttempt(ev)
		default:
			return
		}
	}
}

// bookWithRetry books one spawn's describes and keeps retrying a failed
// booking with backoff until it lands or the plane's teardown begins
// (then one last bounded attempt). The booking is idempotent: a detector
// that already booked is a no-op on the retry.
func (p *pluginPlane) bookWithRetry(stop <-chan struct{}, ev plugin.DetectorDescribeEvent) {
	retryUntilLanded(stop, ev, p.book, p.genFirst, p.genMax, p.genSlice, p.log,
		"detector generation bookkeeping", "the next spawn reports the describe again", describePluginID)
}

// bookLastAttempt is the one bounded attempt a teardown allows before
// the plane is gone.
func (p *pluginPlane) bookLastAttempt(ev plugin.DetectorDescribeEvent) {
	bookLastAttemptWith(ev, p.book, p.log,
		"detector generation bookkeeping", "the next spawn reports the describe again", describePluginID)
}

// --- the rules drainer (openspec add-plugin-supplied-rules, R-R8) -----------

// rulesObserved is the host's Options.OnDetectorRules hook. It runs on
// the plugin's supervise goroutine, which must not block, so it hands
// the rule set to the rules drainer (one buffered slot per spawn; the
// buffer is never expected to fill, and a full one waits rather than
// drops, since a lost answer would wait for the plugin's next spawn to
// be proposed): describeObserved's shape.
func (p *pluginPlane) rulesObserved(ev plugin.DetectorRulesEvent) {
	select {
	case p.rulesCh <- ev:
		return
	default:
	}
	select {
	case p.rulesCh <- ev:
	case <-p.auditStop: // the plane is down: nothing books rules after teardown
	}
}

// runRulesDrainer is the rules drainer's loop, the generation drainer's
// shape (runGenerationDrainer): it books every rule set the host reports
// until the plane's teardown begins, then books what is still buffered
// with one bounded attempt each, and exits (closing rulesDone after the
// last of it). The stop signal is looked at without blocking before the
// wait, so a teardown always wins over buffered work: an answer that
// sits in the buffer when the teardown begins goes through the drain's
// last attempt by construction, and a proposal reported before the
// plane went down lands before anything closes the database. An event
// that arrives after the drain's last read is lost, which is accepted at
// teardown: the host and its supervise goroutines are stopped by then,
// and the booking is idempotent, so the next spawn's answer re-proposes
// the rules.
func (p *pluginPlane) runRulesDrainer() {
	defer close(p.rulesDone)
	for {
		select {
		case <-p.auditStop:
			p.drainBufferedRules()
			return
		default:
		}
		select {
		case ev := <-p.rulesCh:
			p.bookRulesWithRetry(p.auditStop, ev)
		case <-p.auditStop:
			p.drainBufferedRules()
			return
		}
	}
}

// drainBufferedRules books every rule set still in the buffer at
// teardown, one bounded attempt each (bookRulesLastAttempt): an answer
// that was reported before the plane went down must still be proposed.
func (p *pluginPlane) drainBufferedRules() {
	for {
		select {
		case ev := <-p.rulesCh:
			p.bookRulesLastAttempt(ev)
		default:
			return
		}
	}
}

// bookRulesWithRetry books one spawn's rule set and keeps retrying a
// failed booking with backoff until it lands or the plane's teardown
// begins (then one last bounded attempt). The booking is idempotent: a
// project that already booked writes nothing on the retry.
func (p *pluginPlane) bookRulesWithRetry(stop <-chan struct{}, ev plugin.DetectorRulesEvent) {
	retryUntilLanded(stop, ev, p.rulesBook, p.genFirst, p.genMax, p.genSlice, p.log,
		"plugin rules booking", "the next spawn proposes the rules again", rulesPluginID)
}

// bookRulesLastAttempt is the one bounded attempt a teardown allows
// before the plane is gone.
func (p *pluginPlane) bookRulesLastAttempt(ev plugin.DetectorRulesEvent) {
	bookLastAttemptWith(ev, p.rulesBook, p.log,
		"plugin rules booking", "the next spawn proposes the rules again", rulesPluginID)
}

// --- the shared ladder ---------------------------------------------------------

// retryUntilLanded books ev and keeps retrying a failed booking with
// backoff until it lands or the stop signal closes (then one last
// bounded attempt, bookLastAttemptWith). Both bookings are idempotent,
// so a retry that re-walks what already landed writes nothing. what
// names the booking in the two log lines; again says what re-reports the
// event after a booking the teardown could not land.
func retryUntilLanded[E any](stop <-chan struct{}, ev E, book func(context.Context, E) error,
	first, max, slice time.Duration, log *slog.Logger, what, again string, pluginOf func(E) string) {
	wait := first
	for attempt := 1; ; attempt++ {
		err := bookAttemptWith(stop, ev, book, pluginGenAttemptTTL)
		if err == nil {
			return
		}
		if attempt == 1 || attempt%20 == 0 {
			log.Error("plugins: "+what+" failed; retrying with backoff until it lands",
				"plugin", pluginOf(ev), "attempt", attempt, "err", err.Error())
		}
		// The backoff, in short slices: a teardown is seen within one slice.
		deadline := time.Now().Add(wait)
		for {
			left := time.Until(deadline)
			if left <= 0 {
				break
			}
			timer := time.NewTimer(min(left, slice))
			select {
			case <-timer.C:
			case <-stop:
				timer.Stop()
				bookLastAttemptWith(ev, book, log, what, again, pluginOf)
				return
			}
		}
		wait = min(wait*2, max)
	}
}

// bookAttemptWith runs one bounded booking. Its context dies with the
// stop signal: an attempt still waiting on the database when the
// teardown begins returns at once instead of running out its budget (a
// transaction in flight rolls back whole). The watcher goroutine always
// exits with the attempt.
func bookAttemptWith[E any](stop <-chan struct{}, ev E, book func(context.Context, E) error, ttl time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), ttl)
	watch := make(chan struct{})
	go func() {
		defer close(watch)
		select {
		case <-stop:
			cancel()
		case <-ctx.Done():
		}
	}()
	err := book(ctx, ev)
	cancel()
	<-watch
	return err
}

// bookLastAttemptWith is the one bounded attempt a teardown allows
// before the plane is gone.
func bookLastAttemptWith[E any](ev E, book func(context.Context, E) error, log *slog.Logger, what, again string, pluginOf func(E) string) {
	ctx, cancel := context.WithTimeout(context.Background(), pluginGenLastTryTTL)
	defer cancel()
	if ferr := book(ctx, ev); ferr != nil {
		log.Error("plugins: "+what+" did not land before teardown ("+again+")",
			"plugin", pluginOf(ev), "err", ferr.Error())
	}
}

// describePluginID / rulesPluginID name the plugin in the ladder's log
// lines.
func describePluginID(ev plugin.DetectorDescribeEvent) string { return ev.PluginID }
func rulesPluginID(ev plugin.DetectorRulesEvent) string       { return ev.PluginID }

// bookDetectorDescribe books one spawn's describes: every detector's
// generation against its persisted row. The answered error joins every
// detector that failed (the ones that booked stay booked).
func (s *Server) bookDetectorDescribe(ctx context.Context, ev plugin.DetectorDescribeEvent) error {
	var errs []error
	for _, det := range ev.Detectors {
		if err := s.bookPluginGeneration(ctx, ev.PluginID, det); err != nil {
			errs = append(errs, fmt.Errorf("detector %s (generation %s): %w", det.ID, det.Generation, err))
		}
	}
	return errors.Join(errs...)
}

// bookDetectorRules books one spawn's rule set (add-plugin-supplied-rules,
// R-R8, the fan-out): for every REAL project (projects.kind <>
// 'virtual', oldest id first), ONE transaction ProposePluginRules — the
// identity probe, the cap, the insert `proposed` (inert), the merge
// behind its two gates when the project's switch is on — so the first
// sight of a rules plugin writes up to P × M inert rows across P
// transactions, and every later spawn is P point reads that write
// nothing. The project set is the whole real fleet on purpose (a
// proposal is inert: R-R1; a project's humans decide through the accept
// and the switch), never the detection policy's enabling planes (design
// R-R8's WHY). The walk is the ONE hand-written read this change's
// server side keeps (design 4.2 names it: the pluginEnablingOrgs
// precedent's shape); everything the booking writes goes through
// triage's sqlc statements. The answered error joins every project that
// failed (the ones that booked stay booked, and the retry re-walks them
// to write nothing: the booking is idempotent). An empty rule set books
// nothing and walks nothing (R-R2: {"rules": []} is a plugin that
// proposes nothing this spawn).
func (s *Server) bookDetectorRules(ctx context.Context, ev plugin.DetectorRulesEvent) error {
	if len(ev.Rules) == 0 {
		return nil
	}
	if s.tri == nil {
		return errors.New("plugin rules booking: no triage service attached")
	}
	projects, err := s.pluginRuleProjects(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for _, po := range projects {
		if _, err := s.tri.ProposePluginRules(ctx, po.id, po.org, ev.PluginID, ev.Rules); err != nil {
			errs = append(errs, fmt.Errorf("project %s (org %s): %w", po.id, po.org, err))
		}
	}
	return errors.Join(errs...)
}

// pluginRuleProject is one real project the rules fan-out books into.
type pluginRuleProject struct{ id, org string }

// pluginRuleProjects walks the real projects (kind <> 'virtual', oldest
// id first) and answers them whole: the read cursor is closed by the
// time the caller opens its first booking transaction (the helper's
// defer), so none is held open across the write pool's work.
func (s *Server) pluginRuleProjects(ctx context.Context) ([]pluginRuleProject, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT id, org_id FROM projects WHERE kind <> 'virtual' ORDER BY id`))
	if err != nil {
		return nil, fmt.Errorf("plugin rules projects walk: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var projects []pluginRuleProject
	for rows.Next() {
		var po pluginRuleProject
		if err := rows.Scan(&po.id, &po.org); err != nil {
			return nil, fmt.Errorf("plugin rules projects walk: %w", err)
		}
		projects = append(projects, po)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("plugin rules projects walk: %w", err)
	}
	return projects, nil
}

// bookPluginGeneration compares one producer's described generation
// against its persisted row and books a change (design section 9):
//
//   - an absent row records the generation and fires nothing (a first
//     sight is not a change);
//   - the same value fires nothing;
//   - a differing value is a change: the orgs whose projects enable one
//     of the detector's types are read first, then ONE write transaction
//     flips the row (a compare-and-set on the stored value), writes the
//     audit row and lands one activation event per enabling org.
//
// THE COUNTED TYPES (the final seam review's finding 4): the event's
// orgs and project count cover the types the producer OWNS at booking
// time alone (ownedPluginTypes). The host reports EVERY spawn's
// describe, a conflict loser's included; over all the described types
// the loser's bump told the enabling orgs' admins "N projects re-seed"
// for a type another plugin owns, under which nothing re-seeds. The
// loser's row still flips and its audit row still books (its generation
// is persisted, a later ownership change compares against it).
func (s *Server) bookPluginGeneration(ctx context.Context, pluginID string, det plugin.DetectorDescriptor) error {
	producer := pluginID + "/" + det.ID
	row := triage.PluginGenRowPrefix + producer
	var stored string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`SELECT value FROM settings WHERE name = ?`), row).Scan(&stored)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("read %s: %w", row, err)
	}
	now := time.Now().UTC().UnixMilli()
	if errors.Is(err, sql.ErrNoRows) {
		if _, werr := s.db.Write.ExecContext(ctx, s.db.Rebind(pluginGenInsert), row, det.Generation, now, triage.ActorSystem); werr != nil {
			return fmt.Errorf("record %s: %w", row, werr)
		}
		return nil
	}
	if stored == det.Generation {
		return nil
	}
	types := make([]string, 0, len(det.Types))
	for _, t := range det.Types {
		types = append(types, t.Name)
	}
	counted, ownedRead := s.ownedPluginTypes(pluginID, det)
	var orgs []pluginEnablingOrg
	if len(counted) > 0 {
		var gerr error
		if orgs, gerr = s.pluginEnablingOrgs(ctx, counted); gerr != nil {
			return gerr
		}
	}
	orgIDs := make([]string, 0, len(orgs))
	for _, o := range orgs {
		orgIDs = append(orgIDs, o.Org)
	}
	before, _ := json.Marshal(map[string]any{"generation": stored})
	after, _ := json.Marshal(map[string]any{"generation": det.Generation, "detectorId": det.ID,
		"producer": producer, "types": types, "countedTypes": counted, "orgs": orgIDs})
	payloads := make(map[string][]byte, len(orgs))
	for _, o := range orgs {
		raw, merr := json.Marshal(jsdetector.EventPayload{
			OrgID: o.Org, DetectorID: producer, DisplayID: producer,
			Type: strings.Join(counted, ", "), Tier: pluginGenerationTier, Slug: pluginID, Name: det.Name,
			GenerationID: det.Generation, ActivatedBy: triage.ActorSystem, ReseedProjects: o.Projects,
			Message: fmt.Sprintf("Plugin detector %s now describes generation %s (was %s): %d projects under this org re-seed",
				producer, det.Generation, stored, o.Projects),
		})
		if merr != nil {
			return merr
		}
		payloads[o.Org] = raw
	}

	// THE ONE WRITE TRANSACTION (the JS Activate precedent, design 9).
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, s.db.Rebind(pluginGenFlip), det.Generation, now, triage.ActorSystem, row, stored)
	if err != nil {
		return fmt.Errorf("flip %s: %w", row, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil // another writer moved the row first: its transaction fired
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(auditInsertTx), ids.New(), model.DefaultOrgID, triage.ActorSystem,
		auditPluginGenerationChanged, "plugin:"+pluginID, string(before), string(after), now); err != nil {
		return fmt.Errorf("audit %s: %w", auditPluginGenerationChanged, err)
	}
	seq := ids.NewEventSequencer()
	for _, org := range orgIDs {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(eventInsertTx), seq.Next(), org, jsdetector.EventGenerationActivated,
			triage.ActorSystem, string(payloads[org]), now); err != nil {
			return fmt.Errorf("activation event %s for org %s: %w", producer, org, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if ownedRead {
		s.log.Info("plugin detector generation changed: the audit row is written and the enabling orgs' admins are told",
			"producer", producer, "from", stored, "to", det.Generation, "countedTypes", counted, "orgs", len(orgIDs))
	} else {
		// The one window the owner table cannot be read in: the plane is
		// between generations or off, or the server is hand-built. The
		// describe's own types were counted (never a lost change); said
		// loudly, because the count may include a type this producer does
		// not own.
		s.log.Warn("plugin detector generation changed: no live host at booking time, so the describe's own types were counted",
			"producer", producer, "from", stored, "to", det.Generation, "countedTypes", counted, "orgs", len(orgIDs))
	}
	return nil
}

// ownedPluginTypes answers the detector's described types the producer
// OWNS at this moment — design 2.2's ownership ruling, read from the
// live host's owner table (DetectorSnapshot.Type answers a name's
// OWNER, never a conflict loser) — and whether that table was read.
// The final seam review's finding 4: the host reports every spawn's
// describe, a conflict loser's included, so the activation event's orgs
// and project count must cover the owned types alone or an org's admins
// read "N projects re-seed" for a type nothing re-seeds under.
//
// A live host that carries no registration for the producer, or whose
// owner table gives its types to another plugin, answers nothing for
// it: nobody is told. WITHOUT a live host (the plane between
// generations or off, a hand-built server) the ownership cannot be
// read: the describe's own types are answered, unread — the answer
// before this ruling, so a change is never lost; the booking logs that
// window at warn.
func (s *Server) ownedPluginTypes(pluginID string, det plugin.DetectorDescriptor) ([]string, bool) {
	owned := make([]string, 0, len(det.Types))
	if p := s.plugins; p != nil {
		p.mu.Lock()
		rt := p.runtime
		p.mu.Unlock()
		if rt != nil {
			// THE LIVE OWNER TABLE. The snapshot is immutable once built;
			// one read per changed generation, never on any hot path.
			snap := rt.host.DetectorSnapshot()
			for _, t := range det.Types {
				if owner, _, ok := snap.Type(t.Name); ok && owner.PluginID == pluginID && owner.DetectorID == det.ID {
					owned = append(owned, t.Name)
				}
			}
			return owned, true
		}
	}
	for _, t := range det.Types {
		owned = append(owned, t.Name)
	}
	return owned, false
}

// pluginEnablingOrg is one org whose projects enable one of a
// detector's types, with its enabling-project count (the event's
// reseedProjects).
type pluginEnablingOrg struct {
	Org      string
	Projects int
}

// pluginEnablingCandidates counts the candidate rows pluginEnablingOrgs'
// query let through since the last reset — THE ONE OBSERVABLE of the
// stored-plane pre-filter (the final re-check's note on the converse
// oracle): the resolver answers the same enabling orgs with or without
// the pre-filter, so an oracle that reads the answer alone cannot see
// the bound it buys, and a mutant that never pre-filters survives it.
// Test-only: the generation oracles (routes_plugin_gen_test.go) reset and
// read it; nothing in production reads it. One int64 add per booking
// (a changed generation, never a hot path).
var pluginEnablingCandidates atomic.Int64

// pluginEnablingOrgs answers the orgs whose projects' EFFECTIVE policy
// enables one of the types, oldest org id first. The jsReseedProjects
// precedent's reach: the four STORED planes (project, space, org and
// the instance row) pre-filter the candidates by the type's quoted
// name, and the resolver's own answer (EffectiveFingerprintPolicy)
// decides, so an ignored corrupt plane or a dropped type never counts.
//
// THE DEPLOY PLANE IS A FIFTH (the final seam review's finding 1,
// TENANCY). triage.yaml's fingerprint.active is a documented deploy
// plane of the active set (settings.go, applyActiveTypes): the resolver
// seeds its async names into EVERY project's config before any stored
// plane applies, and the boot mapping (SeedGlobalFingerprintFromConfig)
// copies nothing of it onto the instance row, so no stored row names
// the type. Over the stored planes alone the pre-filter finds no
// candidate while the grouping, the seed job and the effective policy
// all enable it, and the bump's event reaches nobody: the silent
// regroup design section 9 exists to prevent. When the boot active set
// names one of the types, EVERY project is a candidate and the
// resolver alone decides; when it names none, the pre-filter stays (it
// bounds the work to the projects a stored row names). The JS
// precedent never needed this: the boot plane refuses js: names. The
// wide branch's cost is one resolver read per project, once per
// changed generation (never on a hot path), on the booking's bounded
// attempt; a deployment that outgrows pluginGenAttemptTTL's budget
// there would see the booking retry, never a wrong count.
func (s *Server) pluginEnablingOrgs(ctx context.Context, types []string) ([]pluginEnablingOrg, error) {
	q := `SELECT DISTINCT p.org_id, p.id FROM projects p`
	var all []any
	if !s.bootActiveSetNamesAny(types) {
		where, args := storedPlanePrefilter(types)
		q += ` WHERE ` + strings.Join(where, " OR ")
		all = args
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), all...)
	if err != nil {
		return nil, fmt.Errorf("plugin detector enabling projects: %w", err)
	}
	defer func() { _ = rows.Close() }()
	candidates := map[string]map[string]bool{}
	rowsLetThrough := 0
	for rows.Next() {
		var org, id string
		if err := rows.Scan(&org, &id); err != nil {
			return nil, err
		}
		rowsLetThrough++
		if candidates[org] == nil {
			candidates[org] = map[string]bool{}
		}
		candidates[org][id] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	pluginEnablingCandidates.Add(int64(rowsLetThrough))
	orgs := make([]string, 0, len(candidates))
	for org := range candidates {
		orgs = append(orgs, org)
	}
	sort.Strings(orgs)
	out := make([]pluginEnablingOrg, 0, len(orgs))
	for _, org := range orgs {
		n := 0
		ids := make([]string, 0, len(candidates[org]))
		for id := range candidates[org] {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			eff, err := s.tri.EffectiveFingerprintPolicy(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("plugin detector enabling projects: policy of %s: %w", id, err)
			}
			if enabledNamesAny(eff.Fields.Enabled.Effective, types) {
				n++
			}
		}
		if n > 0 {
			out = append(out, pluginEnablingOrg{Org: org, Projects: n})
		}
	}
	return out, nil
}

// storedPlanePrefilter spells the jsReseedProjects precedent's four
// stored planes — the project, space and org rows and the instance
// row — each an EXISTS over a settings value naming one of the types in
// quotes. It answers the clauses the caller OR-joins into the query's
// WHERE, and their args.
func storedPlanePrefilter(types []string) ([]string, []any) {
	patterns := make([]string, 0, len(types))
	for _, t := range types {
		patterns = append(patterns, `%"`+t+`"%`)
	}
	var where []string
	var all []any
	add := func(exists string, keyArg any) {
		ls := make([]string, 0, len(patterns))
		for range patterns {
			ls = append(ls, "v.value LIKE ?")
		}
		where = append(where, fmt.Sprintf(exists, strings.Join(ls, " OR ")))
		all = append(all, keyArg)
		for _, p := range patterns {
			all = append(all, p)
		}
	}
	add(`EXISTS (SELECT 1 FROM project_settings v WHERE v.project_id = p.id AND v.key = ? AND (%s))`, triage.ProjectFingerprintKey)
	add(`EXISTS (SELECT 1 FROM space_settings v WHERE v.space_id = p.space_id AND v.key = ? AND (%s))`, triage.ProjectFingerprintKey)
	add(`EXISTS (SELECT 1 FROM org_settings v WHERE v.org_id = p.org_id AND v.key = ? AND (%s))`, triage.ProjectFingerprintKey)
	add(`EXISTS (SELECT 1 FROM settings v WHERE v.name = ? AND (%s))`, triage.GlobalFingerprintSetting)
	return where, all
}

// bootActiveSetNamesAny reports whether the deployment's boot active set
// (triage.yaml's fingerprint.active, its async names; the triage
// service's BootActiveAsyncTypes) names one of the types. It then seeds
// every project's config, so no stored row needs to name the type and
// pluginEnablingOrgs must not pre-filter by the stored planes.
func (s *Server) bootActiveSetNamesAny(types []string) bool {
	if s.tri == nil {
		return false
	}
	return enabledNamesAny(s.tri.BootActiveAsyncTypes(), types)
}

// enabledNamesAny reports whether the effective active set (the windows
// and the async names, one list) names one of the types.
func enabledNamesAny(v any, types []string) bool {
	var names []string
	switch set := v.(type) {
	case []string:
		names = set
	case []any:
		for _, x := range set {
			if s, ok := x.(string); ok {
				names = append(names, s)
			}
		}
	}
	for _, n := range names {
		for _, t := range types {
			if n == t {
				return true
			}
		}
	}
	return false
}
