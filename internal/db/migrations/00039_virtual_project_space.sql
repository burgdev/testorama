-- +goose Up
-- Space-bound virtual projects (openspec add-space-scope, owner ruling
-- 2026-11-09 verbatim: "We dont need space wide runs and dashboards, but
-- virtual projects are space bound"): the virtual project's OWN space
-- binding lives on the defs side table — NOT projects.space_id, which
-- drives space-grant role inheritance and the per-space slug namespace
-- for REAL projects (stamping virtual rows there would silently widen
-- space grants over virtual ids). The column is written by the
-- validated write paths (members must share exactly one space; NULL =
-- all members ungrouped) and backfilled HERE from the stored member
-- set: same-space virtual projects get their space, mixed rows stay
-- NULL — grandfathered read-only, since their next write either
-- repairs them (members converge on one space) or refuses naming the
-- offenders. ON DELETE SET NULL keeps the binding honest when a space
-- goes away: its member projects are ungrouped by the same rule
-- (00001 projects.space_id), so all-ungrouped stays a legal binding.
ALTER TABLE virtual_project_defs ADD COLUMN space_id VARCHAR(30) REFERENCES spaces(id) ON DELETE SET NULL;

-- The backfill: one scalar subquery per virtual project — the space of
-- the ONLY member group that covers EVERY member (GROUP BY collapses
-- NULLs, so all-ungrouped resolves to NULL and is a no-op; a mixed set
-- has no covering group and stays NULL). Portable SQL: no dialect
-- branches, correlated subquery against the defs row.
UPDATE virtual_project_defs
SET space_id = (
    SELECT p.space_id
    FROM projects p
    JOIN virtual_project_members m
      ON m.vp_id = virtual_project_defs.project_id AND m.project_id = p.id
    GROUP BY p.space_id
    HAVING COUNT(*) = (SELECT COUNT(*)
                       FROM virtual_project_members mm
                       WHERE mm.vp_id = virtual_project_defs.project_id)
);

-- +goose Down
ALTER TABLE virtual_project_defs DROP COLUMN space_id;
