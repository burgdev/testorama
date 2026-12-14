# Proposal: add-alpha-simplifications

## Owner asks (verbatim, 2026-11-11)

Ask 1:

> You can drop Bare 1.0.0 names (aliases) ... We are in alpha and dont need backwards compatibility

Ask 2:

> Can we include scalar api view directly into the docs?

## Why

The plugin capability grammar (`role:resource[.qualifier]`) shipped with a
one-cycle compat layer: the pre-grammar bare 1.0.0 names (transform,
import-format, issue-template, request-event, events, analytics-provider)
alias their canonical forms on the manifest and the wire, removed at plugin
API 1.3.0 per the deprecation law. The product is in alpha: no shipped
plugins exist that need the aliases, so the compat layer is pure dead
weight (registry map, version-gated acceptance, drift docs, alias-accepting
tests, and a testplugin with a dual vocabulary).

Separately, the API explorer page (`docs/reference/api/explorer.md`)
IFRAMEs a separate host page (`docs/assets/explorer/index.html`) that loads
the vendored Scalar standalone bundle. The owner wants the Scalar view IN
the docs page itself: one less hop, no host page to keep in sync, and the
same security-reviewed offline configuration (telemetry off, default fonts
off, no proxy.scalar.com, AI agent off) carried by the page that renders.

## What changes

1. **Drop the bare 1.0.0 capability aliases** (alpha: no compat shims)
   - `internal/plugin/resources.go`: delete the bare-name constants, the
     `bareAliases` map and `aliasesStillValid`; `CanonicalCapability` /
     `ValidateCapabilityString` lose the api-version parameter (a name is
     either a registry grammar form or refused).
   - `internal/plugin/manifest.go`: `Validate()` and `HasCapability()`
     speak canonical names only.
   - `internal/plugin/process.go`: handshake normalization becomes
     dedupe-only (no alias resolution on the wire).
   - `internal/plugin/host.go`: hook collectors query canonical names.
   - `internal/plugin/protodoc.go` + `internal/plugin/gendocs`: drop the
     `BareAliases`/`BareAliasRemovedIn` document fields, the capability
     descriptions' "Bare alias since ..." sentences and the generated
     "Bare 1.0.0 names (aliases)" section; the importFormats.list
     deprecation (a METHOD deprecation, not a capability alias) keeps its
     removal version through a dedicated constant.
   - Regenerate `docs/reference/plugins.md` +
     `schemas/plugin-protocol.v1.json`.
   - Tests: alias-accepting cases removed; a canonical-only test pins that
     every bare name is refused at load and on the wire.
   - `internal/plugin/testplugin`: reports canonical names only (the
     TESTPLUGIN_GRAMMAR dual-vocabulary knob dies).
   - `examples/plugins/**` + docs checked for stale bare-name mentions.

2. **Embed the Scalar explorer as a docs page**
   - `docs/reference/api/explorer.md` loads the vendored
     `scalar-standalone.js` itself (raw-HTML block, page-relative asset
     paths) with the SAME offline configuration the host page carried:
     telemetry off, default fonts off, empty proxyUrl (no
     proxy.scalar.com), AI agent disabled. This is the security-reviewed
     config; it must survive the move byte-for-byte in intent.
   - The spec comes from the existing build-time copy
     (`api/openapi-v1.json` → `docs/assets/explorer/openapi-v1.json`,
     refreshed by `_docs-api`); the page points at it relative to the
     rendered page.
   - The iframe host page `docs/assets/explorer/index.html` is removed
     (nothing else references it); the vendored bundle, the SHA256SUMS and
     the justfile copy step stay.
   - Strict build stays green; mobile-friendly by construction (the
     standalone bundle is the mobile path, no iframe viewport hacks).

## Impact

- Affected specs: plugin-platform (capability acceptance strictness),
  redo-docs task 6 (the explorer surface).
- No wire consumers exist outside the tree (alpha); `importFormats.list`
  1.0.x method compat is untouched (it is a method adapter, not a
  capability alias).
