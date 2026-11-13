# Drop table: fix-unit-trim

Owner ruling "1a, do unit drops": drop ONLY non-server unit tests whose
EVERY assertion an internal/server IT already pins end-to-end; a unit
test pinning anything no IT pins stays. Pure-function locality (parser
edge cases, rsql grammar, key derivation, compression round-trips,
digest/transition tables, clock/lease tables) is a feature — kept
wholesale.

Method: enumerate every non-server test file (~280 files, ~1800 funcs),
map to the IT exercising the same production code path, compare
assertion-by-assertion. Subsumption judged at invariant level: each
assertion's invariant must be pinned by an IT driving the same path;
fixture-shape differences do not rescue a drop when the code path
differs (e.g. the legacy-report parse leg kept TestIdempotent…).

## Dropped (17 funcs, 6 files; helpers doXFF/cookieLaneEnv removed with them)

| Package | before → after | Dropped test | Subsuming IT(s) |
|---|---|---|---|
| internal/auth | 133 → 121 | TestMiddlewareNoneModePassthrough | TestAuthModesIntegration (none-mode POST 200, keys API 503) |
| internal/auth | 〃 | TestMiddlewareAdminTokenAllScopes | TestKeyLifecycleAndAudit + every admin-token IT leg (admin principal crosses project/admin/settings planes) |
| internal/auth | 〃 | TestMiddlewareKeyHappyPath | TestCrossProjectNoLeakIntegration (own-project 200) + upload ITs (write lane) |
| internal/auth | 〃 | TestMiddleware404NoLeakCrossProject | TestCrossProjectNoLeakIntegration (foreign≡nonexistent 404 project-not-found, own 200; "does not exist" text in it_documents/it_run_artifacts) |
| internal/auth | 〃 | TestMiddlewareUploadStatusProjectResolution | TestCrossProjectUploadsAndFileRefsNoLeakIntegration (it_auth_pen: foreign AND unknown batch → identical 404 batch-not-found; own batch 200) |
| internal/auth | 〃 | TestMiddlewareEventsTopicIsolation | TestEventsTestRunTopicLeakIntegration + TestSSEScopedStreamDeliversNoForeignFramesIntegration + TestSSEStarShapesAllowedForUnrestrictedPrincipalsIntegration |
| internal/auth | 〃 | TestMiddlewareQueryStringKeyRejected | TestQueryStringKeyRejectedIntegration (+ error code "key-in-query-string" in it_security_deny_audit) |
| internal/auth | 〃 | TestMiddlewarePublicHealthAndUnknownPaths | TestHealth + it_ui_test unknown-API-path 404 JSON + it_version_test `/api/v1/nope` |
| internal/auth | 〃 | TestMiddlewareIPRateTrustedProxySeparateBuckets | TestTrustedProxiesHotReloadLimiterFollows phase 1 (per-forwarded-client buckets, neighbor unaffected) |
| internal/auth | 〃 | TestMiddlewareIPRateUntrustedForwardedIgnored | TestTrustedProxiesHotReloadLimiterFollows phase 0 (spoofed XFF shares the peer bucket) |
| internal/auth | 〃 | TestNewSessionCookieAttributes | TestSecurityCookieDeliveryAndAttributes (full __Host- attribute law over real login) |
| internal/auth | 〃 | TestCookieLaneMiddleware | TestSecurityCookieMiddlewareAcceptance (cookie GET 200 + principal, invalid-header-beats-valid-cookie 401, PAT-shaped cookie 401) |
| internal/live | 23 → 22 | TestSubscribeExplicitTopicsStayScoped | TestSSETopicFiltering (foreign testRun frames don't leak, own arrive) + TestSSEScopedStreamDeliversNoForeignFramesIntegration (project-stream isolation) |
| internal/notify | 30 → 29 | TestRouterImmediateDelivery | TestNotifyEmailEndToEnd (exactly-1 mail with predicate filter, recipient, "(immediate)", notify.sent audit, cursor sequential = no re-delivery) |
| internal/ingest | 127 → 125 | TestImplicitBatchFinishKeepsExecutorAndFileProps | TestUploadExecutorHeaderImplicitFinish (both prop lanes at implicit finish) + finish_reason implicit-batch pinned via assertRunLifecycle in TestRemoteImportIdentitySameURLConvergence |
| internal/ingest | 〃 | TestLeaseCarryingBatchSuppressesImplicitFinish | TestLeaseCarryingBatchStaysLive (lease batch live, headerless-on-warm live, cold → implicit-batch finish; uploading/leaseRefreshedAt wire fields) |
| internal/importfmt | 134 → 133 | TestReportImportVerdictAtModelLayer | Retry-chain counts+flaky pinned by TestBatchUploadIdempotencyAndImplicitFinish & TestPerResultLaneRetryAcrossRequests (it_test.go); broken counter by TestJUnitUploadPropertiesAndStatuses; verdict-failed by verdict ITs; executor→job#buildOrder by TestRemoteImportIdentityExecutorDerived |

## Kept — near-misses with the un-subsumed leg that saved them (selection)

- auth TestMiddleware401MissingAndInvalid: invalid≡missing BODY equality (no-leak) + WWW-Authenticate leg not IT-pinned.
- auth TestMiddleware403NamesMissingScope: the /filters→filters:write route-scope mapping not IT-pinned (ITs pin results:write/keys:read).
- auth TestMiddlewareRateLimited429 / TestMiddlewareUserPrincipalRateLimited429: key-lane Retry-After + admin-exempt legs not IT-pinned.
- auth TestMiddlewareSingleAdminAnonymousRead: anonymous-read OFF (opt-out) leg not IT-pinned.
- auth sessions: delivery-stamp column law, bearer idle timeout/boundary (30-min window, row reaping), legacy-cookie never read, exact-host origin table — no IT reach.
- ingest executor_props: TestCreatePinsExecutorPropsAtCreation (re-create first-value law), TestExplicitFinishDoesNotDuplicate (report.url row-count leg), TestBatchExecutorAttachesMidRun / TestWrapperExecutorBeatsEarlierFileProps (wrapper-claims-key precedence), TestBatchExecutorInvalidJSONRejected (CREATE-lane bad-executor — only the header lane is IT-pinned).
- ingest lease: LeaseWarm clock table (pure), grace default/alignment, cold-lease re-warm-on-resume leg, refresh refusal shapes.
- ingest hide: audit before/after counter payloads, unhide re-derives, run-freeze boundary, case-resurrect audit — unpinned.
- importfmt TestIdempotentDoubleImportModelLayer: report-LEGACY fixture leg — no IT imports a legacy report twice (distinct parse→identity path).
- live: star-mixed/star-only subscription semantics (no IT subscribes with "*"), empty-parts normalization; lease column law + deterministic claim race; finisher prop preservation (documented service-pin home); volume watcher suite (no IT); bridge DDL-degrade; replay-hidden filter.
- notify: predicate+mute skip (mute leg), digest folding/day-boundary/quiet hours (clock-driven), transport-error cursor hold + partial fan-out duplicate, terminal-drop vs refuse, visibility gates (injected Visible), case-comment routing, store cursor/tail/matching/digest-bucket internals.
- query/hiding: facets/properties/suggest/case-history/tree drop laws beyond the hiding ITs' list/detail/report/dashboard legs.
- Everything in: ops (gc/retention/quota/usage internals — IT pins only roles+status fields), db (migration/SQL laws), storage (fs shard/zstd/s3), metrics (dims-filter edges, pure parse), tracker (plane loop semantics, milestone-sync, stub-client laws), triage (consumer poison/backoff/stamp concurrency), snapshot (security corpus, section laws), obs, mcp (client caps), case (tiebreak/rle pentests), plugin (host mechanics), reports synthesize, model, orgs row edges, config, commands/CLI, tui, importfmt parsers, ids/units/version/apiversion/vcs/template/netguard/dogfood/offline — pure-function or no IT reachability.

## Gate results

- `just testf 'Test'` (race) on all 5 touched packages: ok (live 117s, notify 105s, auth 548s, ingest 287s, importfmt 81s).
- `just test`: Go unit suites + server smoke green; web vitest fails PRE-EXISTING (3 specs: primitives trailing-slash, defectsDetailV2 tiered-confirm toast, defectsWorkflows #2 merge toast) — red on the untouched baseline before any drop, out of this lane's zone (no web/ changes permitted).
- Coverage bar: see lane report (`just check` run, Tier-2 line).
