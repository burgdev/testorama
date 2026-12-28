/**
 * THE REPORT'S AND THE TEST CASE'S LATE PARTS (openspec
 * improve-web-performance, ruling R6): the chart engine, the Markdown
 * renderer, the Defects tab's views, the metric history and the run
 * overview. Each is asked for when something on the page draws it. A static
 * import of any of them puts it back on the route (the journey gate's
 * budgets red on it).
 */
import { latePart } from '@/lib/latePart'
import HeldChart from './HeldChart.vue'
import HeldDetail from './HeldDetail.vue'
import HeldPane from './HeldPane.vue'
import HeldRows from './HeldRows.vue'
import HeldText from './HeldText.vue'

export const LateAttachmentChart = latePart(() => import('./AttachmentChart.vue'), {
  held: HeldChart,
  failed: 'The chart viewer did not load',
})

export const LateMetricChart = latePart(() => import('./MetricChart.vue'), {
  held: HeldChart,
  failed: 'The chart viewer did not load',
})

export const LateMarkdownText = latePart(() => import('./MarkdownText.vue'), {
  held: HeldText,
  failed: 'The Markdown viewer did not load',
})

export const LateRegistryLane = latePart(() => import('@/components/defects/RegistryLane.vue'), {
  held: HeldRows,
  failed: 'The defects list did not load',
  pane: true,
})

export const LateDefectView = latePart(() => import('@/components/defects/DefectView.vue'), {
  held: HeldRows,
  failed: 'The defect view did not load',
  pane: true,
})

/** the heavy (echarts) chunk, out of the report's main bundle: doubly so
 *  below the wide tier, where it mounts only when the Overview sheet opens
 *  (§2.7's payload law) */
export const LateRunOverview = latePart(() => import('@/components/report/RunOverviewView.vue'), {
  held: HeldDetail,
  failed: 'The run overview did not load',
  pane: true,
})

export const LateMetricHistoryPanel = latePart(() => import('@/components/MetricHistoryPanel.vue'), {
  held: HeldPane,
  failed: 'The metric history did not load',
  pane: true,
})
