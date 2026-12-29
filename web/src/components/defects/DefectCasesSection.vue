<script setup lang="ts">
/**
 * DefectCasesSection (openspec add-defect-view-refactoring §2.3 +
 * §1.3 #11/#12, slice S2): the detail's affected-cases section —
 * linked cases with their mute badge (expiry included), the × unlink
 * (T1, the mute-lift copy; the engine lives in DefectDetail), and the
 * "Link case…" combobox. Case search rides GET /testcases (the cases
 * API has no substring search, so one bounded page is fetched and
 * filtered client-side; already-linked cases are excluded).
 */
import { computed, ref, watch } from 'vue'
import { api } from '@/api/client'
import type { CaseItem, DefectLink, Mute } from '@/api/types'
import { relTime } from '@/lib/format'

import { useSpaceNav } from '@/lib/spaceNav'
import TorIcon from '@/components/ui/TorIcon.vue'
import { shortId } from '@/lib/entityId'

const props = defineProps<{
  project: string
  links: DefectLink[]
  /** the defect-driven mutes, keyed per case for the mute badge */
  mutes: Mute[]
}>()

const { projectParams } = useSpaceNav()

const emit = defineEmits<{
  link: [caseId: string, name: string]
  unlink: [link: DefectLink]
}>()

const muteByCase = computed(() => {
  const m = new Map<string, Mute>()
  for (const x of props.mutes) m.set(x.caseId, x)
  return m
})

/** THE CASE ROW'S PARTS (fix-defect-list-ux, the owner's ask 5): the
 *  dotted full name splits leaf / hierarchy path (the report tree's
 *  grammar: `com.demo.api.LoginTimeoutTest` / `loginTimeout`); a
 *  slash-path name ("ui/smoke", the broken-result shape that used to
 *  render as its bare 26-char id) reads WHOLE — fragmenting a
 *  7-character name is noise, not hierarchy. No name source at all
 *  (an older server without the additive `name` field): the leaf is
 *  EMPTY — the badge alone is the link, never a duplicate */
function caseParts(l: DefectLink): { leaf: string; path: string } {
  const full = l.fullName || l.name || ''
  const dot = full.lastIndexOf('.')
  if (dot > 0 && dot < full.length - 1)
    return { leaf: full.slice(dot + 1), path: full.slice(0, dot) }
  return { leaf: full, path: '' }
}

// --- the Link case… combobox --------------------------------------------------

const linkOpen = ref(false)
const query = ref('')
const searchEl = ref<HTMLInputElement | null>(null)
const results = ref<CaseItem[]>([])
const loading = ref(false)
let seq = 0

function clearSearch() {
  query.value = ''
  searchEl.value?.focus()
}

const linkedIds = computed(() => new Set(props.links.map((l) => l.caseId)))

/** client-side substring match over the fetched page: the cases API
 *  speaks RSQL filters, not free search */
const matches = computed(() => {
  const q = query.value.trim().toLowerCase()
  return results.value
    .filter((c) => !linkedIds.value.has(c.id))
    .filter((c) => {
      if (!q) return true
      return (
        (c.fullName ?? '').toLowerCase().includes(q) ||
        (c.name ?? '').toLowerCase().includes(q) ||
        c.id.toLowerCase().includes(q)
      )
    })
    .slice(0, 8)
})

watch(linkOpen, async (open) => {
  if (!open) return
  const mySeq = ++seq
  loading.value = true
  try {
    const env = await api<{ data: CaseItem[] }>(
      `/api/v1/projects/${props.project}/testcases`,
      { params: { limit: 100 } },
    )
    if (mySeq === seq) results.value = env.data
  } catch {
    if (mySeq === seq) results.value = []
  } finally {
    if (mySeq === seq) loading.value = false
  }
})

function pick(c: CaseItem) {
  emit('link', c.id, c.fullName || c.name || c.id)
  linkOpen.value = false
  query.value = ''
}
</script>

<template>
  <!-- affected cases -->
  <section
    class="dcases"
    aria-label="Affected cases"
  >
    <h3>
      Affected cases
      <span class="tor-nums">{{ links.length }}</span>
    </h3>
    <p
      v-if="!links.length"
      class="dnote"
    >
      No linked cases. Link a case to track evidence for verification.
    </p>
    <ul
      v-else
      class="dcase-rows"
    >
      <li
        v-for="l in links"
        :key="l.caseId"
        class="dcase"
        :data-case="l.caseId"
      >
        <!-- THE CASE ROW (ask 5): ONE link carrying the badge chip,
             the name and the hierarchy path — the badge leads (the
             ULID display law's CASE form, the full id in its title);
             with no name source the badge alone is the link, never a
             duplicate -->
        <router-link
          class="dcase-link"
          :to="{ name: 'case-detail', params: { ...projectParams(project), caseId: l.caseId } }"
          :title="l.fullName || l.name || l.caseId"
        >
          <span
            class="cid tor-mono"
            :title="l.caseId"
          >{{ shortId('case', l.caseId) }}</span>
          <span
            v-if="caseParts(l).leaf"
            class="dname-case"
          >{{ caseParts(l).leaf }}</span>
          <span
            v-if="caseParts(l).path"
            class="cpath"
            :title="caseParts(l).path"
          >{{ caseParts(l).path }}</span>
        </router-link>
        <span
          v-if="muteByCase.has(l.caseId)"
          class="dmute"
          :title="'defect-driven: lifts when the defect closes'"
        >muted<template v-if="muteByCase.get(l.caseId)!.until">
          · lifts {{ relTime(muteByCase.get(l.caseId)!.until!) }}
        </template></span>
        <button
          class="dunlink tor-hit"
          type="button"
          :aria-label="`Unlink case ${l.fullName || l.name || l.caseId}`"
          :data-testid="`unlink-${l.caseId}`"
          title="Unlink this case (its defect mute lifts)"
          @click="emit('unlink', l)"
        >
          <TorIcon
            name="x"
            :size="12"
          />
        </button>
      </li>
    </ul>

    <!-- Link case… (§1.3 #11): the combobox, inline, never a modal -->
    <div
      v-if="!linkOpen"
      class="dlink-open"
    >
      <button
        class="btn ghost tor-hit"
        type="button"
        data-testid="link-case-open"
        @click="linkOpen = true"
      >
        Link case…
      </button>
    </div>
    <div
      v-else
      class="dlink-box"
      data-testid="link-case-box"
    >
      <div class="dlink-search-row">
        <input
          ref="searchEl"
          v-model="query"
          class="dlink-search"
          type="text"
          placeholder="Find case…"
          aria-label="Find a case to link"
          data-testid="link-case-search"
        >
        <button
          v-if="query"
          type="button"
          class="dlink-search-x tor-hit"
          aria-label="Clear case search"
          data-testid="link-case-search-clear"
          @click="clearSearch"
        >
          <TorIcon
            name="x"
            :size="12"
          />
        </button>
      </div>
      <p
        v-if="loading"
        class="dnote"
        aria-busy="true"
      >
        Loading cases…
      </p>
      <p
        v-else-if="!matches.length"
        class="dnote"
      >
        No more cases match.
      </p>
      <ul
        v-else
        class="dlink-results"
      >
        <li
          v-for="c in matches"
          :key="c.id"
        >
          <button
            class="dlink-row tor-ring-inset"
            type="button"
            :data-testid="`link-case-${c.id}`"
            @click="pick(c)"
          >
            <span class="dlink-name">{{ c.fullName || c.name || shortId('case', c.id) }}</span>
            <span class="dlink-id tor-mono">{{ shortId('case', c.id) }}</span>
            <span class="dlink-go">Link</span>
          </button>
        </li>
      </ul>
      <button
        class="btn ghost dlink-cancel tor-hit"
        type="button"
        @click="linkOpen = false"
      >
        Cancel
      </button>
    </div>
  </section>
</template>

<style scoped>
.dnote {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.dlink {
  color: var(--color-link-text);
  text-decoration: none;
}
.dlink:hover {
  text-decoration: underline;
}
/* THE CASE LINK (ask 5): one link carrying the badge chip, the name
 * and the path — the badge leads, the name reads primary, the path
 * muted; the whole link ellipsizes as the flexible member */
.dcase-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex: 1;
  min-width: 0;
  color: var(--color-link-text);
  text-decoration: none;
}
.dcase-link:hover {
  text-decoration: underline;
}
.dcase-link:focus-visible {
  
  
  border-radius: var(--tor-radius-control);
}
.dname-case {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-primary);
}
/* the CASE badge chip (fix-defect-list-ux, ask 5): the same hairline
 * chip grammar as the registry's id chip — mono, the licensed 2xs
 * step, nowrap; the full id rides the title (the display law) */
.cid {
  flex: none;
  padding: 0 5px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  line-height: 1.4;
  white-space: nowrap;
}
/* the hierarchy path after the name: muted, ellipsized (the report
 * tree's suite-path grammar) */
.cpath {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.dcases {
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-3);
  margin-top: var(--tor-space-2);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.dcases h3 {
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-muted);
}
.dcase-rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: var(--tor-text-sm);
}
.dcase {
  display: flex;
  align-items: center;
  gap: 6px;
}
.dmute {
  font-size: var(--tor-text-min);
  color: var(--color-text-muted);
  white-space: nowrap;
}
.dunlink {
  border: 0;
  background: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-base);
  line-height: 1;
  width: 20px;
  height: 20px;
  border-radius: var(--tor-radius-control);
  cursor: pointer;
}
.dunlink:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.btn {
  display: inline-flex;
  align-items: center;
  height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.btn.ghost {
  background: none;
}
/* the link combobox: inline under the list, no overlay */
.dlink-box {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
}
.dlink-search-row {
  display: flex;
  align-items: center;
  gap: 4px;
}
.dlink-search {
  flex: 1;
  min-width: 0;
  height: 28px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.dlink-search-x {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
@media (hover: hover) {
  .dlink-search-x:hover {
    color: var(--color-text-primary);
    background: var(--color-control-bg-hover);
  }
}
@media (pointer: coarse) {
  .dlink-search-x {
    min-width: 44px;
  }
}
.dlink-results {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  max-height: 180px;
  overflow-y: auto;
}
.dlink-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  width: 100%;
  padding: 4px 6px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  font: inherit;
  font-size: var(--tor-text-sm);
  text-align: left;
  cursor: pointer;
}
.dlink-row:hover {
  background: var(--color-row-bg-hover);
}
.dlink-name {
  flex: 1;
  min-width: 0;
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.dlink-id {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.dlink-go {
  font-size: var(--tor-text-min);
  color: var(--color-link-text);
  white-space: nowrap;
}
/* fix-touch-floors, lot 3 */
@media (pointer: coarse) {
  /* the case link and the picker's options are rows: the box is the floor */
  .dcase-link,
  .dlink-row {
    min-height: 44px;
  }
  .dunlink {
    min-width: 44px;
  }
  /* Cancel's band ends under the last option */
  .dlink-cancel {
    margin-top: var(--tor-space-1);
  }
}
</style>
