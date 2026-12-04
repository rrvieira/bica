/** Plays the page's videos one at a time, and pauses one that leaves the
 *  screen: scrolled away, or its slide swiped away in a carousel or the
 *  full-screen view, since the observer counts what their tracks clip.
 *  Coming back doesn't start it again: its controls do. Media events don't
 *  bubble, hence the listeners on the capture. */
export function watchVideos(): void {
  const seen = new IntersectionObserver((entries) => {
    for (const e of entries) {
      const v = e.target as HTMLVideoElement
      if (!v.isConnected) seen.unobserve(v)
      else if (e.intersectionRatio < 0.01) v.pause()
    }
    // Not 0: a slide swiped away still touches its track's edge, which counts
    // as intersecting at 0, as when it showed, so it would tell nothing.
  }, { threshold: 0.01 })
  document.addEventListener(
    'play',
    (ev) => {
      if (!(ev.target instanceof HTMLVideoElement)) return
      pauseVideos(ev.target)
      seen.observe(ev.target)
    },
    true,
  )
  document.addEventListener(
    'pause',
    (ev) => {
      if (ev.target instanceof HTMLVideoElement) seen.unobserve(ev.target)
    },
    true,
  )
}

/** Pauses every video playing outside keep: another one started, or a view
 *  opened over the page. */
export function pauseVideos(keep?: Element | null): void {
  for (const v of document.querySelectorAll('video')) {
    if (!v.paused && !keep?.contains(v)) v.pause()
  }
}
