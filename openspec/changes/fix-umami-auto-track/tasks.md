# fix-umami-auto-track tasks

One lane, spec and code (A20). Never commit. The evidence logs are under
`~/.tmp-ci/umami-logs/`.

## The files (eleven)

`internal/plugins/analytics/umami.go`, `internal/plugins/analytics/doc.go`,
`internal/plugins/analytics/provider_test.go`,
`internal/server/it_analytics_test.go`, `web/src/lib/analytics.ts`,
`web/tests/analytics.spec.ts`, `web/tests/spaceRouting.spec.ts`,
`docs-site/docs/self-hosting/monitoring.md`, and this folder's `proposal.md`,
`tasks.md`, `specs/analytics/spec.md`.

One over the small class's ten: the eleventh is `spaceRouting.spec.ts`, whose
page-view cell stubs Umami. The change stays in the class by ruling, its spec
and code having had their full review.

## 1. Cells, red at the base

- [x] 1.1 Go: the tag's bytes (`provider_test.go`) and the injected shell
      (`it_analytics_test.go`).
- [x] 1.2 Web: the allowed keys on every send, the held sends, the dropped one.

## 2. The cure

- [x] 2.1 `Umami.Describe` writes `data-auto-track="false"`.
- [x] 2.2 The shim: the function form, the allowlist, the lookup at each send.
- [x] 2.3 The docs sentence.

## 3. Proof

- [x] 3.1 The mutants red.
- [x] 3.2 The browser probe after the cure.
- [x] 3.3 Gates: the Go package, the web specs and law specs, the type check,
      ESLint, `openspec validate --strict`, the vocabulary, the typos,
      `dev lint`.

## Evidence

- Red at the base: `web-red.log` (13 red), `go-red.log` (both cells red).
- Green: `web-green.log` (the shim's cells and the law specs), `go-green.log`.
- Mutants: `mutants.py`, `mutants-web.log` (twelve, all red), `mutants-go.log`
  (two, all red).
- Probe: `probe-base.log` (resolved paths, no route name), `probe-after.log`
  (route names only, trackers v2.1.0 and v2.9.0).
- Gates: `types.log`, `eslint.log`, `typefloor.log`, `token-lint.log`,
  `openspec.log`, `vocab.log`, `typos.log`, `lint.log`.
- No pixel moves (a script tag and a shim): the code review alone (A18).
