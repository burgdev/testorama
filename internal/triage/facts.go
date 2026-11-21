package triage

// facts.go — the typed fingerprint FACTS layer (openspec
// add-fingerprint-types): result_fingerprints rows, one (fp_type, hash)
// pair per registered type per FAILING result, seeded at ingest in the
// result's own transaction and healed idempotently by the async
// consumer. The raw signature stays the source of truth; these rows
// are the point-lookup form the registry claims, the alternate-anchor
// query and the plugin storage all read.
//
// The millions bar: N rows per failure bounded by the registered types
// (the builtin four always; plugin types only when the project's
// policy gates them on) — passing results never touch this table, and
// retention rides the results (ON DELETE CASCADE; no facts-specific GC
// exists or is wanted).

import (
	"context"
	"database/sql"
	"fmt"
)

// FactSeedInput is one failing result's text — everything the builtin
// hash formulas need (the ingest stamp and the consumer's heal pass
// both fill it from the row they already hold).
type FactSeedInput struct {
	ProjectID string
	ResultID  string
	Status    string
	Message   string
	Trace     string
	StableKey string
}

// SeedResultFingerprintsTx writes the builtin typed facts of one
// failing result inside the CALLER'S transaction (the ingest stamp runs
// it in the same tx as the result INSERT — the facts are part of the
// insert, like message_key; the consumer's heal pass runs it in its own
// tx). Idempotent by the (result_id, fp_type) PK: a replayed ingest or
// a re-polled event writes nothing. Rows already present are NEVER
// rewritten — facts are frozen at ingest (the flip law: storage never
// changes after the write).
func (s *Service) SeedResultFingerprintsTx(ctx context.Context, tx *sql.Tx, in FactSeedInput) error {
	facts := TypedFingerprints(s.cfg.Fingerprint, in.StableKey, in.Status, in.Message, in.Trace)
	now := nowMillis()
	for _, f := range facts {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO result_fingerprints (result_id, org_id, project_id, fp_type, hash, created_at)
			 VALUES (?, (SELECT COALESCE(org_id,'org_00000000000000000000000001') FROM test_results WHERE id = ?), ?, ?, ?, ?)
			 ON CONFLICT (result_id, fp_type) DO NOTHING`),
			in.ResultID, in.ResultID, in.ProjectID, f.Type, f.Hash, now); err != nil {
			return fmt.Errorf("seed result fingerprint %s [%s]: %w", in.ResultID, f.Type, err)
		}
	}
	return nil
}

// fpQuerier lives in fpolicy.go (the settings-read seam); facts.go
// reuses it for row reads through the wider factsQuerier (Query +
// QueryRow — both *sql.Tx and the pools satisfy it).
type factsQuerier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// resultFactsTx loads one result's stored facts (a single point read on
// the PK — the claims writer and the alternate-anchor query's input).
// Works on both *sql.Tx and the read pool through the same seam.
func resultFactsTx(ctx context.Context, q factsQuerier, rebind func(string) string, resultID string) ([]TypedFingerprint, error) {
	rows, err := q.QueryContext(ctx, rebind(
		`SELECT fp_type, hash FROM result_fingerprints WHERE result_id = ? ORDER BY fp_type`), resultID)
	if err != nil {
		return nil, fmt.Errorf("load result fingerprints %s: %w", resultID, err)
	}
	defer func() { _ = rows.Close() }()
	out := []TypedFingerprint{}
	for rows.Next() {
		var f TypedFingerprint
		if err := rows.Scan(&f.Type, &f.Hash); err != nil {
			return nil, fmt.Errorf("scan result fingerprint: %w", err)
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// resultFactsMissingTx answers whether a result carries NO facts rows
// (the consumer's heal check: one indexed EXISTS probe, never a count).
func resultFactsMissingTx(ctx context.Context, q factsQuerier, rebind func(string) string, resultID string) (bool, error) {
	var one int
	err := q.QueryRowContext(ctx, rebind(
		`SELECT 1 FROM result_fingerprints WHERE result_id = ? LIMIT 1`), resultID).Scan(&one)
	if err == sql.ErrNoRows {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("probe result fingerprints %s: %w", resultID, err)
	}
	return false, nil
}

// shapesOfResultTx answers one result's typed shape identities for
// claim release/probe paths: the STORED facts when they exist (the
// complete truth — plugin types included), else the computed builtins
// (a legacy result that predates the facts table; its plugin types
// never existed, so the builtins are the whole shape).
func (s *Service) shapesOfResultTx(ctx context.Context, q factsQuerier, rebind func(string) string, cfg FingerprintConfig, in matchInput) []fpShape {
	facts, err := resultFactsTx(ctx, q, rebind, in.resultID)
	if err != nil {
		return nil // a read failure must not fail the caller's release; the typed claims stay
	}
	if len(facts) == 0 {
		out := make([]fpShape, 0, len(BuiltinFingerprintTypes))
		for _, f := range TypedFingerprints(cfg, in.stableKey, in.status, in.message, in.trace) {
			out = append(out, fpShape{fpType: f.Type, hash: f.Hash})
		}
		return out
	}
	out := make([]fpShape, 0, len(facts))
	for _, f := range facts {
		out = append(out, fpShape{fpType: f.Type, hash: f.Hash})
	}
	return out
}

// SeedFingerprintsIfMissing heals one result's builtin facts when absent
// (the consumer's pre-match step: results ingested before this change,
// or with the ingest stamp unwired, get their facts before matching
// runs — claims-for-every-type then covers them too). One tx per call,
// idempotent, and a no-op probe on the happy path.
func (s *Service) SeedFingerprintsIfMissing(ctx context.Context, in FactSeedInput) error {
	missing, err := resultFactsMissingTx(ctx, s.db.Read, s.db.Rebind, in.ResultID)
	if err != nil {
		return err
	}
	if !missing {
		return nil
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.SeedResultFingerprintsTx(ctx, tx, in); err != nil {
		return err
	}
	return tx.Commit()
}

// confirmedShapes builds the members pass's attach key set for one
// confirmed suggestion: the row's own (type, hash) plus EVERY stored
// type's hash of the seed result (the X7 enrichment — the N-1
// historical members of the shape probe their own generation's hash,
// whatever the project currently selects).
func (s *Service) confirmedShapes(ctx context.Context, project, resultID, fpType, fingerprint, defectID string) map[fpShape]string {
	out := map[fpShape]string{}
	if fingerprint != "" {
		out[fpShape{fpType: fpTypeOrTop(fpType), hash: fingerprint}] = defectID
	}
	if resultID != "" {
		if facts, err := resultFactsTx(ctx, s.db.Read, s.db.Rebind, resultID); err == nil {
			for _, f := range facts {
				if f.Hash != "" {
					out[fpShape{fpType: f.Type, hash: f.Hash}] = defectID
				}
			}
		}
	}
	return out
}

// StorePluginFacts writes ONE hook answer's plugin-typed facts (the
// async consumer's post-hook step, its own transaction — never the
// ingest tx). Only types the project's policy gated on are stored (the
// settings gate; builtin or malformed type names from a hook are
// ignored — a plugin may name shapes, never the builtin vocabulary),
// and existing rows are never rewritten (facts are frozen at first
// write; a plugin version change re-keys through its own type name).
// Answers how many rows landed (the report/log surface).
func (s *Service) StorePluginFacts(ctx context.Context, project string, facts []ResultTypedFingerprints) (int, error) {
	stored := 0
	if len(facts) == 0 {
		return 0, nil
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	now := nowMillis()
	// The settings gate, resolved ONCE per call (a call is one batch's
	// hook answer for one project): only gated-on plugin types store.
	enabled := map[string]bool{}
	for _, t := range s.fpCfgFor(ctx, s.db.Read, project).PluginTypes {
		enabled[t] = true
	}
	if len(enabled) == 0 {
		return 0, nil
	}
	for _, rf := range facts {
		for _, f := range rf.Facts {
			if !IsPluginFingerprintType(f.Type) || !enabled[f.Type] {
				continue
			}
			if f.Hash == "" {
				continue
			}
			res, err := tx.ExecContext(ctx, s.db.Rebind(
				`INSERT INTO result_fingerprints (result_id, org_id, project_id, fp_type, hash, created_at)
				 VALUES (?, (SELECT COALESCE(org_id,'org_00000000000000000000000001') FROM test_results WHERE id = ?), ?, ?, ?, ?)
				 ON CONFLICT (result_id, fp_type) DO NOTHING`),
				rf.ResultID, rf.ResultID, project, f.Type, f.Hash, now)
			if err != nil {
				return 0, fmt.Errorf("store plugin fingerprint %s [%s]: %w", rf.ResultID, f.Type, err)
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

// ResultTypedFingerprints is one hook answer: a result plus its
// plugin-typed facts.
type ResultTypedFingerprints struct {
	ResultID string             `json:"resultId"`
	Facts    []TypedFingerprint `json:"facts"`
}
