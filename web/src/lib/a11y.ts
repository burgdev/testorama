/**
 * Third-party ARIA patches (ux-overhaul P1-7): decorative widgets we
 * cannot reach through props, hidden from assistive tech.
 *
 * naive-ui's select suffix renders a `div[role="img"][aria-label=
 * "loading"]` — ALWAYS, not only while loading (Suffix.mjs wraps the
 * spinner in the Loading component unconditionally). Every NSelect in
 * the app therefore announces "loading, image" to screen readers. The
 * suffix is not slot-addressable, so the only seam is the DOM: a
 * childList observer flips aria-hidden on every .n-base-loading node
 * as it appears (existing ones first). Attribute-filtered, no
 * attribute writes after the first hit — the observer stays inert
 * unless new selects mount.
 */

const LOADING_SELECTOR = '.n-base-loading'

function hideLoadingFromAT(root: ParentNode): void {
  for (const el of root.querySelectorAll<HTMLElement>(LOADING_SELECTOR)) {
    if (!el.hasAttribute('aria-hidden')) el.setAttribute('aria-hidden', 'true')
  }
}

export function patchThirdPartyAria(): void {
  if (typeof document === 'undefined' || !document.body) return
  hideLoadingFromAT(document.body)
  const observer = new MutationObserver((mutations) => {
    for (const m of mutations) {
      for (const node of m.addedNodes) {
        if (!(node instanceof HTMLElement)) continue
        if (node.matches(LOADING_SELECTOR)) {
          node.setAttribute('aria-hidden', 'true')
        } else {
          hideLoadingFromAT(node)
        }
      }
    }
  })
  observer.observe(document.body, { childList: true, subtree: true })
}
