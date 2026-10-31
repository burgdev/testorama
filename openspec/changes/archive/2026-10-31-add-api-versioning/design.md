## Context

Spec 10 (inert-until-first-dated-version machinery; SSE connection-time vs webhook
registration pins; canonical JSON comparison). Spec 08 keys carry pins.

## Goals / Non-Goals

**Goals:** machinery exists and is exercised by v1-only fixtures; unknown header → 400
with supported list; admin view of pins per key. **Non-Goals:** first dated version cut
(when a real breaking change happens), OpenAPI artifact generation (docs change).

## Decisions

- Shapers/upgraders as typed interface pairs keyed by version; canonical JSON compare
  (sorted keys, float normalization) in the harness from day one.
