<script setup lang="ts">
/**
 * ExportImportCard: the per-plane export/import row (M1). One card, three
 * instances (project / user / global planes — the API ships one schema-
 * versioned doc per plane, so export/import lives per tab, not global).
 *
 * Import is a two-step, never-implicit flow:
 *   1. POST {doc, apply:false} → ImportPreviewDialog renders the diff
 *   2. the explicit Apply button POSTs {doc, apply:true}
 * Every import failure (bad shape, wrong plane, wrong schema_version)
 * surfaces the server's message — the API refuses unknown shapes and we
 * refuse to guess.
 *
 * THE FILE INPUT IS NAMED AND LEAVES THE TAB ORDER
 * (fix-a11y-floors-and-popovers, A11Y-1 / P12): "Import <plane> settings
 * file", `tabindex="-1"`. The visible "Import…" button stays the one
 * keyboard and pointer path to the picker (a keyboard user meets one
 * stop, not two); an unlabelled `input[type=file]` was axe's `label`,
 * critical, on every Settings General cell of the review.
 */
import { ref } from 'vue'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import TorIcon from '@/components/ui/TorIcon.vue'
import ImportPreviewDialog from './ImportPreviewDialog.vue'
import type { ImportDiff, SettingsExportDoc } from '@/api/types'

const props = defineProps<{
  /** GET path returning {"data": doc} */
  exportPath: string
  /** POST path taking {doc, apply} and returning {"data": ImportDiff} */
  importPath: string
  /** download filename base (…-settings.json) */
  fileBase: string
  /** what the UI calls this plane ("Project", "My preferences", "Global") */
  planeLabel: string
}>()

const emit = defineEmits<{ imported: [] }>()

const toast = useToastStore()
const fileInput = ref<HTMLInputElement | null>(null)
const exporting = ref(false)
const previewing = ref(false)
const applying = ref(false)
const pendingDoc = ref<SettingsExportDoc | null>(null)
const diff = ref<ImportDiff | null>(null)

/** parse errors from a picked file — honest, before any POST */
const fileError = ref('')

async function doExport() {
  exporting.value = true
  try {
    const env = await api<{ data: SettingsExportDoc }>(props.exportPath)
    // pretty-print with schema_version first (diff-friendly, reviewable)
    const doc = env.data ?? {}
    const ordered: Record<string, unknown> = {}
    if (doc.schema_version !== undefined) ordered.schema_version = doc.schema_version
    if (doc.plane !== undefined) ordered.plane = doc.plane
    if (doc.project !== undefined) ordered.project = doc.project
    for (const [k, v] of Object.entries(doc)) {
      if (k !== 'schema_version' && k !== 'plane' && k !== 'project') ordered[k] = v
    }
    const blob = new Blob([JSON.stringify(ordered, null, 2) + '\n'], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${props.fileBase}-settings.json`
    document.body.appendChild(a)
    a.click()
    a.remove()
    URL.revokeObjectURL(url)
    toast.success(`${props.planeLabel} settings exported`)
  } catch (err) {
    toast.error(failText('Export failed', err))
  } finally {
    exporting.value = false
  }
}

function pick() {
  fileError.value = ''
  fileInput.value?.click()
}

/** FileReader, not Blob.text(): the one file-read API every target here
 *  implements (browsers and jsdom alike). */
function readFileText(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result))
    reader.onerror = () => reject(reader.error ?? new Error('could not read the file'))
    reader.readAsText(file)
  })
}

async function onFile(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = '' // allow re-picking the same file
  if (!file) return
  try {
    pendingDoc.value = JSON.parse(await readFileText(file)) as SettingsExportDoc
  } catch (err) {
    fileError.value = `Not valid JSON: ${(err as Error).message}`
    return
  }
  await preview()
}

async function preview() {
  if (!pendingDoc.value) return
  try {
    const res = await api<{ data: ImportDiff }>(props.importPath, {
      method: 'POST',
      body: { doc: pendingDoc.value, apply: false },
    })
    diff.value = res.data
    previewing.value = true
  } catch (err) {
    toast.error(failText('Import refused', err))
  }
}

async function apply() {
  if (!pendingDoc.value) return
  applying.value = true
  try {
    await api(props.importPath, { method: 'POST', body: { doc: pendingDoc.value, apply: true } })
    previewing.value = false
    toast.success(`${props.planeLabel} settings imported`)
    emit('imported')
  } catch (err) {
    toast.error(failText('Apply failed', err))
  } finally {
    applying.value = false
  }
}

function cancel() {
  previewing.value = false
  diff.value = null
  pendingDoc.value = null
}
</script>

<template>
  <div class="expimp">
    <div class="row">
      <div class="what">
        <h3>Export / import</h3>
        <p class="hint">
          Download this plane as one schema-versioned document, or import one back.
          The preview shows exactly what would change before anything is written.
        </p>
      </div>
      <div class="acts">
        <button
          class="ghost tor-hit"
          type="button"
          :disabled="exporting"
          data-testid="settings-export"
          @click="doExport"
        >
          <TorIcon
            name="download"
            :size="14"
          />
          {{ exporting ? 'Exporting…' : 'Export' }}
        </button>
        <button
          class="ghost tor-hit"
          type="button"
          data-testid="settings-import"
          @click="pick"
        >
          <TorIcon
            name="save"
            :size="14"
          />
          Import…
        </button>
        <input
          ref="fileInput"
          class="tor-sr"
          type="file"
          :aria-label="`Import ${planeLabel} settings file`"
          tabindex="-1"
          accept="application/json,.json"
          @change="onFile"
        >
      </div>
    </div>
    <p
      v-if="fileError"
      class="file-error"
      role="alert"
    >
      {{ fileError }}
    </p>
    <ImportPreviewDialog
      :show="previewing"
      :diff="diff"
      :applying="applying"
      @apply="apply"
      @cancel="cancel"
    />
  </div>
</template>

<style scoped>
.expimp {
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-4) var(--tor-space-5);
}
.row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-4);
  flex-wrap: wrap;
}
.what {
  flex: 1;
  /* 260px, or the whole of a narrower card: at 320 the topic is 264px wide
   * and 260 stood 17px past it (openspec fix-touch-floors-settings) */
  min-width: min(260px, 100%);
}
h3 {
  margin: 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
}
.hint {
  margin: 4px 0 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  max-width: 62ch;
}
.acts {
  display: flex;
  gap: var(--tor-space-2);
}
.ghost {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: 30px;
  padding: 0 12px;
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.ghost:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.ghost:disabled {
  opacity: 0.6;
  cursor: default;
}
.file-error {
  margin: var(--tor-space-2) 0 0;
  font-size: var(--tor-text-sm);
  color: var(--color-intent-danger-text);
}
</style>
