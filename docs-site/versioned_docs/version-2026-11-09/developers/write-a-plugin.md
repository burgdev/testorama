# Write a plugin

A plugin is a process Testorama spawns and talks to over JSON-RPC 2.0
on the process's stdin/stdout: one JSON message per line, the same
framing family as MCP stdio. Nothing else: no linking, no shared
memory, no HTTP. Any language that can read lines and print JSON
works; the reference example is ~170 lines of stdlib Go, and a
complete Python format provider exists in `plugins/examples/txt-report`.

Plugins never touch Testorama internals: everything they need is on
the public wire. The complete method reference is
[generated from the protocol source](../reference/plugins.md);
operating plugins (config, tokens, the admin API) is the
[operator page](../self-hosting/plugins.md).

## The manifest

A plugin is a directory under the configured plugin root containing
exactly one `plugin.yaml` and the entrypoint it points at. The hello
reference plugin's:

```yaml
<!-- FROZEN-SNAPSHOT: inlined from examples/plugins/hello/plugin.yaml" section manifest as of 2026-11-09; live includes are forbidden in versioned pages -->
```text
api: ">=1.0.0 <2.0.0"
entrypoint: ./hello
capabilities: [hook:results.transform, provider:results.format, provider:defects.template, hook:requests.gate]
formats: [hello.fmt]
transforms:
  - hook: transform_results
    fail: fail-open
# --8<-- 
```
```

Validated strictly at load (unknown keys are loud). The manifest `id`
is reverse-DNS (`testorama.hello`); capabilities are dotted after the
colon.

## The capability grammar

Every capability is `role:resource[.qualifier]`:

| Role | Semantics |
| --- | --- |
| `provider:*` | host-initiated request/response supplying a capability (e.g. `provider:results.format`) |
| `hook:*` | in-line pipeline participation; can alter or veto; carries a fail policy (`hook:results.transform`) |
| `observer:*` | fire-and-forget with an ack (`observer:events`) |

Resources come from one registry, rendered into the generated
reference. Use the canonical names (`hook:results.transform`,
`provider:results.format`, …): they are the only accepted spellings
(we are in alpha; no compatibility aliases).

## The lifecycle and the version law

```text
host → plugin: initialize (request)   params: {host, api, apiRange, capabilities}
plugin → host: result {plugin, api, capabilities}
host → plugin: initialized (notification)
… normal traffic … (requests in both directions per capability)
host → plugin: shutdown (notification)   plugin must exit 0 promptly
```

Your manifest declares the host range you support (`api:`);
`initialize` carries the host's current version and range. **Answer
with the version you WILL speak**, inside both ranges; never blindly
echo the host's proposal (a 1.0.0-only plugin echoing `"1.1.0"` would
be trusted and then fail every 1.1.0 method). The hello plugin's
negotiation:

<!-- FROZEN-SNAPSHOT: inlined from examples/plugins/hello/main.go section version-law as of 2026-11-09 -->
```go
		api := "1.0.0"
		if hostAPI != "" && hostAPI >= "1.1.0" {
			api = apiMax
		}
		return map[string]any{
			"plugin":       map[string]any{"id": id, "name": name, "version": version},
			"api":          api,
			"capabilities": caps,
		}, nil
		// --8<-- 
```

The wire ignores unknown fields in both directions; the manifest
stays strict. Deprecations last two protocol minors.

## A transform, end to end

The transform hook sees every batch before normalization: scrub
secrets, add labels, rewrite names. Return the **full batch** (same
length, same order); errors resolve per the manifest's fail policy:

```go
<!-- FROZEN-SNAPSHOT: inlined from examples/plugins/hello/main.go" section transform as of 2026-11-09; live includes are forbidden in versioned pages -->
```text
		var p struct {
			Results []map[string]any `json:"results"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("transform.apply: bad params: %w", err)
		}
		for _, r := range p.Results {
			labels, _ := r["labels"].([]any)
			r["labels"] = append(labels, map[string]any{
				"name": "plugin", "value": id,
			})
		}
		// Return the FULL batch (same length) — the host enforces this.
		return map[string]any{"results": p.Results}, nil
		// --8<-- 
```
```

The advanced example, `examples/plugins/ai-verdict/`, is a transform
that promotes a CI-written `aiVerdict` parameter into the result's
`aiVerdict` field; a complete study of the least-invasive supplier
pattern: bounds checked, malformed markers skipped to stderr (never
fatal for the batch), fail-open declared in the manifest.

## Format providers

`provider:results.format` plugins teach Testorama a new input format.
The wire result of `format.convert` is a small summary; the batch
rides the **filesystem**: write a flat allure-results layout into the
scratch directory you are handed: `*-result.json` files, attachment
files referenced by `attachments[].source`, optionally
`executor.json` / `environment.properties`. The host validates
adversarially (no symlinks, no subdirectories, size and count caps,
schema checks, checksums must match). Make result uuids
**deterministic** (a hash of the source path) so re-imports dedupe.

- **Detection is structural, not by name.** `format.detect` returns a
  verdict + confidence; the highest confidence wins, and a tie is an
  error, never silent first-wins.
- **Progress and cancel**: long converts should emit periodic
  `progress` notifications (they reset the budget) and honor `cancel`
  by stopping work and dropping the pending response.

First-party plugins worth reading as studies: `plugins/junit`
(stdlib-only format provider), `plugins/cucumberjson` (mapping a
foreign format), `plugins/xcresult` (unpacking a binary bundle), and
`plugins/examples/txt-report` (the language-independence proof in
pure Python stdlib).

## Checklist

- [ ] `plugin.yaml` with id / api range / entrypoint / capabilities
- [ ] `initialize` implements the version law (echo only what you implement)
- [ ] every capability's methods implemented (shapes: the generated reference)
- [ ] long converts send `progress` and honor `cancel`
- [ ] scratch output: flat, regular files, valid result JSON, checksums, deterministic uuids
- [ ] `shutdown` exits 0 promptly
- [ ] run `plugins/conformance` against your plugin dir (the gate the
      first-party plugins hold)
