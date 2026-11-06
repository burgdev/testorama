# Read and edit defect match signatures

How the fingerprint that groups your failures into defects is built,
how to see exactly what it matched (no mystic), and how to take
ownership of it with an editable pattern when the automatic match is
wrong — split an over-merged defect or broaden one that keeps asking.

## The signature, in plain sight

Every failed or broken result gets a **failure signature**: the result
status, the first lines of its message, and the first distinct frames of
its stack trace after vendor/stdlib frames are dropped. Identical
signatures hash to the same **fingerprint**, and that hash is what
auto-attaches a new failure to an existing defect.

The hash is opaque on purpose; the signature is not. Defects and triage
suggestions carry the stored signature plus the **generated regex pair**
it round-trips to:

```json
{
  "signature": {
    "status": "failed",
    "message": ["expected ok got card_declined"],
    "trace": ["assertionerror: expected ok got card_declined", "at shoptests.checkout (shop.spec.ts:<n>)"]
  },
  "generatedPattern": {
    "message": "(?i)expected\\s+ok\\s+got\\s+card_declined",
    "trace": "(?i)assertionerror:\\s+...[\\s\\S]*?at\\s+shoptests\\.checkout\\s+\\(shop\\.spec\\.ts:\\b\\d+..."
  },
  "matchSource": "computed"
}
```

Normalization replaces volatile values with stable tokens before
signing; the generated regex expands each token back to a concrete value
pattern, so it matches **fresh raw failure text** of the same shape:

| Token | Normalizer saw | Regex matches |
| --- | --- | --- |
| `<n>` | a number | `\d+(?:\.\d+)?` |
| `<uuid>` | a UUID | the canonical UUID shape |
| `<ts>` | a timestamp | epoch or ISO-8601 form |
| `<hex>` | `0x…` pointer or long hex run | hex values |
| `<dur>` | a duration (`30000ms`) | number + time unit |

Patterns match the **halfway form** of incoming text: lowercased,
quote-stripped, whitespace-collapsed per line — raw values kept. Write
your own overrides against that form (or just include `(?i)` and ignore
case).

## Tuning the signature shape

Per deployment, in `<config-dir>/triage.yaml` (or env):
`fingerprint.message_lines` (default `1`) signs the first M message
lines — raise it for multi-line assertion styles (pytest, Rust
`assert_eq!`); `fingerprint.trace_lines` (default `3`) signs the first N
distinct surviving trace frames. Excludes drop vendor frames (see
[Configure the server](/how-to/configure-server)).

```yaml
fingerprint:
  message_lines: 2   # sign two message lines
  trace_lines: 3
```

Env: `TESTORAMA_TRIAGE_FP_MESSAGE_LINES`, `TESTORAMA_TRIAGE_FP_LINES`.
Both cap at 32. Changing them reshuffles fingerprints: existing defects
keep their stored shape; new failures match under the new shape
(over-split is the safe direction — merge by hand).

The same file's `verify_window_days` knob (env
`TESTORAMA_TRIAGE_VERIFY_DAYS`) is the legacy verify window: a
deployment that **configured** it maps to the global `quietWindow`
[resolution policy](/how-to/resolution-policies) once at boot; an
admin-set policy always wins. Unconfigured deployments answer the new
default (`occurrence`, N=3).

## Match confidence: full vs message-only

| Tier | Meaning | What happens |
| --- | --- | --- |
| full | message + trace normalize identically | occurrence **attaches** automatically (the historical behavior) |
| message-only (`confidence: "medium"`) | same normalized message, different surviving trace | a **suggestion** only — linked to the candidate defect, both signatures visible, one click to merge |

Message-only matches never auto-attach; the conservative law holds —
over-split beats over-merge. Failures with no surviving trace frames
ride the message tier naturally: their signature is the message alone.
Confirming a medium suggestion attaches the occurrence and links the
case (the one-click merge); it does not rewrite the defect's
fingerprint — future same-shape failures still arrive as suggestions
until you make that call permanent with an override below.

## Taking ownership: pattern overrides

The generated regex pair is editable per defect:
`PUT /api/v1/projects/{project}/defects/{id}/pattern` with
`{"message": "...", "trace": "..."}` (either side may be empty =
wildcard; not both; `DELETE` on the same path restores the computed
default). An override **replaces** the computed fingerprint — it never
supplements it:

- **Matching runs overrides first.** On any overlap with a computed
  fingerprint, the override wins — your edit is authoritative.
- **Narrow to split.** Occurrences the new pattern no longer matches are
  detached and re-enter triage as fresh suggestions.
- **No resurrection.** An overridden defect's old fingerprint is
  unclaimed: future failures of the abandoned shape produce fresh
  suggestions, never a silent re-attach to the defect you narrowed.
- **Broaden to merge.** A wider pattern absorbs future would-be
  suggestions without duplicates, and open suggestions it already covers
  resolve themselves.
- **Audited.** Every save/clear writes a triage-log row, a `defect.*`
  event, and an audit entry (`defect.pattern_override`).

Clearing an override restores computed matching going forward —
occurrences detached while it was active are never silently merged back;
a human confirms those suggestions.

> **Operational note:** saving an override re-matches every recorded
> occurrence of the defect inside **one database transaction**. For very
> large defects (on the order of 10k occurrences) that transaction can
> hold the server's single write connection for a noticeable stretch —
> concurrent ingest waits behind it. A capped/chunked re-match is a known
> follow-up; until it lands, prefer narrowing very large defects during
> quiet hours, or split them via case links first.

```sh
# Narrow: keep only checkout-frame failures on the defect
curl -X PUT "$URL/api/v1/projects/$PROJ/defects/$ID/pattern" \
  -H 'Content-Type: application/json' \
  -d '{"message": "(?i)expected\\s+ok\\s+got\\s+card_declined", "trace": "(?i)at\\s+shoptests\\.checkout"}'
```

## External failures

Vendor driver frames are excluded from signatures, so the caller chain
usually stabilizes for infrastructure errors (db connection lost, DNS).
Genuinely differing stacks over-split by design — that is one
message-tier suggestion and one human merge, not a wrong automatic
grouping.
