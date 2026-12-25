<script setup lang="ts">
/**
 * Filter syntax help (RSQL/FIQL) — ported from the PoC's FilterHelpDialog
 * (the dialog the user praised), adapted to Testorama's field vocabulary:
 * built-in testrun fields + project properties + verdict/lifecycle/status.
 *
 * S6b (§7.8's ladder verdict: "engine only, TorDialog" — the licensed
 * help dialog): the layer stack owns Esc, focus, the inert set and the
 * mask tap; this component owns NO key handling and NO trap of its own
 * (the useFocusTrap heritage is retired, L17). The host drives `open`
 * through the v-model; every close path lands on `update:open`.
 */
import TorDialog from '@/components/ui/TorDialog.vue'

defineProps<{ open: boolean }>()
const emit = defineEmits<{ 'update:open': [open: boolean] }>()

const ROWS: { op: string; what: string; example: string }[] = [
  { op: ';', what: 'AND: every condition must match', example: 'branch==main;verdict==failed' },
  { op: ',', what: 'OR: any condition may match', example: 'verdict==failed,verdict==broken' },
  { op: '( )', what: 'grouping', example: '(verdict==failed,verdict==broken);branch==main' },
  { op: '==  !=', what: 'equals / not equals', example: 'lifecycle!=live' },
  { op: '=ge= =le= =gt= =lt=', what: 'comparison (>= <= > <)', example: 'failed=gt=0' },
  { op: '=in=', what: 'one of a list', example: 'env=in=(qa,stage)' },
  { op: '=out=', what: 'none of a list', example: 'env=out=(qa,stage)' },
  { op: "''", what: 'quote values with special characters', example: "zone=='east-1'" },
]

/** fix-audit-cluster-3, finding 8 (the 390 hard clip): RSQL examples
 * are long unbreakable mono tokens — at the compact tier the ops
 * table overflowed the fullscreen body and clipped mid-token at a
 * FIXED x (the scroll container's edge, identical on every row:
 * "env=out=(qa, stag" cut). Wrapping needs break OPPORTUNITIES, and
 * the honest ones for filter syntax are the operator boundaries
 * (`,`, `;`, `(`, `)`): segments render with <wbr> between them, so
 * lines fold between clauses, never mid-token, and every row wraps
 * the SAME way. `overflow-wrap: anywhere` stays as the last-resort
 * guard for a segment still wider than the column. */
const EXAMPLE_SEG = /([,;()])/
function exampleSegments(example: string): string[] {
  return example.split(EXAMPLE_SEG).filter((s) => s !== '')
}
</script>

<template>
  <!-- eslint-disable-next-line vue/max-attributes-per-line --><!-- L19: transient rides the tag line -->
  <TorDialog transient reading :open="open" title="Filter syntax (RSQL)" :width="640" data-testid="filter-help-dialog" @update:open="(v: boolean) => !v && emit('update:open', false)">
    <div class="help-body">
      <p>
        Filters run over every testrun dimension: built-in fields plus the properties your uploads
        carry (branch, env, device, anything). Fields and values autocomplete in the filter bar;
        the chip builder covers AND conditions. Use
        <span class="tor-mono">,</span> and <span class="tor-mono">( )</span> when you need OR or
        grouping: type them in the field, or use Expand (the "Expand the filter" icon, Ctrl+Shift+F;
        the icon stands once a filter is applied).
      </p>
      <table class="ops">
        <tbody>
          <tr
            v-for="r in ROWS"
            :key="r.op"
          >
            <th><code>{{ r.op }}</code></th>
            <td>{{ r.what }}</td>
            <td>
              <code class="tor-mono example"><template
                v-for="(seg, i) in exampleSegments(r.example)"
                :key="i"
              >{{ seg }}<wbr></template></code>
            </td>
          </tr>
        </tbody>
      </table>
      <p>
        Built-in fields: <span class="tor-mono">verdict</span>,
        <span class="tor-mono">lifecycle</span>, <span class="tor-mono">branch</span>,
        <span class="tor-mono">build_name</span>, <span class="tor-mono">external_ref</span>,
        <span class="tor-mono">started</span>, <span class="tor-mono">finished</span>,
        <span class="tor-mono">duration</span>, and the counters
        (<span class="tor-mono">passed</span>, <span class="tor-mono">failed</span>,
        <span class="tor-mono">broken</span>, <span class="tor-mono">skipped</span>,
        <span class="tor-mono">total</span>, <span class="tor-mono">flaky</span>).
        <span class="tor-mono">started</span> / <span class="tor-mono">finished</span> accept
        <span class="tor-mono">YYYY-MM-DD</span> dates:
        <span class="tor-mono">finished=ge=2026-01-01</span>.
      </p>
      <p>
        Precedence: <span class="tor-mono">;</span> (AND) binds tighter than
        <span class="tor-mono">,</span> (OR). A run missing a filtered property is excluded, not an
        error.
      </p>
    </div>
  </TorDialog>
</template>

<style scoped>
.help-body {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  max-width: 75ch;
}
/* FIXED layout with explicit column budgets (finding 8, round 3):
 * `overflow-wrap: anywhere` collapses a cell's min-content to ONE
 * character, so auto layout starved the example column to ~78px and
 * every long segment broke mid-token through the guard. Fixed
 * columns give the examples ~46% (a ~13-16ch mono segment fits one
 * line; longer examples fold at the <wbr> operator boundaries), the
 * ops and the descriptions share the rest. `break-word` (never
 * `anywhere`) stays as the last resort — it does not participate in
 * intrinsic sizing, and under fixed layout there is nothing to
 * starve. */
.ops {
  border-collapse: collapse;
  width: 100%;
  table-layout: fixed;
}
.ops tr > :nth-child(1) {
  width: 20%;
}
.ops tr > :nth-child(2) {
  width: 34%;
}
.ops tr > :nth-child(3) {
  width: 46%;
}
.ops th {
  text-align: left;
  font-weight: 500;
  padding: 4px 12px 4px 0;
  vertical-align: top;
  /* the ops wrap at their own spaces ("=ge= =le= =gt= =lt=" folds to
   * two lines at the compact tier; desktop keeps one line — there is
   * room there) */
  white-space: normal;
}
.ops td {
  padding: 4px 12px 4px 0;
  vertical-align: top;
}
.ops code {
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  color: var(--color-text-primary);
}
/* the example column folds at OPERATOR boundaries (<wbr> between
 * segments, injected in the template) — break-word is only the
 * last-resort guard for a single segment wider than the column */
.ops code.example {
  overflow-wrap: break-word;
}
</style>
