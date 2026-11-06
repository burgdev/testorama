# Tasks

- [ ] 1. Design decision: the addressing shape (space-as-virtual-project
       vs explicit space read plane vs query-time composition) — written
       up in design.md with the recommendation from the proposal,
       ruled on by the user before implementation starts
- [ ] 2. Scope seam: spaces resolve through resolveScope/pscope (member
       set from projects.space_id; fail-closed on resolution errors,
       mirroring the virtual seam)
- [ ] 3. Dashboards: widget data over a space scope (trend/pie/kpi/
       counts-bar over the member runs; visibility + hidden seams
       inherited — the dashboards IT already pins them per-project)
- [ ] 4. Metrics: the metrics surfaces accept the space scope
- [ ] 5. Exports: CSV export lanes accept the space scope (async job
       sizing unchanged)
- [ ] 6. Scope table + auth: spaces:read gates the new mounts (already
       admin-bundled from add-spaces); project isolation never widens
       (a space read is only the member projects the CALLER can see —
       compose with the standing-filter boundary like every seam)
- [ ] 7. Docs: how-to page (dashboards over spaces) + spec delta
