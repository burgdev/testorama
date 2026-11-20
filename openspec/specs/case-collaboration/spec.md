# case-collaboration Specification

## Purpose
TBD - created by archiving change add-case-collaboration. Update Purpose after archive.
## Requirements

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
an append-only audit row targeting the case.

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



### Requirement: Case membership and responsibility

The platform SHALL provide per-case membership rows referencing the
users table with roles owner, reviewer and watcher, display names
captured at write so deployments without login still render, exactly
zero-or-one owner per case, and no forced owner. Assigning a second
owner SHALL refuse with a conflict directing the caller to change the
existing owner's role first. The cases list payload SHALL surface the
current owner (id and display name); removing the owner SHALL return
the case to the empty state. Membership writes SHALL require the
collaboration write scope (editor and above); reads ride the viewer
wildcard. Every membership mutation SHALL emit a `case.member.*`
outbox event in the mutation's transaction and write an audit row
targeting the case. The cases list filter surface SHALL expose the
membership as RSQL set filters — `owner==`, `reviewer==`, `watcher==`
and `member==` (any role) — where `!=`/`=out=` are the honest
complements (an owner-less case matches "not owned by x") and ordering
by a set filter SHALL refuse with a clear 400.

#### Scenario: Exactly one owner

- **WHEN** a case has an owner and a different user is assigned the owner role

- **THEN** the assignment answers 409 naming the existing owner

- **AND** after the current owner is demoted, the new assignment succeeds and the cases list reflects the new owner

#### Scenario: Membership changes surface in the case payload

- **WHEN** an owner is added, changed, or removed

- **THEN** the cases list item for that case carries the new ownerId/ownerName, or omits them when owner-less

#### Scenario: Membership filters on the cases list

- **WHEN** the cases list is filtered `owner==<userId>` or `member=in=(a,b)`

- **THEN** only cases carrying those members answer, and `owner!=<userId>` returns every case NOT owned by that user including owner-less ones



### Requirement: Per-case change log over the audit plane

The platform SHALL render one chronological change log per case,
newest-first and paginated, as a VIEW over the append-only audit
plane — never a separate mutable store. The view SHALL include the
case's comment lifecycle, membership changes, defect/requirement
link changes (matched by the case id inside the audited payload),
and case-field edits (hide/unhide/purge/resurrect rows targeted at
the case), each entry carrying actor, action, field-level
before/after snapshots and timestamp. Reads SHALL require only the
collaboration read scope (the viewer wildcard); the admin audit
surface remains separately gated. Nothing in the change log SHALL be
editable or removable. Comment bodies SHALL also be searchable from
the cases list filter surface: `comment==<term>` matches cases with
at least one live (non-deleted) comment containing the term
(case-insensitive substring; LIKE wildcards in the term are literal;
deleted comment bodies never match).

#### Scenario: Edit-aware chronological shape

- **WHEN** a case accumulates a requirement link, a defect link, membership changes and a comment that is created, edited and deleted

- **THEN** the changelog lists all seven actions newest-first with the comment edit carrying before/after snapshots

- **AND** pagination preserves the honest total

#### Scenario: Case-field edits land in the changelog

- **WHEN** a case is hidden and unhidden (or auto-resurrected by a new ingest)

- **THEN** those actions appear in the changelog newest-first with field-level before/after snapshots, alongside comments and membership rows

- **AND** a `comment==<term>` cases-list filter matches only cases whose live comments contain the term

#### Scenario: Unknown and invisible cases

- **WHEN** the changelog (or comments, members, attachment bytes) is requested for a case that does not exist or lies outside the caller's standing visibility boundary

- **THEN** every surface answers the same 404 as a missing case — reads and writes alike, never an existence oracle



### Requirement: Collaboration respects the visibility boundary
All case-collaboration surfaces — comment reads and writes, attachment byte streams, membership reads and writes, and the changelog — SHALL apply
the case-visibility boundary the cases surface applies: a case visible only in runs outside
the caller's boundary behaves exactly like a missing case. Bypassing roles see the
unfiltered surfaces.

#### Scenario: Bounded viewer

- **WHEN** a viewer bounded to label.platform == im910 requests comments, members or changelog for a case seen only in an elara run

- **THEN** each request answers 404, identical to an unknown case

- **AND** the same requests for an im910-run case succeed, while a bounded editor's write against the hidden case also answers 404
