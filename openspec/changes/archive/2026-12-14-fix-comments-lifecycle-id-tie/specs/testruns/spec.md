# testruns Specification (delta)

## MODIFIED Requirements

### Requirement: Comments on test cases

The platform SHALL provide comments on test CASES as relational rows
(id, case, author with captured display name, markdown body capped at
16 KiB, created/edited timestamps and flag, soft-delete marker), with
a paginated chronological list (oldest first; a descending order
option), creation open to editor-and-above principals, edits
restricted to the author, and deletion allowed to the author or a
maintainer-and-above principal. A deleted comment SHALL remain
visible as an honest placeholder (deleted flag, body withheld,
attachments dropped) and SHALL be counted by the list total; deleted
comments SHALL refuse edits. Comment attachment bytes SHALL live in
the content-addressed blob plane with refs stored on rows hanging off
the comment, capped at 5 attachments of 4 MiB each, and the storage
ledger SHALL count comment refs as live references on every
reconcile, GC mark and orphan path so a live comment's blobs are
never reaped; a missing blob SHALL render an explicit missing marker
and the byte stream SHALL answer 404 — never fabricated bytes.
Deleting a comment SHALL drop its attachment refs and decrement the
ledger in the same transaction. Every comment mutation SHALL emit a
`case.comment.*` outbox event in the mutation's transaction and write
an append-only audit row targeting the case. Comments created sequentially on one test case within the same unix
millisecond, across a backward wall-clock step, sequentially across
service instances, or after pre-existing comments SHALL preserve
deterministic creation order — roots in creation order and each root's
replies in creation order under the default oldest-first list, and
roots reversed with each root's replies reversed under `order=desc` —
never inverting on an identifier tie-break, while single-service
same-millisecond bursts preserve their truthful wall-clock
`created_at` without artificial forward timestamp drift
(`fix-comments-lifecycle-id-tie`).

#### Scenario: Editor comments, viewer reads

- **WHEN** an editor-role user posts a comment on a case and a viewer-role user lists the thread

- **THEN** the create answers 201 and the viewer's list shows the comment with author and captured display name

- **AND** the viewer's own create/edit/delete attempts answer 403

#### Scenario: Edit-then-delete lifecycle stays honest

- **WHEN** the author edits a comment and a maintainer then deletes it

- **THEN** the edit records the edited flag and timestamp with before/after audit snapshots

- **AND** the thread still lists the row as a deleted placeholder (no body, no attachments) counted in the total

- **AND** further edits answer 409 and a second delete answers 409

#### Scenario: Attachment integrity under blob loss

- **WHEN** a comment's blob row and object are removed out from under a live comment

- **THEN** the listing marks the attachment missing and the byte stream answers 404

- **AND** when the comment itself is deleted, its refs drop and the ledger refcounts decrement in the same transaction

#### Scenario: Same-millisecond comments keep creation order

- **WHEN** two or more comments (roots or replies) are created sequentially on one test case within the same unix millisecond, across a backward wall-clock step, or sequentially across two service instances

- **THEN** the chronological list returns roots in creation order and each root's replies in creation order (oldest first), and `order=desc` returns roots in reverse creation order with each root's replies in reverse creation order, never inverting on an identifier tie-break

- **AND** single-service same-millisecond bursts preserve their wall-clock `created_at` without artificial forward timestamp drift
