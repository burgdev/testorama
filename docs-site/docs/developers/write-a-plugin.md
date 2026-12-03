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
--8<-- "examples/plugins/hello/plugin.yaml:manifest"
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

## The lifecycle and the version rule

```text
host → plugin: initialize (request)   params: {host, api, apiRange, capabilities}
plugin → host: result {plugin, api, capabilities}
host → plugin: initialized (notification)
host → plugin: format.describe, detector.describe, detector.rules   once per spawn, for the capabilities you declare
… normal traffic … (requests in both directions per capability)
host → plugin: shutdown (notification)   plugin must exit 0 promptly
```

Your manifest declares the host range you support (`api:`);
`initialize` carries the host's current version and range. **Answer
with the version you WILL speak**, inside both ranges; never blindly
echo the host's proposal (a 1.0.0-only plugin echoing `"1.1.0"` would
be trusted and then fail every 1.1.0 method). The hello plugin's
negotiation:

```go
--8<-- "examples/plugins/hello/main.go:version-rule"
```

The wire ignores unknown fields in both directions; the manifest
stays strict. Deprecations last two protocol minors, then the method
is removed: a plugin that would still need it is refused at spawn with
the removal named.

## A transform, end to end

The transform hook sees every batch before normalization: scrub
secrets, add labels, rewrite names. Return the **full batch** (same
length, same order); errors resolve per the manifest's fail policy:

```go
--8<-- "examples/plugins/hello/main.go:transform"
```

The advanced example, `examples/plugins/ai-verdict/`, is a transform
that promotes a CI-written `aiVerdict` parameter into the result's
`aiVerdict` field; a complete study of the least-invasive supplier
pattern: bounds checked, malformed markers skipped to stderr (never
fatal for the batch), fail-open declared in the manifest.

## Format providers

`provider:results.format` plugins teach Testorama a new input format.
The wire is plugin API 1.1.0 or later: a format plugin that negotiates
below 1.1.0 is refused at spawn (the 1.0.x registration call was
removed at 1.3.0, its one-cycle host adapter with it). The wire result
of `format.convert` is a small summary; the batch
uses the **filesystem**: write a flat allure-results layout into the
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

## Defect detector providers

`provider:triage.detector` plugins group failures by a rule the built-in
failure signature cannot express. A detector reads each failing
result's raw text and answers a **key** for it; results with the same
key form one group, the same way results with the same signature do,
and from there the keys feed the defect engine described in
[Defects](../guides/defects.md#the-detection-policy-plugin-types-and-their-states).
It is the out-of-process counterpart of a
[JS detector](../guides/js-detectors.md), for formulas that need a
language, a library or a service the sandbox cannot offer. The method
shapes are in the [generated reference](../reference/plugins.md).

Two facts shape the whole contract:

- **The host alone hashes.** You answer readable keys. The host hashes
  each key together with your detector's identity and its generation,
  and only that hash is stored. A key is never an identity you mint; it
  is text the host turns into one.
- **You see failures, never identities.** A detect request carries raw
  text fields only: no result, project, org, testcase or defect id, and
  no stored hash. Only projects that enabled your type send you their
  failures, grouped per org, so one call never mixes two orgs' results.

The wire is plugin API **1.2.0**. Your manifest's `api:` range must
include it, and your `initialize` must answer `1.2.0` when the host
proposes it (the version rule above). A plugin that negotiates below
1.2.0 is never asked to describe its detectors, and its types stay
unavailable in the policy editor until it speaks 1.2.0.

### Declare the detectors in the manifest

Detection is declared at load time and described at handshake. The
manifest is the operator-approved half: the ids, the type names and
their roles, known before your process ever speaks.

```yaml
api: ">=1.2.0 <2.0.0"
entrypoint: ./failing-file
capabilities: [provider:triage.detector]
detectors:
  - id: failing-file
    types:
      - name: plugin:failing-file
        role: primary
```

| Field | Rule |
| --- | --- |
| `detectors[].id` | lowercase letters, digits and hyphens, starting with a letter or a digit, at most 64 characters |
| `types[].name` | `plugin:<slug>`, the slug under the same rule. This is the type name a policy enables |
| `types[].role` | `primary` (the type attaches matches itself) or `suggest` (the type only proposes merges) |

The load refuses the capability declared without `detectors:` and
`detectors:` declared without the capability; the capability on an
`api:` range that does not include 1.2.0; a detector id or a type name
listed twice in one manifest; and a detector with no types. Give your
types names only you would use: when two loaded plugins declare the same
type, the plugin whose id sorts first owns it, and the other plugin's
declaration of that type is never served.

Why declare at load time: a stored policy that names
`plugin:failing-file` must still be recognized as yours while your
process is down. Its failures then wait for you for a while, and fall
back to the built-in window if you stay down, instead of being treated
as a type nobody serves.

### Describe them once per spawn

After `initialized`, the host calls `detector.describe` once per
process spawn, with `{}`. Answer your detectors as they are in this
build:

```json
{
  "detectors": [{
    "id": "failing-file",
    "name": "Failing file",
    "description": "One defect per failing file.",
    "generation": "3",
    "needs": ["status", "trace"],
    "types": [{
      "name": "plugin:failing-file",
      "role": "primary",
      "confidence": "high",
      "strictness": "window",
      "warning": ""
    }],
    "configSchema": null
  }]
}
```

| Field | Rule |
| --- | --- |
| `id`, `types[].name` | exactly the manifest's declaration: every declared detector and type listed once, nothing else |
| `types[].role` | repeats the manifest's role for that type |
| `name` | a single-line label, required, at most 80 bytes. The policy editor shows it beside the type name |
| `description`, `types[].warning` | single-line text, at most 400 bytes each. The warning shows wherever the type is enabled |
| `generation` | your formula's generation: 1 to 32 characters of letters, digits, `.`, `_` or `-` (see [the generation](#the-generation)) |
| `needs` | the request fields you read: any of `status`, `message`, `trace`, `stable_key` |
| `types[].confidence` | `high` or `medium`, shown on the Suggestions row |
| `types[].strictness` | `message`, `window`, `case+window` or `assertion`: a display hint, nothing more |
| `configSchema` | `null`, or a JSON Schema (draft 2020-12) for the detector's settings, at most 16 KiB |

`refines` is not accepted from a plugin: a refinement edge is a claim
about subset relations that only a corpus can prove, and the host has
no oracle for yours. Your `warning` is the place to say what your
formula may merge.

The three text fields are read by every tenant of the server in the
policy editor, as untrusted single-line text. The host therefore
refuses a control character (a newline or a tab included), a line or
paragraph separator, a zero-width character, or a bidirectional control
character in any of them, so a plugin can never break, reorder or hide
what it says. They render as text, never as markup.

The config schema is compiled by the host, hermetically:

- **Draft 2020-12 only.** Write
  `"$schema": "https://json-schema.org/draft/2020-12/schema"`, or
  leave `$schema` out. Any other dialect is refused and named.
- **No external references.** A `$ref` to a file or a URL is refused:
  the host opens no file and makes no request on your behalf.
  References inside the schema resolve, a recursive one included.
- **Bounded.** A schema whose validation work would explode (a chain
  of references that doubles at every level) is refused by name: it
  may expand to at most 10,000 subschema applications over its
  reference graph, a cycle counted once. `$dynamicRef` and
  `$recursiveRef` are refused outright, wherever they appear as
  keywords: a config schema has no use for dynamic recursion.
- **Config knobs are not identity.** The host accepts a property
  annotated `"x-identity": true` in your schema, but for a plugin
  detector it acts on nothing: it never bumps a generation because a
  project changed a config value. Facts are frozen per result, type,
  detector and generation, so a knob that changes what your keys mean
  splits groups silently: results keyed before the change keep their
  old key, results keyed after it get the new one, and no audit row and
  no event say so. Do not ship such a knob: a formula change belongs
  in a new generation, which is yours to bump.

A refused describe is a protocol error, and every refusal follows one
arc: the plugin restarts with the supervisor's backoff, and the host
disables it after the third consecutive refused spawn. Its types then
read **Disabled** in the editor until an operator enables the plugin
again. Fix the describe before you ship; the audit row
(`plugin.detector_describe_rejected`) names the field.

### Answer detect calls

The host sends `detector.detect` when a consumer batch holds failures
of projects that enabled your type. One call carries one detector,
one configuration and the results of one org:

```json
{
  "detector": "failing-file",
  "generation": "3",
  "config": {},
  "requests": [
    { "i": 0, "status": "failed", "trace": "at checkout (shop.spec.ts:42:9)\n…" }
  ]
}
```

- `requests[]` carries `i`, the batch-local index, plus only the
  fields in your `needs`. `message` and `trace` are truncated to 16 KiB
  each and `stableKey` to 512 bytes, cut on a UTF-8 character
  boundary. A call holds at most 500 requests and 8 MiB of JSON; the
  host splits a larger group into several calls.
- `config` is the settings the enabling project stored for your
  detector, validated against your `configSchema` before anything is
  sent; `{}` when you declare no schema. Treat every call as
  stateless: read the config in the call, never cache it across calls.
- `generation` is the generation you described. Echo it unchanged.

Answer with one entry per request you have something to say about:

```json
{
  "generation": "3",
  "results": [
    { "i": 0, "facts": [{ "type": "plugin:failing-file", "key": "failed\nshop.spec.ts\n" }] }
  ]
}
```

| Your answer | What the host does |
| --- | --- |
| no entry for a request, or `"facts": []` | a lawful decline: the request gets no key from you |
| a type you own and a valid `key` | hashes the key and stores the fact under that hash |
| a key that is empty, over 512 bytes or not valid UTF-8 | drops that fact; the rest of the result stands |
| a type you do not own: a built-in name, a `js:` name, another plugin's type | drops that fact |
| more than 4 facts on one result, or the same type twice | that result contributes nothing |
| every fact you answered was invalid | records an error: you are broken, not declining |
| a wrong shape; an `i` that is missing, out of range or answered twice; an echoed `generation` that differs; a response over 4 MiB | rejects the whole batch; nothing stores |

Answer within the call budget (5 seconds by default). Unlike
`format.convert`, a `progress` notification never extends a detect
call: a slow detector times out on schedule.

### The Key law

The key is the whole product of your detector. Two failures with the
same key bytes join one group and one defect; two with different keys
never do. Nothing else about your answer survives, because the host
hashes the key with your detector's identity and its generation and
stores only the hash.

- **Same request, same key, every time.** A key may depend on nothing
  but its request: not on the clock, randomness, a counter, a cache,
  the batch, the position in the batch, or the network. The host does
  not trust this; it samples for it. For each org and detector, on the
  first batch after every spawn and then on every 16th batch, it
  re-sends a sample of up to 8 requests, shuffled and re-indexed, as a
  second call, and a difference on a sampled call rejects that group's
  batch. A key that flaps only between samples is not caught, and a
  flapping key is worse than no key: facts are frozen at first write,
  so it mints a wrong defect per result.
- **Normalize what varies.** Request ids, durations, line numbers and
  paths split one problem into many defects. Strip or tokenise them
  before you build the key, the way the built-in signature does.
- **Say what you might merge.** The host cannot tell an over-merging
  formula from a good one. Your `warning` is the honest place to tell
  the reader which unrelated failures your key may join.
- **A decline is fine.** An empty answer for a request you do not
  understand is lawful. A guessed key is not.

### What the host refuses, and why

The host treats a detector as untrusted, because a bad one does not
fail alone: its keys decide which failures share a defect, and a
hung or flooding process can stall triage for every tenant. Each
refusal below is the smallest one that keeps the rest healthy.

| What you do | What the host does | Why |
| --- | --- | --- |
| describe a detector or a type the manifest does not declare, or leave one out | refuses the describe: a protocol error, the plugin restarts | the manifest is what the operator approved at load; the describe may not widen it |
| answer a describe with text over its cap or with a control or bidirectional control character | refuses the describe | the text is shown to every tenant; none of them may be misled by hidden or reordered text |
| describe a config schema that references a file or a URL, declares another dialect, uses `$dynamicRef`, or would expand past the bound | refuses the describe; nothing is read, nothing is fetched | the host validates configs against it at every policy save and before every batch is sent |
| never answer a detect call | ends the call at its budget and counts a hang; three hung calls in a row disable the plugin for every org | a hung call must not wedge the consumer |
| send `progress` during a detect call | ignores it for the deadline | only `format.convert` earns a longer budget by reporting progress |
| crash mid-call | restarts you with backoff (250 ms, doubling to 2 s); three crashes or refused describes in a row disable the plugin | no restart storm |
| answer with a wrong shape, a bad `i` or a different `generation` | rejects the batch, stores nothing | a producer confused about its inputs gives partial facts, which are worse than none |
| answer a key that is not valid, or a type that is not yours | drops that fact | a plugin can never write another producer's identity |
| answer only invalid facts for a batch | records an error, not a decline | the producer is broken |
| flood `log` notifications | keeps a burst of 40 lines, then 20 per second; the rest are dropped and counted | the call's deadline, its answer and the host's memory stay bounded by the bucket, never by your chattiness |
| get disabled by an operator while a call is in flight | abandons the call; nothing counts against you; those failures wait for your next start | a deliberate stop is not a crash |

The breaker behind those two rows keeps two separate streaks: crashes
and refused describes on one, hung calls on the other. Either streak
reaching three disables the plugin; a crash, then a hang, then a crash
trips nothing.

Two limits are not refusals but scheduling: one detect call is in
flight per plugin process at a time (further groups wait for the next
batch rather than pile onto a slow process), and a plugin's calls are
bounded to three call budgets per consumer batch. Nothing is counted
against a group that was never sent.

### The generation

`generation` names your formula. Bump it when your keys change
meaning: a new algorithm, a different normalization, any change that
would key one failure differently than before. Never otherwise: not
for a bug fix that leaves every key unchanged, not for a config knob,
not because you released a new version.

On a changed generation the host writes an audit row
(`detector.plugin.generation_changed`), tells each org's admins whose
projects enable a type you own (`detector.generation.activated`), and
keys those projects' recent failures again in the background, the same
re-keying the JS detectors use. The count covers only the types you own
when the server books the change, whether a policy row or the
deployment's `triage.yaml` enables them. A conflict loser owns none:
its bump books the row and tells nobody, because none of its types
keys any project. Facts already stored stay as they
are: the same key under a new generation hashes differently, so it
starts a new group instead of joining the old one. A restart that
describes the same generation changes nothing. The comparison is
against the last generation the server stored, so an upgrade followed
by a server restart is caught too, and fires once.

The discipline is yours, not the host's. The host never compares keys
across generations and cannot know that a key changed meaning: a key
that changes under an unbumped generation silently splits groups (old
results keep their stored key, new results get the new one), with no
audit row and no event. Bump the generation; nothing else makes the
regrouping visible.

### Who registers, who enables

Registering a detector plugin is an operator's act: the plugin
directory, the optional digest pin in `plugins.yaml`, and the admin
`plugins:write` surface (see [Plugins
(operating)](../self-hosting/plugins.md)). No project, space or org
role can register, edit or replace a plugin detector. That is what
makes the plugin tier the full-power one: your process runs with the
operator's trust, and with whatever API token scopes the operator
granted it separately from detection.

Enabling is a policy act. Whoever may edit a plane's detection policy
names your type there, and from then on only the failures of the
enabling projects reach you, never across orgs in one call. The JS
runtime's switch (`triage.js_detectors`) does not govern plugin types:
they run whenever the plugin host runs them.

## Rule proposals

`provider:triage.rules` plugins propose **tier-0 rules** — the custom
patterns of [Defects](../guides/defects.md#the-detection-policy-plugin-types-and-their-states)
— without ever activating them. The wire is plugin API **1.3.0**: your
manifest's `api:` range must include it, and your `initialize` must
answer `1.3.0` when the host proposes it (the version rule above). A
plugin that negotiates below 1.3.0 is never asked, and proposes nothing
until it speaks 1.3.0. The method shapes are in the [generated
reference](../reference/plugins.md).

Three facts shape the contract:

- **You propose, a human activates.** Every proposal lands in every
  project as a waiting rule that matches nothing and suggests nothing.
  A developer accepts it — it becomes their rule, with whatever target,
  mode and routing flag they choose — or a project admin opts your plugin
  into auto-merge for that project. A merged rule is fenced: standalone,
  behind the confirm gate (its matches arrive as suggestions, never as
  attaches), and ordered below every human-authored rule whatever any
  priority says.
- **A proposal is standalone by construction.** There is no target, no
  mode, no routing flag and no priority on the wire: an entry that
  carries one is refused by its mere presence. Those are the human's
  decisions at accept, never yours.
- **You see nothing.** The request carries no project, org, case, result
  or defect id, and neither does your answer: a rules plugin supplies a
  static set.

Declare the capability alone — there is no `rules:` manifest key,
because your rules are your runtime content and may change between
plugin versions without a manifest edit:

```yaml
api: ">=1.3.0 <2.0.0"
entrypoint: ./checkout-rules
capabilities: [provider:triage.rules]
```

The load refuses the capability on an `api:` range that does not include
1.3.0.

### Answer the rules call

After `initialized` (and after `detector.describe` when you declare both
capabilities), the host calls `detector.rules` once per process spawn,
with `{}`. Answer the rules this build proposes:

```json
{
  "rules": [
    {
      "key": "checkout-timeout",
      "name": "Checkout timeout",
      "description": "A checkout step that timed out.",
      "messageRe": "timed out after",
      "traceRe": "at checkout"
    }
  ]
}
```

| Field | Rule |
| --- | --- |
| `key` | your stable name for the rule: lowercase letters, digits and hyphens, starting with a letter or a digit, at most 64 characters; unique in the answer. A changed regex is a NEW proposal under the same key |
| `name` | a single-line label, required, at most 80 bytes. The rules list shows it |
| `description` | single-line text, at most 400 bytes, optional |
| `messageRe`, `traceRe` | Go regular expressions (RE2, no backtracking) over the failure's message and trace; each at most 2 KiB; at least one of the two non-empty |

The two text fields follow the detector text law: a control character, a
line or paragraph separator, a zero-width character or a bidirectional
control character is refused, because the text is read by every tenant
of the server as untrusted single-line text.

An empty list is a valid answer: `{"rules": []}` is a plugin that
proposes nothing this spawn. At most 100 entries and 4 MiB per answer.

### What the host refuses, and why

The host treats a rules answer as untrusted, like a detector's: a
proposed rule that reached a live row without a human is the risk the
customs model did not cover. Each refusal below is the smallest one
that keeps the rest healthy, and **none of them restarts you or counts
on the breaker**: a refused answer costs you your rules for that spawn
and nothing else, and your other capabilities keep running.

| What you answer | What the host does | Why |
| --- | --- | --- |
| an entry with `targetDefectId`, `target`, `defectId`, `mode`, `autoMerge` or `priority` | refuses the whole answer; the audit row names the field, never its value | a proposal is standalone by construction; a target, a mode, the routing flag and a priority are the human's at accept, never the plugin's |
| a result over 4 MiB, not an object, without `rules`, with `rules` null or not a list, with more than 100 entries, with a malformed or repeated `key`, or with an entry that has no `name` | refuses the whole answer | structural garbage: the producer is confused about the contract, and a partial set would be worse than none |
| an answer whose every entry was dropped (below) | refuses the whole answer | a producer whose whole answer is garbage is broken, not declining |
| a regex that does not compile or is over 2 KiB, an empty pair, a `name` or `description` that is unclean or over its cap | drops that entry; the rest of the answer stands; one rate-limited log line per plugin per second counts the drop | content garbage is local: one bad rule must not cost the other ninety-nine |
| a field the host does not know | ignores it | the wire ignores unknown fields in both directions |
| never answer the call | ends the call at its budget (5 seconds by default), writes `plugin.rules_rejected`, and moves on: you run on without rules | one advisory call must not hold the spawn, and a hung rules call is not a hung detector |

A refused answer writes one `plugin.rules_rejected` audit row per spawn,
naming the field. Fix the answer before you ship: a plugin that is
refused at every spawn proposes nothing, and nothing in your process
says so.

### What happens to a proposal

Every proposal lands in every project as a waiting rule that carries
your plugin id as its provenance; a project's humans decide from
there. The booking is idempotent: the same answer at a later spawn
writes nothing new, and a key missing from a later answer changes
nothing (the wire carries no withdrawal; a human revokes what should
go away). Turning the project's switch off revokes every rule of yours
it merged, in one transaction. And a plugin that is not running —
disabled, stopped, or crashed past the breaker — contributes no merged
rule for as long as it is down: its rows stay, and come back with it.

## Checklist

- [ ] `plugin.yaml` with id / api range / entrypoint / capabilities
- [ ] `initialize` implements the version rule (echo only what you implement)
- [ ] every capability's methods implemented (shapes: the generated reference)
- [ ] long converts send `progress` and honor `cancel`
- [ ] scratch output: flat, regular files, valid result JSON, checksums, deterministic uuids
- [ ] `detectors:` lists every detector and type, and `initialize` answers 1.2.0 so the host asks for them
- [ ] `detector.describe` repeats the manifest exactly, with short single-line text
- [ ] `configSchema` is draft 2020-12, self-contained and bounded, or `null`
- [ ] keys depend on the request alone: no clock, randomness, counter or batch position
- [ ] `detector.detect` answers within the call budget; `progress` does not extend it
- [ ] `detector.rules` answers a standalone pair per rule: a stable `key`, a clean `name`, compiling regexes — never a target, a mode, a flag or a priority
- [ ] `generation` bumps only when the keys change meaning
- [ ] `shutdown` exits 0 promptly
- [ ] run `plugins/conformance` against your plugin dir (the gate the
      first-party plugins hold)
