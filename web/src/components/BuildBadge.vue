<script setup lang="ts">
/**
 * BuildBadge (openspec add-test-strategy, layer 4): the UI's build
 * provenance stamp — git short SHA + build time, baked into the dist at
 * build time (scripts/gen-web-buildinfo.sh → web/src/generated/buildInfo.ts).
 *
 * Why: stale-serving (an old dist embedded in a fresh-looking binary)
 * used to be a forensic session. Now it is a glance — the stamp travels
 * with the bundle, so the browser shows the age of what it is actually
 * running. Compare against the server version in Settings → About.
 *
 * Quiet by design: mono micro-type in the sidenav rail footer; the full
 * stamp (SHA + UTC time) lives in the title tooltip and Settings → About.
 */
import { computed } from 'vue'
import { BUILD_SHA, BUILD_TS } from '@/generated/buildInfo'

/* widen the generated literals (string, not '' / 'dev'): the committed
 * buildInfo default is the falsy literal '' and the truthy branch would
 * narrow to never — the generator stamps arbitrary strings at build time */
const buildSha: string = BUILD_SHA
const buildTs: string = BUILD_TS

const short = computed(() => (buildTs ? `${buildSha} · ${buildTs.slice(11, 16)} UTC` : buildSha))
const full = computed(() =>
  buildTs ? `${buildSha} built ${buildTs.replace('T', ' ').replace('Z', ' UTC')}` : 'dev build (no build stamp)',
)
</script>

<template>
  <span
    class="build-badge tor-mono"
    data-testid="build-badge"
    :title="full"
  >build {{ short }}</span>
</template>

<style scoped>
.build-badge {
  display: inline-block;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--tor-text-2xs);
  line-height: 1.4;
  color: var(--color-text-muted);
}
</style>
