/**
 * Vitest setup (web): jsdom gaps that real components hit.
 *
 * matchMedia: @allurereport/web-components' Charts config calls it at
 * MODULE LOAD time (media queries for responsive charts) — jsdom does
 * not implement it, so importing the package in tests explodes before
 * any test runs. The stub answers "no preference" for everything,
 * which keeps chart sizing code on its fallback paths.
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
