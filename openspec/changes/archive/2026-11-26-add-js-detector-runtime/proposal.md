# Detector slice 5: the JS script runtime (the owner's centerpiece)

## Why (the owner, 2026-11-24, verbatim)

"Speccm, review and apply js plugins .."

The canonical design (add-detector-platform's "THE JS RUNTIME:
CURRENT DESIGN") carries the opus-reviewed shape; S3+S4a landed the
window and the substrate this builds on. This slice is the runtime
itself.

## What changes (per the canonical design — implement EXACTLY it)

1. THE ENGINE: wazero (pure-Go WASM) hosting a vendored QuickJS-WASI
   build — the .wasm pinned by checksum with a reproducible build
   recipe; the STUB-WASI module (the constant clock, the fixed-seed
   random_get, fd_write to nowhere, NO path_*/sock_*); the named
   wazero settings (WithMemoryLimitPages(1024)=64MB,
   WithCloseOnContextDone(true)); QuickJS's own JS_SetMemoryLimit /
   JS_SetMaxStackSize / the interrupt handler.
2. THE SPIKE FIRST: the perf floor measurement decides wazero vs the
   fallback — goja in a RE-EXEC'D CHILD of the same static binary
   (testorama-srv sandbox-worker) under rlimits (a real SIGKILL;
   vm.Interrupt can't kill single-native-call allocations) +
   regexp2's MatchTimeout.
3. THE DETECTORS TABLE: (org_id, tier, owner_id, slug) keyed;
   names resolve through the RESULT'S PROJECT'S org + current space
   only; batches split by (project, detector generation); the
   generation tag = domainTag(type, codeGen, engineVersion,
   xIdentityConfigHash).
4. THE AUTHORSHIP ACL: the role that edits that tier's
   fingerprint_policy, NO standing filter (project maintainer/admin;
   space admin sans standing_filter; org owner/admin) — never the
   developer/triage role; the filtered-author 403 oracle.
5. THE PURITY: one fresh QuickJS context per key(result) (or frozen
   globalThis); the preview's second pass SHUFFLED + RE-CHUNKED; the
   criterion: deterministic, strings in/out, no I/O, a pure function
   of its own input.
6. THE KILL SWITCH: one operator boot key (default OFF); off = the
   runtime never instantiates, authoring/preview 409 with the reason,
   js:* entries validate-but-resolve per the substrate's classifier.
7. THE LADDER WIRING: js:<g|s|p>.<slug> types through the landed
   substrate (the park, the breaker, the cap, the host-side key
   hashing — the sandbox never sees a hash input).
8. THE MOUNT: key(result) → the Keys the defect engine consumes;
   result tagging is a LATER mount (its own spec).

## The oracle (the canonical design's list, per engine)

Infinite loop, deep recursion, repeat(1e9), catastrophic regex,
oversized output, the clock/random stubs, the shuffled-batch
determinism, cross-org resolution 400, filtered-author 403,
kill-switch-off → immediate fallback; plus the spike's numbers
reported for the owner's call if the floor is missed.
