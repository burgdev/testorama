# Tasks

## 1. Commands become importable

- [x] Move the CI-family implementations (run/watch/upload + tus,
      discovery, client shims) from `cmd/testorama` package main into
      `internal/commands` — pure move, bodies byte-identical (renames:
      `Run`/`Watch`/`Upload` + exported shared helpers)
- [x] Move the fat-only commands (serve, mcp, admin family, config,
      init, set, test/defect/triage reads, the `testo` legacy dispatch,
      the URL-source fetch lane) into `internal/commands/full`
- [x] `cmd/testorama` becomes the wiring shell registering EVERYTHING;
      `testorama --help` surface identical (pinned by the existing
      cmd e2e suite, green)
- [x] Unit tests move with their implementations; the e2e suites stay
      in `cmd/testorama` (they drive the real binary)

## 2. Plain/styled split (internal/cli)

- [x] Plain core (fmt-based, zero deps) in `ui.go` + `spinner.go`
- [x] Styled overlay (lipgloss + bubbles) in `styled.go` behind
      `//go:build !nostyle`; `styled_none.go` wires the plain backend
      under `nostyle`
- [x] Command code untouched: same `cli.UI` method set in both builds;
      plain output byte-identical to the default build's non-TTY path

## 3. The light config file layer

- [x] `internal/config/cfgfile` — discovery + decode + strict
      validation + `[cli]` settings, dependency-light (config file
      parity for the client commands without the obs/auth/db closure)
- [x] `internal/config` keeps its exported surface via thin wrappers;
      the JSON Schema generator embeds `cfgfile/file.go` (one generated
      description refresh: the renamed TLS type reference)
- [x] Pure validators (`ParseProxyCIDRs`, `NormalizeOTelEndpoint`,
      role/auth enums, `ValidateTLSCertPair`) live in cfgfile;
      `internal/auth` + `internal/obs` delegate (no duplication)

## 4. Thin main (`cmd/testo-client`)

- [x] Registers ONLY run · watch · upload · version · help (+ the
      `testo run` hidden alias); everything else: usage error, exit 2
- [x] Identical `--config` handling, logging setup and error-exit law
      as the fat main
- [x] URL sources: flags parse identically, the feature refuses with a
      pointer at the fat binary (importfmt is the one fat-only lane)
- [x] Thin specs: flag-surface equivalence vs the fat binary for the
      three commands, refusal matrix, dep-closure gate (zero charm/
      server/db), end-to-end upload through the public API

## 5. Size + release wiring

- [x] `just build thin` — release flags + nostyle tag, prints measured
      size/dep count, FAILS the build at ≥10MB or on heavy-dep hits
- [x] Measured: testo-client 7.78 MB / 233 packages (fat 46.2 MB) —
      under the 10MB gate; the ~5MB target missed by the real command
      bodies (net/http+TLS, zip streaming, tus resume), reported
- [x] goreleaser: `testo-client` build (same OS/arch matrix, nostyle
      tag) + its own archive; `BUILD:cli` staging and the prerelease
      run attach both binaries per target
- [x] cliff configs: no per-binary surface exists to distinguish —
      domain:cli covers both binaries (decision recorded)

## 6. Docs

- [x] `docs/how-to/cli.md` — "The thin client (`testo-client`) for CI"
      section (what ships, what refuses, the build gate)
