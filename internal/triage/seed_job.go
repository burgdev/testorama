package triage

// seed_job.go — the bounded seed-facts job (openspec
// add-detection-policy, task 4; the umbrella's should-fix 7): enabling
// an async type — or activating a detector generation (an x-identity
// knob change) — triggers the bounded seeding of that type's facts
// over the project's recent failures, so a newly enabled type has
// HISTORY to match against instead of starting at zero (new types
// have no history — the umbrella's risk list).
//
// THE BOUNDS (the law): the last 30 days OR the 10k newest failing
// results of the project, whichever is smaller; 500-row chunk
// transactions (the defect-backfill law); IDEMPOTENT by the facts
// table's PK (INSERT ON CONFLICT DO NOTHING) and the scan's
// missing-fact filter — a re-run or a restart scans only what is
// still missing (resumable by construction); BELOW CONSUMER PRIORITY
// — the consumer's sweep loop drives one work unit per tick (never
// the poll path; ingest is never touched).
//
// THE TRIGGER (observation, by design): the packages cannot see each
// other's writes (query owns the project/space KV CRUD, the orgs
// package the org plane, this package the instance row), so the job
// observes the RESOLVED policy: discovery hashes the four planes'
// raw policy rows, the JS detectors' active generations and the plugin
// leg (seedPlanesHash) and re-scans the project list only when the hash
// moves (idle deployments pay the indexed probes per sweep). A unit
// is pending when the project's effective policy enables an async
// type whose seeding marker is absent (a fresh enable) or whose
// recorded config hash no longer matches (a generation activation —
// an x-identity knob changed the detector's config; the generation
// marker bumps and the window re-derives under the new config, the
// recompute precedent) or whose recorded generation leg no longer
// matches the described one (a JS activation, a plugin generation bump
// or an ownership change: design section 9's re-keying).
//
// Slice-2 boundary, stated: facts are FROZEN at first write (the
// flip law), so a generation's re-derivation inserts only where no
// row exists — the per-fact fp_gen re-key is the plugin/JS slices'
// machinery (the umbrella's fix 3). A producer that is not yet
// attached answers nothing; the pass completes empty and re-triggers
// on the next policy/config change (the systematic gap-filler is the
// missing-facts sweep, a named later slice).
//
// DID NOT RUN (add-js-detector-runtime, the opus review's MEDIUM): a
// table-owned js: chunk whose job ran NOTHING — its circuit open, the
// CPU pool down, the job failing whole or answering nothing lawfully —
// answers errJSDidNotRun (jsrun.go) and the pass STOPS there without a
// marker: the registered-detector path's Detect error never writes one
// either, and a marker under the current tag would make the next
// discovery skip the unit for good (the 30-day window never backfilled
// until another activation). The failing unit is RE-QUEUED at the
// sweep's tail (seedSweepTick) so the next tick retries it; the
// breaker's cooldown bounds the retry — while open the chunk refuses
// BEFORE its scan, and once the circuit closes the next pass stores.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// The seed bounds (the law — the tests pin them).
const (
	SeedWindowDays = 30
	SeedMaxResults = 10000
	SeedChunk      = 500
)

// errSeedDeferred is the SEED DEFERRAL sentinel (add-detector-plugin-
// protocol, design 4.1, round-2 SPOT 1): a plugin-owned chunk that
// could not run NOW — the plugin's one-in-flight lock is held by the
// consumer's call, or the plugin is not serving this tick (starting,
// down, disabled, not yet described, its breaker open). THE DEFERRAL IS
// A SENTINEL, NOT A NIL ERROR: seedPass (seedUnit below) returns it and
// seedSweepTick recognizes it with errors.Is, STOPS THE PASS WITHOUT the
// completion marker and re-queues the unit QUIETLY — no outcome, no
// health, no breaker, no failure logged. A nil return would read as "a
// chunk that ran and stored nothing": the loop would carry on, write the
// marker over the chunk it skipped, and nothing would ever re-pick the
// unit. The pass answers it to its caller so the unit stays pending and
// the job re-picks it on its next tick (seeding is below the consumer's
// priority by the umbrella's law).
var errSeedDeferred = errors.New("the seed chunk deferred")

// PluginGenRowPrefix keys the persisted last-described generation of each
// plugin producer: THE SERVER'S BOOKING ROW (internal/server/
// routes_plugin.go, bookPluginGeneration: design section 9, round-2
// SPOT 2). The row is the prefix plus the producer id
// `<pluginId>/<detectorId>` and holds the generation string the plugin
// last described, written in the same transaction as the audit row and
// the activation event; the seed discovery's plugin leg reads it
// (seedPlanesHash). ONE SPELLING, EXPORTED: the server imports this
// package, so the booking and every oracle read the key from here (the
// final review's addendum F1: a second constant in the server and three
// hand-spelled copies in its tests had no oracle for their drift, since
// the discovery's owner-table leg re-seeds a bump on its own and the
// end-to-end oracle stayed green under a drifted booking row).
const PluginGenRowPrefix = "triage.detection.plugingen:"

// seedMarkerPrefix keys the per-(project, type) completion rows in the
// settings table: triage.detection.seed:<project>:<type> ->
// {"configHash":"…","completedAt":ms,"seeded":N}. The config hash is
// the effective config of the type's OWNING detector ("" when none) —
// a mismatch is the generation activation.
const seedMarkerPrefix = "triage.detection.seed:"

type seedMarker struct {
	ConfigHash  string `json:"configHash"`
	CompletedAt int64  `json:"completedAt"`
	Seeded      int64  `json:"seeded"`
	// Scanned counts the rows the pass EXAMINED (the bound's unit —
	// fix round MUST-FIX 2): Seeded <= Scanned, and a producer
	// answering nothing still burns exactly its bounded budget.
	Scanned int64 `json:"scanned"`
	// Config carries the config bytes the pass ran under (the
	// generation bump's old-value evidence; bounded by the policy
	// row's 4096-byte law).
	Config string `json:"config,omitempty"`
	// FPGen is the generation tag the pass COMPLETED UNDER (add-js-
	// detector-runtime): a JS detectors row's composite
	// c<codeGen>.e<engineVer>.g<marker>. ACTIVATION invalidates the
	// marker here — a new active generation changes codeGen with zero
	// knob changes, so the recorded tag no longer equals the current one
	// and the window re-derives under the new tag. A PLUGIN type carries
	// its describe's generation on the same leg WITH THE PRODUCER AHEAD
	// (add-detector-plugin-protocol, design section 9, the final seam
	// review's finding 3): `<producer>@p<generation>.g<marker>`
	// (pluginSeedTag, plugindetector.go), written and compared in that
	// shape — a plugin upgrade that bumps its generation makes the marker
	// stale, and so does an ownership change between two plugins that
	// describe the SAME generation string (the common default '1'): the
	// leg names the former owner, the new owner's window re-derives. ""
	// for every other type (the legacy namespace: the config hash alone
	// governs).
	FPGen string `json:"fpGen,omitempty"`
}

// seedUnit is one pending (project, async type) seeding pass.
type seedUnit struct {
	project string
	fpType  string
}

// seedFactRow is one scanned failing result of a seeding chunk (the
// text fields the producers' formulas read).
type seedFactRow struct {
	id, status, message, trace, stableKey string
	createdAt                             int64
}

// seedJob is the sweep-driven seeding state (one consumer drives it;
// the mutex guards the lazy queue against concurrent sweeps).
type seedJob struct {
	mu         sync.Mutex
	pending    []seedUnit
	planesHash string
	scanned    bool
	// lastGC stamps the marker GC's last pass (fix round SHOULD-FIX:
	// at most hourly — housekeeping never adds sweep latency).
	lastGC time.Time
}

// seedSweepTick is the sweep loop's seeding step: discovery when the
// planes moved (or once at boot), then ONE pending unit drained per
// tick — below the consumer's poll cadence by construction. A failing
// unit is RE-QUEUED at the tail (no head-of-line block: the other
// discovered units keep their turn) and the error is the caller's to
// log; the next sweep retries it. The marker is the unit's own record
// of completion, so a re-queued unit is never double-counted by a fresh
// discovery — the markers answer.
func (s *Service) seedSweepTick(ctx context.Context) error {
	s.detectionMarkerGC(ctx) // housekeeping: cadence-gated, errors only warn
	if err := s.seedDiscover(ctx); err != nil {
		return err
	}
	unit, ok := s.seedNextUnit()
	if !ok {
		return nil
	}
	if err := s.seedUnit(ctx, unit.project, unit.fpType); err != nil {
		s.seedRequeue(unit)
		if errors.Is(err, errSeedDeferred) {
			// THE DEFERRAL (add-detector-plugin-protocol): not a failure —
			// no marker landed, the unit goes back to the tail, the next
			// tick re-picks it; a debug line at most
			s.log.Debug("detection policy: a seed chunk deferred (the plugin's call is in flight or it is not serving this tick); the unit stays pending",
				"project", unit.project, "type", unit.fpType, "why", err.Error())
			return nil
		}
		return err
	}
	return nil
}

// seedRequeue puts a failed unit back at the queue's tail: the pass did
// not complete (no marker landed), so the unit stays pending and the
// next sweep retries it. A ctx cancellation (a shutdown mid-pass) needs
// no retry here — the boot discovery re-scans — but the requeue is
// harmless then and keeps the law one sentence long.
func (s *Service) seedRequeue(unit seedUnit) {
	s.seedState.mu.Lock()
	defer s.seedState.mu.Unlock()
	s.seedState.pending = append(s.seedState.pending, unit)
}

// seedDiscover re-scans the project list when the discovery hash
// moved since the last scan (the four planes' raw policy rows, the JS
// detectors' active generations, the plugin leg: seedPlanesHash) or on
// the first tick, and rebuilds the pending queue. A rebuilt queue is
// re-derived from the markers, so a unit the previous queue held that
// is still stale is in the new one too (a pass that did not complete
// wrote no marker) — a rescan never drops a pending unit.
func (s *Service) seedDiscover(ctx context.Context) error {
	hash, err := s.seedPlanesHash(ctx)
	if err != nil {
		return err
	}
	s.seedState.mu.Lock()
	unchanged := s.seedState.scanned && s.seedState.planesHash == hash && len(s.seedState.pending) > 0
	unchangedIdle := s.seedState.scanned && s.seedState.planesHash == hash && len(s.seedState.pending) == 0
	if unchanged || unchangedIdle {
		// the planes have not moved: an idle completed state stays
		// idle (the markers answer); a draining queue keeps draining
		s.seedState.mu.Unlock()
		return nil
	}
	s.seedState.mu.Unlock()

	pending, err := s.seedScanProjects(ctx)
	if err != nil {
		return err
	}
	s.seedState.mu.Lock()
	s.seedState.pending = pending
	s.seedState.planesHash = hash
	s.seedState.scanned = true
	s.seedState.mu.Unlock()
	if len(pending) > 0 {
		s.log.Info("detection policy: seed-facts job discovered pending type seedings",
			"units", len(pending))
	}
	return nil
}

// seedPlanesHash answers a stable fingerprint of every stored policy
// row that can gate async types (the four planes; project_settings,
// space_settings, org_settings carry the fingerprint_policy key, the
// settings table the instance row) — plus the JS detectors' ACTIVE
// generations (add-js-detector-runtime: an activation is a trigger of
// its own) and THE PLUGIN LEG (add-detector-plugin-protocol, design
// section 9). Idle deployments: six indexed probes and one snapshot walk
// per sweep.
func (s *Service) seedPlanesHash(ctx context.Context) (string, error) {
	var b strings.Builder
	probe := func(q string, args ...any) error {
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var id, val string
			if err := rows.Scan(&id, &val); err != nil {
				return err
			}
			b.WriteString(id)
			b.WriteByte('=')
			b.WriteString(val)
			b.WriteByte('\n')
		}
		return rows.Err()
	}
	if err := probe(`SELECT project_id, value FROM project_settings WHERE key = ? ORDER BY project_id`,
		ProjectFingerprintKey); err != nil {
		return "", err
	}
	if err := probe(`SELECT space_id, value FROM space_settings WHERE key = ? ORDER BY space_id`,
		ProjectFingerprintKey); err != nil {
		return "", err
	}
	if err := probe(`SELECT org_id, value FROM org_settings WHERE key = ? ORDER BY org_id`,
		ProjectFingerprintKey); err != nil {
		return "", err
	}
	if err := probe(`SELECT name, value FROM settings WHERE name = ? ORDER BY name`,
		GlobalFingerprintSetting); err != nil {
		return "", err
	}
	// THE ACTIVATION LEG (add-js-detector-runtime): an activation moves a
	// detector's codeGen with ZERO knob changes — no policy plane moves, so
	// the discovery would never re-scan and the activation-staled seed
	// marker would wait for an unrelated policy write. The active
	// generations' (detector, code hash) pairs ride the hash: every
	// activation and every retirement moves it (one probe over the partial
	// active index — the set is small by construction).
	if err := probe(`SELECT detector_id, code_hash FROM js_detector_generations WHERE state = 'active' ORDER BY detector_id`); err != nil {
		return "", err
	}
	// THE PLUGIN LEG (add-detector-plugin-protocol, design section 9): the
	// activation event promises that N projects re-seed, and until this
	// leg nothing here moved on a plugin change — a generation bump or an
	// ownership change touches neither the four planes nor the JS table,
	// so the re-seed waited for the next unrelated policy write or a
	// restart. Two halves, and both are needed:
	//
	//   (a) THE BOOKED GENERATIONS: the settings rows the server's booking
	//       writes (PluginGenRowPrefix: one producer's last-described
	//       generation, flipped in the same transaction as the audit row
	//       and the event). A generation bump moves them and nothing else
	//       here — the booking is the persisted fact the event was sent
	//       on, so the re-seed keys on exactly what the admins were told.
	//
	//   (b) THE LIVE OWNER TABLE: the host's CURRENT describe snapshot
	//       (pluginSnapshotFresh: a live read, never the registry adapter's
	//       quarter-second memo), every type that resolves to a DESCRIBED
	//       owner with that owner's producer id, sorted by type. The
	//       ownership is the seed path's own (pluginIdentityFor: the
	//       manifest's owner AND a live describe — the wanted tag reads the
	//       described generation, and an undescribed type's wanted tag is
	//       empty). An ownership change between two plugins that describe
	//       the SAME generation string moves (b) alone: the new owner's row
	//       was booked while it was a conflict loser, so (a) sees nothing.
	//
	// THE CHURN, stated: a respawn's describe gap removes the owner for a
	// moment, so one respawn moves the hash twice — the gap, the return —
	// and a discovery scan may follow each move (at most one per tick: the
	// hash is sampled per sweep). A draining queue survives it: the rescan
	// re-derives the queue from the markers (a not-yet-seeded unit has no
	// marker and reads pending again), the gap's head defers and is
	// re-queued, and the return's scan finds the seeded units current
	// (TestPluginSeedTriggerRespawnGapKeepsTheDrainingQueue). The scan's
	// price per 1,000 projects is measured beside it and pinned under the
	// sweep tick; no debounce is owed while it stays there.
	//
	// A nil host (no host wired: the registry adapter's path, the
	// unwire) contributes nothing.
	if err := probe(`SELECT name, value FROM settings WHERE name >= ? AND name < ? ORDER BY name`,
		PluginGenRowPrefix, PluginGenRowPrefix+"\U0010FFFF"); err != nil {
		return "", err
	}
	if snap := s.pluginSnapshotFresh(); snap != nil {
		type owner struct{ typ, producer string }
		owners := make([]owner, 0, len(snap.Detectors))
		for _, reg := range snap.Detectors {
			if !reg.Described {
				continue
			}
			for _, tr := range reg.Types {
				if tr.Owner {
					owners = append(owners, owner{typ: tr.Name, producer: reg.ProducerID})
				}
			}
		}
		sort.Slice(owners, func(i, j int) bool { return owners[i].typ < owners[j].typ })
		for _, o := range owners {
			b.WriteString("plugin-owner:")
			b.WriteString(o.typ)
			b.WriteByte('=')
			b.WriteString(o.producer)
			b.WriteByte('\n')
		}
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:]), nil
}

// seedScanProjects walks the projects (a small table) resolving each
// one's effective policy; a unit is pending when an enabled async
// type's marker is absent or stale.
func (s *Service) seedScanProjects(ctx context.Context) ([]seedUnit, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT id FROM projects ORDER BY id`))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var projects []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		projects = append(projects, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var pending []seedUnit
	for _, project := range projects {
		cfg := s.fpCfgFor(ctx, s.db.Read, project)
		// THE ACTIVE-SET RULING (the owner, 2026-11-21): the units are the
		// project's spelled ACTIVE types — the windows of cfg.ActiveTypes
		// (default [top, bottom]; case_* opt-in) and the async gate
		// (cfg.PluginTypes). The STOCK posture (the default windows, no
		// async) owns no units: those facts seed at ingest and heal on
		// the consumer — a marker per stock project would be pure noise.
		windows := cfg.ActiveTypes
		if windows == nil {
			windows = []string{FPTypeTop, FPTypeBottom}
		}
		stock := len(cfg.PluginTypes) == 0 && stringSliceEq(windows, []string{FPTypeTop, FPTypeBottom})
		if stock {
			continue
		}
		for _, fpType := range append(append([]string{}, windows...), cfg.PluginTypes...) {
			want, wantRaw := s.seedWantedConfig(ctx, project, fpType, cfg)
			marker := s.readSeedMarker(ctx, project, fpType)
			if s.jsTableOwned(fpType) {
				// THE JS FAMILY (add-js-detector-runtime): the table owns the
				// type. Nothing seeds while the kill switch is off (no engine
				// exists to run; the marker is left alone — a switched-on boot
				// discovers the unit afresh). The staleness is TWO-LEGDED: the
				// config hash AND the generation tag the pass completed under —
				// ACTIVATION moves codeGen with zero knob changes and must
				// re-derive the window. No config bump applies (the x-identity
				// markers key the row's own tag; there is no detectors{}
				// config for a script detector in this slice).
				if !s.jsRuntimeEnabled() {
					continue
				}
				if marker.CompletedAt > 0 && marker.ConfigHash == want && marker.FPGen == s.seedJSWantGen(ctx, project, fpType) {
					continue // seeded under the current config AND generation
				}
				pending = append(pending, seedUnit{project: project, fpType: fpType})
				continue
			}
			if s.pluginBridgeOwnerOf(fpType) != nil {
				// THE PLUGIN FAMILY (add-detector-plugin-protocol, design
				// section 9): the staleness is TWO-LEGGED like the JS path's —
				// the config hash AND the describe's generation tag, the tag
				// carrying the PRODUCER ahead of the generation (the final seam
				// review's finding 3: an ownership change under the same
				// generation string must read stale). A type with no described
				// generation yet (declared, never described, or its plugin down)
				// is never current: the unit stays pending and defers quietly each
				// tick until the describe lands (the marker is left untouched).
				// No config bump applies: a plugin bumps ITS generation itself.
				wantGen := s.seedPluginWantGen(ctx, project, fpType)
				if wantGen != "" && marker.CompletedAt > 0 && marker.ConfigHash == want && marker.FPGen == wantGen {
					continue // seeded under the current config AND generation
				}
				pending = append(pending, seedUnit{project: project, fpType: fpType})
				continue
			}
			if marker.CompletedAt > 0 && marker.ConfigHash == want {
				continue // seeded under the current config
			}
			if marker.CompletedAt > 0 && marker.ConfigHash != want {
				// the generation activation: the recorded config and
				// the effective one differ — bump the detector's
				// generation when the diff is an identity knob (the
				// recompute precedent), then re-seed the window
				s.bumpGenerationFromMarker(ctx, project, fpType, marker, wantRaw)
			}
			pending = append(pending, seedUnit{project: project, fpType: fpType})
		}
	}
	return pending, nil
}

// stringSliceEq answers whether two lists are equal element-wise in
// order (the stock-posture probe).
func stringSliceEq(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] { //nolint:gosec // G602: len(a) != len(b) returned above, so i < len(a) == len(b) keeps both indexes in range (fix-lint-gosec, R-LG-8)
			return false
		}
	}
	return true
}

// seedWantedConfig answers the seed config hash + raw bytes for one
// type: its OWNING detector's effective config (absent = ""). Types
// without a registered owner (a plugin hook's types) carry no config.
// A js: name owned by the FAMILY adapter carries none either (the
// detectors{} map cannot key a script detector — its generation moves
// through ACTIVATION, which the marker's fpGen leg carries).
func (s *Service) seedWantedConfig(_ context.Context, _ string, fpType string, cfg FingerprintConfig) (hash string, raw json.RawMessage) {
	if _, reg, ok := s.pluginTypeStateOf(fpType); ok && s.pluginBridgeOwnerOf(fpType) != nil {
		// a plugin detector's config lives under its DERIVED key (design
		// 2.2); the hash is the group key's own ({} when absent)
		config := json.RawMessage(`{}`)
		if c := cfg.Detectors[reg.ConfigKey]; len(c) > 0 && string(c) != "null" {
			config = c
		}
		return canonicalConfigHash(config), nil
	}
	d, ok := s.detectors.DetectorOfType(fpType)
	if !ok || isFamilyAdapter(d) {
		return "", nil
	}
	if cfg.Detectors == nil {
		return "", nil
	}
	if c, ok := cfg.Detectors[d.ID()]; ok && len(c) > 0 && string(c) != "null" {
		return detectorConfigHash(c), c
	}
	return "", nil
}

// jsTableOwned answers whether a js: type name is owned by the DETECTORS
// TABLE — no exact registry owner exists, or only the family adapter does:
// the resolver is its authority (an exact registered owner, a test fake,
// keeps the registered-detector seed path byte-identical).
func (s *Service) jsTableOwned(fpType string) bool {
	if _, ok := parseJSType(fpType); !ok {
		return false
	}
	d, ok := s.detectors.exactOwner(fpType)
	return !ok || isFamilyAdapter(d)
}

// seedJSWantGen answers the CURRENT composite generation tag of one
// table-owned js: type for one project ("" when it resolves to no active
// generation) — the marker's fpGen leg is compared against it.
func (s *Service) seedJSWantGen(ctx context.Context, project, fpType string) string {
	name, _ := parseJSType(fpType)
	scope := scopeOf(ctx, s.db.Read, s.db.Rebind, project)
	pin, st, err := s.resolveJSTx(ctx, s.db.Read, s.db.Rebind, scope, project, name)
	if err != nil || st != jsStatusResolved {
		return ""
	}
	return pin.identity(s, ctx, s.db.Read, s.db.Rebind, project).gen
}

// seedPluginWantGen answers the CURRENT generation tag of one plugin
// type for one project — `<producer>@p<generation>.g<marker>` ("" when
// its detector has not described): the marker's fpGen leg is compared
// against it, in the shape seedUnit writes it.
func (s *Service) seedPluginWantGen(ctx context.Context, project, fpType string) string {
	id, ok := s.pluginIdentityFor(ctx, s.db.Read, s.db.Rebind, project, fpType)
	if !ok {
		return ""
	}
	return pluginSeedTag(id)
}

// bumpGenerationFromMarker records the identity-knob generation bump
// when the recorded config and the effective one differ ON AN
// ANNOTATED KNOB (non-identity config drift re-seeds but never bumps).
// A table-owned js: name has no detectors{} config to bump (its
// generation moves through activation — the marker's fpGen leg).
func (s *Service) bumpGenerationFromMarker(ctx context.Context, project, fpType string, marker seedMarker, newRaw json.RawMessage) {
	if s.jsTableOwned(fpType) {
		return
	}
	if s.pluginBridgeOwnerOf(fpType) != nil {
		return // a plugin bumps ITS generation (the describe's); a config change re-seeds and never bumps
	}
	d, ok := s.detectors.DetectorOfType(fpType)
	if !ok {
		return
	}
	var oldRaw json.RawMessage
	if marker.Config != "" {
		oldRaw = json.RawMessage(marker.Config)
	}
	if _, err := s.BumpGenerationOnIdentityChange(ctx, project, d.ID(), oldRaw, newRaw); err != nil {
		s.log.Warn("detection policy: generation bump failed (the seed re-derives; the marker retry carries it)",
			"project", project, "detector", d.ID(), "err", err.Error())
	}
}

// seedNextUnit pops the queue's head (FIFO — oldest discovery first).
func (s *Service) seedNextUnit() (seedUnit, bool) {
	s.seedState.mu.Lock()
	defer s.seedState.mu.Unlock()
	if len(s.seedState.pending) == 0 {
		return seedUnit{}, false
	}
	unit := s.seedState.pending[0]
	s.seedState.pending = s.seedState.pending[1:]
	return unit, true
}

// seedUnit runs one bounded seeding pass: the project's failing
// results in the window (newest first) missing the type's fact, in
// 500-row chunks, at most SeedMaxResults rows; then the completion
// marker under the CURRENT effective config (a mid-flight policy flip
// completes under what is effective now — the next change re-triggers).
//
// THE JS FAMILY (add-js-detector-runtime): a table-owned js: type pins
// ONE generation per chunk — resolved at the chunk's START, and that
// chunk scans, runs and stores under that one tag (the missing-fact
// filter is the full identity: type, row id, generation). A CHUNK NEVER
// MIXES GENERATIONS: when a chunk's pin differs from the pass's, an
// activation landed mid-pass and the pass STOPS there; the marker
// records the pass's own tag, which is no longer current — stale by
// construction — and the next discovery re-derives the whole window
// under the new generation (facts before and after the activation
// coexist as distinct identities on the same result).
//
// DID NOT RUN (the file header): a chunk whose circuit is open refuses
// BEFORE its scan (jsSeedReady), a chunk whose job ran nothing answers
// errJSDidNotRun from seedJSChunk — and the pass returns the error
// WITHOUT the marker, whatever earlier chunks stored (their facts are
// frozen; the retry's missing-fact filter walks past them).
func (s *Service) seedUnit(ctx context.Context, project, fpType string) error {
	windowStart := nowMillis() - int64(SeedWindowDays)*24*time.Hour.Milliseconds()
	var lastAt int64 = (1 << 62)
	var lastRid string
	seeded := int64(0)
	scanned := int64(0)
	chunk := SeedChunk
	tableJS := s.jsTableOwned(fpType)
	if tableJS && !s.jsRuntimeEnabled() {
		return nil // nothing seeds while the kill switch is off (discovery skips the unit too)
	}
	// THE PLUGIN PATH (add-detector-plugin-protocol): the unit pins the
	// describe's generation per chunk (resolved before the chunk's scan,
	// the full identity the missing-fact filter walks); a type with no
	// described generation defers the unit (the sentinel — the marker
	// stays untouched). A generation change mid-pass stops the pass the
	// way a JS activation does: the marker records the pass's own tag,
	// stale by construction, and the next discovery re-derives whole.
	pluginOwned := s.pluginBridgeOwnerOf(fpType) != nil
	var name jsTypeName
	scope := projectScope{}
	if tableJS {
		name, _ = parseJSType(fpType)
		scope = scopeOf(ctx, s.db.Read, s.db.Rebind, project)
	}
	// passGen is the generation the PASS ran under — the marker's fpGen leg
	passGen := ""
	// THE BOUND counts SCANNED rows, never stored ones (fix round
	// MUST-FIX 2): a producer that answers nothing (an absent hook, a
	// registered detector that errors or gates off) must not walk the
	// whole 30d window — the bound is the WORK budget (at most
	// SeedMaxResults rows examined, SeedMaxResults/SeedChunk producer
	// calls), and a re-run past already-seeded rows spends the same
	// bounded budget, not the window's length.
	for scanned < SeedMaxResults {
		if err := ctx.Err(); err != nil {
			return err
		}
		scan := `SELECT r.id, r.status, r.message, r.trace, COALESCE(r.stable_key,''), r.created_at
		 FROM test_results r
		 WHERE r.project_id = ? AND r.status IN ('failed','broken') AND r.hidden = 0
		   AND r.created_at > ?
		   AND NOT EXISTS (SELECT 1 FROM result_fingerprints f WHERE f.result_id = r.id AND f.fp_type = ?)
		   AND (r.created_at < ? OR (r.created_at = ? AND r.id < ?))
		 ORDER BY r.created_at DESC, r.id DESC
		 LIMIT ?`
		args := []any{project, windowStart, fpType, lastAt, lastAt, lastRid, chunk}
		var pin *jsResolved
		if tableJS {
			// THE PIN: this chunk's generation, resolved before its scan
			p, st, err := s.resolveJSTx(ctx, s.db.Read, s.db.Rebind, scope, project, name)
			if err != nil {
				return fmt.Errorf("seed resolve %s/%s: %w", project, fpType, err)
			}
			if st != jsStatusResolved {
				break // nothing runnable now (draft-only or retired): an activation moves the tag and re-triggers
			}
			id := p.identity(s, ctx, s.db.Read, s.db.Rebind, project)
			if passGen != "" && id.gen != passGen {
				break // an activation landed mid-pass: the marker goes stale, the next pass runs whole under the new tag
			}
			// the circuit gates the SCAN too: an open breaker refuses the chunk
			// before the 500-row read (the retry costs a point read)
			if err := s.jsSeedReady(ctx, project, p); err != nil {
				return err // did not run: no marker (the unit is re-queued)
			}
			passGen = id.gen
			pin = &p
			scan = `SELECT r.id, r.status, r.message, r.trace, COALESCE(r.stable_key,''), r.created_at
			 FROM test_results r
			 WHERE r.project_id = ? AND r.status IN ('failed','broken') AND r.hidden = 0
			   AND r.created_at > ?
			   AND NOT EXISTS (SELECT 1 FROM result_fingerprints f WHERE f.result_id = r.id AND f.fp_type = ? AND f.detector_id = ? AND f.fp_gen = ?)
			   AND (r.created_at < ? OR (r.created_at = ? AND r.id < ?))
			 ORDER BY r.created_at DESC, r.id DESC
			 LIMIT ?`
			args = []any{project, windowStart, fpType, id.producer, id.gen, lastAt, lastAt, lastRid, chunk}
		}
		if pluginOwned {
			pid, ok := s.pluginIdentityFor(ctx, s.db.Read, s.db.Rebind, project, fpType)
			if !ok {
				return fmt.Errorf("%w: %s has no described plugin generation yet (the marker stays untouched)", errSeedDeferred, fpType)
			}
			// the marker's leg carries the PRODUCER ahead of the generation
			// (pluginSeedTag): a mid-pass ownership change stops the pass the
			// same way a generation change does
			tag := pluginSeedTag(pid)
			if passGen != "" && tag != passGen {
				break // the plugin's generation (or the type's owner) moved mid-pass: the marker goes stale, the next pass runs whole under the new tag
			}
			// THE DRAIN'S CURRENCY CHECK, on the pass's own pin: a unit
			// queued in a describe gap (no described generation is never
			// current) and drained after the plugin returned is already
			// seeded. It is dropped with no call, so a completed pass never
			// adds a crash or a breaker count.
			if passGen == "" {
				want, _ := s.seedWantedConfig(ctx, project, fpType, s.fpCfgFor(ctx, s.db.Read, project))
				if m := s.readSeedMarker(ctx, project, fpType); m.CompletedAt > 0 && m.ConfigHash == want && m.FPGen == tag {
					return nil
				}
			}
			passGen = tag
			scan = `SELECT r.id, r.status, r.message, r.trace, COALESCE(r.stable_key,''), r.created_at
			 FROM test_results r
			 WHERE r.project_id = ? AND r.status IN ('failed','broken') AND r.hidden = 0
			   AND r.created_at > ?
			   AND NOT EXISTS (SELECT 1 FROM result_fingerprints f WHERE f.result_id = r.id AND f.fp_type = ? AND f.detector_id = ? AND f.fp_gen = ?)
			   AND (r.created_at < ? OR (r.created_at = ? AND r.id < ?))
			 ORDER BY r.created_at DESC, r.id DESC
			 LIMIT ?`
			args = []any{project, windowStart, fpType, pid.producer, pid.gen, lastAt, lastAt, lastRid, chunk}
		}
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(scan), args...)
		if err != nil {
			return fmt.Errorf("seed scan %s/%s: %w", project, fpType, err)
		}
		type factRow = seedFactRow
		var batch []factRow
		for rows.Next() {
			var fr factRow
			if err := rows.Scan(&fr.id, &fr.status, &fr.message, &fr.trace, &fr.stableKey, &fr.createdAt); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the seed's chunk loop: a defer would stack one close per chunk until the function returns
				return fmt.Errorf("seed scan row: %w", err)
			}
			batch = append(batch, fr)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return fmt.Errorf("seed scan rows: %w", err)
		}
		_ = rows.Close()
		if len(batch) == 0 {
			break
		}
		n, err := s.seedChunkPinned(ctx, project, fpType, pin, batch)
		if err != nil {
			return err // did not run / did not store: the marker stays stale, the unit is re-queued
		}
		seeded += n
		scanned += int64(len(batch))
		last := batch[len(batch)-1]
		lastAt, lastRid = last.createdAt, last.id
		if len(batch) < chunk {
			break
		}
	}
	// the completion marker under the CURRENT effective config
	cfg := s.fpCfgFor(ctx, s.db.Read, project)
	hash, raw := s.seedWantedConfig(ctx, project, fpType, cfg)
	cfgStr := ""
	if raw != nil {
		cfgStr = string(raw)
	}
	marker := seedMarker{ConfigHash: hash, CompletedAt: nowMillis(), Seeded: seeded, Scanned: scanned, Config: cfgStr, FPGen: passGen}
	mj, err := json.Marshal(marker)
	if err != nil {
		return err
	}
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES (?, ?, 0, ?, ?)
		 ON CONFLICT(name) DO UPDATE SET value = excluded.value,
			updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
		seedMarkerKey(project, fpType), string(mj), nowMillis(), ActorSystem); err != nil {
		return fmt.Errorf("seed marker %s/%s: %w", project, fpType, err)
	}
	if seeded > 0 {
		s.log.Info("detection policy: seed-facts pass complete",
			"project", project, "type", fpType, "seeded", seeded, "bound", SeedMaxResults)
	}
	return nil
}

// seedChunkPinned computes and stores one chunk's facts. The producer is
// the type's owner: an ACTIVE WINDOW computes from text (the
// fingerprint detector's formula — the sync placement, stored
// directly: StorePluginFacts gates on the async family); a REGISTERED
// async detector answers through its Detect (config inline — the
// policy's per-detector settings); an unregistered plugin type
// answers through the hook (the consumer's batched pre-pass
// machinery, StorePluginFacts re-gating on the project's effective
// enabled list). A table-owned js: name runs through the CPU pool
// under its pinned identity (seedJSChunk, jsrun.go).
// seedChunkPinned is seedChunk with the JS family's chunk pin handed in
func (s *Service) seedChunkPinned(ctx context.Context, project, fpType string, pin *jsResolved, batch []seedFactRow) (int64, error) {
	reqs := make([]FingerprintRequest, 0, len(batch))
	for _, fr := range batch {
		reqs = append(reqs, FingerprintRequest{
			ProjectID: project, ResultID: fr.id, Status: fr.status,
			Message: fr.message, Trace: fr.trace, StableKey: fr.stableKey,
		})
	}
	cfg := s.fpCfgFor(ctx, s.db.Read, project)
	if isBuiltinWindow(fpType) {
		// the owner's active-set ruling (d): enabling a window (case_top,
		// case_bottom) seeds its facts over the window WITHOUT touching
		// the active ones — each row is the window's own (type, hash),
		// INSERT DO NOTHING, frozen at first write like every fact.
		facts := make([]ResultTypedFingerprints, 0, len(reqs))
		for _, r := range reqs {
			h := FingerprintOfType(cfg, s.detectors, fpType, r.StableKey, r.Status, r.Message, r.Trace)
			if h == "" {
				continue
			}
			facts = append(facts, ResultTypedFingerprints{ResultID: r.ResultID,
				Facts: []TypedFingerprint{{Type: fpType, Hash: h}}})
		}
		return s.storeWindowFacts(ctx, project, facts)
	}
	if s.jsTableOwned(fpType) {
		return s.seedJSChunk(ctx, project, fpType, pin, reqs)
	}
	if s.pluginBridgeOwnerOf(fpType) != nil {
		// THE PLUGIN PATH (design 4.1): the detector that owns the seeded
		// type, through the bridge's group call — never every attached hook
		return s.seedPluginChunk(ctx, project, fpType, reqs)
	}
	if d, ok := s.detectors.exactOwner(fpType); ok && d.Placement() == PlacementAsync && !isFamilyAdapter(d) {
		var config json.RawMessage
		if cfg.Detectors != nil {
			config = cfg.Detectors[d.ID()]
		}
		answers, err := d.Detect(ctx, reqs, config)
		if err != nil {
			return 0, fmt.Errorf("seed detect %s: %w", d.ID(), err)
		}
		n, err := s.StorePluginFacts(ctx, project, answers)
		if err != nil {
			return 0, err
		}
		return int64(n), nil
	}
	answers := s.runFingerprintHooks(ctx, reqs)
	n, err := s.StorePluginFacts(ctx, project, answers)
	if err != nil {
		return 0, err
	}
	return int64(n), nil
}

// storeWindowFacts writes computed WINDOW facts (the sync family —
// StorePluginFacts' async gate refuses them, so the window seeding
// pass stores directly). Same discipline: DO NOTHING on conflict
// (facts are frozen at first write), empty hashes never land.
func (s *Service) storeWindowFacts(ctx context.Context, project string, facts []ResultTypedFingerprints) (int64, error) {
	if len(facts) == 0 {
		return 0, nil
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	stored := int64(0)
	now := nowMillis()
	for _, rf := range facts {
		for _, f := range rf.Facts {
			if f.Hash == "" {
				continue
			}
			res, err := tx.ExecContext(ctx, s.db.Rebind(
				`INSERT INTO result_fingerprints (result_id, org_id, project_id, fp_type, detector_id, fp_gen, hash, created_at)
				 VALUES (?, (SELECT COALESCE(org_id,'org_00000000000000000000000001') FROM test_results WHERE id = ?), ?, ?, '', '', ?, ?)
				 ON CONFLICT (result_id, fp_type, detector_id, fp_gen) DO NOTHING`),
				rf.ResultID, rf.ResultID, project, f.Type, f.Hash, now)
			if err != nil {
				return 0, fmt.Errorf("store window fingerprint %s [%s]: %w", rf.ResultID, f.Type, err)
			}
			if n, _ := res.RowsAffected(); n > 0 {
				stored++
			}
		}
	}
	if stored == 0 {
		return 0, nil
	}
	return stored, tx.Commit()
}

// seedMarkerKey renders the marker row name.
func seedMarkerKey(project, fpType string) string {
	return seedMarkerPrefix + project + ":" + fpType
}

// readSeedMarker loads one completion row (zero marker when absent).
func (s *Service) readSeedMarker(ctx context.Context, project, fpType string) seedMarker {
	var raw string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT value FROM settings WHERE name = ?`), seedMarkerKey(project, fpType)).Scan(&raw); err != nil {
		return seedMarker{}
	}
	var m seedMarker
	_ = json.Unmarshal([]byte(raw), &m)
	return m
}

// detectionMarkerGC deletes the generation and seed markers of
// projects that no longer exist (fix round SHOULD-FIX: a deleted
// project's marker rows leaked forever — the settings KV carries no
// FK). The scans use PREFIX BOUNDS, never LIKE (the underscore law —
// project ids carry '_' and LIKE's '_' is a wildcard). A marker
// SURVIVES when any ':' cut-point of its project segment names a
// live project (project ids are freeform text, so the segment cannot
// be parsed blindly — the conservative any-live-prefix rule never
// deletes a live project's marker; a name that matches no live id at
// any cut-point is an orphan by construction). Cadence-gated to one
// pass per hour: housekeeping never adds sweep latency (below
// consumer priority, the sweep law).
func (s *Service) detectionMarkerGC(ctx context.Context) {
	s.seedState.mu.Lock()
	due := time.Since(s.seedState.lastGC) >= time.Hour
	if due {
		s.seedState.lastGC = time.Now()
	}
	s.seedState.mu.Unlock()
	if !due {
		return
	}
	live := map[string]bool{}
	prows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`SELECT id FROM projects`))
	if err != nil {
		s.log.Warn("detection policy: marker GC project scan failed", "err", err.Error())
		return
	}
	defer prows.Close()
	for prows.Next() {
		var id string
		if err := prows.Scan(&id); err != nil {
			s.log.Warn("detection policy: marker GC project row failed", "err", err.Error())
			return
		}
		live[id] = true
	}
	if err := prows.Err(); err != nil {
		s.log.Warn("detection policy: marker GC project scan failed", "err", err.Error())
		return
	}

	for _, prefix := range []string{detectionGenPrefix, seedMarkerPrefix} {
		upper := prefix + "\U0010FFFF" // above every valid rune: the half-open range's upper bound
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT name FROM settings WHERE name >= ? AND name < ?`), prefix, upper)
		if err != nil {
			s.log.Warn("detection policy: marker GC scan failed", "prefix", prefix, "err", err.Error())
			continue
		}
		var orphans []string
		var scanErr error // the step that ended the walk early: a failed scan never answers half a list
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				scanErr = err
				break
			}
			if !strings.HasPrefix(name, prefix) || markerProjectLive(name, prefix, live) {
				continue
			}
			orphans = append(orphans, name)
		}
		_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the prefix loop: a defer would stack one close per prefix until the function returns
		if err := rows.Err(); err != nil {
			scanErr = err
		}
		if scanErr != nil {
			// the scan's own posture (its query failure, above): the prefix is skipped whole this pass
			s.log.Warn("detection policy: marker GC scan failed", "prefix", prefix, "err", scanErr.Error())
			continue
		}
		for _, name := range orphans {
			if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
				`DELETE FROM settings WHERE name = ?`), name); err != nil {
				s.log.Warn("detection policy: marker GC delete failed", "name", name, "err", err.Error())
				continue
			}
			s.log.Info("detection policy: marker GC removed an orphaned project's marker", "name", name)
		}
	}
}

// markerProjectLive answers whether one marker name's project segment
// names a live project: ANY ':' cut-point whose left side is a live id
// keeps the marker (freeform ids make the true cut ambiguous — the
// conservative rule; only a name matching no live id at ANY cut-point
// is an orphan).
func markerProjectLive(name, prefix string, live map[string]bool) bool {
	rest := name[len(prefix):]
	for i := 0; i < len(rest); i++ {
		if rest[i] == ':' && live[rest[:i]] {
			return true
		}
	}
	return false
}
