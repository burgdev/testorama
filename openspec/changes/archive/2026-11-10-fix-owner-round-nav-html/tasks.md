# Tasks

- [x] 1. The expanded rail's label orientation (left, per the owner)
- [x] 2. The square small-radius mini/normal toggle + the mini-view
      offset from the divider
- [x] 3. The HTML attachment preview renders the page (sandboxed
      iframe, source toggle retained)
- [x] 4. Adversarial tests: no script execution, no same-origin reach
- [x] 5. Review (claude-sonnet GREEN; urlSeq minors folded; ledgered rest)

### Review verdict (claude-sonnet, GREEN 2026-11-10; mutation 3/9-caught on the sandbox gate)

Task 5 (review) done. Minors folded: the urlSeq leak paths (unmount +
href-change now bump the sequence - an in-flight load can never mint a
post-unmount URL or attach the old blob to a new href). Minors LEDGERED
for a future polish pass: unknown/zero contentLength treated as small
(capped fetch gap), the bare view has no size cap, the redundant
toLowerCase, the scripts-mode modal same-origin pin, the bare-view
sniff unit cases, cookie/top pins beyond the e2e.
