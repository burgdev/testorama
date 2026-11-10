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

## OWNER ROUND 2026-11-10 (items 1-5, the runs tab + the registry chips + the retry law)
Delivered 2026-11-10 (the runs/match lane):
- [x] 4. THE CHIPS: registryRows' countForChip answers the chip's
      WHOLE-SET count (the rows the chip ALONE selects; the active set
      never enters); DefectsView feeds every badge from the envelopes'
      UNSEARCHED totals (two limit-1 count fetches join the load; the
      row feeds keep ?q=) so counts do not change when another chip,
      the search, Category or Override activates; a chip disables only
      at whole-set zero, Muted+Closed keeps its badges and shows the
      honest empty state. Tests: defectsUnifiedRegistry (the whole-set
      law + the owner's exact rejection pinned) + defectsFrameV3's
      quick-filter badge test flipped to the whole-set law
- [x] 1-3. THE RUNS TAB: GET /defects/{id}/occurrences?scope=runs
      lists the exercise universe (linked UNION affected cases x their
      latest attempt per run, keyset on (runAt, runId, caseName,
      caseId), limit+1 probe) with matchState (matched | ran | passed,
      derived from the occurrence join + the latest attempt's status),
      caseFullName + resultFullName, and the attempt set per pair;
      RunsTab renders the FULL NAME primary with the res_ id auxiliary
      mono, the shape-differentiated match badge, the Match / No match
      / No passed chips ("bottom match" collapses into Match: the wire
      knows matched-or-not, no window tier), the vs verb on failure
      rows (passed rows carry none: no failure to diff), and the group
      count reading the MATCHED rows. The default occurrence scope is
      unchanged (matchState=matched + the names added, nothing else)
- [x] 5. THE RETRY LAW: attempts never render as peer rows. The LAST
      attempt is the row (its outcome is the row's status and
      matchState); the retry count rides as an icon+number affordance;
      the collapsible lists every attempt with its own match flag
      (attemptNo = seq order). The timeline ticks gain
      latestOccurrences (the hit dot's count: the newest attempt's
      outcome), ranNoMatch (the honest failed-without-matching fact
      that closes the FX-2 M2 ledger) and retries; DefectHeader's dots
      read latestOccurrences for the tone, name the retries and the
      ranNoMatch fact in the aria label, and degrade to the FX-2 law
      on a legacy feed. Openapi golden regenerated
      (internal/server/it_defectview_runs_test.go: the three states,
      the retry chain over a same-ref upload, keyset paging + scope
      carried on next, bad-scope 400, foreign 404, the hidden seam;
      web/tests/defectsRunsTabMatch.spec.ts: labels, badges, chips,
      retry collapsible, vs grammar, the dots)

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
- [x] R5. D4 grouped compare: DefectCompareView + CaseRunGroups (the
      owner's sketch), shared chip header in run compare
      Delivered 2026-11-09 (base HEAD 8f519e2): DefectCompareView is the
      real full view (the S1 redirect placeholder is gone): header =
      back-to-defect + title + state chip + the BASE selector (oldest
      default + every loaded match; ?base= PUSHES, the RESOLVED base
      comes from the envelope — the endpoint stays authoritative) +
      the shared B1 CompareFilterBar (filter field with `/` focus over
      case name + run title/short id, Counter chips whose counts are
      the envelope's whole-set delta: Only matches default-on, statuses
      OR together AND with it, zero counts disable, Passed/Skipped only
      when present); body = SplitDivider + CaseRunGroups (B2 verbatim:
      36px group rows with tri-state checkbox/rotating chevron/
      worst-status TreeItemIcon/ellipsized name + title/(n) matches
      pill, matched groups expand up to the first 5; run rows with
      TreeItemIcon + RUN- mono short id + #N tail + status word + the
      [match] tag as text+defect glyph + the amber --tor-diff-* changed
      tag + base mark + rel time; the base row is marked and not a
      target) + the right PairDiffPane/PairHeader reuse (base vs
      selected via #rid REPLACE, non-matching rows compare too); role=
      tree keyboard walk (arrows expand/move, x checks, Enter selects,
      Home/End), 200ms height-free expand (opacity+translate, instant
      under reduced motion); the bounded auto-walk completes an active
      filter per the whole-set delta; bulk bar = Compare selected /
      Split selected off… (rids pinned via splitHandoff.ts — D3's
      editor consumes takeSplitHandoff; routes to ?tab=pattern) /
      Mute selected cases… (MuteDefectCases) / Link cases (T1 engine).
      TestRunCompareView adopts the SAME bar (B1): filter field +
      Counter chips, single-select semantics + cmp-delta-* testids
      preserved (Content-changed keeps the amber numeral via the
      chip-level diff tone). Tests: defectCompareGroups.spec.ts (24 —
      the sketch scenario, chips OR/AND, text filter, selection+pane,
      base selector, auto-walk + manual paging, bulk + split handoff,
      T1 link hold, a11y walk, default-expansion cap) +
      runCompareHeaderAdoption.spec.ts (4) + the defectsRoute
      placeholder test flipped to "the real surface renders".
      Evidence: 7 screenshots in .parity/ (light+dark, default/all-rows/
      pair-diff + the run-compare header) seeded with the sketch's own
      1-case-4-runs scenario on the journey scratch server —
      vision-critic review owed to the orchestrator (viewport was the
      browser default, not 1280/1600: no resize tool in this lane's
      chrome-devtools instance). Known unrelated: the journey
      report.e2e split-fill test is red at clean HEAD (8806d71 —
      verified in a temp worktree probe; expects aria-valuenow=960
      against the 560 SPLIT_MAX clamp, report surface, not this lane)
- [x] R7. D4↔D3 SEAM FIX (the D4 review's ONE blocker — the cross-lane
      join neither lane could build alone): the split pin now has a
      CONSUMER. Delivered 2026-11-09: PatternTab takes the pin the
      moment it mounts (and on defect switch — the detail keeps its tab
      across selection), shows a 'N occurrences pinned for split' strip
      above the editor (short ids + remove, full rid in the title), and
      feeds the pinned set to the editor; the editor's preview corpus
      LEADS with the pinned occurrences (their documents fetch into the
      preview set, each row carries a 'split' mark, the scope note says
      so) so the triager sees exactly what would detach. The pin
      upgraded from bare rids to FULL occurrence rows
      (pinSplitOccurrences): the editor fetches docs by (testrunId,
      resultId) and a pinned occurrence can sit outside the detail's
      recent-50 window — the compare rail already held every field.
      Stale-pin rule picked and pinned: the take is one-shot EITHER way
      — a pin naming this defect is returned and cleared, a pin naming
      ANOTHER defect is cleared when this defect's pattern tab mounts
      (its addressee lost the route); no TTL. The toast no longer lies:
      'N occurrences pinned for the pattern editor — opening the
      Pattern tab.' Tests: defectSplitHandoff.spec.ts (4 — the strip +
      corpus lead incl. a pinned rid OUTSIDE the recent window, remove
      updates strip AND corpus live with no re-fetch of the removed
      doc, take-once second mount gets nothing, foreign-defect pin
      dropped) + defectCompareGroups.spec.ts extended (full-row pin,
      toast copy, foreign-drop).
- [ ] R6. D5 docs per lane

## OWNER RULING 2 (2026-11-08): unify the three tabs into one status-filtered registry
- "Do we even need 3 tabs (Defects, Queue and mutes). Are this not all
  the same with different status? Just show the status and add a toggle
  to filter them fast (like a test run status (pass, fail, ...). Maybe
  use different color or icon or status badge to make it obvious. But
  the detail content is for all almost the same. Queue needs confirm
  and mute a 'demute' button."
- [x] U1. ONE registry: Defects/Queue/Mutes tabs + Open/Closed pill
      collapse into status filter chips with counts (run-view grammar:
      Total N / Open N / Closed N / Queue N / Muted N); rows carry a
      status glyph (icon+color+label never color alone)
      Delivered 2026-11-09: the chip row is the report's rp-statusrow
      grammar verbatim (Total = the empty set, multi-select, accent band
      ON, filled count badges, zero-count DISABLES) in RegistryLane;
      the honest composition law lives in registryRows.ts (jsdom-pure,
      exhaustively matrix-tested): Queue/Muted are KIND chips that
      scope the list; Open/Closed then narrow kind rows through their
      CANDIDATE's state where the wire pins it (verify→closed by
      construction, scope→open by scopedDefectsTx's state filter,
      medium-fingerprint candidates carry NO state on the wire → match
      no state filter, never guessed; driven mutes are open by the
      lift-on-close law, manual mutes carry none) — Muted+Closed is
      provably empty and disables. Defect rows live in the pure state
      views (Open+Closed = every defect). Rows: DefectStatusGlyph
      (alert-red new / dot-salmon known / check-amber fixed / shield-
      green verified / x-slate invalid / clock-violet queue /
      bell-off-gray muted, icon+label always) + a line-2 kind token
      (fingerprint suggestion / merge candidate / verify suggestion /
      driven|manual mute). ?status= replaces ?life= + the lane ?tab=,
      canonical order, legacy deep links migrate on read. The merged
      list sorts by the one sort menu across kinds; search filters
      defects server-side (?q=) and queue/mute rows client-side.
- [x] U2. ONE detail shape: the row's status selects the primary verb
      (queue -> Confirm, muted -> Demute/Lift, open -> state actions);
      the tabbed detail unchanged otherwise
      Delivered 2026-11-09: the right pane follows the selected row's
      kind — DefectDetail untouched (zone law), QueueDetail extracted
      from QueueLane's detail half (tier logic verbatim: T2 strips,
      affected results, signature popover), MuteDetail new (reason/
      until/policy facts + the defect link). Row-level verbs: queue
      rows carry Confirm/Merge/Verify (T0 rows fire straight from the
      row; tiered rows open their detail WITH the strip armed — the
      consequence always stated first), mute rows carry Demute
      (optimistic + rollback, the owner's word). Defects keep the
      detail's action bar (primaryIntent/verbFor, T1/T2 tiers kept).
      ?s=/?m= selection channels share the defect URL law (push from
      nothing, replace inside, Back closes, Esc closes any).
- [x] U3. Dispatch AFTER D3/D4 land (they own the defects web files)
      Delivered 2026-11-09: per-chip badges = the envelopes' page.total
      for single chips (server truth past the caps), composed counts =
      the loaded rows the chip would select (badge = list, honest);
      the overview stat strip reuses the SAME refs (asserted equal in
      tests) and every stat now selects its chip + opens the full
      table. Tests: defectsUnifiedRegistry.spec.ts NEW (15 — the
      composition matrix over a mixed universe, countForChip incl. the
      Muted+Closed disable, glyph per kind, primary-verb adaptation
      incl. the armed-strip path, merged ordering across kinds, U3
      same-numbers) + the family ADAPTED (defects, defectsRoute ?status=
      law + legacy migration + side-row URL law, defectsShellRedesign,
      defectsWorkflows incl. the retired g-prefix lanes test → chips,
      defectsPattern). QueueLane.vue + MutesLane.vue RETIRED
      (QueueDetail/MuteDetail carry their halves).

## DATA BUG (owner report 2026-11-08, root-caused): the ingest matcher stamp is unwired
- Evidence (demo DB): a case with 1494 broken results across 1453 runs;
  the matching defect has 1 occurrence (its creation sighting); ZERO
  test_results rows carry defect_id from live ingest; 4 total
  occurrence rows DB-wide (all demo-seeded). The matcher runs at defect
  creation only — every later identical failure is invisible to the
  defect (Runs tab shows 1 run; history shows all-broken unlinked).
- [x] B1. Wire the ingest stamp: at result-insert, a result matching an
      existing defect's pattern/fingerprint writes defect_id + the
      defect_occurrences row in the same tx; the mute-suppression law
      (do muted cases record occurrences?) decided + pinned
      Delivered 2026-11-08: ingest.DefectMatcher seam (internal/ingest/
      defectstamp.go, AttachDefectMatcher — the pluginhooks pattern);
      commitBatch calls it per failed/broken result INSIDE the batch tx
      (service.go, right after the message_key insert seam); triage
      implements it via MatchFailureTx (matcher.go) which runs the
      extracted resolveAttachTx (tiers 1-2: overrides then fingerprint —
      the ONE resolution engine, shared with matchResultTx); attachTx
      stamps test_results.defect_id stamp-once (guarded on ''). The
      consumer stays (suggestion tiers + safety net — idempotent).
      MUTE LAW pinned: occurrences record for muted cases (mutes gate
      CI verdicts + queue noise, never history — no mute check exists
      anywhere on the attach path; TestStampMutedCaseStillRecords).
      CLOSED LAW pinned: fixed/verified match → occurrence + REOPEN
      (attachTx recurrence, same law as confirm-on-fixed;
      invalid/dismissed never match → suggestion (TestStampClosedDefects).
      Round 2: reopen + auto-mute are gated on a FRESH write — a no-op
      replay of an ingest-stamped result never reopens/re-mutes
      (TestStampNoOpReplayNeverReopens; the lifecycle e2e pinned it).
- [x] B2. Bounded backfill: re-match scan for existing results so
      historical occurrences materialize without re-upload
      Delivered 2026-11-08: triage.BackfillOccurrences (backfill.go) —
      keyset chunks over (created_at, rid), one tx per chunk, hidden
      results/runs skipped, idempotent by construction; CLI
      `testorama admin defect-backfill [--project] [--chunk] [--json]`
      (the reconcile pattern).
      Round 2 (2026-11-09): backfill attaches in attachTx HISTORY mode —
      an occurrence predating the fixed/verified transition materializes
      WITHOUT reopening (the state never regresses from backfill; the old
      "reopens because the record caught up" claim was wrong), a
      post-fix failure still reopens; occurrences carry the RESULT's
      created_at (never the backfill clock), last_occurrence_at never
      moves backward — both pinned in the extended
      TestBackfillMaterializesHistoryAndIsIdempotent.
- [x] B3. Adversarial battery: persistent failure across N runs -> N
      occurrences + N stamped results; pattern broadened mid-stream;
      mute interplay; concurrent ingest + confirm races
      Delivered 2026-11-08: internal/triage/ingest_stamp_test.go (real
      ingest + real matcher wired, 6 tests: persistent N=6 sync-stamp,
      broaden-mid-stream via override tier, mute-law, concurrent
      uploads×confirm dedup on (defect_id,result_id), closed-defect
      reopen/no-match-invalid, backfill materialize + idempotent
      re-run) + internal/ingest/defectstamp_test.go (seam: fires for
      failed/broken only, full input shape, nil-matcher inert, hook
      error aborts the batch).
- [ ] B4. Review, fix round, commit — PRIORITY (core product promise)
      Fix round 2 delivered 2026-11-09 (all three findings):
      1. reopen-on-no-op regression — attachTx gates reopen + auto-mute
         on wrote (defects.go); pinned by TestStampNoOpReplayNeverReopens
         + lifecycle e2e green 3x consecutive.
      2. backfill law — history mode: pre-fix occurrences materialize
         without regressing fixed/verified (the WRONG doc claim in
         backfill.go and design.md corrected); fixed-defect case added
         to TestBackfillMaterializesHistoryAndIsIdempotent.
      3. backfill timestamps — the result's created_at threaded through
         every attachTx caller (occurredAt param; ingest unchanged);
         occurrence time == result time pinned; last_occurrence_at is
         forward-only.

## Detail v2 (DESIGN-DETAIL-V2 + specs/defect-view delta; owner rulings 2026-11-09)

- [ ] V2-F1: DefectView subject union (defect|suggestion|mute), one
      header grammar + strip slot; QueueDetail/MuteDetail retire
- [ ] V2-F2: widths - pane/full (?full=1) + standalone (?nav=0) + Esc
      ladder + pager at full width
- [ ] V2-F3: the tab set (Overview/Test runs/Test cases/Issues/
      Signature/Activity) + tab persistence across kinds
- [ ] V2-F4: Signature tab (both windows tagged, fingerprint inputs,
      Copy, raw sample, same-root-cause merge, pattern editor moved
      in); SignaturePopover retires
- [ ] V2-F5: Issues tab (list, paste-URL, create picker, composer
      dialog)
- [ ] V2-F6: confirm-transforms-in-place (Q9) + entry-point
      consistency (MODIFIED requirement)
- [x] V2-B1: backend - root_cause_key storage + siblings endpoint +
      confirm-into-any-defect (Q6)
      root_cause_key + the defect group landed with the fingerprint
      round (base 1ad33f6). This lane delivered the REMAINDER plus the
      twins: POST /triage/queue/{id}/confirm {targetDefectId} — the
      explicit merge into an arbitrary defect (fingerprint kind only;
      attach + link + policy mute, never a fingerprint rewrite;
      invalid target 409, foreign/invisible target the honest 404,
      scope/verify kinds 400); GET /triage/queue/{id} — the suggestion
      detail carrying the root-cause TWIN (mergeable defects sharing
      the raise chain, the Merge-into-this-defect feed) plus
      signatureAnchor; and the defect group's suggestion ROWS
      (RootCauseSuggestion, capped 10 — the Attach-here verb needs
      rows, not just counts; counts stay authoritative).
- [x] V2-B2: backend - suggestion occurrences endpoint (Q7)
      GET /triage/queue/{id}/occurrences — the suggestion's own feed,
      flat OccurrenceView rows the web groups by test run, keyset
      (order=asc|desc, limit+1 probe, 10k-candidate scan cap with an
      honest continuation cursor). fingerprint kind: exact-fingerprint
      matches across cases when case_scoped is off (indexed message_key
      prefilter — messageKeyOfFirstLine reproduces the frozen ingest
      key, pinned by test — then per-row fingerprint recompute under
      the effective config; total = the aggregator's counter);
      scope kind: the case's failed/broken results (exact total);
      verify kind: honest empty. bodyDiffers always false (no anchor).
- [x] V2-B3: backend - subject-scoped activity feed, always-on
      Activity tab data (Q8 ruling)
      Migration 00037 adds triage.suggestion_id (nullable, NO FK — the
      log is append-only audit history that outlives backfill folds);
      confirm/dismiss rows key to the suggestion they resolved (one
      event, every subject feed). GET /triage/queue/{id}/activity:
      keyed rows + a synthesized mint event (first_seen, system) and a
      synthesized resolution ONLY for legacy rows predating the keyed
      log (a keyed row at created_at >= resolved_at suppresses it —
      never both). GET /mutes/{id}/activity: while a mute lives its
      row IS the record — the synthesized created event (actor,
      reason, driver); lift/expiry DELETE the subject (its feed 404s
      with it; driven lifts land on the defect's feed as today). Both
      on the /defects/{id}/activity shape. Scopes: triage:read /
      mutes:read (viewer via read:*), auth rows pinned.
- [ ] V2-R: review + gates + parity screenshot pairs (TracebackView
      reuse, right-bar buttons vs the report)

## V2-B review round (2026-11-09, verdict GREEN; minors ledgered)
- M1 standing boundary not applied to the occurrence feeds (parity
  with ListDefectOccurrences, not a regression) - apply Standing to
  both feeds in one pass
- M2 nil/empty-signature fallback hashes raw SampleMessage (misses
  silently; legacy rows only) - NormalizeLine the first line
- M3 scan cap bounds Go-side hashing not the DB (no LIMIT; ORDER BY
  sorts the whole candidate set) - LIMIT 10001 or a composite index
- M4 synthesized-resolution copy says "predates the keyed log" but
  post-00037 system resolutions also reach it - neutral copy
- M5 (pre-existing) racing confirms both commit (idempotent attach,
  duplicate triage row only); DismissSuggestion's resolve+log not
  one tx (the synthesized fallback covers the crash gap)
- M6 manual LiftMute keys its triage row to no defect (driven mute
  hand-lifted = on no feed) - select defect_id in LiftMute
- M7 test gaps: prefilter under MessageLines>1/case_scoped/anchor
  variants, the 10k cap, the standing boundary, cross-ORG identity,
  the created_at==resolved_at boundary
- behavior note: confirm-into attaches only the triggering result;
  the N-1 others stay unattached and re-mint (the merge-tier law);
  the WEB lane should show this in its consequence copy

## Detail v3 lane V3-B: header and state (DESIGN-DETAIL-V3 §3; delivered 2026-11-09)

- [x] V3-B: the state pill, the next-step sentence, the info line,
      the 4-control action row with the path popover, StateStepper
      retirement, the aria-live region, workflow.ts labels
      stateLabel/stateGroup/pathFor/policyWords/moveConsequence/
      nextStepSentence/greenRunProgress/announcementFor; DefectStatus
      Glyph gains the StatusLabel pill variant (tone crossfade 200ms,
      instant reduced-motion); DefectHeader rebuilt to the report's
      grammar (crumb row, h1 rename, ONE info line: pill + last-10
      hit/miss dots each linking its run + counts linking tabs);
      the Change-state popover hosts DefectLifecycleTrack (4 nodes +
      You-are-here + the not-a-defect branch) with role=menu roving
      arrows and a consequence per move; the Overview rail gains the
      read-only Lifecycle section; DefectView: aria-live announce on
      T1 defer + T2 confirm, the rp-rightbar grammar (R9, 40px),
      Shift+C compare, merge-voided invalid detection (activity note
      `merged into <id>` -> survivor fetch -> Merged-into link in the
      primary slot, no reopen that can never match; advisor round 3);
      advisor 3's ONE reopen target: invalid->new kept, verified
      against MACHINE + service.go; KeyboardHelp X11 intro; keymap `c`
      went live (V3-A's row-verb retirement). Tests: defectsDetail
      State.spec.ts (new, 19), Tabs/V2/Workflows/ShellRedesign/
      RealRouter/intentTokenMigration updated; the status-hue ledger
      gained the pill + hit-dot entries. Copy lints: no "watching",
      no wire words as labels, no em dashes in copy.
      Continuation note: gates green; treeOrder.spec.ts and the
      journey Settings nav check are pre-existing HEAD reds in the
      report-tree and orgs/settings zones (stale fixture path
      examples/python/.allure-results; /settings now carries
      ?project=), and settingsShell.spec.ts was repaired for the
      committed Virtual-projects nav topic. The §9 header-<=140px
      Playwright measurement is NOT yet asserted (journey files are a
      shared zone; belongs to the V3 measurement round).

### V3-B review verdict (claude-sonnet, GREEN 2026-11-10, musts: none; 3/3 mutations caught)

Minors ledger (non-blocking):
- [ ] M1: nothing tests Shift+C opening Compare (DefectView.vue:952) or the
      popover's arrow-key roving; the wording is unit-tested, the mounted
      live region is not.
- [ ] M2: DefectHeader summary has no ArrowDown handler - focus must tab
      into the menu before arrows work (looser than a standard menu button).
- [ ] M3: mergedInto resolves async (DefectView.vue:363-395) - a merge-voided
      invalid briefly shows plain Reopen; only the newest 8 activity rows are
      read, so an old merge falls back to plain Reopen.
- [ ] M4: nextStepSentence runs its policy branch before resolutionPolicy
      loads - Fixed says "3 green runs" until the policy arrives (cosmetic).

## Detail v3 lane V3-A FIX ROUND (review verdict FIX-FIRST, 4 musts; 2026-11-09)

- [x] MUST 1 stale default width: userPickedWidth tracks whether a pick
      owns the split; syncWidthToPane() recomputes splitDefault() on
      mount and every resize while no pick exists (up AND down), a pick
      re-clamps only. A 1600px pane now opens the list at 460px, and
      the reset comment ("the default keeps following the pane") is
      true again (DefectsView.vue)
- [x] MUST 2 persistence now tested: drag writes nothing per move and
      once on release, reset removes tor.defects.listWidth, arrows step
      32px clamping 240/560 with the 280px detail floor; the comment
      states the discrete law (arrow/Home/End persist per press - one
      keystroke is one committed intent)
- [x] MUST 3 hidden filter under Status grouping: picked the
      "Filtered: <set>. Clear" affordance over clearing on entry (a
      ?status= deep link into a Status-grouped session could never be
      covered by entry-clearing); emits chip-clear, specified
- [x] MUST 4 tree ARIA: aria-level=1 + aria-expanded moved onto the
      group li role=treeitem (the button is only its activation
      target), rows render depth+1 (2 under a group, 1 at root),
      chevron CSS keyed on the li
- [x] leftovers verified: j/k roving focus was BROKEN (focusRow
      targeted [data-row-id] which no component rendered - nothing
      focused, and the fallback TOGGLED groups): RegistryRow now
      renders data-row-id on both anatomies, focusRow expands (never
      toggles); stale ?cat=/?match= way-out confirmed (trigger .on
      state + All categories / aria-pressed toggle) and pinned
- [x] cheap minors folded: .sicon position:relative (the clipped
      glyph label anchored inside its slot); defaultExpandedKeys now
      also applies to groups first appearing after mount (a
      userCollapsed set holds hand-collapses through reloads);
      DESIGN-DETAIL-V3 notes the advisor Q3 ruling (Group by None
      default, status group order) over the 1.1 mock
      Spec deltas added: the split width model, the status-grouping
      filter affordance, the tree ARIA structure, group defaults +
      j/k focus (specs/defect-view/spec.md)

## Detail v3 lane V3-C: tab compaction + the ONE traceback (DESIGN-DETAIL-V3 §4 + §2; delivered 2026-11-09)

- [x] V3-C: the R9-R12 tab rhythm — DefectView's tab strip consumes
      the SHARED chrome (detail-chrome.css imported scoped; the local
      .tabs/.tab copy deleted, only the 16px bleed adapts); every tab
      carries its allureIcons icon (R11: home/clock-stopwatch/
      code-square/link-1/security-key/checklist3) + Counter s; the tab
      body wears the shared .tabpanel (gap 12, top 12); disabled tabs
      EXPOSE their reason (X6 aria-describedby + sr span); section
      heads sentence case sm/600 with Counters where counted (NO
      uppercase small caps — gated by a source-scan test); definition
      lists are the two-column Labels grid (140px keys, 4px row gaps,
      dt never stacked: the Overview provenance + the Signature key)
- [x] the SIGNATURE compaction (§4.2, ~1400px -> Sample head at 353px
      live-measured, under the 480px §9 target): Matching on (ONE
      sentence + the computed/override chip + the anchor words) ->
      Matching key (the ONE grid: status, message lines, the entry
      frames with [matching key] tag IN the key column + the
      frames-between + dedupe notes, the root-cause window with
      [info only] tag whose title carries the law sentence, the full
      fingerprint + Copy, the noise-removed row with the maintainer
      tail) -> Sample (ResultErrorBlock) -> Same root cause (36px
      rows, checkbox reveal-on-hover/focus, the selection bar only
      when checked) -> the Pattern override DISCLOSURE (Q4: closed by
      default, session-persisted, auto-opens on e / a broaden prefill
      / split pins / the merge picker, 200ms opacity+translate,
      reduced-motion instant); the generated regexes (with Copy) live
      inside the disclosure for defects, in the grid for suggestions
- [x] ResultErrorBlock adoption (§2): Overview latest failure,
      Signature sample, SuggestionOverview sample, and the EXPANDED
      occurrence rows on Test runs (defect occurrences + the side
      subjects' case results) render through the report's ONE block —
      the doc is fetched once per row on first expand, a pruned
      document degrades to the feed's message line INSIDE the same
      block; the in-house line list / hover-link are deleted (gated:
      no TracebackView import under components/defects/**)
- [x] 36px-row fit: RunsTab group + child rows, CaseResultsTab rows,
      the same-root-cause rows; the expand chevron sits OUTSIDE the
      result anchor (never a nested control)
- [x] Tests: defectsSignatureCompaction.spec.ts NEW (9: the renderer
      gates as source scans, the four-section anatomy, the disclosure
      laws incl. session persistence + the e/prefill auto-opens) +
      Tabs/V2/Pattern/Workflows adapted to the disclosure and the ONE
      renderer (2 new RunsTab tests: the expanded occurrence, the
      icon/tabpanel anatomy). Vision-critic screenshot round owed to
      the orchestrator (structural §9 measurements taken live: Sample
      head 353px, the 140px/4px grid, sentence-case heads)
- [ ] BLOCKED (wire data): §4.3's "first differing line as a diff
      mark" on the same-root-cause rows — RootCauseMember carries no
      message/signature (would need N+1 fetches or a backend field);
      the row shows state icon + title + Nx + case count today

### V3-C review verdict (claude-sonnet, FIX-FIRST 1 must 2026-11-10) - FIXED

Must: the m/e keys were dead while the pattern disclosure was closed (the
children mount AFTER the hint bumps; their watchers lack mount-time
handling). Fix: MergeDefects + PatternEditor honor a non-zero hint at
mount (onMounted); spec pins m -> picker open + e -> field focused from
the closed state. 2/2 mutations caught (default-open disclosure, the
in-house line list). Minors ledgered: aria-disabled instead of disabled
for keyboard-reachable reasons; the FOUR/five comment; a stray em-dash
in a comment.

## Detail v3 lane V3-D: the compare surfaces (DESIGN-DETAIL-V3 §5.2, the advisor round's cut ruling; delivered 2026-11-10)

- [x] V3-D: the defect view's Compare action (Shift+C) opens the
      compare TARGET PICKER (components/defects/compare/
      DefectComparePicker.vue + the pure layer comparePicker.ts):
      Base/Current run selects over the defect's timeline (latest two
      by default, each side's options exclude the other), the last-10
      hit/miss dots as quick picks for the current side (picking the
      base dot swaps the pair; the header dots' tone grammar), and the
      three grammar LINKS into the composed compare surfaces (the
      advisor's reuse law; no pane embedded): Compare runs ->
      /testruns/{current}/compare?base={base} (unified Diff mode),
      Side by side -> the same + ?mode=dual, vs -> /compare with the
      defect's newest occurrence per picked run (left=current,
      right=base; CompareEntryView redirects into the run-pairing page
      at the defect's case, the direct two-doc diff is the fallback);
      the vs verb degrades with an exposed reason when a picked run
      has no occurrence in the loaded feed (X6 grammar); footer link
      to the landed defect-compare view; the picker is subject-bound
      (a selection switch disarms it), Esc-closable (the view ladder's
      first rung), and blocks the shell keymap while open; loading and
      under-two-runs honest states. Spec delta: the Compare-action
      requirement + scenarios (specs/defect-view/spec.md). Tests:
      defectsComparePicker.spec.ts (16: the pure layer, the picker
      through DefectView, the dropped-levels law).
      The status-hue ledger gained the picker's quick-pick dot entries
      (intentTokenMigration STATUS_TRUE). Vision-critic screenshot round
      owed to the orchestrator (the V3-C precedent: structural
      assertions land in the spec; pairs: the picker open in light and
      dark, dots grammar vs the header dots).
- [ ] BLOCKED (param seam, dropped with cause per the dispatch law):
      the 3 filter levels (all results / failing only / this defect's
      results) as query params on the linked compare - the run-pairing
      page's filter (Changed/class/All strip) is COMPONENT STATE:
      comparePage.ts exposes no filter param grammar and
      TestRunCompareView.vue reads none (only ?base=, ?mode=, ?show=,
      #caseId), and the view is outside this lane's zone (report/**
      beyond comparePage.ts). Plumbing a param into the pure layer
      alone would be dead code, the same dead-control sin the dispatch
      bans. Needs a future additive compare-page owner lane: a
      ?filter= param read next to ?base=, then the picker gains the
      three-level row. Note: the vs grammar covers the "this defect's
      results" intent at pair level today (the redirect lands the
      compare page at the defect's case).
- [ ] NOTED (seam, no zone): the header Compare button (DefectHeader,
      landed) still router-links straight to defect-compare while
      Shift+C opens the picker; DefectHeader is outside this lane's
      zone. The picker's footer keeps the defect-compare view one
      click away, so both paths stay coherent. A future DefectHeader
      round may swap the link for a picker open (emit-based), riding
      the picker that now exists.

### Opus full-UI sweep verdict (claude-opus, 2026-11-10) - the v2.1 wave's design gate

CRITICAL: C1 Change-state popover clipped by the pane (unusable at 1440);
C2 the state pill clips its own word ("Ope", dark contrast broken);
C3 header info line collapses below ~1200px (overlapping facts, tabs fall off).
MAJOR: M1 frame still cards not flush panes (R2 unmet in the parity pair);
M2 hit/miss dots violet-unknown + connecting line (misleads vs the report data);
M3 counts disagree (2x vs 11 vs 2); M4 wire words leak (known, Queue, verify/
invalidate in the ? sheet; Shift+C unlisted - picker has no visible entry);
M5 lifecycle track truncates its exit + false branch; M6 uppercase heads remain
(6 sites); M7 11px content text (7 surfaces); M8 Test runs tab missing the
in-tab compare grammar + button-in-link nesting; M9 title not a heading;
M10 duplicate rows indistinguishable; M11 flat rows waste 45px.
MINOR: m1-m11 (chart slabs, orphan sparkline, card-grid tiles, muted badge
hue, chip wrap, unlabeled sort, ? sheet grid, em-dashes x2, placeholder,
one-column scroll, dark selection).

FIX WAVES (the sweep's zoning, adopted): FX-1 header+popover+pill+track+title
(C1,C2,C3,M5,M9); FX-2 truthful facts (M2,M3,M4) - DefectHeader dots after
FX-1; FX-3 flush frame (M1,M11); FX-4 floors+caps (M6,M7,m8) after FX-1.
NEXT WAVE: M8 (compare grammar in-tab + nesting fix), M10, m1-m11.
KEEP (verified good): Signature compaction, ResultErrorBlock parity,
next-step sentence, action row, tab icons, focus rings, light theme.

## FX-1 FIX ROUND: the header & popover sweep (C1, C2, C3, M5, M9; delivered 2026-11-11)

- [x] C1 popover clipped by the pane: .state-pop anchors at the summary's
      LEFT edge (left: 0, opens rightward; right-anchoring opened past
      the pane's left edge where the pane's overflow cut it) and its
      width clamps to the .dview container (min(400px, calc(100cqw -
      32px)), never 100vw). Live Playwright evidence at 1440/1180/980
      x dark/light: the popover bbox inside the pane AND the viewport,
      44/44 checks green (before: 172px past the pane edge at 980 dark).
- [x] C2 the pill clips its own word: the ROOT CAUSE was a cascade
      fight - the shared `.info-data > *` chrome rule (min-width:0,
      padding:0) matched the pill at equal specificity and shipped
      later in the bundle, stripping its padding (word touching the
      edge -> subpixel "Ope"). The base rule is now span-qualified
      (span.statepill, always ahead in the cascade) with explicit
      flex-shrink: 0 + min-width: max-content guards. The dark Open
      pill's word moved off broken-on-bg (#2a1917, minted for the
      package's bright amber; 2.6:1 over the salmon fill) onto failed's
      white on-bg (6.5:1 dark / 4.6:1 light) - the report StatusLabel
      pairing the parity shot proves. Live: pill scrollWidth ==
      clientWidth, word whole, padding 10px, both themes.
- [x] C3 the header info line collapses below ~1200px: .dhead-info
      wraps (flex-wrap: wrap, row-gap 4px) with every fact nowrap
      (whole facts move, words never break), the dots hide under a
      520px detail container (@container on .dview - never viewport
      media), and the title wears the report's .rp-title 2-line clamp.
      Tab strip overflow: the shared chrome already scrolls with the
      bar hidden; the affordance is now FADE MASKS keyed to
      data-scroll (readTabsScroll: scroll + ResizeObserver, riding the
      tabsEl ref because the strip mounts after the detail fetch;
      motion-safe smooth scroll). Live: no overlap/mid-word/overflow at
      the three widths, 6 tabs reachable, data-scroll=start engages at
      1180 where the strip overflows.
- [x] M5 the lifecycle track truncates its exit + false branch: the
      exit label is nowrap with no max-width/ellipsis ("Closed: not a
      defect" reads whole next to "from any state"), the rotated stem
      connector is GONE (it drew a false exit-only-from-New branch;
      the words carry the from-any-state law), and the track caps at
      max-width: 560px (live: 550-560px at every width, was stretched
      across a 900px tab).
- [x] M9 the title is not a heading: the title is now an h2 (R10's
      heading law) wearing the 2-line clamp, and rename lives on a
      separate pencil button (data-testid="defect-rename", the app's
      one pencil icon) plus the r key - a stray click on the title
      does nothing. The renameHint path now routes through
      startRename(), fixing the pre-existing bug where `r` opened the
      editor with an EMPTY draft (the draft is seeded from the title).
      Zone notes: DefectHeader is in FX-1's zone, so the V3-D NOTED
      seam (Compare button vs picker) stays as ledgered for a future
      round.
- [x] C3 tail (error block min-width): measured live at 1180 in both
      themes - the Overview error block sits INSIDE the pane with the
      current data (848/950px vs pane right 1180); the surface is owned
      by OverviewTab/ResultErrorBlock (outside FX-1's zone), so no
      edit was made and no spill reproduced. Left to the sweep's next
      wave if a data shape still spills.
- [x] Specs: defectsHeaderFx.spec.ts NEW (22: C1/C2/C3/M5/M9 as
      source-scan gates + mounted structural asserts - jsdom cannot
      lay out, the defectsFrameV3 precedent; the live bbox evidence
      lives in this entry) + the "defect header fits every verified
      width" requirement in specs/defect-view/spec.md. Shift+C /
      Group by NOT re-litigated (the sweep could not fire synthetic
      keys; picker 17/17 + the grouping matrix stay green).

## FX-2 FIX ROUND: truthful facts (M2, M3, M4; delivered 2026-11-11)

- [x] M2 the dots mislead: DefectHeader's last-10 hit/miss dots drew
      violet hist-status-unknown rings JOINED BY A LINE (a stepper
      read, the owner-rejected thing) labeled "no failure recorded"
      while the report showed the case failing all 10 runs under a
      merge candidate. FIXED to the sweep's grammar: NO connecting
      line (plain 6px gap), filled dots for outcomes the wire can
      name (hit = failed tone, green miss = passed tone), and the
      third state is a HOLLOW NEUTRAL ring (text-muted, never a
      status hue - unknown is a result status, not a defect fact)
      with the filled/hollow shape difference pairing the tone.
      DATA HONESTY (the dispatched question, decided): the dots
      derive from the occurrence timeline, whose third state means "a
      linked case RAN in this run and none passed"; the wire carries
      NO case-level result status and NO other-defect stamp, so the
      sweep's "failed, matched a different signature" label is NOT
      derivable and is not claimed - the label states exactly the two
      facts the wire has ("no failure of this defect; no linked case
      passed"). The shared grammar lives in comparePicker.ts
      (runOutcome kind 'nopass' + runOutcomeSentence) and feeds BOTH
      the header dots and the compare picker's quick-pick dots (same
      rewrite: no line, no violet, hollow nopass - the picker's dots
      are the header dots' grammar by contract, so leaving them
      violet+joined would re-ship the lie one Shift+C away; a
      deliberate, flagged zone extension, disjoint from FX-4's
      CSS-floor targets in the same file). WIRE GAP LEDGERED: a
      future timeline field (per-run linked-case outcome, or the
      other defect's stamp) is what would license the distinct
      "failed elsewhere" dot; specced in the FX-2 requirement.
- [x] M3 the numbers disagree (info 2x / tab badge 11 / tab rows 2 /
      Occurrences-by-run 11 runs 2 occurrences): the Test runs tab
      Counter now counts the rows the tab lists - occurrence runs
      (timeline hit ticks; honest for the loaded 30-run window, one
      feed with the dots) - and the Overview timeline head owns BOTH
      numbers in one sentence, "Last N runs, H with this defect"
      (the bare Counter that read as "11 occurrences" is gone; the
      strip's aria name carries the same sentence; empty feeds keep
      the plain "Occurrences by run" label). RunsTab needed no edit:
      its rows already count honestly per group.
- [x] M4 old words leak + no picker entry: DefectsOverview's latest
      rows chip reads stateLabel ("Open", never the raw wire word;
      data-state keeps the wire value), the stat tile reads
      "Suggested" (the chip's own word), and the two copy tails that
      sent users to "the Queue" follow; keymap.ts relabels v/i from
      the verb table ("close as fixed", "close as not a defect (opens
      the strip)") and LISTS Shift+C "pick what to compare"; the
      Compare button is a SPLIT button whose caret opens the picker
      (aria-expanded mirrors it via the compareOpen prop; the word
      keeps the defect-compare link) - the picker finally has a
      visible entry, closing the V3-D NOTED seam.
- [x] Specs: the "Truthful defect facts" requirement (4 scenarios,
      incl. the ledgered wire gap) + defectsFactsFx.spec.ts NEW (11:
      the three dot states + honest labels mounted, the source gates
      for line/violet/hollow, the tab badge = occurrence runs, the
      Overview head sentence + singular/empty degrade, the split
      button + aria-expanded, the sheet rows, the overview words);
      defectsComparePicker/Workflows adapted (the nopass kind +
      sentence, the picker's run-4 nopass fixture, the selects'
      exclusion lists).

## FX-4 FIX ROUND: floors and caps (M6, M7, m8; delivered 2026-11-11)

- [x] M6 UPPERCASE small caps gone from the zone (R12): every swept
      head now reads sentence case at --tor-text-sm 600 with NO
      letter-spacing - KeyboardHelp .khelp-sec h4 (the ? sheet's
      Registry/Detail/Everywhere; titles were already sentence case,
      the uppercase was pure CSS; re-grepped after FX-2's keymap
      relabel), DefectCasesSection .dcases h3, PatternEditor
      .pat-preview h4 (also cured its 11px), DefectComparePicker
      .cpick-field > span (Base/Current; re-grepped after FX-2's dots
      rewrite - the selectors moved to :394), IssueComposer
      .c-sections legend, pattern/ServerPreview .svp-h, DefectCompare
      View .dcv-baselabel; PLUS the re-grep finds beyond the sweep's
      list: PatternEditor .pat-splitmark (an auxiliary chip, not a
      head: kept 2xs, dropped only the transform/tracking) and
      MuteDefectCases .mc-cases legend (not uppercase, but the
      composer legend's twin anatomy - moved to the same head law for
      consistency). GATE: `grep -rn 'text-transform: uppercase'
      web/src/components/defects web/src/views/Defect*` prints exactly
      ONE line - RegistryLane.vue:2154 (.reg th, the TABLE anatomy's
      column heads) - which is OUTSIDE FX-4's zone (the carve-out
      allows CSS value changes only where M7 demands; this is M6) and
      is FLAGGED to the RegistryLane frame owner with the one-rule
      fix (sentence case, sm 600, drop transform + tracking); the
      gate spec carries it as the single-entry known-remaining
      ledger so any second hit anywhere fails.
- [x] M7 content text off the 11px step: every --tor-text-2xs use
      under components/defects/** + views/Defect* grepped and
      classified per the ux-overhaul lane E precedent (reportTypeFloor
      .spec.ts; the recorded ruling "All relevant text should be min
      12"). 21 CONTENT uses moved to --tor-text-min: DefectStatusGlyph
      .glyph (every state word outside the pill), DefectsOverview
      .state-chip (stateLabel words), DefectHeader .state-item-tag,
      RegistryRow .verb, RunsTab .r-status-word/.r-dur/.r-msg/
      .r-changed, CaseResultsTab .c-muted-tag/.c-msg, CasesTab .hint,
      DefectCasesSection .dmute/.dlink-go, SignatureTab
      .kgap/.knote/.tcases/.tmeta/.pat-hint/.split-sub, CaseRunGroups
      .crg-match/.crg-changed (diff marks are content - lane E moved
      sec-changed; the base ROLE mark stays auxiliary like
      row-compare 'vs'). 20 AUXILIARY uses keep 2xs (ids: case/run/
      issue-ref/branch ids; chips: source chip, window tags, split
      mark, split-pin ids, base mark, keycaps, the filter slash,
      actor initials; attribution meta: a-meta/iss-meta/c-meta/
      r-when; carets). 9 heads left 2xs/min entirely for sm 600 (the
      M6 list + the mute legend). RegistryLane untouched (its 2xs =
      carets, its 2 min badges are FX-3's own) - ledgered in the spec.
      The full per-use classification rides defectsFloorsFx.spec.ts
      (the exact per-file [aux, content] ledger - a new unclassified
      2xs use fails the gate).
- [x] m8 em-dashes out of visible copy: CaseRunGroups' empty state
      reads "No runs in the current filter: the case is still linked
      to this defect." and PatternEditor's split-mark tooltip reads
      "pinned for split (from the compare view): leads the preview";
      a comment-stripped zone scan finds ZERO em-dashes left in copy
      (comments are not copy; the spec gate enforces it).
- [x] Specs: the "Type floors and case laws (FX-4)" requirement (5
      scenarios: no uppercase, content never under the floor, ids/
      auxiliary keep 2xs, no em-dashes, the LEDGERED RegistryLane
      table-head exception) + defectsFloorsFx.spec.ts NEW (5 gate
      tests: the uppercase gate with the single-entry
      known-remaining ledger, the exact per-file classification
      ledger, spot asserts on the sweep-named content uses, the R12
      head-law scan over all 8 swept heads + the mute legend, the
      comment-stripped em-dash scan).

## NEXT WAVE lane M8: the Test runs tab's in-tab compare grammar (delivered 2026-11-10)

- [x] The nesting fix (the sweep's real bug, done first): RunsTab's
      run-header BUTTON containing the run's router-link became a
      disclosure button (chevron, aria-expanded, aria-controls over
      `runs-group-rows-{run}`) with the run link as its SIBLING in the
      same header row; the row-level vs verb rides OUTSIDE the row's
      result anchor (the .r-expand/.r-main sibling law the child rows
      already had). The spec-level law: no interactive element ever
      nests inside another in the defect view.
- [x] The shared CompareFilterBar mounted in the tab (the compare
      surfaces' own component, defects/compare/CompareFilterBar.vue,
      consumer mount only, never edited): the filter field matches
      case, run (title, RUN- short id, tail) and branch; the
      Failed/Broken/Changed/This branch chips are client-side filters
      over the loaded groups (statuses OR together; Changed and This
      branch AND with them); counts are whole-set numbers over every
      loaded row; a zero dimension disables its chip at count 0 (never
      a hidden or dead chip); a filter that empties the view reads
      "No occurrences match the current filter." with a Clear filter
      verb while Load more stays reachable (a later page may hold
      matches); the filter state resets on a defect switch. This
      branch = the branch of the defect's newest occurrence.
- [x] Per-row vs links: every occurrence row carries the report's
      row-compare verb through comparePicker.ts's builders: left =
      this occurrence (leftRun = its run), right = the SAME CASE's
      newest occurrence in the base run, the base resolved per row as
      the run's predecessor in the defect's timeline (the run-pairing
      page's own default base resolution, the same previous-run default
      the picker's defaultPick resolves to, so every delta reads
      forward; the design doc's oldest-run base was refined to this
      per-row previous-run base because the redirect grammar needs a
      cross-run pair for essentially every row and the previous run is
      stable per row as pages load). CompareEntryView redirects the
      pair into the run-pairing page at the case. A pair that cannot
      be built (no older run loaded, or the case has no occurrence of
      the defect in the base run) renders a disabled vs with its
      reason exposed in title + aria-label, never a dead link.
      comparePicker.ts gained ONE additive pure helper (rowVsSides).
- [x] Specs: the "The Test runs tab's in-tab compare grammar (M8)"
      requirement (5 scenarios: the filter field dimensions, the
      client-side whole-set chips with zero-disable, the honest
      filtered-empty state with the reachable pager, the vs link
      targets, the vs degrade with its reason) + the "No interactive
      nesting in the run header (M8)" requirement (1 scenario) in
      specs/defect-view/spec.md; defectsRunsTabCompare.spec.ts NEW
      (12: the disclosure-button anatomy + no-nesting DOM scan, the
      aria-controls toggle, the bar's four chips with whole-set
      counts, the OR/AND chip semantics, zero-dimension disable at 0,
      the field's case/run/branch needles, the honest empty state +
      clear, the reachable pager under an emptied filter, the defect
      switch reset, the vs target pairing the same case's newest base
      occurrence, both degrade reasons, the grammar independent of
      visibility filters); the FX-4 ledger's RunsTab entry moved
      [2,4] -> [3,4] (the vs verb joins .r-branch/.r-when as auxiliary
      2xs, the row-compare 'vs' precedent).

## OWNER ROUND FIX (review verdict FIX-FIRST: 2 musts + 1 should, 2026-11-10)
- [x] MUST 1 (the whole-set chip law goes LIVE): defectsChipsLaw.spec.ts
      NEW (2 mounted tests). The reviewer's mutation (the open count
      fetch carries ?q= and openTotal reads the searched feed) kept all
      346 defects tests green: countForChip's unit test pins dead code
      (no production caller) and no mounted test ever typed a search.
      The new spec mounts the view, asserts the two limit-1 count
      fetches carry NO q (mount + after a typed search with the 300ms
      debounce flushed), the row feeds keep ?q= (the list narrows
      server-side), the Open/Closed/Suggested/Muted badges and the
      count line never move under the search, and Total == the sum of
      the four badges read off the DOM. Red-probe run: the reviewer's
      exact mutation applied, the spec REDS (Open badge '1' vs '2' and
      the count-fetch shape), mutation reverted, spec green again;
      DefectsView.vue itself needed no change (the law was wired
      right, only untested).
- [x] SHOULD 3 (folded, the skipped classification): matchState 'ran'
      is now failed/broken ONLY (defect_views.go), exactly the pair
      the timeline dot's ranNoMatch counts; skipped/unknown latest
      attempts get the fourth state 'skipped' (CHOICE: a fourth
      matchState over folding into passed-neutral: the wire must not
      claim a skipped case passed, and the No-passed chip's own title
      "rows where the case did not pass" keeps counting them; the
      No-match chip now agrees with the dot on failed/broken only).
      Wire pins in it_defectview_runs_test.go: a skipped run in
      TestDefectRunsScope (matchState 'skipped', 4 states counted) and
      the dot/tab agreement pin in TestDefectRunsTimelineRanNoMatch
      (the skipped tick neutral on every timeline field AND its runs
      row 'skipped'; red before the fix: matchState 'ran'). Openapi
      enum + golden regenerated. KNOWN LEFTOVER for the runs-tab owner
      lane (tabs/** landed, untouchable here): RunsTab's badge fallback
      renders the check+'passed' shape for 'skipped' rows and showVs
      (stateOf !== 'passed') still offers a vs control on them; the
      wire underneath is honest, the component grammar catches up when
      that zone next opens.

## POLISH WAVE: M10 + the m-items (the Opus sweep minors; owner ruled DO, 2026-11-11)
All delivered in the defect-view zone (the sweep's verdict list at
the top of this file). Per item:
- [x] M10 (duplicate rows indistinguishable): RegistryRow's LIST
      anatomy renders the kind as an auxiliary suffix chip (11px, the
      sweep's own license) ALWAYS on suggestions — the dispatch's
      ruling over the sweep's collision-only alternative, with the
      honest reason recorded in the component + spec (a title-prefix
      twin can sit on the next page or arrive with the next reload,
      and suggestions are exactly the rows whose kind must be known
      before confirming). Defect/mute rows carry no chip (their kind
      mark is the glyph + its word). The treeitem carries an explicit
      comma-separated aria-label (state word, title, kind, count) —
      it read "SuggestedFailed: ... 9×" run together.
- [x] m1 (the overview chart slabs): DefectBars gains maxBarWidth
      (the overview passes 24): the strip's rendered width composes
      min(100%, n x (cap + gap)px) so two 1× runs render two ~24px
      ticks, never ~350px slabs; the fill stays the theme-damped
      --tor-seg-failed (already bound); the caption is ONE sentence
      ("Occurrences in the N most recent runs that fired, across
      <set>.") — the run-on parenthetical + "Open a bar" tail are
      gone ("runs that fired" carries the exclusion rule).
- [x] m2 (the orphaned sparkline): the latest-defect sparkline moved
      INSIDE the row button, on the meta line, one right-aligned
      cluster with the facts (the registry row's grammar) — no more
      lone glyph ~160px right of the text.
- [x] m3 (the stat-tile card grid): the overview's five stat cards
      became ONE inline facts line (facts separated by quiet dots,
      each fact its own click target + testid, values tabular 600) —
      the banned identical-card-grid pattern is gone.
- [x] m4 (the salmon Muted badge): the Muted chip's badge is
      NEUTRAL (control-bg / text-secondary, the Total pair); a
      whole-set 0 dims with its disabled chip. Muted is never a
      status hue (DefectStatusGlyph's own law); the broken-hue reader
      left the file and the intentTokenMigration STATUS_TRUE ledger
      entry with it.
- [x] m5 (the lone "Muted 0" wrap): under the squeezed filter
      cluster (<430px container, the report's own N2 law) the Total
      chip drops its WORD (badge only; aria-label="Total (every
      row)" keeps the name) so the chip row never orphans the last
      chip onto a second line.
- [x] m6 (the icon-only Sort trigger): the trigger always shows its
      label, shortened to "Sort: <key>" (aria/title match), and the
      direction icon is now visible at EVERY width (the report hides
      its icon at full width; keeping it exceeds parity honestly).
      The <430px label collapse is deleted — wide viewports have
      narrow split panes exactly where the label was needed; only the
      quick-row padding squeeze survives.
- [x] m7 (the ? sheet's misaligned EVERYWHERE grid): every section's
      dl shares ONE fixed-first-track grid template (3.75rem 1fr,
      sized for the widest keycap "Shift+X"), so all description
      columns align (Everywhere's started ~50px left of the rest).
- [x] m9 (the hidden "Please Select"): VERIFIED real — OverviewTab
      bound :value="ovMode || null", so a defect on the project
      default ('') rendered Naive's dead-end placeholder on Edit.
      Fixed at the root: the select binds ovMode directly ('' matches
      its own "Use project default" option) and carries the real
      placeholder "Pick a rule" as the honest fallback.
- [x] m10 (one-column select does nothing visible): a FRESH
      selection at ≤980px scrolls the detail pane into view,
      motion-safe (instant under reduced motion), row-to-row switches
      do not re-scroll. PICK: the report's own narrow precedent hides
      the detail pane entirely and serves details from the external
      route (a page swap); the defect registry has no standalone
      detail route and the stacked posture is FX-3's landed design, so
      the pane scrolls itself into view instead.
- [x] m11 (dark selection green label): root cause found in source —
      `.dopen:hover .dname` paints the label the LINK hue (spring
      green on dark), so a hovered/focused SELECTED failed row read
      "passed-ish" (the sweep's first shot; neutral after reload
      because the hover was gone). The selected row's label now pins
      to the neutral primary text under hover AND focus-visible, in
      both anatomies (list + table); unselected rows keep the hover
      affordance.
- [x] m8 (em-dashes): verified ZERO via defectsFloorsFx's
      comment-stripped zone scan (landed at e49079b, still clean); no
      new em-dash copy added by this wave.
Spec delta: the "Registry polish (the Opus sweep's M10 + m1-m11
wave)" requirement + 2 scenarios in specs/defect-view/spec.md. Tests:
defectsPolish.spec.ts NEW (16: the kind chip per suggestion kind +
the aria name with separators + the twin without a chip, the bar-cap
law at its source + the one-sentence caption + the damped fill, the
spark-in-row cluster, the facts line, the neutral muted badge, the
Total-word squeeze law, the always-labeled sort trigger, the shared
sheet grid, the Closes-when ''-binding + placeholder, the ≤980
select-scroll incl. reduced-motion + no-re-scroll + wide-no-scroll,
the selected-label neutrality guards) + the family ADAPTED
(ShellRedesign sort aria + caption, FactsFx/UnifiedRegistry the
facts-line classes, FloorsFx the RegistryRow [2,1] ledger entry with
the .kind reason, intentTokenMigration the dead muted entry
removed). Vision-critic screenshot round owed to the orchestrator
(the FX precedent: light+dark at 1440/1180/980, the registry rows
with twins, the overview, the ? sheet, a narrow-viewport select).

## OWNER ROUND 3, ITEM 9: trends linked to the actual test run (dashboards lane, 2026-11-10)
- [x] widgetRunLinks (web/src/lib/dashboardCharts.ts): the pure
      chart-to-run map — verdict-trend/quality-stack carry one link per
      plotted point (x-axis order; label = run title, else the short-id
      form), verdict-pie is ONE link for its one run, counts-bar /
      metric-line / kpi link nothing, malformed payloads degrade to no
      links. Cursor law in the same builders: linked series render
      cursor pointer (explicit), aggregate series cursor default (no
      false affordance).
- [x] WidgetRenderer.vue: echarts click (vue-echarts event binding) →
      router.push to the NAMED testrun-report route (never a raw URL);
      out-of-bounds dataIndex no-ops. New optional props project (the
      builder preview passes none, so links stay off there) and
      run-links=false (TV mode: DashboardRuntime passes !tv — a kiosk
      board must not navigate on a stray click). The keyboard/SR
      fallback: a visually-hidden anchor strip under the canvas, one
      real anchor per run (href through safeHref at the sink per
      tor/safe-url-binding, full id on title), clip-hidden until
      focus-within reveals it as an overlay strip (clip keeps the
      links tabbable; display/visibility hiding would drop them from
      the tab order).
- [x] DashboardView.vue (project overview cards): the pass-rate
      polyline is ONE link to the project's LATEST run report — the
      sanctioned fallback shape (per-point hit areas on a 32px
      decorative polyline have no honest hover grammar and would add
      up to 12 tab stops per card; the boards' charts own per-point
      navigation). Click stopped from the card's own open(); Enter
      stopped at the anchor; accessible name states trend fact +
      destination; hover tints the stroke link-colored, visible focus
      ring; no-run cards render no link.
- [x] Verified, not redone: the defect header's history dots already
      route to testrun-report (FX-2, DefectHeader.vue dots computed).
      NOT touched, noted for the follow-up: the defects registry
      overview occurrence chart (DefectBars.vue — the defects-polish
      lane is LIVE in components/defects/**).
- [x] Specs: specs/dashboards/spec.md delta in this change (ADDED:
      "Trend charts link their runs" 5 scenarios, "The project
      overview's pass curve links the latest run" 2 scenarios, "Other
      trend surfaces follow the same law" coverage note). Docs:
      docs/how-to/dashboards.md gained the "Trends link their runs"
      section (no nav change: page exists).
- [x] Tests: tests/dashboardCharts.spec.ts NEW (17: widgetRunLinks
      order/labels/pie-single/aggregate-empty/malformed-degrade, the
      cursor law across all five builders, the mounted click path —
      dataIndex → testrun-report push, pie any-segment, out-of-bounds
      no-op, the fallback anchors' safeHref hrefs + title + SPA click,
      links off without project / with run-links=false / on aggregate
      charts / in error state); tests/projectOverviewOwnerRound.spec.ts
      EXTENDED (3: the curve anchor's href + aria + title, curve click
      → run report while the card click still opens the project,
      no-run card renders no link; the svg aria assertion updated to
      the anchor-carries-the-name shape).

### Polish wave review verdict (claude-sonnet, GREEN 2026-11-10; mutation caught 15/16)

Minors ledger: m-a the m11 pin is source-string-tested (a computed-style
browser test would be stronger); m-b a formatting slip at RegistryRow:133;
m-c a redundant base .dname color; m-d the m10 watch without immediate
(deep-link first-paint scroll judged acceptable); m-e the m1 gap
arithmetic at >12 bars is cosmetic.

## OWNER ROUND 3, ITEMS 6-8: the runs-tab asks (2026-11-10, delivered)

- [x] 6. THE OR SET: "?status=open,queue should be OR, show both."
      The dispatch's suspicion was half right: useDefectsRoute already
      parsed comma lists, but the COMPOSITION law (registryRows'
      matchesChips) AND-composed them (kind chips scoped, state chips
      narrowed through the candidate relation) — open,queue showed only
      open-candidate suggestions, the opposite of the ask. matchesChips
      now ORs: a row matches iff any active chip ALONE selects it
      (exactly countForChip's predicate — badges, disables and the list
      read one truth); the candidate-state narrowing
      (suggestionCandidateState/muteDefectState) is DELETED with the
      AND-composition that motivated it. The chips are SINGLE-SELECT
      (useDefectsRoute.toggleChip: clicking a chip sets its one status;
      the sole active chip untoggles to Total); the comma list is the
      URL/deep-link grammar, where every named chip renders pressed
      (the honest mirror of the URL truth; "none pressed" would read
      Total over a filtered list). ZONE NOTE (flagged): registryRows.ts
      is not on the dispatch's allowlist, but the fix cannot land in
      the composable alone — the composable already parses the set; the
      semantics live in the pure row model. RegistryLane itself is
      UNTOUCHED (never-touch list); its now-dead "a mute can never be
      closed" empty-state branch is flagged to the RegistryLane owner.
      Tests: defectsUnifiedRegistry (the OR matrix incl. the owner's
      exact open,queue ask mounted + the union-never-exceeds-badges
      law), defectsRoute (single-select + the sole-chip untoggle + the
      deep-link list parse), defects (single-select restore),
      defectsFrameV3 (a composed deep link under Status grouping)
- [x] 7. THE GROUP-BY TOGGLE: "make it toggle (grouped by test runs or
      tests)". RunsTab gains the toggle (Test runs | Tests; the
      segmented chip grammar, one pressed value), session-remembered
      under tor.defects.runsGroupBy. Tests regroups the SAME rows
      client-side (no refetch — pinned): the case group header carries
      the case's FULL NAME + "n of m runs matched", the runs under
      keep their matchState badges with the RUN identity (RUN- short
      id mono + title tail, full title on the title attr) as the row
      context; both groupings keep the filter bar, the M8 nesting law
      and the first-three expansion default (per grouping).
- [x] 8. THE RUN PROPERTIES: "similar to the history". The runs-scope
      wire carries runProperties (defect_views.go: one IN-batched read
      over the page's runs, the run detail's own fold — last source
      wins, _-prefixed stripped, per-run key cap 100; every row of a
      run shares the folded map). The run group header renders the
      compact props line (chosen history-subset first [historyPrefs'
      prop.* columns, the settings-defined set], ad-hoc keys ASC after,
      cap 4, branch never duplicated) + the +N overflow popover with
      the FULL set in the Labels-grid grammar (Esc + outside-click
      close, one popover at a time, the line stays when rows
      collapse); under Tests each row carries its run's chosen-first
      chips (cap 2, the history row grammar). Openapi: the wire field
      + the scope= query param documented; golden regenerated. Tests:
      it_defectview_runs_test.go TestDefectRunsScopeRunProperties (the
      fold: source precedence, the internal-key strip, branch carried,
      the property-less run omitted, the plain scope unchanged) +
      defectsRunsTabOwnerRound3.spec.ts (11: the toggle anatomy,
      regroup-no-refetch, session memory, filters over the regrouped
      view, the props line order both with and without chosen columns,
      the branch-only run, the popover full set + Esc, the
      collapsed-line law, the tests-mode row chips)
      FX-4 ledger: RunsTab [5,7] -> [6,10] (.r-runctx joins the aux
      2xs ids; the props line/overflow/popover keys ride min)
      DOCS (flagged, not this lane's zone): docs/how-to/defects.md
      does not exist yet (the V3 docs lane's open item) — items 6-8
      join its owed content: the ?status= OR grammar, the runs-tab
      Group-by, the run props line.

### Round-3 review verdict (claude-sonnet, FIX-FIRST 1 must 2026-11-10) - FIXED

Must: the Tests n-of-m denominator shrank under a filter - fixed at
9d5b3e4 (the count walks the unfiltered loaded groups; spec pins the
Match-chip case). Mutations caught: the OR narrowing (2 specs), the
_-prefix strip (Go). Minors ledgered: the loaded-pages caveat, the
popover focus pattern, the Tests-mode tooltip-only prop values (the
popover is one click away in Runs mode only - ledgered against the
no-tooltip-only law), the 100-key cap.
