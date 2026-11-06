# Tasks: query builder v2 (web lane)

## 1. Token grammar: OR-chains (lib/rsql.ts)

- [x] 1.1 `fromRsqlChains` / `toRsqlChains`: split top-level `,` (OR,
      loosest) then `;` (AND, tighter) — the server grammar; chips or
      raws per piece, raws kept verbatim (`(a,b);c` round-trips)
- [x] 1.2 `toRsql`/`fromRsql` keep their flat AND-only contract for the
      existing callers (historyFilter); builder migrates to chains
- [x] 1.3 tests: the target query shape
      `label.serial=in=(SN0030,SN0045);label.platform==elara900`
      parses to one chain of two chips; chain round-trips

## 2. Builder UX (components/FilterBuilder.vue + lib/caseFields.ts)

- [x] 2.1 Direct dropdown entry: clicking into an empty filter opens
      the first list immediately (the + button stays as the alternative)
- [x] 2.2 First list GROUPED (label-kind registry + property kinds) and
      second level searchable (carried from add-settings-ux; covered by
      existing + new tests)
- [x] 2.3 Comparator gating per kind: scalar comparators (=gt= =ge=
      =lt= =le=) disabled for categorical kinds (label.*, verdict,
      lifecycle, closed vocabularies, plain text); `scalarComparable`
      classification mirrors internal/query/fields.go (flaky is a count
      on testruns, a boolean on cases; unknown properties stay
      scalar-eligible — per-literal numeric discovery)
- [x] 2.4 Multi-select auto-`in` (carried; second value promotes the op)
- [x] 2.5 AND/OR chaining: connector pills between terms (toggle
      and/or; and→or splits the chain, or→and merges) + a trailing
      connector pill that picks how the NEXT term attaches
- [x] 2.6 Values always removable (carried; per-value chip-x)

## 3. Templates + ad-hoc groups (builder)

- [x] 3.1 Templates section at the TOP of the field picker: saved
      filters grouped by their group (filter_groups entities order,
      then session groups, then Ungrouped); click applies the whole
      expression in ONE update:filter (single navigation)
- [x] 3.2 Save-current from the builder: save icon → name + group →
      POST /filters (toast feedback)
- [x] 3.3 Ad-hoc groups, session-local: rename (pencil, overlay), new
      group, move filter to group — zero API calls while editing
- [x] 3.4 Explicit persist: Save changes → PATCH /settings/filter-groups
      (renames; rename follows filters server-side), POST new groups,
      PUT each moved filter's group

## 4. Result grouping (views/TestRunsView.vue)

- [x] 4.1 Single-key group_by renders collapsible group headers
      (value, per-group count, aggregate CounterBar + pass rate);
      expanding fetches the group's runs through the composed filter
      `(active);kind==value` (parens preserve the filter's OR chains);
      missing group value reads "no value" and queries `kind==''`
- [x] 4.2 `latest_per_group=1`: every group collapses to its newest
      row (limit=1, created:desc per group; first 30 eager, rest on
      click; "Show all N in this group" expands the full list)
- [x] 4.3 The Latest per group toggle (aria-pressed pill) writes /
      clears the URL param; cleared when grouping clears
- [x] 4.4 CSV export sends group_by + top + latest_per_group. NOTE
      (review): the server does not READ latest_per_group yet — that
      zone (internal/query + internal/server) is owned by the running
      analytics-tail lane, so server-side reading is BLOCKED there;
      follow-up change. Also same follow-up: expanded group rows fetch
      limit=50 without pagination (silent truncation beyond 50)
- [x] 4.5 group_by options include the project's label kinds
      (label.serial & co: one row per device serial)
- [x] 4.6 Multi-key group_by keeps the aggregate table (unchanged path)
- [x] 4.7 Fix round (review): moves follow renames on persist (PUT the
      renamed group name); latest mode renders exactly the newest row
      until expanded (collapse after Show-all truncates the view, not
      the cache); unfetched groups (past the eager cap) render NO empty
      state (not-loaded ≠ no match); the dedicated latestPerGroup watch
      was a double fetch and is gone (the main input watch re-keys)

## 5. Backend seams (OUT of this lane's zone; flagged)

- [ ] 5.1 `latest_per_group` query-plane param: the web sends it on the
      testruns list + CSV export; the server ignores unknown params
      today, so the flag lights up when the query lane lands it
      (BLOCKED on the backend lane; the client-side collapse is
      functional today)
- [ ] 5.2 docs how-to page + zensical nav for the builder v2 UX
      (docs/ zone belongs to the change closeout, not this lane)

## Verification

- [x] `pnpm exec vitest run tests/filterbuilder.spec.ts` (23 green)
- [x] full suite `pnpm exec vitest run` (645 green, 54 files)
- [x] `pnpm run build` (vue-tsc + vite, clean)
- [x] `just check` lane gate
