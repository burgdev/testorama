/**
 * attachmentLoaders (openspec add-report-v3, C1): the side-loading
 * primitives the compare views share — object URLs for element srcs
 * (the review-F2 law: element srcs carry no Bearer, so bytes flow
 * through the API client and previews ride object URLs, revoked on
 * change/unmount) and capped text loads (the chip's 512KB inline cap,
 * mirrored: a huge log must not be pulled into a diff engine).
 */
import { onBeforeUnmount, readonly, ref, type Ref } from 'vue'
import { apiBlob } from '@/api/client'
import type { AttachmentSide } from './attachmentPairing'
import { attachmentUrl } from '../resultDoc'

/** the inline text cap (mirrors AttachmentChip's review F1) */
export const COMPARE_TEXT_CAP_BYTES = 512 * 1024

export interface SideLoad<T> {
  data: Readonly<Ref<T | null>>
  error: Readonly<Ref<string>>
  loading: Readonly<Ref<boolean>>
}

/** fetch one side's bytes as an object URL (revoked on unmount) */
export function useSideObjectUrl(side: () => AttachmentSide | undefined) {
  const url = ref('')
  const error = ref('')
  const loading = ref(false)
  let seq = 0

  function revoke() {
    if (url.value) {
      URL.revokeObjectURL(url.value)
      url.value = ''
    }
  }

  async function load() {
    const s = side()
    const my = ++seq
    // a missed attachment never had bytes — no fetch, no fake error;
    // the view renders the missed note instead of a broken player
    if (!s || s.link.missed) {
      revoke()
      error.value = ''
      loading.value = false
      return
    }
    loading.value = true
    error.value = ''
    try {
      const blob = await apiBlob(attachmentUrl(s.testrunId, s.resultId, s.link.id))
      if (my !== seq) return
      revoke()
      url.value = URL.createObjectURL(blob)
    } catch (err) {
      if (my !== seq) return
      error.value = (err as Error).message
    } finally {
      if (my === seq) loading.value = false
    }
  }

  onBeforeUnmount(revoke)
  return { url, error, loading, load, revoke }
}

/** fetch one side's bytes as text, honoring the inline cap (over-cap
 *  reads as `capped` — callers degrade honestly, never truncate
 *  silently) */
export function useSideText(side: () => AttachmentSide | undefined) {
  const text = ref('')
  const error = ref('')
  const loading = ref(false)
  const capped = ref(false)
  let seq = 0

  async function load() {
    const s = side()
    const my = ++seq
    if (!s) {
      text.value = ''
      capped.value = false
      error.value = ''
      loading.value = false
      return
    }
    if ((s.link.contentLength ?? 0) > COMPARE_TEXT_CAP_BYTES) {
      text.value = ''
      capped.value = true
      loading.value = false
      return
    }
    loading.value = true
    error.value = ''
    try {
      const blob = await apiBlob(attachmentUrl(s.testrunId, s.resultId, s.link.id))
      if (my !== seq) return
      if (blob.size > COMPARE_TEXT_CAP_BYTES) {
        capped.value = true
        text.value = ''
        return
      }
      capped.value = false
      text.value = await blob.text()
    } catch (err) {
      if (my !== seq) return
      error.value = (err as Error).message
    } finally {
      if (my === seq) loading.value = false
    }
  }

  return { text: readonly(text), error: readonly(error), loading: readonly(loading), capped: readonly(capped), load }
}
