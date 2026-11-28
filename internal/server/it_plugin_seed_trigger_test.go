package server_test

// it_plugin_seed_trigger_test.go — THE SEED DISCOVERY'S PLUGIN LEG, end
// to end through the real server (add-detector-plugin-protocol, design
// section 9: the activation's re-keying, the JS detectors' precedent).
// The triage oracles (internal/triage/plugindetector_trigger_test.go)
// prove the leg unit-wise; these run the REAL booking (the host's
// describe hook, the drainer, bookPluginGeneration) and the sweep's own
// tick against it — no forced rescan exists at this level and no policy
// is written after the change:
//
//   - S1: a REAL generation bump (the test plugin re-armed, its second
//     process describing generation 2) books the row, and the enabling
//     project's seed unit reads pending — the marker's leg moves to
//     `<producer>@p2.g0` and the window's facts land under p2.g0 beside
//     the frozen p1.g0 ones.
//   - S2: an owner-removed reload (the owner plugin leaves the plugin
//     directory, the other declarer remains): the unit reads pending (the
//     marker's previous leg named the removed owner), the facts land under
//     the new owner's producer id, the marker's leg reads
//     `<newOwner>/<detectorId>@p1.g0`, and no booked row moved.
//
// The harnesses are it_plugin_detectors_test.go's (the one addition here
// is the marker's LEG read, waitSeedMarkerLeg); every wait is timed and
// logged (pollFor), every non-wait step of S1 and S2 too (stepLog).
//
// THE WAITS, THEIR BOUNDS AND THE BINDING CONSTRAINT (the test-only fix
// round, 2026-11-28). The tables above S1 and S2 state what each wait
// proves, the chain it waits on as the code spells it, its bound and the
// nearest-rank p50/p99 over the loaded runs named there. NONE of the
// bounds was widened: the p99s sit at 7× or more under them once the
// harness control below is in place.
//
// THE CADENCES (the code, as the oracles run it — the harness's fast
// loops, fastDetSettings: it_plugin_detectors_test.go):
//
//	consumer.go:60-64      the consumer's two loops: pollOnce every
//	                       PollInterval, sweepOnce every SweepInterval
//	                       (200 ms each here; 1 s and 15 s by default,
//	                       settings.go:143-144)
//	consumer.go:75-95      a loop re-arms its timer AFTER its pass, so a
//	                       period is the interval plus the pass's own
//	                       duration (under -race at load 16–40 a sweep
//	                       pass measured ~250–450 ms, a period ~0.5 s);
//	                       a failed pass backs off 2^n × the interval,
//	                       capped at 30× (consumer.go:99-110) and stops
//	                       at 10 (consumer.go:73)
//	consumer.go:629-643    sweepOnce: ExpireMutes, SweepVerified, ONE seed
//	                       unit (seedSweepTick), the park sweep
//	seed_job.go:177-204    seedSweepTick: the discovery hash per tick — the
//	                       four planes, the JS generations, the booked
//	                       plugin generations (:344) and the live owner
//	                       table (:347), the two legs a bump or an
//	                       ownership change moves — a rescan when it
//	                       moved (:219-257), ONE unit drained per tick; a
//	                       deferred unit is re-queued for the next tick
//	seed_job.go:610-770    seedUnit: the plugin path pins the described tag
//	                       (:689-696), scans the window's missing facts,
//	                       calls the owner per chunk (:733 → seedChunk
//	                       Pinned → pluginDetectGroup) and writes the
//	                       marker (:758)
//	plugindetector.go:1068  the group call's gates in order — the state,
//	                       the config, the breaker, the one-in-flight lock
//	                       (TryLock, :1123), the batch's wall budget (three
//	                       call units, :65 and :666) — a skipped group's
//	                       results park transient and the NEXT batch serves
//	                       them (the retry set, :735)
//	fingerprint_hook.go:35 a call's budget, FingerprintHookTimeout = 5 s
//	park.go:308            the park sweep: the due chunk per sweep tick; a
//	                       parked result's retry Δ floors at 5 min
//	                       (parkMinRetryDeltaMs, :72) — the fallback the
//	                       retry set spares a skipped group in practice
//	host.go:541            spawn → handshake (≤ HandshakeTimeout, 10 s by
//	                       default, hooks.go:38) → describe → running; a
//	                       failing plugin's settle budget is three attempts
//	                       plus the backoff ladder (host.go:157-170)
//	routes_plugin.go:213   the generation drainer books a describe
//	                       asynchronously (the settings row, the audit row
//	                       and the events in one transaction, retried)
//	db.go:162              busy_timeout 30 s on every connection — the
//	                       longest a read waits inside SQLite before it
//	                       answers SQLITE_BUSY (RetryOnBusy, db.go:455)
//
// THE WORST CHAIN A RESULT CAN LEGITIMATELY TAKE to its plugin fact: the
// consumer's next poll (one period, ~0.5 s loaded) + one call (≤ 5 s);
// if the seed job or the previous result's call held the in-flight lock,
// the group is skipped once and the next batch serves it (one more
// period + one more call) — ~11 s; the park sweep's 5 min Δ is the
// fallback only when the retry set is lost (a restart). To its re-seeded
// marker: the discovery tick (one sweep period) + one unit (one call on
// the window, ≤ 5 s) — ~5.5 s. The tables state each bound against its
// chain.
//
// THE BINDING CONSTRAINT (what fourteen loaded runs before the control
// showed, two of them failing as the master's did, and seven stalls of
// ~31 s — every one on the third upload or the reads right after it): not
// a product cadence. Under -race at load 16–40 the oracles' reads took
// seconds and those stalls lasted exactly busy_timeout, every connection
// answering SQLITE_BUSY at one instant and recovering after; the master's
// :142 (the result of trig1-2, committed before its upload answered) and
// S2's one-shot facts read were this, and so were the 30 s uploads the
// unbounded steps absorbed. The goroutine capture the harness takes during
// a read that stays inside SQLite for 2 s (readBusy's slow-read record)
// names it: every contended goroutine — the test's read, the consumer's
// pollOnce, the live tailer, the analytics job — sat in
// database/sql.(*DB).conn → newConn → applyQueryParams → _sqlite3Pragma →
// _sqlite3InitOne: THE READ POOL WAS OPENING CONNECTIONS. It admits 8
// (db.go:198) and retains 2 idle (database/sql's default), so every burst
// of more than two readers — the server's loops and a test's 50 ms polls —
// closes and reopens connections; each new connection parses the whole
// schema (seconds under -race) and runs the DSN pragmas, one of which
// begins a write transaction (_btreeBeginTrans with wrflag=1 under
// applyQueryParams: three new connections caught in it at once in the
// third-upload stall), so a reader opening a connection waits on the
// single writer and the writer on it, up to busy_timeout. The WAL never
// passed 400 frames (the auto-checkpoint threshold is 1000): no
// checkpoint was involved. At native speed this is milliseconds —
// production's own inefficiency, reported to the ledger, not an oracle's
// to bound. THE HARNESS CONTROL: the boot retains and opens the read
// pool's connections before the server starts (warmReadPool), so the
// oracles' clocks measure the seed job's cadences and not connection
// setup. With it, every wait of six loaded runs per oracle timed under
// its bound (the tables), with no busy read at all.

import (
	"context"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/triage"
)

// seedMarkerRead is the seed marker as the oracles read it: the
// generation tag the pass completed under (its leg, "" while the row is
// absent or incomplete) and its completion stamp (0 likewise).
type seedMarkerRead struct {
	leg         string
	completedAt int64
}

// seedMarkerOf reads the marker's row ONCE per call (a BUSY read retries
// through the shared seedMarkerRaw: the harness's one busy-safe read).
func (e *detEnv) seedMarkerOf(t *testing.T, project, typ string) seedMarkerRead {
	t.Helper()
	var m struct {
		CompletedAt int64  `json:"completedAt"`
		FPGen       string `json:"fpGen"`
	}
	raw, _ := e.seedMarkerRaw(t, project, typ)
	_ = json.Unmarshal([]byte(raw), &m)
	if m.CompletedAt == 0 {
		return seedMarkerRead{}
	}
	return seedMarkerRead{leg: m.FPGen, completedAt: m.CompletedAt}
}

// waitSeedMarkerLeg waits until the seed marker's leg reads want and
// answers the marker's completion stamp. Its bound is the table's (S1,
// S2: the seed job's own chain at the harness's 200 ms sweep, with the
// margin stated there); the unfixed tree never moved the leg at all
// (the oracle's red line).
func (e *detEnv) waitSeedMarkerLeg(t *testing.T, project, typ, want string) int64 {
	t.Helper()
	var m seedMarkerRead
	pollFor(t, 30*time.Second, "the seed marker's leg of "+project+"/"+typ+" to read "+want, func() bool {
		m = e.seedMarkerOf(t, project, typ)
		return m.leg == want
	})
	return m.completedAt
}

// pluginStartedRows counts the plugin.started audit rows — one per
// process whose handshake completed: the outside world's witness that a
// spawn's epoch moved (the epoch itself is the host's; the server exposes
// no accessor), read BEFORE the state is waited on.
func (e *detEnv) pluginStartedRows(t *testing.T) int {
	t.Helper()
	return len(e.auditRows(t, "plugin.started"))
}

// pluginStartedAt answers the created_at stamp (ms) of the n-th
// plugin.started row (1-based, the rows pluginStartedRows counts; 0 while
// fewer than n exist): the respawn's own clock, the anchor of S1's lag.
// The stamp is the audit drainer's write time (routes_plugin.go:184: the
// host hands the row to a channel and a goroutine of its own writes it),
// so it is never EARLIER than the handshake it names.
func (e *detEnv) pluginStartedAt(t *testing.T, n int) int64 {
	t.Helper()
	var at int64
	readBusy(t, "plugin.started stamp", func() error {
		at = 0
		err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
			`SELECT created_at FROM audit_log WHERE action = ? ORDER BY created_at, id LIMIT 1 OFFSET ?`), "plugin.started", n-1).Scan(&at)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	})
	return at
}

// uploadFailures posts n failed results of one message shape (one
// plugin Key) and answers their result ids.
func (e *detEnv) uploadFailures(t *testing.T, refPrefix string, n int, message string) []string {
	t.Helper()
	var out []string
	for i := 0; i < n; i++ {
		ref := fmt.Sprintf("%s-%d", refPrefix, i)
		e.stepLog(t, "upload "+ref, func() { e.uploadFailure(t, ref, refPrefix+fmt.Sprintf("_%d", i), message) })
		out = append(out, e.waitResultOf(t, ref))
	}
	return out
}

// stepLog times one non-wait step of S1/S2 before the env exists (the
// boot): the timeline the waits alone cannot show.
func stepLog(t *testing.T, what string, fn func()) {
	t.Helper()
	stepTimed(t, what, nil, fn)
}

// stepLog times one non-wait step of S1/S2 (an upload, a policy save, a
// reload) and records the WAL's live frame count after it.
func (e *detEnv) stepLog(t *testing.T, what string, fn func()) {
	t.Helper()
	stepTimed(t, what, e.walFrames, fn)
}

// stepTimed is the step's record: its duration, its start clock, the WAL's
// live frame count after it (when an env is given). A step inside SQLite's reach for
// long records the goroutines inside SQLite then (readBusy's slow-read
// record): the lock's holder and its waiters.
func stepTimed(t *testing.T, what string, wal func() string, fn func()) {
	t.Helper()
	start := time.Now()
	var watch *time.Timer
	if wal != nil { // the in-scenario steps alone: a boot's migration takes seconds by design
		watch = time.AfterFunc(slowRead, func() {
			t.Logf("step %q: still running after %s; the goroutines inside SQLite NOW:\n%s", what, time.Since(start).Round(time.Millisecond), sqliteGoroutines())
		})
	}
	fn()
	if watch != nil {
		watch.Stop()
	}
	extra := ""
	if wal != nil {
		extra = "; wal " + wal() + " frames"
	}
	t.Logf("step %q: %s (at %s)%s", what, time.Since(start).Round(time.Millisecond), start.Format("15:04:05.000"), extra)
}

// walFrames answers the WAL's live frame count, read from the wal-index
// header in the -shm file — mxFrame, a native-order u32 at offset 16
// (the header is SQLite's in-memory struct copied verbatim; its iVersion
// 3007000 at offset 0 is checked first): the number the auto-checkpoint
// threshold (1000 frames, PRAGMA wal_autocheckpoint's default) is
// compared against at every commit. "" when the index is absent.
func (e *detEnv) walFrames() string {
	raw, err := os.ReadFile(e.dbPath + "-shm")
	if err != nil || len(raw) < 20 || binary.LittleEndian.Uint32(raw[0:4]) != 3007000 {
		return ""
	}
	return fmt.Sprint(binary.LittleEndian.Uint32(raw[16:20]))
}

// waitStateTimed is waitPluginState with the wait's record logged (the
// shared helper polls hot through waitFor; S1's and S2's tables cite it).
func (e *detEnv) waitStateTimed(t *testing.T, id, want string) map[string]any {
	t.Helper()
	start, busyBefore := time.Now(), busyReads.Load()
	st := e.waitPluginState(id, want)
	logWait(t, "plugin "+id+" to reach state "+want, start, "hot polls (waitFor)", busyBefore, 20*time.Second)
	return st
}

// --- S1: a real generation bump re-seeds without a policy write -----------------

// TestPluginDetectorSeedTriggerGenerationBumpReseedsWithoutAPolicyWrite
// — S1. The project enables the type; the seed pass completes under
// generation 1 (the marker's leg names the producer ahead of it) and
// three failures of the window carry their p1.g0 facts through the
// consumer. THE BUMP: the operator disables and re-arms the plugin; its
// second process (the spawn epoch moved, then running) describes
// generation 2 and the server books the row (the audit row and the
// event of the wiring suite). From here NO policy is written and nothing
// forces a rescan: the sweep's own tick must discover the unit pending,
// the marker's leg moves to `<producer>@p2.g0` within a few ticks of the
// RESPAWN, and each window failure carries a p2.g0 fact beside its
// frozen p1.g0 one. Before the leg the marker stayed at p1 until the
// next unrelated policy write or a restart.
//
// WHAT S1 DOES NOT PROVE (the final review's addendum, F1 and F2). Not
// the booking row's SPELLING: the discovery hash has two plugin legs
// (seed_job.go:344, the booked rows; :347, the live owner table), and the
// owner's return at the describe re-seeds a bump on its own, so a
// booking written under a drifted key would leave this oracle green (the
// review's mutant M9 survived it). The key has ONE spelling,
// triage.PluginGenRowPrefix, which the booking and every read here use.
// Nor an ORDER between the booking and the re-seed: design section 9
// promises the re-seed on a changed generation and no order; the live
// table moves the moment the re-armed process describes, BEFORE the
// asynchronous drainer books, so a sweep tick in that window re-seeds
// under p2 while the row still reads 1 (seen once in three runs: the
// marker 132 ms before the booking). THE LAG is therefore bounded against
// the respawn (THE LAG, in the body).
//
// THE WAITS — what each proves, the chain it waits on as the code spells
// it, its bound and the nearest-rank p50/p99 over the six proof runs
// under -race with the load generator running (load 26–38, 2026-11-28;
// S1 6 of 6: 51 s, 53 s, 41 s, 56 s, 45 s, 63 s). Every bound is the one
// its helper already carried — NONE was widened. Polls step 50 ms, so the
// figures are quantized; the boot's own steps (the double's build, the
// migration, the warm pool: 38–58 s under that load) are not waits and
// sit outside the table. The re-seed's lag assertion (the marker lands
// within 10 s after the respawn's plugin.started row; THE LAG, in the
// body) is the chain of W14 at 1.8x its ceiling (one sweep period + one
// call ≤ 5 s). Measured: 247–689 ms against the booking in those six
// runs; 119–232 ms after the respawn over the addendum's nine serial
// runs (2026-11-28, a quiet box, load 2–8; S1 8.1 s, 7.6 s, 8.8 s, 8.9 s,
// 7.3 s, 8.4 s, 9.3 s, 9.6 s, 10.0 s), in two of which the booking's
// stamp preceded the row's by 19 ms: the two drainers' stamps are not
// ordered (hence the one-sided lag).
//
//	#   wait (its site)                          proves                                              chain                                              bound   p50     p99     margin
//	W1  the first process running (the boot)         the server booted; its first process described                                     spawn + handshake ≤ 10 s (host.go:541, hooks.go:38)                            20s    24.0ms  35.0ms  571x
//	W2  the seed marker's leg of … to read <producer>@p1.g0 the seed job's first pass completed under generation 1 (the unit read pending after the policy write) one sweep period (~0.5 s loaded) + the unit's scan; a deferral adds one period (seed_job.go:177-204) 30s    736ms   868ms   35x
//	W3  the result of trig1-0                        the upload's result row is visible — committed before the upload answered (service.go:1089) none beyond the read (readBusy's budget, 0.3 s)                                20s    10.5ms  13.0ms  1538x
//	W4  the result of trig1-1                        same                                                                               same                                                                           20s    7.5ms   12.0ms  1667x
//	W5  the result of trig1-2                        same                                                                               same                                                                           20s    9.0ms   20.0ms  1000x
//	W6  the plugin fact of res under p1.g0           the consumer's poll called the plugin and stored the fact                          one poll period + one call ≤ 5 s; a skip adds a period and a call (consumer.go:75-95, :1123, fingerprint_hook.go:35) 20s    7.0ms   11.0ms  1818x
//	W7  the plugin fact of res under p1.g0 (site 2)  same                                                                               same                                                                           20s    316ms   353ms   57x
//	W8  the plugin fact of res under p1.g0 (site 3)  same                                                                               same                                                                           20s    8.5ms   688ms   29x
//	W9  the first sight to record generation 1       the describe booked its first sight (the drainer's row)                            the drainer's one transaction (routes_plugin.go:213)                           20s    3.0ms   5.0ms   4000x
//	W10 plugin testorama.detector to reach state disabled the disable landed                                                                 synchronous in the handler (the kill follows)                                  20s    34.0ms  43.0ms  465x
//	W11 the re-arm's spawn (a second plugin.started row) the re-arm spawned a second process and its handshake completed                    spawn + handshake ≤ 10 s + the drainer's audit row                             20s    69.5ms  87.0ms  230x
//	W12 plugin testorama.detector to reach state running the second process described generation 2                                          the describe after the handshake                                               20s    22.5ms  42.0ms  476x
//	W13 the booking to flip the generation row       the describe BOOKED: the row reads 2 (audit row and events with it)                the drainer's transaction, retried                                             20s    4.5ms   75.0ms  267x
//	W14 the seed marker's leg of … to read <producer>@p2.g0 THE SWEEP'S OWN TICK found the unit pending and re-seeded it under p2: no policy write, no forced rescan one sweep period (the hash moved at the describe or the booking) + one unit: one call ≤ 5 s (seed_job.go:177-204, :610) 30s    193ms   535ms   56x
//	W15 the plugin fact of res under p2.g0           the seeded fact landed beside the frozen one                                       stored before the marker is written (seed_job.go:733, :758)                    20s    6.0ms   14.0ms  1429x
//	W16 the plugin fact of res under p1.g0 (site 4)  the generation-1 fact stays frozen                                                 same                                                                           20s    5.5ms   14.0ms  1429x
//	W17 the plugin fact of res under p2.g0 (site 2)  same                                                                               same                                                                           20s    5.5ms   7.0ms   2857x
//	W18 the plugin fact of res under p1.g0 (site 5)  same                                                                               same                                                                           20s    5.0ms   7.0ms   2857x
//	W19 the plugin fact of res under p2.g0 (site 3)  same                                                                               same                                                                           20s    4.0ms   11.0ms  1818x
//	W20 the plugin fact of res under p1.g0 (site 6)  same                                                                               same                                                                           20s    6.0ms   17.0ms  1176x
func TestPluginDetectorSeedTriggerGenerationBumpReseedsWithoutAPolicyWrite(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	var e *detEnv
	stepLog(t, "bootOneDetector (the double's build, the migration, the server, the first process)", func() {
		e = bootOneDetector(t, dir, dbPath, nil, "", map[string]string{
			"TESTPLUGIN_DETECT_REQUEST_LOG": filepath.Join(dir, "detect.log"),
			"TESTPLUGIN_SPAWN_FILE":         filepath.Join(dir, "spawned"),
			"TESTPLUGIN_DETECTOR_RESPAWN":   "bump-generation",
		})
	})
	const project = "demo"
	e.stepLog(t, "ensureProject", func() { e.ensureProject(t, project) })
	e.stepLog(t, "enablePluginType", func() { e.enablePluginType(t, project) })
	// the first pass completes under generation 1 BEFORE the failures land
	// (the wiring suite's ordering: the seed job then makes no call of its
	// own while the consumer serves the uploads — the two never contend
	// for the plugin's in-flight lock)
	e.waitSeedMarkerLeg(t, project, detType, detProducer+"@p1.g0")
	results := e.uploadFailures(t, "trig1", 3, "boom trigger")
	frozen := map[string]string{}
	for _, res := range results {
		frozen[res] = e.waitPluginFact(t, res, "p1.g0").hash
	}
	pollFor(t, 20*time.Second, "the first sight to record generation 1", func() bool {
		return e.settingValue(t, pluginGenRow) == "1"
	})

	// THE BUMP: disable, enable — spawn 2 (the epoch moved: a second
	// plugin.started row), then running, then the real booking lands. No
	// settle between the two: the replaced supervise loop ends at its
	// next step having touched nothing (the host's fix, a2930e38 — THE
	// SENT CONTRACT: a deliberate stop is not a crash), so the re-arm may
	// land the moment the disable has.
	//
	// THE RESPAWN'S CLOCKS: startedAt is the re-arm's own plugin.started
	// row (host.go, supervise: AuditStarted at :625, the describe hook at
	// :631, at ace5e8ec), the anchor the lag is bounded against; bookedAt
	// is the drainer's booking of the same describe, logged beside it. The
	// two are concurrent from the describe on, and with them the sweep's
	// re-seed: no order among the three is promised.
	started := e.pluginStartedRows(t)
	e.stepLog(t, "disable", func() {
		if code, out := e.call(http.MethodPost, "/api/v1/plugins/"+detPluginID+"/disable", nil, ""); code != http.StatusOK {
			t.Fatalf("disable = %d %v", code, out)
		}
	})
	e.waitStateTimed(t, detPluginID, "disabled")
	e.stepLog(t, "enable", func() {
		if code, out := e.call(http.MethodPost, "/api/v1/plugins/"+detPluginID+"/enable", nil, ""); code != http.StatusOK {
			t.Fatalf("enable = %d %v", code, out)
		}
	})
	var startedAt int64
	pollFor(t, 20*time.Second, "the re-arm's spawn (a second plugin.started row)", func() bool {
		startedAt = e.pluginStartedAt(t, started+1)
		return startedAt > 0
	})
	e.waitStateTimed(t, detPluginID, "running")
	pollFor(t, 20*time.Second, "the booking to flip the generation row", func() bool {
		return e.settingValue(t, pluginGenRow) == "2"
	})
	var bookedAt int64
	readBusy(t, "the booking row's stamp", func() error {
		return e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
			`SELECT updated_at FROM settings WHERE name = ?`), pluginGenRow).Scan(&bookedAt)
	})

	// THE SWEEP'S OWN TICK discovers the unit pending (no forced rescan,
	// no policy write) and the window re-derives under p2.
	//
	// THE LAG (the final review's addendum F2): bounded against the
	// RESPAWN, upper side only. The chain from the plugin.started row is
	// one sweep period (~0.5 s loaded) and one unit (one call, 5 s at
	// most): about 5.5 s, so 10 s keeps the 1.8x of the ceiling. NOT
	// against the booking: the discovery hash moves at the owner's return
	// in the live table (seed_job.go:347) the moment the second process
	// describes, before the asynchronous drainer flips the row (:344), so
	// a sweep tick in that window re-seeds under p2 while the row still
	// reads 1 (the reviewer's run: the marker 132 ms before the booking).
	// And no lower side even here: the row's stamp is the audit drainer's
	// write time (routes_plugin.go:184), which the code does not order
	// against another writer's stamp (in two of the addendum's nine runs
	// the booking's, itself a drainer's, preceded the row's by 19 ms); a
	// late stamp can only shrink the measured lag. That the re-seed ran
	// under the SECOND process's describe is the leg's own proof: only it
	// describes p2.
	completedAt := e.waitSeedMarkerLeg(t, project, detType, detProducer+"@p2.g0")
	if lag := time.Duration(completedAt-startedAt) * time.Millisecond; lag > 10*time.Second {
		t.Fatalf("the re-seed must land within a few sweep ticks (200 ms each here) of the respawn, took %s after the re-arm's plugin.started row", lag)
	}
	t.Logf("S1: the re-arm's plugin.started row at %d, the booking at %d (%s later), the re-seeded marker at %d: %s after the respawn, %s against the booking (sweep tick %s)",
		startedAt, bookedAt, time.Duration(bookedAt-startedAt)*time.Millisecond, completedAt,
		time.Duration(completedAt-startedAt)*time.Millisecond, time.Duration(completedAt-bookedAt)*time.Millisecond, 200*time.Millisecond)
	for _, res := range results {
		rows := countRowsBusy(t, e.dbh, `SELECT COUNT(*) FROM result_fingerprints WHERE result_id = ? AND fp_type = ?`, res, detType)
		if rows != 2 {
			t.Fatalf("%s carries exactly one fact per generation (the frozen p1.g0 and the seeded p2.g0), got %d rows: %+v", res, rows, e.pluginFacts(t, res))
		}
		if got := e.waitPluginFact(t, res, "p2.g0"); got.detectorID != detProducer {
			t.Fatalf("the seeded fact lands under the producer's identity: %+v", got)
		}
		if got := e.waitPluginFact(t, res, "p1.g0"); got.hash != frozen[res] {
			t.Fatalf("the generation-1 fact stays frozen: %s, was %s", got.hash, frozen[res])
		}
	}
	// the policy was never written again: the project's row is the one save
	if n := countRowsBusy(t, e.dbh, `SELECT COUNT(*) FROM project_settings WHERE project_id = ? AND key = ?`, project, "fingerprint_policy"); n != 1 {
		t.Fatalf("one policy row, written once before the bump: %d rows", n)
	}
}

// --- S2: an owner-removed reload re-seeds under the new owner -------------------

// TestPluginDetectorSeedTriggerOwnerRemovedReloadReseedsUnderTheNewOwner
// — S2. Two loaded plugins declare the type; the id-sorted first (A)
// owns it and seeds the window under its producer id (the marker's leg
// names A); B's generation row booked while it was a conflict loser.
// THE OWNER LEAVES THE PLUGIN DIRECTORY and a plain reload rebuilds the
// host (the wiring suite's scenario): B owns the type under the SAME
// generation string, so no booked row moves — only the live owner table
// did. From here NO policy is written and nothing forces a rescan: the
// sweep's own tick discovers the unit pending (the marker's previous leg
// names the removed owner), the window's facts land under B's producer
// id after the sweep tick(s), A's rows stay frozen, and the marker's leg
// reads `<B>/<detectorId>@p1.g0`.
//
// THE WAITS — as S1's table (the same six proof runs; S2 6 of 6: 49 s,
// 46 s, 44 s, 51 s, 46 s, 69 s; no bound widened).
//
//	#   wait (its site)                          proves                                              chain                                              bound   p50     p99     margin
//	W1  plugin testorama.aaa to reach state running  the server booted; the owner's process described                                   spawn + handshake ≤ 10 s                                                       20s    26.0ms  137ms   146x
//	W2  plugin testorama.bbb to reach state running  the conflict loser's process described                                             same                                                                           20s    20.5ms  69.0ms  290x
//	W3  testorama.aaa's first sight to record generation 1 (the loser's row books too) the owner's describe booked its first sight                                        the drainer's transaction                                                      20s    4.0ms   4.0ms   5000x
//	W4  testorama.bbb's first sight to record generation 1 (the loser's row books too) the loser's describe booked its row too (it books as a conflict loser)             same                                                                           20s    4.0ms   6.0ms   3333x
//	W5  the seed marker's leg of … to read <A>@p1.g0 the first pass completed under the owner                                           one sweep period + the unit's scan                                             30s    886ms   1.71s   18x
//	W6  the result of trig2-0                        the upload's result row is visible                                                 none beyond the read                                                           20s    5.5ms   17.0ms  1176x
//	W7  the result of trig2-1                        same                                                                               same                                                                           20s    10.0ms  21.0ms  952x
//	W8  the result of trig2-2                        same                                                                               same                                                                           20s    10.5ms  15.0ms  1333x
//	W9  the plugin fact of res under p1.g0           the consumer's poll called the OWNER and stored the fact                           one poll period + one call ≤ 5 s; a skip adds a period and a call              20s    5.5ms   10.0ms  2000x
//	W10 the plugin fact of res under p1.g0 (site 2)  same                                                                               same                                                                           20s    346ms   987ms   20x
//	W11 the plugin fact of res under p1.g0 (site 3)  same                                                                               same                                                                           20s    6.5ms   19.0ms  1053x
//	W12 the owner_changed audit row                  the plain reload rebuilt the host and wrote the hand-over row                      the reload's Load (synchronous with Reload) + the drainer                      20s    528ms   1.42s   14x
//	W13 the former loser to own the type, running    the new host's process for the loser described: it owns the type                   the rebuild's spawn + handshake + describe                                     30s    42.5ms  61.0ms  492x
//	W14 the seed marker's leg of … to read <B>@p1.g0 THE SWEEP'S OWN TICK found the unit pending (its leg named the removed owner) and re-seeded it under B one sweep period (the owner table moved at the reload) + one unit: one call ≤ 5 s 30s    3.5ms   110ms   273x
func TestPluginDetectorSeedTriggerOwnerRemovedReloadReseedsUnderTheNewOwner(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	const owner, loser = "testorama.aaa", "testorama.bbb"
	producerA, producerB := owner+"/"+detSlug, loser+"/"+detSlug
	genRow := func(id string) string { return triage.PluginGenRowPrefix + id + "/" + detSlug }
	var e *detEnv
	stepLog(t, "bootDetectorEnv (the double's build, the migration, the server)", func() {
		e = bootDetectorEnv(t, dir, dbPath, nil,
			detPluginSpec{id: owner, slug: detSlug, role: "primary"},
			detPluginSpec{id: loser, slug: detSlug, role: "primary"})
	})
	e.waitStateTimed(t, owner, "running")
	e.waitStateTimed(t, loser, "running")
	const project = "demo"
	e.stepLog(t, "ensureProject", func() { e.ensureProject(t, project) })
	e.stepLog(t, "enablePluginType", func() { e.enablePluginType(t, project) })
	for _, id := range []string{owner, loser} {
		pollFor(t, 20*time.Second, id+"'s first sight to record generation 1 (the loser's row books too)", func() bool {
			return e.settingValue(t, genRow(id)) == "1"
		})
	}
	// the first pass completes under the owner BEFORE the failures land (the
	// unit is CURRENT under the removed-to-be owner: its leg names A)
	e.waitSeedMarkerLeg(t, project, detType, producerA+"@p1.g0")
	results := e.uploadFailures(t, "trig2", 3, "boom owner")
	for _, res := range results {
		if got := e.waitPluginFact(t, res, "p1.g0"); got.detectorID != producerA {
			t.Fatalf("harness: the id-sorted first plugin owns the type and serves its failures: %+v", got)
		}
	}

	// THE OWNER LEAVES THE DIRECTORY: a plain reload rebuilds the host
	e.stepLog(t, "the owner leaves the plugin directory", func() {
		if err := os.RemoveAll(filepath.Join(dir, "plugins", owner)); err != nil {
			t.Fatal(err)
		}
	})
	e.stepLog(t, "the plain reload", func() {
		if _, err := e.mgr.Reload(); err != nil {
			t.Fatalf("the plain reload: %v", err)
		}
	})
	var rows []map[string]any
	pollFor(t, 20*time.Second, "the owner_changed audit row", func() bool {
		rows = e.auditRows(t, "detector.plugin.owner_changed")
		return len(rows) == 1
	})
	var st map[string]any
	pollFor(t, 30*time.Second, "the former loser to own the type, running", func() bool {
		byType, _ := e.candidates(t, project)
		st = byType[detType]
		return st != nil && st["pluginId"] == loser && st["state"] == "running"
	})

	// THE SWEEP'S OWN TICK discovers the unit pending (no forced rescan,
	// no policy write) and the window re-derives under B
	e.waitSeedMarkerLeg(t, project, detType, producerB+"@p1.g0")
	for _, res := range results {
		facts := e.pluginFacts(t, res)
		var underA, underB bool
		for _, f := range facts {
			if f.fpType != detType || f.fpGen != "p1.g0" {
				t.Fatalf("every fact of the type is a p1.g0 one: %+v", facts)
			}
			underA = underA || f.detectorID == producerA
			underB = underB || f.detectorID == producerB
		}
		if !underA || !underB || len(facts) != 2 {
			t.Fatalf("%s carries the frozen fact under the removed owner and the seeded one under the new owner, got %+v", res, facts)
		}
	}
	// leg (a) saw nothing here: both booked rows still read the same generation
	for _, id := range []string{owner, loser} {
		if got := e.settingValue(t, genRow(id)); got != "1" {
			t.Fatalf("%s's booked generation never moved (the ownership change is leg (b)'s alone): %q", id, got)
		}
	}
}
