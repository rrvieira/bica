import { CalendarDays, ChevronRight } from 'lucide-react'
import { useEffect, useState, type MouseEvent } from 'react'
import { fetchDays, type Days } from '../api'
import { formatMonth, formatShortDay, plural } from '../format'
import { SearchBox, SearchResults } from './Search'
import { State } from './State'

interface Props {
  reloads: number
  /** Opens a day, at hash if given: a section's item. */
  onOpenDay: (date: string | undefined, ev: MouseEvent, hash?: string) => void
}

/** The days kept, by month, latest first, and a search of them all, whose
 *  results take their place while it has words. */
export function ArchivePage({ reloads, onOpenDay }: Props) {
  const [days, setDays] = useState<Days | null>(null)
  const [error, setError] = useState<string | null>(null)
  // In the address too, for Back to come back to the results.
  const [query, setQuery] = useState(() => new URLSearchParams(window.location.search).get('q') ?? '')
  const changeQuery = (q: string) => {
    setQuery(q)
    history.replaceState(null, '', q.trim() ? `/archive?${new URLSearchParams({ q })}` : '/archive')
  }

  useEffect(() => {
    const ctrl = new AbortController()
    fetchDays(ctrl.signal)
      .then((d) => {
        setDays(d)
        setError(null)
      })
      .catch((err: Error) => {
        if (!ctrl.signal.aborted) setError(err.message)
      })
    return () => ctrl.abort()
  }, [reloads])

  if (!days) return error ? <State icon={<CalendarDays size={40} />} title="Couldn’t load the days">{error}</State> : null
  if (days.days.length === 0) {
    return (
      <State icon={<CalendarDays size={40} />} title="No digest yet">
        <p>Days show up here once their first section arrives.</p>
      </State>
    )
  }

  const months: { month: string; days: Days['days'] }[] = []
  for (const d of days.days) {
    const month = formatMonth(d.date)
    if (months[months.length - 1]?.month !== month) months.push({ month, days: [] })
    months[months.length - 1].days.push(d)
  }

  return (
    <div className="archive">
      <SearchBox value={query} onChange={changeQuery} />
      {query.trim() ? (
        <SearchResults query={query} today={days.today} onOpenDay={onOpenDay} />
      ) : (
        months.map((m) => (
        <section key={m.month} className="archive-month">
          <h2>{m.month}</h2>
          <ul>
            {m.days.map((d) => {
              const items = d.sections.reduce((n, s) => n + s.items, 0)
              return (
                <li key={d.date}>
                  <a href={`/${d.date}`} onClick={(ev) => onOpenDay(d.date === days.today ? undefined : d.date, ev)}>
                    <span className="archive-day">{d.date === days.today ? 'Today' : formatShortDay(d.date)}</span>
                    <span className="archive-sections">{d.sections.map((s) => s.title).join(' · ')}</span>
                    <span className="archive-count">{plural(items, 'item')}</span>
                    <ChevronRight size={18} aria-hidden />
                  </a>
                </li>
              )
            })}
          </ul>
        </section>
        ))
      )}
    </div>
  )
}
