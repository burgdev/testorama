<script setup lang="ts">
/**
 * THE entity id (add-design-system S2, DESIGN.md §3 — the flagship):
 * every ULID a reader sees renders through here, identically on every
 * surface. The LAW (AGENTS.md rule 9): display prefix + the LAST 7
 * body chars, uppercased, the FULL id in `title` — front cuts are
 * impossible through `lib/entityId.ts`; an id with an ellipsis is a
 * broken id (never truncated, never ellipsized).
 *
 * RENDERING (§3.3): `.tor-mono .tor-nums`, nowrap, size --tor-text-min
 * (ids are CONTENT — readers cite them in tickets), the prefix muted
 * and the 7-char tail in primary ink (§5.1.7's two-tone signature:
 * the tail is the only part that distinguishes one id from another, so
 * it gets the ink). THE ROOT CARRIES THE PREFIX'S INK
 * (fix-entity-id-prefix-on-fill, the muted-on-fill law L21): `.tor-eid`
 * reads muted and the prefix span declares no colour of its own, so a
 * fill that reaches an id steps the prefix to the secondary tier
 * THROUGH ITS ROOT, in the fill's own file (`.the-fill .tor-eid`: a
 * host's scoped rule reaches the child's root alone); this file names
 * no host's class. The chip's own two fills pair their ink in the same
 * rule and keep the chip's ground under the tint.
 * `variant="chip"` is the 18px badge (DefectTooltip geometry, now
 * canonical); interactive chips get a 24px hit area
 * through per-mode ::before insets (-3px chip / -6px text; 44px on
 * coarse pointers, -14px and -16px, §4.2).
 *
 * ONE ACTION, not booleans (§3.2): a primary activation does one
 * thing. `card` CONTAINS the other actions (copy, open) — S3 wires
 * the card mode; until `ENTITY_CARDS` is provided (and for kinds with
 * no card) the card action degrades to COPY. No nesting in a link: a
 * `card`/`copy` id inside an `<a>` row is `none` (the row navigates) —
 * warned in dev.
 *
 * PASSTHROUGH (§3.3): a foreign or malformed id renders the raw string
 * as plain mono text — no chip, no card, no copy-as-badge (the
 * "never a fake badge" law), warned in dev.
 *
 * Text-only contexts (toasts, aria-labels, chart axes) call
 * `shortId()` directly — this component is for DOM contexts.
 */
import { computed, inject, onMounted, ref, type CSSProperties } from 'vue'
import { RouterLink, type RouteLocationRaw } from 'vue-router'
import { ENTITY, isEntityId, shortId, type EntityKind } from '@/lib/entityId'
import { stateTone, TONE_TOKENS } from '@/lib/stateTones'
import { copyText } from '@/lib/clipboard'
import { announce } from '@/components/ui/layers'
import { ENTITY_CARDS } from '@/components/ui/entityCards'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPopover from '@/components/ui/TorPopover.vue'

/** one glyph per kind (the entity map of lib/glyphs.ts is NAV-shaped;
 *  ids need their own kind-keyed map — TorIcon names, never SVGs).
 *  A case REVISION is not a retry: `history` (fix-icon-consistency
 *  2.4) — `refresh` stays the reload action and Allure's retry marker. */
const KIND_GLYPH: Record<EntityKind, string> = {
  run: 'play',
  result: 'file',
  defect: 'bug',
  suggestion: 'suggestion',
  case: 'layers',
  caseRevision: 'history',
  link: 'link',
  detector: 'terminal',
}

const props = withDefaults(
  defineProps<{
    kind: EntityKind
    /** the FULL wire id */
    id: string | null | undefined
    action?: 'none' | 'link' | 'copy' | 'card'
    /** required when action="link" (a named route) */
    to?: RouteLocationRaw
    /** the owning project slug — required when action="card" (the
     *  card fetches through it); without it the card degrades to copy */
    project?: string
    /** wire state hint that tones the glyph before a card fetch lands */
    state?: string
    glyph?: boolean
    variant?: 'text' | 'chip'
  }>(),
  { action: 'none', glyph: false, variant: 'text', project: undefined, to: undefined, state: undefined },
)

const emit = defineEmits<{ copied: [ok: boolean] }>()

const cards = inject(ENTITY_CARDS, null)
const root = ref<HTMLElement | null>(null)
const copied = ref<'idle' | 'done' | 'fail'>('idle')
/** the card mode's open state (v-model into TorPopover; ArrowDown
 *  sets it — the popover's watch opens WITH focus) */
const cardOpen = ref(false)
let revertTimer: ReturnType<typeof setTimeout> | undefined

const short = computed(() => shortId(props.kind, props.id))
const real = computed(() => isEntityId(props.kind, props.id))
/** the two-tone split: `RUN-` + `STV7QT7` (the hyphen rides the prefix) */
const parts = computed(() => {
  const s = short.value
  const i = s.indexOf('-')
  return i === -1 ? { prefix: '', tail: s } : { prefix: `${s.slice(0, i + 1)}`, tail: s.slice(i + 1) }
})
const spec = computed(() => ENTITY[props.kind])
/** card mode without a provided registry, a card for the kind, or a
 *  project (the fetch needs it) degrades to COPY (§3.5) */
const cardComp = computed(() => (props.action === 'card' && props.project ? cards?.component(props.kind) ?? null : null))
const effectiveAction = computed(() => {
  if (props.action !== 'card') return props.action
  return cardComp.value ? 'card' : 'copy'
})
/** the glyph's tone (§3.3): from THE one tone map (lib/stateTones —
 *  L7), wired as a CSS custom property so the color never leaves the
 *  token registry; only defect states and run verdicts carry tones */
const glyphStyle = computed<CSSProperties | undefined>(() => {
  const k = props.kind === 'defect' || props.kind === 'run' ? props.kind : null
  const tone = k && props.state ? stateTone(k, props.state) : null
  return tone ? { color: `var(${TONE_TOKENS[tone].text})` } : undefined
})

/** THE CARD PANEL WIDTH: --tor-card-w's value (tokens.css; TorPopover
 *  takes a number, so the token value rides this constant — keep them
 *  in step; §3.5 "the width" is the card system's own law) */
const CARD_W = 340
/** the card trigger's title: the full id always; the defect alias
 *  keeps DefectTooltip's `· <state>` (the pair's own facts ride the
 *  title until the fetch lands — reportDefectBadge's contract) */
const cardTitle = computed(() => {
  const base = props.state && props.kind === 'defect' ? `${spec.value.noun} ${props.id ?? ''} · ${props.state}` : `${spec.value.noun} ${props.id ?? ''}`
  return `${base}; click for details`
})
const cardTestid = computed(() => `entity-id-${props.kind}-${props.id ?? ''}`)

/** the card trigger's slot-prop transformer: ONE click handler that
 *  stops propagation (§3.4: a card id inside a clickable row never
 *  triggers the row). A bare @click.stop beside v-bind="tp" would
 *  MERGE the two handlers into an array — naive-ui's popover wraps
 *  the single handler and throws on an array (originalHandler is not
 *  a function), so the wrap happens here instead. */
function cardTriggerProps(tp: Record<string, unknown>): Record<string, unknown> {
  const { onClick, ...rest } = tp
  const open = onClick as ((e: MouseEvent) => void) | undefined
  return {
    ...rest,
    onClick: (e: MouseEvent) => {
      e.stopPropagation()
      open?.(e)
    },
  }
}


onMounted(() => {
  if (import.meta.env.DEV) {
    if (!real.value && props.id) console.warn(`[TorEntityId] foreign id shape for kind=${props.kind}: ${props.id} (passthrough, no chip)`)
    if (effectiveAction.value !== 'none' && root.value?.closest('a')) {
      console.warn(`[TorEntityId] action="${effectiveAction.value}" inside an <a> — the row navigates; use action="none" (§3.4, no nesting in a link)`)
    }
  }
})

async function doCopy(): Promise<void> {
  const ok = await copyText(props.id ?? '', root.value)
  copied.value = ok ? 'done' : 'fail'
  announce(ok ? 'Copied' : 'Copy failed')
  emit('copied', ok)
  clearTimeout(revertTimer)
  revertTimer = setTimeout(() => {
    copied.value = 'idle'
  }, 1600)
}
</script>

<template>
  <span
    v-if="!real"
    ref="root"
    class="tor-eid tor-eid-plain tor-mono tor-nums"
    :title="id ?? ''"
    :data-testid="`entity-id-${kind}-${id ?? ''}`"
  >{{ id ?? '' }}</span>

  <span
    v-else-if="effectiveAction === 'none'"
    ref="root"
    class="tor-eid tor-mono tor-nums"
    :class="{ 'tor-eid-chip': variant === 'chip' }"
    :title="id ?? ''"
    :data-testid="`entity-id-${kind}-${id ?? ''}`"
  >
    <span
      v-if="glyph"
      class="tor-eid-glyphw"
      :style="glyphStyle"
    >
      <TorIcon
        class="tor-eid-glyph"
        :name="KIND_GLYPH[kind]"
        :size="12"
        aria-hidden="true"
      />
    </span>
    <span class="tor-eid-pfx">{{ parts.prefix }}</span><span class="tor-eid-tail">{{ parts.tail }}</span>
  </span>

  <RouterLink
    v-else-if="effectiveAction === 'link' && to"
    class="tor-eid tor-eid-link tor-mono tor-nums"
    :class="{ 'tor-eid-chip': variant === 'chip' }"
    :to="to"
    :title="`${spec.noun} ${id ?? ''}`"
    :data-testid="`entity-id-${kind}-${id ?? ''}`"
  >
    <span
      v-if="glyph"
      class="tor-eid-glyphw"
      :style="glyphStyle"
    >
      <TorIcon
        class="tor-eid-glyph"
        :name="KIND_GLYPH[kind]"
        :size="12"
        aria-hidden="true"
      />
    </span>
    <span class="tor-eid-pfx">{{ parts.prefix }}</span><span class="tor-eid-tail">{{ parts.tail }}</span>
  </RouterLink>

  <!-- THE CARD MODE (§3.4/§3.5): hover previews after 300ms on a MOUSE
       pointerenter only (per EVENT, never a (hover: hover) query),
       leave closes after 150ms unless the pointer is in the card, click
       PINS + focuses the panel (TorPopover's hover-click trigger owns
       all of it); Enter/Space ride the native button, ArrowDown calls
       the popover's PIN action (pin + focus whatever the open state —
       setting the v-model alone is a no-op on an open preview, the
       opus-review fix round), Esc closes and returns focus through
       the layer stack. The click stops propagation (§3.4: a card id
       inside a clickable row never triggers the row). -->
  <TorPopover
    v-else-if="effectiveAction === 'card'"
    v-model:open="cardOpen"
    trigger="hover-click"
    kind="dialog"
    :label="`${spec.noun} details`"
    :width="CARD_W"
  >
    <template #trigger="{ props: tp, pin }">
      <button
        v-bind="cardTriggerProps(tp)"
        type="button"
        class="tor-eid tor-eid-btn tor-mono tor-nums"
        :class="{ 'tor-eid-chip': variant === 'chip' }"
        :title="cardTitle"
        :data-testid="cardTestid"
        @keydown.arrow-down.prevent="pin()"
      >
        <span
          v-if="glyph"
          class="tor-eid-glyphw"
          :style="glyphStyle"
        >
          <TorIcon
            class="tor-eid-glyph"
            :name="KIND_GLYPH[kind]"
            :size="12"
            aria-hidden="true"
          />
        </span>
        <span class="tor-eid-pfx">{{ parts.prefix }}</span><span class="tor-eid-tail">{{ parts.tail }}</span>
      </button>
    </template>
    <component
      :is="cardComp"
      :id="id"
      :project="project"
      :state="kind === 'defect' ? state : undefined"
    />
  </TorPopover>

  <button
    v-else
    ref="root"
    class="tor-eid tor-eid-btn tor-mono tor-nums"
    :class="{ 'tor-eid-chip': variant === 'chip', [`is-${copied}`]: copied !== 'idle' }"
    type="button"
    :aria-label="`Copy ${spec.noun.toLowerCase()} id ${short}`"
    :title="`${spec.noun} ${id ?? ''} — click to copy`"
    :data-testid="`entity-id-${kind}-${id ?? ''}`"
    @click="doCopy()"
  >
    <span
      v-if="glyph"
      class="tor-eid-glyphw"
      :style="glyphStyle"
    >
      <TorIcon
        class="tor-eid-glyph"
        :name="KIND_GLYPH[kind]"
        :size="12"
        aria-hidden="true"
      />
    </span>
    <span class="tor-eid-pfx">{{ parts.prefix }}</span><span class="tor-eid-tail">{{ parts.tail }}</span>
    <TorIcon
      class="tor-eid-mark"
      :name="copied === 'done' ? 'check' : 'copy'"
      :size="12"
      aria-hidden="true"
    />
  </button>
</template>

<style scoped>
.tor-eid {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  font-size: var(--tor-text-min);
  line-height: 1;
  white-space: nowrap;
  /* THE ROOT CARRIES THE PREFIX'S INK (fix-entity-id-prefix-on-fill, the
   * muted-on-fill law L21): muted at rest; the prefix span below declares
   * no colour of its own, so a fill that reaches the id steps the prefix
   * through this root (`.the-fill .tor-eid`, in the fill's own file) */
  color: var(--color-text-muted);
  text-decoration: none;
}
.tor-eid-plain {
  color: var(--color-text-muted);
}
/* THE TWO-TONE (§5.1.7): the prefix muted, the 7-char tail in primary
 * ink — same size, same mono, same hyphen; the distinguishing part
 * reads first. The prefix declares NO colour of its own: it inherits
 * the root's ink, which is what lets a fill's step-up reach it */
.tor-eid-pfx {
  /* no colour: the root's */
}
.tor-eid-tail {
  color: var(--color-text-primary);
}
.tor-eid-glyphw {
  display: inline-flex;
  flex: none;
  color: var(--color-text-muted); /* the tone (when present) rides inline */
}
.tor-eid-glyph {
  display: inline-flex;
}
/* text mode hover affordance only on interactive ids */
.tor-eid-link:hover .tor-eid-tail,
.tor-eid-btn:hover .tor-eid-tail {
  color: var(--color-link-text);
}
.tor-eid-link:hover {
  text-decoration: underline;
  text-underline-offset: 3px;
}
/* focus: the global :focus-visible outline (§5.1.7) — no local ring */

/* THE CHIP (§3.3): DefectTooltip's badge geometry, now canonical —
 * 18px visual height, control radius, 1px subtle border, primary bg,
 * padding 0 5px, gap 3px */
.tor-eid-chip {
  height: 18px;
  padding: 0 5px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
}
.tor-eid-chip.tor-eid-btn {
  cursor: pointer;
}
/* fix-entity-id-prefix-on-fill (L21): the prefix pairs with the fill in the
 * same rule, and THE CHIP KEEPS ITS OWN GROUND — the tint is a
 * background-image layer over the rest rule's --color-bg-primary
 * (NavBadge's shape), never the `background` shorthand, so the pair is
 * the same on every surface, a banded row included: hovered 6.07:1 light
 * and 5.62:1 dark (the muted tier read 4.52:1 in both; the translucent
 * fill over the History base row's band read 3.86:1 dark) */
.tor-eid-chip.tor-eid-btn:hover {
  border-color: var(--color-border-strong);
  color: var(--color-text-secondary);
  background-image: linear-gradient(var(--color-control-bg-hover), var(--color-control-bg-hover));
}
/* the pressed pair on the same ground: 5.70:1 light and 4.86:1 dark (the
 * muted tier read 4.24:1 and 3.92:1; on the base row 3.46:1 dark) */
.tor-eid-chip.tor-eid-btn:active {
  color: var(--color-text-secondary);
  background-image: linear-gradient(var(--color-control-bg-active), var(--color-control-bg-active));
}
/* fix-contrast-sites-3 (the muted-on-fill law's letter, at a site its
 * scanner exempts): the chip's TAIL keeps the PRIMARY tier on the chip's
 * OWN two fills. The hover affordance above paints every interactive id's
 * tail the link colour — the right affordance for the text and link modes,
 * which paint no fill of their own and sit on a plain surface (5.23:1 light
 * and 8.75:1 dark) — but on the chip's fills it read 4.56:1 light and
 * 4.81:1 dark under the pointer and 4.29:1 and 4.15:1 pressed (under AA
 * pressed). The chip's hover already speaks through its border, its tint
 * and the copy mark, and the button family's own grammar reads a label on
 * its control fill under the pointer primary (the ghost button's hover):
 * the tail reads 12.31:1 light and 8.71:1 dark under the pointer, 11.56:1
 * and 7.55:1 pressed. ONE rule, two comma parts, each leading its own line
 * (the two state rules above, in their order). Not the link family's hover
 * tokens: two hover greens on one primitive, for a margin of 0.40 */
.tor-eid-chip.tor-eid-btn:hover .tor-eid-tail,
.tor-eid-chip.tor-eid-btn:active .tor-eid-tail {
  color: var(--color-text-primary);
}
/* THE HIT AREA (§3.3/§4.2): the ::before inset pads the VISUAL box
 * up to the 24px floor without growing the row — PER MODE, because
 * the visual boxes differ (the opus-review fix round: one inset for
 * both modes left the 12px text line at ~18px). */
.tor-eid-btn::before {
  content: '';
  position: absolute;
  inset: -6px; /* text mode: the 12px line + 2×6 = 24px */
}
/* the geometry the ::before pads. THE RESET DECLARES THE WEIGHT ALONE
 * (fix-narrow-tier-overflow, item 5): `font: inherit` here (scoped,
 * 0,2,0) stood LATER than the root's size and line-height (equal
 * specificity: the order won) and outranked `.tor-mono` (0,1,0), so the
 * shorthand reset the family, the size, the line-height and the variant
 * longhands on every button-mode id: the History chip read the host's IBM
 * Plex Sans 13 / 19.5 (117 by 18), the styleguide's copy chip 15 / 22.5
 * (142 by 18), its text-mode copy 114 by 22.5. The weight is the one
 * longhand the grammar leaves to the host (the tip's behaviour kept: a
 * host at 500 shows both modes 500); the family returns by `.tor-mono` (a
 * class outranks the UA's `button` rule), the size and the line-height by
 * the root rule: JetBrains Mono 12 / 12 on every mode — 107 by 18, 122 by
 * 18 and 95 by 12 on the three mounts (the text mode's ::before insets
 * were cut for this 12 px line: they now reach 24 tall on a fine pointer
 * and 44 under a coarse one, as written). Never the shorthand again. */
.tor-eid-btn {
  position: relative;
  border: 0;
  background: none;
  padding: 0;
  font-weight: inherit;
  cursor: pointer;
  appearance: none;
}
/* the 18px chip: -3px reaches the same 24px floor */
.tor-eid-chip.tor-eid-btn::before {
  inset: -3px;
}
.tor-eid-chip.tor-eid-btn {
  border: 1px solid var(--color-border-subtle);
  background: var(--color-bg-primary);
  /* THE CHIP's OWN BOX (§3.3): the interactive reset's `padding: 0` above
   * outranked the chip rule's `0 5px` by source order, at equal specificity
   * (fix-contrast-sites-3); the later rest rule wins the grammar's ten
   * pixels back, in the same declaration block as the ground it re-asserts */
  padding: 0 5px;
}
/* THE COARSE FLOOR (§4.2): under (pointer: coarse) every interactive
 * target reaches 44x44 through the same per-mode ::before insets —
 * the visual geometry does not change; where neighbours would overlap
 * in a dense row, the host clamps the inset at the neighbour and gives
 * the control the full row's vertical extent (the zone sweeps apply
 * it) */
@media (pointer: coarse) {
  .tor-eid-btn::before {
    inset: -16px -6px; /* text mode: 12 + 2×16 = 44px */
  }
  .tor-eid-chip.tor-eid-btn::before {
    /* the chip: the inset is set from the padding box, 16px inside the
     * 1px border of the 18px chip, so 16 + 2×14 = 44px (13 reached 42,
     * a tap 43; openspec fix-touch-floors-settings) */
    inset: -14px -6px;
  }
}
/* the copy mark: quiet, and the success crossfade rides tokens */
.tor-eid-mark {
  flex: none;
  color: var(--color-text-muted);
  opacity: 0;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out);
}
.tor-eid-btn:hover .tor-eid-mark,
.tor-eid-btn.is-done .tor-eid-mark,
.tor-eid-btn.is-fail .tor-eid-mark {
  opacity: 1;
}
.tor-eid-btn.is-done .tor-eid-mark {
  color: var(--color-intent-success-text);
}
.tor-eid-btn.is-fail .tor-eid-mark {
  color: var(--color-intent-danger-text);
}
</style>
