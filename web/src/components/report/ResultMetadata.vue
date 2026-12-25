<script setup lang="ts">
/**
 * ResultMetadata (openspec improve-test-view-results-first, R6): what
 * describes the test, whole and in a fixed order: Tags, Description,
 * Labels, Links, Identity, Environment. Each part renders only when it
 * has content, and none is cut behind a show-more: nothing stands below
 * it that a cap would protect.
 *
 * The detail mounts it on the Metadata tab's first visit, so the test
 * case's description (the stand-in while the result's document carries
 * none) is read then and not before.
 */
import { computed, ref, watch } from 'vue'
import { api, ApiError } from '@/api/client'
import type { CaseDescription, ResultDetail } from '@/api/types'
import { failText } from '@/lib/errorText'
import { safeHref } from '@/lib/safeUrl'
import { ENTITY_GLYPH } from '@/lib/glyphs'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import TorCopyButton from '@/components/ui/TorCopyButton.vue'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import MetadataSection from './MetadataSection.vue'
import TagLabelPopup from './TagLabelPopup.vue'
import DescriptionSection from './DescriptionSection.vue'

const props = defineProps<{
  doc: ResultDetail
  project: string
  resultId: string
  testrunId: string
  caseId: string
  /** the tag and label popups offer Filter (the report has a search bar) */
  offerFilterTags?: boolean
  /** the operator's label kinds: the hidden ones never render */
  registryKinds: Map<string, { hidden?: boolean }>
}>()

const emit = defineEmits<{ 'filter-tag': [token: string] }>()

const hidden = (kind: string) => !!props.registryKinds.get(kind)?.hidden

// --- tags --------------------------------------------------------------------

const tags = computed(() => (hidden('tag') ? [] : props.doc.groupedLabels?.tag ?? []))

/** one popup at a time; TorPopover owns outside-close, Esc and focus */
const openTag = ref('')
function closeTagPopup() {
  openTag.value = ''
}
function onFilter(token: string) {
  if (props.offerFilterTags) emit('filter-tag', token)
  closeTagPopup()
}

// --- the description ---------------------------------------------------------

const caseText = ref('')
const failure = ref('')
let seq = 0

/** the test case's description; a 404 (no such surface) and an empty
 *  answer are no part at all, any other failure names itself */
async function readCaseDescription() {
  const mine = ++seq
  caseText.value = ''
  failure.value = ''
  if (props.doc.description || !props.caseId) return
  try {
    const env = await api<{ data?: CaseDescription }>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/testcases/${encodeURIComponent(props.caseId)}/description`,
    )
    if (mine === seq) caseText.value = env.data?.description ?? ''
  } catch (err) {
    if (mine !== seq || (err instanceof ApiError && err.status === 404)) return
    failure.value = failText('The description did not load', err)
  }
}
watch(() => [props.project, props.caseId], () => void readCaseDescription(), { immediate: true })

const description = computed(() => props.doc.description || caseText.value)

// --- labels ------------------------------------------------------------------

/** who cares, how much, at which level; what it covers; where it lives;
 *  every other name alphabetically */
const LABEL_ORDER = ['severity', 'owner', 'layer', 'epic', 'feature', 'story', 'parentSuite', 'suite', 'subSuite']
const rank = (name: string) => {
  const at = LABEL_ORDER.indexOf(name)
  return at < 0 ? LABEL_ORDER.length : at
}
const labelRows = computed(() =>
  Object.entries(props.doc.groupedLabels ?? {})
    .filter(([name]) => name !== 'tag' && !hidden(name))
    .map(([name, values]) => ({ name, values }))
    .sort((a, b) => rank(a.name) - rank(b.name) || a.name.localeCompare(b.name)),
)

// --- links, identity, environment --------------------------------------------

/** Allure's glyph per link type: issue, test case, anything else */
const linkGlyph = (type?: string) =>
  type === 'issue' ? ENTITY_GLYPH.defects : type === 'tms' ? 'list' : 'link'

const suitePath = computed(() => (props.doc.breadcrumbs?.[0] ?? []).join(' / '))

const environmentRows = computed(() =>
  props.doc.environment ? [{ name: 'environment', values: [props.doc.environment] }] : [],
)
</script>

<template>
  <MetadataSection
    v-if="tags.length"
    title="Tags"
    :count="tags.length"
    data-testid="composed-tags"
  >
    <template #body>
      <div
        class="tags-below"
        data-testid="result-tags"
      >
        <span
          v-for="t in tags"
          :key="t"
          class="tag-anchor"
        >
          <TorPopover
            :open="openTag === t"
            kind="menu"
            :label="`Actions for ${t}`"
            placement="bottom-start"
            @update:open="(on: boolean) => (on ? (openTag = t) : openTag === t && closeTagPopup())"
          >
            <template #trigger="{ props: tp }">
              <button
                v-bind="tp"
                type="button"
                class="tag-chip"
                :title="t"
                :data-testid="`result-tag-${t}`"
              ><span class="chip-paint">{{ t }}</span></button>
            </template>
            <TagLabelPopup
              :text="t"
              :token="offerFilterTags ? `tag:${t}` : undefined"
              @filter="onFilter"
              @close="closeTagPopup"
            />
          </TorPopover>
        </span>
      </div>
    </template>
  </MetadataSection>

  <DescriptionSection
    v-if="description"
    :description="description"
    :source="doc.description ? undefined : 'From the test case'"
    :fs-key="resultId"
  />
  <section
    v-else-if="failure"
    class="desc-failed"
    aria-label="Description"
    data-testid="result-description"
  >
    <p role="alert">
      {{ failure }}
    </p>
    <button
      type="button"
      class="retry tor-hit tor-ring-inset"
      data-testid="result-description-retry"
      @click="readCaseDescription()"
    >
      Retry
    </button>
  </section>

  <MetadataSection
    v-if="labelRows.length"
    title="Labels"
    :rows="labelRows"
    :limit="labelRows.length"
    :filter-enabled="offerFilterTags"
    wrap
    data-testid="composed-properties"
    @filter="onFilter"
  />

  <MetadataSection
    v-if="doc.links?.length"
    title="Links"
    :count="doc.links.length"
    data-testid="composed-links"
  >
    <template #body>
      <div class="chips">
        <template
          v-for="l in doc.links"
          :key="`${l.name}-${l.url}`"
        >
          <a
            v-if="safeHref(l.url)"
            class="link-chip"
            :href="safeHref(l.url)"
            target="_blank"
            rel="noopener noreferrer"
          ><span class="chip-paint"><TorIcon
            :name="linkGlyph(l.type)"
            :size="12"
          /><span class="link-text">{{ l.name || l.url }}</span></span></a>
          <span
            v-else
            class="link-chip inert"
            title="non-http link not made clickable"
          ><span class="chip-paint"><TorIcon
            :name="linkGlyph(l.type)"
            :size="12"
          /><span class="link-text">{{ l.name || l.url }}</span></span></span>
        </template>
      </div>
    </template>
  </MetadataSection>

  <MetadataSection
    title="Identity"
    :counter="false"
    data-testid="composed-identity"
  >
    <template #body>
      <dl class="identity">
        <template v-if="doc.fullName">
          <dt>Full name</dt>
          <dd class="identity-control">
            <span
              class="identity-fullname"
              data-testid="identity-fullname"
            >{{ doc.fullName }}</span>
            <TorCopyButton
              class="identity-copy"
              data-testid="identity-fullname-copy"
              :text="doc.fullName"
              icon-only
              label="Copy full name"
              aria-label="Copy full name from Identity"
            />
          </dd>
        </template>
        <template v-if="suitePath">
          <dt>Suite</dt>
          <dd>{{ suitePath }}</dd>
        </template>
        <dt>Result</dt>
        <dd class="identity-control">
          <TorEntityId
            :id="resultId"
            kind="result"
            action="copy"
          />
        </dd>
        <template v-if="caseId">
          <dt>Test case</dt>
          <dd class="identity-control">
            <TorEntityId
              :id="caseId"
              kind="case"
              action="copy"
            />
          </dd>
        </template>
        <dt>Test run</dt>
        <dd class="identity-control">
          <TorEntityId
            :id="testrunId"
            kind="run"
            action="copy"
          />
        </dd>
      </dl>
    </template>
  </MetadataSection>

  <MetadataSection
    v-if="environmentRows.length"
    title="Environment"
    :rows="environmentRows"
    wrap
    data-testid="composed-environment"
  />
</template>

<style scoped>
/* the tag chips: 8px apart, as the standing requirement pins them */
.tags-below {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  min-height: 22px;
}
.tag-anchor {
  position: relative;
  display: inline-flex;
  min-width: 0;
  max-width: 100%;
}
/* a chip is a control around its paint: the button or the link is the tap
 * target (44px under a coarse pointer), the inner span wears the chip */
.tag-chip {
  display: inline-flex;
  align-items: center;
  padding: 0;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-intent-primary-text);
  font: inherit;
  font-size: var(--tor-text-2xs);
  max-width: 100%;
  cursor: pointer;
}
.tag-chip .chip-paint {
  display: inline-flex;
  align-items: center;
  min-width: 0;
  min-height: 22px;
  padding: 1px 8px;
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
  overflow-wrap: anywhere;
}
.tag-chip:hover .chip-paint {
  filter: brightness(0.97);
}

.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.link-chip {
  display: inline-flex;
  align-items: center;
  border-radius: var(--tor-radius-control);
  color: var(--color-link-text);
  font-size: var(--tor-text-xs);
  text-decoration: none;
  max-width: 100%;
  min-width: 0;
}
.link-chip .chip-paint {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
  padding: 2px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
}
.link-chip:hover {
  color: var(--color-link-text-hover);
}
.link-chip.inert {
  color: var(--color-text-muted);
  cursor: default;
}
.link-text {
  min-width: 0;
  overflow-wrap: anywhere;
}

/* key and value in two columns; one column on a phone. The values stand
 * where the other sections' values stand: those sit in one of two columns
 * 5% apart (47.5% each), their name 30% of it and the gap 10% of it */
.identity {
  display: grid;
  grid-template-columns: minmax(0, 14.25%) minmax(0, 1fr);
  column-gap: 4.75%;
  row-gap: var(--tor-space-2);
  align-items: baseline;
  margin: 0;
  font-size: var(--tor-text-sm);
  line-height: 1.25;
}
.identity dt {
  color: var(--color-text-secondary);
}
.identity dd {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  margin: 0;
  min-width: 0;
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}
/* a full name is one long word: it breaks at any character */
.identity-fullname {
  min-width: 0;
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  overflow-wrap: anywhere;
}
.identity-copy {
  flex: none;
}

.desc-failed {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--tor-space-2);
  padding-bottom: 12px;
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-sm);
  color: var(--color-intent-danger-text);
}
.desc-failed p {
  margin: 0;
}
.retry {
  height: 26px;
  padding: 0 11px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}

/* 44px where a tap lands, the paint unchanged (STYLEGUIDE "A11y floors").
 * A chip stands in a wrapped row, where a later row's inset would eat an
 * earlier one: its transparent control takes the floor. The copy button is
 * a 24px icon trigger: its inset reaches 44 both ways. An id brings its own
 * inset (TorEntityId), so its row holds the height that inset needs */
@media (pointer: coarse) {
  .tag-chip,
  a.link-chip {
    min-width: 44px;
    min-height: 44px;
  }
  .identity-control {
    min-height: 44px;
  }
  .identity-copy {
    position: relative;
  }
  .identity-copy::before {
    content: '';
    position: absolute;
    inset: calc(50% - 22px);
  }
}
@media (max-width: 640px) {
  .identity {
    grid-template-columns: minmax(0, 1fr);
    row-gap: 2px;
  }
  .identity dd {
    margin-bottom: var(--tor-space-2);
  }
}
</style>
