import { ArrowRight, ChevronLeft, ChevronRight, Coffee, Inbox, RotateCw } from 'lucide-react'
import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { fetchDays, fetchDigest, type Days, type Digest } from '../api'
import { formatLongDate, formatWeekday, plural } from '../format'
import { addressedItem, itemId } from '../items'
import { pauseVideos } from '../videos'
import { SectionView } from './SectionView'
import { State } from './State'

interface Props {
  /** The day to show: none for today, or the latest before it has one. */
  date?: string
  /** Changes whenever the page should load again. */
  reloads: number
  onOpenDay: (date: string | undefined) => void
}

/** A day's digest, with the days before and after it a tap away. */
export function DigestPage({ date, reloads, onOpenDay }: Props) {
  const [days, setDays] = useState<Days | null>(null)
  const [digest, setDigest] = useState<Digest | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [retries, setRetries] = useState(0)

  useEffect(() => {
    const ctrl = new AbortController()
    ;(async () => {
      const list = await fetchDays(ctrl.signal)
      // Today, or the latest day before today's digest arrives.
      const shown = date ?? (list.days.some((d) => d.date === list.today) ? list.today : (list.days[0]?.date ?? list.today))
      const d = await fetchDigest(shown, ctrl.signal)
      setDays(list)
      setDigest(d)
      setError(null)
    })().catch((err: Error) => {
      if (!ctrl.signal.aborted) setError(err.message)
    })
    return () => ctrl.abort()
  }, [date, reloads, retries])

  if (!days || !digest) {
    return error ? (
      <State icon={<RotateCw size={40} />} title="Couldn’t load the digest">
        <p>{error}</p>
        <div className="state-actions">
          <button type="button" className="btn" onClick={() => setRetries((n) => n + 1)}>
            Retry
          </button>
        </div>
      </State>
    ) : null
  }

  if (days.days.length === 0) {
    return (
      <State icon={<Coffee size={40} />} title="No digest yet">
        <p>
          Populators send each day’s sections to <code>PUT /api/digests/today/sections/&lt;key&gt;</code>, as{' '}
          <a href="/docs">the API’s reference</a> tells.
        </p>
      </State>
    )
  }

  // Days is latest first.
  const at = days.days.findIndex((d) => d.date === digest.date)
  const newer = at > 0 ? days.days[at - 1].date : at === -1 ? days.days.findLast((d) => d.date > digest.date)?.date : undefined
  const older = at >= 0 ? days.days[at + 1]?.date : days.days.find((d) => d.date < digest.date)?.date
  const waiting = date === undefined && digest.date !== days.today

  return (
    <div className="digest">
      <div className="day-nav">
        <button type="button" className="icon-btn" disabled={!older} aria-label="The day before" onClick={() => older && onOpenDay(older)}>
          <ChevronLeft size={22} />
        </button>
        <div className="day-title">
          <h1>{digest.date === days.today ? 'Today' : formatWeekday(digest.date)}</h1>
          <p>
            {formatLongDate(digest.date)}
            {digest.sections.length > 0 && ` · ${plural(digest.sections.length, 'section')}`}
          </p>
        </div>
        <button
          type="button"
          className="icon-btn"
          disabled={!newer}
          aria-label="The day after"
          onClick={() => newer && onOpenDay(newer === days.today ? undefined : newer)}
        >
          <ChevronRight size={22} />
        </button>
      </div>

      {waiting && (
        <div className="notice" role="status">
          <span>Today’s digest isn’t in yet: this is {formatWeekday(digest.date)}’s.</span>
        </div>
      )}

      {digest.sections.length === 0 ? (
        <State icon={<Inbox size={40} />} title={digest.date === days.today ? 'Today’s digest isn’t in yet' : 'No digest that day'}>
          {days.days.length > 0 && (
            <div className="state-actions">
              <button type="button" className="btn" onClick={() => onOpenDay(days.days[0].date === days.today ? undefined : days.days[0].date)}>
                Open the latest
              </button>
            </div>
          )}
        </State>
      ) : (
        <SectionTabs key={digest.date} digest={digest} />
      )}
    </div>
  )
}

/** The tab the address names (`#reddit`, or `#reddit/3` for its fourth
 *  item, as a search's result opens it), or the first: a day opened without
 *  one, the arrows to the day before or after included. */
function tabOf(digest: Digest): string {
  const key = window.location.hash.slice(1).split('/')[0]
  return digest.sections.some((s) => s.key === key) ? key : digest.sections[0].key
}

/** How far from the window's top a sticky bar's bottom is, once stuck. */
const stuckBottom = (bar: HTMLElement) => parseFloat(getComputedStyle(bar).top) + bar.offsetHeight

/** Where a section starts: the scroll at which the tabs stick under the top
 *  bar, its top just under them. */
function topOf(key: string, nav: HTMLElement | null): number {
  const el = document.getElementById(`section-${key}`)
  if (!nav || !el) return window.scrollY
  return el.getBoundingClientRect().top + window.scrollY - parseFloat(getComputedStyle(el).marginTop) - stuckBottom(nav)
}

/** The day's sections as tabs, one shown at a time. A tab is put in the page
 *  only once opened, so that the others' images and videos don't load; it
 *  then stays, hidden, so that coming back finds it as it was left. */
function SectionTabs({ digest }: { digest: Digest }) {
  const [current, setCurrent] = useState(() => tabOf(digest))
  const [opened, setOpened] = useState(() => new Set([current]))
  // The item a search's result opens, as the address named it at first.
  const [found] = useState(addressedItem)
  // Where each tab left the window, to come back to it.
  const scrolls = useRef(new Map<string, number>())
  const nav = useRef<HTMLDivElement>(null)

  // A reload may have taken the section shown away.
  const shown = digest.sections.some((s) => s.key === current) ? current : digest.sections[0].key
  const at = digest.sections.findIndex((s) => s.key === shown)
  const next = digest.sections[at + 1]
  const tabbed = digest.sections.length > 1

  const open = (key: string, atTop = false) => {
    if (key === shown) {
      window.scrollTo({ top: Math.min(window.scrollY, topOf(shown, nav.current)), behavior: 'smooth' })
      return
    }
    scrolls.current.set(shown, window.scrollY)
    if (atTop) scrolls.current.delete(key)
    pauseVideos()
    // Replaced, not pushed: Back leaves the day rather than walking its tabs.
    history.replaceState(null, '', `#${key}`)
    setOpened((o) => (o.has(key) ? o : new Set(o).add(key)))
    setCurrent(key)
  }

  // Before it is painted: back where the tab was left, or at its top when
  // the page is scrolled past it.
  useLayoutEffect(() => {
    const y = scrolls.current.get(shown)
    window.scrollTo(0, y ?? Math.min(window.scrollY, topOf(shown, nav.current)))
  }, [shown])

  // The item the address names (`#reddit/3`), as a search's result opens
  // the day: brought under the tabs, and marked a moment. The address then
  // names the tab only, so that it happens once.
  useEffect(() => {
    const [key, item] = window.location.hash.slice(1).split('/')
    if (key !== shown || item === undefined) return
    history.replaceState(null, '', `#${key}`)
    const el = document.getElementById(itemId(key, Number(item)))
    const bar = nav.current ?? document.querySelector<HTMLElement>('.topbar')
    if (!el) return
    window.scrollTo(0, el.getBoundingClientRect().top + window.scrollY - (bar ? stuckBottom(bar) : 0) - 12)
    el.classList.add('found')
    const timer = setTimeout(() => el.classList.remove('found'), 2500)
    return () => clearTimeout(timer)
  }, [shown])

  // Keeps the tab shown in view, without scrolling the page.
  useEffect(() => {
    const el = nav.current?.querySelector<HTMLElement>('[aria-selected="true"]')
    if (nav.current && el) nav.current.scrollTo({ left: el.offsetLeft - (nav.current.clientWidth - el.offsetWidth) / 2, behavior: 'smooth' })
  }, [shown])

  return (
    <>
      {tabbed && (
        <div className="section-nav" role="tablist" aria-label="Sections" ref={nav}>
          {digest.sections.map((s) => (
            <button key={s.key} type="button" role="tab" id={`tab-${s.key}`} aria-selected={s.key === shown} onClick={() => open(s.key)}>
              {s.title}
            </button>
          ))}
        </div>
      )}
      {digest.sections.map(
        (s) => (s.key === shown || opened.has(s.key)) && <SectionView key={s.key} section={s} date={digest.date} tabbed={tabbed} hidden={s.key !== shown} found={found} />,
      )}
      {next && (
        <button type="button" className="btn section-next" onClick={() => open(next.key, true)}>
          Next: {next.title}
          <ArrowRight size={16} aria-hidden />
        </button>
      )}
    </>
  )
}
