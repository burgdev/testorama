// Case-collaboration read/write API (openspec add-case-collaboration):
// comments on test CASES (paginated, chronological; author-only edit;
// author-or-maintainer soft delete with the honest "deleted" placeholder),
// per-case membership/responsibility (owner exactly-one-and-optional,
// reviewer, watcher), and the per-case CHANGELOG — a view over the
// append-only audit_log, newest-first. Every mutation writes an outbox
// event in the same transaction (SSE rides the existing project-topic
// stream) and the caller audits with target 'case:<id>'.
//
// Visibility (D5): the case surface gates by a visible-runs boundary, so
// these surfaces apply the same law through the caseCheck below — a case
// outside the caller's boundary behaves EXACTLY like a missing one (the
// write path is not an existence oracle; the same discipline as the
// requirements link surfaces).
package query

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/blobledger"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

// --- wire shapes ------------------------------------------------------------------

// CommentAttachment is one attachment ref of a comment (bytes live in the
// blob plane, content-addressed by hash). Missing marks a ref whose blob
// row is gone — the honest render, never fabricated bytes.
type CommentAttachment struct {
	Name    string `json:"name"`
	Mime    string `json:"mime,omitempty"`
	Size    int64  `json:"size"`
	Hash    string `json:"hash"`
	Ref     string `json:"ref,omitempty"` // blobs/{hash}; "" when missing
	Missing bool   `json:"missing,omitempty"`
}

// CommentItem is one comment row. A soft-deleted comment renders as an
// honest placeholder: deleted=true, body withheld, attachments dropped.
// ParentID names the thread root ("" = a root comment); replies never
// cascade with a deleted parent — they keep rendering under it.
type CommentItem struct {
	ID          string              `json:"id"`
	CaseID      string              `json:"caseId"`
	ParentID    string              `json:"parentId,omitempty"`
	Author      string              `json:"author"`
	AuthorName  string              `json:"authorName"`
	Body        string              `json:"body"`
	CreatedAt   int64               `json:"createdAt"`
	EditedAt    int64               `json:"editedAt,omitempty"`
	Edited      bool                `json:"edited"`
	Deleted     bool                `json:"deleted"`
	DeletedAt   int64               `json:"deletedAt,omitempty"`
	DeletedBy   string              `json:"deletedBy,omitempty"`
	Attachments []CommentAttachment `json:"attachments"`
}

// CaseMemberItem is one membership row. DisplayName was captured at write
// (renders even when the user row is gone); Login resolves at read when
// the user still exists.
type CaseMemberItem struct {
	CaseID      string `json:"caseId"`
	UserID      string `json:"userId"`
	Role        string `json:"role"`
	DisplayName string `json:"displayName"`
	Login       string `json:"login,omitempty"`
	AddedAt     int64  `json:"addedAt"`
	AddedBy     string `json:"addedBy"`
	UpdatedAt   int64  `json:"updatedAt,omitempty"`
	UpdatedBy   string `json:"updatedBy,omitempty"`
}

// ChangelogEntry is one audit row rendered for the per-case changelog —
// the raw append-only record (actor, action, before/after snapshot),
// never editable, never summarized away.
type ChangelogEntry struct {
	ID        string          `json:"id"`
	Actor     string          `json:"actor"`
	Action    string          `json:"action"`
	Before    json.RawMessage `json:"before,omitempty"`
	After     json.RawMessage `json:"after,omitempty"`
	SourceIP  string          `json:"sourceIp,omitempty"`
	CreatedAt int64           `json:"createdAt"`
}

// --- case existence under the boundary ---------------------------------------------

// caseCheck renders the boundary-gated case lookup shared by every
// collaboration surface: a case only in INVISIBLE runs is the SAME 404 as
// a missing case. Returns the query plus its ARG PREFIX (the CTE's
// project + boundary args when a boundary applies; empty otherwise) —
// the caller appends (caseID, project).
func (s *Service) caseCheck(ctx context.Context, org, project string) (string, []any, *ingest.APIError) {
	vis, aerr := s.visibility(ctx, org, project)
	if aerr != nil {
		return "", nil, aerr
	}
	frag, vargs, aerr := visFragment(vis)
	if aerr != nil {
		return "", nil, aerr
	}
	if frag == "" {
		// The hidden-entity seam (add-deletion-hiding): a hidden case is a
		// missing case on every case surface — comments/members/changelog
		// included ("a hidden case's rows leave the case surfaces").
		return `SELECT 1 FROM test_cases WHERE id = ? AND project_id = ? AND hidden = 0 AND org_id = ?`, nil, nil
	}
	// Boundary CTE mirrors visCaseFragment (query/visibility.go): hidden
	// runs' results and hidden results never make a case visible.
	q := "WITH visible_cases AS (SELECT DISTINCT r.case_id FROM test_results r " +
		"JOIN testruns l ON l.id = r.testrun_id WHERE r.project_id = ? AND r.hidden = 0 AND l.hidden = 0 AND r.org_id = ? AND " + frag + ") " +
		"SELECT 1 FROM test_cases WHERE id = ? AND project_id = ? AND hidden = 0 AND org_id = ? " +
		"AND id IN (SELECT case_id FROM visible_cases)"
	return q, append(append([]any{project}, orgArgs(org)...), vargs...), nil
}

// caseVisible resolves the lookup on the read pool: 404 for missing AND
// boundary-invisible cases alike.
func (s *Service) caseVisible(ctx context.Context, org, project, caseID string) *ingest.APIError {
	q, cargs, aerr := s.caseCheck(ctx, org, project)
	if aerr != nil {
		return aerr
	}
	args := append(append([]any{}, cargs...), caseID, project)
	args = append(args, orgArgs(org)...)
	var one int
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(q), args...).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return notFound("case", caseID)
	}
	if err != nil {
		return s.internalQ(err)
	}
	return nil
}

// EnsureCaseVisible is the public case gate for case-owned child
// surfaces outside this package (add-defect-typed-links: the testcase
// extlinks routes): the same 404 for missing AND boundary-invisible
// cases every collab read carries — the no-leak law, one seam.
func (s *Service) EnsureCaseVisible(ctx context.Context, org, project, caseID string) *ingest.APIError {
	return s.caseVisible(ctx, org, project, caseID)
}

// --- comments ----------------------------------------------------------------------

// nowMsCollab is the plane's clock.
func nowMsCollab() int64 { return time.Now().UnixMilli() }

// encodeCommentID packs [48-bit ms][48-bit nonce][32-bit seq] into 32
// lowercase hex chars (ids.EventSequencer's layout without narrowing byte
// shifts). Negative ms clamps to 0.
func encodeCommentID(ms int64, nonce [6]byte, seq uint32) string {
	if ms < 0 {
		ms = 0
	}
	var b [16]byte
	binary.BigEndian.PutUint64(b[:8], uint64(ms)<<16)
	copy(b[6:12], nonce[:])
	binary.BigEndian.PutUint32(b[12:16], seq)
	return hex.EncodeToString(b[:])
}

// nextCommentStamp mints a strictly ordered (id, created_at) pair for a new
// case comment (openspec fix-comments-lifecycle-id-tie). Single-service
// bursts keep truthful wall-clock created_at (0 ms drift) while commentSeq
// increments without resetting across ms ticks; backward clock steps clamp
// to commentLastMs. When a prior comment tail exists on this case, only
// this row is floored past (prevCreatedAt, prevID) without mutating
// commentLastMs so one case's outlier timestamp never poisons another case.
func (s *Service) nextCommentStamp(hasPrev bool, prevCreatedAt int64, prevID string) (string, int64) {
	s.commentMu.Lock()
	defer s.commentMu.Unlock()
	if !s.commentNonceReady {
		if _, err := rand.Read(s.commentNonce[:]); err != nil {
			panic(fmt.Sprintf("query: crypto/rand failed: %v", err))
		}
		s.commentNonceReady = true
	}
	nowFn := s.commentNow
	if nowFn == nil {
		nowFn = nowMsCollab
	}
	now := nowFn()
	if now > s.commentLastMs {
		s.commentLastMs = now
	} else {
		now = s.commentLastMs
	}
	s.commentSeq++
	if s.commentSeq == 0 {
		s.commentLastMs++
		now = s.commentLastMs
		s.commentSeq = 1
	}
	id := encodeCommentID(now, s.commentNonce, s.commentSeq)
	if hasPrev {
		if now < prevCreatedAt {
			now = prevCreatedAt
			id = encodeCommentID(now, s.commentNonce, s.commentSeq)
		}
		if now == prevCreatedAt && id <= prevID {
			now = prevCreatedAt + 1
			id = encodeCommentID(now, s.commentNonce, s.commentSeq)
		}
	}
	return id, now
}

// CommentInput is one validated attachment ref at create time — the
// handler landed the bytes through the ledger-aware door and passes the
// content address.
type CommentInput struct {
	Name string
	Mime string
	Size int64
	Hash string
}

// toNullString maps "" to SQL NULL (the parent_id column's root form).
func toNullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

// CreateComment validates and inserts one comment (body + attachment
// refs) with its ledger bumps and the case.comment.created event in one
// transaction. actor is the principal actor string; authorName the
// captured display name. parentID "" posts a ROOT; a non-empty parent
// must be a ROOT of THE SAME CASE (no reply-to-reply, no cross-case
// parents — a foreign parent is the same 404 as a missing one); a
// deleted parent still accepts replies (the placeholder holds them).
func (s *Service) CreateComment(ctx context.Context, org, project, caseID, actor, authorName string,
	body string, atts []CommentInput, parentID string) (*CommentItem, *ingest.APIError) {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil, badReq("bad-comment-body", "a comment needs a body")
	}
	if len(body) > model.MaxCommentBodyBytes {
		return nil, badReq("bad-comment-body", "body longer than %d chars", model.MaxCommentBodyBytes)
	}
	if len(atts) > model.MaxCommentAttachments {
		return nil, badReq("bad-comment-attachments", "at most %d attachments per comment", model.MaxCommentAttachments)
	}
	if aerr := s.caseVisible(ctx, org, project, caseID); aerr != nil {
		return nil, aerr
	}
	if parentID != "" {
		var parentParent sql.NullString
		err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT parent_id FROM case_comments WHERE id = ? AND case_id = ? AND project_id = ? AND org_id = ?`),
			parentID, caseID, project, org).Scan(&parentParent)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFound("comment", parentID)
		}
		if err != nil {
			return nil, s.internalQ(err)
		}
		if parentParent.Valid && parentParent.String != "" {
			return nil, badReq("bad-comment-parent",
				"threads are one level deep: reply to the thread's root comment")
		}
	}
	if authorName = trimTo(authorName, model.MaxAuthorNameLen); authorName == "" {
		authorName = actor
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	var prevCreatedAt int64
	var prevID string
	hasPrev := true
	if err := tx.QueryRowContext(ctx, s.db.Rebind(`
		SELECT created_at, id FROM case_comments
		WHERE case_id = ? AND project_id = ? AND org_id = ?
		ORDER BY created_at DESC, id DESC LIMIT 1`),
		caseID, project, org).Scan(&prevCreatedAt, &prevID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			hasPrev = false
		} else {
			return nil, s.internalQ(err)
		}
	}
	id, now := s.nextCommentStamp(hasPrev, prevCreatedAt, prevID)
	parent := toNullString(parentID)
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO case_comments (id, org_id, project_id, case_id, author, author_name, body, parent_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		id, org, project, caseID, actor, authorName, body, parent, now); err != nil {
		if isForeignKeyErrReq(err) {
			return nil, notFound("case", caseID)
		}
		return nil, s.internalQ(err)
	}
	for _, a := range atts {
		res, err := tx.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO case_comment_attachments (comment_id, org_id, name, mime, size, hash, ref)
			VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (comment_id, name, hash) DO NOTHING`),
			id, org, a.Name, a.Mime, a.Size, a.Hash, storage.BlobKey(org, a.Hash))
		if err != nil {
			return nil, s.internalQ(err)
		}
		if n, rerr := res.RowsAffected(); rerr == nil && n == 1 {
			// Ledger: one live ref gained — keyed (org_id, hash), cross-org
			// dedupe forbidden (rule 7b). blobledger.Ref is the owning seam
			// (fable B3-04): the full upsert, compressed-size heal included
			// (the old local copy wrote compressed_size 0 and never healed).
			if err := blobledger.Ref(ctx, tx, s.db.Rebind, org, a.Hash, a.Size, 0, now); err != nil {
				return nil, s.internalQ(err)
			}
		}
	}
	seq := ids.NewEventSequencer()
	if err := s.emitReqEvent(ctx, tx, seq, model.EventCaseCommentCreated, project, actor,
		map[string]any{"caseId": caseID, "commentId": id, "author": actor}); err != nil {
		return nil, s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	return s.GetComment(ctx, org, project, caseID, id)
}

// GetComment reads one live-or-deleted comment with its attachment refs.
func (s *Service) GetComment(ctx context.Context, org, project, caseID, commentID string) (*CommentItem, *ingest.APIError) {
	if aerr := s.caseVisible(ctx, org, project, caseID); aerr != nil {
		return nil, aerr
	}
	it, aerr := s.getCommentRow(ctx, org, project, caseID, commentID)
	if aerr != nil {
		return nil, aerr
	}
	atts, aerr := s.commentAttachments(ctx, org, []string{commentID}, !it.Deleted)
	if aerr != nil {
		return nil, aerr
	}
	it.Attachments = atts[commentID]
	if it.Attachments == nil {
		it.Attachments = []CommentAttachment{}
	}
	return it, nil
}

// getCommentRow reads the bare row (no attachments).
func (s *Service) getCommentRow(ctx context.Context, org, project, caseID, commentID string) (*CommentItem, *ingest.APIError) {
	row := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT id, case_id, parent_id, author, author_name, body, created_at, edited_at, edited,
		       deleted_at, deleted_by
		FROM case_comments WHERE id = ? AND case_id = ? AND project_id = ? AND org_id = ?`),
		commentID, caseID, project, org)
	var it CommentItem
	var edited int
	var parent sql.NullString
	var deletedAt sql.NullInt64
	if err := row.Scan(&it.ID, &it.CaseID, &parent, &it.Author, &it.AuthorName, &it.Body, &it.CreatedAt,
		&it.EditedAt, &edited, &deletedAt, &it.DeletedBy); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFound("comment", commentID)
		}
		return nil, s.internalQ(err)
	}
	it.Edited = edited == 1
	it.ParentID = parent.String
	if deletedAt.Valid {
		it.Deleted = true
		it.DeletedAt = deletedAt.Int64
		it.Body = "" // withheld: the placeholder is honest, the text is gone
	}
	return &it, nil
}

// commentAttachments loads the refs of the given comment ids and resolves
// each hash's blob presence (the honest missing flag). includeRef=false
// (deleted comments) answers an empty set.
func (s *Service) commentAttachments(ctx context.Context, org string, commentIDs []string, includeRef bool) (map[string][]CommentAttachment, *ingest.APIError) {
	out := map[string][]CommentAttachment{}
	if !includeRef || len(commentIDs) == 0 {
		return out, nil
	}
	ph := make([]string, len(commentIDs))
	args := make([]any, len(commentIDs))
	for i, id := range commentIDs {
		ph[i] = "?"
		args[i] = id
	}
	q := `SELECT comment_id, name, mime, size, hash FROM case_comment_attachments
		WHERE comment_id IN (` + strings.Join(ph, ", ") + `) ORDER BY comment_id, name, hash`
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	var hashes []string
	byComment := map[string][]CommentAttachment{}
	for rows.Next() {
		var id string
		var a CommentAttachment
		if err := rows.Scan(&id, &a.Name, &a.Mime, &a.Size, &a.Hash); err != nil {
			return nil, s.internalQ(err)
		}
		byComment[id] = append(byComment[id], a)
		hashes = append(hashes, a.Hash)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	// Blob-presence probe: refs whose ledger row is gone render missing
	// (never fabricated bytes, never a stranded render).
	live := map[string]bool{}
	if len(hashes) > 0 {
		hph := make([]string, len(hashes))
		hargs := make([]any, len(hashes))
		for i, h := range hashes {
			hph[i] = "?"
			hargs[i] = h
		}
		hq := `SELECT hash FROM blobs WHERE org_id = ? AND hash IN (` + strings.Join(hph, ", ") + `)`
		hargs = append([]any{org}, hargs...)
		hrows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(hq), hargs...)
		if err != nil {
			return nil, s.internalQ(err)
		}
		defer func() { _ = hrows.Close() }()
		for hrows.Next() {
			var h string
			if err := hrows.Scan(&h); err != nil {
				return nil, s.internalQ(err)
			}
			live[h] = true
		}
		if err := hrows.Err(); err != nil {
			return nil, s.internalQ(err)
		}
	}
	for id, refs := range byComment {
		list := make([]CommentAttachment, 0, len(refs))
		for _, a := range refs {
			if live[a.Hash] {
				a.Ref = storage.BlobKey(org, a.Hash)
			} else {
				a.Missing = true
			}
			list = append(list, a)
		}
		out[id] = list
	}
	return out, nil
}

// ListComments serves the case's comment THREADS: the page walks ROOTS
// chronologically (order=desc flips root order for the newest-first
// "load earlier" walk); every reply of a paged root rides with it,
// oldest-first under its parent — a page is never cut mid-thread. total
// counts live + deleted comments (the feed is honest about deletions);
// page carries the ROOT total for the pager.
func (s *Service) ListComments(ctx context.Context, org, project, caseID string, limit, offset int, desc bool) ([]CommentItem, int64, int64, *ingest.APIError) {
	if aerr := s.caseVisible(ctx, org, project, caseID); aerr != nil {
		return nil, 0, 0, aerr
	}
	if limit <= 0 {
		limit = DefaultLimit
	}
	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM case_comments WHERE case_id = ? AND project_id = ? AND org_id = ?`),
		caseID, project, org).Scan(&total); err != nil {
		return nil, 0, 0, s.internalQ(err)
	}
	var totalRoots int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM case_comments WHERE case_id = ? AND project_id = ? AND org_id = ? AND parent_id IS NULL`),
		caseID, project, org).Scan(&totalRoots); err != nil {
		return nil, 0, 0, s.internalQ(err)
	}
	dir := "ASC"
	if desc {
		dir = "DESC"
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT id, case_id, parent_id, author, author_name, body, created_at, edited_at, edited,
		       deleted_at, deleted_by
		FROM case_comments WHERE case_id = ? AND project_id = ? AND org_id = ? AND parent_id IS NULL
		ORDER BY created_at `+dir+`, id `+dir+` LIMIT ? OFFSET ?`),
		caseID, project, org, limit, offset)
	if err != nil {
		return nil, 0, 0, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	var items []CommentItem
	var rootIDs []string
	for rows.Next() {
		var it CommentItem
		var edited int
		var parent sql.NullString
		var deletedAt sql.NullInt64
		if err := rows.Scan(&it.ID, &it.CaseID, &parent, &it.Author, &it.AuthorName, &it.Body, &it.CreatedAt,
			&it.EditedAt, &edited, &deletedAt, &it.DeletedBy); err != nil {
			return nil, 0, 0, s.internalQ(err)
		}
		it.Edited = edited == 1
		it.ParentID = parent.String
		if deletedAt.Valid {
			it.Deleted = true
			it.DeletedAt = deletedAt.Int64
			it.Body = ""
		}
		items = append(items, it)
		rootIDs = append(rootIDs, it.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, 0, s.internalQ(err)
	}
	// replies of the page's roots ride with them (one probe; ordered
	// under the ROOT page's direction so desc pages read newest-first
	// thread, replies asc within the root — a thread never splits)
	replyDir := "ASC"
	if desc {
		replyDir = "DESC"
	}
	var replies []CommentItem
	var replyIDs []string
	if len(rootIDs) > 0 {
		ph := make([]string, len(rootIDs))
		args := make([]any, 0, len(rootIDs)+3)
		args = append(args, caseID, project, org)
		for i, id := range rootIDs {
			ph[i] = "?"
			args = append(args, id)
		}
		q := `SELECT id, case_id, parent_id, author, author_name, body, created_at, edited_at, edited,
		       deleted_at, deleted_by
		FROM case_comments WHERE case_id = ? AND project_id = ? AND org_id = ? AND parent_id IN (` +
			strings.Join(ph, ", ") + `)
		ORDER BY created_at ` + replyDir + `, id ` + replyDir
		rrows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
		if err != nil {
			return nil, 0, 0, s.internalQ(err)
		}
		defer func() { _ = rrows.Close() }()
		for rrows.Next() {
			var it CommentItem
			var edited int
			var parent sql.NullString
			var deletedAt sql.NullInt64
			if err := rrows.Scan(&it.ID, &it.CaseID, &parent, &it.Author, &it.AuthorName, &it.Body, &it.CreatedAt,
				&it.EditedAt, &edited, &deletedAt, &it.DeletedBy); err != nil {
				return nil, 0, 0, s.internalQ(err)
			}
			it.Edited = edited == 1
			it.ParentID = parent.String
			if deletedAt.Valid {
				it.Deleted = true
				it.DeletedAt = deletedAt.Int64
				it.Body = ""
			}
			replies = append(replies, it)
			replyIDs = append(replyIDs, it.ID)
		}
		if err := rrows.Err(); err != nil {
			return nil, 0, 0, s.internalQ(err)
		}
	}
	// interleave: after each root, its replies (the root's direction)
	ids := append(append([]string{}, rootIDs...), replyIDs...)
	atts, aerr := s.commentAttachments(ctx, org, ids, true)
	if aerr != nil {
		return nil, 0, 0, aerr
	}
	out := make([]CommentItem, 0, len(items)+len(replies))
	byRoot := map[string][]CommentItem{}
	for _, r := range replies {
		byRoot[r.ParentID] = append(byRoot[r.ParentID], r)
	}
	for _, root := range items {
		out = append(out, root)
		out = append(out, byRoot[root.ID]...)
	}
	for i := range out {
		if out[i].Deleted {
			out[i].Attachments = []CommentAttachment{}
			continue
		}
		if a, ok := atts[out[i].ID]; ok {
			out[i].Attachments = a
		} else {
			out[i].Attachments = []CommentAttachment{}
		}
	}
	return out, total, totalRoots, nil
}

// EditComment patches the body (author only). The row's edited flag and
// edited_at record the change; the event and the audit row carry the
// before/after.
func (s *Service) EditComment(ctx context.Context, org, project, caseID, commentID, actor, body string) (*CommentItem, *ingest.APIError) {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil, badReq("bad-comment-body", "a comment needs a body")
	}
	if len(body) > model.MaxCommentBodyBytes {
		return nil, badReq("bad-comment-body", "body longer than %d chars", model.MaxCommentBodyBytes)
	}
	if aerr := s.caseVisible(ctx, org, project, caseID); aerr != nil {
		return nil, aerr
	}
	cur, aerr := s.getCommentRow(ctx, org, project, caseID, commentID)
	if aerr != nil {
		return nil, aerr
	}
	if cur.Deleted {
		return nil, &ingest.APIError{Status: 409, Code: "comment-deleted",
			Message:  "the comment is deleted — deleted comments cannot be edited",
			Guidance: "post a new comment instead"}
	}
	if cur.Author != actor {
		return nil, &ingest.APIError{Status: 403, Code: "comment-not-author",
			Message:  "only the comment's author may edit it",
			Guidance: "the author is " + cur.Author}
	}
	now := nowMsCollab()
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
		UPDATE case_comments SET body = ?, edited = 1, edited_at = ?
		WHERE id = ? AND case_id = ? AND project_id = ? AND org_id = ? AND deleted_at IS NULL`),
		body, now, commentID, caseID, project, org); err != nil {
		return nil, s.internalQ(err)
	}
	seq := ids.NewEventSequencer()
	if err := s.emitReqEvent(ctx, tx, seq, model.EventCaseCommentEdited, project, actor,
		map[string]any{"caseId": caseID, "commentId": commentID}); err != nil {
		return nil, s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	return s.GetComment(ctx, org, project, caseID, commentID)
}

// DeleteComment soft-deletes (author or moderator). The refs drop and the
// ledger decrements in the same transaction — a deleted comment pins no
// storage; the row stays as the honest placeholder.
func (s *Service) DeleteComment(ctx context.Context, org, project, caseID, commentID, actor string, moderator bool) *ingest.APIError {
	if aerr := s.caseVisible(ctx, org, project, caseID); aerr != nil {
		return aerr
	}
	cur, aerr := s.getCommentRow(ctx, org, project, caseID, commentID)
	if aerr != nil {
		return aerr
	}
	if cur.Author != actor && !moderator {
		return &ingest.APIError{Status: 403, Code: "comment-delete-denied",
			Message:  "only the author or a maintainer may delete a comment",
			Guidance: "the author is " + cur.Author}
	}
	if cur.Deleted {
		return &ingest.APIError{Status: 409, Code: "comment-deleted",
			Message: "the comment is already deleted"}
	}
	now := nowMsCollab()
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
		UPDATE case_comments SET deleted_at = ?, deleted_by = ?
		WHERE id = ? AND case_id = ? AND project_id = ? AND org_id = ? AND deleted_at IS NULL`),
		now, actor, commentID, caseID, project, org); err != nil {
		return s.internalQ(err)
	}
	// Drop the refs + decrement the ledger per live ref.
	rows, err := tx.QueryContext(ctx, s.db.Rebind(
		`SELECT hash FROM case_comment_attachments WHERE comment_id = ?`), commentID)
	if err != nil {
		return s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	var hashes []string
	for rows.Next() {
		var h string
		if err := rows.Scan(&h); err != nil {
			return s.internalQ(err)
		}
		hashes = append(hashes, h)
	}
	if err := rows.Err(); err != nil {
		return s.internalQ(err)
	}
	if len(hashes) > 0 {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`DELETE FROM case_comment_attachments WHERE comment_id = ?`), commentID); err != nil {
			return s.internalQ(err)
		}
		for _, h := range hashes {
			if err := blobledger.Unref(ctx, tx, s.db.Rebind, org, h); err != nil {
				return s.internalQ(err)
			}
		}
	}
	seq := ids.NewEventSequencer()
	if err := s.emitReqEvent(ctx, tx, seq, model.EventCaseCommentDeleted, project, actor,
		map[string]any{"caseId": caseID, "commentId": commentID, "by": actor}); err != nil {
		return s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return s.internalQ(err)
	}
	return nil
}

// CommentAttachmentRef resolves one ref by (comment, hash) for the byte
// stream — the serve path; missing blobs are the caller's honest 404.
func (s *Service) CommentAttachmentRef(ctx context.Context, org, project, caseID, commentID, hash string) (*CommentAttachment, *ingest.APIError) {
	if aerr := s.caseVisible(ctx, org, project, caseID); aerr != nil {
		return nil, aerr
	}
	var a CommentAttachment
	var deletedAt sql.NullInt64
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT a.name, a.mime, a.size, a.hash, c.deleted_at
		FROM case_comment_attachments a
		JOIN case_comments c ON c.id = a.comment_id
		WHERE a.comment_id = ? AND a.hash = ? AND c.case_id = ? AND c.project_id = ? AND c.org_id = ?`),
		commentID, hash, caseID, project, org).Scan(&a.Name, &a.Mime, &a.Size, &a.Hash, &deletedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("comment-attachment", hash)
	}
	if err != nil {
		return nil, s.internalQ(err)
	}
	if deletedAt.Valid {
		return nil, notFound("comment-attachment", hash) // deleted comment: refs are gone
	}
	return &a, nil
}

// --- membership --------------------------------------------------------------------

// memberRoleRank orders the member list (owner, reviewer, watcher, then name).
func memberRoleRank(role string) int {
	for i, r := range model.CaseMemberRoles {
		if r == role {
			return i
		}
	}
	return len(model.CaseMemberRoles)
}

// ListMembers reads the case's membership (deterministic order).
func (s *Service) ListMembers(ctx context.Context, org, project, caseID string) ([]CaseMemberItem, *ingest.APIError) {
	if aerr := s.caseVisible(ctx, org, project, caseID); aerr != nil {
		return nil, aerr
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT m.case_id, m.user_id, m.role, m.display_name,
		       COALESCE(u.login, ''), m.added_at, m.added_by, m.updated_at, m.updated_by
		FROM case_members m
		LEFT JOIN users u ON u.id = m.user_id
		WHERE m.case_id = ?`), caseID)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	var out []CaseMemberItem
	for rows.Next() {
		var m CaseMemberItem
		if err := rows.Scan(&m.CaseID, &m.UserID, &m.Role, &m.DisplayName, &m.Login,
			&m.AddedAt, &m.AddedBy, &m.UpdatedAt, &m.UpdatedBy); err != nil {
			return nil, s.internalQ(err)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := memberRoleRank(out[i].Role), memberRoleRank(out[j].Role)
		if ri != rj {
			return ri < rj
		}
		if out[i].DisplayName != out[j].DisplayName {
			return out[i].DisplayName < out[j].DisplayName
		}
		return out[i].UserID < out[j].UserID
	})
	return out, nil
}

// PutMember upserts one membership row (role owner|reviewer|watcher).
// Owner is exactly-one-per-case: a second owner refuses with 409 (the
// caller demotes or replaces the existing owner first — no silent
// transfer). Returns the member item, whether the row was created, and
// the previous role ("" when created).
func (s *Service) PutMember(ctx context.Context, org, project, caseID, userID, role, actor string) (*CaseMemberItem, bool, string, *ingest.APIError) {
	if !model.ValidCaseMemberRole(role) {
		return nil, false, "", badReq("bad-member-role",
			"role must be owner|reviewer|watcher, got %q", role)
	}
	if aerr := s.caseVisible(ctx, org, project, caseID); aerr != nil {
		return nil, false, "", aerr
	}
	// User existence + the write-time display-name capture (auth=none
	// deployments still render: the name lives on the row).
	var displayName string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT display_name FROM users WHERE id = ?`), userID).Scan(&displayName)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, "", notFound("user", userID)
	}
	if err != nil {
		return nil, false, "", s.internalQ(err)
	}
	if displayName = trimTo(displayName, model.MaxAuthorNameLen); displayName == "" {
		displayName = userID
	}
	var prevRole string
	var exists bool
	err = s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT role FROM case_members WHERE case_id = ? AND user_id = ?`), caseID, userID).Scan(&prevRole)
	if errors.Is(err, sql.ErrNoRows) {
		exists = false
	} else if err != nil {
		return nil, false, "", s.internalQ(err)
	} else {
		exists = true
	}
	if role == model.CaseMemberOwner && (!exists || prevRole != model.CaseMemberOwner) {
		// A DIFFERENT owner row would break exactly-one.
		var one int
		if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT 1 FROM case_members WHERE case_id = ? AND role = 'owner' AND user_id <> ?`),
			caseID, userID).Scan(&one); err == nil {
			return nil, false, "", &ingest.APIError{Status: 409, Code: "case-owner-exists",
				Message:  "the case already has an owner",
				Guidance: "change the existing owner's role first (PUT …/members/{owner} with reviewer|watcher), then set the new owner"}
		} else if !errors.Is(err, sql.ErrNoRows) {
			return nil, false, "", s.internalQ(err)
		}
	}
	now := nowMsCollab()
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, "", s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO case_members (org_id, case_id, user_id, role, display_name, added_at, added_by, updated_at, updated_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, 0, '')
		ON CONFLICT (case_id, user_id) DO UPDATE SET
			role = excluded.role, display_name = excluded.display_name,
			updated_at = excluded.added_at, updated_by = excluded.added_by`),
		org, caseID, userID, role, displayName, now, actor); err != nil {
		return nil, false, "", s.internalQ(err)
	}
	typ := model.EventCaseMemberAdded
	if exists {
		typ = model.EventCaseMemberUpdated
	}
	seq := ids.NewEventSequencer()
	if err := s.emitReqEvent(ctx, tx, seq, typ, project, actor,
		map[string]any{"caseId": caseID, "userId": userID, "role": role}); err != nil {
		return nil, false, "", s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, false, "", s.internalQ(err)
	}
	return &CaseMemberItem{
		CaseID: caseID, UserID: userID, Role: role, DisplayName: displayName,
		AddedAt: now, AddedBy: actor,
		UpdatedAt: func() int64 {
			if exists {
				return now
			}
			return 0
		}(),
		UpdatedBy: func() string {
			if exists {
				return actor
			}
			return ""
		}(),
	}, !exists, prevRole, nil
}

// RemoveMember drops one membership row (404 when absent).
func (s *Service) RemoveMember(ctx context.Context, org, project, caseID, userID, actor string) *ingest.APIError {
	if aerr := s.caseVisible(ctx, org, project, caseID); aerr != nil {
		return aerr
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM case_members WHERE case_id = ? AND user_id = ?`), caseID, userID)
	if err != nil {
		return s.internalQ(err)
	}
	if n, rerr := res.RowsAffected(); rerr == nil && n == 0 {
		return notFound("case-member", userID)
	}
	seq := ids.NewEventSequencer()
	if err := s.emitReqEvent(ctx, tx, seq, model.EventCaseMemberRemoved, project, actor,
		map[string]any{"caseId": caseID, "userId": userID}); err != nil {
		return s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return s.internalQ(err)
	}
	return nil
}

// CaseOwner resolves the owner subqueries for the cases-list enrichment
// (minimal seam: one IN-list probe per page, no per-row subqueries).
func (s *Service) CaseOwner(ctx context.Context, caseIDs []string) (map[string]CaseMemberItem, error) {
	out := map[string]CaseMemberItem{}
	if len(caseIDs) == 0 {
		return out, nil
	}
	ph := make([]string, len(caseIDs))
	args := make([]any, len(caseIDs))
	for i, id := range caseIDs {
		ph[i] = "?"
		args[i] = id
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT case_id, user_id, display_name FROM case_members
		WHERE role = 'owner' AND case_id IN (`+strings.Join(ph, ", ")+`)`), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var m CaseMemberItem
		if err := rows.Scan(&m.CaseID, &m.UserID, &m.DisplayName); err != nil {
			return nil, err
		}
		out[m.CaseID] = m
	}
	return out, rows.Err()
}

// --- the changelog (a view over audit_log) ------------------------------------------

// changelogLinkActions are the audit actions of OTHER surfaces whose
// payload carries a case id (the union below finds them by the quoted id
// inside the bounded JSON snapshot — ids are 32-hex tokens, so a quoted
// match cannot false-positive).
var changelogLinkActions = []string{"requirement.link", "requirement.unlink", "defect.link", "defect.unlink"}

// changelogTargets are the audit target forms that address a case:
// `case:<id>` (the collaboration vocabulary) and `testcase:<id>` (the
// case-field edits the hiding plane writes: hide/unhide/purge/resurrect
// carry field-level before/after). Slice 3.3: case-field edits land in
// the changelog; manual-authoring edits join the same target when that
// feature exists.
func changelogTargets(caseID string) []any { return []any{"case:" + caseID, "testcase:" + caseID} }

// CaseChangelog renders the per-case change log: the audit rows targeted
// at this case (collaboration actions + case-field edits) UNION the
// link-mutation rows mentioning it, newest-first, paginated. Audit rows
// are append-only and actor-attributed — this read never edits, never
// summarizes.
func (s *Service) CaseChangelog(ctx context.Context, org, project, caseID string, limit, offset int) ([]ChangelogEntry, int64, *ingest.APIError) {
	if aerr := s.caseVisible(ctx, org, project, caseID); aerr != nil {
		return nil, 0, aerr
	}
	if limit <= 0 {
		limit = DefaultLimit
	}
	ph := make([]string, 0, len(changelogLinkActions))
	args := make([]any, 0, len(changelogLinkActions)+4)
	for _, a := range changelogLinkActions {
		ph = append(ph, "?")
		args = append(args, a)
	}
	likeNew := `%"` + caseID + `"%`
	likeOld := likeNew
	linkWhere := `action IN (` + strings.Join(ph, ", ") + `) AND (new_value LIKE ? OR old_value LIKE ?)`
	countQ := `SELECT COUNT(*) FROM audit_log WHERE target IN (?, ?)
		UNION ALL SELECT COUNT(*) FROM audit_log WHERE ` + linkWhere
	countArgs := append(changelogTargets(caseID), args...)
	countArgs = append(countArgs, likeNew, likeOld)
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(countQ), countArgs...)
	if err != nil {
		return nil, 0, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	var total int64
	for rows.Next() {
		var n int64
		if err := rows.Scan(&n); err != nil {
			return nil, 0, s.internalQ(err)
		}
		total += n
	}
	if err := rows.Err(); err != nil {
		return nil, 0, s.internalQ(err)
	}

	listQ := `SELECT id, actor, action, old_value, new_value, source_ip, created_at
		FROM audit_log WHERE target IN (?, ?)
		UNION ALL SELECT id, actor, action, old_value, new_value, source_ip, created_at
		FROM audit_log WHERE ` + linkWhere + `
		ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`
	listArgs := append(changelogTargets(caseID), args...)
	listArgs = append(listArgs, likeNew, likeOld, limit, offset)
	lrows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(listQ), listArgs...)
	if err != nil {
		return nil, 0, s.internalQ(err)
	}
	defer func() { _ = lrows.Close() }()
	out := []ChangelogEntry{}
	for lrows.Next() {
		var e ChangelogEntry
		var before, after string
		if err := lrows.Scan(&e.ID, &e.Actor, &e.Action, &before, &after, &e.SourceIP, &e.CreatedAt); err != nil {
			return nil, 0, s.internalQ(err)
		}
		e.Before = rawJSONOrString(before)
		e.After = rawJSONOrString(after)
		out = append(out, e)
	}
	if err := lrows.Err(); err != nil {
		return nil, 0, s.internalQ(err)
	}
	return out, total, nil
}

// rawJSONOrString renders an audit snapshot: valid JSON passes through
// verbatim, anything else becomes an honest JSON string.
func rawJSONOrString(s string) json.RawMessage {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	if json.Valid([]byte(s)) {
		return json.RawMessage(s)
	}
	b, err := json.Marshal(s)
	if err != nil {
		return json.RawMessage(`"unrenderable"`)
	}
	return json.RawMessage(b)
}

// trimTo bounds s to n bytes (rune-safe).
func trimTo(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	r := []rune(s)
	for len(string(r)) > n && len(r) > 0 {
		r = r[:len(r)-1]
	}
	return string(r)
}
