# The oracle sweep — add-js-detector-runtime, task 12

**Provenance.** 2026-11-26, HEAD `e51dfc2e` on
`design-testorama-allure-architecture`. THE TREE the runs are on is the
working tree = HEAD + one uncommitted file, `internal/jsdetector/port.go`
— HEAD as committed DOES NOT BUILD without it (§1). Every Go run went
through `just testf` (`-race -count=1`, `TMPDIR=$HOME/.tmp-ci` per the
justfile); the web specs through vitest (one spec file at a time — there
is no focused `just` recipe for a single spec; the gate's `_web-vitest`
runs them all). Logs: `~/.tmp-ci/sweep/` (`m-*.log` the matrix,
`mutations*.log|jsonl` the proofs, `05-…`/`07-…` the two `just check`
runs).

## 0. The verdicts at a glance

| Question | Answer |
| --- | --- |
| Scenarios in the spec | **28** (14 requirements) |
| Pinned by a named test that fails when the ruling is violated | **28 / 28** |
| …mutation-proven RED (the oracle goes red, the file restored byte-identical) | **26** (S7 shares S6's oracle; S17 through the goja analogue of the WASI constants) |
| …pinned, the single-layer mutation masked by an equivalent layer | **1** (S10 — defence in depth, §6) |
| …pinned, the mutation not run (a `go.mod` require fails the build before the oracle — the wrong red) | **1** (S22) |
| The adversarial list on the REAL static binary | **all green** (§3) |
| The substrate regression (park causes, breaker→fallback, the cap, the host-hash boundary) | **all green** (§4) |
| Mutation proofs run | **36** applications (27 + 7 re-runs + 2 final), every target restored byte-identical (`git diff --quiet -- <file>` per file) |
| `just check` on the committed tree | **RED — PRE-EXISTING**: HEAD does not build (`port.go` missed in 1c04a93a's landing) — §1, §7 |
| `just check` on HEAD + `port.go` + this sweep's tests | **RED — none of it this sweep's** (§7 Run B): one deterministic pre-existing red (the srv binary is 49.65 MB against a 47 MB budget), the rest load-induced / the battery's 20-minute package timeouts under starvation — proven by an isolated A/B without the sweep's files; plus a pre-existing test-harness data race in the CI-upload e2e lane |

Gaps the sweep FOUND and CLOSED with a new test (§5): the S2 oracle's
breaker leg (opened by hand — the production key was unobserved); the
host-hash boundary had no oracle on the sandbox WIRE, in the SOURCE, or
at the consumer's runtime; the adversarial list had never run on the
shipped binary; the shell CSP's *absence* of `'unsafe-eval'` was not
pinned; the detector components' own sources were not scanned; the
wazero-out-of-the-root-module decision had no pin.

## 1. THE PRE-EXISTING FINDING — reported for a fix round, not side-fixed

**HEAD `e51dfc2e` does not build.** `git archive HEAD` → `go build ./...`:

```text
internal/triage/jsdetector_service.go:375:4: d.ActiveCodeHash undefined (type *jsdetector.Detector has no field or method ActiveCodeHash)
internal/triage/jsdetector_service.go:917:22: undefined: jsdetector.CompileError
internal/triage/jsdetector_service.go:1277:5: pv.ErrorCount undefined
internal/triage/jsdetector_service.go:1277:20: pv.DeclinedCount undefined
internal/triage/jsdetector_service.go:1277:38: pv.FirstError undefined
internal/triage/jsdetector_service.go:1314:66: unknown field TestrunID in struct literal of type jsdetector.Mismatch
… too many errors
```

The cause is a MISSED FILE, the failure mode `just check committed`
exists for: commit `1c04a93a` ("…with the wire gaps closed (compile
errors, error counts, sample links, the active hash, the runtime
flag)") touched NO file under `internal/jsdetector/`; the type
definitions those wire gaps need — `Capabilities.Runtime`,
`Detector.ActiveCodeHash/EngineVersion`, `Preview.CompileError/
ErrorCount/DeclinedCount/FirstError`, `SampleItem`,
`Mismatch.TestrunID/CaseID` — sit UNCOMMITTED in the working tree's
`internal/jsdetector/port.go` (mtime 07:45 today, before this lane;
purely additive; gofmt-clean; the tree builds and vets with it).

**The fix (the master's, by pathspec):** land the working tree's
`internal/jsdetector/port.go`. This sweep's results are all on HEAD +
that file — the byte-identical tree the fix round produces. App code is
outside this lane's zone; nothing was touched.

A second pre-existing uncommitted change, NOT this sweep's:
`cmd/testorama/sandbox_worker_e2e_test.go` (+29/−9 — the shipped-binary
pin gains a warm-child soak). It passes in the working tree (matrix:
`allinone-bin ok`). The master decides whether it lands with the fix;
it was kept OUT of Run B (§7).

## 2. THE MATRIX — scenario → the pinning test → the mutation → the red evidence

Packages: **t** = `internal/triage`, **s** = `internal/script`, **srv** =
`cmd/testorama-srv`, **ao** = `cmd/testorama`, **db** = `internal/db`,
**n** = `internal/notify`, **S** = `internal/server`, **w** = `web`.
**NEW** = written by this sweep (§5). Mutation ledgers: **①** the first
run, **②** the re-run, **③** the final run (§6).

| # | Scenario (requirement) | The pinning test(s) | The mutation | Red evidence |
| --- | --- | --- | --- | --- |
| S1 | The family adapter answers a name with no exact owner (registry adapter + resolver) | t `TestJSRegistryPrefixOwnerSlot` | `detector.go` ownerOf: the family fall-through disabled | ① RED `TestJSRegistryPrefixOwnerSlot` |
| S2 | The row id is the identity everywhere | t `TestJSRowIDIsTheIdentityEndToEnd`; **NEW** t `TestJSBreakerIsKeyedByTheRowNotTheAdapter` (the breaker key at the PRODUCTION record site); t `TestHostHashLaws` | `jsrun.go` breakerRecord keyed by `JSAdapterID` | ① STAYED-GREEN on the named test (it opens the circuit BY HAND — the gap) → **② RED** on the new oracle |
| S3 | Resolution follows the result's chain only | t `TestJSResolverFollowsTheResultChain` | `jsdetector.go` js:p. resolves `scope.org`, not the project | ① RED |
| S4 | Slug reuse never matches old facts | db `TestJSDetectorKey` (the freed key → a NEW row id); t `TestJSGenerationTag` (the tag embeds the row id → the hash moves) | `host_hash.go` the tag drops `detectorID` | ① RED `TestHostHashLaws` + `TestJSGenerationTag` |
| S5 | Generations are immutable and audited | db `TestJSDetectorGenerationsImmutable`, `…SurfaceIsImmutable`, `TestUpgrade00059DownRoundTrip`, `…PostgresTwin`; t `TestJSDetectorServiceDraftAndDelete`, `…Activate` (who/when on the trail) | the sqlite trigger's column list loses `code` | ① RED `TestJSDetectorGenerationsImmutable` |
| S6 | Activation re-keys without a config change | t `TestJSSeedMarkerActivationInvalidationAndChunkPin` | `seed_job.go` the marker's fpGen leg always current | ① RED |
| S7 | A chunk never mixes generations | the same test's chunk-pin assertions (the pass records the tag it ran under; the next pass re-pins) | shares S6's oracle and mutation | ① RED (with S6) |
| S8 | One org's breach does not park another org's results | t `TestJSConsumerSplitOneOrgsBreachLeavesTheOtherHealthy` | `consumer.go` the (project, generation) split collapsed onto the first project | ① RED |
| S9 | The filtered author gets a blind 403 | t `TestJSAuthorshipBlind403`; S `TestJSDetectorContractIT` / blind 403 | `jsacl.go` the refusal loses the tier's requirement | ① RED `TestJSAuthorshipBlind403` |
| S10 | Stale authorship fails at activation | t `TestJSAuthorshipStaleRecheckFailsAtActivation`, `TestJSDetectorServiceActivate` (the stale case); S IT / stale authorship at activation | `jsdetector_service.go` the recorded re-check's refusal skipped | ① STAYED-GREEN, **② STAYED-GREEN on the IT** — §6: the write gate refuses the same drift first; the OUTCOME is pinned |
| S11 | The cross-org 400 at save time | t `TestJSPolicySaveHookGrammarAndResolution`, `…IsTableBasedNotRuntimeBased`; S `TestJSPolicySaveHookMounts` | `fpolicy.go` the table resolution skipped | ① RED both triage tests |
| S12 | The plane grammar enforces | t `TestJSPolicySaveHookGrammarAndResolution`, `TestJSDetectorsBootPlaneGrammar`; S `TestJSPolicySaveHookMounts` | `fpolicy.go` the tier grammar skipped | ① RED |
| S13 | Switch off with no live row → unregistered | t `TestParkClassifierDeterministicCauses`, `TestJSDetectorsOffIsHonestAboutTheCause` (row gone, switch off) | `park.go` the arm stops asking the resolver (a no-row name reads kill_switch_off) | ①+② my mutation did not compile (`st` unused / uint8) → **③ RED** both |
| S14 | Off is honest about the cause | t `TestJSDetectorsOffIsHonestAboutTheCause` | `park.go` the cause spelled `unregistered` | ① RED |
| S15 | Authoring answers 409, reading answers 200 | S `TestJSDetectorKillSwitch`, `TestJSDetectorUnwiredFallback` | the handler's write gate removed (STAYED-GREEN: the DOMAIN refuses the write too — `ErrRuntimeOff`); **② the outcome**: the 409 becomes a 503 | ② RED `TestJSDetectorKillSwitch` |
| S16 | The parse test catches a drifted build | s `TestVendoredWasmImportSectionWithinAllowlist`, `TestParseWasmImportsDrift`, `TestVendoredWasmChecksumPins` | `engine/quickjs-ng.wasm.sha256`: the pin's first hex flipped | ① RED `TestVendoredWasmChecksumPins` ("drifted from its pin") |
| S17 | The constants hold | **N/A on goja** (no wasm module boots in production — the WASI surface does not exist); the defence-in-depth layer it stands for is s `TestDeterminismLayersStandAlone`'s ENGINE-layer half (the constant clock + seeded random under the JS throws) | `purity.go` the engine layer's clock reads `time.Now()` | ① RED `TestDeterminismLayersStandAlone` |
| S18 | One slow result does not sink the batch | s `TestOneSlowResultIsolation`; t `TestJSConsumerSplit…` (the breach counts once, the healthy store) | `engine.go` KeyBatch stops on the first breach | ① RED (499 → not-run) |
| S19 | The preview queue yields to production | s `TestPoolPriorityConsumerAboveSeedAbovePreview`, `TestSlotBudgetStartsWhenTheSlotIsEntered`, `TestPreviewRateLimitIsOnePerOrg`; S IT / preview 422 and 429 | `pool.go` the lane order reversed | ① RED |
| S20 | The OOM is a JS exception, not a wasm fault | **the goja form**: s `TestPoolMemoryLimitEndsTheAllocatingChild`, `TestBreachClassifiesEveryMemoryRefusal`; srv `TestSrvSandboxWorkerEndsUnderItsLimits`; **NEW** srv `TestSrvSandboxWorkerAdversarialList`/repeat(1e9). The wazero ceilings (JS_SetMemoryLimit under WithMemoryLimitPages, the stack ordering) are N/A — no wazero in production | `child.go` the memory refusal no longer classified | ① RED `TestBreachClassifiesEveryMemoryRefusal` |
| S21 | The floor holds | **the decision record**: design.md's THE SPIKE RECORD (the floor was MISSED — this branch is counterfactual); what the shipped engine pins: s `TestEngineVersionMatchesModuleGraph` | `doc.go` the goja pin drifts from the module graph | ① STAYED-GREEN (my mutation touched the `.rtN` suffix, which the oracle deliberately does not pin) → **② RED** |
| S22 | The floor is missed | **NEW** s `TestWazeroStaysOutOfTheRootModule` (wazero ∉ the root go.mod; both arms stay in the bench module) + the record | not run: a `require` of an unimported module fails the build before the oracle (missing go.sum) — the wrong red | the pin is a two-line read; recorded, not proven by mutation |
| S23 | Each layer's oracle stands alone | s `TestDeterminismLayersStandAlone`, `TestClockAndRandomThrow` | `purity.go` `Math.random` no longer throws | ① RED `TestClockAndRandomThrow` |
| S24 | The shuffled preview rejects batch-position leaks | s `TestShuffledSecondPassAgrees`; t `TestJSDetectorServicePreviewTwoPasses`, `…PreviewVerdict`; S IT / preview 422 and 429; **NEW** srv …/the shuffled batch keys identically | `jsdetector_service.go` the verdict ignores a mismatch | ① RED `TestJSDetectorServicePreviewVerdict` |
| S25 | The preview answers the author's question | t `TestJSDetectorServicePreviewTwoPasses`, `…PreviewVerdict`; S IT / preview 422 and 429 (the 429 LITERAL); w `jsDetectorsApi.spec.ts` (the 429 shape) | ① `errors.go`'s constant renamed — STAYED-GREEN (the test reads the constant symbolically; the wire code is a literal in `routes_detectors.go:317`) → **③ that literal** | ③ RED `TestJSDetectorContractIT/preview_422_and_429` |
| S26 | Activation is audited and announced | t `TestJSDetectorServiceActivate` (the audit row, the outbox event), `…ReseedCountIsTheRowsReach` (the seed obligation); n `TestDetectorGenerationActivated{IsSubscribable,Routes,DigestKeepsOrgStamp}`; S `TestOrgGovernanceNotifyAudience`; IT lifecycle | the outbox event's type emptied | ① RED `TestJSDetectorServiceActivate` |
| S27 | Code renders as text, never as script | w `torCodeEditor.spec.ts` (the markup payload as text; no eval path in the primitive); **NEW** w `jsDetectorsUntrusted.spec.ts` (the six detector components scanned; server strings as text; the save round-trip); **NEW** S `TestJSDetectorAuthoringShellCSPForbidsEval`; S `TestSecurityHeadersCSPStaysPerPlane`; w `jsDetectorsEditor.spec.ts` (the bytes go verbatim), `jsDetectorsApi.spec.ts` (the stored bytes) | a) `TorCodeEditor.vue` grows a `v-html`; b) the CSP `/` serves is widened with `'unsafe-eval'` (① the base constant — not what `/` serves → **② `uiCSPWith`**) | a) ① RED (two cases); b) ② RED |
| S28 | The tier's author sees the tier's detectors | t `TestJSDetectorServiceReadsScoped`; w `jsDetectorsSection.spec.ts` (the capabilities gate, the tier picker); S IT / scope floor and the authorship ladder. The screenshots are process evidence (task 10, `1c04a93a`) | `jsdetector_service.go` List drops the caps filter | ① RED `TestJSDetectorServiceReadsScoped` |

### The matrix run (the named tests, per package — all green)

| Package | `-run` | top-level PASS | FAIL | SKIP | wall |
| --- | --- | --- | --- | --- | --- |
| srv | `TestSrvSandboxWorker(IsTheReExecdChild\|EndsUnderItsLimits\|AdversarialList\|TakesNoArguments)` | 4 | 0 | 0 | 4.0s |
| ao | `TestShippedBinaryOwnsTheSandboxWorkerArm` (the working tree's WIP version) | 1 | 0 | 0 | 4.9s |
| s | `.` (the whole package) | 71 | 0 | 0 | 30.4s |
| port | `.` | 3 | 0 | 0 | 1.0s |
| t | `JS\|Park(Classifier\|Transient)\|AsyncSelectionStampLawJSNames\|TestBreaker\|TestDetectorCapThreeSurfaces\|TestHostHashLaws\|TestSeamBoundaryRequestShape\|TestParkSweepRecoversAndBounds` | 42 | 0 | 0 | 244.7s |
| S | `TestJSDetector\|TestOrgGovernanceNotifyAudience\|TestJSPolicySaveHookMounts\|TestOpenAPI(Golden\|TableMatchesMountedRoutes)\|TestSecurityHeadersCSPStaysPerPlane` | 9 | 0 | 0 | 76.8s |
| db | `TestUpgrade00059\|TestJSDetector` | 7 | 0 | 0 | 36.6s |
| n | `TestDetectorGenerationActivated` | 3 | 0 | 0 | 11.9s |
| w | `jsDetectors{Api,Copy,Editor,Section,Untrusted}.spec.ts`, `torCodeEditor.spec.ts`, `designSystemLaw.spec.ts` | 7 files, 278 tests | 0 | 1 | 1.9s |

**140 Go tests + 278 web tests, 0 failures.**

## 3. THE ADVERSARIAL LIST — on the REAL static binary

`cmd/testorama-srv/sandbox_worker_adversarial_test.go` (**NEW**): the
arm the release ships — `sandboxBinary(t)`: the static (CGO_ENABLED=0)
testo-server, `-trimpath -ldflags="-s -w"`, the recipe's own overlay and
tags — re-exec'd as the sandbox-worker child under its kernel limits
(the pool refuses a greeting without them, so an answer IS proof the
limits are in force). One pool, default step/stack/regex budgets, the
clocks widened so each item is ended by ITS budget (a clock ending a
step loop is the wrong budget answering).

| Item | The script | Ended by | Result (shipped binary) |
| --- | --- | --- | --- |
| infinite loop | `for(;;){}`, `while(true){}`, `do{}while(true)` | the step budget (1,000,000 steps spent) | `step_budget` breach ×3 — 0.15s |
| deep recursion | `function f(){return f()}` | the call-stack limit (5,000) | `stack_overflow` breach |
| repeat(1e9) | `'x'.repeat(1e9)` | RLIMIT_AS (1920 MiB): the runtime dies inside it | `memory` breach, the second result `not_run`, ONE death, no kill — **the worker died in 6 ms**; a fresh child answered the next job |
| catastrophic regex | `/(a+)+$/.test('a'×40+'b')` | regexp2's MatchTimeout (20 ms) | `regex_timeout` breach in 0.22s; the lawful alternation answered under the same timeout |
| oversized output | `'x'.repeat(100000)`; 512; 513 | the key cap (512 bytes) | `key_too_long` SCRIPT ERROR (never a breach) ×2; 512 lawful; 513 refused |
| the clock / randomness (the JS layer) | `Date.now`, `new Date`, `Math.random`, `performance.now`, `Intl`, `WeakRef`, an error's `.stack`, `eval` | the determinism layer; `eval` the codegen layer | `determinism` ×7, `codegen` ×1 — script errors, never breaches |
| shuffled-batch determinism | the reference detector over the 200 golden results, then SHUFFLED (PCG seed 11) and RE-CHUNKED in 37s | — | every result its golden key in both passes (0.13s); no key on the answer wire has a hash's shape |
| the WASI constants | — | — | **N/A on goja** — recorded: no wasm module boots in production; the layer's stand-in is `TestDeterminismLayersStandAlone`'s engine-layer half (mutation-proven, S17) |
| cross-org resolution 400 | S IT / the project plane; t `…IsTableBasedNotRuntimeBased` | — | green (§2 S11) |
| filtered-author 403 | S IT / blind 403; t `TestJSAuthorshipBlind403` | — | green (S9) |
| kill-switch-off → immediate fallback | t `TestJSDetectorsOffIsHonestAboutTheCause`: no park row, the queue row under the declared fallback, the mint born `match_source='fallback'`, no pool built | — | green (S14) |

The same list on the fixture worker under `-race` (s
`worker_test.go`, the matrix): repeat(1e9) kills the worker in 10.3 ms;
the 150 MB lawful string lives on a WARM child (329 ms wall) under the
1920 MiB ceiling; the kernel's RLIMIT_CPU ends the native spin in 1.96 s
(`cpu` breach); the slot budget starts on entry (waited 405 ms for the
slot, then 4.7 ms in it).

## 4. THE SUBSTRATE REGRESSION

| The law | The oracle | Result |
| --- | --- | --- |
| **the park causes**: the four deterministic (`kill_switch_off`, `breaker_disabled`, `unregistered`, `gated_off`) resolve the declared fallback IMMEDIATELY, never a park row; the three transient (`producer_down`, `timeout`, `no_fact_yet`) park | t `TestParkClassifierDeterministicCauses` (each arm on the classification), `TestParkTransientCausesAndLadder`, `TestParkTransientParksAndDeterministicFallsBackInstantly` (the attach path end to end: no park row / the row with its cause; the mint born `match_source='fallback'`) | green; mutations S13, S14 RED |
| **breaker → fallback** | t `TestJSRowIDIsTheIdentityEndToEnd` (A's open circuit: `breaker_disabled`/deterministic, not called, no fact, NO park row; B healthy), `TestBreakerTripResetAudit`, `TestBreakerOutcomeKinds` | green; S2 (new oracle) RED |
| **the cap** | t `TestDetectorCapThreeSurfaces` (the per-result fact cap: the policy 400, the truncate-with-log, the stored count); the park sweep's ≤3 attempts / 24h reap: `TestParkSweepRecoversAndBounds`; the key cap 512 / input 16 KiB / code 64 KiB: s `TestOutputCapAndReturnTypes`, `TestInputCap`, `TestCompileErrors` | green |
| **the host-hash boundary** — the sandbox never sees a hash input | **NEW** s `TestTheJobWireCarriesInputsNotHashes`: the bytes the parent writes, parsed the child's way — ONE header + N records, each record IS its input byte for byte, nothing after them, NO sha256-shaped run on the request wire; the answer frames carry READABLE keys. **NEW** t `TestTheSandboxNeverSeesAHashInSource`: the package's production `script.Job{}` literals are exactly two (jsrun.go, jsdetector_service.go), each `Inputs` a plain identifier never naming a hash; `HostHashKey` is called from exactly one production file — facts.go, the store. **NEW** t `TestTheSandboxNeverSeesAHashAtRuntime`: the jobs the consumer sends carry the adapter's rendering (parses back as `jsResultInput`), no hash-shaped run; the stored hash = `HostHashKey(…, <the readable key>)` and appears in no input. The seam-level pin that predates this sweep: t `TestSeamBoundaryRequestShape`, `TestHostHashLaws` | green; S2/S4 RED |

## 5. THE NEW TESTS THIS SWEEP WROTE (tests and the record only — no app code)

| File | Pins | Why it was a gap |
| --- | --- | --- |
| `cmd/testorama-srv/sandbox_worker_adversarial_test.go` | the adversarial list on the shipped static binary (§3) | the list ran in-process and on the fixture worker; never on the binary an operator runs, in the link flavor the limits were sized for |
| `internal/script/wire_boundary_test.go` | the host-hash boundary on the wire | no oracle read the bytes the parent writes |
| `internal/script/go_mod_pin_test.go` | wazero ∉ the root module; goja + regexp2 ∈; both arms in the bench module | the spike's decision had no pin |
| `internal/triage/jshash_boundary_test.go` | the source scan + the consumer's runtime capture (§4) | the boundary was pinned at the plugin-hook seam only |
| `internal/triage/jsbreaker_key_test.go` | the breaker key at the PRODUCTION record site | FOUND by mutation S2: the named oracle opened the circuit by hand |
| `internal/server/it_detectors_csp_internal_test.go` | the shell `/` serves `script-src` EXACTLY `'self'` (no `'unsafe-eval'`, no `'unsafe-inline'`, no foreign origin); `style-src` keeps `'unsafe-inline'` | the existing header pin asserts `'self'` is PRESENT — green beside a widening |
| `web/tests/jsDetectorsUntrusted.spec.ts` | the six detector components hold no eval / `Function` / `v-html` / `innerHTML=`; server strings carrying markup (a sample key, the first error's sentence, a stored draft) render as text, nothing injected, nothing runs; the bytes save back verbatim | the primitive had its pin; the surface around it had none |

## 6. THE MUTATION PROOFS

**36 applications, every target restored byte-identical.** The house
pattern: the target clean against HEAD first (`git diff --quiet`) — the
two pre-existing modifications were never targets; the anchor occurring
exactly once; the named oracle run alone (`just testf` / vitest); RED
counted only when the run fails AND a `--- FAIL` names the oracle; then
`git checkout -- <file>` and `git diff --quiet` again. A compile error is
the WRONG red and is recorded as such.

| Run | RED | RED, wrong reason (my mutation did not compile) | STAYED-GREEN | Restored |
| --- | --- | --- | --- | --- | --- |
| ① the first 27 | 20 | 1 (S13: `st` unused) | 6 (S2, S10, S15, S21, S25, S27b) | 27/27 |
| ② the re-runs 7 | 4 (R2, R15, R21, R27b) | 1 (R13: `st` is uint8) | 2 (R10, R25) | 7/7 |
| ③ the final 2 | 2 (R13b, R25b) | 0 | 0 | 2/2 |

**What the STAYED-GREENs taught — each is a finding about an oracle or
about the mutation, recorded honestly:**

- **S2 — a REAL oracle gap, closed.** Keying the production breaker by
  the adapter's registry id left `TestJSRowIDIsTheIdentityEndToEnd`
  green: the test opens org A's circuit BY HAND under the row id, then
  reads it back; the production record site was unobserved. The sibling
  S8 test would have caught it, but the scenario's own oracle did not.
  `TestJSBreakerIsKeyedByTheRowNotTheAdapter` now drives a real run and
  reads the breaker map: exactly the two rows' keys, the adapter's id
  never among them — R2 RED.
- **S10 — defence in depth, not a gap.** Skipping the recorded
  re-check's refusal left BOTH the service test and the end-to-end IT
  green: `Activate` begins with `jsWriteGate` → `jsAuthorable`, which
  refuses the drifted author with the same 403 BEFORE the recorded
  re-check runs. Two equivalent layers at the same moment; the OUTCOME
  the spec asks for (the 403 shape, the draft stays a draft, the refusal
  audited) holds through the gate, and the re-check's GRANTED leg is
  pinned on the row (`acl_recheck_json`, `TestJSDetectorServiceActivate`).
  Reported as an observation: the recorded re-check's own refusal branch
  is unreachable by construction while the gate stands.
- **S15 — two gates, one outcome.** Removing the handler's write gate
  left the 409s: the DOMAIN refuses the write itself (`ErrRuntimeOff`,
  mapped at `routes_detectors.go:321`). The outcome-level mutation (the
  409 → 503) is RED.
- **S21, S25, S27b — my mutations hit the wrong layer**, and the re-runs
  found the right one: the `.rtN` suffix is a deliberate marker the
  oracle does not pin (the goja commit is — R21); the 429's wire code is
  a literal at `routes_detectors.go:317`, not the script constant the
  pool test reads symbolically (R25b); `/` serves `uiCSPWith`'s
  rendering, not the base constant (R27b).
- **S13 — two compile errors of mine** (an unused `st`, then a uint8
  compared with a string) before the uint8-safe form went RED.

## 7. `just check`

**Run A — the committed tree (the lane-master's catchup rule).**
`git archive HEAD` → `just check`: **RED, PRE-EXISTING** — recipe
`lint` fails (golangci-lint typecheck) on exactly §1's errors; `check`
exit 1. No test ran. Attribution: the missed `port.go` (1c04a93a),
before this lane; nothing this sweep added is in that tree.

**Run B — HEAD + `port.go` (the fix round's tree) + this sweep's seven
test files.** `git archive HEAD`, the working tree's `port.go` copied
over (byte-identical), the seven new files copied in, `pnpm install
--frozen-lockfile` in `web/`, then `just check` (fmt → lint → the Tier-2
race battery with coverage → sdk → the server battery → web vitest →
build → thin → skill links).

**Run B — RED, none of it this sweep's.** `just check` stopped at
`_test-tier2` (exit 1; the non-server step alone took 28 min); the sdk,
the server battery, web vitest, build and thin did not run. 47 packages
green; 11 marked FAIL. The attribution is PROVEN by an isolated A/B on
the Run B tree with the sweep's seven files REMOVED (the machine quiet,
load 1.1):

- **PRE-EXISTING, DETERMINISTIC — `TestSrvSizeBudget`:** the srv binary
  is **49.65 MB against a 47 MB budget** — red in isolation WITHOUT the
  sweep's files (test files are not linked; this is HEAD's binary, carrying
  goja's footprint — the spike record predicted +6.55 MB release).
  REPORTED for a fix round: bump the budget deliberately or shrink the
  binary — the owner's call.
- **LOAD-INDUCED — green in isolation, without the sweep's files:** the
  default-clock sandbox/engine pins — srv `TestSrvSandboxWorkerIsTheReExecdChild`
  ("128 of 200 … slot budget is spent"), `…WarmSoak` (`cpu_limit`), the
  e2e `TestShippedBinaryOwnsTheSandboxWorkerArm` ("170 of 200 … slot
  budget is spent"); internal/script ×11 (`TestEngineMatchesSpikeGojaGolden`,
  `TestShuffledSecondPassAgrees`, `TestOneSlowResultIsolation` ("want
  step_budget, got result_wall"), `TestStackOracle/via_map`,
  `TestPoolAnswersTheSpikeGoldenThroughChildren`,
  `TestPoolMemoryLimitEndsTheAllocatingChild`, `TestPoolKeepsAWarmChildPerSlot`,
  `TestPoolWarmSoakHoldsItsHeadroom`, `…InACgoBuild`,
  `TestPoolSlotOverrunIsNeverACancel`, `TestPoolParentWinsTheDeadlineRace`)
  — every one a clock signature ("slot budget is spent", "result_wall",
  a lawful pattern at `regex_timeout`); internal/live
  `TestLeaseRefreshDelaysTimeoutFinish` (a 54 s window). The matrix ran
  each green in isolation WITH the sweep's files (script 71/71, srv 4/4,
  e2e 1/1); the A/B re-ran the headline nine green WITHOUT them.
- **PACKAGE TIMEOUTS — `panic: test timed out after 20m0s`** in auth, db,
  ingest, metrics, ops, query and triage: the battery's `-timeout 20m`
  met under starvation (load average 12.89 on 20 cores over the run; the
  all-in-one e2e's 389 s full-binary build; ~45 race-instrumented packages
  concurrently; docker testcontainers). The test each package was RUNNING
  at its timeout, read from the dump: `TestRSJWTValidationMatrix`,
  `TestDefectsAttachCostSQLite`, `TestSyncPinnedCaseNotOverwritten`,
  `TestVisibilityGate`, `TestGCResultRowsOfLiveTestRunSurvive`,
  `TestCaseHistoryPropsProjectScoped`, `TestHungPluginFallsBackToBuiltin`
  (the plugin-hook machinery) — none a JS-detector test, none a sweep test.
- **PRE-EXISTING, TEST-ONLY — `TestE2ECIUploadLive`** (cmd/testorama, the
  CI-upload lane — outside this change): a 20 s wall condition missed under
  load, AND "race detected": the harness's own `t.Cleanup`
  (e2e_test.go:355) and a helper (:358) both call `exec.Cmd.Wait` on ONE
  `*exec.Cmd` (exec.go:940 vs :948). REPORTED for its own lane
  (`~/.tmp-ci/sweep/08-datarace-e2eciuploadlive.txt`).
- **THE SWEEP'S ADDITIONS:** no `--- FAIL` line names a sweep test; the
  adversarial list PASSED on the shipped binary under the battery's full
  load; every sweep test is green in isolation (§2).

**What would make Run B green is not in this sweep's gift:** land
`port.go` (§1); rule on the srv size budget; give the default-clock
sandbox pins the widened clocks their sibling soaks already carry (or
bound the battery's package parallelism); rerun on a quiet host.

## 8. BLOCKED / N/A — with the why

Nothing is BLOCKED. N/A on the shipped engine, each with its recorded
stand-in: the WASI constants (S17 — goja; the engine-layer constants are
mutation-proven); the wazero memory/stack ceilings (S20 — the address-
space bound, the classified death and the fresh child after are pinned
on the shipped binary); "the floor holds" (S21 — the floor was MISSED;
the counterfactual's surviving law, the engine pin, is mutation-proven);
S22's mutation (a go.mod require fails the build before the oracle).

## 9. For the master

**Files touched (the pathspec — tests and this record only):**
`cmd/testorama-srv/sandbox_worker_adversarial_test.go`,
`internal/script/wire_boundary_test.go`,
`internal/script/go_mod_pin_test.go`,
`internal/triage/jshash_boundary_test.go`,
`internal/triage/jsbreaker_key_test.go`,
`internal/server/it_detectors_csp_internal_test.go`,
`web/tests/jsDetectorsUntrusted.spec.ts`,
`openspec/changes/add-js-detector-runtime/oracle-sweep.md` (this file).

**Landing order:** `internal/jsdetector/port.go` FIRST (§1 — nothing
builds without it), then the sweep's files. The e2e pin's WIP
(`cmd/testorama/sandbox_worker_e2e_test.go`) is the master's call.

**Zone notes:** no app code was changed by this lane; the mutations were
applied and restored inside the run (verified per file). The new
`internal/server` test is in the INTERNAL package
(`it_detectors_csp_internal_test.go`, the repo's `_internal_test.go`
convention) because the header harness `headerEnv` lives there.
