<script setup lang="ts">
/**
 * ReportRedirectView (openspec add-report-redesign, task 1.2): the
 * legacy deep-route mounts (/testruns/{id}/report and …/report/testorama)
 * no longer render a report — the report lives at the project-scoped
 * /projects/{p}/testruns/{id}/report/#<hash>. The server still serves
 * the SPA shell at the old paths (the awesome viewer + data mounts are
 * untouched), so this component exists to keep every old bookmark
 * working: it resolves the run's project from the mount's own
 * summary.json data file (the same boot convention as the per-result
 * doc — external deep links carry no app context), then replaces the
 * URL with the new route.
 *
 * Preserved across the redirect: the #<result-hash> selection and the
 * old ?layout=single semantics (mapped onto the chrome-free external
 * view — the single-test layout's successor).
 */
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '@/api/client'
import { projectsStoreOrNull, spaceSegmentOf } from '@/lib/spaceNav'
import { reportHashRid } from '@/lib/reportHash'

const route = useRoute()
const router = useRouter()
// tolerant: the legacy mounts may render in a router-only mount (the
// spec pattern) — degrade to the empty listing, never throw at setup
const projects = projectsStoreOrNull()

const testrunId = ref(String(route.params.testrunId ?? ''))
const error = ref('')

async function redirect() {
  error.value = ''
  try {
    const summary = await api<{ testorama?: { project?: string } }>(
      `/testruns/${encodeURIComponent(testrunId.value)}/report/testorama/summary.json`,
    )
    const project = summary.testorama?.project
    if (!project) throw new Error('the report data carries no project block')
    // the space segment (add-spaces-first-class): the legacy mount
    // carries none, so the project's OWN space from the visibility-
    // scoped listing answers (general for ungrouped/unknown — the
    // server's URL grammar heals a wrong segment on reload)
    await projects?.load().catch(() => {})
    const spaceId = spaceSegmentOf(project, projects?.items ?? [])
    // the hash lives on the ROUTE (memory-history mounts in tests never
    // see it in window.location — and even in a browser the route object
    // is the single source of truth). fix-report-tab-hash: the hash may
    // carry tab segments beside the rid — parse it with the grammar
    // (lib/reportHash), never slice it by hand
    const rid = reportHashRid(route.hash)
    const hash = route.hash || undefined
    // ?layout=single + #rid was the detail-only mount — its successor is
    // the chrome-free external view (same content, own shareable URL);
    // a tab-only hash has no result to show alone, so it rides the
    // report redirect verbatim instead
    if (route.query.layout === 'single' && rid) {
      await router.replace({
        name: 'report-external',
        params: { spaceId, project, testrunId: testrunId.value, resultId: rid },
      })
      return
    }
    await router.replace({ name: 'testrun-report', params: { spaceId, project, testrunId: testrunId.value }, hash })
  } catch (err) {
    error.value = (err as Error).message
  }
}

onMounted(() => void redirect())
watch(testrunId, () => void redirect())
</script>

<template>
  <div
    class="legacy"
    role="status"
    :aria-busy="!error"
  >
    <template v-if="error">
      <p role="alert">
        This report link is broken: {{ error }}
      </p>
      <p class="hint">
        The run may not exist, or its data files are unavailable. Open the
        test run from the project's Test runs list instead.
      </p>
    </template>
    <template v-else>
      <p>Moving to the report's new location…</p>
      <p class="hint">
        Report URLs now live under the project's space:
        <code>/spaces/&#123;space&#125;/projects/&#123;project&#125;/testruns/&#123;id&#125;/report/</code>
      </p>
    </template>
  </div>
</template>

<style scoped>
.legacy {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--tor-space-2);
  min-height: 60vh;
  padding: var(--tor-space-6);
  text-align: center;
  color: var(--color-text-secondary);
}
.legacy p {
  margin: 0;
}
.hint {
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  max-width: 46ch;
}
.hint code {
  font-size: var(--tor-text-xs);
}
</style>
