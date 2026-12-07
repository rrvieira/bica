import { Lock, Share } from 'lucide-react'
import { useState } from 'react'
import type { Article, Cover } from '../api'
import { formatAgo } from '../format'
import { Markdown } from '../text'
import { Lightbox, MediaView } from './media'
import { ShareButton } from './Share'

/** A news article: the lead one with its image above, the others with it
 *  beside the heading, whose text goes on under it. Its body is shown on
 *  Read more, or at once when a search's result opens it (found). */
export function ArticleCard({ article: a, lead, id, found = false }: { article: Article; lead: boolean; id?: string; found?: boolean }) {
  const [open, setOpen] = useState(found)
  const [zoom, setZoom] = useState(false)
  const meta = [a.source, a.author, a.publishedAt && formatAgo(a.publishedAt)].filter(Boolean)
  // A cut article is for subscribers too, whether or not the site said so.
  const locked = a.forSubscribers || a.cut
  const lockLabel = a.cut ? 'For subscribers: only its start came' : 'For subscribers'
  const title = a.url ? (
    <a href={a.url} target="_blank" rel="noreferrer">
      {a.title}
    </a>
  ) : (
    a.title
  )
  return (
    <article className={`news${lead && a.image ? ' lead' : ''}`} id={id}>
      {a.image && (
        <div className="news-image">
          <MediaView media={a.image} onOpen={() => setZoom(true)} />
        </div>
      )}
      <div className="news-body">
        <div className="news-head">
          {a.kicker && <p className="news-kicker">{a.kicker}</p>}
          <h3 className="news-title">{title}</h3>
          {a.summary && <p className="news-summary">{a.summary}</p>}
        </div>
        {(meta.length > 0 || a.url || locked) && (
          <div className="news-meta">
            <span>
              {locked && (
                <span className="news-lock" role="img" aria-label={lockLabel} title={lockLabel}>
                  <Lock size={13} aria-hidden />
                </span>
              )}
              {meta.join(' · ')}
            </span>
            {a.url && <ShareButton className="news-share" url={a.url} icon={<Share size={15} aria-hidden />} size={15} />}
          </div>
        )}
        {a.body &&
          (open ? (
            <>
              <Markdown className="news-text" text={a.body} />
              {a.cut && <p className="news-cut">Only its start came: the rest is for subscribers.</p>}
            </>
          ) : (
            <button type="button" className="news-more" onClick={() => setOpen(true)}>
              Read more
            </button>
          ))}
      </div>
      {zoom && a.image && <Lightbox items={[{ media: a.image, caption: a.title, href: a.url }]} start={0} onClose={() => setZoom(false)} />}
    </article>
  )
}

/** The day's front pages, side by side, each shown larger when tapped. */
export function Covers({ covers }: { covers: Cover[] }) {
  const [open, setOpen] = useState<number | null>(null)
  return (
    <div className="covers">
      <div className="covers-row">
        {covers.map((c, i) => (
          <button type="button" className="cover" key={i} onClick={() => setOpen(i)}>
            <img src={c.image.url} alt={`${c.source}'s front page`} width={c.image.width} height={c.image.height} loading="lazy" decoding="async" />
            <span className="cover-source">{c.source}</span>
          </button>
        ))}
      </div>
      {open !== null && (
        <Lightbox
          items={covers.map((c) => ({ media: c.image, caption: c.source, href: c.url }))}
          start={open}
          onClose={() => setOpen(null)}
        />
      )}
    </div>
  )
}
