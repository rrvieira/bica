import { useEffect } from 'react'
import type { Media } from './api'

/** The width over the height of media, when known. */
export function aspectOf(media: Media | undefined): number | undefined {
  return media?.width && media.height ? media.width / media.height : undefined
}

/** Has the page not scroll while an overlay is open. */
export function useScrollLock() {
  useEffect(() => {
    const prev = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.body.style.overflow = prev
    }
  }, [])
}

/** A number from 0 to 1 of its own for each text. */
export function hashOf(text: string): number {
  let h = 0
  for (const c of text) h = (h * 31 + c.charCodeAt(0)) >>> 0
  return h
}
