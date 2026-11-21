// Package links: the GENERIC typed external-link store (openspec
// add-defect-typed-links). The UI says Links; the entity is EXTLINK —
// one polymorphic table (external_links, lnk_ ULIDs) owned by a defect
// or a test case, typed by the org-wide link_types registry
// (issue/requirement/other seeded; issue builtin with the open/closed
// lifecycle the tracker plane also renders).
//
// Split from triage's defect_issues on purpose: the owner set spans the
// defect AND case planes, so the store lives beside neither — the
// handlers gate owner visibility (triage.GetDefect for defects, the
// query plane's case visibility for cases) and this package owns rows.
//
// The tracker plane is UNTOUCHED: tracker_issues stays the sync mapping
// (webhook resolution); the list handlers merge it in read-only,
// rendered as type issue.
package links

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// Owner kinds (the CHECK constraint mirrors these).
const (
	OwnerDefect   = "defect"
	OwnerTestCase = "testcase"
)

// Lifecycle states on a row whose type has_state.
const (
	StateOpen   = "open"
	StateClosed = "closed"
)

// Registry keys with structural meaning.
const (
	TypeIssue = "issue" // builtin; the tracker plane depends on it
	TypeOther = "other" // the unknown-type fallback target
)

// Link is one stored external link row.
type Link struct {
	ID        string `json:"id"`
	OwnerKind string `json:"ownerKind"`
	OwnerID   string `json:"ownerId"`
	TypeKey   string `json:"typeKey"`
	URL       string `json:"url"`
	Tracker   string `json:"tracker"` // issue-type parse: github | gitlab; else ""
	Ref       string `json:"ref"`     // issue-type parse: owner/repo#N; else ""
	Title     string `json:"title"`
	State     string `json:"state"` // "" | open | closed (gated by the type's has_state)
	StateAt   int64  `json:"stateAt"`
	StateBy   string `json:"stateBy"`
	AddedBy   string `json:"addedBy"`
	AddedAt   int64  `json:"addedAt"`
}

// LinkType is one registry row.
type LinkType struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Icon     string `json:"icon"`
	HasState bool   `json:"hasState"`
	Builtin  bool   `json:"builtin"`
	Position int    `json:"position"`
}

// caps: one pasted URL, one title, the registry sizes.
const (
	urlCap    = 2048
	titleCap  = 512
	labelCap  = 64
	maxTypes  = 64
	typeKeyRe = `^[a-z0-9][a-z0-9-]{0,39}$`
)

var typeKeyPattern = regexp.MustCompile(typeKeyRe)

// Service is the external-link store + the org-wide type registry.
type Service struct {
	db *db.DB
}

// NewService wires the store.
func NewService(d *db.DB) *Service { return &Service{db: d} }

// --- error helpers (the triage house shapes) ---------------------------------------

func badReq(format string, a ...any) *ingest.APIError {
	return &ingest.APIError{Status: 400, Code: "bad-request", Message: fmt.Sprintf(format, a...)}
}

func notFound(what, id string) *ingest.APIError {
	return &ingest.APIError{Status: 404, Code: what + "-not-found",
		Message: fmt.Sprintf("no such %s: %s", what, id)}
}

func conflict(format string, a ...any) *ingest.APIError {
	return &ingest.APIError{Status: 409, Code: "conflict", Message: fmt.Sprintf(format, a...)}
}

// ErrTypeInUse marks a registry replace that would drop referenced
// types — the handler renders the 409 with the count and names.
type ErrTypeInUse struct {
	Dropped map[string]int64 // type key → referencing link count
}

func (e *ErrTypeInUse) Error() string {
	keys := make([]string, 0, len(e.Dropped))
	for k := range e.Dropped {
		keys = append(keys, k)
	}
	return fmt.Sprintf("link types in use: %s", strings.Join(keys, ", "))
}

// --- the URL parse (issue-type URLs derive tracker + ref) ---------------------------

// Issue tracker classes the URL parser derives.
const (
	IssueTrackerGitHub = "github"
	IssueTrackerGitLab = "gitlab"
	IssueTrackerCustom = "custom"
)

// ParseIssueURL classifies a pasted issue URL: github.com/gitlab.com
// issue paths parse to (tracker, "owner/repo#N"); every other http(s)
// URL is a custom link with an empty ref. Non-URLs and non-http schemes
// refuse (400-shaped error; the caller surfaces it verbatim).
func ParseIssueURL(raw string) (tracker, ref string, err error) {
	u := strings.TrimSpace(raw)
	if u == "" {
		return "", "", badReq("'url' is required")
	}
	if len(u) > urlCap {
		return "", "", badReq("url exceeds %d bytes", urlCap)
	}
	parsed, perr := url.Parse(u)
	if perr != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", "", badReq("url must be an absolute http(s) URL")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", "", badReq("url scheme must be http or https")
	}
	if parsed.User != nil {
		return "", "", badReq("url must not carry credentials (user:pass@host)")
	}
	host := strings.ToLower(parsed.Hostname())
	segs := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	switch host {
	case "github.com":
		if n, segs := issueNumber(segs, false); n != "" && len(segs) == 4 && noEmptySeg(segs) {
			return IssueTrackerGitHub, strings.Join(segs[:len(segs)-2], "/") + "#" + n, nil
		}
	case "gitlab.com":
		if n, segs := issueNumber(segs, true); n != "" && len(segs) >= 4 && noEmptySeg(segs) {
			return IssueTrackerGitLab, strings.Join(segs[:len(segs)-2], "/") + "#" + n, nil
		}
	}
	return IssueTrackerCustom, "", nil
}

// validateLinkURL is the every-type URL gate (the ParseIssueURL prefix
// checks without the tracker classification).
func validateLinkURL(raw string) (string, error) {
	u := strings.TrimSpace(raw)
	if u == "" {
		return "", badReq("'url' is required")
	}
	if len(u) > urlCap {
		return "", badReq("url exceeds %d bytes", urlCap)
	}
	parsed, perr := url.Parse(u)
	if perr != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", badReq("url must be an absolute http(s) URL")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", badReq("url scheme must be http or https")
	}
	if parsed.User != nil {
		return "", badReq("url must not carry credentials (user:pass@host)")
	}
	return u, nil
}

// issueNumber extracts the trailing issue number from a split path.
// dashDir strips gitlab's "/-/" hop; the tail must be exactly
// […, "issues", N]. ASCII digits only — a unicode digit must never mint
// an issue ref.
func issueNumber(segs []string, dashDir bool) (num string, tail []string) {
	if dashDir && len(segs) >= 3 && segs[len(segs)-3] == "-" && segs[len(segs)-2] == "issues" {
		segs = append(segs[:len(segs)-3:len(segs)-3], segs[len(segs)-2:]...)
	}
	if len(segs) < 3 || segs[len(segs)-2] != "issues" {
		return "", nil
	}
	n := segs[len(segs)-1]
	if n == "" || len(n) > 12 {
		return "", nil
	}
	for i := 0; i < len(n); i++ {
		if n[i] < '0' || n[i] > '9' {
			return "", nil
		}
	}
	return n, segs
}

func noEmptySeg(segs []string) bool {
	for _, s := range segs {
		if s == "" {
			return false
		}
	}
	return true
}

// --- the link store ----------------------------------------------------------------

const linkCols = `id, owner_kind, owner_id, type_key, url, COALESCE(tracker,''), COALESCE(ref,''),
	COALESCE(title,''), state, state_at, COALESCE(state_by,''), COALESCE(added_by,''), added_at`

func scanLink(sc interface{ Scan(...any) error }) (*Link, error) {
	var l Link
	if err := sc.Scan(&l.ID, &l.OwnerKind, &l.OwnerID, &l.TypeKey, &l.URL, &l.Tracker, &l.Ref,
		&l.Title, &l.State, &l.StateAt, &l.StateBy, &l.AddedBy, &l.AddedAt); err != nil {
		return nil, err
	}
	return &l, nil
}

// List lists one owner's links, newest first.
func (s *Service) List(ctx context.Context, ownerKind, ownerID string) ([]*Link, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT `+linkCols+` FROM external_links
		 WHERE owner_kind = ? AND owner_id = ? ORDER BY added_at DESC, id DESC`), ownerKind, ownerID)
	if err != nil {
		return nil, fmt.Errorf("list external links: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []*Link
	for rows.Next() {
		l, err := scanLink(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// resolveTypeKey maps a requested type to a registry key: unknown or
// empty keys fall back to "other" (the owner's rule — a typo never
// 400s a paste; the render side falls back again if even "other" was
// unregistered).
func (s *Service) resolveTypeKey(ctx context.Context, requested string) (string, error) {
	key := strings.TrimSpace(strings.ToLower(requested))
	if key == "" {
		return TypeOther, nil
	}
	if !typeKeyPattern.MatchString(key) {
		return TypeOther, nil // malformed keys are unknown keys
	}
	var one int
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT 1 FROM link_types WHERE key = ?`), key).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return TypeOther, nil
	}
	if err != nil {
		return "", fmt.Errorf("resolve link type: %w", err)
	}
	return key, nil
}

// Add stores one link (idempotent per (owner, url): re-pasting the
// same URL refreshes type/title/tracker/ref/added stamps and returns
// the surviving row). THE STATE FOLLOWS THE NEW TYPE on a re-paste: a
// stateless new type clears the lifecycle columns, a stateful new
// type inherits a kept flip or is born open (see the upsert's CASE).
// Issue-type links parse tracker+ref from github/gitlab issue URLs;
// every other type stores the bare URL.
func (s *Service) Add(ctx context.Context, org, actor, project, ownerKind, ownerID, typeKey, rawURL, title string) (*Link, error) {
	if ownerKind != OwnerDefect && ownerKind != OwnerTestCase {
		return nil, badReq("unknown owner kind %q (defect | testcase)", ownerKind)
	}
	u, err := validateLinkURL(rawURL)
	if err != nil {
		return nil, err
	}
	if len(title) > titleCap {
		return nil, badReq("title exceeds %d bytes", titleCap)
	}
	resolved, err := s.resolveTypeKey(ctx, typeKey)
	if err != nil {
		return nil, err
	}
	// A stateful type's fresh row is BORN OPEN (the lifecycle ask: a
	// manual issue link starts open, the close button is a later human
	// act). The upsert's conflict branch never touches state columns.
	freshState, hasState := "", 0
	if serr := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT has_state FROM link_types WHERE key = ?`), resolved).Scan(&hasState); serr == nil && hasState != 0 {
		freshState = StateOpen
	}
	tracker, ref := "", ""
	if resolved == TypeIssue {
		if _, r, perr := ParseIssueURL(u); perr == nil {
			// ParseIssueURL's class for non-issue hosts is "custom" with
			// an empty ref — exactly what a non-github/gitlab issue link
			// stores.
			ref = r
			if r != "" {
				tracker = classifyIssueURL(u)
			}
		}
		// A parse refusal is impossible here: validateLinkURL already
		// accepted the shape ParseIssueURL re-checks.
	}
	now := time.Now().UnixMilli()
	// THE STATE FOLLOWS THE NEW TYPE (review must-fix): a re-paste under
	// a DIFFERENT type must never leave the row's lifecycle inconsistent
	// with that type — a closed issue re-pasted as a requirement drops
	// its state (stateless: '', with the state stamps cleared), and a
	// requirement re-pasted as an issue is BORN OPEN. A same-type re-paste
	// (or stateful→stateful) keeps the human's flip — the refresh never
	// clobbers a deliberate open/closed. The INSERT branch is already
	// correct via freshState; this is the CONFLICT branch's rule.
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO external_links (id, org_id, project_id, owner_kind, owner_id, type_key, url,
		   tracker, ref, title, state, added_by, added_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT (owner_kind, owner_id, url) DO UPDATE SET
		   type_key = excluded.type_key, tracker = excluded.tracker, ref = excluded.ref,
		   title = excluded.title, added_by = excluded.added_by, added_at = excluded.added_at,
		   state = CASE
		     WHEN ? = 0 THEN ''                             -- the new type carries no lifecycle
		     WHEN external_links.state = '' THEN 'open'     -- a stateful re-type is born open
		     ELSE external_links.state END,                 -- otherwise the human's flip survives
		   state_at = CASE WHEN ? = 0 THEN 0 ELSE external_links.state_at END,
		   state_by = CASE WHEN ? = 0 THEN '' ELSE external_links.state_by END`),
		model.NewID(model.PrefixLink), org, project, ownerKind, ownerID, resolved, u,
		tracker, ref, title, freshState, actor, now, hasState, hasState, hasState); err != nil {
		return nil, fmt.Errorf("add external link: %w", err)
	}
	return s.byOwnerURL(ctx, ownerKind, ownerID, u)
}

// classifyIssueURL answers the tracker class for an already-validated
// URL (github | gitlab | "" for anything else).
func classifyIssueURL(u string) string {
	parsed, err := url.Parse(u)
	if err != nil {
		return ""
	}
	switch strings.ToLower(parsed.Hostname()) {
	case "github.com":
		return IssueTrackerGitHub
	case "gitlab.com":
		return IssueTrackerGitLab
	}
	return ""
}

// byOwnerURL loads the surviving row of an upsert.
func (s *Service) byOwnerURL(ctx context.Context, ownerKind, ownerID, u string) (*Link, error) {
	row := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT `+linkCols+` FROM external_links
		 WHERE owner_kind = ? AND owner_id = ? AND url = ?`), ownerKind, ownerID, u)
	l, err := scanLink(row)
	if errors.Is(err, sql.ErrNoRows) { // unreachable: the upsert just seeded it
		return nil, fmt.Errorf("add external link: row vanished after upsert")
	}
	return l, err
}

// byID loads one row of one owner.
func (s *Service) byID(ctx context.Context, ownerKind, ownerID, id string) (*Link, error) {
	row := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT `+linkCols+` FROM external_links
		 WHERE owner_kind = ? AND owner_id = ? AND id = ?`), ownerKind, ownerID, id)
	l, err := scanLink(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("link", id)
	}
	return l, err
}

// Remove drops one link (unknown ids answer the no-leak 404).
func (s *Service) Remove(ctx context.Context, ownerKind, ownerID, id string) error {
	res, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM external_links WHERE owner_kind = ? AND owner_id = ? AND id = ?`),
		ownerKind, ownerID, id)
	if err != nil {
		return fmt.Errorf("remove external link: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return notFound("link", id)
	}
	return nil
}

// SetState flips one link's lifecycle (open | closed), gated by its
// type's has_state — a stateless type answers 409, and the row keeps
// its old state. Every external_links row is manual (tracker-sourced
// state lives in tracker_issues and is read-only in v1), so the gate
// is the type alone.
func (s *Service) SetState(ctx context.Context, actor, ownerKind, ownerID, id, state string) (*Link, error) {
	if state != StateOpen && state != StateClosed {
		return nil, badReq("state must be open or closed (got %q)", state)
	}
	l, err := s.byID(ctx, ownerKind, ownerID, id)
	if err != nil {
		return nil, err
	}
	var hasState int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT has_state FROM link_types WHERE key = ?`), l.TypeKey).Scan(&hasState); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, conflict("link type %q is not registered (it renders as Other, which has no state)", l.TypeKey)
		}
		return nil, fmt.Errorf("link type lookup: %w", err)
	}
	if hasState == 0 {
		return nil, conflict("link type %q has no state to flip — only open/closed types carry the lifecycle", l.TypeKey)
	}
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE external_links SET state = ?, state_at = ?, state_by = ?
		 WHERE owner_kind = ? AND owner_id = ? AND id = ?`),
		state, time.Now().UnixMilli(), actor, ownerKind, ownerID, id); err != nil {
		return nil, fmt.Errorf("set link state: %w", err)
	}
	return s.byID(ctx, ownerKind, ownerID, id)
}

// --- the type registry --------------------------------------------------------------

// Registry lists the org's link types in render order.
func (s *Service) Registry(ctx context.Context) ([]*LinkType, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT key, label, COALESCE(icon,'link'), has_state, builtin, position
		 FROM link_types ORDER BY position, key`))
	if err != nil {
		return nil, fmt.Errorf("list link types: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []*LinkType
	for rows.Next() {
		var t LinkType
		var hasState, builtin int
		if err := rows.Scan(&t.Key, &t.Label, &t.Icon, &hasState, &builtin, &t.Position); err != nil {
			return nil, err
		}
		t.HasState, t.Builtin = hasState != 0, builtin != 0
		out = append(out, &t)
	}
	return out, rows.Err()
}

// typeUsage counts rows per type key (the in-use guard).
func typeUsage(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, rebind func(string) string) (map[string]int64, error) {
	rows, err := q.QueryContext(ctx, rebind(
		`SELECT type_key, COUNT(*) FROM external_links GROUP BY type_key`))
	if err != nil {
		return nil, fmt.Errorf("link type usage: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]int64{}
	for rows.Next() {
		var k string
		var n int64
		if err := rows.Scan(&k, &n); err != nil {
			return nil, err
		}
		out[k] = n
	}
	return out, rows.Err()
}

// ReplaceRegistry swaps the registry (full-replace, all-or-nothing —
// the config/links house pattern). Protections: the builtin issue type
// must survive with its state lifecycle (relabelable, never deletable
// — the tracker plane and the manual close button depend on it); a
// type that links still reference refuses the drop with its count
// (409). Position is the list order; builtin stays server-owned.
func (s *Service) ReplaceRegistry(ctx context.Context, actor string, types []LinkType) ([]*LinkType, error) {
	if len(types) == 0 {
		return nil, badReq("a registry needs at least one link type (issue, requirement, other is the seed set)")
	}
	if len(types) > maxTypes {
		return nil, badReq("at most %d link types", maxTypes)
	}
	seen := map[string]bool{}
	hasIssue := false
	for i := range types {
		t := &types[i]
		t.Key = strings.TrimSpace(strings.ToLower(t.Key))
		t.Label = strings.TrimSpace(t.Label)
		t.Icon = strings.TrimSpace(t.Icon)
		if !typeKeyPattern.MatchString(t.Key) {
			return nil, badReq("link type keys are lowercase slugs (a-z, 0-9, -, max 40): %q", t.Key)
		}
		if seen[t.Key] {
			return nil, badReq("duplicate link type key %q", t.Key)
		}
		seen[t.Key] = true
		if t.Label == "" || len(t.Label) > labelCap {
			return nil, badReq("link type %q needs a label (1–%d bytes)", t.Key, labelCap)
		}
		if len(t.Icon) > labelCap {
			return nil, badReq("link type %q: icon name exceeds %d bytes", t.Key, labelCap)
		}
		if t.Icon == "" {
			t.Icon = "link" // the palette fallback name
		}
		if t.Key == TypeIssue {
			hasIssue = true
			if !t.HasState {
				return nil, badReq("the builtin issue type keeps its open/closed lifecycle (the tracker plane renders state on it)")
			}
		}
	}
	if !hasIssue {
		return nil, badReq("the builtin issue type cannot be removed — the tracker plane depends on it (it stays relabelable)")
	}
	usage, err := typeUsage(ctx, s.db.Read, s.db.Rebind)
	if err != nil {
		return nil, err
	}
	dropped := map[string]int64{}
	for k, n := range usage {
		if !seen[k] {
			dropped[k] = n
		}
	}
	if len(dropped) > 0 {
		return nil, &ErrTypeInUse{Dropped: dropped}
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`DELETE FROM link_types`)); err != nil {
		return nil, err
	}
	now := time.Now().UnixMilli()
	for i := range types {
		t := types[i]
		builtin := 0
		if t.Key == TypeIssue {
			builtin = 1 // the one builtin row survives every replace
		}
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO link_types (key, org_id, label, icon, has_state, builtin, position, updated_at, updated_by)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`),
			t.Key, model.DefaultOrgID, t.Label, t.Icon, b2i(t.HasState), builtin, i, now, actor); err != nil {
			return nil, fmt.Errorf("replace link types: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Registry(ctx)
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// --- ownership moves + cleanup (no FK: explicit, by design) -------------------------

// execer is the shared seam for tx and pool execution (the merge runs
// inside triage's transaction; the sweeps run pooled).
type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// MoveOwnerLinksTx re-owns every link of one owner to another owner of
// the SAME kind, deduped on url (a link the survivor already carries
// keeps the survivor's row; the source's twin dies). Runs inside the
// caller's transaction — the defect merge's atomicity law.
func MoveOwnerLinksTx(ctx context.Context, tx *sql.Tx, rebind func(string) string, ownerKind, fromID, toID string) (int, error) {
	// URL-dedupe FIRST (the UNIQUE(owner_kind, owner_id, url) would fire
	// mid-move otherwise): a link the survivor already carries keeps the
	// survivor's row; the source's twin dies.
	if _, err := tx.ExecContext(ctx, rebind(
		`DELETE FROM external_links WHERE owner_kind = ? AND owner_id = ? AND url IN (
		   SELECT url FROM external_links WHERE owner_kind = ? AND owner_id = ?)`),
		ownerKind, fromID, ownerKind, toID); err != nil {
		return 0, fmt.Errorf("merge external links dedupe: %w", err)
	}
	res, err := tx.ExecContext(ctx, rebind(
		`UPDATE external_links SET owner_id = ? WHERE owner_kind = ? AND owner_id = ?`),
		toID, ownerKind, fromID)
	if err != nil {
		return 0, fmt.Errorf("merge external links move: %w", err)
	}
	moved, _ := res.RowsAffected()
	return int(moved), nil
}

// SweepOrphanLinks deletes every link whose owner row is gone (both
// kinds — a crashed write or a future defect-delete lane that forgets
// the explicit cleanup). Returns the count for the GC summary.
func SweepOrphanLinks(ctx context.Context, d *db.DB) (int64, error) {
	res, err := d.Write.ExecContext(ctx, d.Rebind(
		`DELETE FROM external_links WHERE
		   (owner_kind = 'defect' AND owner_id NOT IN (SELECT id FROM defects))
		   OR (owner_kind = 'testcase' AND owner_id NOT IN (SELECT id FROM test_cases))`))
	if err != nil {
		return 0, fmt.Errorf("gc: orphan external links: %w", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// DeleteOwnersTx deletes every link of one owner kind whose owner_id is
// in the given set — the purge lane's explicit cleanup (no FK cascade:
// the call site owns the transaction and the ordering).
func DeleteOwnersTx(ctx context.Context, ex execer, rebind func(string) string, ownerKind string, ownerIDs []string) error {
	if len(ownerIDs) == 0 {
		return nil
	}
	placeholders := strings.Repeat("?,", len(ownerIDs))
	placeholders = placeholders[:len(placeholders)-1]
	args := make([]any, 0, len(ownerIDs)+1)
	args = append(args, ownerKind)
	for _, id := range ownerIDs {
		args = append(args, id)
	}
	if _, err := ex.ExecContext(ctx, rebind(
		`DELETE FROM external_links WHERE owner_kind = ? AND owner_id IN (`+placeholders+`)`),
		args...); err != nil {
		return fmt.Errorf("delete external links for owners: %w", err)
	}
	return nil
}
