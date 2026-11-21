# Tasks

- [x] 1. THE ROW: the [DFC-XXYYZZ] badge chip (the badge component,
      not raw text), line 1 = badge + state + count + last-seen
      facts, line 2 = the defect title/description as the subtitle
- [x] 2. THE ACTIVE LANGUAGE: the selected-row style extracted as the
      ONE shared list-activation style (the test-selection law),
      applied to defect rows, test rows, every list; DESIGN.md
      records the token
- [x] 3. GROUP BY: buttons/rail when space allows (the tree rail
      pattern), the dropdown only when it does not fit
- [x] 4. THE MERGE-STRAY: root-cause the post-merge suggestion
      (hash-title + the uncovered occurrences); the suggestion title
      derives from the message head never a bare hash; the merge flow
      covers the union (absorb or ask); red-first repro
- [x] 5. TEST CASES UNDER A DEFECT: short-ULID badges (TSC-? or the
      case name) + the case name + the hierarchy path; never a bare
      id string
- [ ] 6. MOVED to add-defect-typed-links (the state column built
      once there)
      MOVED (advisor ruling, scope change mid-lane): lands in the
      add-defect-typed-links change (specced 5e7aff27 — the
      defect_extlinks model carries the state column; building it
      twice would mean migrating twice). Nothing was started here.
- [x] 7. Gates: vitest + typecheck + lint; the copy laws; the ULID
      law; DOM evidence in _work/defect-ux-2/
