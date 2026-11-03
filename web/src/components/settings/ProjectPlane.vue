<script setup lang="ts">
/**
 * ProjectPlane: the Project tab (M1). A project context (NSelect — the
 * tab is project-scoped, the page is not) and the project's property
 * surfaces: the label-kind registry, filter groups, requirements
 * extraction, report + metrics defaults, the defaults KV with per-key
 * provenance, and the plane's export/import.
 *
 * ?project= rides the route (the shell passes changes back); an import
 * application refetches every section (they share the export document).
 */
import { ref, watch } from 'vue'
import { NSelect } from 'naive-ui'
import LabelKindRegistry from './LabelKindRegistry.vue'
import FilterGroupsEditor from './FilterGroupsEditor.vue'
import RequirementsConfigForm from './RequirementsConfigForm.vue'
import ReportDefaultsForm from './ReportDefaultsForm.vue'
import MetricsSettingsForm from './MetricsSettingsForm.vue'
import ProjectDefaults from './ProjectDefaults.vue'
import ExportImportCard from './ExportImportCard.vue'

const props = defineProps<{
  /** the current project ("" until projects load) */
  project: string
  projects: string[]
}>()

const emit = defineEmits<{ project: [id: string] }>()

const selected = ref(props.project)
watch(
  () => props.project,
  (v) => {
    if (v) selected.value = v
  },
)

const options = ref<{ label: string; value: string }[]>([])
watch(
  () => props.projects,
  (list) => {
    options.value = list.map((id) => ({ label: id, value: id }))
  },
  { immediate: true },
)

/** one import applied → every section refetches (the doc spans them all) */
const reloadKey = ref(0)
function onImported() {
  reloadKey.value++
}

function onProject(id: string | null) {
  if (!id || id === selected.value) return
  selected.value = id
  emit('project', id)
}
</script>

<template>
  <div class="plane">
    <div class="projectrow">
      <label
        id="proj-lbl"
        class="proj-label"
        for="proj-sel"
      >Project</label>
      <NSelect
        id="proj-sel"
        :value="selected"
        :options="options"
        :disabled="!options.length"
        placeholder="No projects yet"
        data-testid="settings-project-select"
        style="width: 240px"
        @update:value="onProject"
      />
    </div>

    <template v-if="selected">
      <LabelKindRegistry
        :key="`lk-${selected}-${reloadKey}`"
        :project="selected"
      />
      <FilterGroupsEditor
        :key="`fg-${selected}-${reloadKey}`"
        :project="selected"
      />
      <RequirementsConfigForm
        :key="`rq-${selected}-${reloadKey}`"
        :project="selected"
      />
      <ReportDefaultsForm
        :key="`rp-${selected}-${reloadKey}`"
        :project="selected"
      />
      <MetricsSettingsForm
        :key="`mx-${selected}-${reloadKey}`"
        :project="selected"
      />
      <ProjectDefaults
        :key="`pd-${selected}-${reloadKey}`"
        :project="selected"
      />
      <ExportImportCard
        :key="`ei-${selected}`"
        :export-path="`/api/v1/projects/${encodeURIComponent(selected)}/settings/export`"
        :import-path="`/api/v1/projects/${encodeURIComponent(selected)}/settings/import`"
        :file-base="selected"
        plane-label="Project"
        @imported="onImported"
      />
    </template>
    <p
      v-else
      class="noproject"
    >
      No projects yet — ingest a first testrun to create one.
    </p>
  </div>
</template>

<style scoped>
.plane {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
}
.projectrow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
}
.proj-label {
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.noproject {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  padding: var(--tor-space-6) 0;
}
</style>
