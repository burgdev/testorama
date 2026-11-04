<script setup lang="ts">
/**
 * BareAttachmentView (attachment batch item 4): a shareable route that
 * renders ONLY the attachment — no shell, no nav, no report chrome.
 * The bytes are already served with the natural content-type + the
 * deny-all CSP (the existing attachment URL); this route wraps them in
 * the SAME sandboxed iframe the chip uses (scripts blocked by default;
 * the per-project allow_html_scripts setting can enable them).
 */
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { apiBlob } from '@/api/client'

const route = useRoute()
const testrunId = computed(() => (route.params.testrunId as string) ?? '')
const hash = computed(() => (route.params.hash as string) ?? '')

const objectUrl = ref('')
const loading = ref(true)
const error = ref('')
const mime = ref('')

async function load() {
  if (!testrunId.value || !hash.value) return
  loading.value = true
  error.value = ''
  try {
    const blob = await apiBlob(
      `/testruns/${encodeURIComponent(testrunId.value)}/report/data/attachments/${encodeURIComponent(hash.value)}`,
    )
    mime.value = blob.type
    objectUrl.value = URL.createObjectURL(blob)
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

onMounted(load)

/** html gets the sandboxed iframe; everything else renders via its
 *  natural type (img, video, text, download) */
const isHtml = computed(() => mime.value.includes('text/html'))
const isImage = computed(() => mime.value.startsWith('image/'))
const isVideo = computed(() => mime.value.startsWith('video/'))
</script>

<template>
  <div class="bare-att">
    <p
      v-if="loading"
      class="state"
    >
      Loading attachment…
    </p>
    <p
      v-else-if="error"
      class="state bad"
      role="alert"
    >
      {{ error }}
    </p>
    <template v-else-if="objectUrl">
      <!-- html: the SAME sandbox as the chip (scripts blocked by default) -->
      <iframe
        v-if="isHtml"
        :src="objectUrl"
        sandbox=""
        :title="`Attachment ${hash.slice(0, 12)}`"
        class="frame"
      />
      <img
        v-else-if="isImage"
        :src="objectUrl"
        :alt="`Attachment ${hash.slice(0, 12)}`"
        class="media"
      >
      <video
        v-else-if="isVideo"
        :src="objectUrl"
        controls
        class="media"
      />
      <a
        v-else
        :href="objectUrl"
        :download="hash"
        class="dl"
      >Download attachment ({{ mime }})</a>
    </template>
  </div>
</template>

<style scoped>
.bare-att {
  min-height: 100vh;
  display: flex;
  align-items: stretch;
  justify-content: center;
  background: var(--color-bg-primary);
}
.state {
  margin: auto;
  font-size: var(--tor-text-base);
  color: var(--color-text-muted);
}
.state.bad {
  color: var(--color-status-failed-text);
}
.frame {
  width: 100%;
  height: 100vh;
  border: 0;
}
.media {
  max-width: 100%;
  max-height: 100vh;
  margin: auto;
  object-fit: contain;
}
.dl {
  margin: auto;
  padding: var(--tor-space-4);
  color: var(--color-link-text);
  font-size: var(--tor-text-base);
}
</style>
