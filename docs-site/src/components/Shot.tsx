/**
 * Shot — the screenshot-pair figure (openspec add-doc-screenshots),
 * clickable since improve-docs-landing task 1: the pair renders inside
 * a trigger button that opens the full-size capture in a lightbox
 * (src/components/Lightbox.tsx — Esc/outside-click close, focus
 * handling, reduced motion, touch-safe).
 *
 * Replaces the old Zensical `<figure markdown>` + `--8<--` fragment
 * pattern: the pages declare the shot by its stable name, and the pair
 * (light + dark) renders from the capture registry written by
 * scripts/docs-screenshots.mjs --ensure (src/generated/shots.json):
 * real captures where the gitignored PNGs exist on the machine, the
 * committed placeholder pair elsewhere — so a fresh clone builds green
 * with placeholders, exactly like the old fragment fallback.
 *
 * The images ride the docs theme via CSS (.shot__img--light/--dark),
 * the #only-light/#only-dark equivalent.
 */
import React, { useRef, useState } from 'react'
import useBaseUrl from '@docusaurus/useBaseUrl'
import Lightbox from '@site/src/components/Lightbox'
import shots from '@site/src/generated/shots.json'

type CaptureState = 'real' | 'placeholder'

function srcFor(
  base: string,
  name: string,
  theme: 'light' | 'dark',
  state: CaptureState,
): string {
  return state === 'real'
    ? `${base}screenshots/${name}-${theme}.png`
    : `${base}img/shot-placeholder-${theme}.svg`
}

export default function Shot({
  name,
  alt,
  children,
  loading = 'lazy',
  fetchPriority,
  className,
  bare = false,
}: {
  /** the stable capture name (docs/assets/screenshots/<name>-{light,dark}.png of old) */
  name: string
  /** the alt text — the shot table's alt */
  alt: string
  /** the figcaption content (page-specific, as before) */
  children?: React.ReactNode
  /** the images' loading mode; the LCP capture on the landing passes eager */
  loading?: 'lazy' | 'eager'
  /** the images' fetchPriority (landing hero: high) */
  fetchPriority?: 'high' | 'low' | 'auto'
  /** an extra class on the figure (the landing's layout hooks) */
  className?: string
  /** no figcaption, no margin, no size cap — the caller owns the layout (the landing) */
  bare?: boolean
}): React.JSX.Element {
  const base = useBaseUrl('/')
  const state: CaptureState = (shots as Record<string, CaptureState>)[name] === 'real' ? 'real' : 'placeholder'
  const [open, setOpen] = useState(false)
  const triggerRef = useRef<HTMLButtonElement>(null)
  const light = srcFor(base, name, 'light', state)
  const dark = srcFor(base, name, 'dark', state)
  const classes = ['shot', bare ? 'shot--bare' : '', className ?? ''].filter(Boolean).join(' ')
  return (
    <figure className={classes}>
      <button
        type="button"
        className="shot__trigger"
        aria-haspopup="dialog"
        ref={triggerRef}
        onClick={() => setOpen(true)}
      >
        <img
          className="shot__img shot__img--light"
          src={light}
          alt={alt}
          loading={loading}
          fetchPriority={fetchPriority}
        />
        <img
          className="shot__img shot__img--dark"
          src={dark}
          alt={alt}
          loading={loading}
          fetchPriority={fetchPriority}
        />
      </button>
      {children && !bare ? <figcaption>{children}</figcaption> : null}
      {open ? (
        <Lightbox alt={alt} lightSrc={light} darkSrc={dark} onClose={() => setOpen(false)} returnFocusRef={triggerRef} />
      ) : null}
    </figure>
  )
}
