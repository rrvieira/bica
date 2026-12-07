import { ChartNoAxesColumn, Heart, MessageCircle, Repeat2, Share } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import type { Link, Media, QuotedTweet as Quoted, Tweet } from '../api'
import { domainOf, formatCompact, xAgo } from '../format'
import { PlainText } from '../text'
import { aspectOf } from '../util'
import { Clamp } from './Clamp'
import { Avatar, Lightbox, MediaView, Verified } from './media'
import { ShareButton } from './Share'

/** A tweet, as X shows it: a long one cut, unless a search's result opens it
 *  (found). */
export function TweetCard({ tweet: t, id, found = false }: { tweet: Tweet; id?: string; found?: boolean }) {
  const [open, setOpen] = useState<number | null>(null)
  const media = t.media ?? []
  return (
    <article className="x-tweet" id={id}>
      {t.repostedBy && (
        <div className="x-social">
          <Repeat2 size={14} aria-hidden /> {t.repostedBy} reposted
        </div>
      )}
      <div className="x-row">
        <Avatar className="x-avatar" src={t.author.avatar} name={t.author.name || t.author.handle} />
        <div className="x-main">
          <XHead tweet={t} nameHref={t.author.handle ? `https://x.com/${t.author.handle}` : undefined} />
          {t.replyTo && (
            <div className="x-replying">
              Replying to{' '}
              <a href={`https://x.com/${t.replyTo}`} target="_blank" rel="noreferrer">
                @{t.replyTo}
              </a>
            </div>
          )}
          {t.text && (
            <Clamp className="x-text" more="Show more" open={found}>
              <PlainText text={t.text} network="x" />
            </Clamp>
          )}
          {media.length > 0 && <XMedia media={media} onOpen={setOpen} />}
          {t.link && <XCard link={t.link} />}
          {t.quoted && <QuotedTweet tweet={t.quoted} />}
          <div className="x-actions">
            <div className="x-counts">
              <XAction icon={<MessageCircle size={18} />} count={t.replies} label="Replies" />
              <XAction icon={<Repeat2 size={18} />} count={t.reposts} label="Reposts" className="repost" />
              <XAction icon={<Heart size={18} />} count={t.likes} label="Likes" className="like" />
              <XAction icon={<ChartNoAxesColumn size={18} />} count={t.views} label="Views" />
            </div>
            {t.url && <ShareButton className="x-share" url={t.url} icon={<Share size={18} aria-hidden />} size={18} />}
          </div>
        </div>
      </div>
      {open !== null && <Lightbox items={media.map((m) => ({ media: m, caption: `@${t.author.handle}`, href: t.url }))} start={open} onClose={() => setOpen(null)} />}
    </article>
  )
}

/** Who posted it, and when. The name and handle lead to nameHref: the
 *  author's profile for a tweet, as on X, but the quoted tweet itself for a
 *  quote, which has nothing else to open it by. */
function XHead({ tweet: t, small, nameHref }: { tweet: Tweet | Quoted; small?: boolean; nameHref?: string }) {
  const who = (
    <>
      <span className="x-name">{t.author.name || t.author.handle}</span>
      {t.author.verified && <Verified size={small ? 16 : 18} />}
      <span className="x-handle">@{t.author.handle}</span>
    </>
  )
  return (
    <div className="x-head">
      {small && <Avatar className="x-avatar small" src={t.author.avatar} name={t.author.name || t.author.handle} />}
      {nameHref ? (
        <a className="x-who" href={nameHref} target="_blank" rel="noreferrer">
          {who}
        </a>
      ) : (
        <span className="x-who">{who}</span>
      )}
      {t.createdAt && (
        <>
          <span className="x-dot">·</span>
          {t.url ? (
            <a className="x-time" href={t.url} target="_blank" rel="noreferrer">
              {xAgo(t.createdAt)}
            </a>
          ) : (
            <span className="x-time">{xAgo(t.createdAt)}</span>
          )}
        </>
      )}
    </div>
  )
}

function XAction({ icon, count, label, className }: { icon: ReactNode; count?: number; label: string; className?: string }) {
  return (
    <span className={`x-action${className ? ` ${className}` : ''}`} aria-label={count ? `${count} ${label.toLowerCase()}` : label}>
      {icon}
      {count ? <span>{formatCompact(count)}</span> : null}
    </span>
  )
}

/** Up to four media, laid out as X does: one alone, two side by side,
 *  three with the first tall, four in a grid. */
function XMedia({ media, onOpen }: { media: Media[]; onOpen: (i: number) => void }) {
  if (media.length === 1) {
    const aspect = aspectOf(media[0])
    return (
      <div className="x-media one" style={aspect ? { aspectRatio: String(Math.max(aspect, 0.75)) } : undefined}>
        <MediaView media={media[0]} onOpen={() => onOpen(0)} />
      </div>
    )
  }
  return (
    <div className={`x-media n${media.length}`}>
      {media.map((m, i) => (
        <MediaView key={i} media={m} onOpen={() => onOpen(i)} />
      ))}
    </div>
  )
}

/** The card of a link: its image with the title over it, or a box. */
function XCard({ link }: { link: Link }) {
  const domain = domainOf(link.url)
  if (link.image) {
    return (
      <a className="x-card large" href={link.url} target="_blank" rel="noreferrer">
        <span className="x-card-image">
          <img src={link.image} alt="" loading="lazy" />
          {link.title && <span className="x-card-title">{link.title}</span>}
        </span>
        <span className="x-card-from">From {domain}</span>
      </a>
    )
  }
  return (
    <a className="x-card" href={link.url} target="_blank" rel="noreferrer">
      <span className="x-card-domain">{domain}</span>
      {link.title && <span className="x-card-name">{link.title}</span>}
      {link.description && <span className="x-card-desc">{link.description}</span>}
    </a>
  )
}

/** The tweet a tweet quotes, in a box under it. */
function QuotedTweet({ tweet: t }: { tweet: Quoted }) {
  const media = t.media ?? []
  const body = (
    <>
      <XHead tweet={t} small nameHref={t.url} />
      {t.text && (
        <div className="x-text">
          <PlainText text={t.text} network="x" />
        </div>
      )}
      {media.length > 0 && (
        <div className={`x-media ${media.length === 1 ? 'one' : `n${media.length}`}`}>
          {media.map((m, i) => (
            <MediaView key={i} media={m} />
          ))}
        </div>
      )}
    </>
  )
  return <div className="x-quote">{body}</div>
}
