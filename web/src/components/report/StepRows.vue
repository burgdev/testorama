<script setup lang="ts">
/**
 * StepRows (milestone 2, Awesome parity rework): the test body rendered
 * like web-awesome's TrStep/TrBodyItems — one row per step:
 *   [chevron (expandable)] [TreeItemIcon] [number] [name] [counts]
 * with hairline separators between siblings, 32px min-height rows, row
 * hover, and nested content indented under its parent (Awesome's
 * `padding-left: 24px` + border-top pattern). The status ICON (the
 * package's TreeItemIcon) replaces the old StatusLabel pill — the exact
 * atom Awesome's step rows use, and the sonnet critique's #4 (the failed
 * StatusLabel rendered a flag-shaped ribbon, unlike the compact icon row
 * Awesome shows).
 *
 * THE ICON LAW (add-web-scale, the owner 2026-11-22): "for the status
 * quick filter and testrunsteps use the icons, not capital letters" —
 * the TreeItemIcon shape is the step glyph at EVERY tier, compact
 * included. The mobile report pass's StatusLetter swap is superseded on
 * this surface (the tree ROWS keep their letter: the row anatomy law).
 *
 * Step parameters render as quiet mono rows under the step name when
 * expanded (Awesome's TrStepParameters: a one-column MetadataList), not
 * chips — quieter than the old secondary-skin Tag pills.
 *
 * Attachment children ride the same `steps` array (type:'attachment' +
 * link) and render AttachmentChip's row form (inline open via the served
 * mount).
 *
 * A row is expandable when it holds a child step, an attachment or an
 * error of its own (hasStepContent); parameters alone read inline. The
 * <summary> is the ONE control of a row: its caret is a decorative glyph,
 * never a second focusable element inside it (their ArrowButton there was
 * a nested-interactive and aria-hidden-focus violation).
 *
 * Expansion (stepExpansion.ts, the awesome port): the vendored report's
 * default policy `expand_failed_only` — every step on the path to a
 * failed/broken step starts OPEN; user toggles are remembered PER RESULT
 * and survive switching results and back (user order: exactly as in
 * allure awesome, read from their stepTreeExpansion.ts).
 */
import type { ViewerStep } from '@/api/types'
import { computed } from 'vue'
import { allureDuration } from '@/lib/format'
import { PreactIsland } from '@/lib/preactIsland'
import { TreeItemIcon } from '@allurereport/web-components/core'
import AttachmentChip from './AttachmentChip.vue'
import TracebackView from './TracebackView.vue'
import { expansionOf, hasStepContent } from './stepExpansion'
import { subtreeWindow } from './stageTiming'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorStatusCount from '@/components/ui/TorStatusCount.vue'
import TorCopyButton from '@/components/ui/TorCopyButton.vue'
import type { TorStatusKey } from '@/components/ui/torStatusCount.types'

const props = defineProps<{
  steps: ViewerStep[]
  testrunId: string
  resultId: string
  /** the stable identity the per-result expansion state keys on —
   *  switching results and back KEEPS the user's place (awesome parity) */
  resultUid: string
  /** the step a link points at (R8), marked in its tree */
  linked?: ViewerStep | null
  /** the URL of a step's link; absent where the page offers none */
  linkFor?: (stepId: string) => string
}>()

function isAttachment(s: ViewerStep): boolean {
  return s.type === 'attachment' && !!s.link
}

function paramText(v: unknown): string {
  return String(v ?? '')
}

/** Counts all nested steps under `step` recursively (Awesome's
 * countDescendantSteps — exact source parity) */
function countDescendantSteps(step: ViewerStep): number {
  return (step.steps ?? []).reduce((count: number, child: ViewerStep) => {
    if (child.type === 'attachment') return count
    return count + 1 + countDescendantSteps(child)
  }, 0)
}

/** Counts all nested attachments recursively (Awesome's
 * countDescendantAttachments — exact source parity) */
function countDescendantAttachments(step: ViewerStep): number {
  return (step.steps ?? []).reduce((count: number, child: ViewerStep) => {
    if (child.type === 'attachment') return count + 1
    return count + countDescendantAttachments(child)
  }, 0)
}

/** the non-passed statuses a row reports, in this order */
const NOT_PASSED: TorStatusKey[] = ['failed', 'broken', 'skipped', 'unknown']

/** how many steps under `step`, at any depth, did not pass, per status
 *  (the vendored row's step info): a closed row says what it hides. An
 *  attachment has no status and is counted by the paperclip alone. */
function statusCounts(step: ViewerStep): { status: TorStatusKey; count: number }[] {
  const counts = new Map<TorStatusKey, number>()
  const walk = (steps: ViewerStep[]) => {
    for (const child of steps) {
      if (child.type === 'attachment') continue
      const status = NOT_PASSED.find((s) => s === child.status) ?? (child.status === 'passed' ? undefined : 'unknown')
      if (status) counts.set(status, (counts.get(status) ?? 0) + 1)
      walk(child.steps ?? [])
    }
  }
  walk(step.steps ?? [])
  return NOT_PASSED.filter((s) => counts.has(s)).map((status) => ({ status, count: counts.get(status)! }))
}

/** step duration — the VENDORED formatter (format.ts allureDuration,
 * extracted from the awesome dist): undefined → "unknown", <0.5ms →
 * "0s", else the two-unit "12s 340ms" rhythm. A COLLAPSED parent
 * shows the SUBTREE TOTAL (the window its children span — the ruling
 * in the change's spec): a collapsed row must answer "how long is
 * hidden in here", and the parent's own duration under-reports when
 * the adapter timed the children but not the parent. */
function stepDuration(step: ViewerStep, open: boolean): string {
  if (!open && step.steps?.length) {
    const w = subtreeWindow([step])
    if (w && w.stop > w.start) return allureDuration(w.stop - w.start)
  }
  return allureDuration(step.duration)
}

/** THE FIXTURE FADE (fix-report-steps): the SYNTHESIS marks shared
 *  stages (`shared: true` on the node — a window re-listed by ≥2
 *  results of the run AND outside this result's own window; the
 *  cross-result identity is what a naive window comparison cannot
 *  prove — function-scoped fixtures run ADJACENT to the result window
 *  and would over-fade). Only the stage ROOT carries the flag; the
 *  whole subtree fades through the DOM. */
function isSharedStage(step: ViewerStep): boolean {
  return step.shared === true
}

/** per-result expansion (stepExpansion.ts): the awesome policy
 * (expand_failed_only — the full path to a failed step starts open) with
 * user toggles remembered PER RESULT, surviving result switches */
const expansion = computed(() => expansionOf(props.resultUid))

const rows = computed(() => {
  return props.steps.map((step, i) => {
    return { step, open: expansion.value.isOpen(step, i) }
  })
})

function toggleStep(step: ViewerStep, index: number) {
  expansion.value.toggle(step, index)
}
</script>

<template>
  <ul class="rows">
    <li
      v-for="(row, i) in rows"
      :key="row.step.stepId || `${i}-${row.step.name}`"
      class="row"
      :class="{ 'shared-fixture': isSharedStage(row.step), 'offers-link': linkFor && row.step.stepId }"
      :data-shared="isSharedStage(row.step) || undefined"
      :data-linked="(linked && row.step === linked) || undefined"
    >
      <!-- the row's link (R8): beside the row's own control, never inside
           it, and ahead of it in the DOM so that focus meets it before the
           rows below -->
      <span
        v-if="linkFor && row.step.stepId && !isAttachment(row.step)"
        class="step-link"
        data-testid="step-link-copy"
      >
        <TorCopyButton
          :text="linkFor(row.step.stepId)"
          label="Copy link to this step"
          icon-only
        />
      </span>

      <!-- attachment child: a full-width row (Awesome's TrAttachment) -->
      <AttachmentChip
        v-if="isAttachment(row.step)"
        :testrun-id="testrunId"
        :result-id="resultId"
        :link="row.step.link!"
        :index="i + 1"
      />

      <!-- step with something inside -->
      <details
        v-else-if="hasStepContent(row.step)"
        class="step"
        :open="row.open || undefined"
        data-testid="step-branch"
      >
        <summary
          class="step-head"
          @click.prevent="toggleStep(row.step, i)"
        >
          <span
            class="step-caret"
            aria-hidden="true"
          >
            <TorIcon
              :name="row.open ? 'chevron-down' : 'chevron-right'"
              :size="12"
            />
          </span>
          <span class="step-ico-slot">
            <PreactIsland
              class="step-icon"
              :comp="TreeItemIcon"
              :island-props="{ status: row.step.status || 'unknown' }"
            />
          </span>
          <!-- their TrStepHeader pattern: a sequential Code-style index
               after the status icon (user round 13: read their code) -->
          <span class="step-index tor-nums">{{ i + 1 }}</span>
          <span
            class="step-name"
            :title="row.step.name"
          >{{ row.step.name }}</span>
          <!-- THE FIXTURE FADE NOTE (fix-report-steps): a shared stage's
               row carries the quiet badge; the whole subtree is faded
               (opacity, below) and the title explains why -->
          <span
            v-if="isSharedStage(row.step)"
            class="shared-note"
            title="Fixture ran outside this test's own window, not re-run here"
          >shared</span>
          <!-- TrStepInfo (Awesome source): what did not pass underneath,
               the recursive step count with ↳, the attachment count with
               📎, the duration. Pinned at the far right. -->
          <span class="step-info">
            <TorStatusCount
              v-for="c in statusCounts(row.step)"
              :key="c.status"
              :status="c.status"
              :count="c.count"
              name="hide"
              data-testid="step-count-status"
              :data-status="c.status"
            />
            <span
              v-if="countDescendantSteps(row.step)"
              class="step-info-item"
            >
              <TorIcon
                class="step-info-icon"
                name="corner-down-right"
                :size="12"
              />
              <span class="step-info-num">{{ countDescendantSteps(row.step) }}</span>
            </span>
            <span
              v-if="countDescendantAttachments(row.step)"
              class="step-info-item"
            >
              <TorIcon
                class="step-info-icon"
                name="attachment"
                :size="12"
              />
              <span class="step-info-num">{{ countDescendantAttachments(row.step) }}</span>
            </span>
            <span class="step-info-dur">{{ stepDuration(row.step, row.open) }}</span>
          </span>
        </summary>
        <div
          v-if="row.step.parameters?.length"
          class="step-params"
        >
          <span
            v-for="p in row.step.parameters"
            :key="p.name"
            class="step-param"
          ><span class="step-param-name">{{ p.name }}</span>: {{ paramText(p.value) }}</span>
        </div>
        <!-- the step's OWN failure (slice 5): the shared TracebackView,
             inline variant: clamped, toggle + download + fullscreen in
             the strip. Dark until the synthesized doc carries step
             statusDetails (reports lane pickup). -->
        <TracebackView
          v-if="row.step.statusDetails?.message || row.step.statusDetails?.trace"
          class="step-error"
          :message="row.step.statusDetails?.message"
          :trace="row.step.statusDetails?.trace"
          variant="inline"
          :testid="`step-error-${i}`"
        />
        <div
          v-if="row.step.steps?.length"
          class="step-content"
        >
          <StepRows
            :steps="row.step.steps"
            :testrun-id="testrunId"
            :result-id="resultId"
            :result-uid="resultUid"
            :linked="linked"
            :link-for="linkFor"
          />
        </div>
      </details>

      <!-- leaf step (nothing inside to open) — THE ONE LEADING COLUMN
           (fix-mobile-report, the owner's alignment law): no empty
           caret slot is reserved; the status icon sits at the ARROW's
           x exactly like the tree's leaves (awesome's own leaf rows
           put TreeItemIcon first) -->
      <div
        v-else
        class="step-head leaf"
        data-testid="step-leaf"
      >
        <span class="step-ico-slot">
          <PreactIsland
            class="step-icon"
            :comp="TreeItemIcon"
            :island-props="{ status: row.step.status || 'unknown' }"
          />
        </span>
        <span class="step-index tor-nums">{{ i + 1 }}</span>
        <span
          class="step-name"
          :title="row.step.name"
        ><span class="end-bidi">{{ row.step.name }}</span></span>
        <span
          v-if="isSharedStage(row.step)"
          class="shared-note"
          title="Fixture ran outside this test's own window, not re-run here"
        >shared</span>
        <span
          v-if="row.step.parameters?.length"
          class="step-params-inline"
        >{{ row.step.parameters.map((p) => `${p.name}: ${paramText(p.value)}`).join(' · ') }}</span>
        <!-- every row carries its duration (fix-report-steps task 2 —
             the vendored pane renders it on leaves too; "unknown" when
             the adapter wrote no timing) -->
        <span class="step-info"><span class="step-info-dur">{{ stepDuration(row.step, true) }}</span></span>
      </div>
    </li>
  </ul>
</template>

<style scoped>
/* Awesome's pattern: rows are separated by hairlines, content indents
 * under its parent — flat rules, never nested boxes */
.rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.row {
  min-width: 0;
  position: relative;
}
/* an attachment's row in the tree wears the step rows' columns: caret,
 * icon, number, name (the chip's own order elsewhere puts the number
 * first). The icon is a glyph inside a boxless island, so the glyph is
 * the flex item */
.row > :deep(.att > .att-row) {
  padding-left: 8px;
}
.row > :deep(.att .att-main) {
  gap: 4px;
}
.row > :deep(.att .att-caret) {
  order: -2;
  width: 20px;
}
.row > :deep(.att .att-icon svg) {
  order: -1;
  margin: 0 3px;
}
.row > :deep(.att .att-index) {
  min-width: 12px;
  width: auto;
  text-align: center;
  font-family: var(--tor-font-mono);
}
.row > :deep(.att .att-name) {
  padding-left: 4px;
}
/* the linked row (R8): an accent bar and ring, no fill (its muted ink
 * keeps the ground it is measured on) */
.row[data-linked] > details > .step-head,
.row[data-linked] > .step-head {
  box-shadow: inset 3px 0 0 var(--color-accent-border), inset 0 0 0 1px var(--color-accent-border);
}
/* the copy control: fine pointers only (on a phone a third control on the
 * row would break the hit floor; the link still opens there), shown on the
 * row's hover and on keyboard focus */
.step-link {
  display: none;
}
@media (pointer: fine) {
  .step-link {
    display: inline-flex;
    position: absolute;
    top: 4px;
    right: 6px;
    opacity: 0;
  }
  .row:has(> details > .step-head:hover) > .step-link,
  .row:has(> .step-head:hover) > .step-link,
  .step-link:hover,
  .step-link:focus-within {
    opacity: 1;
  }
  .row.offers-link > details > .step-head,
  .row.offers-link > .step-head {
    padding-right: 40px;
  }
}
/* THE FIXTURE FADE (fix-report-steps task 3): a shared stage's row
 * (and its whole subtree — the opacity cascades) renders dimmed; the
 * badge explains why. Hover restores a little so the content stays
 * readable when inspected. */
.row.shared-fixture {
  opacity: 0.55;
}
.row.shared-fixture:hover {
  opacity: 0.8;
}
.shared-note {
  flex: none;
  margin-left: 6px;
  padding: 0 6px;
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--color-border-subtle);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
  line-height: 16px;
  white-space: nowrap;
}
.row + .row {
  border-top: 1px solid var(--color-border-subtle);
}
/* measured from the vendored pane (per-section sweep S7): padding
 * 4/8/4/6, gap 4, min-height 32 */
.step-head {
  display: flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
  min-height: 32px;
  /* round 14 (verifier B): more breathing room — theirs is airier */
  padding: 6px 8px;
  border-radius: var(--tor-radius-control);
  cursor: pointer;
}
.step-head.leaf {
  cursor: default;
  /* ONE LEADING COLUMN: the leaf's status icon starts at the same x
   * as a branch's caret (the owner's alignment law, image 4) — no
   * reserved empty slot */
  padding-left: 8px;
}
.step-head:not(.leaf):hover {
  background: var(--color-row-bg-hover);
}
details.step > summary.step-head::-webkit-details-marker {
  display: none;
}
/* a decorative glyph in a 20px box: the guide line below drops from its
 * center */
.step-caret {
  flex: none;
  display: inline-flex;
  justify-content: center;
  width: 20px;
  color: var(--color-text-secondary);
}
/* their Code-size-s index: mono, muted, tight */
.step-index {
  flex: none;
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  min-width: 12px;
  text-align: center;
}
/* step meta: pinned to the far right and FIXED — margin-left:auto eats the
 * free space so the counts sit at the pane edge. position:relative so the
 * hover arrow can anchor to its left edge. */
.step-info {
  position: relative;
  margin-left: auto;
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  color: var(--color-text-secondary);
}
.step-info-item {
  display: inline-flex;
  align-items: center;
  gap: 2px;
}
.step-info-icon {
  display: inline-flex;
  color: var(--color-icon-secondary, var(--color-text-muted));
}
.step-info-icon :deep(.preact-island),
.step-info-icon :deep(svg) {
  display: inline-flex;
}
.step-info-num {
  font-size: var(--tor-text-xs);
}
.step-info-dur {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  min-width: 48px;
  text-align: right;
}
/* the status-icon slot: sized at REST, never by hover (hover-law fix — a
 * dangling `.step-head:hover` left by the retired hover arrow had scoped
 * this whole rule to hover, so the icon box went 24x25 → 24x20 under the
 * cursor and every row below jumped 4-5px). Hover is visual-only.
 * THE ICON LAW (add-web-scale): the icon is the glyph at EVERY tier —
 * no letter swap hides it below 640 (the owner's 2026-11-22 ruling) */
.step-ico-slot {
  flex: none;
  display: inline-flex;
  align-items: center;
}
.step-icon {
  flex: none;
  display: inline-flex;
  /* measured: their status icon slot is 24x20 (padding 2px 4px inside) */
  width: 24px;
  height: 20px;
  align-items: center;
  color: var(--color-text-primary);
}
.step-icon :deep(.preact-island),
.step-icon :deep(svg) {
  display: inline-flex;
}
.step-name {
  font-size: var(--tor-text-sm);
  padding-left: 4px;
  color: var(--color-text-primary);
  /* user round 16: long names get … not two lines; full name on hover */
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  min-width: 0;
  flex: 0 1 auto;
}
/* step parameters: quiet mono rows under the name (Awesome's
 * TrStepParameters), never loud chips */
.step-params {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 0 8px 8px 40px;
  min-width: 0;
}
.step-param {
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-min);
  color: var(--color-text-secondary);
  overflow-wrap: anywhere;
}
.step-param-name {
  color: var(--color-text-muted);
}
.step-params-inline {
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-min);
  color: var(--color-text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}
/* nested rows indent one step under their parent with a guide LINE
 * (user round 7: Awesome's steps show lines). fix-mobile-report, the
 * owner's law: the line sits BELOW the arrow — its x IS the caret's
 * center (it drops from beneath the arrow glyph, never through it,
 * never orphaned left of it), and the indent itself tightened
 * (24 → 20 desktop, 16 at the compact tier — the owner: "decrease
 * indentation (also on desktop, more on mobile)"). */
.step-content {
  /* the caret column (summary pad 8 + half the 20px caret box)
   * ≈ 18px to the glyph's center — the
   * guide line's x rides the REGISTRY token (the lint law: only
   * tokens/brand.css define --tor-*) */
  padding-left: 20px;
  min-width: 0;
  position: relative;
}
.step-content:before {
  content: '';
  position: absolute;
  left: var(--tor-step-guide-x);
  top: 0;
  bottom: 8px;
  width: 1px;
  background: var(--color-border-default);
}
.step-content > .rows {
  padding-top: 4px;
  padding-bottom: 8px;
}

/* ══ THE COMPACT TIER (fix-mobile-report, ≤640 — the one literal):
 * tighter indent, denser rows, and step names clip the FRONT
 * (...long_name — the rtl/plaintext child pair, same law as the tree
 * rows). THE ICON LAW (add-web-scale): the status ICON stays the glyph
 * on this tier too — the letter swap is superseded on the steps ══ */
@media (max-width: 640px) {
  .step-content {
    padding-left: 16px;
  }
  .step-head {
    min-height: 28px;
    padding: 4px 6px;
  }
  .step-head.leaf {
    padding-left: 6px;
  }
  .step-icon {
    width: 18px;
  }
  .row > :deep(.att > .att-row) {
    padding-left: 6px;
  }
  .row > :deep(.att .att-icon svg) {
    margin: 0;
  }
  .step-name {
    direction: rtl;
    text-align: left;
  }
  /* a row that counts what did not pass below has no room for both on a
   * phone: the figures move under the name before the name is cut to
   * less than its basis */
  .step-head:has([data-testid='step-count-status']) {
    flex-wrap: wrap;
  }
  .step-head:has([data-testid='step-count-status']) > .step-name {
    flex: 1 1 9rem;
  }
  .end-bidi {
    unicode-bidi: plaintext;
  }
  .step-info-dur {
    min-width: 40px;
  }
  .step-params {
    padding: 0 8px 8px 28px;
  }
}
</style>
