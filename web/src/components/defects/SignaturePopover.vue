<script setup lang="ts">
/**
 * SignaturePopover (openspec add-defect-pattern-ui): "the fingerprint
 * explained in plain sight" per defect AND per triage suggestion. A
 * popover, never a modal: the normalized signature lines, the generated
 * message/trace regexes, recent matching examples, the token legend, and
 * (for overridden defects) the precedence rule: overrides match first,
 * computed fingerprints after, the human edit is authoritative.
 */
import { computed, ref } from 'vue'
import { NPopover } from 'naive-ui'
import type { DefectOccurrence } from '@/api/types'
import { relTime } from '@/lib/format'
import { shortRunId } from '@/lib/runIdentity'
import TorIcon from '@/components/TorIcon.vue'
import type { PatternOverrideView, SignatureInfo, SignaturePattern } from './signature'

const props = withDefaults(
  defineProps<{
    /** 'defect' shows recent matching examples; 'suggestion' shows the raw sample */
    variant: 'defect' | 'suggestion'
    signature?: SignatureInfo
    /** the generated regex pair (defect: from the payload; suggestion: client-side) */
    generated: SignaturePattern
    /** defect variant: 'computed' | 'override' */
    matchSource?: string
    /** defect variant: present while overridden */
    patternOverride?: PatternOverrideView
    /** defect variant: the most recent occurrences (the matching examples) */
    occurrences?: DefectOccurrence[]
    /** the example failure text (defect: the stored sample message) */
    sampleMessage?: string
    sampleTrace?: string
    /** suggestion variant: the message-tier merge candidate */
    mergeCandidateId?: string
  }>(),
  {
    signature: undefined,
    occurrences: () => [],
    matchSource: undefined,
    patternOverride: undefined,
    sampleMessage: '',
    sampleTrace: '',
    mergeCandidateId: '',
  },
)

const show = ref(false)

const overridden = computed(() => props.variant === 'defect' && props.matchSource === 'override')
const sigLines = computed(() => props.signature ?? null)
const examples = computed(() => props.occurrences.slice(0, 3))
</script>

<template>
  <NPopover
    v-model:show="show"
    trigger="click"
    placement="bottom-start"
    :show-arrow="false"
    style="max-width: 480px"
  >
    <template #trigger>
      <button
        class="sig-chip"
        type="button"
        data-testid="signature-popover-trigger"
        :aria-expanded="show"
        aria-haspopup="dialog"
        :aria-label="`Explain the signature: the normalized failure lines this ${variant} matches on`"
        :title="`The fingerprint explained: normalized signature lines, generated regexes, recent examples`"
      >
        <TorIcon
          name="tag"
          :size="11"
        />
        signature
      </button>
    </template>
    <div
      class="sig-pop"
      data-testid="signature-popover"
      role="dialog"
      aria-label="The signature explained: normalized lines, generated regexes, matching examples"
    >
      <p class="sig-title">
        The signature, in plain sight
      </p>
      <p
        v-if="!sigLines"
        class="sig-note"
      >
        No stored signature: this {{ variant }} was recorded before signature
        transparency, or carries no failure text.
      </p>
      <template v-else>
        <div class="sig-block">
          <p class="sig-label">
            Normalized signature
          </p>
          <pre class="sig-mono"><code v-if="sigLines.status">status  {{ sigLines.status }}
</code><template
v-for="(l, i) in sigLines.message"
:key="'m' + i"
><code>message {{ l }}
</code></template><template
v-for="(l, i) in sigLines.trace"
:key="'t' + i"
><code>trace   {{ l }}
</code></template></pre>
          <p class="sig-note">
            Numbers, uuids, timestamps, hex runs and durations collapse to
            &lt;n&gt;, &lt;uuid&gt;, &lt;ts&gt;, &lt;hex&gt;, &lt;dur&gt; before hashing, so the
            same failure matches under fresh noise. Vendor frames are excluded.
          </p>
        </div>
        <div class="sig-block">
          <p class="sig-label">
            Generated regexes (what would match)
          </p>
          <p
            v-if="!generated.message && !generated.trace"
            class="sig-note"
          >
            The signature has no matchable lines, so no regex is generated.
          </p>
          <dl class="sig-dl">
            <div v-if="generated.message">
              <dt>message</dt>
              <dd class="sig-mono">
                {{ generated.message }}
              </dd>
            </div>
            <div v-if="generated.trace">
              <dt>trace</dt>
              <dd class="sig-mono">
                {{ generated.trace }}
              </dd>
            </div>
          </dl>
          <p class="sig-note">
            Each side matches the failure's halfway form (lowercased, quotes
            stripped, whitespace collapsed); an empty side is a wildcard.
          </p>
        </div>
        <div
          v-if="variant === 'defect' && examples.length"
          class="sig-block"
        >
          <p class="sig-label">
            Recent matching examples
          </p>
          <ul class="sig-examples">
            <li
              v-for="o in examples"
              :key="o.resultId"
              class="tor-nums"
              :title="o.testrunId"
            >
              case {{ o.caseId.slice(0, 10) }} · test run {{ shortRunId(o.testrunId) }} · {{ relTime(o.createdAt) }}
            </li>
          </ul>
        </div>
        <div
          v-if="sampleMessage || sampleTrace"
          class="sig-block"
        >
          <p class="sig-label">
            {{ variant === 'defect' ? 'Sample message' : 'Raw sample' }}
          </p>
          <pre
            v-if="sampleMessage"
            class="sig-mono"
          >{{ sampleMessage }}</pre>
          <details v-if="sampleTrace">
            <summary>sample trace</summary>
            <pre class="sig-mono">{{ sampleTrace }}</pre>
          </details>
        </div>
      </template>
      <div
        v-if="overridden"
        class="sig-block"
        data-testid="signature-precedence"
      >
        <p class="sig-label">
          Matching precedence (this defect is overridden)
        </p>
        <p class="sig-note">
          Pattern overrides match first, computed fingerprints after: the
          human edit is authoritative. While overridden, this defect's
          computed fingerprint is unclaimed: failures of the abandoned
          shape open fresh suggestions, they never re-attach (no
          resurrection). Clearing the override restores the computed claim.
        </p>
        <p
          v-if="patternOverride && patternOverride.updatedBy"
          class="sig-note tor-nums"
        >
          Overridden by {{ patternOverride.updatedBy }}
          <template v-if="patternOverride.updatedAt">
            · {{ relTime(patternOverride.updatedAt) }}
          </template>
        </p>
      </div>
      <p
        v-if="variant === 'suggestion' && mergeCandidateId"
        class="sig-note"
      >
        Same normalized message as defect {{ mergeCandidateId.slice(0, 10) }},
        different surviving trace: confirming merges (attach + case link)
        and never rewrites that defect's fingerprint.
      </p>
    </div>
  </NPopover>
</template>

<style scoped>
.sig-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 20px;
  padding: 0 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-2xs);
  cursor: pointer;
  vertical-align: middle;
}
.sig-chip:hover {
  color: var(--color-text-primary);
  border-color: var(--color-border-default);
}
.sig-chip:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}

.sig-pop {
  display: flex;
  flex-direction: column;
  gap: 10px;
  max-width: 460px;
  font-size: var(--tor-text-sm);
}
.sig-title {
  margin: 0;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.sig-block {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.sig-label {
  margin: 0;
  font-size: var(--tor-text-2xs);
  font-weight: 600;
  color: var(--color-text-secondary);
}
.sig-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.sig-mono {
  margin: 0;
  padding: 6px 8px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
  color: var(--color-text-primary);
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  max-height: 160px;
  overflow: auto;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.sig-dl {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin: 0;
}
.sig-dl dt {
  font-size: var(--tor-text-2xs);
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.sig-dl dd {
  margin: 0;
}
.sig-examples {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.sig-pop summary {
  cursor: pointer;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
</style>
