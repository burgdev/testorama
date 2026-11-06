# Tasks

- [x] 1. filesRefAllowed namespace allowlist in handleFiles (the
       byte-identical storage-miss 404; never a distinct status)
- [x] 2. Regression test: the finding's 6 cases + unauthenticated 401
       (byte-content assertions on meta/ and tus-staging)
- [x] 3. Spec delta: the /files serving contract (specs/storage)
- [x] 4. Security review (sonnet-5-5): GREEN - regex bypasses none,
       400/404 split not an oracle, no broken consumers, server-side
       allowlist sufficient; nits applied (test scoping, wording,
       em-dash strip)
- [x] 5. Commit, push, re-audit via audit-runner
