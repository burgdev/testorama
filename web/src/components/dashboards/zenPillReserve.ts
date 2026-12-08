/**
 * THE PILL'S RESERVE (improve-dashboards-2 design 1, R1.4): in zen the
 * shell's "Exit zen" pill (ui/TorZenPill — fixed at the TOP right above
 * 640) must sit over no control. Each of the board's two rows, the tab
 * strip's and the bare bar's, ends with a trailing spacer whose
 * min-width is this reserve: the pill's box plus its right inset, READ
 * from the pill's root (`.tor-zen-pill`, the hook TorZenPill's chapter
 * names) — a runtime :style binding, never a token. (The primitive
 * publishes nothing: a second zen surface needing the reserve moves the
 * read into the pill — the design's extraction threshold.)
 *
 *  0 at 640 and below (the pill sits bottom right there, its own media
 *  rule: no corner to keep) and 0 while no pill renders (zen off, or
 *  the pill not mounted yet).
 *
 * HOW IT FINDS THE PILL: App.vue mounts the pill on `zenActive` in the
 * flush that shows the board's zen rows, so the read waits one tick
 * after `active` turns true. A ResizeObserver on the pill re-reads its
 * box (a font, the TV scale, a locale); a window resize re-reads the
 * inset and the tier. `active` defaults to `useZen().active`; a test
 * hands its own.
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref, toValue, watch, type MaybeRefOrGetter, type Ref } from 'vue'
import { useZen } from '@/composables/useZen'
import { COMPACT_MAX } from '@/lib/viewport'

/** the pill's root: TorZenPill's own class, the hook its chapter names */
export const ZEN_PILL_HOOK = '.tor-zen-pill'

/** THE MEASURE: the pill's box plus its right inset (the viewport's width
 *  less the pill's right edge) above 640; 0 at 640 and below, and for a
 *  pill that is not in the document or not laid out */
export function zenPillReserveOf(pill: HTMLElement | null, viewportWidth = typeof window === 'undefined' ? 0 : window.innerWidth): number {
  if (!pill || !pill.isConnected) return 0
  if (viewportWidth <= COMPACT_MAX) return 0
  const box = pill.getBoundingClientRect()
  if (!box.width) return 0
  return Math.ceil(box.width + Math.max(0, viewportWidth - box.right))
}

export function useZenPillReserve(active?: MaybeRefOrGetter<boolean>): Ref<number> {
  const zen = active === undefined ? useZen() : null
  const on = active === undefined ? zen!.active : computed(() => toValue(active))

  const reserve = ref(0)
  let pill: HTMLElement | null = null
  let ro: ResizeObserver | null = null
  let seq = 0

  const read = (): void => {
    reserve.value = zenPillReserveOf(pill)
  }

  const release = (): void => {
    ro?.disconnect()
    ro = null
    pill = null
    reserve.value = 0
  }

  /** one tick after zen shows the pill: find it, read it, watch its box */
  const attach = (): void => {
    ro?.disconnect()
    ro = null
    pill = document.querySelector<HTMLElement>(ZEN_PILL_HOOK)
    if (!pill) {
      reserve.value = 0
      return
    }
    read()
    if (typeof ResizeObserver !== 'undefined') {
      ro = new ResizeObserver(read)
      ro.observe(pill)
    }
  }

  watch(
    on,
    async (now) => {
      const mine = ++seq
      if (!now) {
        release()
        return
      }
      await nextTick()
      if (mine !== seq) return // zen flipped again meanwhile: that run owns the state
      attach()
    },
    { immediate: true },
  )

  /** the viewport moved: the inset and the tier are inputs */
  const onResize = (): void => {
    if (pill) read()
  }
  onMounted(() => window.addEventListener('resize', onResize, { passive: true }))
  onBeforeUnmount(() => {
    seq++
    window.removeEventListener('resize', onResize)
    ro?.disconnect()
    ro = null
    pill = null
  })
  return reserve
}
