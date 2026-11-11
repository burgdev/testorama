# Tasks

## Ask 1: drop bare 1.0.0 capability aliases

- [x] 1. resources.go: remove bare-name constants, bareAliases map,
       aliasesStillValid; CanonicalCapability/ValidateCapabilityString
       canonical-only (no api parameter)
- [x] 2. manifest.go: Validate()/HasCapability() canonical-only
- [x] 3. process.go: handshake normalization = dedupe; host.go: canonical
       names in the hook collectors
- [x] 4. protodoc.go + gendocs/main.go: drop BareAliases document fields,
       "Bare alias since" sentences, the generated alias section; keep the
       importFormats.list method deprecation via a dedicated constant
- [x] 5. Regenerate docs/reference/plugins.md +
       schemas/plugin-protocol.v1.json (go generate ./internal/plugin);
       docs_drift_test.go alias anchor updated
- [x] 6. Tests: remove alias-accepting cases; pin every bare name refused
       (manifest load + capability validation); testplugin canonical-only
       (TESTPLUGIN_GRAMMAR dies); fixtures de-aliased
- [x] 7. examples/plugins/** + docs checked for stale bare-name mentions
       (hello + ai-verdict manifests/caps/READMEs, plugins/examples/
       txt-report compat frame, docs/developers/write-a-plugin.md prose;
       zone exceptions: internal/ingest/plugin_activation_test.go fixture)

## Ask 2: Scalar explorer as a docs page

- [x] 8. explorer.md: embed scalar-standalone.js directly (raw-HTML block,
       page-relative asset paths, identical offline config: telemetry off,
       default fonts off, proxyUrl empty, agent disabled)
- [x] 9. Remove docs/assets/explorer/index.html (sole reference was the
       iframe); keep bundle + SHA256SUMS + the _docs-api spec copy
- [x] 10. Gates: strict docs build green; built _site page carries the
        scalar script + the no-telemetry config; go build + plugin tests
        green (browser-verified: spec 200 from site assets, zero Scalar
        telemetry/proxy/CDN requests, mobile 390px no overflow)
