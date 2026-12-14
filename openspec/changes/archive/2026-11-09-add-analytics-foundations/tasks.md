# Tasks: add-analytics-foundations

Schemas under the fresh-schema law (edit the owning CREATEs, no deltas).
Each numbered group = one lane (rule 7: one openspec change per lane —
this file is the master; the lane's change dir references it).

## 1. Schema + derivation (behind rbac)

- [x] milestones + milestone_aliases tables in 00001 before testruns
      (the FK resolves); milestone_cases after test_cases
- [x] milestone_sources + milestone_source_hides in 00025 beside the
      requirement_sources pattern they mirror
- [x] testruns.milestone_id (nullable FK) + milestone_source
      ('source'|'manual'); manual always wins; derivation idempotent on
      every property write
- [x] Auto-materialize with guard rails: aliases (merge keeps old names
      resolving), the 100-cap on origin=ingest open milestones per
      project, the auto/tracker_only/off setting, ReDoS-bounded patterns
- [x] Re-derive: dry-run preview ("N runs would move, M unassigned"),
      bounded audited job, manual rows never touched
- [x] The projection columns on test_results (00001): message_key
      (normalized + indexed) + defect_id (the match-time snapshot;
      frozen, re-stamped only on explicit re-match)
- [x] property_keys registry beside label_kinds; label_kinds gains the
      same type column; the type enum text|int|float|semver|date|enum|
      commit; the inference heuristics (date: ISO/RFC3339/epoch-s/epoch-
      ms; commit: all-hex 6-64; enum: <=20 distinct); auto-infer on
      first seen + settings override
- [x] Named-group regex derivation: a typed key's regex groups register
      as queryable derived fields (parent, name, type); semver preset
- [x] defects.introduced_milestone_id + fixed_milestone_id (00002) +
      the stamping at first-occurrence/fixed-transition
- [x] RSQL fields: milestone==name|alias, milestone.status, milestone=
      isnull=true, version typed comparison, git.commit equality; the
      results/cases inheritance through the testrun join
- [x] The adversarial battery: cardinality cap, ReDoS patterns, alias
      loops, late-property re-derivation, manual-never-overwritten,
      cross-project id refusal, label-as-source refusal, ULID-not-
      commit, short-hash-is-commit
- [x] The AI-verdict ingest column + the format doc (a plugin example,
      never a runner)

## 2. Rollup + verdict

- [x] analytics_daily: project x day x [promoted property] x
      milestone_id x counts/durations/new-known/gates; milestone_id a
      key from day one; unassigned aggregates to the NULL bucket
      (landed 833e321; slice-replace rollup + the fix-round
      ratifications in proposal.md — late-signal day naming,
      watermark no-rewind, promoted-key backfill, the 256-char cap)
- [x] milestone_cases: per-milestone per-case final status + known +
      testrun_id (no FK — may outlive the run) — the post-retention
      "what was in X" answer (landed 833e321; the retention-tombstone
      ledger interplay DELIVERED: the fill's tombstone guard keeps
      purged-run stamps as memory — internal/db/analytics.go:151-170,
      pinned by TestFillRetentionTombstoneInterplay)
- [x] The milestone verdict: ordered rule (new failed > broken >
      known > unknown/not-run > passed), recomputed on run finish,
      frozen at released (landed 833e321; the freeze covers the census,
      'known' aligned with the run verdict's open-defect law — pinned
      by TestFillSkipsReleasedMilestone + TestFillKnownAlignedWithRunVerdict)
- [x] The per-run gate outcome feeds the gates counter (landed 833e321;
      cnt_gate_runs/cnt_gate_passed in RollupProjectDay, milestone-dimensioned)

## 3. CLI (the user law: NO git runtime dependency)

- [x] CI env detection: GITHUB_REF_NAME/REF_TYPE/SHA, CI_COMMIT_*
      (GitLab), GIT_BRANCH/TAG_NAME/GIT_COMMIT (Jenkins) — zero spawns
- [x] Direct .git file reads (pure file access): .git/HEAD -> branch
      (or detached sha); refs/tags/ + packed-refs walk for the tag;
      --no-git-props opt-out. Branch AND tag AND commit
- [x] --milestone / TESTORAMA_MILESTONE + --version /
      TESTORAMA_VERSION (both {KEY} templates) — CLI side: flags + env
      vars stamp milestone=/version= properties riding environment.props
      like env-file entries (flag > env var > env-file per key; {KEY}
      expands from the [cli] env_file); server consumption via the
      section-1 source rules (key `milestone`)
- [x] Bulk-assign API: POST milestones/{id}/testruns {ids|rsql} —
      bounded, audited (BLOCKED: needs internal/server shared wiring
      owned by the nav lane)

- [x] 3.5 Review follow-ups (GREEN nits): readCapped IsRegular check
      (FIFO hang); env-vs-.git branch disagreement + GITHUB_HEAD_REF
      fallback + CRLF/NUL/truncated packed-refs/orphan-^ tests (native
      fuzz target); URL-source uploads env-only capture (documented in
      the how-to + staged-batch property merge); GitLab MR
      CI_MERGE_REQUEST_SOURCE_BRANCH_NAME fallback + docs row

## 4. UI (ships WITH the foundations — user law)

- [x] The milestones page: list + readiness summary + the Unassigned
      bucket + Re-derive (with dry-run preview) (landed 1f4a93d)
- [x] Settings: property/label type management (inferred + confidence +
      override), the source-rules editor (the requirement-sources UI
      pattern), the auto-create setting
- [x] Run detail: the Milestone combobox (pick/create/clear + the
      source chip); bulk-assign in the runs list (landed 1f4a93d)
- [x] The dashboard milestone filter (@current/@previous) + the
      readiness dashboard template (Ready/At-Risk gates +
      contributing widgets)
- [x] Failures-by-reason over the projection (representative message,
      count, since, drill-down)
- [x] Stability badges + smart tags in the run grid (flaky/slow/new-
      failure; the duration-deviation chip)
- [x] The last-10 history strip on the result/case view

### 4b review round notes (wave 2, fix-first)

- TV-mode behavior change the COMMIT MESSAGE must carry: focused /
  embed widget surfaces' CSS text now scales 1.25 under `?nav=0&tv=1` —
  the old `--tor-dash-scale: 1` reset on the widget surface is gone
  (BoardWidgetView), so CSS text finally follows the root's runtime
  token the way ECharts canvas text already did (`scaleFontSizes`).
  Nobody ever wanted the split (title text 1× next to chart text 1.25×)
  — this is a FIX, but it is visible and must be said, not silent.
- Failures-tab fetch is LAZY (first tab activation, the
  ComposedResultDetail heavy-tab pattern): the failure-groups read
  route does not exist on every server, and the eager fetch meant one
  guaranteed 404 per run-with-failures view — tripping the journey
  suite's zero-failed-fetches law. The count badge honestly stays
  hidden until the tab is first opened (the group count is unknown
  until the endpoint answers); a session-restored Failures tab counts
  as opened (immediate watcher).

## 5. Tracker Phase B

- [x] ListMilestones for Jira (project versions) + GitHub (milestones) (landed 13ac468)
- [x] The periodic pull loop: upsert origin=tracker milestones by
      name/alias; never delete; one-way (never write back) (landed 13ac468; the
      alias-collision claim book + the loud 500-ceiling from the review folded)

## 6. Review + archive

- [x] Review (sonnet-5-5) per lane, fix-first rounds, commit by strict
      pathspec, archive (reviews folded per lane: 833e321 §2 "FIX-FIRST
      review + fix round", 0a6601c §4b, de63db9 §4c "two review rounds
      folded", 13ac468 §5 "2 MUSTs"; the archive record prepared in
      this slice — spec deltas + the delivery summary + validate green;
      the move itself rides the orchestrator's commit)
- [x] The ledgered follow-ups carry: retention-tombstone ledger
      interplay; the hash='' over-hold
      (interplay DELIVERED, section 2 — internal/db/analytics.go
      FillMilestoneCases tombstone guard + TestFillRetentionTombstoneInterplay
      + the reconcile territory pinned by internal/ops TestAnalyticsReconcileCoversOldDays;
      the delivered law restated in specs/analytics-rollup/spec.md.
      hash='' over-hold: VERIFIED REAL, BLOCKED in this change — the
      blobs-ledger refcount over-holds when a run_artifacts attachment
      row is rewritten with hash='' (real-hash -> PENDING transition;
      the guard `hash != "" && prevHash != hash` skips the superseded
      ref handback — internal/ingest/globals.go:358-367,
      writeRunArtifactRow; reachable via a globals-file replace whose
      attachment bytes are not in the same batch; unpinned by
      TestAddRunArtifactLedgerExactness which covers only identical and
      changed bytes). The fix is one guard restructure in
      internal/ingest — OUTSIDE this change's zone; carried forward with
      this evidence, never silently dropped)
