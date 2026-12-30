<script setup lang="ts">
/**
 * DashboardNewPopover (add-dashboard-refactoring §2.5, slice B): the
 * shared New-dashboard trigger + inline popover (never a modal) with
 * name / start-from / visible-to. Slice A shipped it inside the
 * dashboards list view; slice B extracts it so the tabs More menu
 * footer offers the same create flow. On create: the chosen scope POSTs
 * through the dashboards store (which auto-pins the board to the
 * caller's tabs) and navigation lands on board-edit.
 *
 * THE TRIGGER IS A tor-btn (the button law, base.css; the opus UI review
 * of record, item 5): `variant="primary"` (the default) is the accent
 * verb, the List header's one primary (DashboardsManage's); `variant=
 * "default"` is the plain verb (the law's ghost anatomy) where the door
 * is not the page's primary path: the landing's "or" line under the
 * template picker and the compact More sheet's footer. The typed "+" is
 * the TorIcon `plus`.
 *
 * THE ENGINE IS TorPopover (law L38, fix-a11y-floors-and-popovers), in
 * `manual` mode: the trigger's own `@click="open"` resets the form and
 * opens (a v-model open, so the pin moves focus into the panel); Escape,
 * Tab in and out, and focus leaving are the primitive's contract. The
 * nested start-from `NSelect` renders its menu INSIDE the popover's
 * body (Naive's `useAdjustedTo` injects the popover body as the
 * teleport target), so a pick there is neither an outside pointerdown
 * nor a focus leave: the form stays open (design 2's nested portals).
 * The panel's surface is `.tor-pop`'s; the mobile panel law (audit S-C4,
 * 92vw at the ≤640 tier) rides the form's own width, the panel's padding
 * and border counted in.
 */
import { computed, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { NRadioGroup, NRadioButton, NSelect } from 'naive-ui'
import { useDashboardsStore } from '@/stores/dashboards'
import { useToastStore } from '@/stores/toast'
import { useSpaceNav } from '@/lib/spaceNav'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import type { Dashboard, DashboardTemplate } from '@/api/types'

const props = withDefaults(defineProps<{
  project: string
  /** primary: the accent verb (the header's one primary); default: the plain verb */
  variant?: 'primary' | 'default'
}>(), { variant: 'primary' })
const emit = defineEmits<{ created: [d: Dashboard] }>()
const router = useRouter()
const { projectParams } = useSpaceNav()
const store = useDashboardsStore()
const toast = useToastStore()

const show = ref(false)
const creating = ref(false)
const newForm = reactive({ name: '', start: 'blank', scope: 'personal' as 'project' | 'personal' })

const projectBoards = computed(() => (store.projects[props.project]?.list ?? []).filter((d) => d.scope === 'project'))
const templates = computed<DashboardTemplate[]>(() => store.projects[props.project]?.templates ?? [])
const canMaintain = computed(() => store.canMaintain(props.project))

/** start-from: Blank · copy of the default board · each template */
const startOptions = computed(() => {
  const opts: { label: string; value: string }[] = [{ label: 'Blank dashboard', value: 'blank' }]
  const def = store.board(props.project, store.defaultId(props.project) ?? '')
  if (def) opts.push({ label: `Copy of ${def.doc?.name ?? def.name}`, value: `copy:${def.id}` })
  for (const t of templates.value) opts.push({ label: `Template: ${t.name}`, value: `tpl:${t.key}` })
  return opts
})

function open() {
  newForm.name = ''
  newForm.start = 'blank'
  // §2.5: the default choice is project for a maintainer on a project
  // with no project boards yet; otherwise personal
  newForm.scope = canMaintain.value && projectBoards.value.length === 0 ? 'project' : 'personal'
  show.value = true
}

async function create() {
  const name = newForm.name.trim()
  if (!name || creating.value) return
  creating.value = true
  try {
    let doc: Dashboard['doc'] | undefined
    if (newForm.start === 'blank') {
      doc = { version: 1, name, widgets: [] }
    } else if (newForm.start.startsWith('copy:')) {
      const src = store.board(props.project, newForm.start.slice(5))
      doc = src?.doc ? JSON.parse(JSON.stringify(src.doc)) : undefined
      if (doc) doc.name = name
    } else if (newForm.start.startsWith('tpl:')) {
      const t = templates.value.find((x) => x.key === newForm.start.slice(4))
      if (t) doc = t.doc
    }
    const d = await store.create(props.project, { name, scope: newForm.scope, doc })
    if (d) {
      toast.success(newForm.scope === 'project' ? `"${name}" is shared with the project` : `"${name}" created (yours)`)
      show.value = false
      emit('created', d)
      router.push({ name: 'board-edit', params: { ...projectParams(props.project), dashboardId: d.id } })
    }
  } catch (err) {
    toast.error(`Not created: ${(err as Error).message}`)
  } finally {
    creating.value = false
  }
}

defineExpose({ open, create, newForm, canMaintain, show })
</script>

<template>
  <TorPopover
    v-model:open="show"
    trigger="manual"
    kind="dialog"
    label="New dashboard"
    placement="bottom-end"
  >
    <template #trigger="{ props: tp }">
      <button
        v-bind="tp"
        :class="['tor-btn', props.variant === 'primary' ? 'primary' : 'ghost']"
        type="button"
        data-testid="new-dashboard"
        @click="open"
      >
        <TorIcon
          name="plus"
          :size="14"
        />
        New dashboard
      </button>
    </template>
    <!-- the §2.5 popover: an inline panel, never a modal -->
    <form
      class="new-pop"
      data-testid="new-dashboard-popover"
      @submit.prevent="create"
    >
      <h2 class="new-h">
        New dashboard
      </h2>
      <label class="nf">
        <span>Name</span>
        <input
          v-model="newForm.name"
          type="text"
          maxlength="80"
          placeholder="Nightly health"
          data-testid="new-dashboard-name"
          required
        >
      </label>
      <label class="nf">
        <span>Start from</span>
        <NSelect
          v-model:value="newForm.start"
          :options="startOptions"
          :consistent-menu-width="false"
          :menu-props="{ class: 'tor-ndstart-menu' }"
          size="small"
          data-testid="new-dashboard-start"
        />
      </label>
      <div class="nf">
        <span>Visible to</span>
        <NRadioGroup
          v-model:value="newForm.scope"
          name="new-dashboard-scope"
          data-testid="new-dashboard-scope"
        >
          <NRadioButton
            class="tor-hit"
            value="personal"
          >
            Only me
          </NRadioButton>
          <NRadioButton
            class="tor-hit"
            value="project"
            :disabled="!canMaintain"
          >
            Everyone in {{ props.project }}
          </NRadioButton>
        </NRadioGroup>
      </div>
      <p
        v-if="!canMaintain"
        class="nf-hint"
      >
        Project dashboards are curated by maintainers. Create it as yours,
        then ask a maintainer to publish it.
      </p>
      <div class="nf-actions">
        <button
          class="ghost tor-hit"
          type="button"
          @click="show = false"
        >
          Cancel
        </button>
        <button
          class="primary tor-hit"
          type="submit"
          :disabled="!newForm.name.trim() || creating"
          data-testid="new-dashboard-create"
        >
          {{ creating ? 'creating…' : 'Create' }}
        </button>
      </div>
    </form>
  </TorPopover>
</template>

<style scoped>
/* TorPopover owns the surface (the .tor-pop padding, border and
 * shadow): the form is the CONTENT and carries no padding of its own
 * (the slice A panel's 12px was the raw Naive popover's inner box) */
.new-pop {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  /* audit S-C4 (fix-audit-cluster-1): the mobile panel law — this FORM
   * popover measured 84vw on a 390 viewport (300px content + the raw
   * popover's 14px padding). The desktop tier keeps the 300px density.
   * The panel's box is .tor-pop's: its 12px padding either side and its
   * 1px border either side are counted in, so the PANEL is the 92vw at
   * the ≤640 tier. THE TIER IS ITS OWN RULE (fix-journey-preexisting-reds,
   * D-A): a min() of the two widths is the desktop width wherever 92vw
   * minus the card's chrome exceeds 300px — on every phone wider than
   * 354px — so the tier's width is written under the tier's media. */
  width: 300px;
}
@media (max-width: 640px) {
  .new-pop {
    width: calc(92vw - 2 * var(--tor-space-3) - 2px);
  }
}
</style>

<style>
/* the start-from select's menu (S-C4, same ruling): content-sized —
 * the 240px floor + the 90vw ceiling on max-width (a width property
 * loses to the menu's intrinsic sizing); a ≥90vw menu inside the
 * 92vw form popover would clip. UNSCOPED: the menu renders in the
 * popover's body (Naive's own teleport target inside TorPopover),
 * outside this form's subtree */
.tor-ndstart-menu {
  min-width: 240px;
  max-width: 90vw;
}
.tor-ndstart-menu .n-base-select-option {
  min-height: 44px;
}
.new-pop .new-h {
  margin: 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
  color: var(--color-text-primary);
}
.new-pop .nf {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.new-pop .nf > span {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.new-pop .nf input {
  height: 30px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.new-pop .nf-hint {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  line-height: var(--tor-lh-body);
}
.new-pop .nf-actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--tor-space-2);
}
.new-pop .primary,
.new-pop .ghost {
  height: 30px;
  padding: 0 14px;
  border-radius: var(--tor-radius-control);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.new-pop .primary {
  border: 1px solid var(--color-intent-primary-bg);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font-weight: 500;
}
.new-pop .primary:hover:not(:disabled) {
  background: var(--color-intent-primary-bg-hover);
}
.new-pop .primary:disabled {
  opacity: 0.6;
  cursor: default;
}
.new-pop .ghost {
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
}
.new-pop .ghost:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* under a finger (openspec fix-touch-floors-rest): the two verbs' bands
 * (tor-hit) have their room round the line, and the panel opens clear of
 * its own trigger's band */
@media (pointer: coarse) {
  .new-pop .nf-actions {
    padding-block: 7px;
  }
  /* 8px, not 2: it replaces the engine's own 6px margin (Naive's --n-space) */
  .tor-pop:has(> .new-pop) {
    margin-block: var(--tor-space-2);
  }
}
</style>
