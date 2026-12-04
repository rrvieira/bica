import { ArrowBigDown, ArrowBigUp, ExternalLink, MessageCircle, Share } from 'lucide-react'
import { useState } from 'react'
import type { Comment, Link, RedditPost } from '../api'
import { bareURL, domainOf, formatCompact, redditAgo } from '../format'
import { Markdown } from '../text'
import { aspectOf } from '../util'
import { Avatar, Carousel, Lightbox, MediaView } from './media'

/** A Reddit post, as Reddit shows it, with the comments chosen, folded until
 *  its comments' pill is tapped: a day has dozens of posts, each with up to a
 *  dozen comments, which would make the page several screens per post. */
export function RedditPostCard({ post: p }: { post: RedditPost }) {
  const [open, setOpen] = useState<number | null>(null)
  const [unfolded, setUnfolded] = useState(false)
  const media = p.media ?? []
  const comments = p.comments ?? []
  const shown = countComments(comments)
  const score = p.score ?? 0
  const commentCount = p.commentCount ?? 0
  return (
    <article className="rd-post">
      <header className="rd-head">
        <Avatar className="rd-icon" src={p.subredditIcon} name={p.subreddit} />
        <div className="rd-who">
          <div>
            <a className="rd-sub" href={`https://www.reddit.com/r/${p.subreddit}/`} target="_blank" rel="noreferrer">
              r/{p.subreddit}
            </a>
            {p.createdAt && <span className="rd-time"> • {redditAgo(p.createdAt)}</span>}
          </div>
          {p.author && <div className="rd-user">u/{p.author}</div>}
        </div>
      </header>

      <h3 className="rd-title">
        {p.url ? (
          <a href={p.url} target="_blank" rel="noreferrer">
            {p.title}
          </a>
        ) : (
          p.title
        )}
      </h3>
      {p.flair && <span className="rd-flair">{p.flair}</span>}
      {p.text && <Markdown className="rd-text" text={p.text} />}

      {media.length === 1 && (
        <div className="rd-media single">
          <MediaView media={media[0]} onOpen={() => setOpen(0)} />
        </div>
      )}
      {media.length > 1 && (
        <Carousel
          className="rd-media gallery"
          media={media}
          aspect={Math.min(Math.max(aspectOf(media[0]) ?? 4 / 3, 0.8), 2)}
          onOpen={setOpen}
        />
      )}
      {p.link && <RedditLink link={p.link} />}

      <footer className="rd-actions">
        <span className="rd-pill rd-vote">
          <ArrowBigUp size={20} aria-label="Upvote" />
          <span>{score === 0 ? 'Vote' : formatCompact(score)}</span>
          <ArrowBigDown size={20} aria-label="Downvote" />
        </span>
        {comments.length > 0 ? (
          <button type="button" className={`rd-pill${unfolded ? ' open' : ''}`} aria-expanded={unfolded} onClick={() => setUnfolded((u) => !u)}>
            <MessageCircle size={18} aria-hidden />
            <span>{formatCompact(commentCount)}</span>
          </button>
        ) : (
          <a className="rd-pill" href={p.url} target="_blank" rel="noreferrer">
            <MessageCircle size={18} aria-hidden />
            <span>{formatCompact(commentCount)}</span>
          </a>
        )}
        <span className="rd-pill">
          <Share size={16} aria-hidden />
          <span>Share</span>
        </span>
      </footer>

      {unfolded && (
        <div className="rd-comments">
          {comments.map((c, i) => (
            <RedditComment key={i} comment={c} op={p.author} />
          ))}
          {p.url && commentCount > shown && (
            <a className="rd-all" href={p.url} target="_blank" rel="noreferrer">
              See all {commentCount.toLocaleString('en')} comments
            </a>
          )}
        </div>
      )}

      {open !== null && <Lightbox items={media.map((m) => ({ media: m, caption: p.title, href: p.url }))} start={open} onClose={() => setOpen(null)} />}
    </article>
  )
}

function countComments(list: Comment[]): number {
  return list.reduce((n, c) => n + 1 + countComments(c.replies ?? []), 0)
}

/** What a link post links to: its title, domain and thumbnail. */
function RedditLink({ link }: { link: Link }) {
  return (
    <a className="rd-link" href={link.url} target="_blank" rel="noreferrer">
      <div className="rd-link-text">
        {link.title ? <span className="rd-link-title">{link.title}</span> : <span className="rd-link-title address">{bareURL(link.url)}</span>}
        <span className="rd-link-domain">
          {domainOf(link.url)} <ExternalLink size={12} aria-hidden />
        </span>
      </div>
      {link.image && <img className="rd-link-thumb" src={link.image} alt="" loading="lazy" />}
    </a>
  )
}

/** A comment, and its replies under the line of its thread, which folds
 *  them when tapped. */
function RedditComment({ comment: c, op }: { comment: Comment; op?: string }) {
  const [folded, setFolded] = useState(false)
  const replies = c.replies ?? []
  return (
    <div className={`rd-comment${folded ? ' folded' : ''}`}>
      <button type="button" className="rd-comment-head" onClick={() => setFolded((f) => !f)} aria-expanded={!folded}>
        <Avatar className="rd-c-avatar" name={c.author} />
        <span className="rd-c-author">{c.author}</span>
        {op && c.author === op && <span className="rd-op">OP</span>}
        {c.createdAt && <span className="rd-time">• {redditAgo(c.createdAt)}</span>}
        {folded && <span className="rd-folded">+{countComments(replies)}</span>}
      </button>
      {!folded && (
        <div className="rd-comment-body">
          <button type="button" className="rd-thread" aria-label="Fold the thread" onClick={() => setFolded(true)} />
          <Markdown className="rd-c-text" text={c.text} />
          <div className="rd-c-actions">
            <ArrowBigUp size={18} aria-label="Upvote" />
            <span>{!c.score ? 'Vote' : formatCompact(c.score)}</span>
            <ArrowBigDown size={18} aria-label="Downvote" />
            <span className="rd-c-reply">
              <MessageCircle size={16} aria-hidden /> Reply
            </span>
          </div>
          {replies.map((r, i) => (
            <RedditComment key={i} comment={r} op={op} />
          ))}
        </div>
      )}
    </div>
  )
}
