// Case-collaboration vocabulary (openspec add-case-collaboration):
// comments on test CASES, per-case membership/responsibility, and the
// changelog view over the audit plane. Kept in its own file — model.go is
// a shared touchpoint (add-case-collaboration declares this seam).
//
// The row model per the decided storage principle: comments, membership
// and the changelog are relational rows (queried, permission-checked,
// SSE-notified, paginated); only comment attachment BYTES are blobs —
// refs live in case_comment_attachments rows off the comment.
package model

// Case-comment event types (SSE, project topics — the notification router
// subscribes later). Namespaced like the requirement.* registry style;
// defined here, not in internal/events, to keep this change zero-touch on
// the shared registry file (same discipline as internal/triage).
const (
	EventCaseCommentCreated = "case.comment.created"
	EventCaseCommentEdited  = "case.comment.edited"
	EventCaseCommentDeleted = "case.comment.deleted"
	EventCaseMemberAdded    = "case.member.added"
	EventCaseMemberUpdated  = "case.member.updated"
	EventCaseMemberRemoved  = "case.member.removed"
)

// Case-member roles: who is responsible for a test case. owner is
// exactly-one-per-case and optional (the empty state stays empty).
const (
	CaseMemberOwner    = "owner"
	CaseMemberReviewer = "reviewer"
	CaseMemberWatcher  = "watcher"
)

// ValidCaseMemberRole reports whether role is in the membership vocabulary
// (the CHECK constraint in 00024 mirrors this list).
func ValidCaseMemberRole(role string) bool {
	switch role {
	case CaseMemberOwner, CaseMemberReviewer, CaseMemberWatcher:
		return true
	}
	return false
}

// CaseMemberRoles is the complete membership-role vocabulary, in the
// deterministic list order (owner first — the responsibility surface).
var CaseMemberRoles = []string{CaseMemberOwner, CaseMemberReviewer, CaseMemberWatcher}

// Comment body/attachment bounds (write-time guards; the honest 400s of
// the CRUD surface).
const (
	// MaxCommentBodyBytes caps the markdown body. 16 KiB: generous for a
	// comment, far below the audit snapshot bound the changelog renders.
	MaxCommentBodyBytes = 16 << 10
	// MaxCommentAttachments caps refs per comment.
	MaxCommentAttachments = 5
	// MaxCommentAttachmentBytes caps one attachment's decoded bytes
	// (screenshots; the request body carries base64, ~4/3 of this).
	MaxCommentAttachmentBytes = 4 << 20
	// MaxCommentAttachmentNameLen caps a declared attachment name.
	MaxCommentAttachmentNameLen = 256
	// MaxAuthorNameLen caps the captured display name.
	MaxAuthorNameLen = 256
)

// Case-collaboration audit actions (audit_log.action vocabulary; targets
// are 'case:<caseId>' so the changelog read can find them by index-free
// exact match).
const (
	AuditCommentCreate = "case.comment.create"
	AuditCommentEdit   = "case.comment.edit"
	AuditCommentDelete = "case.comment.delete"
	AuditMemberSet     = "case.member.set"
	AuditMemberRemove  = "case.member.remove"
)
