<script setup lang="ts">
/** a Markdown document through the package's preview. The renderer is the
 *  heavy part, so this component is loaded late (openspec
 *  improve-web-performance, R6). The package draws the document in a frame
 *  that stands 150px tall until it has measured itself, so the held shape
 *  stays in the flow until then: the rows under it move once, not twice */
import { onMounted, ref } from 'vue'
import { MarkdownPreview } from '@allurereport/web-components'
import { PreactIsland } from '@/lib/preactIsland'
import HeldText from './HeldText.vue'

defineProps<{ text: string }>()

const root = ref<HTMLElement | null>(null)
const sized = ref(false)

/** the frame has loaded: the package sets its height on its next render */
function onFrameLoad() {
  requestAnimationFrame(() => requestAnimationFrame(() => (sized.value = true)))
}

// a text that sanitizes to nothing draws no frame: nothing to wait for
onMounted(() => {
  if (!root.value?.querySelector('iframe')) sized.value = true
})
</script>

<template>
  <!-- a frame's load does not bubble: heard on the way down -->
  <div
    ref="root"
    class="md-text"
    :class="{ sizing: !sized }"
    @load.capture="onFrameLoad"
  >
    <HeldText
      v-if="!sized"
      :text="text"
    />
    <PreactIsland
      class="md-text-doc"
      :comp="MarkdownPreview"
      :island-props="{ attachment: { text } }"
    />
  </div>
</template>

<style scoped>
.md-text {
  position: relative;
  min-width: 0;
}
/* laid out at its width (it measures itself), seen and roomed only once sized */
.md-text.sizing > .md-text-doc {
  position: absolute;
  top: 0;
  right: 0;
  left: 0;
  visibility: hidden;
}
</style>
