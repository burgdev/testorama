/**
 * The styleguide fixtures (add-design-system S2, DESIGN.md §4.1):
 * PURE, FROZEN data — no API, no store. ULIDs follow the wire format
 * (§3.1: Crockford-base32 ULID bodies for the `run_`… kinds, 24-hex
 * c-hash bodies for cases); one of each state, long names and empty
 * values ride along so every primitive state renders deterministically
 * — that determinism is what the visual suite (§8.4) and the 60fps
 * probe (§6.5) are built on.
 *
 * TIME IS FIXED through `FIXED_NOW` (relTime's injectable `now`):
 * every relative stamp in the styleguide reads the same frozen delta
 * on every render, on every machine.
 *
 * THE FIXTURE CARD REGISTRY (§4.1): StyleguideView provides
 * `ENTITY_CARDS` with stub cards fed by these fixtures, plus LATENCY
 * and FAILURE toggles (`?sg-card-lat=`, `?sg-card=fail`) that show the
 * loading skeleton and the §3.5 failed state. S3's real registry
 * (components/entity/registry.ts, provided in main.ts) replaces it in
 * the app; without ANY provider TorEntityId's card action falls back
 * to copy (§3.5).
 */
import type { EntityKind } from '@/lib/entityId'

/** the frozen clock anchor: 2026-06-01T12:00:00Z */
export const FIXED_NOW = new Date('2026-06-01T12:00:00Z').getTime()

/** one wire-format id per kind (frozen; the last-7 tails are chosen to
 *  be distinct at a glance) */
export const FIXTURE_IDS: Record<EntityKind, string> = {
  run: 'run_01M6VZA2NM02VB4BP69STV7QT7',
  result: 'res_01M6VZA2NM02VB4BP69R2F7FA',
  defect: 'dfc_01M6VZA2NM02VB4BP69DFC39A',
  suggestion: 'sug_01M6VZA2NM02VB4BP69SUG5A1',
  case: '9f2c8e31a77b0d54c4b1d2c3',
  caseRevision: 'crev_01M6VZA2NM02VB4BP69CR3V1N',
  link: 'lnk_01M6VZA2NM02VB4BP69LNK83D',
  detector: 'det_01M6VZA2NM02VB4BP69JS7K3Y2',
}

/** passthrough shapes (§3.3): foreign prefixes, short bodies,
 *  non-ASCII — the "never a fake badge" cases */
export const FIXTURE_FOREIGN_IDS = [
  'not-a-thing',
  'run_short',
  'dfc_01M6ÜnicodeBP69STV7QT7',
  '',
] as const

/** wire states for the glyph tone demo (§3.3 `state`) */
export const FIXTURE_DEFECT_STATES = ['new', 'known', 'fixed', 'verified', 'invalid', 'muted'] as const
export const FIXTURE_RUN_VERDICTS = ['failed', 'broken', 'passed', 'skipped', 'unstable', 'no-results'] as const

/** card bodies (§3.5's per-kind contents): the STUB card data (S2's
 *  FixtureCard — still the body of the Motion and TorPopover section
 *  demos) — long names, empty values and counts ride along so every
 *  card state shows */
export interface FixtureCardData {
  kind: EntityKind
  title: string
  facts: Array<string | number | false>
  openIn: string
}

export const FIXTURE_CARDS: Record<EntityKind, FixtureCardData> = {
  run: {
    kind: 'run',
    title: 'Python demo suite #25',
    facts: ['failed', 412, 398, 12, 2],
    openIn: 'Report',
  },
  result: {
    kind: 'result',
    title: 'test_login_page_renders_the_form',
    facts: ['broken', '1m 04s'],
    openIn: 'Report',
  },
  defect: {
    kind: 'defect',
    title: 'AssertionError: expected 200, got 502 on /api/v1/login',
    facts: ['new', 12, 'api'],
    openIn: 'Defects',
  },
  suggestion: {
    kind: 'suggestion',
    title: 'Similar to 3 known defects in the login suite',
    facts: ['queue', 'login'],
    openIn: 'Defects',
  },
  case: {
    kind: 'case',
    title: 'Login page renders the sign-in form with SSO and password tabs',
    facts: ['flaky', 'ada'],
    openIn: 'Test cases',
  },
  caseRevision: {
    kind: 'caseRevision',
    title: 'Renamed and re-owned',
    facts: ['ada', '2m ago'],
    openIn: 'Test cases',
  },
  link: {
    kind: 'link',
    title: 'issues.example.com',
    facts: ['open', 'ada'],
    openIn: 'Defects',
  },
  detector: {
    kind: 'detector',
    title: 'js:p.flaky-login: timeouts on the login page group together',
    facts: ['active', 'js:p.flaky-login', 'draft pending'],
    openIn: 'Settings',
  },
}

/** the REAL cards' fixture data (§4.1, the opus-review fix round): WIRE-
 *  shaped entities — the shapes the API ships, one per card kind — fed
 *  to components/entity/cards/* through the card contract's `data`
 *  short-circuit (useEntityFetch's provided path: no fetch, no store).
 *  The styleguide binder (cardRegistry.ts) renders the real cards from
 *  these, so the frame, the five cards and the --tor-card-w width rule
 *  have their visual baseline in /_styleguide and the stub can never
 *  drift from the real markup. Timestamps sit in relTime's deep "y"
 *  bucket (Nov 2023 → "2y ago"), stable until Nov 2027 — the coarse
 *  bucket never flaps between shots.
 *  result/caseRevision are absent: they have no card (EntityCardKind
 *  is the allowed set); their ids above still serve the none/copy
 *  demos. */
export const FIXTURE_CARD_ENTITIES = {
  defect: {
    id: FIXTURE_IDS.defect,
    projectId: 'demo',
    title: 'AssertionError: expected 200, got 502 on /api/v1/login',
    state: 'new',
    category: 'api',
    createdBy: 'ada',
    createdAt: 1_700_000_000_000,
    updatedAt: 1_700_000_060_000,
    occurrences: 12,
  },
  run: {
    id: FIXTURE_IDS.run,
    projectId: 'demo',
    title: 'Python demo suite #25',
    lifecycle: 'finished',
    verdict: 'failed',
    createdAt: 1_700_000_000_000,
    startedAt: 1_700_000_000_000,
    counters: { total: 412, failed: 398, broken: 12, passed: 2, skipped: 0, unknown: 0, flaky: 2 },
    resultSeq: 412,
  },
  case: {
    id: FIXTURE_IDS.case,
    stableKey: 'login-suite#test_login_page_renders_the_form',
    keyKind: 'name',
    fullName: 'login.page renders the sign-in form with SSO and password tabs',
    firstSeen: 1_690_000_000_000,
    runs: 412,
    flaky: true,
    muted: false,
    currentStatus: 'failed',
    ownerName: 'ada',
  },
  suggestion: {
    id: FIXTURE_IDS.suggestion,
    projectId: 'demo',
    kind: 'fingerprint',
    caseId: FIXTURE_IDS.case,
    resultId: FIXTURE_IDS.result,
    category: 'api',
    state: 'open',
    sampleMessage: 'AssertionError: expected 200, got 502 on /api/v1/login\n    at test_login_page_renders_the_form (suite.py:412)',
    defectId: FIXTURE_IDS.defect,
    occurrences: 3,
    firstSeenAt: 1_700_000_000_000,
    lastSeenAt: 1_700_000_060_000,
  },
  link: {
    id: FIXTURE_IDS.link,
    typeKey: 'issue',
    url: 'https://issues.example.com/PROJ-1',
    tracker: 'github',
    ref: 'example/proj#1',
    title: null,
    state: 'open',
    source: 'manual',
    addedBy: 'ada',
    addedAt: 1_700_000_000_000,
  },
} as const

/** pager fixtures (TorLoadMore) */
export const FIXTURE_PAGER = {
  shown: 120,
  total: 4812,
  shownDone: 4812,
}

/** meta line fixtures (TorMetaLine): present, absent and falsy mixed */
export type MetaItem = string | number | false | null | undefined
export const FIXTURE_META: { full: MetaItem[]; holes: MetaItem[]; empty: MetaItem[]; long: MetaItem[] } = {
  full: ['api', 12, '2m ago'],
  long: ['12 failed', '3 flaky', 'build 1042', 'nightly'],
  holes: [false, 'api', null, 12, undefined, '', '2m ago'],
  empty: [null, undefined, false, ''],
}

/** the empty-note copy (the .tor-empty-note T1 class demo) */
export const FIXTURE_EMPTY_NOTES = ['No links yet', 'Loading…', 'Nothing matches this filter']
