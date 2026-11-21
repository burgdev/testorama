<script setup lang="ts">
/**
 * TorMarkdown (openspec fix-case-view, the markdown foundation): the
 * renderer component every Testorama-authored markdown surface mounts
 * (comments now, defect notes after). Report-surface result
 * descriptions stay on the Allure MarkdownPreview island (rule 8).
 *
 * RESPONSIBILITIES over the renderer's safe-by-construction HTML:
 * - ULID-autolink chips resolve through the BATCH resolver (one call
 *   per page of tokens, cached): unique → router link with the FULL id
 *   in the title; ambiguous → the ambiguous chip; unresolved → a plain
 *   chip (never a fabricated destination).
 * - attachment: images resolve from the blob plane via apiBlob (Bearer
 *   travels), one object URL per hash, revoked on change/unmount; a
 *   missing blob degrades to the honest chip; the EDITOR's preview
 *   resolves from the not-yet-uploaded local files instead.
 * - internal routing: entity-route links (the URL shortener's badges
 *   and explicit md links onto our routes) navigate the SPA router —
 *   the origin is dropped, the path is the entity; everything else is
 *   an ordinary external link.
 */
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter, type RouteLocationRaw } from 'vue-router'
import { apiBlob } from '@/api/client'
import type { CommentAttachment } from '@/api/types'
import { ATTACHMENT_IMAGE_MIMES } from '@/lib/attachmentTypes'
import { renderMarkdown } from '@/lib/markdown/renderer'
import { resolveRefs } from '@/lib/markdown/resolve'
import './torMarkdown.css'

const props = withDefaults(
  defineProps<{
    /** the raw markdown body (the server stores raw; rendering is ours) */
    body: string
    project: string
    /** the comment context for attachment byte fetches; omit for
     *  bodies that cannot carry attachment: images */
    caseId?: string
    commentId?: string
    attachments?: CommentAttachment[]
    /** the editor preview's not-yet-uploaded files by name */
    localFiles?: Map<string, File>
  }>(),
  { attachments: () => [], localFiles: undefined, caseId: undefined, commentId: undefined },
)

const route = useRoute()
const router = useRouter()
const el = ref<HTMLElement | null>(null)

const render = ref(renderMarkdown(props.body ?? ''))

watch(
  () => props.body,
  (b) => {
    render.value = renderMarkdown(b ?? '')
  },
)

// ── refs: batch-resolve, then patch the anchors ─────────────────────────
let refSeq = 0

watch(
  () => [render.value.html, props.project],
  async () => {
    if (!render.value.refs.length) return
    const my = ++refSeq
    const res = await resolveRefs(props.project, render.value.refs)
    if (my !== refSeq) return
    await nextTick()
    const root = el.value
    if (!root) return
    for (const a of root.querySelectorAll<HTMLAnchorElement>('a[data-ref]')) {
      const token = a.dataset.ref ?? ''
      const hit = res[token]
      if (hit && hit.id && hit.count === 1) {
        a.dataset.state = 'resolved'
        a.title = hit.id // the ULID law: the full id rides the title
        a.dataset.paramsId = hit.id
        // a real href for middle-click/copy-link (the click delegation
        // still routes through the SPA router)
        const target = internalTarget(a)
        if (target) a.setAttribute('href', router.resolve(target).href)
      } else if (hit && hit.count > 1) {
        a.dataset.state = 'ambiguous'
        a.removeAttribute('href')
        a.title = `${token} matches ${hit.count} entities: use the full id`
      } else {
        a.dataset.state = 'unresolved'
        a.removeAttribute('href')
      }
    }
  },
  { immediate: true },
)

// the internal badges' hrefs bind on EVERY render (a URL-shortener
// badge carries no resolver token — its target is fully known from
// the link itself). Its OWN sequence counter: sharing refSeq let this
// watcher's tick cancel the resolver patch mid-flight (the review
// round's racing-watchers fix).
let hrefSeq = 0
watch(
  () => render.value.html,
  async () => {
    if (!render.value.html) return
    const my = ++hrefSeq
    await nextTick()
    if (my !== hrefSeq) return
    bindInternalHrefs()
  },
  { immediate: true },
)

// ── attachments: object URLs from the blob plane (or the editor's
//    local files), revoked on change/unmount ────────────────────────────
const objectUrls = new Map<string, string>()
let attSeq = 0

function revokeAll() {
  for (const u of objectUrls.values()) URL.revokeObjectURL(u)
  objectUrls.clear()
}

/** an attachment renders INLINE (an <img>) only when its declared
 *  mime — or, undeclared, a well-known image extension — says image;
 *  everything else renders as the download chip (the AttachmentChip
 *  law: bytes through apiBlob, anchor download, never window.open). */
function isImageAttachment(a: CommentAttachment): boolean {
  const m = (a.mime ?? '').trim().toLowerCase()
  if (ATTACHMENT_IMAGE_MIMES.has(m)) return true
  if (!m || !/^[a-z0-9.+-]+\/[a-z0-9.+-]+$/i.test(m)) {
    return /\.(png|jpe?g|gif|webp|bmp|svg|tiff?)$/i.test(a.name)
  }
  return false
}

function downloadBlob(blob: Blob, name: string) {
  const url = URL.createObjectURL(blob)
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = name || 'attachment'
  anchor.click()
  setTimeout(() => URL.revokeObjectURL(url), 60_000)
}

/** the download chip for a non-image attachment. */
function makeDownloadChip(att: CommentAttachment, blob: Blob): HTMLElement {
  const btn = document.createElement('button')
  btn.type = 'button'
  btn.className = 'tor-md-att-download'
  btn.title = `${att.name} · ${Math.max(1, Math.round(att.size / 1024))} KB`
  btn.textContent = att.name
  btn.addEventListener('click', () => downloadBlob(blob, att.name))
  return btn
}

watch(
  () => [render.value.html, props.attachments, props.localFiles],
  async () => {
    if (!render.value.attachments.length) return
    const my = ++attSeq
    await nextTick()
    const root = el.value
    if (!root) return
    for (const img of root.querySelectorAll<HTMLElement>('[data-att]')) {
      const name = img.dataset.att ?? ''
      if (img.dataset.resolved === name) continue
      // the editor preview wins: the local file IS the bytes
      const local = props.localFiles?.get(name)
      if (local) {
        if (img instanceof HTMLImageElement) img.src = URL.createObjectURL(local)
        img.dataset.resolved = name
        continue
      }
      const att = props.attachments.find((a) => a.name === name && !a.missing)
      if (!att) {
        if (img.dataset.resolved !== 'missing') {
          img.dataset.resolved = 'missing'
          const chip = document.createElement('span')
          chip.className = 'tor-md-att-missing'
          chip.textContent = `${name} (attachment missing)`
          img.replaceWith(chip)
        }
        continue
      }
      if (!props.caseId || !props.commentId) continue
      try {
        const blob = await apiBlob(
          `/api/v1/projects/${encodeURIComponent(props.project)}/testcases/${encodeURIComponent(props.caseId)}` +
            `/comments/${encodeURIComponent(props.commentId)}/attachments/${encodeURIComponent(att.hash)}`,
        )
        if (my !== attSeq) return
        if (img instanceof HTMLImageElement && isImageAttachment(att)) {
          const had = objectUrls.get(att.hash)
          if (had) img.src = had
          else {
            const url = URL.createObjectURL(blob)
            objectUrls.set(att.hash, url)
            img.src = url
          }
          img.dataset.resolved = name
        } else {
          // a non-image (or an <img> for a non-image mime): the chip
          img.replaceWith(makeDownloadChip(att, blob))
        }
      } catch {
        if (my !== attSeq) return
        const chip = document.createElement('span')
        chip.className = 'tor-md-att-missing'
        chip.textContent = `${name} (attachment missing)`
        img.replaceWith(chip)
      }
    }
  },
  { immediate: true },
)

// ── click routing: internal entity links navigate the SPA ──────────────
// KIND-DRIVEN destinations (the review's fixes #4/#5): the anchor's
// data-kind picks the route; the URL-shortener badges carry their OWN
// space/project (data-space/data-entity-project) so a cross-project
// run link opens in ITS project, never the viewer's current one; a
// resolved SUG selects the queue row via ?s= (defect-detail has no
// suggestion id — the never-a-fabricated-destination rule).
function internalTarget(a: HTMLElement): RouteLocationRaw | null {
  const kind = a.dataset.kind
  const id = a.dataset.paramsId
  if (!kind || !id) return null
  const spaceId = a.dataset.space || (route.params.spaceId as string) || 'general'
  const project = a.dataset.entityProject || props.project
  const hash = a.dataset.hash || undefined
  switch (kind) {
    case 'run':
      return {
        name: 'testrun-report',
        params: { spaceId, project, testrunId: id },
        ...(hash ? { hash } : {}),
      }
    case 'defect':
      return { name: 'defect-detail', params: { spaceId, project, defectId: id } }
    case 'suggestion':
      return { name: 'defects', params: { spaceId, project }, query: { s: id } }
    case 'case':
      return { name: 'case-detail', params: { spaceId, project, caseId: id } }
    default:
      return null
  }
}

/** bind the router-resolved internal href onto every internal badge —
 *  the renderer NEVER writes a raw URL href there (a foreign-origin
 *  badge must not open the foreign origin); middle-click and
 *  copy-link stay in the app, the full URL rides the title. */
function bindInternalHrefs() {
  const root = el.value
  if (!root) return
  for (const a of root.querySelectorAll<HTMLAnchorElement>('a[data-tor-link="internal"]')) {
    if (a.dataset.ref) continue // resolver chips bind after their batch answers
    const target = internalTarget(a)
    if (target) a.setAttribute('href', router.resolve(target).href)
  }
}

function onClick(e: MouseEvent) {
  const a = (e.target as HTMLElement | null)?.closest?.('a')
  if (!a) return
  const target = internalTarget(a)
  if (!target) return
  e.preventDefault()
  void router.push(target)
}

onBeforeUnmount(() => {
  refSeq++
  attSeq++
  revokeAll()
})
</script>

<template>
  <!-- eslint-disable vue/no-v-html -- the sole v-html below carries the
       RENDERER's output, never a raw body byte: every literal text run
       and attribute value is escaped at emit, every href scheme-checked,
       inline HTML passes the tag+attribute allowlist — safe by
       construction, pinned by the adversarial suite
       (web/tests/markdownXss.spec.ts). The no-v-html law guards INGESTED
       test data (eslint.config.js); comment markdown is the spec'd
       human-authored exception (openspec fix-case-view). -->
  <div
    ref="el"
    class="tor-md"
    data-testid="tor-markdown"
    @click="onClick"
    v-html="render.html"
  />
</template>
