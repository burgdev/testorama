# Design — add-defect-automation

## D1 — Plugin-first: the automation owns rules, core owns the machine

The change adds ZERO core semantics. The plugin
(`plugins/examples/defect-automation`, the email-channel precedent:
stdlib-only subprocess, named credential over `config.deliver`, event
capability) subscribes to router-delivered events and acts through the
public API (`defects:read/write`, `tracker:read`, `results:read`,
`testruns:read`). Core defect states, the state machine, events and
the tracker plane are untouched; the plugin only CALLS them. No
migration, no shared-file edits (`plugin/manifest.go`'s closed
subscription set already contains every type the plugin needs).

## D2 — Identity: a dedicated API key, named for the plugin

Plugin→API callback auth (`torp_` tokens at the middleware) is not
landed — the plugin-system slice documented it as "the same
verification path plugin callbacks will ride", future tense. The
plugin therefore authenticates with a regular admin-issued key
delivered as credential values. The audit actor is `key:<id>`; the
operator creates the key with a name that ties it to the plugin (the
how-to and README mandate this), and every resolution note names
`testorama.defect-automation` + the rule + the evidence, so both the
audit row and the defect history identify the automation. When torp_
callback auth lands, the credential swap is the only change.

## D3 — The counter: consecutive, evidence-backed, creation-gated

Per (project, defect) the plugin tracks a streak plus the run ids that
back it. The run ids are BOTH the evidence (the note names them) and
the idempotency key (a replayed run never counts twice — correctness
under at-least-once delivery rests on this, not on the event-id ring).
Rules:

- Linked set = explicit links ∪ attached occurrence cases (the same set
  core's auto-verify path 1 uses; via the API the occurrence view is
  capped at 50 — documented, and safe: over-resolution self-heals
  through the consumer's recurrence re-open).
- A run counts iff EVERY linked case is green in it (latest-by-seq
  status, flaky = retries disagreed ∨ parser hint — the exact recount
  rule, re-derived client-side). Partial coverage is not evidence: no
  increment, no reset.
- Any failed/broken/unknown linked case resets the streak (the law:
  consecutive, never cumulative). Skipped is not evidence. Flaky pass
  is ambiguous: neither counts nor resets by default; `flaky_counts_as_pass`
  turns it into evidence and the note discloses it.
- A run that finished before the defect's creation NEVER counts —
  at-least-once delivery can hand old events to a young defect (the
  E2E caught exactly this); a defect cannot resolve on history it
  never observed.
- Resolution target is `fixed` (core's auto-verify sweep owns
  fixed→verified). A `new` defect resolves through the acknowledging
  hop new→known→fixed, two history rows, both naming the rule.

## D4 — The reopen exemption (the user's law, verbatim)

A defect re-opened by a human is exempt from auto-resolve for its
current lifetime. Re-open edge = the machine's fixed/verified→known.
Exempt actors: everything EXCEPT `system` (the consumer's recurrence
re-open) and `plugin:*` (automation) — user:*, admin, key:*, tracker:*
(a person moved the issue; the tracker acts for them). When in doubt,
do not fight. The lifetime ends at ANY closed state (fixed/verified/
invalid): the entry (streak AND exemption) is dropped there, so a
system recurrence re-open after a human closes the defect starts a
fresh, non-exempt lifetime.

## D5 — Issue-closed: ride the existing tracker webhook, never poll

The proposal's parenthetical "(poll/webhook, both exist on the tracker
plane)" describes the plane's existing detection mechanisms — the
plugin does not build a second one. Detection rides the inbound webhook:
it updates the issue link state and emits a `defect.updated` note event
for states the tracker's `state_map` doesn't map. With the default
state_map (closed→fixed) core resolves the defect itself and the plugin
no-ops; the plugin adds value exactly where the map doesn't cover the
state or the direct hop is illegal (a `new` defect). No outbound
tracker polling, no tracker credentials in the plugin — those belong
to the tracker plane (the proposal's plugin audit says the same about
keeping trackers core).

## D6 — Delivery contract, state, and failure posture

Event deliveries are at-least-once (the dispatcher's hold-on-transport
cursor): transport-class API failures (unreachable, 5xx, 429) answer as
protocol errors — the cursor holds, the router retries; terminal
states (bad key 401/403, raced 409, gone 404) answer as refusals the
router audits and advances. State (streaks, evidence ids, exemptions,
a bounded event-id ring) is one atomically-written JSON file in the
plugin dir (`state_path` override); a lost or corrupt file only
forgets in-flight streaks — never correctness, because resolved
defects are closed and closed defects are never re-resolved. Race
answers (409/404 mid-resolve) are quiet skips: the human's machine
wins. Transitions are only attempted for defects still in the open
list at evaluation time.

## D7 — Subscriptions: manifest covers the routable set

The manifest subscribes the five currently-routable types the host
knows (including `defect.created` and `schedule.failed`, which the
plugin acknowledges-and-ignores) so an operator's `eventType: "*"`
subscription can never dead-letter an unsubscribed type into
refused-delivery alarms. `gate.outcome` joins the host's closed set
with add-quality-gates (a parallel lane); adding it to this manifest
is a declared follow-up for whoever lands that event type — declaring
it now would refuse the manifest on trees without the quality-gates
change.
