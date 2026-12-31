<script setup lang="ts">
/**
 * TorFilterLane (fix-filter-blocks): the token lane INSIDE a bracket
 * group — the same token vocabulary as the bar's top lane (field
 * chips + value pills, raw chips, connector pills), minus the
 * top-only machinery (named covers, the +N overflow), plus the
 * bracket-recursion: a group inside this lane renders the same block
 * chrome and recurses through this component again (depth-capped at
 * the TorFilter level).
 *
 * All edits flow up through the `ops` controller object (TorFilter
 * owns the model): addresses are hop paths (TermHop[]), so an inner
 * chip's popover/edit/remove behaves exactly like a top-level one.
 *
 * While a drag is active every gap renders a drop zone
 * (`data-drop="<anchor>|<mode>"`): BEFORE/AFTER a term (an AND move
 * inside a chain), on an OR boundary (the pill between chains), and
 * INTO a nested group (its trailing zone). Zones are decorative; the
 * active drop is announced through the bar's live region.
 */
import type { FilterToken, TermHop } from '@/lib/rsql'
import { isChip, isGroup, tokenToRsql } from '@/lib/rsql'
import TorIcon from '@/components/ui/TorIcon.vue'
import type { FilterLaneOps, FilterLaneState } from './filterLaneTypes'

const props = defineProps<{
  /** the chains this lane renders (a group's body) */
  chains: FilterToken[][]
  /** the hop path TO THE GROUP whose body this is */
  hops: TermHop[]
  /** nesting depth of this lane's groups (1 = direct group body) */
  depth: number
  state: FilterLaneState
  ops: FilterLaneOps
}>()

function addrOf(ci: number, ti: number): TermHop[] {
  return [...props.hops, { ci, ti }]
}

/** the lane's own cancel is no layer close and stays, behind the stack's TWO marks (the code
 *  review's F1's twin: TorFilter.vue's `onValueEditEsc` carries the letter): an IME's Escape is
 *  the IME's, and a key the stack consumed closed or asked the top layer already (under a dirty
 *  dialog's ask the same key cancelled the edit and pulled the focus off Keep editing, measured).
 *  The binding carries no `.prevent`: the key is marked here, once the guards let it through, and
 *  the cancel follows. */
function onValueEsc(e: KeyboardEvent) {
  if (e.isComposing || e.defaultPrevented) return
  e.preventDefault()
  props.ops.cancelValueEdit()
}

function onValueEnter(e: KeyboardEvent) {
  if (e.isComposing || e.keyCode === 229 || e.defaultPrevented) return
  e.preventDefault()
  props.ops.commitValueEdit()
}
const keyOf = (a: TermHop[]) => a.map((h) => `${h.ci}:${h.ti}`).join('/')

/** the rendered items: one per term, in render order; chain boundaries
 *  carry the connector that follows them */
interface LaneItem { t: FilterToken; ci: number; ti: number; gap: 'and' | 'or' | null }
const items = computed<LaneItem[]>(() => {
  const out: LaneItem[] = []
  props.chains.forEach((chain, ci) => {
    chain.forEach((t, ti) => {
      const last = out[out.length - 1]
      out.push({ t, ci, ti, gap: last ? (last.ci === ci ? 'and' : 'or') : null })
    })
  })
  return out
})

/** the drop-zone anchor key after item i (for the trailing zone) */
function zone(i: number, mode: 'before' | 'after' | 'or'): string {
  const it = items.value[i]!
  return `${keyOf(addrOf(it.ci, it.ti))}|${mode}`
}

const dragging = computed(() => !!props.state.drag)
const dragFromKey = computed(() => props.state.drag?.fromKey ?? '')

/** zone visibility: while dragging, around every item */
function zoneOn(): boolean {
  return dragging.value && props.state.editing
}

function termDragging(i: number): boolean {
  return dragging.value && dragFromKey.value === keyOf(addrOf(items.value[i]!.ci, items.value[i]!.ti))
}

import { computed } from 'vue'
</script>

<template>
  <span class="torf-lane">
    <template
      v-for="(it, i) in items"
      :key="`${it.ci}:${it.ti}`"
    >
      <!-- the OR boundary pill between chains doubles as its drop zone -->
      <template v-if="it.gap === 'or'">
        <button
          v-if="dragging"
          class="torf-dropzone orz"
          :class="{ on: state.drag?.overKey === `${keyOf(addrOf(items[i - 1]!.ci, items[i - 1]!.ti))}|or` }"
          :data-drop="`${keyOf(addrOf(items[i - 1]!.ci, items[i - 1]!.ti))}|or`"
          type="button"
          tabindex="-1"
          aria-hidden="true"
        >
          <span class="tor-sr">or</span>
        </button>
        <button
          v-else
          class="tok conn or tor-hit"
          type="button"
          :aria-label="'Combine with the next condition using OR (activate for AND)'"
          title="OR. Activate to switch to AND"
          @click.stop="ops.toggleTermGap(hops, { ci: items[i - 1]!.ci, ti: items[i - 1]!.ti })"
        >
          or
        </button>
      </template>
      <button
        v-else-if="it.gap === 'and' && !dragging"
        class="tok conn tor-hit"
        type="button"
        :aria-label="'Combine with the next condition using AND (activate for OR)'"
        title="AND. Activate to switch to OR"
        @click.stop="ops.toggleTermGap(hops, { ci: it.ci, ti: it.ti - 1 })"
      >
        and
      </button>

      <!-- the BEFORE zone (an AND move ahead of this term) -->
      <span
        v-if="zoneOn()"
        class="torf-dropzone"
        :class="{ on: state.drag?.overKey === zone(i, 'before') }"
        :data-drop="zone(i, 'before')"
        aria-hidden="true"
      />

      <!-- RAW term -->
      <span
        v-if="!isChip(it.t) && !isGroup(it.t)"
        class="tok raw"
        :class="{ dragging: termDragging(i), sel: state.selected.has(keyOf(addrOf(it.ci, it.ti))) }"
        :data-tok="keyOf(addrOf(it.ci, it.ti))"
      >
        <button
          class="tok-grip tor-hit"
          type="button"
          :data-grip="keyOf(addrOf(it.ci, it.ti))"
          :data-rsql="it.t.raw"
          :aria-label="`Move ${it.t.raw}`"
          :aria-pressed="state.armedKey === keyOf(addrOf(it.ci, it.ti))"
          :title="`${it.t.raw}. Drag, or focus and press Space to move with arrows`"
          @pointerdown="ops.gripDown($event, addrOf(it.ci, it.ti))"
          @keydown.stop="ops.gripKey($event, addrOf(it.ci, it.ti))"
          @click.shift.prevent.stop="ops.toggleSelect(keyOf(addrOf(it.ci, it.ti)))"
        >
          <TorIcon
            name="grip"
            :size="12"
          />
        </button>
        <span class="tok-text tor-mono">{{ it.t.raw }}</span>
        <button
          class="tok-xbtn tor-hit"
          type="button"
          :aria-label="`Remove filter ${it.t.raw}`"
          @click.stop="ops.removeTerms([addrOf(it.ci, it.ti)])"
        >
          <TorIcon
            name="x"
            :size="12"
          />
        </button>
      </span>

      <!-- GROUP term: the bracket block, recursive -->
      <span
        v-else-if="isGroup(it.t)"
        class="tok grp"
        :class="{ dragging: termDragging(i), sel: state.selected.has(keyOf(addrOf(it.ci, it.ti))) }"
        :data-tok="keyOf(addrOf(it.ci, it.ti))"
        data-testid="filter-group"
      >
        <button
          class="tok-grip tor-hit"
          type="button"
          :data-grip="keyOf(addrOf(it.ci, it.ti))"
          :data-rsql="tokenToRsql(it.t)"
          :aria-label="`Move group ${tokenToRsql(it.t)}`"
          :aria-pressed="state.armedKey === keyOf(addrOf(it.ci, it.ti))"
          :title="`Group ${tokenToRsql(it.t)}. Drag, or focus and press Space to move with arrows`"
          @pointerdown="ops.gripDown($event, addrOf(it.ci, it.ti))"
          @keydown.stop="ops.gripKey($event, addrOf(it.ci, it.ti))"
          @click.shift.prevent.stop="ops.toggleSelect(keyOf(addrOf(it.ci, it.ti)))"
        >
          <TorIcon
            name="grip"
            :size="12"
          />
        </button>
        <button
          class="tok-xbtn grp-act tor-hit"
          type="button"
          data-testid="filter-ungroup"
          :aria-label="`Ungroup ${tokenToRsql(it.t)}`"
          :title="ops.ungroupTitle(addrOf(it.ci, it.ti))"
          @click.stop="ops.ungroupAt(addrOf(it.ci, it.ti))"
        >
          <TorIcon
            name="ungroup"
            :size="12"
          />
        </button>
        <button
          class="tok-xbtn tor-hit"
          type="button"
          :aria-label="`Remove group ${tokenToRsql(it.t)}`"
          @click.stop="ops.removeTerms([addrOf(it.ci, it.ti)])"
        >
          <TorIcon
            name="x"
            :size="12"
          />
        </button>
        <span
          class="grp-bracket tor-mono"
          aria-hidden="true"
        >(</span>
        <TorFilterLane
          :chains="it.t.group"
          :hops="addrOf(it.ci, it.ti)"
          :depth="depth + 1"
          :state="state"
          :ops="ops"
        />
        <span
          class="grp-bracket tor-mono"
          aria-hidden="true"
        >)</span>
      </span>

      <!-- CHIP term: field chip + value pills (the same rendering as
           the bar; the grip is a SIBLING button, never nested
           interactive content) -->
      <span
        v-else-if="isChip(it.t)"
        class="tok-term"
      >
        <button
          class="tok-grip tor-hit"
          type="button"
          :data-grip="keyOf(addrOf(it.ci, it.ti))"
          :data-rsql="tokenToRsql(it.t)"
          :aria-label="`Move ${it.t.key} ${state.opSymbol(it.t.op)} ${it.t.value}`"
          :aria-pressed="state.armedKey === keyOf(addrOf(it.ci, it.ti))"
          :title="`${it.t.key}. Drag, or focus and press Space to move with arrows`"
          @pointerdown.stop="ops.gripDown($event, addrOf(it.ci, it.ti))"
          @keydown.stop="ops.gripKey($event, addrOf(it.ci, it.ti))"
        >
          <TorIcon
            name="grip"
            :size="12"
          />
        </button>
        <button
          class="tok field tor-hit"
          :class="{ unknown: !state.offered.has(it.t.key), dragging: termDragging(i), sel: state.selected.has(keyOf(addrOf(it.ci, it.ti))) }"
          type="button"
          :data-tok="keyOf(addrOf(it.ci, it.ti))"
          :aria-label="`Edit condition ${it.t.key} ${state.opSymbol(it.t.op)}`"
          :aria-expanded="state.condAtKey === keyOf(addrOf(it.ci, it.ti))"
          aria-haspopup="dialog"
          :title="state.offered.has(it.t.key) ? `${it.t.key}. Shift-click to select for grouping` : 'Not defined in project settings'"
          @click.stop.exact="ops.openCondition(addrOf(it.ci, it.ti), it.t.key)"
          @click.shift.prevent.stop="ops.toggleSelect(keyOf(addrOf(it.ci, it.ti)))"
          @keydown="ops.tokenKeydown($event, keyOf(addrOf(it.ci, it.ti)))"
        >
          <span class="tok-text fieldkey">{{ it.t.key }}</span>
          <span class="tok-op">{{ state.opSymbol(it.t.op) }}</span>
        </button>
        <span
          v-if="state.noValue(it.t)"
          class="tok value emptyword"
        >no value
          <button
            class="tok-xbtn"
            type="button"
            :aria-label="`Remove ${it.t.key} no-value`"
            @click.stop="ops.removeValue(addrOf(it.ci, it.ti), '')"
          ><TorIcon
            name="x"
            :size="12"
          /></button>
        </span>
        <span
          v-for="v in state.valuesOf(it.t)"
          :key="v"
          class="tok value"
          :class="{ sel: state.selected.has(keyOf(addrOf(it.ci, it.ti))) }"
        >
          <input
            v-if="state.valueEdit && state.valueEdit.addrKey === keyOf(addrOf(it.ci, it.ti)) && state.valueEdit.v === v"
            class="tok-value-edit"
            type="text"
            :value="state.valueEdit.input"
            :style="{ width: `${Math.max(5, (state.valueEdit?.input.length ?? 8) + 2)}ch` }"
            :aria-label="`Edit value ${v}`"
            data-testid="filter-value-edit"
            spellcheck="false"
            @input="ops.editValueInput(($event.target as HTMLInputElement).value)"
            @keydown.enter="onValueEnter"
            @keydown.esc.stop="onValueEsc"
            @blur="ops.commitValueEdit()"
          >
          <button
            v-else
            class="tok-editbtn tor-ring-inset tor-hit"
            type="button"
            :aria-label="`Edit value ${v} of ${it.t.key}`"
            :title="state.closedVocab(it.t.key) ? `Pick ${it.t.key} values` : `Edit ${v}`"
            @click.stop.exact="ops.valueClick(addrOf(it.ci, it.ti), v)"
            @click.shift.prevent.stop="ops.toggleSelect(keyOf(addrOf(it.ci, it.ti)))"
          >
            <span class="tok-text">{{ v }}</span>
          </button>
          <button
            class="tok-xbtn"
            type="button"
            :aria-label="`Remove value ${v} from ${it.t.key}`"
            @click.stop="ops.removeValue(addrOf(it.ci, it.ti), v)"
          >
            <TorIcon
              name="x"
              :size="12"
            />
          </button>
        </span>
        <span
          v-if="!state.valuesOf(it.t).length && !state.noValue(it.t)"
          class="tok value emptyword"
        >any value
          <button
            class="tok-xbtn"
            type="button"
            :aria-label="`Remove condition ${it.t.key}`"
            @click.stop="ops.removeTerms([addrOf(it.ci, it.ti)])"
          ><TorIcon
            name="x"
            :size="12"
          /></button>
        </span>
      </span>

      <!-- the AFTER zone (an AND move behind this term) -->
      <span
        v-if="zoneOn()"
        class="torf-dropzone"
        :class="{ on: state.drag?.overKey === zone(i, 'after') }"
        :data-drop="zone(i, 'after')"
        aria-hidden="true"
      />
    </template>
    <!-- INTO the group: the trailing zone appends to the last chain,
         and the trailing OR zone starts a NEW chain after it (the
         or-swap of the body's branches) -->
    <span
      v-if="dragging && state.editing && items.length"
      class="torf-dropzone orz"
      :class="{ on: state.drag?.overKey === `${keyOf(addrOf(items[items.length - 1]!.ci, items[items.length - 1]!.ti))}|or` }"
      :data-drop="`${keyOf(addrOf(items[items.length - 1]!.ci, items[items.length - 1]!.ti))}|or`"
      aria-hidden="true"
    />
    <span
      v-if="dragging && state.editing"
      class="torf-dropzone intz"
      :class="{ on: state.drag?.overKey === `${keyOf(hops)}|into` }"
      :data-drop="`${keyOf(hops)}|into`"
      aria-hidden="true"
    />
  </span>
</template>

<style scoped>
/* the lane: the same token geometry as the bar's top lane. A condition's
 * parts stay together in one wrapper (`.tok-term`, TorFilter.vue says it):
 * nothing to a fine pointer, the one item that wraps in a block field */
.torf-lane {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--tor-filter-gap);
  min-height: var(--tor-filter-token-h);
}
.tok-term {
  display: contents;
}
.torf-lane > *,
.tok-term > * {
  height: var(--tor-filter-token-h);
  box-sizing: border-box;
  line-height: 1;
  flex: none;
  font: inherit;
}
.torf-lane > .tok.grp {
  height: auto;
  min-height: var(--tor-filter-token-h);
  align-self: stretch;
}
/* the zones need a REAL hit area (an empty span stretches to nothing
 * in a center-aligned lane): the token height, like every chip */
.torf-lane > .torf-dropzone {
  height: var(--tor-filter-token-h);
  align-self: center;
}
/* tokens: same skins as the bar (kept in lockstep — the lane is the
 * bar's own vocabulary, one level down) */
.tok {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
  max-width: var(--tor-filter-chip-max-w);
  border-radius: var(--tor-radius-control);
  cursor: default;
}
.tok-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tok.field {
  border: 1px solid transparent;
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
  font-size: var(--tor-text-xs);
  padding: 0 6px 0 4px;
  cursor: pointer;
}
.tok.field:hover {
  background: var(--color-row-bg-hover);
}
.tok.field.unknown {
  border: 1px dashed var(--color-intent-danger-border);
}
.tok-op {
  color: var(--color-text-secondary);
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-2xs);
}
.tok.value {
  border: 1px solid var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-xs);
  padding: 0 2px 0 8px;
}
.tok.value.emptyword {
  border-color: var(--color-border-subtle);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
}
.tok-editbtn {
  border: 0;
  background: none;
  padding: 0;
  min-width: 0;
  color: inherit;
  font: inherit;
  cursor: text;
  display: inline-flex;
  align-items: center;
}
.tok-editbtn .tok-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tok-editbtn:hover .tok-text,
.tok-editbtn:focus-visible .tok-text {
  text-decoration: underline dotted;
}
.tok-editbtn:focus-visible {
  
  
  border-radius: var(--tor-radius-control);
}
.tok-value-edit {
  border: 0;
  background: none;
  padding: 0;
  min-width: 5ch;
  max-width: 100%;
  color: inherit;
  font: inherit;
  font-size: var(--tor-text-xs);
  outline: none;
}
.tok.raw {
  border: 1px solid var(--tor-chip-border);
  background: var(--tor-chip-bg);
  color: var(--tor-chip-text);
  font-size: var(--tor-text-xs);
  font-family: var(--tor-font-mono);
  padding: 0 2px 0 4px;
}
.tok.conn {
  border: 1px solid transparent;
  background: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  font-weight: 500;
  padding: 0 6px;
  cursor: pointer;
}
.tok.conn.or {
  border-color: var(--color-border-default);
  color: var(--color-text-secondary);
}
.tok.conn:hover {
  background: var(--color-row-bg-hover);
  border-color: var(--color-border-strong);
}
/* selection + drag states */
.tok.sel {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
.tok.dragging {
  opacity: 0.4;
}
/* the grip: visible on hover/focus-within its token, always in the
 * a11y tree (opacity only, never display) */
.tok-grip {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: grab;
  padding: 0;
  font: inherit;
  opacity: 0;
}
.tok:hover .tok-grip,
.tok-grip:focus-visible,
.tok-grip:hover {
  opacity: 1;
}
.tok-grip[aria-pressed='true'] {
  opacity: 1;
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
.tok-xbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border: 0;
  background: none;
  color: inherit;
  opacity: 0.7;
  cursor: pointer;
  padding: 0;
  border-radius: var(--tor-radius-control);
}
.tok-xbtn:hover {
  opacity: 1;
  background: var(--color-control-bg-hover);
}
/* the group block: the bracket chrome + the recursive lane */
.tok.grp {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  padding: 2px 4px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  animation: tor-fade-in var(--tor-motion-fast) var(--tor-ease-out);
}
.grp-bracket {
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  font-weight: 600;
}
.grp-act {
  color: var(--color-text-muted);
}
/* drop zones: thin carets; OR zones pill-wide */
.torf-dropzone {
  width: 6px;
  min-width: 6px;
  box-sizing: border-box;
  border-radius: 0;
  background: var(--color-border-subtle);
  /* S6b (L10/L11): the caret's growth is LAYOUT during a drag — it
   * snaps 1:1 with the pointer (§6.3's splitter law); only the
   * highlight color animates, on the token duration */
  transition: background var(--tor-motion-fast) var(--tor-ease-out);
}
.torf-dropzone.orz {
  width: 18px;
  min-width: 18px;
}
.torf-dropzone.on {
  width: 10px;
  background: var(--color-focus-ring);
}
.torf-dropzone.intz {
  min-width: 14px;
}
/* ── A CONDITION UNDER A FINGER (openspec fix-touch-floors-rest, R6): the
 * lane keeps the bar's laws for its own vocabulary (TorFilter.vue's block
 * says them whole). Its chips wear tor-hit in the template; here the crosses
 * that are not drawn, the button that fills its chip, the crosses that stay
 * 44 wide, the grips (never in the bar, always in a block field: drawn,
 * 44 wide, touch-action: none), a group's verbs over its conditions, and the
 * lane's lines 20 px apart. The bar's capture reaches nothing here: the
 * lane's elements carry this sheet's scope alone */
@media (pointer: coarse) {
  .tok.value > .tok-xbtn {
    display: none;
  }
  .tok.value.emptyword {
    padding-right: 8px;
  }
  .tok.value:has(> .tok-editbtn) {
    padding: 0;
  }
  .tok.value > .tok-editbtn {
    height: 22px;
    padding: 0 8px;
  }
  .tok.raw > .tok-xbtn,
  .tok.grp > .tok-xbtn {
    min-width: 44px;
  }
  .torf-bar:not(.block) .tok-grip {
    display: none;
  }
  .torf-bar.block .tok-grip {
    min-width: 44px;
    opacity: 1;
    touch-action: none;
  }
  /* a group's verbs over its conditions (TorFilter.vue says it) */
  .torf-bar:is(.editing, .block) .tok.grp {
    flex-wrap: wrap;
    max-width: 100%;
    height: auto;
    padding-block: 10px;
    row-gap: 20px;
  }
  .torf-bar:is(.editing, .block) .tok.grp > .torf-lane {
    flex: 1 1 calc(100% - 24px);
  }
  .torf-bar:is(.editing, .block) .torf-lane {
    row-gap: 20px;
  }
  .torf-bar.block .tok-term {
    display: inline-flex;
    flex: 0 1 auto;
    flex-wrap: wrap;
    align-items: center;
    column-gap: var(--tor-filter-gap);
    row-gap: 20px;
    height: auto;
    min-width: 0;
    max-width: 100%;
  }
}
@media (prefers-reduced-motion: reduce) {
  .tok.grp,
  .torf-dropzone {
    animation: none;
    transition: none;
  }
}
</style>
