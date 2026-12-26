/**
 * usePageTitle (openspec add-page-titles R3): the ONE writer of
 * document.title, called once, in App.vue, which renders both the shell
 * and the bare branch. The title follows the route and the names as they
 * load; the grammar and the table are lib/pageTitle's.
 */
import { computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import { pageTitle, type TitleNames } from '@/lib/pageTitle'
import { resolveSpaceScope } from '@/lib/spaceNav'
import { useDashboardsStore } from '@/stores/dashboards'
import { usePageNamesStore } from '@/stores/pageNames'
import { useProjectsStore } from '@/stores/projects'
import { useRunContextStore } from '@/stores/runContext'

export function usePageTitle(): void {
  const route = useRoute()
  const pageNames = usePageNamesStore()
  const runContext = useRunContextStore()
  const projects = useProjectsStore()
  const dashboards = useDashboardsStore()

  const names: TitleNames = {
    named: (id) => pageNames.byId[id],
    run: (id) => runContext.byId[id],
    project: (id) => projects.items.find((p) => p.id === id)?.name,
    space: (segment) => {
      const scope = resolveSpaceScope(segment, projects.items)
      return projects.items.find((p) => p.spaceId === scope)?.spaceName
    },
    board: (project, id) => {
      const d = dashboards.board(project, id)
      return d?.doc?.name ?? d?.name
    },
    widget: (project, id, wid) => dashboards.board(project, id)?.doc?.widgets.find((w) => w.id === wid)?.title,
  }

  const title = computed(() => pageTitle(route, names))
  // post: a view that mounts with the navigation has written its name
  watch(
    title,
    (t) => {
      document.title = t
    },
    { immediate: true, flush: 'post' },
  )
}
