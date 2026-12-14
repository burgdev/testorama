/**
 * LINK_ICONS (add-defect-typed-links, the registry law): the curated
 * palette link types may name for their icon — ~30 concepts, every
 * entry a TorIcon REGISTRY key (static imports only, no new
 * dependency: the owner asked for "a good fitting icon lib" and the
 * ruling was the curated TorIcon palette). link_templates.icon is
 * served by the SAME list. Stored icon names NOT in the palette fall
 * back to `link` at render (TorIcon's missing-glyph path); the
 * registry never validates names server-side so a renamed/removed
 * glyph degrades, never breaks.
 *
 * Order is the pickers' display order (link-family concepts first).
 * Lived in lib/ (not the TorIcon SFC): named exports from a .vue file
 * do not typecheck through the *.vue shim — and the pickers read the
 * list without importing a component.
 */
export const LINK_ICONS: readonly string[] = [
  'link', 'bug', 'clipboard-check', 'external', 'git-branch', 'git-pr',
  'github', 'gitlab', 'file-text', 'code', 'book-open', 'list-checks',
  'message-square', 'tag', 'hash', 'paperclip', 'target', 'compass',
  'flask', 'beaker', 'package', 'rocket', 'sitemap', 'wrench',
  'video', 'camera', 'ruler', 'gauge', 'zap', 'database',
]
