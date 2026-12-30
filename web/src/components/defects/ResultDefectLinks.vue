<script setup lang="ts">
/**
 * ResultDefectLinks (openspec add-custom-patterns §7, the UI task 3):
 * the RESULT's defect-links list — the primary (the one `match` link,
 * rendered as THE defect) first, then the evidence rows (`manual` and
 * `custom` links as chips with their title), plus the manual-secondary
 * verb: attach another defect by hand (POST /results/{id}/defects,
 * triage role, the server audits) and detach on the secondary rows
 * (the match row is automation's; the server's 409 names the move
 * path, the UI never offers it).
 *
 * THE READ RULING (review fix 12, the spec's §7): manual/custom rows
 * are EVIDENCE, not occurrences — their surface is exactly this list;
 * occurrence counts, verdicts and recounts stay keyed to the match
 * link. The section therefore states kinds in words (the label beside
 * each chip), never color alone.
 *
 * THE ROLE GATE (S8): the attach/detach verbs need the triage plane
 * (defects:write — the server enforces it); the reader without the
 * role sees the links, never a button that would 403.
 *
 * THE PICKER (U10): the WAI-ARIA editable-combobox shape the house
 * uses (RunSwitcher/TorFilter) on the ONE popover engine — the input
 * is the combobox (aria-expanded/controls/activedescendant), ↓/↑ walk
 * the options, Enter picks, Esc closes and returns focus to the
 * trigger; counts and the no-match state announce through #tor-live.
 * A pasted id resolves directly — the FULL wire form (dfc_…) hits the
 * defect endpoint; the DISPLAY form (DFC-XXXXXXX) has no server
 * lookup by design (entityId's law) and says so honestly (U9) instead
 * of answering "No matching defect".
 * The panel mounts the popover's `dialog` kind: it holds the field and
 * its notes with the one candidates listbox inside it (a `listbox`
 * kind is for a panel that IS the listbox: fix-listbox-hosts-kind).
 *
 * THE VERB AT ZERO (openspec simplify-testcase-page R5): "Attach a
 * defect" until the links have answered with one or more, then "Attach
 * another defect": it claims no link the page has not read. In the case
 * scope the empty line is one short sentence; the tooltip says what a
 * hand-made link does.
 *
 * THE CASE SCOPE (fix-caseview-verb, the owner's ruling): the case
 * view renders this same section against the case's LATEST FAILING
 * result — the result a triager means by "this is also DFC-X". The
 * server verb is unchanged (POST /results/{id}/defects); the case
 * view passes `runRef` so the section NAMES the run whose failure it
 * reads, and the attach arms a run-naming confirm (the shared
 * ConsequenceStrip, in place inside the picker) before anything hits
 * the wire — the case-level target is implicit, so the scope is never
 * a guess. Without `runRef` (the result detail's own surface) the
 * attach stays the landed instant pick.
 */
import { computed, nextTick, ref, useTemplateRef, watch } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api/client'
import type { Defect, ListEnvelope } from '@/api/types'
import { failText } from '@/lib/errorText'
import { useErrorCopy } from '@/composables/useErrorCopy'
import { relTime } from '@/lib/format'
import { useSpaceNav } from '@/lib/spaceNav'
import { useToastStore } from '@/stores/toast'
import { canTriageDefects } from '@/lib/collab'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import TorSection from '@/components/ui/TorSection.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import { announce } from '@/components/ui/layers'
import DefectStatusGlyph from '@/components/entity/DefectStatusGlyph.vue'
import { stateLabel } from '@/components/defects/workflow'
import {
  attachResultDefect,
  detachResultDefect,
  LINK_KIND_LABELS,
  LINK_KIND_TITLES,
  listResultDefects,
  type ResultDefectLink,
} from '@/components/defects/customPatterns'

const props = defineProps<{
  project: string
  resultId: string
  /** THE CASE SCOPE (fix-caseview-verb): the run whose failure these
   *  links belong to — the case view renders the section against the
   *  case's LATEST FAILING result and passes its run's display name
   *  (externalRef || title || RUN-short). Present = the header names
   *  the run and the attach arms the run-naming confirm. */
  runRef?: string
}>()

const emit = defineEmits<{
  /** a link landed or left: the host's defect feeds refetch */
  changed: []
}>()

const toast = useToastStore()
const auth = useAuthStore()
const { projectParams } = useSpaceNav()

// ── the role gate (S8): the triage plane = defects:write, through
//    the ONE shared predicate (round 3's P1-7: the registry section
//    and this surface gate through the same lib/collab mirror) ──
const canTriage = computed(() => canTriageDefects(auth.profile, props.project))

// the detach confirm's armed chip (declared before the feeds: the
// immediate watch below resets it during setup)
const detachArmed = ref('')
const detaching = ref('')

// ── the links feed ─────────────────────────────────────────────────

const links = ref<ResultDefectLink[]>([])
const loading = ref(false)
/** the links read's failure, kept as THROWN (an ApiError carries its status):
 *  the error state's copy is derived BY FAILURE KIND through `useErrorCopy`
 *  (fix-error-copy-by-kind-everywhere, R4) */
const { failure: error, copy: errorCopy } = useErrorCopy('Defect links unavailable')
let seq = 0

/** whose links `links` holds: set when a read answers, so the last
 *  result's rows never speak for the next one */
const answeredFor = ref('')
const feedKey = computed(() => `${props.project}/${props.resultId}`)

async function load() {
  const mySeq = ++seq
  const key = feedKey.value
  loading.value = true
  error.value = null
  try {
    const rows = await listResultDefects(props.project, props.resultId)
    // the sequence guards the SUCCESS path too (the review's finding
    // 3): a slow earlier load must never paint the previous result's
    // links — with a detachable chip — under the new result.
    if (mySeq !== seq) return
    links.value = rows
    answeredFor.value = key
  } catch (err) {
    if (mySeq !== seq) return
    error.value = err
    links.value = []
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

watch(
  () => [props.project, props.resultId],
  () => {
    detachArmed.value = ''
    void load()
  },
  { immediate: true },
)

/** the primary (the match row); the server orders it first already */
const primary = computed(() => links.value.find((l) => l.kind === 'match') ?? null)
/** the evidence rows: manual secondaries + custom-pattern links */
const evidence = computed(() => links.value.filter((l) => l.kind !== 'match'))

/** the case scope is on (the run-naming surface) */
const scoped = computed(() => !!props.runRef)

/** the one verb: "another" only over a link the page has read */
const attachVerb = computed(() =>
  answeredFor.value === feedKey.value && links.value.length ? 'Attach another defect' : 'Attach a defect',
)

// ── the attach picker (the combobox on the popover engine) ─────────

const pickerOpen = ref(false)
const query = ref('')
const candidates = ref<Defect[]>([])
const searching = ref(false)
const attaching = ref('')
let pseq = 0

/** the option list's DOM ids (aria-activedescendant addresses them) */
const uid = 'rdl-pick'
const active = ref(-1)
const filterEl = useTemplateRef<HTMLInputElement>('filterEl')
const popEl = useTemplateRef<HTMLElement>('popEl')

const linkedIds = computed(() => new Set(links.value.map((l) => l.defectId)))

/** the DISPLAY form pasted into the picker (DFC-XXXXXXX): no server
 *  lookup by short id exists BY DESIGN — say so, never "no match" */
const displayFormPasted = computed(() => /^DFC-[0-9A-Z]{7}$/i.test(query.value.trim()))

/** the pickable options (a linked defect is visible but inert) */
const options = computed(() => candidates.value)

const activeId = computed(() =>
  active.value >= 0 && active.value < options.value.length ? `${uid}-opt-${active.value}` : undefined,
)

/** opening settles the list state once (U10: focus lands on the input) */
watch(pickerOpen, (on) => {
  pending.value = null
  if (!on) return
  query.value = ''
  candidates.value = []
  active.value = -1
  void nextTick(() => filterEl.value?.focus({ preventScroll: true }))
})

/** a pasted full defect id resolves directly; anything else searches
 *  titles (the list endpoint's q) */
async function search() {
  const q = query.value.trim()
  if (q.length < 2 || /^DFC-[0-9A-Z]{7}$/i.test(q)) {
    candidates.value = []
    return
  }
  const mySeq = ++pseq
  searching.value = true
  try {
    if (/^dfc_[0-9a-z]+$/i.test(q)) {
      const env = await api<{ data: Defect }>(
        `/api/v1/projects/${encodeURIComponent(props.project)}/defects/${encodeURIComponent(q)}`,
      )
      if (mySeq !== pseq) return
      candidates.value = env.data ? [env.data] : []
      return
    }
    const env = await api<ListEnvelope<Defect>>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/defects`,
      { params: { q, state: 'all', limit: 8 } },
    )
    if (mySeq !== pseq) return
    candidates.value = env.data ?? []
  } catch {
    if (mySeq !== pseq) return
    candidates.value = []
  } finally {
    if (mySeq === pseq) searching.value = false
  }
}

let debounce: ReturnType<typeof setTimeout> | null = null
function onQuery() {
  active.value = -1
  if (debounce) clearTimeout(debounce)
  debounce = setTimeout(() => void search().then(() => announceResults()), 250)
}

/** U10: the result count announces politely (the no-match state too) */
function announceResults() {
  if (!pickerOpen.value || displayFormPasted.value) return
  const q = query.value.trim()
  if (q.length < 2) return
  if (searching.value) return
  if (!candidates.value.length) {
    announce('No matching defect.')
    return
  }
  announce(`${candidates.value.length} matching defect${candidates.value.length === 1 ? '' : 's'}.`)
}

/** a fresh answer parks the active option on its FIRST PICKABLE row (openspec design-system "The cursor's row
 *  is seen wherever the cursor settles", the defect picker's home: the entity id change's design 6 found this
 *  comment saying so while the code parked on row 0 only when THAT row was pickable, else nowhere; measured on the
 *  tip, design 5: a linked row first left the cursor nowhere while two, then three, rows were pickable, and
 *  ArrowDown from nowhere took the LINKED row, where Enter is quiet). Nowhere only while EVERY row is linked; the
 *  arrows keep walking every listed row, a linked one included (WAI-ARIA's disabled option: named, marked,
 *  Enter quiet there). The row is scrolled into view with the settle. */
watch(options, (list) => {
  const first = list.findIndex((d) => !linkedIds.value.has(d.id))
  active.value = first >= 0 ? first : -1
  scrollCursorIntoView()
})

function pickable(i: number): boolean {
  const d = options.value[i]
  return !!d && !linkedIds.value.has(d.id)
}

/** THE CURSOR's ROW IS SEEN WHEREVER THE CURSOR SETTLES (openspec design-system, the requirement ADDED by
 *  fix-house-picker-models-2): the scroll hangs on the settle's watcher (the listed rows' change) and the arrows' move,
 *  NEVER on a watcher over the cursor's state (the hover writes it and must not scroll); it runs AFTER the rows
 *  render (a tick past the flush: jsdom and the lazy answer alike), `block: 'nearest'` so nothing jumps, both page
 *  axes left alone.
 *  The scroll runs in the `options` watcher once the answer has rendered (the park's own hand, below). */
const scrollCursorIntoView = (): void => void nextTick(scrollActive)

/** the combobox keys (the house grammar): ↓/↑ walk, Home/End jump,
 *  Enter picks the active option. ESCAPE IS THE ENGINE's ALONE (openspec fix-house-picker-models-2, design 3; the popover contract: "never a local
 *  Escape handler"): the local branch that stood here closed this picker, dead under a REAL key (the stack's capture-phase
 *  listener closes the layer first) and LIVE under an IME's (a real composition's Escape carries `isComposing`, which the
 *  stack's own guard leaves to the IME: measured, the picker closed on it), so it is struck; a real Escape closes the
 *  picker on its trigger through the stack, one key.
 *  With no option listed the keys are quiet.
 */
function onFilterKey(e: KeyboardEvent) {
  const n = options.value.length
  if (!n) return
  const move = (to: number) => {
    e.preventDefault()
    active.value = Math.max(0, Math.min(n - 1, to))
    void nextTick(scrollActive)
  }
  if (e.key === 'ArrowDown') move(active.value < 0 ? 0 : active.value + 1)
  else if (e.key === 'ArrowUp') move(active.value < 0 ? n - 1 : active.value - 1)
  else if (e.key === 'Home') move(0)
  else if (e.key === 'End') move(n - 1)
  else if (e.key === 'Enter') {
    e.preventDefault()
    if (active.value >= 0 && pickable(active.value)) void pick(options.value[active.value]!)
  }
}

function scrollActive() {
  if (!popEl.value || active.value < 0) return
  const el = popEl.value.querySelector(`#${uid}-opt-${active.value}`)
  if (el && typeof (el as HTMLElement).scrollIntoView === 'function') {
    ;(el as HTMLElement).scrollIntoView({ block: 'nearest' })
  }
}

/** the picker's own roving covers the arrows; the pointer picks too */
function onOptionMove(i: number) {
  active.value = i
}

/** the case scope's armed pick: the confirm strip (in place, inside
 *  the picker — one armed surface) names the run before the wire */
const pending = ref<Defect | null>(null)
// the review's note 3: a live reload moving the target while the
// strip is armed would show a stale confirm — clear it with the pick
watch(() => props.resultId, () => { pending.value = null })

/** picking: the case scope arms the run-naming confirm; the result
 *  detail's own surface attaches outright (the landed instant pick) */
function pick(d: Defect) {
  if (scoped.value) {
    pending.value = d
    return
  }
  void attach(d)
}

/** cancel returns to the picker with focus back on the combobox */
function cancelPending() {
  pending.value = null
  void nextTick(() => filterEl.value?.focus({ preventScroll: true }))
}

async function attach(d: Defect) {
  if (attaching.value) return
  attaching.value = d.id
  try {
    const link = await attachResultDefect(props.project, props.resultId, d.id)
    toast.success(`Defect ${link.title} attached as evidence.`)
    announce(`Defect ${link.title} attached as evidence.`)
    pickerOpen.value = false
    query.value = ''
    candidates.value = []
    emit('changed')
    await load()
  } catch (err) {
    toast.error(failText('Attach failed', err))
  } finally {
    attaching.value = ''
  }
}

// ── the detach verb (the secondary rows only) ──────────────────────

/** S8: arming the two-step moves focus onto the confirm control (the
 *  ConsequenceStrip law — the verb the Enter key would fire is the
 *  one under focus) */
const detachOkEls = useTemplateRef<HTMLButtonElement[]>('detachOkEls')
watch(detachArmed, async (id) => {
  if (!id) return
  await nextTick()
  detachOkEls.value?.[0]?.focus({ preventScroll: true })
})

async function detach(link: ResultDefectLink) {
  if (detaching.value) return
  detaching.value = link.defectId
  try {
    await detachResultDefect(props.project, props.resultId, link.defectId)
    toast.success(`Defect ${link.title} detached from this failure.`)
    announce(`Defect ${link.title} detached from this failure.`)
    detachArmed.value = ''
    emit('changed')
    await load()
  } catch (err) {
    toast.error(failText('Detach failed', err))
  } finally {
    detaching.value = ''
  }
}
</script>

<template>
  <section
    class="rdl"
    data-testid="result-defect-links"
    :aria-label="scoped ? `Defect links for the case's latest failure, in ${runRef}` : 'Defect links for this failure'"
  >
    <!-- THE SECTION HEAD on TorSection (add-ui-page-anatomy task 2.B,
           D7/D14): one heading case (sm/600, sentence case), the count
           as the muted badge after the label, and 0 RENDERS NOTHING
           (the stray "0" of "Latest failure in <run> 0" retires here);
           the attach picker is the section's aside action -->
    <TorSection
      class="rdl-section"
      :title="scoped ? `Latest failure in ${runRef}` : 'This failure'"
      :count="links.length"
    >
      <template #aside>
        <!-- THE HOST passes the engine's shift (fix-phone-tier-report-and-
             picker-defects, item 2; RULED THE HOST's: the engine's default is
             false and its doc says "Hosts pass the prop, never reach for the
             card or the wrapper"): bottom-end, 420 wide, the panel hung 25px
             past the LEFT edge at 390 on the report detail's mount ([-25,
             349]) and 9px on the case view's ([-9, 365]); the shift rests it
             at the 8px gutter on both mounts by this one attribute -->
        <TorPopover
          v-if="canTriage"
          v-model:open="pickerOpen"
          kind="dialog"
          label="Defects to attach"
          placement="bottom-end"
          :width="420"
          shift-into-view
        >
          <template #trigger="{ props: tp, pin }">
            <button
              v-bind="tp"
              type="button"
              class="tor-btn ghost small tor-hit tor-ring-inset"
              data-testid="result-defect-links-attach"
              :title="scoped
                ? `${attachVerb} by hand: it lands as evidence on the case's latest failure in ${runRef}, beside the primary (it survives re-triage)`
                : `${attachVerb} by hand: it lands as evidence beside the primary (it survives re-triage)`"
              @keydown.down.prevent="pin()"
              @keydown.up.prevent="pin()"
            >
              <TorIcon
                name="plus"
                :size="12"
              />
              {{ attachVerb }}
            </button>
          </template>
          <div
            ref="popEl"
            class="rdl-pop"
            data-testid="result-defect-links-picker"
          >
            <!-- THE CASE SCOPE'S CONFIRM (fix-caseview-verb): picking arms
                   the strip IN PLACE of the search (one armed surface); its
                   copy NAMES THE RUN so the implicit target is never a
                   guess. The strip owns its keys: Enter fires the focused
                   verb, Esc cancels back to the picker -->
            <ConsequenceStrip
              v-if="pending"
              class="rdl-confirm-strip"
              :label="`Attach ${pending.title} as evidence`"
              :copy="`The link lands on the case's latest failure (the one in ${runRef}) as evidence beside the primary, and survives re-triage.`"
              verb="Attach"
              tone="plain"
              :busy="attaching === pending.id"
              testid="result-defect-links-attach-confirm"
              verb-testid="result-defect-links-attach-confirm-verb"
              @confirm="attach(pending)"
              @cancel="cancelPending()"
            />
            <template v-else>
              <label class="rdl-search">
                <span class="rdl-sr">Search defects to attach</span>
                <!-- NO SEARCH BOX (the UI review's UI-F2): as `type="search"` the field carried a
                     native Escape-clear the browser fires on an IME's composing key too, and the
                     typed search was wiped under the composition (measured on the landing: the
                     panel stood, the text gone). The field is the combobox by its role; the
                     native × clear button goes with the type (the run switcher's clear verb is
                     the house pattern, a queued road if the pointer's clear is wanted here). -->
                <input
                  ref="filterEl"
                  v-model="query"
                  type="text"
                  role="combobox"
                  aria-autocomplete="list"
                  :aria-expanded="options.length > 0"
                  :aria-controls="`${uid}-list`"
                  :aria-activedescendant="activeId"
                  aria-label="Search defects to attach"
                  placeholder="Search by title or paste a defect id (dfc_…)"
                  data-testid="result-defect-links-picker-input"
                  @input="onQuery"
                  @keydown="onFilterKey"
                >
              </label>
              <p
                v-if="searching"
                class="rdl-note"
                aria-busy="true"
              >
                Searching…
              </p>
              <p
                v-else-if="displayFormPasted"
                class="rdl-note"
                data-testid="result-defect-links-picker-display-form"
              >
                That is a short display id; there is no lookup by it. Search
                the title, or paste the full id (dfc_…).
              </p>
              <p
                v-else-if="query.trim().length >= 2 && !candidates.length"
                class="rdl-note"
              >
                No matching defect.
              </p>
              <ul
                v-if="candidates.length"
                :id="`${uid}-list`"
                class="rdl-cands"
                role="listbox"
                aria-label="Defects to attach"
                data-testid="result-defect-links-picker-rows"
              >
                <li
                  v-for="(d, i) in candidates"
                  :id="`${uid}-opt-${i}`"
                  :key="d.id"
                  role="option"
                  :aria-selected="i === active"
                  class="rdl-cand"
                  :class="{ active: i === active }"
                  :data-testid="`result-defect-links-pick-${d.id}`"
                  :aria-disabled="linkedIds.has(d.id) || undefined"
                  @click="!linkedIds.has(d.id) && pick(d)"
                  @mousemove="onOptionMove(i)"
                >
                  <DefectStatusGlyph :status="d.state" />
                  <TorEntityId
                    :id="d.id"
                    kind="defect"
                    class="rdl-cand-id"
                  />
                  <span class="rdl-cand-title">{{ d.title }}</span>
                  <span class="rdl-meta tor-nums">{{ stateLabel(d.state) }} · {{ d.occurrences }}×</span>
                  <span
                    v-if="linkedIds.has(d.id)"
                    class="rdl-linked"
                  >linked</span>
                  <button
                    v-else
                    type="button"
                    class="tor-btn ghost small rdl-cand-btn tor-ring-inset"
                    :disabled="!!attaching"
                    tabindex="-1"
                    @click.stop="pick(d)"
                  >
                    {{ attaching === d.id ? 'Attaching…' : 'Attach' }}
                  </button>
                </li>
              </ul>
            </template>
          </div>
        </TorPopover>
      </template>

      <p
        v-if="loading && !links.length"
        class="rdl-note"
        aria-busy="true"
      >
        Loading links…
      </p>
      <TorErrorState
        v-else-if="errorCopy"
        :message="errorCopy.message"
        :guidance="errorCopy.guidance"
        :correlation-id="errorCopy.correlationId"
        @retry="() => void load()"
      />
      <p
        v-else-if="!links.length"
        class="rdl-note"
        data-testid="result-defect-links-empty"
      >
        <!-- the case page's heading already names the run -->
        <template v-if="scoped">
          No defect linked yet.
        </template>
        <template v-else>
          No defect routed to this failure yet.
          <span class="rdl-dim">Automatic matching picks one primary; attach evidence by hand beside it.</span>
        </template>
      </p>

      <template v-else>
        <!-- THE defect: the match row (the primary automation chose) -->
        <router-link
          v-if="primary"
          class="rdl-primary tor-ring-inset"
          :to="{ name: 'defect-detail', params: { ...projectParams(project), defectId: primary.defectId } }"
          :data-testid="`result-defect-links-primary-${primary.defectId}`"
          :title="`${primary.title}\n${primary.defectId} · ${LINK_KIND_TITLES.match}`"
        >
          <DefectStatusGlyph :status="primary.state" />
          <TorEntityId
            :id="primary.defectId"
            kind="defect"
            :state="primary.state"
            class="rdl-id"
          />
          <span class="rdl-title">{{ primary.title }}</span>
          <span class="rdl-kind">the defect</span>
          <!-- round 3's P2: the state word rides the glyph beside the id —
                 the meta never repeats it (the "New · New · linked" double) -->
          <span class="rdl-meta tor-nums">linked {{ relTime(primary.createdAt) }}</span>
        </router-link>

        <!-- the evidence rows: manual secondaries + custom links, chips
               with their title (a step quieter than the primary) + their
               kind in words + the detach verb (the match row is
               automation's, never offered here) -->
        <ul
          v-if="evidence.length"
          class="rdl-evi"
          data-testid="result-defect-links-evidence"
        >
          <li
            v-for="l in evidence"
            :key="l.defectId + l.kind"
            class="rdl-chiprow"
            :data-testid="`result-defect-links-chip-${l.defectId}`"
            :title="`${l.title}\n${l.defectId} · ${LINK_KIND_TITLES[l.kind]}`"
          >
            <TorEntityId
              :id="l.defectId"
              kind="defect"
              :state="l.state"
              variant="chip"
              glyph
              :project="project"
              class="rdl-chipid"
            />
            <span class="rdl-evi-title">{{ l.title }}</span>
            <span class="rdl-kind">{{ LINK_KIND_LABELS[l.kind] }}</span>
            <span class="rdl-when tor-nums">{{ relTime(l.createdAt) }}</span>
            <span
              v-if="canTriage && detachArmed !== l.defectId"
              class="rdl-x-wrap"
            >
              <button
                type="button"
                class="tor-btn ghost small rdl-x tor-ring-inset tor-hit-square"
                :aria-label="`Detach ${l.title} from this failure`"
                :data-testid="`result-defect-links-detach-${l.defectId}`"
                title="Detach this evidence link (the primary is not detachable here)"
                @click="detachArmed = l.defectId"
              >
                <TorIcon
                  name="x"
                  :size="12"
                />
              </button>
            </span>
            <span
              v-else-if="detachArmed === l.defectId"
              class="rdl-confirm"
              :data-testid="`result-defect-links-detach-confirm-${l.defectId}`"
            >
              <span class="rdl-confirm-copy">Detach {{ l.title }} from this failure?</span>
              <button
                ref="detachOkEls"
                type="button"
                class="tor-btn ghost small rdl-x tor-ring-inset"
                :disabled="detaching === l.defectId"
                :data-testid="`result-defect-links-detach-ok-${l.defectId}`"
                @click="detach(l)"
              >
                {{ detaching === l.defectId ? 'Detaching…' : 'Detach' }}
              </button>
              <button
                type="button"
                class="tor-btn ghost small tor-ring-inset"
                :disabled="detaching === l.defectId"
                data-testid="result-defect-links-detach-cancel"
                @click="detachArmed = ''"
              >
                Keep
              </button>
            </span>
          </li>
        </ul>
      </template>
    </TorSection>
  </section>
</template>

<style scoped>
.rdl {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
}
/* the section head is TorSection's (add-ui-page-anatomy task 2.B, D7/
   D14): the one heading case, the count badge (nothing at 0), the
 * attach picker as the aside; the run ref of the case scope is the
 * title's own text and wraps anywhere (run refs can be long) */
.rdl-section :deep(.tor-section-label) {
  overflow-wrap: anywhere;
  white-space: normal;
}
.rdl-confirm-strip {
  margin: 0;
}
.rdl-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
.rdl-dim {
  display: block;
  color: var(--color-text-muted);
}
/* the match row: THE defect — the rdt-row rhythm, tonally heavier.
 * Round 3's P1-10: the row WRAPS before anything passes the edge —
 * the title keeps its one-line ellipsis while it has room, and the
 * meta drops to its own line at narrow widths instead of pushing
 * past the row (the same fit ladder the chip rows use) */
.rdl-primary {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
  min-width: 0;
  padding: 6px 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  text-decoration: none;
}
.rdl-primary:hover {
  background: var(--color-control-bg-hover);
}
.rdl-id {
  flex: none;
  font-size: var(--tor-text-xs);
}
.rdl-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--tor-text-sm);
}
.rdl-kind {
  flex: none;
  padding: 0 6px;
  border-radius: var(--tor-radius-pill);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-min);
  white-space: nowrap;
}
/* fix-contrast-sites-3: the match row's kind badge reads the NAV ACTIVE ink
 * under the pointer (the R0-d step the nav's active ink and the compare
 * base chip took: audit cluster 2). There the badge's accent wash stacks on
 * the row's hover wash, and the accent ink read 4.27:1 in the dark theme
 * (axe 4.24); the nav active ink is the same teal-700 in the light theme (no
 * pixel moves there: 4.97:1) and one step lighter in dark (spring-400 for
 * spring-500): 5.04:1. At rest the badge keeps the accent ink (5.35:1 light
 * and 4.90:1 dark, over AA). Not the primary tier: an accent word keeps its
 * family — the house's remedy for an accent ink on a stacked fill is the
 * family's lighter step. The evidence rows' kind labels sit outside this
 * row and keep their muted tier */
.rdl-primary:hover .rdl-kind {
  color: var(--color-nav-item-text-active);
}
.rdl-meta {
  flex: none;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
  white-space: nowrap;
}
/* the evidence chips */
.rdl-evi {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.rdl-chiprow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
  min-width: 0;
}
/* coarse: a row per link stands 44, so one Detach's 44px square never
 * takes a tap of the next row's (openspec fix-touch-floors R4) */
@media (pointer: coarse) {
  .rdl-chiprow {
    min-height: 44px;
  }
}
.rdl-chipid {
  flex: none;
}
/* U11 + round 3's P1-10: the evidence title's name-fit ladder — one
 * ellipsized line while it has room, but never squeezed to a
 * non-answer like "(\u2026": below a readable floor it drops to its
 * own full-width line (the row wraps) and ellipsizes against the
 * whole row instead */
.rdl-evi-title {
  flex: 1;
  min-width: 14ch;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.rdl-chiprow .rdl-kind {
  background: none;
  color: var(--color-text-muted);
  padding: 0;
}
.rdl-when {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.rdl-x-wrap,
.rdl-confirm {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.rdl-confirm-copy {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
  white-space: nowrap;
}
/* the verbs ride the base families (.tor-btn ghost small); the one
 * local law is the detach hover's danger ink */
.rdl-x:hover:not(:disabled) {
  color: var(--color-intent-danger-text);
}
/* the picker panel (inside the popover engine's chrome) */
.rdl-pop {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  min-width: 0;
}
.rdl-search input {
  width: 100%;
  height: 28px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
}
/* L14: no local focus rule at all — base.css's :focus-visible ring
 * owns the input's focus (the customs-UI landing left an outline:none
 * here: a suppressed ring with no replacement, the exact hole L14
 * bans; the mask-fix lane's gate caught it) */
.rdl-sr {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
  white-space: nowrap;
}
.rdl-cands {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  max-height: 220px;
  overflow-y: auto;
}
.rdl-cand {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
  padding: 4px 2px;
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.rdl-cand:last-child {
  border-bottom: 0;
}
.rdl-cand.active {
  background: var(--color-control-bg-hover);
}
.rdl-cand[aria-disabled='true'] {
  cursor: default;
  opacity: 0.7;
}
.rdl-cand-id {
  flex: none;
}
.rdl-cand-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rdl-cand-btn {
  flex: none;
}
/* fix-contrast-sites-3: the Attach verb's label reads the PRIMARY tier on the
 * cursor's row. There the row's hover wash and the verb's own rest wash stack
 * (the ghost button's rest fill over the row's), and the family's rest label
 * — the secondary tier — read 3.24:1 dark and 5.44:1 light on that stack
 * over the panel's overlay. The cursor's row IS the row's hover state (the
 * keyboard's cursor and the pointer's are one), and the ghost family's own
 * pairing for a label on a hover wash is the primary tier (its hover rule):
 * 5.02:1 dark and 11.04:1 light. The label is an imperative, not a state;
 * the verb's own hover rule (the family's, in base.css) is untouched */
.rdl-cand.active .rdl-cand-btn {
  color: var(--color-text-primary);
}
/* fix-l21-muted-words-on-class-fills: the linked mark keeps the MUTED tier:
 * it renders exactly on the options that are aria-disabled='true' (the
 * defects already linked: the row's attribute and the mark's condition name
 * the one expression), an inactive component's text outside the contrast
 * requirement (WCAG 1.4.3's exception), the muted-on-fill law's own disabled
 * grammar (L21, as CustomRuleControls.vue spells .na:disabled). The selector
 * spells that row, so the fill that reaches it (the keyboard's cursor walks
 * the disabled rows too) reads as the disabled grammar's and never as a
 * muted word on an enabled row. No step-up: at the row's 0.7 opacity no tier
 * reaches 4.5:1 (2.61:1 muted and 3.09:1 secondary in the dark theme, 2.73:1
 * and 3.28:1 in the light) */
.rdl-cand[aria-disabled='true'] .rdl-linked {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
/* fix-entity-id-prefix-on-fill: the id's prefix steps to the secondary tier on
 * every fill that reaches it (L21, the muted-on-fill law — a child's word
 * under a host's fill; the per-file scanner cannot see it). THE SHAPE: the
 * step-up stands in the fill's own file and reaches the id's ROOT
 * (`.tor-eid` carries the prefix's ink; the prefix span declares none), so
 * no `:deep()` and no host class in the primitive. The cursor's row (the
 * keyboard's cursor and the pointer's are one state): 4.74:1 → 6.37:1 light
 * and 3.67:1 → 4.56:1 dark on the hover fill over the panel's overlay; the
 * match row (a fill AT REST, its `:hover` covered by the same step-up's
 * specificity): 4.42:1 → 5.94:1 light at rest and 4.09:1 → 5.50:1 under the
 * pointer (5.72:1 → 7.11:1 and 4.93:1 → 6.12:1 dark). The aria-disabled row
 * reaches the step-up harmlessly: at its 0.7 opacity neither tier clears
 * 4.5:1 (the disabled grammar's exemption). `.rdl-cand-id` declares no
 * colour: the root's tier is the primitive's alone */
.rdl-cand.active .tor-eid,
.rdl-primary .tor-eid {
  color: var(--color-text-secondary);
}
</style>
