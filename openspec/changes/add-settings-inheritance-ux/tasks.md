# Tasks — add-settings-inheritance-ux

## 1. Web slices — LANDED (this lane, web zone only)

- [x] 1.1 W1: scope switcher (Global / Space / Project, URL-driven
      ?scope= + ?space=/?project=, legacy ?tab= + retired ?section=
      keys redirect), SAME topic list at every scope, My account split
      (preferences, tokens, sessions, notifications; Notifications
      re-filed out of the global plane), Integrations renamed
      Variables, placeholder nav entries removed, ONE consistent
      empty state (ScopeEmptyState) with switch actions that keep the
      section
- [x] 1.2 W2: InheritableSetting.vue — the reusable inheritance row
      (segmented source selector, manual shows the editor immediately,
      link icon not eye, effective preview naming the winning layer,
      expandable full-chain list, canEdit gate). Wired live to the
      Report defaults grouping row (grouping_options: inherit = no KV
      row + DELETE, manual = the chips editor + PUT; the fallback
      tooltip fix is structural: the chain is data)
- [x] 1.3 W3 (component ready, activation gated on 2.2): the three-way
      selector + pinned-to-global mode ship in the component behind
      `pinnable` (needs the /source write) and layer data (a space
      layer appears when the space store exists); options derive from
      the layers, so no dead control renders before the API lands
- [x] 1.4 W4: GlobalRequirementsSources.vue — the global base-list
      editor at /config/requirements-sources (list, add, enable/
      disable, delete) under the Requirements topic at global scope
- [x] F1 (web side): the four dead KV keys (theme, density,
      table_columns, default_project) dropped from the editors —
      ProjectDefaults.vue, SourceBadge.vue, KvEditors.ts deleted;
      user prefs render as read + forget rows (no dead controls)

## 2. API slices — OFFLINE LANE (not this lane's zone)

- [ ] 2.1 A1: settings registry + typed validation at all levels +
      global ui.* as JSON + null-shadow fix (F4/F5)
- [ ] 2.2 A2: inherit column migration + PUT /settings/{key}/source +
      GET /projects/{p}/settings/resolved + /spaces/{id}/settings/
      resolved at project-read access (P9/F2). LANDING THIS UNBLOCKS:
      flip `pinnable` on in ReportDefaultsForm + feed the space layer
      into groupingLayers; the selector then offers the full three-way
- [ ] 2.3 A3: single default-group-by store (report_settings folded
      into the KV store), report sidebar reads resolved value
- [ ] 2.4 A4: space plane for list settings (add + hide at space
      level) + list modes

## 3. Correctness sweep

- [x] 3.1 F1 (web consumers verified dead → dropped; a returning key
      must ship WITH its consumer, then re-enter via the registry)
- [ ] 3.2 F6: resolution order stated once (docs + comments + badge
      agree) — needs the docs how-to page; blocked on 2.x landing so
      the page documents the real API surface

## 4. Ship

- [ ] 4.1 Interactions + motion per AGENTS.md rule 9; review
      (claude-sonnet-5-5), fix round, commit, push, demo rebuild,
      archive — orchestrator owns commit/push
