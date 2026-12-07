import { LoaderCircle, MessageSquare, Search as SearchIcon, X } from 'lucide-react'
import { useEffect, useLayoutEffect, useRef, useState, type MouseEvent } from 'react'
import { search, type Fragment, type SearchResult, type SearchResults as SearchResultsResponse } from '../api'
import { formatShortDate, plural } from '../format'
import { itemHash } from '../items'

/** How many results come at a time. */
const PAGE = 50
/** How long typing pauses before the search goes. */
const DEBOUNCE_MS = 250
/** Where the results were left for a result opened: Back comes to them. */
const LEFT_KEY = 'bica.search'

/** Whether q has a word to look for: the API refuses it otherwise. */
const hasWords = (q: string) => /[\p{L}\p{N}]/u.test(q)

/** The box the archive searches every day from. */
export function SearchBox({ value, onChange }: { value: string; onChange: (q: string) => void }) {
  const input = useRef<HTMLInputElement>(null)
  return (
    <form
      className="search-box"
      role="search"
      onSubmit={(ev) => {
        // On a phone, Search closes the keyboard: the results are there.
        ev.preventDefault()
        input.current?.blur()
      }}
    >
      <SearchIcon size={18} aria-hidden />
      <input
        ref={input}
        type="search"
        enterKeyHint="search"
        placeholder="Search every day…"
        aria-label="Search every day"
        value={value}
        onChange={(ev) => onChange(ev.target.value)}
      />
      {value && (
        <button type="button" className="icon-btn" aria-label="Clear" onClick={() => onChange('')}>
          <X size={16} />
        </button>
      )}
    </form>
  )
}

interface Left {
  q: string
  shown: number
  y: number
}

function readLeft(q: string): Left | null {
  try {
    const left = JSON.parse(sessionStorage.getItem(LEFT_KEY) ?? 'null') as Left | null
    return left?.q === q ? left : null
  } catch {
    return null
  }
}

function keepLeft(left: Left | null) {
  try {
    if (left) sessionStorage.setItem(LEFT_KEY, JSON.stringify(left))
    else sessionStorage.removeItem(LEFT_KEY)
  } catch {
    // Without storage, Back finds the results at their top.
  }
}

interface Found {
  q: string
  total: number
  results: SearchResult[]
}

interface ResultsProps {
  query: string
  today: string
  onOpenDay: (date: string | undefined, ev: MouseEvent, hash?: string) => void
}

/** The items of every day that have the words of query, newest first. */
export function SearchResults({ query, today, onOpenDay }: ResultsProps) {
  const q = query.trim()
  const [found, setFound] = useState<Found | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)
  // Where the results were left, when coming Back to them.
  const back = useRef(readLeft(q))

  useEffect(() => {
    if (!hasWords(q)) return
    const ctrl = new AbortController()
    const left = back.current?.q === q ? back.current : null
    const timer = setTimeout(
      () => {
        setLoading(true)
        firstResults(q, Math.max(left?.shown ?? 0, PAGE), ctrl.signal)
          .then((r) => {
            setFound({ q, ...r })
            setError(null)
            setLoading(false)
          })
          .catch((err: Error) => {
            if (ctrl.signal.aborted) return
            setError(err.message)
            setLoading(false)
          })
      },
      left ? 0 : DEBOUNCE_MS,
    )
    return () => {
      clearTimeout(timer)
      ctrl.abort()
    }
  }, [q])

  // Back where the results were left, once they are in.
  useLayoutEffect(() => {
    const left = back.current
    if (!left || found?.q !== left.q) return
    back.current = null
    keepLeft(null)
    window.scrollTo(0, left.y)
  }, [found])

  const more = () => {
    if (!found) return
    setLoading(true)
    search(found.q, found.results.length, PAGE)
      .then((r) => {
        setFound((f) => (f && f.q === found.q ? { ...f, total: r.total, results: [...f.results, ...r.results] } : f))
        setLoading(false)
      })
      .catch((err: Error) => {
        setError(err.message)
        setLoading(false)
      })
  }

  if (!hasWords(q)) return <p className="search-note">Type a word to look for.</p>
  if (error && !found) return <p className="search-note">Couldn’t search: {error}</p>
  if (!found) return <p className="search-note">Searching…</p>

  const open = (r: SearchResult, ev: MouseEvent) => {
    keepLeft({ q: found.q, shown: found.results.length, y: window.scrollY })
    onOpenDay(r.date === today ? undefined : r.date, ev, itemHash(r.section, r.item, r.inComments))
  }

  return (
    <div className={`search-results${loading ? ' loading' : ''}`} aria-busy={loading}>
      <p className="search-note" role="status">
        {found.total === 0 ? `Nothing found for “${found.q}”.` : plural(found.total, 'result')}
      </p>
      {found.results.length > 0 && (
        <ul>
          {found.results.map((r) => (
            <li key={`${r.date}/${r.section}/${r.item}`}>
              <a href={`/${r.date}${itemHash(r.section, r.item, r.inComments)}`} onClick={(ev) => open(r, ev)}>
                <span className="result-meta">
                  {[r.date === today ? 'Today' : formatShortDate(r.date, today), r.sectionTitle, r.source].join(' · ')}
                </span>
                {r.title.length > 0 && (
                  <span className="result-title">
                    <Marked text={r.title} />
                  </span>
                )}
                {r.excerpt.length > 0 && (
                  <span className="result-excerpt">
                    {r.inComments && (
                      <span className="result-where">
                        <MessageSquare size={13} aria-hidden /> In the comments:{' '}
                      </span>
                    )}
                    <Marked text={r.excerpt} />
                  </span>
                )}
              </a>
            </li>
          ))}
        </ul>
      )}
      {error && <p className="search-note">Couldn’t search: {error}</p>}
      {found.results.length < found.total && (
        <button type="button" className="btn search-more" disabled={loading} onClick={more}>
          {loading && <LoaderCircle size={16} className="spin" aria-hidden />}
          More
        </button>
      )}
    </div>
  )
}

/** The API's most results at a time. */
const MAX_PAGE = 100

/** The first n results of q, or all of them when fewer, asked for a page of
 *  at most MAX_PAGE at a time: as many as were shown when a result was
 *  opened, More pressed any number of times. */
async function firstResults(q: string, n: number, signal: AbortSignal): Promise<SearchResultsResponse> {
  let got = await search(q, 0, Math.min(n, MAX_PAGE), signal)
  while (got.results.length < Math.min(n, got.total)) {
    const next = await search(q, got.results.length, Math.min(n - got.results.length, MAX_PAGE), signal)
    if (next.results.length === 0) break
    got = { total: next.total, results: [...got.results, ...next.results] }
  }
  return got
}

/** A text with the words found marked. */
function Marked({ text }: { text: Fragment[] }) {
  return text.map((f, i) => (f.match ? <mark key={i}>{f.text}</mark> : f.text))
}
