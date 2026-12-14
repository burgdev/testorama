# Tasks

## 1. Signature engine

- [x] `MessageLines` knob in `FingerprintConfig` (default 1; triage.yaml
      `fingerprint.message_lines` + `TESTORAMA_TRIAGE_FP_MESSAGE_LINES`;
      validation ≤ 32) — signature = status + first M message lines +
      first N distinct surviving trace frames
- [x] `SignatureParts` transparent shape + stored JSON on defects and
      suggestions; fixtures extended (message_lines config cases)
- [x] Regex round-trip generator (`GeneratePatterns`): embedded-token
      scanning, `<n>`/`<uuid>`/`<ts>`/`<hex>`/`<dur>` expansions,
      halfway match form (`preNormalize`), ordered trace join
- [x] Message-tier identity `MessageKey` (status + message lines, no
      case key)

## 2. Match-confidence tiers

- [x] Matching pipeline extracted to the service (`matchResultTx`),
      consumer delegates
- [x] Overrides-first matching order; full tier unchanged; message-only
      tier → `confidence: "medium"` suggestion linked to the candidate,
      never auto-attach; empty-trace results ride the message tier
- [x] One-click merge on confirm (attach + link, no fingerprint rewrite)

## 3. Storage + API

- [x] Migration 00026: defects (signature, message_key, match_source,
      override columns) + suggestions (confidence, signature) + partial
      message-tier index; upgrade test
- [x] Defect/suggestion payloads expose signature, generatedPattern,
      matchSource, patternOverride, confidence
- [x] `PUT`/`DELETE /api/v1/projects/{project}/defects/{id}/pattern` +
      auth table + OpenAPI artifact

## 4. Ownership rule

- [x] SavePatternOverride: replaces computed fingerprint, re-matches
      occurrences (split population re-enters triage), absorbs covered
      open suggestions, audited
- [x] No-resurrection: overridden defects excluded from
      fingerprint/message-tier matching; abandoned shape produces fresh
      suggestions
- [x] ClearPatternOverride restores the computed claim (no silent
      re-merge)

## 5. Verification + docs

- [x] Unit: token round-trip (every class), fixture-suite round-trip,
      tier matcher, ownership end-to-end, settings, upgrade path
- [x] IT through the triage API: transparency payload, tiers, override
      lifecycle (narrow/split/no-resurrection/broaden/absorb/clear)
- [x] How-to page + nav; spec delta
- [ ] Web popover + editor (rides the web wave; payloads landed here)
