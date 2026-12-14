import type { Article, Cover, InstagramPost, InstagramStories, Item, Match, RedditPost, Section, Tweet } from '../api'
import { formatTime } from '../format'
import { itemId, type Found } from '../items'
import { Games } from './Games'
import { InstagramPostCard, StoriesTray } from './Instagram'
import { ArticleCard, Covers } from './News'
import { RedditPostCard } from './Reddit'
import { TweetCard } from './X'

/** Consecutive items of a type, which show together: covers in a row,
 *  stories in a tray, games in a panel, tweets in a feed. Start is the
 *  first's place among the section's items. */
type Group = { start: number } & (
  | { type: 'article'; items: Article[] }
  | { type: 'cover'; items: Cover[] }
  | { type: 'reddit_post'; items: RedditPost[] }
  | { type: 'tweet'; items: Tweet[] }
  | { type: 'instagram_post'; items: InstagramPost[] }
  | { type: 'instagram_stories'; items: InstagramStories[] }
  | { type: 'match'; items: Match[] }
)

function groupItems(items: Item[]): Group[] {
  const groups: Group[] = []
  items.forEach((item, i) => {
    const last = groups[groups.length - 1]
    if (last && last.type === item.type) (last.items as Item[]).push(item)
    else groups.push({ type: item.type, items: [item], start: i } as Group)
  })
  return groups
}

interface GroupProps {
  group: Group
  first: boolean
  sectionKey: string
  /** The digest's day. */
  date: string
  found?: Found
}

function GroupView({ group, first, sectionKey, date, found }: GroupProps) {
  const id = (i: number) => itemId(sectionKey, group.start + i)
  const isFound = (i: number) => found?.id === id(i)
  switch (group.type) {
    case 'cover':
      return <Covers covers={group.items} />
    case 'instagram_stories':
      return <StoriesTray accounts={group.items} />
    case 'match':
      return <Games games={group.items.map((game, i) => ({ game, id: id(i) }))} date={date} found={found?.id} />
    case 'article':
      return (
        <div className="news-list">
          {group.items.map((a, i) => (
            <ArticleCard key={i} article={a} lead={first && i === 0} id={id(i)} found={isFound(i)} />
          ))}
        </div>
      )
    case 'reddit_post':
      return (
        <div className="rd-feed">
          {group.items.map((p, i) => (
            <RedditPostCard key={i} post={p} id={id(i)} found={isFound(i)} inComments={isFound(i) && found?.inComments} />
          ))}
        </div>
      )
    case 'tweet':
      return (
        <div className="x-feed">
          {group.items.map((t, i) => (
            <TweetCard key={i} tweet={t} id={id(i)} found={isFound(i)} />
          ))}
        </div>
      )
    case 'instagram_post':
      return (
        <div className="ig-feed">
          {group.items.map((p, i) => (
            <InstagramPostCard key={i} post={p} id={id(i)} found={isFound(i)} />
          ))}
        </div>
      )
  }
}

interface SectionProps {
  section: Section
  /** The digest's day. */
  date: string
  /** Under its tab, which names it; otherwise, under its title. */
  tabbed: boolean
  hidden?: boolean
  /** The item a search's result opens, shown whole. */
  found?: Found
}

/** A section of the digest: when it arrived, and its items. */
export function SectionView({ section, date, tabbed, hidden, found }: SectionProps) {
  const groups = groupItems(section.items)
  // The first articles lead with their image, unless covers came first.
  const firstArticles = groups.findIndex((g) => g.type === 'article')
  const labels = tabbed ? { role: 'tabpanel', 'aria-labelledby': `tab-${section.key}` } : { 'aria-labelledby': `title-${section.key}` }
  return (
    <section className="section" id={`section-${section.key}`} hidden={hidden} {...labels}>
      {tabbed ? (
        <p className="section-arrived">Arrived at {formatTime(section.updatedAt)}</p>
      ) : (
        <header className="section-head">
          <h2 id={`title-${section.key}`}>{section.title}</h2>
          <span className="section-time" title="When it arrived">
            {formatTime(section.updatedAt)}
          </span>
        </header>
      )}
      {section.summary && <p className="section-summary">{section.summary}</p>}
      {groups.length === 0 && <p className="section-empty">Nothing today.</p>}
      {groups.map((g, i) => (
        <GroupView key={i} group={g} first={i === firstArticles} sectionKey={section.key} date={date} found={found} />
      ))}
    </section>
  )
}
