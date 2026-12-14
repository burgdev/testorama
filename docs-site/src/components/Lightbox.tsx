/**
 * Lightbox — the full-size capture overlay (openspec
 * improve-docs-landing task 1, design 5.3).
 *
 * Every <Shot/> pair is clickable: the trigger button opens this dialog
 * with the SAME capture src the inline pair already loaded (the PNGs
 * are full-size; the browser scales the inline preview down), so the
 * overlay opens without a network round trip.
 *
 * RENDERED THROUGH A PORTAL to document.body: `position: fixed` is
 * relative to the nearest transformed ancestor, and the landing's hero
 * capture sits inside an entrance-animated wrapper whose fill state
 * keeps an identity-matrix transform forever — exactly the mobile
 * fullscreen failure the app's own lightbox shipped. The portal lifts
 * the overlay out of every animated/transformed ancestor.
 *
 * Behavior contract (the lane brief):
 *  - Esc and outside-click close; the ✕ button closes (≥44px target).
 *  - Focus moves into the dialog on open and returns to the trigger on
 *    close; Tab stays inside (the close button is the only stop).
 *  - The theme pair rides the same .shot__img--light/--dark CSS law,
 *    so a theme flip inside the overlay swaps the capture too.
 *  - Body scroll locks while open; the overlay itself pans (overflow
 *    auto) so a 1440px capture is reachable on a 360px screen, and
 *    pinch-zoom stays the browser's own (nothing is blocked). Touch
 *    taps outside the image close — the mobile fullscreen failure the
 *    app's lightbox shipped must not repeat here.
 *  - Reduced motion: no entrance animation (the CSS gates it).
 */
import React, { useEffect, useRef } from 'react'
import { createPortal } from 'react-dom'

export default function Lightbox({
  alt,
  lightSrc,
  darkSrc,
  onClose,
  returnFocusRef,
}: {
  /** the capture's alt text (the dialog's accessible name) */
  alt: string
  /** the light-theme capture src (same URL as the inline preview) */
  lightSrc: string
  /** the dark-theme capture src */
  darkSrc: string
  /** closes the overlay */
  onClose: () => void
  /** the trigger to restore focus to on close */
  returnFocusRef: React.RefObject<HTMLButtonElement | null>
}): React.JSX.Element {
  const closeRef = useRef<HTMLButtonElement>(null)

  useEffect(() => {
    const prevOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    closeRef.current?.focus()
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault()
        onClose()
      } else if (e.key === 'Tab') {
        // one focusable stop: keep the tab ring inside the dialog
        e.preventDefault()
        closeRef.current?.focus()
      }
    }
    document.addEventListener('keydown', onKey)
    return () => {
      document.body.style.overflow = prevOverflow
      document.removeEventListener('keydown', onKey)
      returnFocusRef.current?.focus()
    }
  }, [onClose, returnFocusRef])

  return createPortal(
    <div
      className="shot-lightbox"
      role="dialog"
      aria-modal="true"
      aria-label={alt}
      onClick={(e) => {
        if (e.target === e.currentTarget) onClose()
      }}
    >
      <button type="button" className="shot-lightbox__close" ref={closeRef} aria-label="Close" onClick={onClose}>
        <svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true">
          <path
            d="M3.4 2.3 8 6.9l4.6-4.6.8.8L8.8 7.7l4.6 4.6-.8.8L8 8.5l-4.6 4.6-.8-.8L7.2 7.7 2.6 3.1z"
            fill="currentColor"
          />
        </svg>
      </button>
      <figure className="shot-lightbox__figure">
        <img className="shot__img shot__img--light" src={lightSrc} alt={alt} />
        <img className="shot__img shot__img--dark" src={darkSrc} alt={alt} />
      </figure>
    </div>,
    document.body,
  )
}
