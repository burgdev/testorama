<script setup lang="ts">
/**
 * ReportCompareView (openspec add-ui-refactor D0.4): the DEV-ONLY parity
 * page at /testruns/{id}/report/compare-awesome-testorama/ — the vendored
 * Awesome app and our composed style side-by-side on one #rid. Kept
 * deliberately trivial (two frames + a header); the frames are same-origin
 * mounts the server already serves. Not part of product navigation (the
 * how-to documents it); trivially removable. ('compare' alone is a
 * RESERVED namespace segment for future comparison features — user
 * decision, D0.4.)
 *
 * HASH SHARING, honestly: a frame's replaceState/hashchange NEVER fires
 * the parent's hashchange — the only real channels are
 *   (a) the address bar: a parent hashchange re-boots BOTH frames on the
 *       new #rid (each frame is its own document with its own hash
 *       router), and
 *   (b) OUR style view, which posts its selection to its parent (the
 *       message listener below re-boots the awesome frame + mirrors the
 *       parent's URL, without rebooting the frame that clicked).
 * The vendored awesome app cannot post back (never forked): clicks inside
 * IT do not sync out — that direction is unsynced by design.
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { awesomeStyleUrl, testoramaStyleUrl } from '@/lib/reportStyles'
import ReportViewer from '@/components/report/ReportViewer.vue'

const route = useRoute()
const testrunId = computed(() => String(route.params.testrunId ?? ''))
const awesomeSrc = computed(() => awesomeStyleUrl(testrunId.value))
const torSrc = computed(() => testoramaStyleUrl(testrunId.value))

/** the shared #rid: what the address bar carried, or what our style view
 *  last selected (message below) — drives the AWESOME frame's src. */
const hash = ref('')
/** what the address bar carried at boot / on the last parent hashchange —
 *  the ONLY thing that re-boots our frame (its own selections arrive as
 *  messages instead, so it never reboots on its own click). */
const bootHash = ref('')
const awesomeKey = ref(0)

function readHash() {
  hash.value = window.location.hash
  bootHash.value = window.location.hash
  awesomeKey.value++ // force the awesome frame onto the new hash
}

/** our style view's selection: sync the awesome frame + mirror the
 *  address bar (replaceState — no history spam, and it does NOT fire
 *  hashchange, so no loop). */
function onMessage(e: MessageEvent) {
  if (e.origin !== window.location.origin) return
  const data = (e.data ?? {}) as { type?: string; rid?: string }
  if (data.type !== 'testorama-report-selection' || !data.rid) return
  const next = `#${data.rid}`
  if (next === hash.value) return
  hash.value = next
  awesomeKey.value++
  window.history.replaceState(null, '', next)
}

onMounted(() => {
  window.addEventListener('hashchange', readHash)
  window.addEventListener('message', onMessage)
})
onBeforeUnmount(() => {
  window.removeEventListener('hashchange', readHash)
  window.removeEventListener('message', onMessage)
})
watch(() => route.params.testrunId, readHash, { immediate: true })

const awesomeHref = computed(() => awesomeSrc.value + hash.value)
</script>

<template>
  <div
    class="cmp"
    data-testid="report-compare-view"
  >
    <header class="cmp-head">
      <span class="cmp-title">Report style parity — Awesome vs Testorama</span>
      <span class="cmp-note">same testrun, same <code>#rid</code> — functional parity, not pixel parity</span>
    </header>
    <div class="cmp-body">
      <div class="cmp-frame">
        <span class="cmp-label">Awesome (vendored)</span>
        <ReportViewer
          :key="awesomeKey"
          :src="awesomeHref"
          title="Awesome report"
        />
      </div>
      <div class="cmp-frame">
        <span class="cmp-label">Testorama (composed)</span>
        <!-- only the ADDRESS BAR re-boots this frame (bootHash): its own
             selections post to the parent instead — see the header note -->
        <iframe
          class="cmp-iframe"
          :src="torSrc + bootHash"
          title="Testorama composed report"
          data-testid="compare-frame-testorama"
        />
      </div>
    </div>
  </div>
</template>

<style scoped>
/* fixed-height column: each frame scrolls inside itself (scroll law) */
.cmp {
  display: flex;
  flex-direction: column;
  height: 100dvh;
  min-height: 0;
  background: var(--color-bg-canvas);
}
.cmp-head {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-3);
  padding: var(--tor-space-2) var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
  flex: none;
}
.cmp-title {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.cmp-note {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.cmp-body {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1px;
  background: var(--color-border-subtle);
}
.cmp-frame {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  background: var(--color-bg-primary);
}
.cmp-label {
  flex: none;
  padding: 4px var(--tor-space-3);
  font-size: var(--tor-text-xs);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-text-muted);
  border-bottom: 1px solid var(--color-border-subtle);
}
.cmp-iframe {
  flex: 1;
  width: 100%;
  border: 0;
  min-height: 0;
}
</style>
