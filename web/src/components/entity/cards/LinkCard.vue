<script setup lang="ts">
/**
 * The link card (§3.5): the URL host, the tracker state (open /
 * closed / the tracker's own word), and added by · when. THE LINK
 * RULING (S3, recorded in EntityCard.md): the wire has NO single-link
 * endpoint — links list per owner (defect/case extlinks) — so the
 * real registry's link fetch rejects and the frame renders its failed
 * state; no zone opens a link card (§3.7 gives link ids `copy`). The
 * card exists for the day the wire grows a single-link GET (registry
 * line + fetcher entry land together) and renders today from
 * provided data (tests, fixtures).
 */
import { computed } from 'vue'
import { relTime } from '@/lib/format'
import { safeHref } from '@/lib/safeUrl'
import { useEntityFetch, type EntityDataMap } from '../useEntityFetch'
import EntityCard from '../EntityCard.vue'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'

const props = defineProps<{
  id: string
  project: string
  /** data already in hand (the card contract's `data`) — the ONLY
   *  working source today (see the ruling above) */
  data?: EntityDataMap['link'] | null
}>()

const { data, loading, error } = useEntityFetch('link', () => props.id, () => props.project, () => props.data)

/** the URL's host — the citable part of a link (a full URL overflows
 *  the card; the href itself is the footer's job). Reads the FETCHED
 *  data, not props.data (the review's should-fix 10: identical today
 *  because `provided` is the only working source, but the day a
 *  single-link GET exists the fetch is the truth) */
const host = computed(() => {
  try {
    return new URL(data.value?.url ?? '').host
  } catch {
    return ''
  }
})

/** "open · ada · 2m ago" — the tracker state first (the fact a reader
 *  checks), then who added it and when */
const facts = computed(() => {
  const l = data.value
  if (!l) return []
  const out: Array<string | false> = [l.state || false, l.addedBy || false]
  if (l.addedAt) out.push(relTime(l.addedAt))
  return out
})

/** the open target through the one safe-URL gate — a foreign scheme
 *  (javascript:) renders NO link, exactly like every other href in
 *  the app; the frame re-checks (defense in depth) */
const safeUrl = computed(() => safeHref(data.value?.url))
</script>

<template>
  <EntityCard
    :id="id"
    kind="link"
    :loading="loading"
    :error="error"
    :open-in="host"
    :href="safeUrl"
  >
    <template v-if="data">
      <p class="lnk-card-host">
        {{ host }}
      </p>
      <TorMetaLine
        class="lnk-card-facts"
        :items="facts"
      />
    </template>
  </EntityCard>
</template>

<style scoped>
.lnk-card-host {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  font-weight: 600;
  overflow-wrap: anywhere;
}
.lnk-card-facts {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
}
</style>
