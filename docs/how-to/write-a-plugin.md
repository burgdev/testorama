# Write a plugin

How to author a Testorama plugin: the manifest, the lifecycle, the
versioning law, and the wire — with a Go example (the first-party
`junit` plugin) and a NON-Go example (the `txt-report` Python plugin)
proving the wire is language-independent. The complete method reference
is [generated from the protocol source](/reference/plugin-protocol);
for operating plugins (config, tokens, the admin API) see [Manage
plugins](/how-to/plugins).

## What a plugin is

A plugin is a process Testorama spawns and talks to over JSON-RPC 2.0
on the process's stdin/stdout (one JSON message per line — the same
framing family as MCP stdio). Nothing else: no linking, no shared
memory, no HTTP. Your plugin may be written in ANY language that can
read lines and print JSON — the Python example below is a complete
format provider in ~150 lines of stdlib.

Plugins never touch Testorama internals: everything they need is on
the public wire. If a plugin needs something the wire doesn't offer,
that's a protocol gap — report it; internal signals are not a fallback.

## The manifest

A plugin is a directory under the configured plugin root containing
exactly one `plugin.yaml` and the entrypoint it points at:

```yaml
id: testorama.junit          # dotted reverse-DNS; the directory's identity
name: Testorama JUnit XML format
version: 1.0.0               # YOUR semver
api: ">=1.0.0 <2.0.0"        # the plugin-API versions this plugin speaks
entrypoint: ./junit          # clean ./-relative path inside the dir
capabilities: [provider:results.format]
formats: [junit]             # load-time format ids (provider:results.format)
```

The manifest is validated STRICTLY at load (unknown keys are loud,
spec 09 discipline). New manifest keys ship behind a minimum plugin-API
version, so an older host rejects a newer manifest cleanly instead of
half-loading it.

## The capability grammar

Every capability is `role:resource[.qualifier]`:

| Role | Semantics | Capabilities |
| --- | --- | --- |
| `provider:*` | host-initiated request/response that supplies a capability | `provider:results.format`, `provider:defects.template`, `provider:analytics.collector` |
| `hook:*` | in-line pipeline participation; can alter or veto; carries a fail policy | `hook:results.transform`, `hook:requests.gate` |
| `observer:*` | fire-and-forget with an ack | `observer:events` |

Resources come from ONE registry (rendered into the [generated
reference](/reference/plugin-protocol)). The 1.0.0 bare names
(`transform`, `import-format`, …) still work as aliases and are removed
at plugin API 1.3.0 — write canonical names in new manifests.

Note the two dotted namespaces and never confuse them: the manifest
`id` is reverse-DNS (`testorama.junit`); capabilities are dotted after
the colon (`provider:results.format`).

## Lifecycle on the wire

```
host → plugin: initialize (request)   params: {host, api, apiRange, capabilities}
plugin → host: result {plugin, api, capabilities}
host → plugin: initialized (notification)
… normal traffic … (requests in both directions per capability)
host → plugin: shutdown (notification)   plugin must exit 0 promptly
```

## The versioning law

The plugin API is versioned like Testorama's public API, adapted to
the wire:

1. Your manifest declares the RANGE of host versions it supports
   (`api:`).
2. `initialize` carries the host's CURRENT version (`api`) and — since
   1.1.0 — its full range (`apiRange`).
3. **You answer with the version you WILL speak**, inside both ranges.
   The host then speaks exactly that version with you. Concretely:
   answer `min(your max, the host's proposal)`. A 1.0.0-era host (no
   `apiRange`, `api: "1.0.0"`) must get `"1.0.0"` back — that is the
   1.0.0 law, exact echo. Edge case: never BLINDLY echo the host's
   `api` — a 1.0.0-only plugin echoing a newer host's `"1.1.0"` back
   would be believed (the answer sits inside both ranges) and then
   fail every 1.1.0 method it was just trusted to speak. Echo only
   what you implement.
4. The wire ignores unknown fields in both directions (a newer peer's
   extra fields never break you); the manifest stays strict.
5. Deprecations last two protocol minors. Removal versions are
   announced in the [generated reference](/reference/plugin-protocol).

## Timeouts, progress, cancel

Every method has a budget (see the generated reference's table). For
`format.convert` the budget is deliberately large, and **progress
notifications reset it**: while your convert emits
`{"method":"progress","params":{"id":<request id>,…}}` periodically,
a slow healthy convert can never trip the host's hang breaker. When
the host gives up (caller cancelled, or your convert went silent past
its window), it sends `{"method":"cancel","params":{"id":…}}` — stop
work and drop the pending response.

## Example: a format provider in Go

The first-party `plugins/junit` plugin is the reference: a stdlib-only
`main` that answers `initialize` (version law), `format.describe`
(one descriptor with a detection `priority`), `format.detect` (bounded
root-element probe), and `format.convert` (parses JUnit XML, writes the
native allure-results layout into the host-created scratch directory,
answers the small summary with per-file checksums, emits progress).
It shares `plugins/wire` — a ~150-line stdlib JSON-RPC loop that
first-party Go plugins reuse; copy it or write your own.

### The scratch contract (format.convert)

The wire result is a SMALL summary (`results`, `files`, `warnings`,
`checksums`). The batch rides the FILESYSTEM: write a FLAT
allure-results layout into the scratch directory you are handed —
`<uuid>-result.json` files (the allure2 result schema; `name` and
`status` are required), attachment files referenced by the results'
`attachments[].source`, and optionally `executor.json`,
`environment.properties`, `categories.json`.

The host validates everything adversarially: symlinks and
non-regular files are rejected, subdirectories are rejected, size and
file-count caps are enforced, every `*-result.json` is schema-checked,
and reported checksums must match the bytes on disk. Make result
uuids DETERMINISTIC (e.g. a hash of the source path) so re-imports
dedupe through Testorama's idempotent upserts.

## Example: the same plugin in Python

`plugins/examples/txt-report/txt-report.py` is a complete
`provider:results.format` plugin in pure Python stdlib — the
language-independence proof, and the compat-gate participant (its tests
drive it with both a 1.0.0-shaped and a current initialize frame):

- the negotiate helper implements the version law in three lines;
- `format.detect` returns a verdict + confidence (reader-tolerant:
  unreadable paths are a `detected: false`, never an exception);
- `format.convert` writes results + checksums and emits progress.

Run its tests with `just testf . plugins/examples/txt-report`.

## Detection semantics (format providers)

Detection order: Testorama's core formats classify first, then plugin
formats by declared `priority` (higher first; ties by plugin id). When
several plugins claim a source, the HIGHEST confidence wins — and a
confidence TIE is an error, never silent first-wins. If your plugin is
down, sources your format would match fail with a distinct "format
plugin unavailable" (503) — never a fallthrough to another format, so
an operator always sees the truth.

## Checklist

- [ ] `plugin.yaml` with id/api/entrypoint/capabilities (+ `formats:`
      for format providers, min API 1.1.0)
- [ ] `initialize` implements the version law (answer within both
      ranges; exact echo for 1.0.0 hosts)
- [ ] every capability's methods implemented (see the generated
      reference for shapes)
- [ ] long converts send `progress` and honor `cancel`
- [ ] scratch output: flat, regular files, valid result JSON,
      checksums, deterministic uuids
- [ ] `shutdown` exits 0 promptly
- [ ] run [plugins/conformance](https://github.com/burgdev/testorama/tree/main/plugins/conformance)
      against your plugin dir (the same gate the first-party plugins
      hold)
