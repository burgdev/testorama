<script setup lang="ts">
/**
 * BareAttachmentView (attachment batch item 4): a shareable route that
 * renders ONLY the attachment — no shell, no nav, no report chrome.
 * The bytes are read from the report's own attachment mount (the
 * `testorama` style's `data/attachments/`), served with the natural
 * content-type and the deny-all CSP. An image and a video show, a text
 * shows as text (to the inline cap), an HTML document renders in a
 * sandboxed iframe with EVERY script blocked (whatever the project allows
 * the chip), and any other kind is a download. A wrong guess cannot
 * execute: the sandbox, not the serving mime, is the boundary.
 *
 * HTML DETECTION (owner round 2026-11-10): the serving policy delivers
 * text/html attachments as inert text/plain, so the response type can
 * never say html — the view sniffs the document's leading bytes
 * (strict opener: doctype/html after optional whitespace/comments) and
 * RE-TYPES the blob for the sandboxed render. Anything that does not
 * open like an HTML document keeps the honest by-type treatment
 * (img/video/download); inert beats clever everywhere else.
 */
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { apiBlob } from '@/api/client'
import TorErrorState from '@/components/ui/TorErrorState.vue'

const route = useRoute()
const testrunId = computed(() => (route.params.testrunId as string) ?? '')
const hash = computed(() => (route.params.hash as string) ?? '')

const objectUrl = ref('')
const loading = ref(true)
const error = ref('')
/** the failed read's status: absent bytes are not asked for again */
const status = ref(0)
const guidance = ref<string>()
const correlationId = ref<string>()
const mime = ref('')
const isHtml = ref(false)
/** a text's own content; past the cap it is a download alone */
const text = ref<string | null>(null)
const TEXT_CAP_BYTES = 512 * 1024
const TEXT_TYPES = new Set(['application/json', 'application/xml', 'application/yaml', 'application/javascript'])
const isTextType = (type: string) => {
  const t = type.split(';')[0]!.trim()
  return t.startsWith('text/') || TEXT_TYPES.has(t) || t.endsWith('+json') || t.endsWith('+xml')
}

/** the strict HTML opener: an optional leading comment/whitespace then
 * `<!doctype html` or `<html` — what ansi2html, pytest-html and every
 * real HTML document emits; a text/plain log that merely mentions a
 * tag never matches */
const HTML_OPENER = /^\s*(?:<!--[\s\S]*?-->\s*)?(?:<!doctype\s+html|<html[\s>])/i

async function load() {
  if (!testrunId.value || !hash.value) return
  loading.value = true
  error.value = ''
  status.value = 0
  try {
    const blob = await apiBlob(
      `/testruns/${encodeURIComponent(testrunId.value)}/report/testorama/data/attachments/${encodeURIComponent(hash.value)}`,
    )
    mime.value = blob.type
    let typed = blob
    if (blob.type.includes('text/html')) {
      isHtml.value = true
    } else if (blob.type.startsWith('text/')) {
      // the inert downgrade plane: sniff the opener, re-type for the
      // render (the sandbox stays the boundary)
      const head = (await blob.slice(0, 1024).text()).toLowerCase()
      if (HTML_OPENER.test(head)) {
        isHtml.value = true
        typed = new Blob([blob], { type: 'text/html' })
      }
    }
    if (!isHtml.value && isTextType(blob.type) && blob.size <= TEXT_CAP_BYTES) text.value = await blob.text()
    objectUrl.value = URL.createObjectURL(typed)
  } catch (err) {
    const e = err as Error & { status?: number; guidance?: string; correlationId?: string }
    error.value = e.message
    status.value = e.status ?? 0
    guidance.value = e.guidance
    correlationId.value = e.correlationId
  } finally {
    loading.value = false
  }
}

onMounted(load)
onUnmounted(() => {
  if (objectUrl.value) URL.revokeObjectURL(objectUrl.value)
})

/** html gets the sandboxed iframe; everything else renders via its
 *  natural type (img, video, text, download). An SVG is an image here: in
 *  an <img> it runs nothing */
const isImage = computed(() => !isHtml.value && mime.value.startsWith('image/'))
const isVideo = computed(() => !isHtml.value && mime.value.startsWith('video/'))
</script>

<template>
  <div class="bare-att">
    <p
      v-if="loading"
      class="state"
      aria-busy="true"
    >
      Loading attachment…
    </p>
    <p
      v-else-if="error && status === 404"
      class="state bad"
      role="alert"
    >
      {{ error }}
    </p>
    <TorErrorState
      v-else-if="error"
      class="state"
      :message="error"
      :guidance="guidance"
      :correlation-id="correlationId"
      @retry="load"
    />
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
      <div
        v-else-if="text !== null"
        class="text"
      >
        <a
          :href="objectUrl"
          :download="hash"
          class="dl"
        >Download attachment</a>
        <pre
          class="text-body tor-mono"
          data-testid="bare-text"
          tabindex="0"
        >{{ text }}</pre>
      </div>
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
  color: var(--color-intent-danger-text);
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
.text {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  width: 100%;
  min-width: 0;
}
.text .dl {
  margin: 0;
}
.text-body {
  align-self: stretch;
  margin: 0;
  padding: 0 var(--tor-space-4) var(--tor-space-4);
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
</style>
