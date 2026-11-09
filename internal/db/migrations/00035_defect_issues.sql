-- +goose Up
-- Defect issue links (openspec add-defect-issues): the MANUAL
-- paste-a-URL store. One defect ↔ many issues; tracker+issue_ref parse
-- from github.com/gitlab.com issue URLs (anything else http(s) is a
-- custom link). This table is the user-visible chip list — the
-- tracker-plane's tracker_issues (00011) stays the auto-created
-- mapping the webhook-IN lane resolves; the two are merged (URL-deduped)
-- by the GET /defects/{id}/issues handler.
--
-- org stamping follows the defect_links/tracker_issues house pattern:
-- child rows carry the schema default org; org derives from the parent
-- defect's project chain (the triage tables' slice-3 posture).
CREATE TABLE defect_issues (
    id         VARCHAR(30) PRIMARY KEY, -- dfi_ + ULID body
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    project_id TEXT NOT NULL,
    defect_id  VARCHAR(30) NOT NULL REFERENCES defects(id) ON DELETE CASCADE,
    url        TEXT NOT NULL,
    tracker    TEXT NOT NULL CHECK (tracker IN ('github', 'gitlab', 'custom')),
    issue_ref  TEXT NOT NULL DEFAULT '',  -- github/gitlab: owner/repo#N
    title      TEXT NOT NULL DEFAULT '',  -- chip label; '' falls back to ref/url
    added_by   TEXT NOT NULL DEFAULT '',
    added_at   BIGINT NOT NULL,
    UNIQUE (defect_id, url)               -- re-pasting a URL refreshes its row
);
CREATE INDEX ix_defect_issues_defect ON defect_issues(defect_id, added_at DESC);

-- +goose Down
DROP TABLE defect_issues;
