<script setup lang="ts">
/**
 * The TorIcon section (fix-icon-consistency 4.2): THE ICON SOURCE TABLE,
 * rendered — the full registry as a contact sheet at the ladder's rungs
 * (12 · 14 · 16 · 20 · 24), every cell source-tagged (see SHEET below).
 * The opus icon audit's Sheet.vue
 * (_work/icon-audit/scripts/) is the template.
 *
 * The registry is read from TorIcon's SOURCE (`?raw`) with the same two
 * entry regexes the law tests pin (torIconRegistry.spec, glyphLaw.spec,
 * designSystemLaw L25), so the sheet can never drift from the registry:
 * a name added to TorIcon.vue appears here unedited. Both themes: the
 * page's own theme toggle — the glyph variables key on [data-theme].
 */
import TorIcon from '@/components/ui/TorIcon.vue'
import torSource from '@/components/ui/TorIcon.vue?raw'

const LADDER = [12, 14, 16, 20, 24] as const
const RUNG = { 12: 'xs', 14: 's', 16: 'm', 20: 'l', 24: 'xl' } as const
/** what each rung is for (DESIGN.md §Iconography, the --tor-icon-* tokens) */
const USE = {
  12: 'inline beside 12px text · chips · tab strips · tree markers',
  14: 'table rows · sort headers · toolbar buttons',
  16: 'controls · section headers — the default',
  20: 'the rail · prominent actions',
  24: 'empty states only',
} as const

/** a registry block's names, in declaration order (the tests' regexes) */
function block(from: string, to: string, entry: RegExp): string[] {
  const a = torSource.indexOf(from)
  const b = torSource.indexOf(to)
  if (a < 0 || b < a) return []
  return [...torSource.slice(a, b).matchAll(entry)].map((m) => m[1]!)
}
const ALLURE = block('const ALLURE: Record', 'const LUCIDE', /(?:^|\s)'?([\w-]+)'?:\s*allureIcons\.\w+/gm)
const LUCIDE = block('const LUCIDE', 'const REGISTRY', /^\s+'?([\w-]+)'?:\s*[A-Z]\w*,?\s*$/gm)
/** the fill exempts (`ALLURE_FILL = new Set([…])`) — outside the stroke rule */
const FILL = new Set(
  [...(/const ALLURE_FILL = new Set\(\[([\s\S]*?)\]\)/.exec(torSource)?.[1] ?? '').matchAll(/'([\w-]+)'/g)].map(
    (m) => m[1]!,
  ),
)

/** THE SHEET: two sections, every cell already source-tagged — `A` =
 *  Allure's set, `L` = Lucide, `A · fill` = one of the five filled marks
 *  that sit outside the stroke rule */
const SHEET = [
  { key: 'allure', title: 'Allure', cells: ALLURE.map((name) => ({ name, src: FILL.has(name) ? 'A · fill' : 'A' })) },
  { key: 'lucide', title: 'Lucide', cells: LUCIDE.map((name) => ({ name, src: 'L' })) },
] as const


/** THE PAIR-UNIT RULE, shown: a pair that flips on click is one source */
const PAIRS: { a: string; b: string; why: string }[] = [
  { a: 'eye', b: 'eye-off', why: 'one toggle pair — Lucide as a unit (the settings property toggle)' },
  { a: 'star', b: 'star-off', why: 'one favorite pair — Lucide as a unit' },
  { a: 'pin', b: 'pin-off', why: 'one pin pair — Lucide as a unit' },
  { a: 'chevron-left', b: 'chevron-right', why: 'the ONE recorded cross-source family: Allure ships no left chevron; measured equal (1.5px, round caps)' },
]

/** the law line, VERBATIM from DESIGN.md §Iconography (double-quoted:
 *  the owner's wording carries an apostrophe) */
const LAW =
  "One path (TorIcon), one stroke (1.5px non-scaling, full opacity; muted is a color token), one ladder (12/14/16/20/24), one glyph per concept; Allure wins where it has the concept and the surface is report-shaped or the concept is Allure's; Lucide carries the rest; a pair is one source unless measured equal (chevron-left, recorded)."
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-icon"
  >
    <h2>TorIcon</h2>
    <p class="sec-note">
      The one icon path — every glyph in the app renders through this component. Two sources behind one registry: Allure's set where it has the concept and the surface is report-shaped or the concept is Allure's, Lucide for the rest. No custom-drawn icons.
    </p>
    <p
      class="law"
      data-testid="sg-icon-law"
    >
      {{ LAW }}
    </p>

    <h3>The ladder</h3>
    <div class="ladder">
      <div
        v-for="s in LADDER"
        :key="s"
        class="rung"
        :data-testid="`sg-icon-rung-${s}`"
      >
        <span class="slot"><!-- a NON-entity glyph for the rung demo: the
          audited entity literals are read from ENTITY_GLYPH (glyphLaw 2) -->
          <TorIcon
            name="search"
            :size="s"
          /></span>
        <code>--tor-icon-{{ RUNG[s] }}</code>
        <b class="tor-nums">{{ s }}px</b>
        <small>{{ USE[s] }}</small>
      </div>
    </div>

    <template
      v-for="sec in SHEET"
      :key="sec.key"
    >
      <h3>{{ sec.title }} ({{ sec.cells.length }})</h3>
      <div
        class="grid"
        :data-testid="`sg-icon-${sec.key}`"
      >
        <div
          v-for="c in sec.cells"
          :key="c.name"
          class="cell"
          :data-src="c.src"
          :data-name="c.name"
          :data-testid="`sg-icon-${c.name}`"
        >
          <div class="row">
            <span
              v-for="s in LADDER"
              :key="s"
              class="slot"
            >
              <TorIcon
                :name="c.name"
                :size="s"
              />
            </span>
          </div>
          <code>{{ c.name }}</code>
        </div>
      </div>
    </template>

    <h3>Pairs — one source as a unit</h3>
    <div
      class="pairs"
      data-testid="sg-icon-pairs"
    >
      <div
        v-for="p in PAIRS"
        :key="p.a + p.b"
        class="pair"
      >
        <span class="slot"><TorIcon
          :name="p.a"
          :size="16"
        /></span>
        <span class="slot"><TorIcon
          :name="p.b"
          :size="16"
        /></span>
        <code>{{ p.a }}</code>
        <code>{{ p.b }}</code>
        <small>{{ p.why }}</small>
      </div>
    </div>
  </section>
</template>
<style scoped>
.sec {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.sec h2 {
  margin: 0;
  font-size: var(--tor-text-lg);
  font-weight: 600;
}
.sec h3 {
  margin: var(--tor-space-3) 0 0;
  font-size: var(--tor-text-min);
  font-weight: 500;
  color: var(--color-text-muted);
}
.sec-note {
  margin: 0;
  max-width: 75ch;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
}
/* the law line, verbatim from DESIGN.md §Iconography */
.law {
  margin: 0;
  max-width: 90ch;
  padding: var(--tor-space-2) var(--tor-space-3);
  border-left: 2px solid var(--tor-teal-600);
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
}
.ladder {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tor-space-3);
}
.rung {
  display: grid;
  grid-template-columns: auto auto auto;
  align-items: center;
  gap: var(--tor-space-1) var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
}
.rung small {
  grid-column: 1 / -1;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(170px, 1fr));
  gap: var(--tor-space-2);
}
.cell {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1);
  padding: var(--tor-space-2);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
}
/* the source tag: A · Allure (fill = outside the stroke rule) · L · Lucide */
.cell::after {
  content: attr(data-src);
  position: absolute;
  top: var(--tor-space-1);
  right: var(--tor-space-2);
  padding: 0 var(--tor-space-1);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
  font-weight: 500;
}
.cell[data-src='L']::after {
  color: var(--color-intent-primary-text);
}
.row,
.pair {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.slot {
  display: inline-flex;
  width: 26px;
  height: 26px;
  align-items: center;
  justify-content: center;
}
.cell code,
.rung code,
.pair code {
  font-size: var(--tor-text-min);
  color: var(--color-text-primary);
}
.pairs {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.pair {
  padding: var(--tor-space-1) 0;
  border-bottom: 1px solid var(--color-border-subtle);
}
.pair small {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
}
</style>
