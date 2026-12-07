import { ChevronLeft, ChevronRight, Send, Volume2, VolumeX, X } from 'lucide-react'
import { useCallback, useEffect, useRef, useState, type PointerEvent } from 'react'
import type { InstagramPost, InstagramStories } from '../api'
import { formatCount, instagramAgo } from '../format'
import { PlainText } from '../text'
import { aspectOf, useScrollLock } from '../util'
import { pauseVideos } from '../videos'
import { Avatar, Carousel, Verified } from './media'
import { ShareButton } from './Share'

const profileOf = (handle: string) => `https://www.instagram.com/${handle}/`

/** An Instagram post, as Instagram shows it: its caption cut to two lines,
 *  unless a search's result opens it (found). */
export function InstagramPostCard({ post: p, id, found = false }: { post: InstagramPost; id?: string; found?: boolean }) {
  const [more, setMore] = useState(found)
  // Instagram crops posts to between 4:5 and 1.91:1, as the first one is.
  const aspect = Math.min(Math.max(aspectOf(p.media[0]) ?? 1, 0.8), 1.91)
  const profile = profileOf(p.author.handle)
  return (
    <article className="ig-post" id={id}>
      <header className="ig-head">
        <Avatar className="ig-avatar" src={p.author.avatar} name={p.author.handle} />
        <div className="ig-who">
          <div className="ig-who-line">
            <a className="ig-handle" href={profile} target="_blank" rel="noreferrer">
              {p.author.handle}
            </a>
            {p.author.verified && <Verified size={14} />}
            {p.createdAt && <span className="ig-time">• {instagramAgo(p.createdAt)}</span>}
          </div>
          {p.location && <div className="ig-location">{p.location}</div>}
        </div>
      </header>
      <Carousel className="ig-media" media={p.media} aspect={aspect} dots />
      {!!p.likes && <div className="ig-likes">{formatCount(p.likes)} likes</div>}
      {p.caption && (
        <div className={`ig-caption${more ? ' open' : ''}`}>
          <a className="ig-handle" href={profile} target="_blank" rel="noreferrer">
            {p.author.handle}
          </a>{' '}
          <PlainText text={p.caption} network="instagram" />
        </div>
      )}
      {p.caption && !more && p.caption.length > 90 && (
        <button type="button" className="ig-caption-more" onClick={() => setMore(true)}>
          more
        </button>
      )}
      {(!!p.commentCount || p.url) && (
        <div className="ig-foot">
          {!!p.commentCount &&
            (p.url ? (
              <a className="ig-comments" href={p.url} target="_blank" rel="noreferrer">
                View all {formatCount(p.commentCount)} comments
              </a>
            ) : (
              <span className="ig-comments">{formatCount(p.commentCount)} comments</span>
            ))}
          {p.url && <ShareButton className="ig-share" url={p.url} icon={<Send size={22} aria-hidden />} size={22} />}
        </div>
      )}
    </article>
  )
}

/** The row of accounts with stories, each ringed until its stories are
 *  seen. A tap plays them, and the next accounts' after. */
export function StoriesTray({ accounts }: { accounts: InstagramStories[] }) {
  const [open, setOpen] = useState<number | null>(null)
  const [seen, setSeen] = useState<Set<number>>(() => new Set())
  const onSeen = useCallback((i: number) => setSeen((s) => (s.has(i) ? s : new Set(s).add(i))), [])
  return (
    <div className="ig-tray">
      {accounts.map((a, i) => (
        <button type="button" key={i} className={`ig-tray-item${seen.has(i) ? ' seen' : ''}`} onClick={() => setOpen(i)}>
          <span className="ig-ring">
            <Avatar className="ig-tray-avatar" src={a.author.avatar} name={a.author.handle} />
          </span>
          <span className="ig-tray-name">{a.author.handle}</span>
        </button>
      ))}
      {open !== null && <StoryViewer accounts={accounts} start={open} onSeen={onSeen} onClose={() => setOpen(null)} />}
    </div>
  )
}

/** How long an image shows. */
const IMAGE_MS = 5000

/** How far a drag goes before it is a swipe rather than a tap. */
const SWIPE_PX = 50

interface ViewerProps {
  accounts: InstagramStories[]
  start: number
  onSeen: (account: number) => void
  onClose: () => void
}

/** Stories over the whole screen, as Instagram plays them: a tap on the
 *  right goes on, on the left back, and holding pauses; a swipe sideways
 *  skips to the next account or back to the previous one, and down closes. */
function StoryViewer({ accounts, start, onSeen, onClose }: ViewerProps) {
  useScrollLock()
  const [pos, setPos] = useState({ account: start, story: 0 })
  const [progress, setProgress] = useState(0)
  const [paused, setPaused] = useState(false)
  const [muted, setMuted] = useState(true)
  const root = useRef<HTMLDivElement>(null)
  const video = useRef<HTMLVideoElement>(null)
  const pressed = useRef({ x: 0, y: 0, at: 0 })

  const account = accounts[pos.account]
  const story = account.stories[pos.story]

  // progress, where an image paused resumes from.
  const progressAt = useRef(0)
  const show = useCallback((p: number) => {
    progressAt.current = p
    setProgress(p)
  }, [])

  const next = useCallback(() => {
    show(0)
    const { account: a, story: s } = pos
    if (s + 1 < accounts[a].stories.length) setPos({ account: a, story: s + 1 })
    else if (a + 1 < accounts.length) setPos({ account: a + 1, story: 0 })
    else onClose()
  }, [accounts, onClose, pos, show])

  const prev = useCallback(() => {
    show(0)
    const { account: a, story: s } = pos
    if (s > 0) setPos({ account: a, story: s - 1 })
    else if (a > 0) setPos({ account: a - 1, story: accounts[a - 1].stories.length - 1 })
  }, [accounts, pos, show])

  // To another account's first story; past the last, as Instagram, closes.
  const skip = useCallback(
    (by: 1 | -1) => {
      const a = pos.account + by
      if (a < 0) return
      show(0)
      if (a < accounts.length) setPos({ account: a, story: 0 })
      else onClose()
    },
    [accounts.length, onClose, pos.account, show],
  )

  useEffect(() => onSeen(pos.account), [onSeen, pos.account])
  useEffect(() => pauseVideos(root.current), [])

  // Images show for IMAGE_MS; videos as long as they last.
  useEffect(() => {
    if (story.media.type === 'video' || paused) return
    const startedAt = performance.now() - progressAt.current * IMAGE_MS
    const timer = setInterval(() => {
      const p = (performance.now() - startedAt) / IMAGE_MS
      if (p >= 1) next()
      else show(p)
    }, 50)
    return () => clearInterval(timer)
  }, [story, paused, next, show])

  useEffect(() => {
    const v = video.current
    if (!v) return
    if (paused) v.pause()
    else void v.play().catch(() => {})
  }, [paused, story])

  useEffect(() => {
    const onKey = (ev: KeyboardEvent) => {
      if (ev.key === 'Escape') onClose()
      else if (ev.key === 'ArrowRight') next()
      else if (ev.key === 'ArrowLeft') prev()
      else if (ev.key === ' ') {
        ev.preventDefault()
        setPaused((p) => !p)
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [next, prev, onClose])

  const onPointerDown = (ev: PointerEvent<HTMLDivElement>) => {
    // Captured, so that a drag which leaves the story still ends here.
    ev.currentTarget.setPointerCapture(ev.pointerId)
    pressed.current = { x: ev.clientX, y: ev.clientY, at: performance.now() }
    setPaused(true)
  }
  const onPointerUp = (ev: PointerEvent<HTMLDivElement>) => {
    setPaused(false)
    const dx = ev.clientX - pressed.current.x
    const dy = ev.clientY - pressed.current.y
    if (Math.abs(dx) > SWIPE_PX && Math.abs(dx) > Math.abs(dy)) {
      skip(dx < 0 ? 1 : -1)
      return
    }
    if (dy > SWIPE_PX && dy > Math.abs(dx)) {
      onClose()
      return
    }
    if (performance.now() - pressed.current.at > 250) return // Held: it only paused.
    const box = ev.currentTarget.getBoundingClientRect()
    if (ev.clientX - box.left < box.width / 3) prev()
    else next()
  }

  return (
    <div className="ig-viewer" role="dialog" aria-modal="true" aria-label={`Stories of ${account.author.handle}`} ref={root}>
      <div className="ig-stage">
        <div className="ig-story">
          <div className="ig-story-media" onPointerDown={onPointerDown} onPointerUp={onPointerUp} onPointerCancel={() => setPaused(false)}>
            {story.media.type === 'video' ? (
              <video
                key={story.media.url}
                ref={video}
                src={story.media.url}
                poster={story.media.poster}
                autoPlay
                muted={muted}
                playsInline
                onTimeUpdate={(ev) => {
                  const v = ev.currentTarget
                  if (v.duration) show(v.currentTime / v.duration)
                }}
                onEnded={next}
              />
            ) : (
              <img key={story.media.url} src={story.media.url} alt={story.media.alt ?? ''} draggable={false} />
            )}
          </div>
          <div className="ig-story-top">
            <div className="ig-bars">
              {account.stories.map((_, i) => (
                <span key={i} className="ig-bar">
                  <span style={{ width: `${i < pos.story ? 100 : i === pos.story ? progress * 100 : 0}%` }} />
                </span>
              ))}
            </div>
            <div className="ig-story-head">
              <Avatar className="ig-story-avatar" src={account.author.avatar} name={account.author.handle} />
              <span className="ig-story-handle">{account.author.handle}</span>
              {account.author.verified && <Verified size={14} />}
              {story.createdAt && <span className="ig-story-time">{instagramAgo(story.createdAt)}</span>}
              <span className="ig-story-buttons">
                {/* A story has no link of its own: its account's page. */}
                <ShareButton url={profileOf(account.author.handle)} icon={<Send size={22} aria-hidden />} size={22} />
                {story.media.type === 'video' && (
                  <button type="button" aria-label={muted ? 'Unmute' : 'Mute'} onClick={() => setMuted((m) => !m)}>
                    {muted ? <VolumeX size={22} /> : <Volume2 size={22} />}
                  </button>
                )}
                <button type="button" aria-label="Close" onClick={onClose}>
                  <X size={26} />
                </button>
              </span>
            </div>
          </div>
        </div>
        {pos.account > 0 && (
          <button type="button" className="ig-skip prev" aria-label="Previous account" onClick={() => skip(-1)}>
            <ChevronLeft size={20} />
          </button>
        )}
        <button type="button" className="ig-skip next" aria-label="Next account" onClick={() => skip(1)}>
          <ChevronRight size={20} />
        </button>
      </div>
    </div>
  )
}
