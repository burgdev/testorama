/**
 * stores/prefs.ts (openspec add-settings-redesign §3.3 — the contract):
 * ONE store over ONE registry (lib/prefs/registry.ts). Local-first
 * owner buckets in localStorage; per-key sync through /me/prefs for
 * login sessions only.
 *
 * THE MODEL:
 *  - buckets: `testorama.prefs.v1:<owner>` where owner is `user:<id>`
 *    or `local`; device prefs always live in `testorama.prefs.v1:device`.
 *    Bucket JSON: `{ v: 1, values, pending, syncedAt }`; 64 KiB cap,
 *    projectMap entries dropped LRU-first.
 *  - boot: the device bucket + the LAST KNOWN owner's bucket
 *    (`testorama.prefs.v1.owner` is a pre-auth paint hint only) are
 *    read SYNCHRONOUSLY at module import — theme applies before paint.
 *  - who syncs: only `auth.status === 'user'`. anonymous / principal /
 *    signed-out / unknown are local-only (a bearer key is a credential;
 *    auth=none shares one principal across browsers).
 *  - hydration (§3.3 steps 1–5, exactly): pending wins (pushed, pending
 *    cleared on ack) → server wins → first-sync adopt (server-lacking +
 *    syncedAt unset → push) → after the first sync a server-lacking key
 *    is a DELETION: default returns, nothing re-pushed (a reset on
 *    device A is never resurrected by device B). First sign-in on this
 *    browser seeds the account from the `local` bucket (server-wins for
 *    keys it holds). Unregistered server keys are never touched.
 *  - auth unknown (a non-401 /me failure — offline, 5xx): keep the last
 *    owner's bucket, writes pending, re-probe (never the shared bucket).
 *  - conflicts: per-key last-write-wins at the server; a pending
 *    offline write beats even a newer other-device change (it is this
 *    device's latest intent). No cross-device clocks.
 *  - two tabs: every write RE-READS the bucket before mutating (never a
 *    stale in-memory copy), pending sets MERGE, and the `storage` event
 *    keeps the other tab current. Each tab re-resolves its own owner
 *    when its probe answers and on tor:keychange.
 *  - writes coalesce 400ms into one PUT; a failed PUT marks the keys
 *    pending, keeps the value applied, flips the status line to
 *    "Offline · will sync"; online/visibility retries. Re-read
 *    /me/prefs on visible after 60s and on tor:keychange.
 *  - reset: clears the active bucket whole; signed in, also
 *    DELETE /api/v1/me/prefs (the server reset is TOTAL).
 */
import { computed, watch, type ComputedRef } from 'vue'
import { defineStore } from 'pinia'
import { api } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import { ACCOUNT_PREF_KEYS, PREF_REGISTRY, prefDef, prefValid, type PrefDef } from '@/lib/prefs/registry'

// ── the localStorage shapes (module scope — the boot read must not need pinia) ──

interface Bucket {
  v: 1
  values: Record<string, unknown>
  pending: Record<string, boolean>
  /** unset until this bucket's first completed sync */
  syncedAt?: number
  /** a server reset is OWED (a DELETE that failed offline): every
   *  GET/push replays it first, or the next server-wins read
   *  resurrects the wiped values */
  resetOwed?: boolean
}

const BUCKET_PREFIX = 'testorama.prefs.v1'
/** pre-auth paint hint: the last owner this browser resolved */
const OWNER_POINTER = 'testorama.prefs.v1.owner'
/** the one-time legacy-migration guard */
const MIGRATED_KEY = 'testorama.prefs.v1.migrated'
/** navigation memory (design tie-breaker 3), not a preference: the
 *  per-browser last-project record for start_page = 'last_project' */
export const LAST_PROJECT_KEY = '_lastProject'
/** 64 KiB per bucket; projectMap entries drop LRU-first beyond it */
const BUCKET_CAP_BYTES = 64 * 1024

const DEVICE = 'device'
const LOCAL = 'local'
type Owner = string // 'device' | 'local' | 'user:<id>'

const bucketKey = (owner: Owner) => `${BUCKET_PREFIX}:${owner}`

function lsRead(key: string): string | null {
  try {
    return localStorage.getItem(key)
  } catch {
    return null
  }
}
function lsWrite(key: string, value: string): boolean {
  try {
    localStorage.setItem(key, value)
    return true
  } catch {
    return false // private mode / quota: the in-memory state stands
  }
}
function lsRemove(key: string): void {
  try {
    localStorage.removeItem(key)
  } catch {
    /* nothing to remove */
  }
}

function parseBucket(raw: string | null): Bucket | null {
  if (!raw) return null
  try {
    const b = JSON.parse(raw) as Partial<Bucket>
    if (b.v !== 1 || typeof b.values !== 'object' || b.values === null) return null
    return {
      v: 1,
      values: b.values,
      pending: b.pending ?? {},
      syncedAt: b.syncedAt,
      resetOwed: b.resetOwed,
    }
  } catch {
    return null // corrupt bucket: defaults apply (never throw)
  }
}

/** enforce the bucket cap: drop projectMap entries LRU-first.
 *  Insertion order is write order (a re-inserted key moves to the end),
 *  so the FIRST projectMap key in iteration order is the coldest. */
function capBucket(b: Bucket): void {
  let guard = 0
  while (JSON.stringify(b).length > BUCKET_CAP_BYTES && guard++ < 512) {
    let coldest: string | null = null
    for (const k of Object.keys(b.values)) {
      const def = prefDef(k)
      if (def?.projectMap) {
        coldest = k
        break
      }
    }
    if (!coldest) break // no projectMap left: the cap cannot save us
    delete b.values[coldest]
    delete b.pending[coldest]
  }
}

/** READ a bucket (null when absent/corrupt) */
export function readBucket(owner: Owner): Bucket | null {
  return parseBucket(lsRead(bucketKey(owner)))
}

/** WRITE a bucket with the TWO-TAB DISCIPLINE: re-read from localStorage
 *  (never a stale in-memory copy), apply the mutation, cap, write back.
 *  Returns the persisted bucket (or the mutation applied to nothing
 *  when storage is unavailable — the in-memory mirror still stands). */
function writeBucket(owner: Owner, mutate: (b: Bucket) => void): Bucket {
  const b = readBucket(owner) ?? { v: 1, values: {}, pending: {} }
  mutate(b)
  capBucket(b)
  if (lsWrite(bucketKey(owner), JSON.stringify(b))) return b
  return b
}

// ── the legacy migration (one-time; task 1.5) ──────────────────────────

/** legacy local key → registry key. Migrated values land WITHOUT
 *  pending: the account wins every key it holds; the only path a
 *  migrated value reaches the account is the first-sign-in seeding
 *  (§3.3 step 4) or a never-synced bucket's first sync. The
 *  ALLURE_THEME_KEY mirror ('theme') is a LIVE mirror, never swept. */
const LEGACY_MAP: Record<string, string> = {
  'testorama.theme': 'theme',
  'tor-projects-view': 'projects_view',
  'tor.compare-mode.image': 'compare_mode',
  // dead since S5 (the text pair|diff pref); removed without a target
  'tor.compare-mode.text': '',
  'tor.case.listWidth': 'split.case',
  'tor.defects.listWidth': 'split.defects',
  'tor.report.treeWidth': 'split.report',
}
/** the last-project record: navigation memory, not a preference */
const LEGACY_LAST_PROJECT = 'testorama.lastProject'
/** tor.compare-split's reader (TestRunCompareView, the RATIO model)
 *  swaps in the first slice after add-web-scale commits — its key is
 *  NOT swept until then (a sweep would orphan the live reader) */
const LEGACY_DEFERRED = new Set(['tor.compare-split'])

function migrateLegacyKeys(owner: Owner): void {
  if (lsRead(MIGRATED_KEY)) return
  const seen: Record<string, unknown> = {}
  for (const [legacyKey, prefKey] of Object.entries(LEGACY_MAP)) {
    const raw = lsRead(legacyKey)
    if (raw === null) continue
    if (LEGACY_DEFERRED.has(legacyKey)) continue
    if (prefKey) {
      const def = prefDef(prefKey)
      if (def) {
        let v: unknown = raw
        if (legacyKey === 'testorama.theme') {
          v = raw === 'light' || raw === 'dark' ? raw : 'system'
        } else if (def.default === null || typeof def.default === 'number') {
          const n = Number.parseFloat(raw)
          v = Number.isFinite(n) ? n : null
        }
        seen[prefKey] = v
      }
    }
    lsRemove(legacyKey)
  }
  // the last-project record → the device bucket (device-class, internal)
  const last = lsRead(LEGACY_LAST_PROJECT)
  if (last !== null) {
    writeBucket(DEVICE, (b) => {
      if (!(LAST_PROJECT_KEY in b.values)) b.values[LAST_PROJECT_KEY] = last
    })
    lsRemove(LEGACY_LAST_PROJECT)
  }
  if (Object.keys(seen).length) {
    const targets = new Set<Owner>([owner, DEVICE])
    for (const target of targets) {
      writeBucket(target, (b) => {
        for (const [k, v] of Object.entries(seen)) {
          const def = prefDef(k)
          if (!def) continue
          // only lands in the bucket this key's sync class owns, and
          // NEVER overwrites a value the bucket already holds
          const rightHome = (def.sync === 'device') === (target === DEVICE)
          if (rightHome && !(k in b.values)) b.values[k] = v
        }
      })
    }
  }
  lsWrite(MIGRATED_KEY, '1')
}

// ── the boot snapshot (synchronous, at module import — before first paint) ──

function readOwnerPointer(): string {
  const p = lsRead(OWNER_POINTER)
  return p === null || p === '' ? LOCAL : p
}

const bootOwner = readOwnerPointer()
migrateLegacyKeys(bootOwner)
/** the pre-pinia boot snapshot: device + last-owner buckets + the
 *  last-project record. useTheme reads this synchronously. */
export const prefBoot = {
  owner: bootOwner,
  device: readBucket(DEVICE) ?? ({ v: 1, values: {}, pending: {} } as Bucket),
  ownerBucket: readBucket(bootOwner) ?? ({ v: 1, values: {}, pending: {} } as Bucket),
}
/** synchronous pre-paint read of one pref (validated; default fills gaps) */
export function bootPrefValue(key: string): unknown {
  const def = prefDef(key)
  if (!def) return undefined
  const b = def.sync === 'device' ? prefBoot.device : prefBoot.ownerBucket
  return prefValid(def, (b.values as Record<string, unknown>)[key])
}

// ── the store ──────────────────────────────────────────────────────────

export type SyncStatus = 'boot' | 'synced' | 'local' | 'offline'

export const usePrefsStore = defineStore('prefs', {
  state: () => {
    // boot from the module snapshot (no I/O here — synchronous state())
    const device = { ...prefBoot.device.values } as Record<string, unknown>
    const ownerValues = { ...prefBoot.ownerBucket.values } as Record<string, unknown>
    const pending = { ...prefBoot.ownerBucket.pending } as Record<string, boolean>
    const owner = prefBoot.owner
    return {
      owner,
      deviceValues: device,
      values: ownerValues,
      pending,
      syncedAt: prefBoot.ownerBucket.syncedAt ?? 0,
      status: 'boot' as SyncStatus,
      /** GET /me/prefs rows by key (registered account keys only) */
      serverRows: {} as Record<string, unknown>,
      started: false,
      /** monotonic guard for the async owner-resolution handshake */
      resolveEpoch: 0,
      lastServerRead: 0,
      /** hydration rounds in flight (a COUNT: overlapping rounds must
       *  not un-guard writes when the older one ends first) */
      hydrating: 0,
    }
  },

  getters: {
    /** the caller's effective value for a registered key (validated,
     *  default fills gaps — never throws) */
    get(state) {
      return (key: string): unknown => {
        const def = prefDef(key)
        if (!def) return undefined
        const raw =
          def.sync === 'device' ? state.deviceValues[key] : state.values[key]
        return raw === undefined ? def.default : prefValid(def, raw)
      }
    },
    /** true when the key has a pending offline write (the account's) */
    isPending(state) {
      return (key: string): boolean => !!state.pending[key]
    },
    /** the sync-status line: Synced to your account / Saved in this
     *  browser / Offline · will sync */
    syncLine(state): string {
      if (state.status === 'synced') return 'Synced to your account'
      if (state.status === 'offline') return 'Offline · will sync'
      return 'Saved in this browser'
    },
    /** the per-browser last-project record (navigation memory, the
     *  device bucket's `_lastProject` — App.vue reads the getter and
     *  writes setLastProject on every project entry) */
    lastProject(state): string {
      const v = state.deviceValues[LAST_PROJECT_KEY]
      return typeof v === 'string' ? v : ''
    },

    /** signed-in owner? (the only class that syncs) */
    isAccountOwner(state): boolean {
      return state.owner.startsWith('user:')
    },
  },

  actions: {
    /** start the engine (idempotent): auth watcher + window wiring.
 *  One store instance per session owns the listeners; the module
 *  queue/timer are the shared engine plumbing. */
    ensureStarted() {
      if (this.started) return
      this.started = true
      const auth = useAuthStore()
      // THE owner resolution: each probe answer re-runs it (the boot
      // pointer was only a paint hint)
      watch(
        () => auth.status,
        () => void this.resolveOwner(),
      )
      window.addEventListener('storage', (e) => this.onStorage(e))
      window.addEventListener('online', () => this.retryPending())
      document.addEventListener('visibilitychange', () => this.onVisibility())
      window.addEventListener('tor:keychange', () => void this.resolveOwner())
      void this.resolveOwner()
    },

    // ── owner resolution (§3.3 step 2) ──────────────────────────────

    async resolveOwner() {
      const auth = useAuthStore()
      const st = auth.status
      if (st === 'loading') {
        // AUTH LOADING (cold boot: AppLanding's mount beats App's
        // auth.load()): the owner is unknowable — the boot owner stands
        // and parked waiters STAY parked until the probe answers and a
        // real round completes (the auth watcher reruns this then)
        return
      }
      const epoch = ++this.resolveEpoch
      resolveActive++
      try {
        let next: Owner = LOCAL
        if (st === 'user' && auth.profile?.user?.id) next = `user:${auth.profile.user.id}`
        else if (st === 'unknown') {
          // AUTH UNKNOWN: keep the last owner's bucket; writes stay
          // pending; the auth store re-probes and this reruns
          if (this.isAccountOwner) this.status = 'offline'
          else this.status = 'local'
          return
        }
        // user | principal | anonymous | signed-out → local bucket (a
        // signed-out browser never shows the previous account's prefs)
        const firstSignIn = next.startsWith('user:') && !readBucket(next)
        this.owner = next
        lsWrite(OWNER_POINTER, next)
        this.mirrorBucket(next)
        if (next.startsWith('user:')) {
          if (firstSignIn) this.seedFromLocal(next)
          await this.hydrate(next, epoch)
        } else {
          this.status = 'local'
        }
      } finally {
        resolveActive--
        if (resolveActive === 0) {
          settleDone()
          probeSettled()
        }
      }
    },

    /** resolve once the current owner round settles (immediate when
     *  idle — the local plane never blocks its callers). While the
     *  auth probe is in flight the waiter PARKS: answering the probe
     * is the only way the owner becomes known */
    async whenSettled(): Promise<void> {
      this.ensureStarted()
      const auth = useAuthStore()
      if (auth.status === 'loading') {
        await new Promise<void>((r) => probeWaiters.push(r))
        return // that round settled the owner (hydration included)
      }
      if (!resolveActive) return
      await new Promise<void>((r) => settleWaiters.push(r))
    },

    /** re-boot the reactive mirrors from localStorage (the module-level
     *  boot snapshot froze at import; tests — and any future embedding —
     *  re-point the engine at a prepared world through this) */
    reboot() {
      this.owner = readOwnerPointer()
      const b = readBucket(this.owner)
      this.values = { ...(b?.values ?? {}) }
      this.pending = { ...(b?.pending ?? {}) }
      this.syncedAt = b?.syncedAt ?? 0
      const d = readBucket(DEVICE)
      this.deviceValues = { ...(d?.values ?? {}) }
    },

    /** load the bucket into the reactive mirrors (wholesale) */
    mirrorBucket(owner: Owner) {
      const b = readBucket(owner) ?? { v: 1, values: {}, pending: {} }
      this.values = { ...b.values }
      this.pending = { ...b.pending }
      this.syncedAt = b.syncedAt ?? 0
    },

    /** FIRST SIGN-IN SEEDING (§3.3 step 4): the local bucket's values
     *  seed the newborn account bucket — the account still wins every
     *  key the server holds (hydration rule 2), so a pre-sign-in pick
     *  carries over once and never overwrites an account choice */
    seedFromLocal(owner: Owner) {
      const local = readBucket(LOCAL)
      if (!local) return
      writeBucket(owner, (b) => {
        for (const key of ACCOUNT_PREF_KEYS) {
          if (key in local.values && !(key in b.values)) b.values[key] = local.values[key]
        }
      })
    },

    // ── hydration (§3.3 step 3 — the exact order) ────────────────────

    /** replay an owed reset (a DELETE that failed offline) BEFORE any
     *  GET or push — a server-wins read against the old rows would
     *  resurrect every wiped value. False = still owed (stays
     *  offline); true = clear (or never owed) */
    async settleResetOwed(owner: Owner): Promise<boolean> {
      if (!owner.startsWith('user:')) return true
      if (!readBucket(owner)?.resetOwed) return true
      try {
        await api('/api/v1/me/prefs', { method: 'DELETE' })
      } catch {
        return false
      }
      writeBucket(owner, (bk) => {
        delete bk.resetOwed
      })
      return true
    },

    async hydrate(owner: Owner, epochParam?: number) {
      const epoch = epochParam ?? ++this.resolveEpoch
      this.hydrating++
      try {
        // an owed reset replays FIRST: the GET must never see rows the
        // user already wiped on this device
        if (!(await this.settleResetOwed(owner))) {
          this.status = 'offline'
          return
        }
        // keys owed a push AT GET-ISSUE TIME: pending flags plus any
        // PUT still in flight. The ack may clear pending while the GET
        // is out (its snapshot predates the push) — owed keys keep
        // rule-1 protection for THIS round regardless
        const owed = new Set<string>(inflightFlush)
        for (const k of Object.keys(readBucket(owner)?.pending ?? {})) owed.add(k)
        const res = await api<{ data: { key: string; value?: unknown }[] }>('/api/v1/me/prefs')
        if (epoch !== this.resolveEpoch) return // a newer resolve won
        const rows: Record<string, unknown> = {}
        const registered = new Set<string>(ACCOUNT_PREF_KEYS)
        for (const e of res.data ?? []) {
          // only REGISTERED account keys hydrate; unregistered server
          // keys are kept on the server untouched (forward compat)
          if (registered.has(e.key)) rows[e.key] = e.value
        }
        this.serverRows = rows
        this.lastServerRead = Date.now()
        const pushes: Record<string, unknown> = {}
        const b = writeBucket(owner, (bk) => {
          for (const key of ACCOUNT_PREF_KEYS) {
            if ((bk.pending[key] || owed.has(key)) && key in bk.values) {
              // rule 1 — pending (or owed) wins: pushed on ack (below)
              pushes[key] = bk.values[key]
            } else if (key in rows) {
              // rule 2 — server wins
              bk.values[key] = rows[key]
            } else if (key in bk.values && !bk.syncedAt) {
              // rule 3 — first-sync adopt: how a pre-sign-in choice
              // (or a freshly seeded key) reaches the account once
              pushes[key] = bk.values[key]
            } else if (key in bk.values) {
              // rule 4 — the server lacks it and we HAVE synced: it
              // was deleted (a reset / per-key delete elsewhere) —
              // take the default, never re-push
              delete bk.values[key]
            }
          }
          // one-time adoption (registry note): the retired server-side
          // `default_project` pin becomes start_page when nothing else set it
          if (
            !('start_page' in bk.values) &&
            typeof rows['default_project'] === 'string' &&
            rows['default_project']
          ) {
            bk.values.start_page = rows['default_project']
          }
          if (!bk.syncedAt) bk.syncedAt = Date.now()
        })
        this.mirrorBucket(owner)
        const pendCount = Object.keys(b.pending).length
        if (Object.keys(pushes).length) {
          // the pushes flush NOW (not the 400ms window). They are
          // marked pending FIRST: a failed push must survive the next
          // hydration as rule 1 (pending wins) — otherwise the
          // syncedAt set above would re-classify them as deletions
          writeBucket(owner, (bk) => {
            for (const k of Object.keys(pushes)) bk.pending[k] = true
          })
          this.mirrorBucket(owner)
          const ok = await this.flush(Object.entries(pushes))
          this.status = ok ? 'synced' : 'offline'
        } else {
          this.status = pendCount ? 'offline' : 'synced'
        }
      } catch {
        // the read failed (offline / 5xx): keep the bucket, keep every
        // pending flag; the visibility refresh and online retry re-run
        this.status = 'offline'
      } finally {
        this.hydrating--
      }
    },

    // ── reads ────────────────────────────────────────────────────────

    /** typed read through a def (the usePref path) */
    read<T>(def: PrefDef<T>): T {
      const raw =
        def.sync === 'device'
          ? this.deviceValues[def.key]
          : this.values[def.key]
      return raw === undefined ? def.default : prefValid(def, raw)
    },

    setLastProject(id: string) {
      writeBucket(DEVICE, (b) => {
        b.values[LAST_PROJECT_KEY] = id
      })
      this.deviceValues = { ...(readBucket(DEVICE)?.values ?? {}) }
    },

    // ── writes ───────────────────────────────────────────────────────

    /** set one pref: applies locally at once, persists to the right
     *  bucket, queues the server write (account keys, login owner) */
    set(key: string, value: unknown) {
      const def = prefDef(key)
      if (!def) return // unregistered keys are not prefs — refuse quietly
      const target = def.sync === 'device' ? DEVICE : this.owner
      writeBucket(target, (b) => {
        b.values[key] = value
        // touch for the projectMap LRU: re-insert moves the key last
        if (def.projectMap) {
          const v = b.values[key]
          delete b.values[key]
          b.values[key] = v
        }
        // writes made while a hydration is in flight are pending from
        // the start: the server snapshot predates them (rule 1 wins)
        if (def.sync === 'account' && this.hydrating > 0) b.pending[key] = true
      })
      this.mirrorValues(target)
      if (def.sync === 'account' && this.isAccountOwner) {
        if (authIsUser()) this.queueFlush(key)
        // AUTH UNKNOWN (or any not-yet-user state while an account
        // bucket owns the prefs): the write stays pending — the
        // re-probe's hydration pushes it (rule 1)
        else this.markPending(key)
      }
    },

    /** flag one account key pending (persisted + mirrored) */
    markPending(key: string) {
      writeBucket(this.owner, (b) => {
        b.pending[key] = true
      })
      this.pending = { ...this.pending, [key]: true }
    },

    /** one key back to its default: WRITES THE DEFAULT through the
     *  normal path (LWW — a per-key DELETE would resurrect on the next
     *  server-wins hydration if it failed offline; a default write is
     *  offline-safe and indistinguishable from never-changed) */
    resetKey(key: string) {
      const def = prefDef(key)
      if (!def) return
      this.set(key, def.default)
    },

    /** write one pref's value into its bucket WITHOUT sync bookkeeping
     *  — the legacy-mirror folds use this: a folded value fills gaps
     *  only, is never pending, and never queues a push (migrated
     *  values are never pending; the plane keeps its own truth) */
    setLocalOnly(key: string, value: unknown) {
      const def = prefDef(key)
      if (!def) return
      const target = def.sync === 'device' ? DEVICE : this.owner
      writeBucket(target, (b) => {
        b.values[key] = value
      })
      this.mirrorValues(target)
    },

    /** RESET PREFERENCES: the active bucket whole; signed in, the
     *  TOTAL server reset (every key of the principal dies —
     *  unregistered ones included) */
    async resetAll(): Promise<void> {
      const owner = this.owner
      writeBucket(owner, (b) => {
        b.values = {}
        b.pending = {}
        delete b.syncedAt
        delete b.resetOwed
      })
      this.mirrorBucket(owner)
      this.serverRows = {}
      if (owner.startsWith('user:')) {
        try {
          await api('/api/v1/me/prefs', { method: 'DELETE' })
          this.status = 'synced'
        } catch (err) {
          // the server copy outlives the local wipe: the DELETE is
          // OWED. hydrate, retryPending and flush replay it before any
          // GET/push, and the status stays Offline until it acks —
          // never let a later server-wins read resurrect the wipe
          writeBucket(owner, (b) => {
            b.resetOwed = true
          })
          this.status = 'offline'
          throw err // the caller's toast must not claim success
        }
      } else {
        this.status = 'local'
      }
    },

    /** RESET LAYOUT: every device split pick back to follow-the-pane */
    resetLayout() {
      for (const key of ['split.report', 'split.defects', 'split.case', 'split.compare']) {
        writeBucket(DEVICE, (b) => {
          delete b.values[key]
        })
      }
      this.deviceValues = { ...(readBucket(DEVICE)?.values ?? {}) }
    },

    // ── the coalesced PUT (400ms) + offline retry ────────────────────

    queueFlush(key: string) {
      if (!flushQueue) flushQueue = {}
      const b = readBucket(this.owner)
      flushQueue[key] = b?.values[key]
      // pending from the moment the write queues: if the tab dies with
      // the PUT in flight, the next boot pushes it (never lost intent)
      writeBucket(this.owner, (bk) => {
        bk.pending[key] = true
      })
      this.pending = { ...this.pending, [key]: true }
      // RE-ARM on every write (a trailing coalesce: the PUT fires 400ms
      // after the LAST write of a burst — still one PUT). A stale
      // handle from a previous clock (a discarded fake timer in tests,
      // an HMR remount) can never deadlock the queue: clearTimeout on
      // a foreign-clock handle is a no-op and the fresh timer runs.
      if (flushTimer) clearTimeout(flushTimer)
      flushTimer = setTimeout(() => {
        flushTimer = undefined
        void this.drainQueue()
      }, 400)
    },

    async drainQueue() {
      const q = flushQueue
      flushQueue = undefined
      if (!q || !Object.keys(q).length) return
      await this.flush(Object.entries(q))
    },

    /** PUT the given pairs; on ack clear their pending flags (only the
     *  ones not re-dirtied since); on failure keep them pending and go
     *  offline. Returns success. */
    async flush(pairs: [string, unknown][]): Promise<boolean> {
      if (!pairs.length) return true
      // the owner is CAPTURED at flush start: a tor:keychange mid-PUT
      // must never make this ack clear the NEW owner's pending flags
      // or mirror the new owner's bucket — the push belongs to the
      // owner it started under
      const owner: Owner = this.owner
      if (!owner.startsWith('user:') || !authIsUser()) {
        // not a login owner anymore (the probe may have moved under us):
        // the values stay local; nothing to push
        return true
      }
      // an owed reset replays before ANY push (the wipe outranks picks)
      if (!(await this.settleResetOwed(owner))) {
        this.status = 'offline'
        return false
      }
      // re-read the bucket: a newer write may have replaced a value —
      // push the CURRENT bucket truth, not the queued snapshot
      const b = readBucket(owner)
      const values: Record<string, unknown> = {}
      const current = b?.values ?? {}
      for (const [k] of pairs) if (k in current) values[k] = current[k]
      if (!Object.keys(values).length) return true
      for (const k of Object.keys(values)) inflightFlush.add(k)
      try {
        await api('/api/v1/me/prefs', { method: 'PUT', body: { values } })
        // ack: clear pending for the flushed keys that did not re-dirty
        const queued = new Set(flushQueue ? Object.keys(flushQueue) : [])
        writeBucket(owner, (bk) => {
          for (const k of Object.keys(values)) if (!queued.has(k)) delete bk.pending[k]
        })
        // a PUT is NOT a read of other devices' changes — never touch
        // lastServerRead here (a write-heavy tab must still re-read)
        if (this.owner === owner) {
          this.pending = { ...(readBucket(owner)?.pending ?? {}) }
          this.status = 'synced'
        }
        return true
      } catch {
        if (this.owner === owner) this.status = 'offline'
        return false
      } finally {
        for (const k of Object.keys(values)) inflightFlush.delete(k)
      }
    },

    /** online event / manual retry: push everything pending */
    async retryPending() {
      if (!this.isAccountOwner || !authIsUser()) return
      // an owed reset replays FIRST — before the queue drains, before
      // any push: the wipe outranks everything queued behind it
      if (!(await this.settleResetOwed(this.owner))) {
        this.status = 'offline'
        return
      }
      if (flushTimer) {
        clearTimeout(flushTimer)
        flushTimer = undefined
      }
      await this.drainQueue()
      const b = readBucket(this.owner)
      const pend = Object.keys(b?.pending ?? {}).filter((k) => k in (b?.values ?? {}))
      if (pend.length && b) await this.flush(pend.map((k) => [k, b.values[k]]))
      if (this.status === 'offline' && !Object.keys(this.pending).length) {
        this.status = 'synced'
      }
    },

    /** visible again: retries FIRST, then the re-read after 60s
     *  (freshness across devices). A hydrate issued beside an
     *  in-flight PUT processes a GET snapshot that predates our push —
     *  sequencing kills that interleaving */
    async onVisibility() {
      if (document.visibilityState !== 'visible') return
      await this.retryPending()
      if (
        this.isAccountOwner &&
        authIsUser() &&
        Date.now() - this.lastServerRead > 60_000
      ) {
        void this.hydrate(this.owner)
      }
    },

    /** another tab wrote our bucket: adopt it wholesale (that tab
     *  already merged pending sets — the write path re-reads) */
    onStorage(e: StorageEvent) {
      if (this.hydrating > 0) return // hydration lands the authoritative state
      if (e.key === bucketKey(this.owner)) {
        if (e.newValue === null) {
          // another tab RESET: mirror the empty truth
          this.values = {}
          this.pending = {}
          this.syncedAt = 0
        } else {
          const b = parseBucket(e.newValue)
          if (b) {
            this.values = { ...b.values }
            this.pending = { ...b.pending }
            this.syncedAt = b.syncedAt ?? 0
          }
        }
      } else if (e.key === bucketKey(DEVICE)) {
        this.deviceValues = { ...(readBucket(DEVICE)?.values ?? {}) }
      }
    },

    /** refresh the reactive mirror for one bucket after a write */
    mirrorValues(owner: Owner) {
      const b = readBucket(owner)
      if (owner === DEVICE) this.deviceValues = { ...(b?.values ?? {}) }
      else {
        this.values = { ...(b?.values ?? {}) }
        this.pending = { ...(b?.pending ?? {}) }
      }
    },
  },
})

/** the auth status check lives outside the store (no circular getter) */
function authIsUser(): boolean {
  return useAuthStore().status === 'user'
}

/** the coalesced-PUT queue lives at module scope: engine bookkeeping,
 *  never rendered (plain vars, not reactive state) */
let flushQueue: Record<string, unknown> | undefined
let flushTimer: ReturnType<typeof setTimeout> | undefined

/** the owner-resolution settle handshake: waiters (historyPrefs.load,
 * AppLanding) park here until the CURRENT resolveOwner round — including
 * its hydration — finishes. A COUNT, not a boolean: overlapping rounds
 * must not release the waiters while the newest one still runs */
let resolveActive = 0
let settleWaiters: Array<() => void> = []
/** cold-boot parking: waiters that arrived while the auth probe was in
 *  flight. Released by the first fully-settled round AFTER auth
 *  answered (the probe is the only path to a known owner) */
let probeWaiters: Array<() => void> = []
function settleDone(): void {
  const w = settleWaiters
  settleWaiters = []
  for (const fn of w) fn()
}
function probeSettled(): void {
  if (useAuthStore().status !== 'loading') {
    const w = probeWaiters
    probeWaiters = []
    for (const fn of w) fn()
  }
}
/** keys with a PUT in flight (engine bookkeeping): hydrate treats them
 *  as pending — their GET snapshot may predate the push, and the ack
 *  may clear the flag before the response is processed */
const inflightFlush = new Set<string>()

// ── usePref: THE read/write surface for every registered key ──────────

export interface PrefHandle<T> {
  value: ComputedRef<T>
  set: (v: T) => void
  reset: () => void
  def: PrefDef<T>
}

export function usePref<K extends keyof typeof PREF_REGISTRY>(key: K): PrefHandle<(typeof PREF_REGISTRY)[K]['default']> {
  const store = usePrefsStore()
  store.ensureStarted()
  const def = PREF_REGISTRY[key] as PrefDef<(typeof PREF_REGISTRY)[K]['default']>
  return {
    value: computed(() => store.read(def)),
    set: (v) => store.set(key as string, v),
    reset: () => store.resetKey(key as string),
    def,
  }
}
