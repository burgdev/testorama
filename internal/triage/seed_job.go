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
// raw policy rows and re-scans the project list only when the hash
// moves (idle deployments pay four indexed probes per sweep). A unit
// is pending when the project's effective policy enables an async
// type whose seeding marker is absent (a fresh enable) or whose
// recorded config hash no longer matches (a generation activation —
// an x-identity knob changed the detector's config; the generation
// marker bumps and the window re-derives under the new config, the
// recompute precedent).
//
// Slice-2 boundary, stated: facts are FROZEN at first write (the
// flip law), so a generation's re-derivation inserts only where no
// row exists — the per-fact fp_gen re-key is the plugin/JS slices'
// machinery (the umbrella's fix 3). A producer that is not yet
// attached answers nothing; the pass completes empty and re-triggers
// on the next policy/config change (the systematic gap-filler is the
// missing-facts sweep, a named later slice).

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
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
// tick — below the consumer's poll cadence by construction. Errors
// are the caller's to log (a failing unit stays pending; the next
// sweep retries it).
func (s *Service) seedSweepTick(ctx context.Context) error {
	s.detectionMarkerGC(ctx) // housekeeping: cadence-gated, errors only warn
	if err := s.seedDiscover(ctx); err != nil {
		return err
	}
	unit, ok := s.seedNextUnit()
	if !ok {
		return nil
	}
	return s.seedUnit(ctx, unit.project, unit.fpType)
}

// seedDiscover re-scans the project list when the four planes' raw
// policy rows changed since the last scan (or on the first tick) and
// rebuilds the pending queue.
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
// settings table the instance row). Idle deployments: four indexed
// probes.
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
	var projects []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		projects = append(projects, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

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
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// seedWantedConfig answers the seed config hash + raw bytes for one
// type: its OWNING detector's effective config (absent = ""). Types
// without a registered owner (a plugin hook's types) carry no config.
func (s *Service) seedWantedConfig(_ context.Context, _ string, fpType string, cfg FingerprintConfig) (hash string, raw json.RawMessage) {
	d, ok := s.detectors.DetectorOfType(fpType)
	if !ok {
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

// bumpGenerationFromMarker records the identity-knob generation bump
// when the recorded config and the effective one differ ON AN
// ANNOTATED KNOB (non-identity config drift re-seeds but never bumps).
func (s *Service) bumpGenerationFromMarker(ctx context.Context, project, fpType string, marker seedMarker, newRaw json.RawMessage) {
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
func (s *Service) seedUnit(ctx context.Context, project, fpType string) error {
	windowStart := nowMillis() - int64(SeedWindowDays)*24*time.Hour.Milliseconds()
	var lastAt int64 = (1 << 62)
	var lastRid string
	seeded := int64(0)
	scanned := int64(0)
	chunk := SeedChunk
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
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT r.id, r.status, r.message, r.trace, COALESCE(r.stable_key,''), r.created_at
			 FROM test_results r
			 WHERE r.project_id = ? AND r.status IN ('failed','broken') AND r.hidden = 0
			   AND r.created_at > ?
			   AND NOT EXISTS (SELECT 1 FROM result_fingerprints f WHERE f.result_id = r.id AND f.fp_type = ?)
			   AND (r.created_at < ? OR (r.created_at = ? AND r.id < ?))
			 ORDER BY r.created_at DESC, r.id DESC
			 LIMIT ?`),
			project, windowStart, fpType, lastAt, lastAt, lastRid, chunk)
		if err != nil {
			return fmt.Errorf("seed scan %s/%s: %w", project, fpType, err)
		}
		type factRow = seedFactRow
		var batch []factRow
		for rows.Next() {
			var fr factRow
			if err := rows.Scan(&fr.id, &fr.status, &fr.message, &fr.trace, &fr.stableKey, &fr.createdAt); err != nil {
				rows.Close()
				return fmt.Errorf("seed scan row: %w", err)
			}
			batch = append(batch, fr)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return fmt.Errorf("seed scan rows: %w", err)
		}
		rows.Close()
		if len(batch) == 0 {
			break
		}
		n, err := s.seedChunk(ctx, project, fpType, batch)
		if err != nil {
			return err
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
	marker := seedMarker{ConfigHash: hash, CompletedAt: nowMillis(), Seeded: seeded, Scanned: scanned, Config: cfgStr}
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

// seedChunk computes and stores one chunk's facts. The producer is
// the type's owner: an ACTIVE WINDOW computes from text (the
// fingerprint detector's formula — the sync placement, stored
// directly: StorePluginFacts gates on the async family); a REGISTERED
// async detector answers through its Detect (config inline — the
// policy's per-detector settings); an unregistered plugin type
// answers through the hook (the consumer's batched pre-pass
// machinery, StorePluginFacts re-gating on the project's effective
// enabled list).
func (s *Service) seedChunk(ctx context.Context, project, fpType string, batch []seedFactRow) (int64, error) {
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
	if d, ok := s.detectors.DetectorOfType(fpType); ok && d.Placement() == PlacementAsync {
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
	for prows.Next() {
		var id string
		if err := prows.Scan(&id); err != nil {
			prows.Close()
			s.log.Warn("detection policy: marker GC project row failed", "err", err.Error())
			return
		}
		live[id] = true
	}
	if err := prows.Err(); err != nil {
		prows.Close()
		s.log.Warn("detection policy: marker GC project scan failed", "err", err.Error())
		return
	}
	prows.Close()

	for _, prefix := range []string{detectionGenPrefix, seedMarkerPrefix} {
		upper := prefix + "\U0010FFFF" // above every valid rune: the half-open range's upper bound
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT name FROM settings WHERE name >= ? AND name < ?`), prefix, upper)
		if err != nil {
			s.log.Warn("detection policy: marker GC scan failed", "prefix", prefix, "err", err.Error())
			continue
		}
		var orphans []string
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				break
			}
			if !strings.HasPrefix(name, prefix) || markerProjectLive(name, prefix, live) {
				continue
			}
			orphans = append(orphans, name)
		}
		_ = rows.Close()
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
