-- +goose Up
-- Case collaboration (openspec add-case-collaboration): comments on test
-- CASES, per-case membership/responsibility, and the changelog view over
-- the audit plane. Storage principle (decided in the proposal):
-- relational rows for the queried/permission-checked/SSE-notified entity
-- data; blobs only for comment attachment BYTES — the refs live in
-- case_comment_attachments rows hanging off the comment (the "comment row
-- holds refs" principle), so the blobs-ledger reconcile can count them
-- with portable set SQL (a JSON column could not be scanned portably).
--
-- Portability rules (architecture §3.1): TEXT ids, BIGINT unix-ms,
-- INTEGER 0/1 booleans, TEXT JSON; partial indexes OK (SQLite 3.8+,
-- Postgres 9.0+).

-- Comments on test cases (result-level commentary stays a triage concern
-- — defect occurrences already carry context). Soft-delete: the row
-- survives as an honest "deleted" placeholder in the feed; deleting also
-- drops its attachment refs (and decrements the blobs ledger) so a dead
-- comment cannot pin storage forever.
-- THREADS (openspec fix-case-view, the fresh-schema fold): parent_id is
-- the GitLab-style one-level thread pointer — NULL = a root comment; a
-- reply's parent MUST itself be a root (no reply-to-reply, enforced in
-- the service) and replies NEVER cascade-delete with the parent (a
-- deleted parent keeps its replies rendering under the placeholder).
CREATE TABLE case_comments (
    id          TEXT PRIMARY KEY,
    org_id        VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
            REFERENCES orgs(id),
    project_id  TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    case_id     TEXT NOT NULL REFERENCES test_cases(id) ON DELETE CASCADE,
    author      TEXT NOT NULL,             -- actor string: user:<id> | key:<id> | admin | system
    author_name TEXT NOT NULL DEFAULT '',  -- display name captured at write (renders when the user row is gone)
    body        TEXT NOT NULL,             -- markdown, capped in code
    parent_id   TEXT REFERENCES case_comments(id), -- NULL = root; one nesting level only
    created_at  BIGINT NOT NULL,           -- unix ms
    edited_at   BIGINT NOT NULL DEFAULT 0,
    edited      INTEGER NOT NULL DEFAULT 0,
    deleted_at  BIGINT,                    -- NULL = live; set = soft-deleted placeholder
    deleted_by  TEXT NOT NULL DEFAULT ''
);

CREATE INDEX ix_case_comments_case ON case_comments(case_id, created_at, id);
CREATE INDEX ix_case_comments_project ON case_comments(project_id, created_at);
-- the thread walk: replies of a page's roots ride with them (one probe)
CREATE INDEX ix_case_comments_parent ON case_comments(parent_id) WHERE parent_id IS NOT NULL;

-- Attachment refs (the relational half of "the comment row holds refs"):
-- one row per (comment, name, hash) like the ingest plane's attachments
-- UNIQUE — content-addressed bytes live in the blob store; these rows are
-- what the ledger reconcile counts as live refs (internal/ops/quota.go).
CREATE TABLE case_comment_attachments (
    comment_id TEXT NOT NULL REFERENCES case_comments(id) ON DELETE CASCADE,
    org_id       VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
           REFERENCES orgs(id),
    name       TEXT NOT NULL,
    mime       TEXT NOT NULL DEFAULT '',
    size       BIGINT NOT NULL DEFAULT 0,
    hash       TEXT NOT NULL,              -- sha256 hex == blobs.hash
    ref        TEXT NOT NULL,              -- blobs/{sha256}
    PRIMARY KEY (comment_id, name, hash)
);

CREATE INDEX ix_case_comment_attachments_hash ON case_comment_attachments(hash);

-- Case membership / responsibility. Exactly one owner per case, optional
-- (the empty state stays empty — no forced owner); the partial unique
-- index enforces the at-most-one. display_name captured on write so
-- auth=none deployments still render member lists.
CREATE TABLE case_members (
    case_id      TEXT NOT NULL REFERENCES test_cases(id) ON DELETE CASCADE,
    user_id      TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    org_id         VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
             REFERENCES orgs(id),
    role         TEXT NOT NULL
                 CHECK (role IN ('owner', 'reviewer', 'watcher')),
    display_name TEXT NOT NULL DEFAULT '',
    added_at     BIGINT NOT NULL,
    added_by     TEXT NOT NULL DEFAULT '',
    updated_at   BIGINT NOT NULL DEFAULT 0,
    updated_by   TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (case_id, user_id)
);

CREATE INDEX ix_case_members_user ON case_members(user_id);

CREATE UNIQUE INDEX uq_case_members_owner ON case_members(case_id) WHERE role = 'owner';

-- The per-case CHANGELOG is a view over the existing audit_log (append-only,
-- actor-attributed), not a new store: this migration adds no changelog
-- table. Case-plane mutations write audit rows with target 'case:<id>';
-- defect/requirement link rows carry the case id in their payload and the
-- changelog read unions those by action (see internal/query/collab.go).

-- +goose Down
DROP INDEX uq_case_members_owner;
DROP INDEX ix_case_members_user;
DROP TABLE case_members;
DROP INDEX ix_case_comment_attachments_hash;
DROP TABLE case_comment_attachments;
DROP INDEX ix_case_comments_project;
DROP INDEX ix_case_comments_parent;
DROP INDEX ix_case_comments_case;
DROP TABLE case_comments;
