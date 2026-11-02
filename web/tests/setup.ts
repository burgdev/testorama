/**
 * Vitest setup (web): jsdom gaps that real components hit.
 *
 * matchMedia: @allurereport/web-components' Charts config calls it at
 * MODULE LOAD time (media queries for responsive charts) — jsdom does
 * not implement it, so importing the package in tests explodes before
 * any test runs. The stub answers "no preference" for everything,
 * which keeps chart sizing code on its fallback paths.
 *
 * ResizeObserver: echarts' VChart (MetricPlot) observes its container at
 * MOUNT time (autoresize) — jsdom lacks it. A no-op observer keeps the
 * mount path alive; sizing assertions never run against jsdom anyway.
 */
if (typeof window !== 'undefined' && typeof window.matchMedia !== 'function') {
  window.matchMedia = ((query: string) => ({
    matches: false,
    media: query,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
    addEventListener: () => {},
    removeEventListener: () => {},
    dispatchEvent: () => false,
  })) as unknown as typeof window.matchMedia
}

if (typeof window !== 'undefined' && typeof window.ResizeObserver !== 'function') {
  class RO {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
  window.ResizeObserver = RO as unknown as typeof window.ResizeObserver
}
