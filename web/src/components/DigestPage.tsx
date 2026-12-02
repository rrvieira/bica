import { ChevronLeft, ChevronRight, Coffee, Inbox, RotateCw } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { fetchDays, fetchDigest, type Days, type Digest } from '../api'
import { formatLongDate, formatWeekday, plural } from '../format'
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
        <>
          <SectionNav digest={digest} />
          {digest.sections.map((s) => (
            <SectionView key={`${digest.date}/${s.key}`} section={s} />
          ))}
        </>
      )}
    </div>
  )
}

/** The sections' titles, which scroll to them, the one read marked. */
function SectionNav({ digest }: { digest: Digest }) {
  const [current, setCurrent] = useState(digest.sections[0]?.key)
  const nav = useRef<HTMLElement>(null)

  // The current section is the last one whose top went under the titles:
  // a few sections, measured on each scroll.
  useEffect(() => {
    const update = () => {
      const line = (nav.current?.getBoundingClientRect().bottom ?? 0) + 24
      let at = digest.sections[0]?.key
      for (const s of digest.sections) {
        const el = document.getElementById(`section-${s.key}`)
        if (el && el.getBoundingClientRect().top <= line) at = s.key
      }
      setCurrent(at)
    }
    update()
    window.addEventListener('scroll', update, { passive: true })
    return () => window.removeEventListener('scroll', update)
  }, [digest])

  // Keeps the current title in view, without scrolling the page.
  useEffect(() => {
    const el = nav.current?.querySelector<HTMLElement>('[aria-current="true"]')
    if (nav.current && el) nav.current.scrollTo({ left: el.offsetLeft - (nav.current.clientWidth - el.offsetWidth) / 2, behavior: 'smooth' })
  }, [current])

  if (digest.sections.length < 2) return null
  return (
    <nav className="section-nav" ref={nav} aria-label="Sections">
      {digest.sections.map((s) => (
        <a
          key={s.key}
          href={`#section-${s.key}`}
          aria-current={s.key === current ? 'true' : undefined}
          onClick={(ev) => {
            ev.preventDefault()
            document.getElementById(`section-${s.key}`)?.scrollIntoView({ behavior: 'smooth' })
            setCurrent(s.key)
          }}
        >
          {s.title}
        </a>
      ))}
    </nav>
  )
}
