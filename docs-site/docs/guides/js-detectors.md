# JS detectors

What this is for: grouping failures by a rule that the built-in failure
signature cannot express. A **JS detector** is a small JavaScript
function you write. The server runs it once per failing result to
compute a **key**, and results with the same key form one group, the
same way results with the same signature do. From there the keys feed
the defect engine described in [Defects](defects.md).

Reach for a detector when the question is about the shape of a failure
rather than its exact text: "every timeout in the checkout step",
"assertions that differ only by a locale", "flaky retries, by test
case". If a pair of regular expressions is enough, a
[custom pattern](defects.md#custom-patterns-tier-0) is simpler.

Detector code runs on the server, inside a sandbox: the script sees one
result at a time, cannot read the clock or draw randomness, has no file
or network API, and is stopped by a budget. Only people who may see
every result a tier reaches can write one. The runtime is **off by
default** until an operator turns it on.

## The contract: `key(result)`

A detector is one global function named `key`. The server calls it once
for each failing result, with a single argument: **the result, as a
JSON string**.

```json
{"status":"failed","message":"Expected 200 but got 500","trace":"at Assert (checkout.test:42:9)","stable_key":"checkout.test:cart total"}
```

| Field | Content |
| --- | --- |
| `status` | `failed` or `broken` |
| `message` | the failure message |
| `trace` | the stack trace |
| `stable_key` | the test case's stable key, when it has one |
| `truncated` | `true` when the result was trimmed to fit the input cap |

The function parses that string, decides, and returns:

| `key` returns | Meaning |
| --- | --- |
| a string, up to 512 bytes | the key: results that return the same string group together |
| an empty string, `undefined` or `null` | no key: the detector has nothing to say about this result |
| anything else (a number, an object, a boolean) | a script error; the result gets no key |

### A pure function of one result

A result must always get the same key: on the day it fails and months
later, whether it arrives first in a batch or last. Keys computed at
different times are compared with each other, so grouping only works if
the function gives the same answer every time. That makes `key` a
**pure function** of its one argument: a string in, a string out,
nothing else read, nothing else written.

The runtime does not rely on good behavior here. Each of these is
refused with a script error the moment it happens, and a `try`/`catch`
around it cannot swallow that error:

| Refused | Why |
| --- | --- |
| `Date`, `Math.random`, `performance`, `Intl`, `WeakRef`, `FinalizationRegistry` | the clock, randomness and locale-dependent behavior change the answer from run to run |
| reading an error's `stack` | the stack is the engine's text, not part of the result |
| `eval`, `new Function(…)`, the `async` function and generator constructors | the script that runs must be exactly the script that was stored |
| the `with` statement | refused when the code is compiled: it could shadow the step counter |

Each result also runs in a brand-new runtime, and the script never sees
the batch. There is no batch position to read and no leftover state from
an earlier result.

The [preview](#preview) runs the script twice over real results, in two
different orders, to prove this before anything goes live.

## Write a detector

The script below keys a failure by the shape of its first message line.
Volatile values are replaced by fixed tokens, so two failures that
differ only by a request id, a status code or a wait time get the same
key.

```js
// Key a failure by the shape of its first message line.
var UUID = /[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/gi;
var DURATION = /\b\d+(\.\d+)?\s*(ms|µs|us|ns|s)\b/g;
var NUMBER = /\b\d+(\.\d+)?\b/g;

function firstLine(message) {
  return String(message || '')
    .split('\n')[0]
    .toLowerCase()
    .replace(UUID, '<uuid>')
    .replace(DURATION, '<dur>')
    .replace(NUMBER, '<n>')
    .trim()
    .slice(0, 160);
}

function key(result) {
  var r = JSON.parse(result);
  if (r.status === 'broken') return '';   // no key: this detector declines broken results
  var head = firstLine(r.message);
  if (head === '') return '';
  return r.status + '|' + head;
}
```

With this script, `Expected 200 but got 500 for request 3f2a9c1e-…` and
`Expected 201 but got 503 for request 9d8c7b6a-…` both return
`failed|expected <n> but got <n> for request <uuid>`.
`Timeout after 30000ms waiting for the cart service` and
`Timeout after 5 s waiting for the cart service` both return
`failed|timeout after <dur> waiting for the cart service`. A `broken`
result returns an empty string and gets no key.

### Budgets

Every run is bounded. A result that spends a budget is a **breach**: it
gets no key, the other results in the batch are unaffected, and the
breach counts toward the detector's [circuit breaker](#operate-the-circuit-breaker).

| Budget | Default | What it bounds |
| --- | --- | --- |
| Step budget | 1,000,000 per result | loop iterations and function calls written in the script |
| Call depth | 5,000 frames | recursion |
| Match timeout | 20 ms per regular expression match | catastrophic backtracking |
| Wall time | 100 ms per result | any one result |
| Slot budget | 250 ms per batch | the whole batch, counted from the moment a worker starts running it |
| Input | 16 KiB per result | the JSON handed to `key` |
| Key | 512 bytes | the returned string |
| Code | 64 KiB | the stored script |

- Waiting in the queue and starting a worker never count against a
  script. The 250 ms begin when the batch starts to run.
- A long result is trimmed before it reaches the script: the trace loses
  its trailing frames first, then the message its tail, and
  `truncated` is `true`.
- One built-in call that runs for a long time without returning to the
  script (for example `Array.from({ length: N }, Math.abs)`) is not
  covered by the step budget, because no script code runs inside it.
  The clock covers it: the wall cap, or the server ending the worker
  process once the slot budget plus a grace period has passed.
- `console.log` works, but the authoring API does not return its
  output.

### When a script fails

A **script error** is a thrown exception, a syntax error, a refused API
or a wrong return type. The result gets no key; the other results still
get theirs. Script errors do not count toward the circuit breaker, with
one exception in live traffic: a script that fails on every result of a
batch does.

The server records these failure kinds (they appear in the first error
of a preview's audit row, and in the server log):

| Kind | Meaning |
| --- | --- |
| `compile_error` | the script does not parse, or uses `with` |
| `determinism_violation` | a refused API was used |
| `dynamic_code_refused` | `eval` or a string-compiling constructor was used |
| `no_key_function` | the script defines no global function `key` |
| `return_type` | `key` returned something other than a string or nothing |
| `key_too_long` | the key is over 512 bytes |
| `script_error` | the script threw |
| `step_budget`, `result_wall`, `regex_timeout`, `stack_overflow` | a budget was spent |
| `slot_deadline`, `killed`, `cpu_limit`, `memory_limit`, `worker_crashed` | the batch ran out of time or the worker process ended |

After a preview, the audit row `detector.preview.errors` (in the audit
log, `GET /api/v1/admin/audit`) records how many results had script
errors, how many breached a budget, and the first error message with
its line and column.

## Pick the tier

A detector belongs to a tier. The tier decides who may write the
detector and which projects it applies to.

| Tier | Type name | Who may author | Where it applies |
| --- | --- | --- | --- |
| Project | `js:p.<slug>` | a project maintainer or admin | that project |
| Space | `js:s.<slug>` | a space admin who can see every member project unfiltered | the projects of that space |
| Org | `js:g.<slug>` | the org owner | every project of the org |

The slug is lowercase letters, digits and hyphens, at most 64
characters, with no dots: `checkout-shapes`. The tier letter and the
slug together form the detector's **type name**, which is what a policy
refers to.

### Why authorship is strict

A detector reads every failure of every project its tier reaches,
including failures its author may not be allowed to see. The keys it
computes decide which failures group together, and those groups show up
on defects and in the preview's samples. An author who is held back by
a [standing filter](../self-hosting/auth.md#the-three-permission-layers)
could write a key that carries a detail out of a hidden failure into a
group they can see. So an author must be able to see every result the
detector can read.

That is why:

- the **developer** and **triage** roles never author a detector, on
  any tier;
- a **space admin** authors the space tier only if no standing filter
  applies to them on any member project;
- an **org admin** does not author the org tier. Only the **org owner**
  does.

The check runs when you create or edit, and **again when you
activate**, because memberships and filters change while a draft waits.
A failed re-check leaves the draft a draft.

A refusal says who was refused and what the tier requires. It says
nothing about whether a slug or a detector exists.

## Create, preview and activate

The authoring API hangs off a project. Reach an org-tier detector
through any project of the org, a space-tier detector through any
[member project](spaces.md) of that space, and a project-tier detector
through its own project. Writes need the maintainer-or-above permission
bundle on that project (`project-settings:write`); reads need
`project-settings:read` and only return the tiers you could author.

A detector's id is shown as `DET-` plus the last seven characters of
its id (`DET-TVWXYZ0` for `det_01JABCDEFGHJKMNPQRSTVWXYZ0`). A route's
`{id}` accepts the full id or the `DET-` form.

| Request | What it does |
| --- | --- |
| `GET /api/v1/projects/{project}/detectors` | list the detectors you may author, seen from that project (`?tier=` narrows) |
| `POST /api/v1/projects/{project}/detectors` | create the detector and its first draft (201) |
| `GET /api/v1/projects/{project}/detectors/{id}` | the detector and its generation trail |
| `PATCH /api/v1/projects/{project}/detectors/{id}` | update name, description or config schema |
| `DELETE /api/v1/projects/{project}/detectors/{id}` | delete (204) |
| `POST /api/v1/projects/{project}/detectors/{id}/drafts` | store new code as a new draft (201) |
| `POST /api/v1/projects/{project}/detectors/{id}/preview` | run the draft on recent results (200, 422 or 429) |
| `POST /api/v1/projects/{project}/detectors/{id}/activate` | make a draft the active generation (200) |

A detector moves `create` → `draft` → `preview` → `activate`. To
change a live detector, start again at `draft`.

### Create

```sh
curl -X POST "$API/api/v1/projects/checkout/detectors" \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" \
  -d @- <<'JSON'
{
  "tier": "project",
  "slug": "checkout-shapes",
  "name": "Checkout failures by shape",
  "description": "Keys checkout failures by their first message line",
  "code": "function key(result) { var r = JSON.parse(result); if (r.status === 'broken') return ''; return r.status + '|' + String(r.message || '').slice(0, 160); }"
}
JSON
```

The answer is the detector with its first draft. A slug already taken
at that tier is a 409 (`detector-taken`). The optional `configSchema`
is stored text for readers of the detector: the server never parses it,
and no config value reaches `key`.

### Preview

The preview runs a draft over the project's **last 200 failing
results** that you are allowed to read, twice: once in the order they
failed, and once shuffled (the same shuffle every time for a given
draft). It answers:

- `mergeCount` and `splitCount` against the **current active
  generation** (`"baseline": "active"`), or against each result on its
  own before the first activation (`"baseline": "none"`). A result
  merges when its key joins a group the baseline kept apart, and splits
  when it leaves a group the baseline kept together.
- `samples`: the groups of both passes, largest first, each with a few
  member results. Every member carries `resultId`, `testrunId` and
  `caseId`, so a sample links to the result instead of only naming it.
- `errorCount` and `declinedCount`, plus `compileError` when the draft
  does not compile. Every result in the window is keyed, declined or
  errored, so `n` is always the sum of the three. A draft that does not
  compile answers `compileError` with the message, the line and the
  column, and nothing runs (`errorCount` equals `n`). A draft that
  throws on some results counts them in `errorCount` and names the
  first one in `firstError`. A draft that returns nothing for every
  result shows `declinedCount: n` and no errors. Three previews whose
  counts are all zero now read apart.
- `mismatched`: the verdict.

```sh
curl -X POST "$API/api/v1/projects/checkout/detectors/DET-TVWXYZ0/preview" \
  -H "Authorization: Bearer $KEY"
```

```json
{
  "data": {
    "detectorId": "det_01JABCDEFGHJKMNPQRSTVWXYZ0",
    "displayId": "DET-TVWXYZ0",
    "generationId": "dgn_01JABCDEFGHJKMNPQRSTVWXYZ1",
    "projectId": "checkout",
    "n": 200,
    "window": "last-200-failing",
    "baseline": "none",
    "mergeCount": 0,
    "splitCount": 0,
    "errorCount": 0,
    "declinedCount": 0,
    "samples": [
      {
        "key": "failed|timeout after <dur> waiting for the cart service",
        "count": 37,
        "pass": "ordered",
        "items": [
          {
            "resultId": "res_01JABCDEFGHJKMNPQRSTVWXYZ2",
            "testrunId": "run_01JABCDEFGHJKMNPQRSTVWXYZ3",
            "caseId": "checkout-cart-timeout"
          }
        ]
      }
    ],
    "mismatched": false
  }
}
```

A pure script gives the same keys in both passes. When the two passes
disagree on a result, the answer is **422**
`detector_preview_nondeterministic`, naming the result and the two keys:
the script reads something that changes with batch order. Such a draft
is never activated until it is fixed and previews clean.

One preview per org runs at a time, and previews wait behind live
traffic and the background re-keying. A second concurrent preview
answers **429** `detector_preview_rate_limited` with a `Retry-After`
header.

### Activate

Activating makes a draft the active generation:

1. The authorship check runs again, and its result is stored on the
   generation.
2. Whatever was active retires and the draft becomes active, in one
   transaction.
3. An audit row is written, and the org's admins are notified
   (`detector.generation.activated`, see
   [Notifications](notifications.md)) with the number of projects that
   re-key.

```sh
curl -X POST "$API/api/v1/projects/checkout/detectors/DET-TVWXYZ0/activate" \
  -H "Authorization: Bearer $KEY"
```

The answer carries the detector, the number of projects that re-key
(`reseedProjects`) and a message.

### Supersede or delete

Code is never edited in place. To change a live detector, store a new
draft, preview it and activate it. Every generation stays on the trail
with who drafted, activated and retired it. While a newer draft waits,
the active generation is the one that runs.

Deleting a detector frees its slug. A new detector created with the same
slug is a new detector: it never matches the keys stored by the old one.

## Add the detector to a policy

A detector does nothing until a policy names its type. In the project's
`fingerprint_policy` (see [Projects and
settings](projects-settings.md#project-settings)):

```sh
curl -X PUT "$API/api/v1/projects/checkout/settings" \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" \
  -d '{
    "values": {
      "fingerprint_policy": {
        "primary": "js:p.checkout-shapes",
        "enabled": ["top", "bottom", "js:p.checkout-shapes"]
      }
    }
  }'
```

- `enabled` lists the types whose keys are computed and stored for each
  failing result. Add the detector's type name here. A spelled list
  replaces the inherited one, so keep the built-in windows you want.
- `primary` is the type matching runs under. A JS detector is a
  **primary** type: it attaches matches itself, and `suggest` refuses it
  with a 400.

From then on, new failing results get their keys as they arrive. The
project's recent failures (the last 30 days, or the 10,000 newest,
whichever is smaller) are keyed again in the background, below live
traffic.

### Where each tier may be named

| Policy level | May name |
| --- | --- |
| Instance and boot | no `js:` entry |
| Org | `js:g.*` |
| Space | `js:g.*` and `js:s.*` |
| Project | `js:g.*`, `js:s.*` and its own `js:p.*` |

Saving a policy checks every `js:` entry against the detectors that the
saving org owns, and answers 400 for a name that resolves to none. The
check runs whether or not the runtime is on.

A type resolves by the **result's** project, never by who saved the
policy. `js:s.<slug>` on a project resolves to the space that project
belongs to right now.

## Turn the runtime on

The runtime is **off by default**. An operator turns it on with one
setting, `triage.js_detectors`, in the config directory's `triage.yaml`
(see [Configuration](../self-hosting/configuration.md)):

```yaml
js_detectors: true
detector_cpu_slots: 4   # optional
```

or through the environment. Both are read when the server starts, so
restart after a change.

| Setting | Environment variable | Default | Meaning |
| --- | --- | --- | --- |
| `js_detectors` | `TESTORAMA_TRIAGE_JS_DETECTORS` | off | the runtime switch |
| `detector_cpu_slots` | `TESTORAMA_TRIAGE_DETECTOR_CPU_SLOTS` | the smaller of 4 and the CPU count | how many sandbox workers run at once (1 to 64); inert while the runtime is off |
| `detector_breaker_threshold` | `TESTORAMA_TRIAGE_DETECTOR_BREAKER_THRESHOLD` | 5 | failing batches in a row that open a circuit |
| `detector_breaker_cooldown_ms` | `TESTORAMA_TRIAGE_DETECTOR_BREAKER_COOLDOWN_MS` | 600000 | how long a circuit stays open |

While the runtime is off:

- creating, drafting, previewing and activating answer **409**
  `js_detectors_off`; listings and reads still work, and the listing
  says so up front: its `capabilities.runtime` is `false` while the
  runtime is off;
- no sandbox worker ever starts;
- a policy entry whose detector exists is skipped and recorded as
  `kill_switch_off`: matching for that type falls back to the built-in
  rules at once, and nothing waits. A slug that was never registered is
  recorded as `unregistered` instead, so the two stay apart in the
  server log.

The sandbox needs kernel resource limits, so the runtime runs on
**Linux and macOS** only; on other platforms it refuses to run anything.
The worker is the server's own binary, started again in a special mode.
The shipped static build and a dynamically linked build both start and
run under the worker's memory limit; the static build leaves a worker
the most room, and is what the release ships.

## The security model

Detector code is written by people in your org and runs on the server.
The runtime is built so that a mistake or a bad actor inside a detector
costs at most a bounded amount of CPU and memory, and cannot read or
change anything beyond its one result.

### The sandbox

- **A separate process.** Each batch runs in a worker process: the
  server's own binary, started again as `sandbox-worker`. The worker
  talks to the server over its standard streams and nothing else.
- **Kernel limits, verified before use.** The worker puts these limits
  in force before anything else runs and reports them to the server.
  The server refuses to run a script unless every one of them is in
  force.

| Limit | Value |
| --- | --- |
| Address space | 1920 MiB (1.875 GiB) |
| CPU time | 2 s soft, 3 s hard |
| Open files | 64 |
| File size | 0: no file can be written |
| Core dumps | none |

**Sizing memory.** The address-space limit is the worker's only memory
bound: a detector can hold up to about 680 MB of data live at once in
the shipped static build, or about 515 MB in a dynamically linked build,
before the kernel ends it — cleanly, as a `memory_limit` breach. With
the default of four workers (`detector_cpu_slots`), budget about 2.7 GB
of RAM for the runtime at its worst, on top of the server's own.

- **A real kill.** The server asks a worker that misses the slot budget
  to stop, and kills it 750 ms later if it still has not answered. That
  is what ends a built-in call that never returns to the script.
- **No I/O for the script.** The script's API is the standard
  JavaScript builtins and nothing more: there is no file, network,
  environment or process API to call.
- **A fresh runtime per result.** Nothing survives from one result to
  the next.
- **Determinism in depth.** Beneath the refusals above, the engine's
  own clock and random source are constants too, so a path that
  bypassed one layer would still give the same answer every time.
- **A step counter that cannot be tampered with.** Its name cannot be
  written in source, it cannot be overwritten or deleted, and the one
  statement that could shadow it (`with`) is refused.
- **Isolation between orgs.** Every circuit, fact and key belongs to
  one detector in one org. One org's broken detector never trips
  another org's.

### What it does not protect against yet

- **The worker runs as the server's OS user.** The limits bound
  resources; they are not a permission boundary. There is no
  system-call filter (seccomp) and no file-system confinement
  (Landlock) yet. If the JavaScript engine were ever exploited into
  running native code, that code would run with the server's
  permissions. Both are planned hardening. Until then the first line of
  defense is authorship: only the people described under
  [Why authorship is strict](#why-authorship-is-strict) can put code
  into the sandbox, and the runtime stays off until an operator turns
  it on.
- **Built-in calls are bounded by time, not by a step count.** See
  [Budgets](#budgets).

The engine's escape surface, the paths from a script to the host, went
through two independent reviews.

## Operate the circuit breaker

A detector stops being run after five failing batches in a row
(`detector_breaker_threshold`). A batch fails when one of its results
breaches a budget, when the sandbox could not run, or when the script
fails on every result. The circuit then stays open for the cooldown
(`detector_breaker_cooldown_ms`, 10 minutes by default).

While the circuit is open the detector is skipped: its type is recorded
as `breaker_disabled`, matching for that type falls back to the
built-in rules at once, and nothing waits. The server log names the
reason. After the cooldown the next batch is let through as a probe: a
batch that succeeds closes the circuit, a failing one opens it again at
once. Every trip and every reset writes an audit row
(`detector.breaker.trip`, `detector.breaker.reset`).

The circuit belongs to one detector in one org. A draft previews under
its own circuit, separate from the live detector's: a draft whose
previews keep breaching the budget answers **409**
`detector_breaker_open`.

An open circuit closes on its own after the cooldown. The server also
honors a manual reset: write the settings row
`triage.detector.breaker:<org id>:<detector id>` through the admin
settings API with a `resetAt` later than the last trip
(`{"resetAt": <now in milliseconds>}`). The next probe reads the circuit
as closed. The write is audited like every settings change.
When a probe first observes the reset, the circuit closes and one
`detector.breaker.reset` row with `path: manual` is written, once the
triage write that observed it has ended; one reset writes one row.
