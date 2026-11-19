/**
 * Shot — the screenshot-pair figure (openspec add-doc-screenshots).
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
import React from 'react'
import useBaseUrl from '@docusaurus/useBaseUrl'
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
}: {
  /** the stable capture name (docs/assets/screenshots/<name>-{light,dark}.png of old) */
  name: string
  /** the alt text — the shot table's alt */
  alt: string
  /** the figcaption content (page-specific, as before) */
  children?: React.ReactNode
}): React.JSX.Element {
  const base = useBaseUrl('/')
  const state: CaptureState = (shots as Record<string, CaptureState>)[name] === 'real' ? 'real' : 'placeholder'
  return (
    <figure className="shot">
      <img className="shot__img shot__img--light" src={srcFor(base, name, 'light', state)} alt={alt} loading="lazy" />
      <img className="shot__img shot__img--dark" src={srcFor(base, name, 'dark', state)} alt={alt} loading="lazy" />
      {children ? <figcaption>{children}</figcaption> : null}
    </figure>
  )
}
