# Verify defects on evidence (resolution policies)

How Testorama decides that a defect marked **fixed** may become
**verified**. The rule is a *resolution policy*, and it is layered like
every other setting: **global → space (future) → project → the defect
itself**. Absent fields inherit the plane above, every answer states
where it came from, and fixing stays manual — only verification is
automated, on evidence.

| Mode | Effect |
| --- | --- |
| `occurrence` (the default) | N consecutive **non-occurrences** after `fixed_at` verify: linked defects need N runs whose latest attempt of **every** linked case is green; scope defects need N runs matching the scope with **no** fingerprint/override match. N defaults to 3. |
| `manual` | Never auto-verify. `fixed → verified` needs an explicit human action. |
| `quietWindow` | The legacy rule (kept for compatibility): no scope-matching failure for D days (linked cases: all green after `fixed_at`). |

Optionally bound the wait with `withinDays`: when the bound passes
without N, the defect **stays fixed-unverified** and surfaces in the
triage queue (a `verify` row) for a human decision — verify, reopen, or
keep waiting. It never silently flips.

## The counter is consecutive, never cumulative

An occurrence after `fixed_at` resets the evidence to zero —
structurally: a recurring failure re-attaches and **reopens** the
defect, so the next fix starts a fresh clock. The sweep is equally
conservative while counting: a run that exercises only part of the
linked set is not evidence (no increment, no reset), a flaky pass is
ambiguous (never counted), and any failed, broken or unknown attempt of
a linked case stops the streak.

A run that finished before the defect was fixed never counts — the
evidence window starts at `fixed_at`.

## Set the policy

The web Settings page edits it under **Defects** (global or project
scope; the project surface shows what inherits from where). Over HTTP:

```sh
# global (admin): the default every project inherits
curl -X PUT "$API/api/v1/admin/triage/resolution-policy" \
  -H "Authorization: Bearer $ADMIN" -H "Content-Type: application/json" \
  -d '{"mode":"occurrence","n":3,"withinDays":14}'

# a project tightens only N — mode and bound keep inheriting
curl -X PUT "$API/api/v1/projects/acme/settings" \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" \
  -d '{"values":{"resolution_policy":{"n":5}}}'

# read the effective answer with per-field provenance
curl "$API/api/v1/projects/acme/defects/resolution-policy"
# {"data":{"policy":{"mode":"occurrence","n":5,"withinDays":14},
#          "source":"project",
#          "fields":{"mode":"global","n":"project","withinDays":"global"}}}
```

Writes are **partial by design**: a layer stores only the fields it
overrides; deleting the project key (`DELETE
/api/v1/projects/acme/settings/resolution_policy`) returns the project
to the global answer.

### One defect, one exception

A single defect can override its policy (this flaky corner stays
manual; this critical one verifies on 5 greens):

```sh
curl -X PUT "$API/api/v1/projects/acme/defect/d-1234/resolution-policy" \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" \
  -d '{"mode":"manual"}'
curl -X DELETE "$API/api/v1/projects/acme/defects/d-1234/resolution-policy"  # inherit again
```

The defect detail (web Defects lane) shows the effective rule as a
badge naming its source, plus the override editor.

## The human-reopen law

A defect **re-opened by a human** (any actor that is not the system or
a plugin: a user, the admin, an API key, a tracker acting for the
person who moved the issue) is **exempt from auto-verify for its
lifetime**. The pin survives the next fix — verifying *that* defect is
a human's call. A manual verify or void ends the exemption. The
system's own recurrence reopen never pins: it is automation, not
judgment. Automation never fights the human.

## Migration from the old rule

`verify_window_days` in `triage.yaml` (and `TESTORAMA_TRIAGE_VERIFY_DAYS`)
still works: a deployment that **configured** it maps to the global
`quietWindow` policy once at boot (an admin-set policy always wins).
Deployments that never touched the knob answer the new default,
`occurrence` with N=3. The defect-automation plugin's
N-consecutive-greens rule is deprecated in favor of this core policy —
the plugin stays useful for [issue-closed sync](defect-automation.md)
and exotic event-driven setups.

## Where things surface

- **Defect detail** (`GET /api/v1/projects/{p}/defects/{id}`): the
  effective policy with provenance, the raw override, and the exemption
  flag.
- **The triage queue**: `verify` rows — the withinDays defections
  waiting for a human decision. Confirm verifies; dismiss keeps waiting
  (the row never re-surfaces on the same fix).
- **The triage log** (`triage` rows on the defect): every
  auto-verification carries the policy snapshot — mode, N, source.
- **Audit log**: policy writes (`settings.set triage.resolution`,
  `defect.resolution.*`) and verify transitions.
