# Tasks

- [x] 1. S1: the single filter row (strip absorbs the tabs; Changed
       default, All reset; deep-link landing adapts; specs rewritten)
- [x] 2. D4: hide the shell breadcrumb on the compare route
- [x] 3. Fuzzy step pairing (normalized volatile tokens -> renamed
       rows with inline name diffs)
- [x] 4. Step-parameter truth gap: decide + implement (per-step
       "params differ" marker OR drop params from the signature)
       — DECIDED: the per-step marker (the server's digest counts
       parameters; dropping them is a server change outside this
       lane's zone, and showing them closes the gap client-side)
- [x] 5. --tor-diff-* amber token (DESIGN.md first) + migrate the
       changed chips
- [x] 6. #stableKey deep-link alias + the show-all-pairs miss action
- [x] 7. CompareResultsView: unify or retire
       — DECIDED: unify (the direct view stays as the same-run home;
       its attachments chrome retired into the shared
       AttachmentsSection both surfaces mount)
- [ ] 8. Review (sonnet-5-5), fix round, commit, archive
- [x] 9. (from the implementation review) nits: singular/plural on
       the identical-attachments label + its spec; dead @step
       listener on PairDiffPane; the teaser-fetch-while-closed
       comment (or gate on section-open) — resolved as a comment
       (the bounded, differences-only teaser fetch is the design)
