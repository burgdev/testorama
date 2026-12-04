package triage

// custom_matcher.go — TIER-0: the customs pass (openspec
// add-custom-patterns, the owner's model verbatim: "If any custom
// patter matches on incoming thes this is used and has higher prio
// than the signature(s) ref.").
//
// The batch evaluates customs FIRST — before the legacy per-defect
// override tier, the fingerprint aliases and the computed ladder — and
// the WINNING custom (priority DESC, then created_at ASC, then id)
// routes the failure:
//
//   - standalone (no ref): the pattern-born defect answers by its
//     pattern-hash fingerprint; the match ATTACHES directly (the
//     pattern-born defect IS the signature) and the computed ladder is
//     suppressed;
//   - replace + auto_merge on: attaches to the target, computed
//     suppressed (today's override semantics);
//   - replace + auto_merge off: NOTHING attaches; the failure mints a
//     suggestion on the target (the confirm gate — "matches arrive as
//     SUGGESTIONS on the target"); computed suppressed;
//   - supplement + auto_merge on: BOTH — the computed ladder proceeds
//     untouched (its match link stays on the computed defect) and a
//     custom-KIND link lands on the target;
//   - supplement + auto_merge off: the computed ladder proceeds; the
//     custom's contribution is the suggestion on the target (no custom
//     link until a human confirms).
//
// Target state rules (the spec's fix 7): an INACTIVE target is skipped
// (activeDefectByIDTx's law — the next candidate may still serve); a
// target MERGED away was re-pointed to the survivor at merge time
// (defect_merge.go); a MUTED target still attaches (muting gates
// verdicts and queue noise, never the defect's history — the pinned
// mute law). A standalone whose pattern-born defect is gone (merged
// away without a re-point, voided) skips the same way.
//
// The per-batch cache (the consumer's overrideBatchCache) memoizes the
// compiled candidates per project: one load per project per BATCH, the
// same discipline the override tier carries; a pattern change lands
// mid-batch from the next batch (every save's own release pass heals
// anything it stranded).

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/burgdev/testorama/internal/ids"
)

// Pattern modes (the CHECK on custom_patterns.mode).
const (
	ModeReplace    = "replace"
	ModeSupplement = "supplement"
)

// Occurrence link kinds (migration 00056): automatic matching keeps
// choosing ONE match link per result (uq_occurrences_match); a human
// may add manual secondaries (evidence, survives re-triage); a
// supplement-mode custom writes its own custom-kind link.
const (
	LinkMatch  = "match"
	LinkManual = "manual"
	LinkCustom = "custom"
)

// patternFPType answers the pattern-born defect's fingerprint type:
// message if the message side carries the regex, else trace (the
// proposal's §4 column ruling — fp_type per the pattern's column).
func patternFPType(messageRe, traceRe string) string {
	if messageRe != "" {
		return FPTypeMessage
	}
	return "trace"
}

// patternFingerprintOf hashes a custom pattern's text into the
// pattern-born defect's fingerprint: domain-tagged ("cp\n") so a
// pattern hash can NEVER equal a computed signature hash (the
// empty-fingerprint proof's twin — the computed tiers hash normalized
// failure lines under their own tags; a regex text and a normalized
// message line cannot collide by construction).
func patternFingerprintOf(messageRe, traceRe string) string {
	return hashLinesTagged("cp\n"+patternFPType(messageRe, traceRe), messageRe, traceRe)
}

// patternSignatureOf builds the pattern-born defect's stored
// signature: the pattern's own lines — the ROUND-TRIP LAW (the editor
// treats a pattern-born defect's signature as the regex itself: the
// lines are the raw regex text, kept verbatim — never preNormalized,
// which would corrupt the regex's case and quotes). The API renders
// the pattern from the custom row; this signature is the transparent
// record of what the defect was born from.
func patternSignatureOf(messageRe, traceRe string) SignatureInfo {
	return SignatureInfo{Message: splitNonEmpty(messageRe), Trace: splitNonEmpty(traceRe)}
}

// customCandidate is one active pattern compiled for the tier-0 pass
// (the batch-cache unit). NO *Defect rides it — the fresh-read law
// (overrideCandidate's): the cache shares ids and compiled regexes
// only; the winning target is re-read by PK/fingerprint probe at the
// moment a matcher hits.
type customCandidate struct {
	id        string
	matcher   overrideMatcher // the same pair engine (empty side = wildcard, both empty never matches)
	target    string          // '' = standalone
	fpType    string          // standalone: the pattern-born defect's fingerprint type
	patternFp string          // standalone: the pattern hash probe key
	mode      string
	autoMerge bool
	// lifecycle (authored, accepted, auto_merged — the acting
	// lifecycles, openspec add-plugin-supplied-rules R-R1) and the
	// plugin's id for an auto_merged row ('' for a human's): the
	// disabled-plugin filter reads it once per load (R-R6).
	lifecycle string
	pluginID  string
}

// customDecision is tier-0's answer for one failure (nil = no custom
// matched; the ladder proceeds alone).
type customDecision struct {
	pattern *customCandidate
	target  *Defect
	// attachTo: tier-0 answers the attach outright (standalone, or
	// replace + auto_merge on) — the computed ladder is suppressed.
	attachTo *Defect
	// customLink: supplement + auto_merge on — the custom-KIND link
	// target (written by resolveMatchTx; the ladder still runs).
	customLink *Defect
	// suggestOn: auto_merge off — the suggestion candidate (the
	// confirm gate). Replace-mode also suppresses the ladder; supplement
	// lets the computed attach proceed.
	suggestOn *Defect
	// suppressComputed: replace semantics (or standalone).
	suppressComputed bool
}

// resolveOutcome is the full matching answer resolveMatchTx produces:
// the attach tier's defect plus the tier-0 extras (the custom-kind
// link target already written, and the confirm-gate suggestion
// candidate) the mint paths consume.
type resolveOutcome struct {
	attach *Defect // the match-link defect (tier-0 attach or the ladder's answer)
	// suggest: auto_merge off — the confirm gate's candidate (the
	// mint tier uses it instead of walking the suggest list; tier-0
	// outranks the ladder's routing hints). Carried for SUPPLEMENT
	// winners too (review fix 3): the target's suggestion mints even
	// when the computed ladder attaches — the off-cell's answer is
	// BOTH (computed match + suggestion on the target), not nothing.
	suggest *Defect
	// attachPattern: the tier-0 winner when IT routed the attach
	// (replace+on, standalone) — the match_count observability key and
	// the attach's evidence context (attachMatchTx's plan). NIL when
	// the ladder answered: the ladder's attach is not this pattern's
	// routing and must never bump its counter (review fix 8).
	attachPattern *customCandidate
	// linkPattern: the tier-0 winner whose custom-KIND evidence link
	// this resolution WROTE (supplement + auto_merge on) — the
	// observability bump already landed with it (attachCustomLinkTx's
	// wrote-gate); the pattern backfill counts its customLinks here.
	linkPattern *customCandidate
}

// customCandidatesTx loads the project's active customs compiled once,
// in tier-0 order (priority DESC, created_at ASC, id — deterministic
// ties). ovc non-nil: the consumer's per-batch cache serves them.
func (s *Service) customCandidatesTx(ctx context.Context, tx *sql.Tx, project string, ovc *overrideBatchCache) ([]customCandidate, error) {
	if ovc != nil {
		if cands, ok := ovc.snapshotCustoms(project); ok {
			return cands, nil
		}
		cands, err := s.loadCustomCandidatesTx(ctx, tx, project)
		if err != nil {
			return nil, err
		}
		ovc.storeCustoms(project, cands)
		return cands, nil
	}
	return s.loadCustomCandidatesTx(ctx, tx, project)
}

func (s *Service) loadCustomCandidatesTx(ctx context.Context, tx *sql.Tx, project string) ([]customCandidate, error) {
	s.overrideLoadCount.Add(1) // the per-batch cache's pinned contract: one load per project per batch
	// THE LOAD PREDICATE names the acting lifecycles (R-R1: a plugin's
	// proposal is inert — it matches nothing, attaches nothing, suggests
	// nothing — whether or not a writer forgot active = 0) and THE ORDER
	// BY leads with the priority fence (R-R5): human-authored rows
	// (authored, accepted) before every plugin-authored row, whatever the
	// priorities; then the tier-0 order (priority DESC, created_at ASC,
	// id — deterministic ties), which among a plugin's rows (every
	// priority 0, R-R9) is age, then id. The cap is a sort key, never a
	// stored number.
	rows, err := tx.QueryContext(ctx, s.db.Rebind(
		`SELECT id, message_re, trace_re, COALESCE(target_defect_id,''), mode, auto_merge, lifecycle, COALESCE(proposed_by,'')
		 FROM custom_patterns
		 WHERE project_id = ? AND active = 1 AND lifecycle IN ('authored','accepted','auto_merged')
		 ORDER BY CASE WHEN lifecycle IN ('authored','accepted') THEN 0 ELSE 1 END, priority DESC, created_at, id`), project)
	if err != nil {
		return nil, fmt.Errorf("load custom patterns: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []customCandidate
	for rows.Next() {
		var c customCandidate
		var messageRe, traceRe, proposedBy string
		var autoMerge int
		if err := rows.Scan(&c.id, &messageRe, &traceRe, &c.target, &c.mode, &autoMerge, &c.lifecycle, &proposedBy); err != nil {
			return nil, fmt.Errorf("scan custom pattern: %w", err)
		}
		// The pair engine compiles at load (an uncompilable stored
		// pattern matches nothing — the human edit is authoritative but
		// never a poison pill); matching runs compiled patterns only.
		c.matcher = compileOverridePair(messageRe, traceRe)
		c.autoMerge = autoMerge == 1
		if c.target == "" {
			c.fpType = patternFPType(messageRe, traceRe)
			c.patternFp = patternFingerprintOf(messageRe, traceRe)
		}
		c.pluginID = pluginIDOfActor(proposedBy)
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// THE DISABLED PLUGIN (R-R6): a plugin that is not RUNNING contributes
	// no candidate — an operator disable, an opened breaker, a stop, a
	// reload that removed the plugin: its rules go silent with it and
	// resume with it, no row changes. Read per auto_merged candidate at
	// each load (one load per project per batch) through the attached
	// host; with no host attached, plugins
	// are off and every plugin row is silent. The switch is still the one
	// durable control; this is the one that needs no one.
	h := s.pluginHostOf()
	kept := out[:0]
	for _, c := range out {
		if c.lifecycle == LifecycleAutoMerged && (h == nil || !h.IsPluginRunning(c.pluginID)) {
			continue
		}
		kept = append(kept, c)
	}
	return kept, nil
}

// customPassTx evaluates tier-0 for one failure: the first matching
// custom in order answers the decision. The halfway forms render ONCE
// per failure (the hot-path discipline).
func (s *Service) customPassTx(ctx context.Context, tx *sql.Tx, in matchInput, ovc *overrideBatchCache) (*customDecision, error) {
	cands, err := s.customCandidatesTx(ctx, tx, in.project, ovc)
	if err != nil {
		return nil, err
	}
	if len(cands) == 0 {
		return nil, nil
	}
	msgHalf, traceHalf := preNormalize(in.message), preNormalize(in.trace)
	for i := range cands {
		c := &cands[i]
		if !c.matcher.matches(msgHalf, traceHalf) {
			continue
		}
		var d *Defect
		if c.target == "" {
			// standalone: the pattern-born defect answers by its
			// pattern-hash fingerprint (match_source computed — the
			// gate never blocks it; only a replace custom's set does,
			// a human config question the registry refuses by design).
			d, err = s.patternBornDefectTx(ctx, tx, in.project, c.fpType, c.patternFp)
		} else {
			d, err = s.activeDefectByIDTx(ctx, tx, c.target)
		}
		if err != nil {
			return nil, err
		}
		if d == nil {
			continue // inactive/merged-away target: the next candidate may still serve
		}
		dec := &customDecision{pattern: c, target: d}
		switch {
		// a HUMAN's standalone (the create forces its flag on,
		// custom_patterns.go:256) attaches directly; an auto-merged
		// standalone is stored supplement + flag OFF (the gated cell,
		// openspec add-plugin-supplied-rules R-R4) and falls through to
		// the default branch: the computed ladder proceeds untouched and
		// the rule's contribution is a confirm-gate suggestion on its
		// pattern-born defect — it never attaches, never suppresses.
		case (c.target == "" && c.autoMerge) || (c.mode == ModeReplace && c.autoMerge):
			dec.attachTo, dec.suppressComputed = d, true
		case c.mode == ModeReplace: // auto_merge off: the confirm gate
			dec.suggestOn, dec.suppressComputed = d, true
		case c.autoMerge: // supplement + on: BOTH
			dec.customLink = d
		default: // supplement + off: computed proceeds, suggestion on the target
			dec.suggestOn = d
		}
		return dec, nil
	}
	return nil, nil
}

// hashLinesTagged is the pattern hash's domain-separated hasher (the
// fingerprint family's shared discipline: every hash names its
// formula in a leading tag so two formulas can never collide).
func hashLinesTagged(tag, messageRe, traceRe string) string {
	h := sha256.New()
	h.Write([]byte(tag))
	h.Write([]byte("\n"))
	h.Write([]byte(messageRe))
	h.Write([]byte("\x00"))
	h.Write([]byte(traceRe))
	return hex.EncodeToString(h.Sum(nil))
}

// splitNonEmpty splits a regex text into its non-empty lines (the
// pattern signature's transparent record).
func splitNonEmpty(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

// patternBornDefectTx probes the standalone custom's pattern-born
// defect by its (fp_type, pattern hash) key — one indexed read, active
// states only. DETERMINISTIC (review fix 7): the state rank then age,
// the same order every sibling probe carries — a database that
// somehow holds two defects on the same hash answers the same one on
// every call instead of flipping between them.
func (s *Service) patternBornDefectTx(ctx context.Context, tx *sql.Tx, project, fpType, fingerprint string) (*Defect, error) {
	// compile-time constant column/state lists; values parameterized (?)
	// nosemgrep: go-sql-string-concat
	row := tx.QueryRowContext(ctx, s.db.Rebind(`SELECT `+defectCols+` FROM defects
		 WHERE project_id = ? AND fingerprint = ? AND fp_type = ? AND state IN `+activeDefectStates+`
		 ORDER BY CASE state WHEN 'known' THEN 0 WHEN 'new' THEN 1 WHEN 'fixed' THEN 2 ELSE 3 END, created_at, id
		 LIMIT 1`),
		project, fingerprint, fpType)
	d, err := scanDefect(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load pattern-born defect: %w", err)
	}
	return d, nil
}

// patternBornDefectAnyStateTx is the create path's reuse probe (review
// fix 7): the pattern hash's defect in ANY state — a deleted custom's
// survivor (the standalone-clear ruling keeps it alive) or a voided
// one (the create REACTIVATES it). Same deterministic order as the
// active-states twin.
func (s *Service) patternBornDefectAnyStateTx(ctx context.Context, tx *sql.Tx, project, fpType, fingerprint string) (*Defect, error) {
	// compile-time constant column/state lists; values parameterized (?)
	// nosemgrep: go-sql-string-concat
	row := tx.QueryRowContext(ctx, s.db.Rebind(`SELECT `+defectCols+` FROM defects
		 WHERE project_id = ? AND fingerprint = ? AND fp_type = ?
		 ORDER BY CASE state WHEN 'known' THEN 0 WHEN 'new' THEN 1 WHEN 'fixed' THEN 2 ELSE 3 END, created_at, id
		 LIMIT 1`),
		project, fingerprint, fpType)
	d, err := scanDefect(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load pattern-born defect (any state): %w", err)
	}
	return d, nil
}

// resolveMatchTx is the ONE resolution engine's full answer (the tier-0
// extras ride beside the attach): matchResultTx and MatchFailureTx
// consume it; every other caller keeps resolveAttachTx (the attach-only
// projection). The custom-kind link for a supplement winner is WRITTEN
// here, inside the caller's transaction — the link is correct routing
// regardless of what the caller does with the attach (the retriage and
// backfill passes re-resolve speculatively; an idempotent evidence row
// is exactly what convergence means for supplements).
func (s *Service) resolveMatchTx(ctx context.Context, tx *sql.Tx, in matchInput, cfg FingerprintConfig, ovc *overrideBatchCache) (resolveOutcome, error) {
	var ro resolveOutcome
	cd, err := s.customPassTx(ctx, tx, in, ovc)
	if err != nil {
		return ro, err
	}
	if cd != nil {
		switch {
		case cd.attachTo != nil:
			// match_count observability rides the WRITE now (review fix
			// 8): attachMatchTx bumps only when the match link actually
			// lands — a skipped attach (a foreign holder the live path
			// respects) never counts, so nothing bumps here.
			ro.attach = cd.attachTo
			ro.attachPattern = cd.pattern
			return ro, nil
		case cd.suppressComputed:
			// replace + auto_merge off: nothing attaches; the mint tier
			// gets the target as its candidate (matchResultTx).
			ro.suggest = cd.suggestOn
			return ro, nil
		default:
			// supplement: the custom link lands now (idempotent, bump
			// on write); the ladder proceeds below untouched. auto_merge
			// off carries the confirm gate BESIDE the ladder (review fix
			// 3): ro.suggest rides even when the ladder attaches — the
			// mint fires from matchResultTx on BOTH branches.
			if cd.customLink != nil {
				wrote, werr := s.attachCustomLinkTx(ctx, tx, cd.customLink, in, cd.pattern.id)
				if werr != nil {
					return ro, werr
				}
				if wrote {
					ro.linkPattern = cd.pattern
				}
			}
			ro.suggest = cd.suggestOn
		}
	}
	ro.attach, err = s.ladderResolveTx(ctx, tx, in, cfg, ovc)
	return ro, err
}

// ladderResolveTx is the post-customs ladder (the fingerprint aliases,
// then the computed fingerprint) — the legacy per-defect override tier
// RETIRED with the override columns (00057 turned every override
// defect into a tier-0 custom): tier-0 IS the override tier now.
//
// THE ASYNC READ (add-async-detector-substrate — the substrate's core
// fix): an async-placement type's hash comes from the GEN-AWARE STORED
// FACT (asyncStoredFactTx), never FingerprintOfType's "" — an async
// primary with a stored fact ATTACHES (the green path that never
// existed; the alias/defect probes used to run with an empty hash and
// miss). The classifier (matchTypeForInput's table) branches:
//
//   - TRANSIENT cause, fact present  ⇒ probe under (async type, stored
//     hash) — attach as usual.
//   - TRANSIENT cause, fact absent   ⇒ NO attach — the PARK row inserts
//     in this same tx (parkResultTx, insert-only — first sighting) and
//     the suggestion tiers mint under the DECLARED FALLBACK's identity
//     ("the result parks (suggestions only)"). With the park window
//     off (triage.async_park_max_ms = 0) the transient cause resolves
//     as the deterministic path does — immediate fallback, no park.
//   - DETERMINISTIC cause             ⇒ the declared builtin fallback
//     resolves IMMEDIATELY (probe under the fallback's computed hash;
//     the mint under it writes defects born match_source='fallback').
//     NEVER an hour of park for a cause that cannot heal.
func (s *Service) ladderResolveTx(ctx context.Context, tx *sql.Tx, in matchInput, cfg FingerprintConfig, ovc *overrideBatchCache) (*Defect, error) {
	sel := cfg.MatchType
	if s.detectors.AsyncSelection(sel) && in.asyncTypes {
		scope, err := projectScopeTx(ctx, tx, s.db.Rebind, in.project)
		if err != nil {
			scope = projectScope{}
		}
		cl := s.classifyAsyncSelection(ctx, tx, scope.org, cfg, in, sel)
		if cl.classified() {
			if !cl.deterministic {
				hash := s.asyncStoredFactTx(ctx, tx, in.project, in.resultID, sel)
				if hash == "" {
					if s.cfg.AsyncParkMaxMs > 0 {
						// the park: same tx, insert-only, first sighting — the
						// mint tiers run under the fallback identity
						if perr := s.parkResultTx(ctx, tx, in, sel, cl.cause); perr != nil {
							return nil, perr
						}
						return nil, nil // no attach while parked (suggestions only)
					}
					// 0 = park off: the transient cause resolves as the
					// deterministic path does — immediate fallback (probe
					// under the fallback's computed hash; attach allowed)
					fpType := fallbackTypeFor(cfg, in.status)
					fp := FingerprintOfType(cfg, s.detectors, fpType, in.stableKey, in.status, in.message, in.trace)
					d, aerr := s.aliasDefectByFingerprintTx(ctx, tx, in.project, fpType, fp)
					if aerr != nil {
						return nil, aerr
					}
					if d != nil {
						return d, nil
					}
					return s.activeDefectByFingerprintTx(ctx, tx, in.project, fpType, fp)
				}
				if d, aerr := s.aliasDefectByFingerprintTx(ctx, tx, in.project, sel, hash); aerr != nil {
					return nil, aerr
				} else if d != nil {
					return d, nil
				}
				return s.activeDefectByFingerprintTx(ctx, tx, in.project, sel, hash)
			}
			// deterministic: the declared fallback resolves immediately
			fpType := fallbackTypeFor(cfg, in.status)
			fp := FingerprintOfType(cfg, s.detectors, fpType, in.stableKey, in.status, in.message, in.trace)
			if d, aerr := s.aliasDefectByFingerprintTx(ctx, tx, in.project, fpType, fp); aerr != nil {
				return nil, aerr
			} else if d != nil {
				return d, nil
			}
			return s.activeDefectByFingerprintTx(ctx, tx, in.project, fpType, fp)
		}
	}
	fpType := s.matchTypeForInput(ctx, tx, cfg, in)
	fp := FingerprintOfType(cfg, s.detectors, fpType, in.stableKey, in.status, in.message, in.trace)
	if d, err := s.aliasDefectByFingerprintTx(ctx, tx, in.project, fpType, fp); err != nil {
		return nil, err
	} else if d != nil {
		return d, nil
	}
	return s.activeDefectByFingerprintTx(ctx, tx, in.project, fpType, fp)
}

// occurrencePairIsMatchTx answers whether the (defect, result) pair
// already holds its match link (attachTx's wrote-gate twin — the
// observability bump's distinct-result gate).
func (s *Service) occurrencePairIsMatchTx(ctx context.Context, tx *sql.Tx, defectID, resultID string) bool {
	var one int
	if err := tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT 1 FROM defect_occurrences WHERE defect_id = ? AND result_id = ? AND link_kind = 'match'`),
		defectID, resultID).Scan(&one); err != nil {
		return false
	}
	return true
}

// bumpPatternMatchTx records one routed link on the pattern row
// (match_count + last_matched_at — the observability pair).
func (s *Service) bumpPatternMatchTx(ctx context.Context, tx *sql.Tx, patternID string) error {
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE custom_patterns SET match_count = match_count + 1, last_matched_at = ? WHERE id = ?`),
		nowMillis(), patternID); err != nil {
		return fmt.Errorf("bump pattern match count: %w", err)
	}
	return nil
}

// attachCustomLinkTx writes one supplement custom's evidence link
// (kind 'custom'): idempotent on the (defect, result) PK — an existing
// match row for the pair subsumes it (the caller skips the same-defect
// case; a stale manual row keeps its kind, the evidence stands), a
// replay writes nothing. NO occurrence counter bump (custom links are
// evidence, not occurrences), NO first-match stamp (the frozen-snapshot
// law), NO reopen (evidence is not recurrence). Reports whether it
// wrote (the match_count gate).
func (s *Service) attachCustomLinkTx(ctx context.Context, tx *sql.Tx, d *Defect, in matchInput, patternID string) (bool, error) {
	res, err := tx.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at, link_kind)
		 VALUES (?, ?, ?, ?, ?, ?, 'custom')
		 ON CONFLICT (defect_id, result_id) DO NOTHING`),
		d.ID, in.resultID, in.project, in.caseID, in.testRunID, nowMillis())
	if err != nil {
		return false, fmt.Errorf("attach custom link: %w", err)
	}
	wrote := false
	if n, _ := res.RowsAffected(); n > 0 {
		wrote = true
		if err := s.bumpPatternMatchTx(ctx, tx, patternID); err != nil {
			return false, err
		}
	}
	return wrote, nil
}

// writeManualLinkTx is the manual secondary's write core (POST
// /results/{id}/defects): kind 'manual', idempotent on the PK. The
// case link rides it (the defect's linked set gains the case — the
// evidence surface the case view reads). No counters, no stamp, no
// reopen — the same evidence laws the custom link carries.
func (s *Service) writeManualLinkTx(ctx context.Context, tx *sql.Tx, seq *ids.EventSequencer, d *Defect, in matchInput, actor string) (bool, error) {
	res, err := tx.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at, link_kind)
		 VALUES (?, ?, ?, ?, ?, ?, 'manual')
		 ON CONFLICT (defect_id, result_id) DO NOTHING`),
		d.ID, in.resultID, in.project, in.caseID, in.testRunID, nowMillis())
	if err != nil {
		return false, fmt.Errorf("attach manual link: %w", err)
	}
	wrote := false
	if n, _ := res.RowsAffected(); n > 0 {
		wrote = true
		if err := s.linkCaseTx(ctx, tx, seq, in.project, d.ID, in.caseID, actor); err != nil {
			return false, err
		}
	}
	return wrote, nil
}
