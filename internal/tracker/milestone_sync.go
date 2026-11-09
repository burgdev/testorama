// The one-way milestone pull (openspec add-analytics-foundations,
// section 5 / OPINION.md Part 2 "External PM systems: one-way pull,
// link, don't own"): a settings-gated periodic pass that walks every
// project whose `milestones.tracker_pull` setting names a tracker def,
// pulls that def's milestone list (GitHub milestones / Jira project
// versions — Client.ListMilestones), and upserts origin=tracker
// milestone entities matched by name or alias.
//
// The hybrid source-rules law (section 1) carries over verbatim:
//
//   - NEVER clobber origin=human rows: a manual-origin milestone the
//     name resolves to is skipped untouched (the operator owns it);
//   - an ingest-origin row with the same name is ADOPTED (origin flips
//     to 'tracker') — the very common "CI uploaded milestone names
//     before the pull was configured" case must not stay permanently
//     ungoverned; ingest entities are machine-minted, not human truth;
//   - NEVER delete: a milestone that left the tracker's list stays
//     (retention is Testorama's own decision, never the tracker's);
//   - strictly ONE-WAY: the only verbs the pull issues are the
//     ListMilestones GETs — Testorama never writes back to the tracker.
//
// Status follows the tracker (Jira released→released, archived→archived,
// GitHub closed→released) with the section-2 freeze law honored inside
// the same transaction: ENTERING the frozen set force-stamps the final
// verdict; leaving it re-enables the live fill (the same transitions
// UpdateMilestone performs).
//
// The pass is scheduled through the spec-09 job registry
// ("milestone-pull"; internal/server/jobs.go registers it with the
// analytics-rollup shape) and is idempotent — an unchanged tracker list
// writes nothing.
package tracker

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/model"
)

// Registry name of the periodic pull job.
const JobMilestonePull = "milestone-pull"

// MilestonePullSetting is the project_settings key that gates the pull:
// its value names the tracker def to pull milestones from ("jira-main").
// Absent, empty or "off" = the project pulls nothing (the default).
const MilestonePullSetting = "milestones.tracker_pull"

// DefaultMilestonePullInterval is the pull cadence: PM milestones are
// low-churn (a handful per quarter), so 6h keeps readiness surfaces
// fresh without leaning on the tracker.
const DefaultMilestonePullInterval = 6 * time.Hour

// milestonePullEnv is the interval override ("0" disables the in-process
// schedule — the CLI one-shot stays first-class, the spec-09 pattern).
const milestonePullEnv = "TESTORAMA_MILESTONE_PULL_INTERVAL"

// pulledMilestoneIDPrefix is the milestones id grammar (mst_ + ULID
// body; the derivation engine's rule — mirrored here because the
// constant in internal/db is unexported).
const pulledMilestoneIDPrefix = "mst_"

// MilestonePullIntervalFromEnv resolves TESTORAMA_MILESTONE_PULL_INTERVAL
// (Go duration, default 6h; "0" = no in-process schedule).
func MilestonePullIntervalFromEnv(getenv func(string) string) (time.Duration, error) {
	v := ""
	if getenv != nil {
		v = strings.TrimSpace(getenv(milestonePullEnv))
	} else {
		v = strings.TrimSpace(os.Getenv(milestonePullEnv))
	}
	if v == "" {
		return DefaultMilestonePullInterval, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d < 0 {
		return 0, fmt.Errorf("tracker: %s must be a non-negative duration, got %q", milestonePullEnv, v)
	}
	return d, nil
}

// MilestonePullSummary is one pass's report (job.finished payload).
type MilestonePullSummary struct {
	ProjectsConfigured int64    `json:"projects_configured"` // projects with a pull setting
	TrackersPulled     int64    `json:"trackers_pulled"`     // successful def pulls
	MilestonesSeen     int64    `json:"milestones_seen"`     // remote rows walked
	Created            int64    `json:"created"`             // new origin=tracker rows
	Adopted            int64    `json:"adopted"`             // ingest rows taken into tracker governance
	Updated            int64    `json:"updated"`             // tracker rows whose fields changed
	Frozen             int64    `json:"frozen"`              // ENTERING released/archived (verdict stamped)
	SkippedHuman       int64    `json:"skipped_human"`       // manual-origin rows left untouched
	Errors             []string `json:"errors,omitempty"`    // per-project/tracker failures (pass continues)
}

// Report renders the summary for the audit row / job payload.
func (s *MilestonePullSummary) Report() map[string]any {
	out := map[string]any{
		"projects_configured": s.ProjectsConfigured, "trackers_pulled": s.TrackersPulled,
		"milestones_seen": s.MilestonesSeen, "created": s.Created, "adopted": s.Adopted,
		"updated": s.Updated, "frozen": s.Frozen, "skipped_human": s.SkippedHuman,
	}
	if len(s.Errors) > 0 {
		out["errors"] = s.Errors
	}
	return out
}

// maxPullErrors bounds the summary's error list (the log carries the
// rest; a broken multi-project world must not balloon the job row).
const maxPullErrors = 20

// noteErr records one non-fatal failure: logged now, kept in the
// summary for the job row, and the pass moves on.
func (p *Plane) noteErr(sum *MilestonePullSummary, format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	p.log.Error("milestone pull: " + msg)
	if len(sum.Errors) < maxPullErrors {
		sum.Errors = append(sum.Errors, msg)
	} else if len(sum.Errors) == maxPullErrors {
		sum.Errors = append(sum.Errors, "…more errors suppressed (see logs)")
	}
}

// RunMilestonePull runs one pass over every gated project. Per-project
// and per-tracker failures are recorded in the summary and never stop
// the walk (visible job status, retried next tick); the pass itself
// errors only when the project walk cannot run (DB down).
func (p *Plane) RunMilestonePull(ctx context.Context) (*MilestonePullSummary, error) {
	sum := &MilestonePullSummary{}
	rows, err := p.db.Read.QueryContext(ctx, p.db.Rebind(`
		SELECT pr.id, pr.org_id, s.value
		FROM projects pr
		JOIN project_settings s ON s.project_id = pr.id AND s.key = ?
		WHERE pr.kind = 'real'
		ORDER BY pr.id`), MilestonePullSetting)
	if err != nil {
		return nil, fmt.Errorf("milestone pull: project walk: %w", err)
	}
	defer func() { _ = rows.Close() }()
	type gated struct{ project, org, tracker string }
	var gatedProjects []gated
	for rows.Next() {
		var project, org, raw string
		if err := rows.Scan(&project, &org, &raw); err != nil {
			return nil, fmt.Errorf("milestone pull: project walk: %w", err)
		}
		name := strings.Trim(strings.TrimSpace(raw), `"`) // settings values are JSON strings
		if name == "" || strings.EqualFold(name, "off") {
			continue
		}
		gatedProjects = append(gatedProjects, gated{project: project, org: org, tracker: name})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("milestone pull: project walk: %w", err)
	}

	now := nowFunc().UnixMilli()
	for _, g := range gatedProjects {
		sum.ProjectsConfigured++
		defs, err := p.store.EffectiveFor(ctx, g.org, g.project)
		if err != nil {
			p.noteErr(sum, "project %s: tracker resolution failed: %v", g.project, err)
			continue
		}
		def := findDef(defs, g.tracker)
		if def == nil {
			p.noteErr(sum, "project %s: tracker %q not found, disabled or not applicable", g.project, g.tracker)
			continue
		}
		if def.Type != TypeGitHub && def.Type != TypeJira {
			p.noteErr(sum, "project %s: tracker %q (type %s) has no milestone pull", g.project, g.tracker, def.Type)
			continue
		}
		remote, err := p.clientFor(def).ListMilestones(ctx)
		if err != nil {
			p.noteErr(sum, "project %s: tracker %s: %v", g.project, g.tracker, err)
			continue
		}
		sum.TrackersPulled++
		// The ceiling is honest, never silent: at/over the cap the tail is
		// not pulled and the job row + log say so.
		if len(remote) >= milestonesTotalCap {
			p.noteErr(sum, "project %s: tracker %s: list reached the %d-milestone ceiling; milestones beyond it are not pulled",
				g.project, g.tracker, milestonesTotalCap)
			remote = remote[:milestonesTotalCap]
		}
		// Claim discipline (the merge case: remote "v1.0" and "v1.0.0" both
		// resolve to ONE local row via alias): one remote claims a row per
		// pass — the exact-name remote wins over an alias claimant, else the
		// first claimant — so the row never flip-flops (status, ref, freeze
		// stamps) between two remotes on every pass.
		claim := &pullClaims{remoteNames: make(map[string]bool, len(remote)), claimed: make(map[string]string, len(remote))}
		for _, rm := range remote {
			claim.remoteNames[rm.Name] = true
		}
		for _, rm := range remote {
			sum.MilestonesSeen++
			if err := p.upsertPulledMilestone(ctx, g.org, g.project, def, rm, now, sum, claim); err != nil {
				p.noteErr(sum, "project %s: milestone %q: %v", g.project, rm.Name, err)
			}
		}
	}
	return sum, nil
}

// findDef answers the named enabled def (nil when absent).
func findDef(defs []Def, name string) *Def {
	for i := range defs {
		if defs[i].Name == name {
			return &defs[i]
		}
	}
	return nil
}

// pulledMilestoneRow is the resolved local entity the pull matched.
type pulledMilestoneRow struct {
	id         string
	name       string
	origin     string
	status     string
	startsAt   int64
	endsAt     int64
	trackerRef string
	viaAlias   bool
}

// resolvePulled resolves a tracker name to a local milestone by exact
// name first, then alias (a merge keeps old names resolving — the same
// walk the derivation engine uses).
func (p *Plane) resolvePulled(ctx context.Context, q *sql.Tx, project, name string) (*pulledMilestoneRow, error) {
	const cols = `id, name, origin, status, COALESCE(starts_at,0), COALESCE(ends_at,0), COALESCE(tracker_ref,'')`
	var r pulledMilestoneRow
	err := q.QueryRowContext(ctx, p.db.Rebind(
		`SELECT `+cols+` FROM milestones WHERE project_id = ? AND name = ?`), project, name).
		Scan(&r.id, &r.name, &r.origin, &r.status, &r.startsAt, &r.endsAt, &r.trackerRef)
	if err == nil {
		return &r, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	r = pulledMilestoneRow{}
	err = q.QueryRowContext(ctx, p.db.Rebind(
		`SELECT m.id, m.name, m.origin, m.status, COALESCE(m.starts_at,0), COALESCE(m.ends_at,0), COALESCE(m.tracker_ref,'')
		 FROM milestone_aliases a JOIN milestones m ON m.id = a.milestone_id
		 WHERE a.project_id = ? AND a.name = ?`), project, name).
		Scan(&r.id, &r.name, &r.origin, &r.status, &r.startsAt, &r.endsAt, &r.trackerRef)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	r.viaAlias = true
	return &r, nil
}

// pullClaims is one tracker pass's claim book: the remote names in the
// list and which remote already claimed each local row.
type pullClaims struct {
	remoteNames map[string]bool
	claimed     map[string]string // local milestone id -> claiming remote name
}

// upsertPulledMilestone applies the hybrid law to one remote row inside
// one transaction (idempotent: an unchanged row writes nothing).
func (p *Plane) upsertPulledMilestone(ctx context.Context, org, project string, def *Def,
	rm RemoteMilestone, now int64, sum *MilestonePullSummary, claim *pullClaims) error {
	if !model.ValidMilestoneName(rm.Name) {
		return fmt.Errorf("name %q is not a valid milestone name (1..%d chars, no control characters)",
			rm.Name, model.MilestoneNameMax)
	}
	status := rm.Status
	if !model.ValidMilestoneStatus(status) {
		return fmt.Errorf("internal error: unmapped status %q", status)
	}
	tx, err := p.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	cur, err := p.resolvePulled(ctx, tx, project, rm.Name)
	if err != nil {
		return fmt.Errorf("resolve: %w", err)
	}
	if cur == nil {
		created, err := p.insertPulledMilestone(ctx, tx, org, project, def, rm, status, now)
		if err != nil {
			return err
		}
		if created {
			if err := tx.Commit(); err != nil {
				return err
			}
			sum.Created++
			return nil
		}
		// Lost the same-name race to a concurrent materialize: re-resolve
		// and ride the winner through the update path below.
		cur, err = p.resolvePulled(ctx, tx, project, rm.Name)
		if err != nil {
			return fmt.Errorf("re-resolve: %w", err)
		}
		if cur == nil {
			return fmt.Errorf("insert conflicted on a non-name constraint")
		}
	}

	// One remote per local row per pass: an alias claimant yields to the
	// remote that carries the row's exact name, and a second claimant of
	// the same row is refused loudly (never a two-remote flip-flop).
	if cur.viaAlias && claim.remoteNames[cur.name] {
		return fmt.Errorf("resolves via alias to %q, which the tracker also lists under that exact name; skipped", cur.name)
	}
	if prev, dup := claim.claimed[cur.id]; dup {
		return fmt.Errorf("resolves to the same local milestone %q as remote %q; skipped", cur.name, prev)
	}
	claim.claimed[cur.id] = rm.Name

	// The hybrid law: manual rows are the operator's plane — never
	// clobbered, never adopted, never renamed.
	if cur.origin == model.MilestoneOriginManual {
		sum.SkippedHuman++
		return nil
	}

	// Tracker-owned (or adoptable ingest): sync the tracker's truth.
	// Name and kind never move (the name IS the resolution key; kind is
	// the operator's vocabulary), description is a local annotation the
	// tracker seeds on create but must not overwrite afterwards.
	changed := cur.origin != model.MilestoneOriginTracker ||
		cur.status != status || cur.startsAt != rm.StartsAt ||
		cur.endsAt != rm.EndsAt || cur.trackerRef != rm.Ref
	if !changed {
		return nil // idempotent pass: nothing to write
	}
	enteringFrozen := (status == model.MilestoneReleased || status == model.MilestoneArchived) &&
		cur.status == model.MilestoneOpen
	leavingFrozen := status == model.MilestoneOpen &&
		(cur.status == model.MilestoneReleased || cur.status == model.MilestoneArchived)
	releasedAt := any(nil)
	if status == model.MilestoneReleased && cur.status != model.MilestoneReleased {
		releasedAt = msOrNull(rm.ReleasedAt, now) // the tracker's release date when it has one
	}
	if _, err := tx.ExecContext(ctx, p.db.Rebind(`
		UPDATE milestones
		SET status = ?, starts_at = ?, ends_at = ?, tracker_ref = ?, origin = 'tracker',
		    released_at = COALESCE(?, released_at), updated_at = ?, updated_by = ?
		WHERE id = ?`),
		status, msOrNull(rm.StartsAt, 0), msOrNull(rm.EndsAt, 0), rm.Ref,
		releasedAt, now, "tracker:"+def.Name, cur.id); err != nil {
		return fmt.Errorf("update: %w", err)
	}
	// The freeze law (section 2): entering the frozen set stamps the
	// FINAL verdict from the freshest census in the same transaction;
	// leaving the frozen set re-enables the live fill + recompute.
	if enteringFrozen || leavingFrozen {
		if _, err := p.db.FillMilestoneCases(ctx, tx, cur.id, now, enteringFrozen); err != nil {
			return fmt.Errorf("freeze fill: %w", err)
		}
		if _, _, err := p.db.RecomputeMilestoneVerdict(ctx, tx, cur.id, now, enteringFrozen); err != nil {
			return fmt.Errorf("freeze verdict: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if cur.origin == model.MilestoneOriginIngest {
		sum.Adopted++
	} else {
		sum.Updated++
	}
	if enteringFrozen {
		sum.Frozen++
	}
	return nil
}

// insertPulledMilestone mints one origin=tracker entity. ON CONFLICT DO
// NOTHING + answered created=false when a concurrent ingest materialized
// the same name first (the caller re-resolves and rides the winner —
// never a failed pass; on Postgres a caught violation would abort the
// whole transaction, the 25P2 rule the derivation engine already
// taught us).
func (p *Plane) insertPulledMilestone(ctx context.Context, tx *sql.Tx, org, project string,
	def *Def, rm RemoteMilestone, status string, now int64) (bool, error) {
	res, err := tx.ExecContext(ctx, p.db.Rebind(`
		INSERT INTO milestones (id, org_id, project_id, name, kind, status, origin, tracker_ref,
			starts_at, ends_at, released_at, description, created_at, updated_at, updated_by)
		VALUES (?, ?, ?, ?, 'milestone', ?, 'tracker', ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT DO NOTHING`),
		ids.NewWithPrefix(pulledMilestoneIDPrefix), orgIfSet(org), project, rm.Name, status, rm.Ref,
		msOrNull(rm.StartsAt, 0), msOrNull(rm.EndsAt, 0),
		releasedAtOf(rm, status, now), rm.Description, now, now, "tracker:"+def.Name)
	if err != nil {
		return false, fmt.Errorf("insert: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// releasedAtOf answers the released_at stamp for a new row (nil = the
// column stays NULL).
func releasedAtOf(rm RemoteMilestone, status string, now int64) any {
	if status != model.MilestoneReleased {
		return nil
	}
	if rm.ReleasedAt > 0 {
		return rm.ReleasedAt
	}
	return now
}

// msOrNull maps a ms value to the nullable column shape (0 falls back,
// then NULL).
func msOrNull(v, fallback int64) any {
	if v > 0 {
		return v
	}
	if fallback > 0 {
		return fallback
	}
	return nil
}
