<script setup lang="ts">
/**
 * The TorListRow section: the slot container in its hosts' forms. The
 * case row (two lines with `hang`: status, index and name over the fn:
 * line and the counts, the status and the index a lead column over both
 * lines), the defect row (the tall variant: the id chip, the state and
 * the age over the title, the owner's id-first order), the hang on a
 * tall row (the closeout's combination: the tall floor wins), the one-line
 * canonical row, selection (the shared band and the status accent), the
 * narrow List form's hairline, the link row, and the table form
 * (`as="tr"`: the host's own cells, and the named slots as cells). Pure
 * fixtures.
 */
import { ref } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import { TreeItemIcon } from '@allurereport/web-components/core'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import TorListRow from '@/components/ui/TorListRow.vue'
import type { TorListRowSlot } from '@/components/ui/torListRow.types'
import TorStatusLabel from '@/components/ui/TorStatusLabel.vue'
import { PreactIsland } from '@/lib/preactIsland'
import { FIXTURE_IDS } from '../fixtures'

interface CaseRow {
  id: string
  status: string
  index: number
  name: string
  fn: string
  runs: number
}

const CASES: CaseRow[] = [
  { id: 'c1', status: 'failed', index: 1, name: 'api/login/timeout', fn: 'fn:3c9a7bd1ca54bdf492f4b1e52a…', runs: 1 },
  { id: 'c2', status: 'failed', index: 2, name: 'test_checkout', fn: 'fn:be3bc50c15df92f4b1e524…', runs: 1 },
  { id: 'c3', status: 'broken', index: 3, name: 'test_preview_dashboard', fn: 'fn:20e9059fcde70ac1086c5fb65a…', runs: 1 },
  { id: 'c4', status: 'passed', index: 4, name: 'test_reruns_results', fn: 'fn:755e71dec67bba185a433e5158…', runs: 1 },
]
/** the case row's binding: status, index and title on line 1; the fn: line and the counts on line 2 */
const CASE_LINES: readonly (readonly TorListRowSlot[])[] = [['status', 'id', 'title'], ['meta', 'counts']]
/** the defect row's binding (the owner's order): the id chip, the state word and the age on line 1; the title on line 2 */
const DEFECT_LINES: readonly (readonly TorListRowSlot[])[] = [['id', 'status', 'meta'], ['title']]

interface DefectRow {
  id: string
  state: string
  age: string
  title: string
}

const DEFECTS: DefectRow[] = [
  { id: FIXTURE_IDS.defect, state: 'New', age: 'updated 5d ago', title: '(?i)Connection reset by peer' },
  { id: 'dfc_01M6VZA2NM02VB4BP69DFC39B', state: 'New', age: 'updated 5d ago', title: '(?i)Timeout waiting for the card form' },
  { id: 'dfc_01M6VZA2NM02VB4BP69DFC39C', state: 'Muted', age: 'last seen 5d ago', title: 'Broken result with no message · CASE-B2…' },
]

interface RunRow {
  name: string
  subtitle: string
  status: string
  started: string
  duration: string
  pass: string
}

const RUNS: RunRow[] = [
  { name: 'err_lane#1', subtitle: 'Error panel showcase', status: 'failed', started: '5d ago', duration: '30s', pass: '0%' },
  { name: 'live-run#45', subtitle: 'Python demo suite', status: 'failed', started: '5d ago', duration: '10s', pass: '67%' },
  { name: 'ci-nightly#2', subtitle: 'Nightly regression #2', status: 'passed', started: '5d ago', duration: '22s', pass: '88%' },
]
/** the List table's narrow form: status, title and meta on line 1; the counts on line 2 */
const RUN_LINES: readonly (readonly TorListRowSlot[])[] = [['status', 'title', 'meta'], ['counts']]
const RUN_HREF: RouteLocationRaw = { name: 'testruns', params: { spaceId: 'general', project: 'demo' } }

const selectedCase = ref('c1')
const selectedDefect = ref(FIXTURE_IDS.defect)
const STATUS_COLOR: Record<string, string> = {
  failed: 'var(--color-status-failed-text)',
  broken: 'var(--color-status-broken-text)',
  passed: 'var(--color-status-passed-text)',
  skipped: 'var(--color-status-skipped-text)',
  unknown: 'var(--color-status-unknown-text)',
}
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-list-row"
  >
    <h2>TorListRow</h2>
    <p class="sec-note">
      A slot container with no fixed order and no fixed line form: the host assigns each slot to a line through the lines recipe. Two heights: 34px one-line (as="tr", --tor-row-height) and the 36px two-line floor; the tall variant is the defect row's 52px (44 at 640); hang makes the parts before the title a lead column over both lines (a 38px floor with its air between rows), and on a tall row the tall floor wins.
    </p>

    <div class="demos">
      <div class="demo">
        <h3>The case row (the Workspace master, with hang): status, index, title over the fn: line and the counts, the status and the index one lead column over both lines; line 1 selected</h3>
        <ul class="list">
          <TorListRow
            v-for="c in CASES"
            :key="c.id"
            hang
            :lines="CASE_LINES"
            :selected="c.id === selectedCase"
            :style="{ '--tor-row-accent': STATUS_COLOR[c.status] }"
            @click="selectedCase = c.id"
          >
            <template #status>
              <span class="sicon">
                <PreactIsland
                  class="sicon-svg"
                  :comp="TreeItemIcon"
                  :island-props="{ status: c.status }"
                />
              </span>
            </template>
            <template #id>
              {{ c.index }}
            </template>
            <template #title>
              {{ c.name }}
            </template>
            <template #meta>
              {{ c.fn }}
            </template>
            <template #counts>
              <span class="sg-count tor-nums">{{ c.runs }} run</span>
            </template>
          </TorListRow>
        </ul>
      </div>
      <div class="demo">
        <h3>The defect row (tall variant, the owner's id-first order): the id chip, the state and the age over the title</h3>
        <ul class="list">
          <TorListRow
            v-for="d in DEFECTS"
            :key="d.id"
            variant="tall"
            :lines="DEFECT_LINES"
            :selected="d.id === selectedDefect"
            @click="selectedDefect = d.id"
          >
            <template #id>
              <TorEntityId
                :id="d.id"
                kind="defect"
                variant="chip"
              />
            </template>
            <template #status>
              <span class="sg-state">{{ d.state }}</span>
            </template>
            <template #meta>
              {{ d.age }}
            </template>
            <template #title>
              <span class="sg-title">{{ d.title }}</span>
            </template>
          </TorListRow>
        </ul>
      </div>
      <div class="demo">
        <h3>The hang on a tall row (hang + variant="tall"): the tall floor wins (52px; 44px at 640 and below), the lead column and the inset kept; a lead slot the host leaves out (the index) hangs nothing</h3>
        <ul class="list">
          <TorListRow
            v-for="c in CASES.slice(0, 2)"
            :key="c.id"
            hang
            variant="tall"
            :lines="[['status', 'id', 'title'], ['meta', 'counts']]"
          >
            <template #status>
              <span class="sicon">
                <PreactIsland
                  class="sicon-svg"
                  :comp="TreeItemIcon"
                  :island-props="{ status: c.status }"
                />
              </span>
            </template>
            <template #title>
              {{ c.name }}
            </template>
            <template #meta>
              {{ c.fn }}
            </template>
            <template #counts>
              <span class="sg-count tor-nums">{{ c.runs }} run</span>
            </template>
          </TorListRow>
        </ul>
      </div>
      <div class="demo demo-tr">
        <h3>The same table at 1024 and up (as="tr", one line at --tor-row-height): the host's own cells keep the table's semantics</h3>
        <table class="tbl">
          <thead>
            <tr>
              <th>Verdict</th>
              <th>Testrun</th>
              <th>Started</th>
              <th>Duration</th>
              <th>Pass</th>
            </tr>
          </thead>
          <tbody>
            <TorListRow
              v-for="r in RUNS"
              :key="r.name"
              as="tr"
            >
              <td><TorStatusLabel :status="r.status" /></td>
              <td class="sg-cell-main">
                {{ r.name }}
                <span class="sg-cell-sub">{{ r.subtitle }}</span>
              </td>
              <td>{{ r.started }}</td>
              <td class="tor-nums">
                {{ r.duration }}
              </td>
              <td class="tor-nums">
                {{ r.pass }}
              </td>
            </TorListRow>
          </tbody>
        </table>
      </div>
      <div class="demo">
        <h3>The narrow List form: one recipe at two tiers. The two-line rows with the hairline (status, title, meta over the counts)</h3>
        <ul class="list list-rows">
          <TorListRow
            v-for="r in RUNS"
            :key="r.name"
            :lines="RUN_LINES"
            separated
          >
            <template #status>
              <span class="sicon">
                <PreactIsland
                  class="sicon-svg"
                  :comp="TreeItemIcon"
                  :island-props="{ status: r.status }"
                />
              </span>
            </template>
            <template #title>
              {{ r.name }}
            </template>
            <template #meta>
              {{ r.subtitle }}
            </template>
            <template #counts>
              <span class="sg-count tor-nums">{{ r.duration }} · {{ r.pass }}</span>
            </template>
          </TorListRow>
        </ul>
      </div>
      <div class="demo demo-tr">
        <h3>The named slots as cells (a two-line recipe flattens to one row of td), dense and selected</h3>
        <table class="tbl tbl-narrow">
          <thead>
            <tr>
              <th>Verdict</th>
              <th>Testrun</th>
              <th>Subtitle</th>
            </tr>
          </thead>
          <tbody>
            <TorListRow
              as="tr"
              :lines="[['status', 'title'], ['meta']]"
              dense
              selected
            >
              <template #status>
                <TorStatusLabel status="passed" />
              </template>
              <template #title>
                ci-nightly#2
              </template>
              <template #meta>
                Nightly regression #2
              </template>
            </TorListRow>
          </tbody>
        </table>
      </div>
      <div class="demo">
        <h3>The one-line canonical order (no recipe); the link row (href: the row is the link)</h3>
        <ul class="list list-rows">
          <TorListRow>
            <template #status>
              <TorStatusLabel status="failed" />
            </template>
            <template #id>
              <TorEntityId
                :id="FIXTURE_IDS.run"
                kind="run"
              />
            </template>
            <template #title>
              err_lane#1
            </template>
            <template #meta>
              5d ago
            </template>
            <template #counts>
              <span class="sg-count tor-nums">1 · 1</span>
            </template>
            <template #actions>
              <button
                type="button"
                class="tor-btn ghost small"
              >
                Hide
              </button>
            </template>
          </TorListRow>
          <TorListRow
            :href="RUN_HREF"
            :lines="[['status', 'title'], ['meta']]"
          >
            <template #status>
              <TorStatusLabel status="passed" />
            </template>
            <template #title>
              ci-nightly#2 (the whole row is the link)
            </template>
            <template #meta>
              Nightly regression #2
            </template>
          </TorListRow>
        </ul>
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
/* the host's list: no bullets, the registry's 4px air */
.list {
  list-style: none;
  margin: 0;
  padding: var(--tor-space-1) 0;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
}
/* the demos side by side at the wide tier (the section fits the
 * viewport), stacked below */
.demos {
  display: grid;
  grid-template-columns: minmax(0, 1.25fr) minmax(0, 1fr);
  gap: var(--tor-space-3) var(--tor-space-6);
  align-items: start;
}
.demo {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  min-width: 0;
}
.demo h3 {
  margin: 0;
}
/* the status icon box: Cases' .sicon (the Allure glyph, every tier) */
.sicon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  width: 18px;
  height: 18px;
}
.sicon-svg {
  display: inline-flex;
}
@media (max-width: 1023px) {
  .demos {
    grid-template-columns: 1fr;
  }
  /* the table form is the List's 1024-and-up tier: below it the body is
   * the two-line form (the tier switch is the List tables' only) */
  .demo-tr {
    display: none;
  }
}
.tbl-narrow {
  width: auto;
  min-width: 280px;
}
.sg-count {
  font-size: var(--tor-text-min);
  color: var(--color-text-secondary);
}
.sg-state {
  font-size: var(--tor-text-sm);
  font-weight: 500;
}
/* the defect title: the host's own clipping at the front (the owner's
 * ask 9), in the title slot */
.sg-title {
  display: block;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
/* the table form: the host's table grammar */
.tbl {
  border-collapse: collapse;
  width: 100%;
  font-size: var(--tor-text-sm);
}
.tbl th {
  text-align: left;
  white-space: nowrap;
  padding: 0 var(--tor-space-1-5);
  height: var(--tor-row-height);
  font-size: var(--tor-text-min);
  font-weight: 500;
  color: var(--color-text-muted);
  border-bottom: 1px solid var(--color-border-subtle);
}
.tbl td {
  padding: 0 var(--tor-space-1-5);
  border-bottom: 1px solid var(--color-border-subtle);
  white-space: nowrap;
}
.sg-cell-main {
  font-weight: 500;
}
.sg-cell-sub {
  margin-left: var(--tor-space-2);
  font-weight: 400;
  color: var(--color-text-secondary);
}
</style>
