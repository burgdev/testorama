# Tasks: add-defect-view-refactoring

Design: design.md (claude-opus-5-5). Slices from §6. Zone law per slice;
shared wiring (routes.ts, api/types.ts, router/index.ts,
TestRunReportView.vue header) has exactly one owner at a time.

## S0 backend (BLOCKED until the rbac/orgs lane commits internal/server)

Delivered 2026-11-08 (base HEAD 8bcf4cc): every endpoint gates on the
content-plane scopes (reads defects:read via read:*, writes
defects:write / mutes:write — developer+; org admin stays content-blind).
Compare lives in internal/triage, not internal/query (the zone moved to
the analytics lane mid-flight; the star pairing is defect-domain data,
and the query plane's scan/digest helpers are unexported anyway).

- [x] GET /defects/{id}/occurrences (keyset; run name, branch, case
      name, duration, message first line, bodyDiffers) + adversarial
      tests (foreign-project ids, hidden runs, virtual-project 400,
      defects:write scope)
- [x] GET /defects/{id}/timeline + batched GET /defects/timeline?ids=
      &runs=N (the registry sparkline source)
- [x] GET /defects/{id}/activity (the triage log feed)
- [x] POST /defects/{id}/merge {into, invalidate} - the ATOMIC merge
      (replaces the non-atomic client path; the design's finding 8).
      The non-broadened outcomes ride `reason`: opposite-wildcards
      (source voids, target unchanged) and already-covered
- [x] PATCH /defects/{id} {title?, category?} (inline rename)
- [x] POST /mutes accepts defectId (Until-fixed mutes from the defect;
      idempotent per (case, defect); until+defectId compose - whichever
      comes first lifts)
- [x] GET /defects?result=<rid> (the report's known-defect chip)
- [x] GET /defects/{id}/compare (the star pairing, rid-keyed; body
      digests split message/trace/other; envelope delta; keyset;
      scope=all|case|branch, branch strict-equal on the run's branch
      property, '' clusters with '')
- [x] OpenAPI + it_ tests for every endpoint above
      (it_defectview_s0_test.go + it_defectview_s0_orgs_test.go,
      race-green; pointed cross-org no-leak probes included — see the
      lane report's finding on the orgs sweep's dead ORG-1/ORG-2 legs)
- [x] Fix round (sonnet review, FIX-FIRST): occurrences cursor uses a
      limit+1 probe (final page + exact multiples never advertise next);
      merge into an INVALID target refuses 409; signature-less computed
      targets answer reason `target-patternless` (distinct from a
      wildcard override's `already-covered`); defectId mutes against
      already fixed/verified/invalid defects refuse 409; until+defectId
      composition + both-fields re-POST (idempotent, new until/reason
      ignored) documented in openapi and pinned; PATCH audit deduped
      (service layer wins); org-admin 403 leg + standing-boundary
      byte-identical 404s (occurrences/timeline/activity/compare/merge +
      batch skip) pinned; three design notes ledgered in design.md §1.4

## S1 shell split (can start once the defect-pattern-ui lane lands)

- [x] Cut DefectsView (2272 lines) into the §2.3 components with NO
      behavior change; useDefectsRoute (URL<->state, replace vs push);
      routes defects/defect-detail/defect-compare; nav.ts
      DETAIL_SECTIONS
- [x] ConsequenceStrip extraction; PatternEditor + MergeDefects adopt

## S2 workflows

- [x] StateStepper (5 chips; allowed transitions as buttons; 409
      impossible from the UI)
- [x] useDeferredAction (T1: hold 6s, undo sends NOTHING, flush on
      leave/pagehide/next action; keepalive fetch)
- [x] Every §1.3 action with the exact copy (T0/T1/T2 tiers); verify
      the dismiss reminting claim in the consumer before shipping
      (verified: the fingerprint unique index is partial on state=open,
      so a dismissed shape re-mints; verify-kind rows pin to anchor_at
      and never re-mint for the same fix — both copies shipped)
- [x] Link/unlink UI; mute-from-defect (Until fixed); queue + registry
      bulk; the keyboard map (§2.5)
      (Until-fixed expiry hidden until S0's POST /mutes defectId: the
      endpoint exists but silently ignores defectId, so a stand-in
      expiry would promise a lift it cannot run; queue bulk Category…
      absent: BulkSuggestions accepts only confirm/dismiss)

## S3 detail + the navigation loop

- [ ] OccurrenceTimeline (brushable; kills the N+1 run fetches),
      OccurrenceTable (paged, differs mark, row actions, multi-select),
      DefectActivity, age chips, registry sparklines, pagination
- [ ] ReturnChip + from on every outbound link (validated: defect
      routes, same project only); scrollBehavior savedPosition;
      sessionStorage scroll restore
- [ ] CaseDetailView Defects section; report header known-defect chip;
      Defects-tab deep links (report header ONLY - no Allure panes;
      screenshot pair to prove no drift)

## S4 defect compare

- [ ] DefectCompareView + OccurrenceRail + CompareTimeAxis + the
      PairHeader adapter; reuse PairDiffPane/DualReport/fetchResultDoc
- [ ] Base selection (oldest default, newest, any row); Split-these-off
      handoff into the PatternEditor

## S5 docs + spec

- [ ] docs/how-to/defects.md + zensical nav; the triage-defects spec
      delta (states, tiers, routes); lands with each slice (rule 6)
- [ ] Review (sonnet-5-5), fix round, commit, archive

## OWNER RATIFICATIONS (2026-11-08, verbatim)
- Item 1 layout: "looks good, the only thing I would do different is showing an overview, similiar to a test run, when nothing is selcted, and not the full table. Maybe latest defacts, plot how often, and so on .. you figure it out what is useful info." -> OVERVIEW pane (not the full table) when nothing is selected; content: latest defects, occurrence-frequency plot, + what proves useful
- Item 2 tabs: "loooking got. Probably even more then just the 10 should be implemented. Also let opus review the left navigation menu (mini and normal, toggle button)."
- Item 4 actions: "keep working .."
- Items 3 + 5: no objection raised; proceed as designed (Closes when + the pattern fixes)

## R-redesign (owner feedback 2026-11-08 + Opus design DESIGN-REDESIGN.md — RATIFIED)
- [x] R1. D0 backend: absorb-attach BUG fix (broadened pattern must attach
      results, not just confirm suggestions) + pattern/preview endpoint +
      case-runs endpoint + OccurrenceView run totals
- [x] R2. D1 shell+list: run-report anatomy, self-scrolling panes,
      two-line rows, no horizontal scroll; UNSELECTED = OVERVIEW pane
      (owner ruling: latest defects + how-often plot + useful stats,
      like the run report's overview — NOT the full table)
      Delivered 2026-11-08 (base HEAD 867fed4): DefectsView is the
      report-anatomy grid (left pane owns title+tabs; divider + right
      pane span full height; each pane scrolls itself, page never
      scrolls — live-verified at a 238px list: no h-scroll, sparkline
      hidden under 300px via container query); RegistryRow carries the
      two anatomies (list: clamp-2 except the selected row, AA
      text-secondary meta line, 60×14 DefectBars from the batched
      /defects/timeline feed; table: Category+Age columns, header-
      sortable, behind the List|Table toggle — the ruling replaced the
      DEFAULT, the table survives); the OVERVIEW pane (stat strip all
      clickable, aggregate per-run occurrence plot with run links,
      latest defects newest-seen-first with sparklines, oldest-open) +
      the sort menu replaces columns in split mode; ?tab= detail-tab
      key in useDefectsRoute (replace-writes, survives defect switches,
      drops on close — disjoint value set from lane tabs); prev/next
      n/total pager + ←/→; overflow-x DELETED. Full-width table view,
      sparklines, overview honesty (first-N-of-total notes) tested in
      defectsShellRedesign.spec.ts (13) + defectsRoute.spec.ts ?tab=
      block; the vision-critic screenshot round (light+dark, 1280/
      1600) still owed to the orchestrator
- [ ] R3. D2 detail tabs: Overview/Runs/Cases/Pattern/Activity; read-only
      stepper + action bar; Closes-when naming; created/last-found result
      links with RUN- short ids
- [x] R4. D3 pattern editor: always-on, in-house highlighter, helper +
      generalize-selection, browser preview + server check-on-click
      Fix round (review, FIX-FIRST — 4 must + 4 should, delivered):
      the armed confirm strip disarms on any draft change and its verb
      is dead while the check is stale (the PUT can no longer fire for
      a draft the server never checked); the check stamps the draft it
      REQUESTED (captured before the await — an edit during the
      in-flight check leaves the answer stale, never re-stamped); the
      lookaround probe is escape- and class-aware (`\(?=x` = optional
      literal paren, `[(?=]` = a class: both legal RE2 — no false wavy
      underline, no false save block; the editor now gates on the
      positioned re2Why, signature.ts's cheap probe stays a hint);
      mid-word generalize drops the \b the surroundings make
      impossible (selecting '12' in 'abc12def' yields a pattern that
      matches its own sample); an unclosed class's trailing backslash
      is clamped to src.length; the result strip's in-component
      lifetime documented on savedResult (no defect store exists to
      persist it through a reload).
      DEFERRAL (A8 deviation, review should #5): the preview corpus is
      up to 50 INDIVIDUAL per-result document fetches, not the "one
      batched sample call" A8 names — no batch/multi-document endpoint
      exists (occurrences carries messageFirstLine only, never the
      trace; the per-result /document endpoint is the only failure-text
      source) and the backend is outside this lane's zone. Cost: up to
      50 parallel GETs when a defect opens on the Pattern tab,
      re-fetched on defect change. Revisit when a batched failure-text
      endpoint lands; until then the fetch count is bounded by
      PREVIEW_LIMIT and degrades per-row (retention-pruned = unloaded).
- [ ] R5. D4 grouped compare: DefectCompareView + CaseRunGroups (the
      owner's sketch), shared chip header in run compare
- [ ] R6. D5 docs per lane

## OWNER RULING 2 (2026-11-08): unify the three tabs into one status-filtered registry
- "Do we even need 3 tabs (Defects, Queue and mutes). Are this not all
  the same with different status? Just show the status and add a toggle
  to filter them fast (like a test run status (pass, fail, ...). Maybe
  use different color or icon or status badge to make it obvious. But
  the detail content is for all almost the same. Queue needs confirm
  and mute a 'demute' button."
- [ ] U1. ONE registry: Defects/Queue/Mutes tabs + Open/Closed pill
      collapse into status filter chips with counts (run-view grammar:
      Total N / Open N / Closed N / Queue N / Muted N); rows carry a
      status glyph (icon+color+label never color alone)
- [ ] U2. ONE detail shape: the row's status selects the primary verb
      (queue -> Confirm, muted -> Demute/Lift, open -> state actions);
      the tabbed detail unchanged otherwise
- [ ] U3. Dispatch AFTER D3/D4 land (they own the defects web files)

## DATA BUG (owner report 2026-11-08, root-caused): the ingest matcher stamp is unwired
- Evidence (demo DB): a case with 1494 broken results across 1453 runs;
  the matching defect has 1 occurrence (its creation sighting); ZERO
  test_results rows carry defect_id from live ingest; 4 total
  occurrence rows DB-wide (all demo-seeded). The matcher runs at defect
  creation only — every later identical failure is invisible to the
  defect (Runs tab shows 1 run; history shows all-broken unlinked).
- [ ] B1. Wire the ingest stamp: at result-insert, a result matching an
      existing defect's pattern/fingerprint writes defect_id + the
      defect_occurrences row in the same tx; the mute-suppression law
      (do muted cases record occurrences?) decided + pinned
- [ ] B2. Bounded backfill: re-match scan for existing results so
      historical occurrences materialize without re-upload
- [ ] B3. Adversarial battery: persistent failure across N runs -> N
      occurrences + N stamped results; pattern broadened mid-stream;
      mute interplay; concurrent ingest + confirm races
- [ ] B4. Review, fix round, commit — PRIORITY (core product promise)
