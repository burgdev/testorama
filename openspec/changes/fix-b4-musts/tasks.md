# Tasks: fix-b4-musts

- [ ] 1. B4-01: the login limiter counts every attempt (correct or
      not); the known-good (account, IP) exemption; the adversarial
      test (unbounded guessing + the honest-user path) red-then-green
- [ ] 2. B4-02: the tracker default flips to netguard-guarded; the
      operator allowlist config; redirects same-host only; the SSRF
      adversarial test red-then-green
- [ ] 3. B4-03: the serve-time blob reference check (cross-tenant
      404; revocation stops serving); URLs unchanged; the test
      red-then-green
- [ ] 4. B4-04: the none-mode Host/Origin gate (the failing test
      FIRST); local tooling unaffected (curl, the demo, the CLI)
- [ ] 5. Gates: just test + the touched packages; the four tests
      documented for fable's round 2
