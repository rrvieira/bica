import { BadgeCheck, ChevronLeft, ChevronRight, X } from 'lucide-react'
import { useCallback, useEffect, useRef, useState, type CSSProperties, type MouseEvent } from 'react'
import type { Media } from '../api'
import { aspectOf, hashOf, useScrollLock } from '../util'

interface MediaViewProps {
  media: Media
  className?: string
  /** For images: called when clicked, to show them larger. */
  onOpen?: () => void
}

/** An image, or a video with its controls. */
export function MediaView({ media, className, onOpen }: MediaViewProps) {
  if (media.type === 'video') {
    return (
      <video
        className={className}
        src={media.url}
        poster={media.poster}
        width={media.width}
        height={media.height}
        controls
        playsInline
        preload="metadata"
      />
    )
  }
  return (
    <img
      className={`${className ?? ''}${onOpen ? ' zoomable' : ''}`}
      src={media.url}
      alt={media.alt ?? ''}
      width={media.width}
      height={media.height}
      loading="lazy"
      decoding="async"
      onClick={onOpen}
    />
  )
}

const avatarColors = ['#ff4500', '#0079d3', '#46d160', '#ffb000', '#7193ff', '#ff66ac', '#00a6a5', '#ea0027']

/** A colour of its own for each name. */
const colorOf = (name: string) => avatarColors[hashOf(name) % avatarColors.length]

/** A round picture, or the first letter of the name on a colour of its
 *  own. */
export function Avatar({ src, name, className }: { src?: string; name: string; className?: string }) {
  const [failed, setFailed] = useState(false)
  if (src && !failed) {
    return <img className={`avatar ${className ?? ''}`} src={src} alt="" loading="lazy" onError={() => setFailed(true)} />
  }
  return (
    <span className={`avatar avatar-letter ${className ?? ''}`} style={{ background: colorOf(name) }} aria-hidden>
      {name.replace(/^[^\p{L}\p{N}]+/u, '').charAt(0).toUpperCase() || '?'}
    </span>
  )
}

/** The blue badge of verified accounts, as X and Instagram show it. */
export function Verified({ size = 18 }: { size?: number }) {
  return <BadgeCheck className="verified" size={size} aria-label="Verified" />
}

interface CarouselProps {
  media: Media[]
  className?: string
  /** Width over height of the frame: the first media's, unless given. */
  aspect?: number
  /** Shows dots under it, as Instagram does, rather than a counter. */
  dots?: boolean
  onOpen?: (index: number) => void
}

/** Media side by side, swiped through. */
export function Carousel({ media, className, aspect, dots, onOpen }: CarouselProps) {
  const track = useRef<HTMLDivElement>(null)
  const [index, setIndex] = useState(0)
  const go = (to: number) => {
    const el = track.current
    if (el) el.scrollTo({ left: to * el.clientWidth, behavior: 'smooth' })
  }
  const style: CSSProperties = { aspectRatio: String(aspect ?? aspectOf(media[0]) ?? 1) }
  return (
    <div className={`carousel ${className ?? ''}`}>
      <div className="carousel-frame" style={style}>
        <div
          className="carousel-track"
          ref={track}
          onScroll={(ev) => {
            const el = ev.currentTarget
            setIndex(Math.round(el.scrollLeft / Math.max(1, el.clientWidth)))
          }}
        >
          {media.map((m, i) => (
            <div className="carousel-slide" key={i}>
              <MediaView media={m} onOpen={onOpen && (() => onOpen(i))} />
            </div>
          ))}
        </div>
        {media.length > 1 && (
          <>
            {index > 0 && (
              <button type="button" className="carousel-arrow prev" aria-label="Previous" onClick={() => go(index - 1)}>
                <ChevronLeft size={18} />
              </button>
            )}
            {index < media.length - 1 && (
              <button type="button" className="carousel-arrow next" aria-label="Next" onClick={() => go(index + 1)}>
                <ChevronRight size={18} />
              </button>
            )}
            {!dots && (
              <span className="carousel-count">
                {index + 1}/{media.length}
              </span>
            )}
          </>
        )}
      </div>
      {dots && media.length > 1 && (
        <div className="carousel-dots" aria-hidden>
          {media.map((_, i) => (
            <span key={i} className={i === index ? 'on' : undefined} />
          ))}
        </div>
      )}
    </div>
  )
}

export interface LightboxItem {
  media: Media
  caption?: string
  href?: string
}

interface LightboxProps {
  items: LightboxItem[]
  start: number
  onClose: () => void
}

/** Media over the whole screen, one at a time: swiped, or with the arrow
 *  keys. A tap on an image shows it at its full size. */
export function Lightbox({ items, start, onClose }: LightboxProps) {
  useScrollLock()
  const track = useRef<HTMLDivElement>(null)
  const [index, setIndex] = useState(start)
  const [zoomed, setZoomed] = useState(false)

  const go = useCallback(
    (to: number, smooth = true) => {
      const el = track.current
      if (!el || to < 0 || to >= items.length) return
      setZoomed(false)
      el.scrollTo({ left: to * el.clientWidth, behavior: smooth ? 'smooth' : 'instant' })
    },
    [items.length],
  )

  useEffect(() => go(start, false), [go, start])

  useEffect(() => {
    const onKey = (ev: KeyboardEvent) => {
      if (ev.key === 'Escape') onClose()
      else if (ev.key === 'ArrowRight') go(index + 1)
      else if (ev.key === 'ArrowLeft') go(index - 1)
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [go, index, onClose])

  const item = items[index]
  const onBackdrop = (ev: MouseEvent) => {
    if (ev.target === ev.currentTarget) onClose()
  }
  return (
    <div className="lightbox" role="dialog" aria-modal="true">
      <div
        className={`lightbox-track${zoomed ? ' zoomed' : ''}`}
        ref={track}
        onScroll={(ev) => {
          const el = ev.currentTarget
          setIndex(Math.round(el.scrollLeft / Math.max(1, el.clientWidth)))
        }}
      >
        {items.map((it, i) => (
          <div className="lightbox-slide" key={i} onClick={onBackdrop}>
            {it.media.type === 'video' ? (
              <video src={it.media.url} poster={it.media.poster} controls playsInline />
            ) : (
              <img
                src={it.media.url}
                alt={it.media.alt ?? ''}
                className={zoomed && i === index ? 'zoomed' : undefined}
                onClick={() => setZoomed((z) => !z)}
              />
            )}
          </div>
        ))}
      </div>
      <div className="lightbox-bar">
        <span className="lightbox-caption">
          {item.href ? (
            <a href={item.href} target="_blank" rel="noreferrer">
              {item.caption}
            </a>
          ) : (
            item.caption
          )}
        </span>
        {items.length > 1 && (
          <span className="lightbox-count">
            {index + 1} of {items.length}
          </span>
        )}
      </div>
      <button type="button" className="lightbox-close" aria-label="Close" onClick={onClose}>
        <X size={22} />
      </button>
      {index > 0 && (
        <button type="button" className="lightbox-arrow prev" aria-label="Previous" onClick={() => go(index - 1)}>
          <ChevronLeft size={26} />
        </button>
      )}
      {index < items.length - 1 && (
        <button type="button" className="lightbox-arrow next" aria-label="Next" onClick={() => go(index + 1)}>
          <ChevronRight size={26} />
        </button>
      )}
    </div>
  )
}
