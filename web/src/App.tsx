import { CalendarDays, Coffee, Newspaper, SettingsIcon, X, type LucideIcon } from 'lucide-react'
import { useCallback, useEffect, useRef, useState, type MouseEvent, type ReactNode } from 'react'
import { ArchivePage } from './components/ArchivePage'
import { DigestPage } from './components/DigestPage'
import { DocsPage } from './components/DocsPage'
import { SettingsPage } from './components/SettingsPage'

/** What the browser URL shows: today's digest (/), a day's (/2026-12-02),
 *  the days kept (/archive), the settings (/settings), or the API's
 *  reference (/docs). */
type Route = { page: 'digest'; date?: string } | { page: 'archive' } | { page: 'settings' } | { page: 'docs' }

function readRoute(): Route {
  const path = window.location.pathname.replace(/\/+$/, '') || '/'
  if (path === '/archive') return { page: 'archive' }
  if (path === '/settings') return { page: 'settings' }
  if (path === '/docs') return { page: 'docs' }
  const day = /^\/(\d{4}-\d{2}-\d{2})$/.exec(path)
  return { page: 'digest', date: day?.[1] }
}

function pathOf(route: Route): string {
  if (route.page === 'digest') return route.date ? `/${route.date}` : '/'
  return `/${route.page}`
}

const TABS: { page: 'digest' | 'archive' | 'settings'; path: string; label: string; icon: LucideIcon }[] = [
  { page: 'digest', path: '/', label: 'Today', icon: Newspaper },
  { page: 'archive', path: '/archive', label: 'Archive', icon: CalendarDays },
  { page: 'settings', path: '/settings', label: 'Settings', icon: SettingsIcon },
]

/** The tab a route is under: a past day's digest is the archive's, and the
 *  API's reference, linked from the settings, theirs. */
function tabOf(route: Route): Route['page'] {
  if (route.page === 'digest' && route.date) return 'archive'
  return route.page === 'docs' ? 'settings' : route.page
}

const NOTICE_MS = 6000

/** True for a click the app should handle itself, rather than letting the
 *  browser open the link in a new tab or window. */
const isPlainClick = (ev: MouseEvent) => ev.button === 0 && !ev.metaKey && !ev.ctrlKey && !ev.shiftKey && !ev.altKey

export default function App() {
  const [route, setRoute] = useState(readRoute)
  // Changes whenever the page shown should load again: the digest may
  // have grown while the phone slept.
  const [reloads, setReloads] = useState(0)
  const [notice, setNotice] = useState<string | null>(null)
  const settingsDirty = useRef(false)
  const onSettingsDirty = useCallback((dirty: boolean) => {
    settingsDirty.current = dirty
  }, [])

  /** Opens next, at hash if given: `#reddit/3`, a section's item. */
  const open = useCallback((next: Route, hash = '') => {
    if (next.page !== 'settings' && settingsDirty.current && !window.confirm('Discard the changes to the settings?')) return
    const url = pathOf(next) + hash
    if (window.location.pathname + (hash && window.location.hash) !== url) history.pushState(null, '', url)
    setRoute(next)
    window.scrollTo(0, 0)
  }, [])

  const openDay = useCallback((date: string | undefined, ev?: MouseEvent, hash?: string) => {
    if (ev) {
      if (!isPlainClick(ev)) return
      ev.preventDefault()
    }
    open({ page: 'digest', date }, hash)
  }, [open])

  useEffect(() => {
    const onPopState = () => setRoute(readRoute())
    const onVisible = () => {
      if (document.visibilityState === 'visible') setReloads((n) => n + 1)
    }
    window.addEventListener('popstate', onPopState)
    document.addEventListener('visibilitychange', onVisible)
    return () => {
      window.removeEventListener('popstate', onPopState)
      document.removeEventListener('visibilitychange', onVisible)
    }
  }, [])

  useEffect(() => {
    if (!notice) return
    const timer = setTimeout(() => setNotice(null), NOTICE_MS)
    return () => clearTimeout(timer)
  }, [notice])

  let content: ReactNode
  if (route.page === 'settings') {
    content = <SettingsPage onDirtyChange={onSettingsDirty} onSaved={() => setNotice('Settings saved.')} />
  } else if (route.page === 'docs') {
    content = <DocsPage />
  } else if (route.page === 'archive') {
    content = <ArchivePage reloads={reloads} onOpenDay={openDay} />
  } else {
    content = <DigestPage date={route.date} reloads={reloads} onOpenDay={(d) => openDay(d)} />
  }

  return (
    <div className="app">
      <header className="topbar">
        <a className="brand" href="/" onClick={(ev) => openDay(undefined, ev)}>
          <Coffee size={22} aria-hidden />
          <span>Bica</span>
        </a>
        <nav className="tabs" aria-label="Pages">
          {TABS.map(({ page, path, label, icon: Icon }) => (
            <a
              key={page}
              href={path}
              className="tab"
              aria-current={tabOf(route) === page ? 'page' : undefined}
              onClick={(ev) => {
                if (isPlainClick(ev)) {
                  ev.preventDefault()
                  open({ page })
                }
              }}
            >
              <Icon size={16} aria-hidden />
              <span className="tab-label">{label}</span>
            </a>
          ))}
        </nav>
      </header>

      {notice && (
        <div className="notice floating" role="status">
          <span>{notice}</span>
          <button type="button" className="icon-btn" aria-label="Dismiss" onClick={() => setNotice(null)}>
            <X size={16} />
          </button>
        </div>
      )}

      <main>{content}</main>
    </div>
  )
}
