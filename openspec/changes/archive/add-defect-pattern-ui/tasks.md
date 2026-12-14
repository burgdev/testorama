# Tasks

## 1. Shared signature module (client mirror of the Go engine)

- [x] `web/src/components/defects/signature.ts`: the API payload types
      (signature, generatedPattern, matchSource, patternOverride), the
      halfway-form normalizer (preNormalize port), a JS regex compiler
      with leading `(?i)` handling and honest degradation, the override
      matcher port (empty side = wildcard, both empty = never), the
      GeneratePatterns port (token table, ordered-trace join), and the
      merge pattern combinator
- [x] Types stay local to the lane zone (api/types.ts is shared wiring;
      extending it is flagged for its owner, not edited)

## 2. The signature popover (defect + suggestion)

- [x] `SignaturePopover.vue`: normalized signature lines, generated
      regexes, token legend, recent matching examples (defect variant),
      sample message/trace (suggestion variant), precedence block when
      overridden, merge-candidate hint for message-tier suggestions
- [x] Wired in the defect detail pane and the queue lane's detail facts

## 3. The pattern editor + split preview

- [x] `PatternEditor.vue`: editable message/trace regexes prefilled from
      the effective pattern, live client validation, reset-to-generated
- [x] Split preview: fetches the most recent occurrences' failure text
      via the per-result document endpoint, evaluates the draft exactly
      like the server (halfway form), lists the rows that will re-enter
      triage BEFORE saving, with an honest coverage note
- [x] Save = PUT with the consequence stated in an inline confirm strip;
      clear = DELETE with its consequence stated; server
      detached/absorbed counts toasted back

## 4. Merge affordances

- [x] Queue lane: message-tier suggestions read as merge candidates
      (copy: attach + case link, no fingerprint rewrite), confirm button
      relabeled Merge, reuses POST /triage/queue/{id}/confirm
- [x] `MergeDefects.vue` in the defect detail: pick a target, the
      composition stated (broaden target, void source, fingerprint
      unclaimed), optional retire-as-invalid, executes the two PUTs in
      order

## 5. match_source visibility

- [x] Registry rows + detail pane carry an override marker with the
      popover explaining precedence

## 6. Verification

- [x] `web/tests/defectsPattern.spec.ts`: popover renders stored
      signature + regexes; editor round-trips PUT/DELETE with consequence
      copy; split preview lists affected occurrences; queue merge calls
      the confirm endpoint; merge-two-defects PUTs target-then-source
- [x] Existing defects.spec.ts stays green; vitest suite + build clean

## 7. Fix-first round (review 2026-11-08)

- [x] BUG 1 mergePatterns wildcard sides: an empty side is a WILDCARD,
      never narrowed to the other side (altSide returns '' when either
      side is empty; identical sides stay unalternated); opposite-side
      wildcards (trace-only target + message-only source) return null:
      no target PUT, the source is only voided, and the plan copy says
      so. Cross-combination claim of alternated sides stated in the copy
- [x] BUG 2 preview + RE2: preview suppressed while browserLimited
      (RE2-valid/JS-invalid drafts no longer show every row falling
      out); lookarounds + backreferences flagged live with save blocked
      (probe-verified RE2 hard-rejects); \\A/\\z/POSIX-class divergence
      named in the note; unknown inline flags like (?U) mark the pattern
      browser-invalid instead of being dropped
- [x] Merge plan copy: computed-target conversion + unclaiming, the
      non-atomicity warning up front, cross combinations
- [x] Editor consequence copy: detached rows re-enter the MATCHING
      ORDER (may attach to another defect or open as suggestions);
      preview scope (12 of K); absorbed includes plain misses
- [x] Queue callout: policy-mute of the linked case + the
      409-on-invalid-candidate refusal
- [x] Popover content carries role=dialog + aria-label (the trigger's
      aria-haspopup is now truthful)
- [x] New tests: wildcard-side merge stays wide; opposite wildcards
      skip the target PUT; preview suppression; live RE2 flags + save
      block; (?U) browser-invalid. 16/16 green; build type-checks the
      lane's files clean (the dashboards lane's WIP errors aside)
