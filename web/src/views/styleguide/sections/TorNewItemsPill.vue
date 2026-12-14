<script setup lang="ts">
/**
 * The TorNewItemsPill section: the §8.5 new-items law on the harness
 * surface — rows arriving from background refreshes never shift the
 * user's view; they land in the pill until the user reveals them.
 *
 * The demo pane is a mini list wired to `useLiveList` and started
 * MID-SCROLL (the honest §8.5 reading position): arrivals hold in the
 * pill — count copy, the reveal click, the scroll-back, and that
 * scrolling to top never auto-reveals. The at-top/hover/order half
 * of the decision table is unit-pinned in web/tests/live/.
 */
import { computed, nextTick, onMounted, ref } from 'vue'
import TorNewItemsPill from '@/components/ui/TorNewItemsPill.vue'
import { useLiveList } from '@/composables/useLiveList'

interface DemoRow {
  id: string
  title: string
}

let nextRow = 1
function makeRow(): DemoRow {
  const n = nextRow++
  return { id: `run-${n}`, title: `Demo run ${n}` }
}

const rows = ref<DemoRow[]>(Array.from({ length: 14 }, makeRow))

const live = useLiveList<DemoRow>({
  keyOf: (r) => r.id,
  // the demo list is newest-first; arrivals at the TOP on reveal
  newestFirst: () => true,
})

/** start MID-LIST (two rows down): the reading position the pill is
 *  FOR — at top, arrivals land directly (unit-pinned); here every
 *  arrival holds, which is the half the pane demonstrates */
onMounted(() => {
  void nextTick(() => {
    const el = live.container.value
    if (el) el.scrollTop = 44
  })
})

/** simulate a background refresh: N unseen rows arrive while the user
 *  reads mid-list → the pill, never a shift (classify's verdict for a
 *  mid-list user: everything holds) */
function arrive(n: number): void {
  const fresh = Array.from({ length: n }, makeRow)
  const verdict = live.classify(fresh, rows.value)
  rows.value = [...verdict.land, ...rows.value]
}

function reveal(): void {
  const held = live.reveal()
  rows.value = [...held, ...rows.value]
}

const copy = computed(() =>
  live.pendingCount.value === 1 ? '1 new testrun is held' : `${live.pendingCount.value} new testruns are held`,
)
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-new-items-pill"
  >
    <h2>TorNewItemsPill</h2>
    <p class="sec-note">
      Rows arriving from background refreshes never shift under you: at the top of a newest-first list they
      insert with a one-time flash; anywhere else they wait in the "N new · Show" pill (sticky at the list
      top, announced politely). Nothing auto-reveals — only the pill's click does, and it scrolls to the
      arrivals.
    </p>

    <h3>The pill in a list</h3>
    <div class="pane">
      <div class="demo-actions">
        <button
          type="button"
          class="tor-btn ghost small"
          data-testid="sg-pill-arrive-1"
          @click="arrive(1)"
        >
          A background refresh brings 1 run
        </button>
        <button
          type="button"
          class="tor-btn ghost small"
          data-testid="sg-pill-arrive-3"
          @click="arrive(3)"
        >
          … brings 3 runs
        </button>
        <span
          class="hint"
          data-testid="sg-pill-state"
        >{{ copy }}</span>
      </div>
      <div
        :ref="(el) => { live.container.value = el as HTMLElement | null }"
        class="demo-list"
        data-testid="sg-pill-list"
      >
        <TorNewItemsPill
          :count="live.pendingCount.value"
          noun="testruns"
          noun-singular="testrun"
          testid="sg-pill"
          @reveal="reveal()"
        />
        <div
          v-for="r in rows"
          :key="r.id"
          class="demo-row"
        >
          {{ r.title }}
        </div>
      </div>
      <p class="hint">
        scroll the pane, bring more arrivals — the rows under you never move until you click Show (and
        scrolling back to the top reveals nothing on its own).
      </p>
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
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-secondary);
}
.sec-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  max-width: 75ch;
}
.pane {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
}
.demo-actions {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.demo-list {
  position: relative;
  height: 220px;
  overflow: auto;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  padding: 0 var(--tor-space-2);
}
.demo-row {
  padding: 10px 4px;
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-sm);
}
.hint {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
</style>
