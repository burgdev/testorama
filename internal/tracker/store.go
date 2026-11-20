// Layered definition store + the tracker-plane tables: API-managed rows
// (trackers), the defect↔issue mapping, webhook replay dedupe. Layering
// mirrors links.yaml/links_templates exactly: the file layer (trackers.yaml,
// deployment-owned) wins over same-named API rows, and PUT/DELETE naming a
// locked tracker refuses with 409.
package tracker

import (
	"github.com/burgdev/testorama/internal/model"

	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
)

// ErrLockedName is the PUT/DELETE refusal for file-owned names (409).
var ErrLockedName = errors.New("tracker name is owned by trackers.yaml (the deployment)")

// Store owns the definition layers and the shared tables.
type Store struct {
	d    *db.DB
	read func() []map[string]any // trackers.yaml resolver (manager snapshot or direct file read)
	env  func(string) string
}

// NewStore binds the store. readFile resolves trackers.yaml's raw entries
// (nil-safe: no config dir → no file layer).
func NewStore(d *db.DB, readFile func() []map[string]any, env func(string) string) *Store {
	if env == nil {
		env = os.Getenv
	}
	return &Store{d: d, read: readFile, env: env}
}

// FileDefs parses the file layer (a broken file drops the layer loudly —
// the API layer keeps serving, mirroring fileLinks).
func (s *Store) FileDefs() []Def {
	if s.read == nil {
		return nil
	}
	defs, err := ParseFileDefs(s.read())
	if err != nil {
		return nil // the resolver already logged the read failure; a parse
		// failure returns the error text the caller may surface — here the
		// loud drop is the same posture as links.yaml: never fatal.
	}
	return defs
}

// FileErr reports the file layer's parse error (nil when clean/absent) so
// handlers can surface WHY the locked layer is empty instead of guessing.
func (s *Store) FileErr() error {
	if s.read == nil {
		return nil
	}
	_, err := ParseFileDefs(s.read())
	return err
}

// envKey maps a tracker name to its env-var suffix (gh-main → GH_MAIN).
func envKey(name, suffix string) string {
	up := strings.ToUpper(name)
	var b strings.Builder
	for _, r := range up {
		switch {
		case r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	return envTrackerPrefix + b.String() + suffix
}

// ResolveSecrets fills Token/WebhookSecret for a definition: env wins
// over the file layer (deployment can rotate without touching the git
// surface).
//
// THE DECLARED-HOST AUTHORITY (fix-b4-23 B4-23, FABLE-DECIDED): the
// TOKEN resolves only for the host the OPERATOR declared —
// TESTORAMA_TRACKER_<NAME>_HOST in the environment, or, for a file-
// layer def, the host that sits BESIDE the token in the operator-
// written entry itself (its own base URL — the locked layer no tenant
// can move). Undeclared binds the type's public default host and
// NOTHING else (github: api.github.com; jira: none). Any other host
// resolves no token — across restarts, deletes and recreations: the
// binding is the operator's declaration, never a memory of the last
// host (trkTokenHosts was exactly that memory, and it was empty after
// a restart — the round-2 finding's escape). The webhook secret stays
// name-bound: it never travels outbound, it only verifies inbound
// signatures, so there is nothing to exfiltrate by name.
func (s *Store) ResolveSecrets(d *Def) {
	if v := strings.TrimSpace(s.env(envKey(d.Name, envTokenSuffix))); v != "" {
		d.Token = v
	}
	if v := strings.TrimSpace(s.env(envKey(d.Name, envWebhookSuffix))); v != "" {
		d.WebhookSecret = v
	}
	if d.Token != "" && d.effectiveHost() != s.declaredHost(d) {
		// The credential does not follow the def to a host the operator
		// never declared. The def keeps working — visibly token-less —
		// and the declaration is one env var / file entry away.
		d.Token = ""
	}
}

// declaredHost answers the host the operator bound the name's token
// to: the env declaration (TESTORAMA_TRACKER_<NAME>_HOST) wins; a
// FILE-layer def declares through its own entry (the host beside the
// token in the deployment-owned, locked file); anything else falls to
// the type's public default host. Comparison is exact (port-keeping,
// case-normalized) — fail-closed: a declaration for jira.example.com
// does not cover jira.example.com:8443.
func (s *Store) declaredHost(d *Def) string {
	if h := strings.ToLower(strings.TrimSpace(s.env(envKey(d.Name, envHostSuffix)))); h != "" {
		return h
	}
	if d.Origin == "file" {
		return d.effectiveHost()
	}
	return publicDefaultHost(d.Type)
}

// TokenProvisioned reports whether the deployment still provisions a
// token for the name (env layer, or the file layer's locked entry) —
// the PUT guard's "the credential still exists" check. Provision is
// host-blind on purpose (fix-b4-23): WHERE a token resolves is the
// declared-host authority above; WHETHER one exists for the name is
// this — and provision survives deletes and restarts with the
// deployment, which is what makes the session tombstone's warning
// honest.
func (s *Store) TokenProvisioned(name string) bool {
	if strings.TrimSpace(s.env(envKey(name, envTokenSuffix))) != "" {
		return true
	}
	for _, d := range s.FileDefs() {
		if d.Name == name {
			return d.Token != ""
		}
	}
	return false
}

// APIDefs loads the editable layer (secrets never stored — env only).
// org predicates the rows (fix round: another org's tracker config is
// not this org's business — "" = the operator's instance scope). NOTE
// (slice 3 task 3.2): trackers.name is a GLOBAL primary key today — the
// full per-org surface (org-scoped names) lands with the settings
// tiers; this is the minimal predicate the current schema carries.
func (s *Store) APIDefs(ctx context.Context, org string) ([]Def, error) {
	where, args := "", []any{}
	if org != "" {
		where = " WHERE org_id = ?"
		args = append(args, org)
	}
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT name, org_id, type, enabled, base_url, repo, project, projects, issue_title, issue_body,
		        comment_tpl, labels, create_on, close_map, state_map, timeout_ms, rate_per_min
		 FROM trackers`+where+` ORDER BY name`), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []Def
	for rows.Next() {
		var (
			d                                    Def
			enabled                              int
			projects, labels, closeMap, stateMap string
		)
		if err := rows.Scan(&d.Name, &d.Org, &d.Type, &enabled, &d.BaseURL, &d.Repo, &d.Project, &projects,
			&d.IssueTitle, &d.IssueBody, &d.CommentTpl, &labels, &d.CreateOn, &closeMap, &stateMap,
			&d.TimeoutMS, &d.RatePerMin); err != nil {
			return nil, err
		}
		d.Enabled, d.Origin = enabled != 0, "api"
		_ = json.Unmarshal([]byte(projects), &d.Projects)
		_ = json.Unmarshal([]byte(labels), &d.Labels)
		_ = json.Unmarshal([]byte(closeMap), &d.CloseMap)
		_ = json.Unmarshal([]byte(stateMap), &d.StateMap)
		out = append(out, d)
	}
	return out, rows.Err()
}

// Effective merges the layers: file entries win over same-named API rows;
// secrets resolve from file+env for both layers (an API row may carry an
// env-minted token — that is its only secret channel).
func (s *Store) Effective(ctx context.Context, org string) ([]Def, error) {
	merged := map[string]Def{}
	for _, d := range s.FileDefs() {
		merged[d.Name] = d
	}
	api, err := s.APIDefs(ctx, org)
	if err != nil {
		return nil, err
	}
	for _, d := range api {
		if _, locked := merged[d.Name]; !locked {
			merged[d.Name] = d
		}
	}
	out := make([]Def, 0, len(merged))
	for _, d := range merged {
		dd := d
		s.ResolveSecrets(&dd)
		dd.ApplyDefaults()
		out = append(out, dd)
	}
	SortDefs(out)
	return out, nil
}

// EffectiveFor projects one effective set. The org resolves through the
// PROJECT CHAIN (fix round: the project plane never sees another org's
// tracker rows); a resolution failure answers NO defs (fail closed —
// the sync simply finds nothing to drive).
func (s *Store) EffectiveFor(ctx context.Context, org, project string) ([]Def, error) {
	if org == "" {
		var err error
		org, _, err = s.d.ProjectOrg(ctx, project)
		if err != nil {
			return nil, nil
		}
	}
	defs, err := s.Effective(ctx, org)
	if err != nil {
		return nil, err
	}
	var out []Def
	for _, d := range defs {
		if d.Enabled && d.AppliesTo(project) {
			out = append(out, d)
		}
	}
	return out, nil
}

// Def finds one definition by name inside org's effective layer (file
// defs + org's API rows; "" = the operator's instance scope, which sees
// every API row — the audit-4 round-2 residual, add-audit-followups:
// the lookup used to walk the whole instance's merged layer, so an
// org-scoped caller could confirm — and act through — a FOREIGN org's
// tracker by name; trackers.name is a global PK today, so the rows are
// unambiguous, and the scoping makes the isolation explicit until
// slice 3's per-org names land). The returned def is org-stamped
// (Def.Org) for effect-bearing callers that must bound cross-org
// action.
func (s *Store) Def(ctx context.Context, org, name string) (*Def, bool) {
	defs, err := s.Effective(ctx, org)
	if err != nil {
		return nil, false
	}
	for i := range defs {
		if defs[i].Name == name {
			return &defs[i], true
		}
	}
	return nil, false
}

// DefectOrg resolves the org owning a defect's project (the defect →
// project → org chain). ok=false when the defect (or its project) is
// gone — callers fail closed (nothing to act on); a store error
// propagates and must never be treated as "gone" (ProjectOrg law).
func (s *Store) DefectOrg(ctx context.Context, defectID string) (org string, ok bool, err error) {
	var pid string
	if err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT project_id FROM defects WHERE id = ?`), defectID).Scan(&pid); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", false, nil
		}
		return "", false, err
	}
	return s.d.ProjectOrg(ctx, pid)
}

// ReplaceAPI swaps the API-managed layer (all-or-nothing, PoC PUT
// semantics). Locked names were refused by the caller (409) — defense in
// depth: the delete skips nothing (the whole layer is replaced) and file
// names win at read time anyway.
//
// DROPPED NAMES TAKE THEIR MAPPINGS (run-9 MED, fix-audit-run9): the
// swap may drop names — each drop releases a GLOBAL primary key on
// commit, and surviving tracker_issues rows would hand a re-registering
// org the old owner's (tracker, issue_key) mappings (the webhook
// mapped-lane opener). Every mapping under a name was written while
// THAT name's row existed (all SaveLink lanes are org-consistent with
// the def that created them), so dropped-name cleanup is by name, not
// org — the same transaction as the swap, no window. One edge: a name
// that gained a FILE-layer entry after its API row existed dies here
// with its mappings; the file def re-adopts them through the marker
// lane on the next event (adoption is org-open for the operator layer).
func (s *Store) ReplaceAPI(ctx context.Context, org string, defs []Def, actor string) error {
	tx, err := s.d.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	// ORG-SCOPED replace (fix round): the swap touches ONLY the caller's
	// org's rows ("" = the operator's instance-wide layer). The insert
	// below stamps the same org on every row.
	delWhere, delArgs := "", []any{}
	if org != "" {
		delWhere = " WHERE org_id = ?"
		delArgs = append(delArgs, org)
	}
	// The names this swap drops (old set − new set) — collected inside
	// the transaction so the cleanup binds the very rows this swap kills.
	oldRows, err := tx.QueryContext(ctx, s.d.Rebind(
		`SELECT name FROM trackers`+delWhere), delArgs...)
	if err != nil {
		return err
	}
	var oldNames []string
	for oldRows.Next() {
		var n string
		if err := oldRows.Scan(&n); err != nil {
			oldRows.Close()
			return err
		}
		oldNames = append(oldNames, n)
	}
	oldRows.Close()
	if err := oldRows.Err(); err != nil {
		return err
	}
	kept := make(map[string]bool, len(defs))
	for _, d := range defs {
		kept[d.Name] = true
	}
	var dropped []string
	for _, n := range oldNames {
		if !kept[n] {
			dropped = append(dropped, n)
		}
	}
	if _, err := tx.ExecContext(ctx, s.d.Rebind(`DELETE FROM trackers`+delWhere), delArgs...); err != nil {
		return err
	}
	now := nowMillis()
	for _, d := range defs {
		projects := "[]"
		if len(d.Projects) > 0 {
			if raw, err := json.Marshal(d.Projects); err == nil {
				projects = string(raw)
			}
		}
		labels := "[]"
		if len(d.Labels) > 0 {
			if raw, err := json.Marshal(d.Labels); err == nil {
				labels = string(raw)
			}
		}
		closeMap := "{}"
		if len(d.CloseMap) > 0 {
			if raw, err := json.Marshal(d.CloseMap); err == nil {
				closeMap = string(raw)
			}
		}
		stateMap := "{}"
		if len(d.StateMap) > 0 {
			if raw, err := json.Marshal(d.StateMap); err == nil {
				stateMap = string(raw)
			}
		}
		if _, err := tx.ExecContext(ctx, s.d.Rebind(
			`INSERT INTO trackers (org_id, name, type, enabled, base_url, repo, project, projects, issue_title,
			       issue_body, comment_tpl, labels, create_on, close_map, state_map, timeout_ms, rate_per_min,
			       updated_at, updated_by)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
			orgIfSet(org), d.Name, d.Type, b2i(d.Enabled), d.BaseURL, d.Repo, d.Project, projects,
			d.IssueTitle, d.IssueBody, d.CommentTpl, labels, d.CreateOn, closeMap, stateMap,
			d.TimeoutMS, d.RatePerMin, now, actor); err != nil {
			return err
		}
	}
	// The dropped names' mappings die with the swap (see the doc
	// note): one fixed-literal DELETE per dropped name, inside the
	// same transaction (the name list is a handful of operator-set
	// defs — the loop is the cheap, bound-value shape).
	for _, name := range dropped {
		if _, err := tx.ExecContext(ctx, s.d.Rebind(
			`DELETE FROM tracker_issues WHERE tracker = ?`), name); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DeleteAPI drops one API row (locked names refused by the handler).
// THE NAME DIES WITH ITS MAPPINGS (run-9 MED, fix-audit-run9):
// trackers.name is a GLOBAL primary key — deleting the row releases
// the name instance-wide, and surviving tracker_issues rows would arm
// the webhook's mapped-lane opener for whichever org re-registers the
// name next (the webhook secret is name-bound, so even a genuine
// redelivery of an old event verifies against the new def). Mappings
// can only ever belong to the deleted row's org (every SaveLink lane
// is org-consistent with the def that created them), so the cleanup is
// by name — no org predicate. One transaction: there is no window
// where the name is free but its mappings live.
func (s *Store) DeleteAPI(ctx context.Context, org, name string) (bool, error) {
	tx, err := s.d.Write.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	where, args := "name = ?", []any{name}
	if org != "" {
		where += " AND org_id = ?"
		args = append(args, org)
	}
	res, err := tx.ExecContext(ctx, s.d.Rebind(
		`DELETE FROM trackers WHERE `+where), args...)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return false, nil // nothing died: no mapping cleanup owed
	}
	if _, err := tx.ExecContext(ctx, s.d.Rebind(
		`DELETE FROM tracker_issues WHERE tracker = ?`), name); err != nil {
		return false, err
	}
	return true, tx.Commit()
}

// --- mapping (link-back) ---------------------------------------------------------

// IssueLink is one defect↔issue mapping row (the link-back shown in the
// defect API and the webhook's defect resolver).
type IssueLink struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	Tracker   string `json:"tracker"`
	DefectID  string `json:"defectId"`
	IssueKey  string `json:"issueKey"`
	IssueURL  string `json:"issueUrl"`
	State     string `json:"state"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

const issueCols = `id, project_id, tracker, defect_id, issue_key, COALESCE(issue_url,''),
	COALESCE(state,''), created_at, updated_at`

func scanIssue(sc interface{ Scan(...any) error }) (*IssueLink, error) {
	var l IssueLink
	if err := sc.Scan(&l.ID, &l.ProjectID, &l.Tracker, &l.DefectID, &l.IssueKey,
		&l.IssueURL, &l.State, &l.CreatedAt, &l.UpdatedAt); err != nil {
		return nil, err
	}
	return &l, nil
}

// LinkByIssue resolves an issue key to its mapping (webhook IN).
func (s *Store) LinkByIssue(ctx context.Context, tracker, key string) (*IssueLink, error) {
	row := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT `+issueCols+` FROM tracker_issues WHERE tracker = ? AND issue_key = ?`), tracker, key)
	l, err := scanIssue(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return l, err
}

// LinkByDefect resolves a defect's issue on one tracker.
func (s *Store) LinkByDefect(ctx context.Context, tracker, defectID string) (*IssueLink, error) {
	row := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT `+issueCols+` FROM tracker_issues WHERE tracker = ? AND defect_id = ?`), tracker, defectID)
	l, err := scanIssue(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return l, err
}

// LinksForDefect lists every issue linked to a defect (all trackers).
func (s *Store) LinksForDefect(ctx context.Context, project, defectID string) ([]*IssueLink, error) {
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT `+issueCols+` FROM tracker_issues WHERE project_id = ? AND defect_id = ?
		 ORDER BY created_at, tracker`), project, defectID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []*IssueLink
	for rows.Next() {
		l, err := scanIssue(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// SaveLink inserts or refreshes a mapping (idempotent by (tracker,
// issue_key) and (defect_id, tracker); returns the surviving row).
func (s *Store) SaveLink(ctx context.Context, l *IssueLink) (*IssueLink, error) {
	now := nowMillis()
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO tracker_issues (id, project_id, tracker, defect_id, issue_key, issue_url, state, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT (tracker, issue_key) DO UPDATE SET
		   issue_url = excluded.issue_url, state = excluded.state, updated_at = excluded.updated_at`),
		ids.New(), l.ProjectID, l.Tracker, l.DefectID, l.IssueKey, l.IssueURL, l.State, now, now); err != nil {
		return nil, fmt.Errorf("save tracker issue link: %w", err)
	}
	// A create race (two jobs, one mapping each direction) leaves the
	// losing row; the (defect_id, tracker) unique constraint folds the
	// second insert — resolve the surviving row either way.
	return s.LinkByIssue(ctx, l.Tracker, l.IssueKey)
}

// TouchLinkState updates the last-known issue state (webhook IN).
func (s *Store) TouchLinkState(ctx context.Context, tracker, key, state string) error {
	_, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`UPDATE tracker_issues SET state = ?, updated_at = ? WHERE tracker = ? AND issue_key = ?`),
		state, nowMillis(), tracker, key)
	return err
}

// --- webhook dedupe --------------------------------------------------------------

// WebhookSeen reports whether (tracker, event id) was already applied
// (the dedupe check; the marker itself lands via MarkWebhookSeen only
// after a successful apply — at-least-once, see HandleWebhook).
func (s *Store) WebhookSeen(ctx context.Context, tracker, eventID string) (bool, error) {
	var one int
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT 1 FROM tracker_webhook_events WHERE tracker = ? AND event_id = ?`),
		tracker, eventID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// MarkWebhookSeen records (tracker, event id) as applied. The ON
// CONFLICT no-op makes a racing delivery the loser — exactly one seen
// row survives either way.
func (s *Store) MarkWebhookSeen(ctx context.Context, tracker, eventID string) error {
	_, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO tracker_webhook_events (tracker, event_id, received_at) VALUES (?, ?, ?)
		 ON CONFLICT (tracker, event_id) DO NOTHING`), tracker, eventID, nowMillis())
	return err
}

// --- helpers ---------------------------------------------------------------------

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func nowMillis() int64 { return nowFunc().UnixMilli() }

// badReq/notFound are the handler-facing errors (same shape as triage's).
func badReq(format string, a ...any) *ingest.APIError {
	return &ingest.APIError{Status: 400, Code: "bad-request", Message: fmt.Sprintf(format, a...)}
}

func notFound(what, id string) *ingest.APIError {
	return &ingest.APIError{Status: 404, Code: what + "-not-found",
		Message: fmt.Sprintf("no such %s: %s", what, id)}
}

// orgIfSet renders the org for a tracker row stamp: the caller's org,
// or the default org for the operator's instance-wide layer (the
// pre-slice-3 home of the operator plane).
func orgIfSet(org string) string {
	if org != "" {
		return org
	}
	return model.DefaultOrgID
}
