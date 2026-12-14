const dayMonth = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'short' })
const dayMonthYear = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'short', year: 'numeric' })
const timeOfDay = new Intl.DateTimeFormat('en-GB', { hour: '2-digit', minute: '2-digit' })
const weekday = new Intl.DateTimeFormat('en-GB', { weekday: 'long', timeZone: 'UTC' })
const longDate = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' })
const shortDay = new Intl.DateTimeFormat('en-GB', { weekday: 'short', day: 'numeric', timeZone: 'UTC' })
const monthYear = new Intl.DateTimeFormat('en-GB', { month: 'long', year: 'numeric', timeZone: 'UTC' })
const shortDate = new Intl.DateTimeFormat('en-GB', { weekday: 'short', day: 'numeric', month: 'short', timeZone: 'UTC' })
const shortDateYear = new Intl.DateTimeFormat('en-GB', { weekday: 'short', day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' })

/** The day YYYY-MM-DD is, at midnight UTC: days are formatted in UTC. */
const day = (date: string) => new Date(`${date}T00:00:00Z`)

/** "Wednesday". */
export const formatWeekday = (date: string) => weekday.format(day(date))

/** "2 December 2026". */
export const formatLongDate = (date: string) => longDate.format(day(date))

/** "Wed 2". */
export const formatShortDay = (date: string) => shortDay.format(day(date))

/** "Wed 2 Dec", or "Wed 2 Dec 2025" when not of the year of today, also
 *  YYYY-MM-DD. */
export const formatShortDate = (date: string, today: string) =>
  (date.slice(0, 4) === today.slice(0, 4) ? shortDate : shortDateYear).format(day(date))

/** "December 2026". */
export const formatMonth = (date: string) => monthYear.format(day(date))

/** "06:42". */
export const formatTime = (iso: string) => timeOfDay.format(new Date(iso))

const localWeekday = new Intl.DateTimeFormat('en-GB', { weekday: 'short' })

/** The day YYYY-MM-DD a time is, where the page is read. */
function localDay(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

/** A game's kick-off: "20:15", or "Thu 00:30" when not on the digest's day,
 *  YYYY-MM-DD. */
export function formatKickoff(iso: string, date: string): string {
  const d = new Date(iso)
  return localDay(d) === date ? formatTime(iso) : `${localWeekday.format(d)} ${formatTime(iso)}`
}

/** Each player's goals together, one player a line, in the order scored:
 *  ["Victor Froholdt 39’, 48’ (pen)", "Samu 90+2’"]. A player's minutes are
 *  joined by no-break spaces, so that a narrow line breaks before them, not
 *  between them. */
export function formatGoals(goals: { player: string; minute: number; addedTime?: number; kind?: 'goal' | 'penalty' | 'ownGoal' }[]): string[] {
  const byPlayer = new Map<string, string[]>()
  for (const g of goals) {
    const mark = g.kind === 'penalty' ? '\u00a0(pen)' : g.kind === 'ownGoal' ? '\u00a0(og)' : ''
    const minute = `${g.minute}${g.addedTime ? `+${g.addedTime}` : ''}’${mark}`
    byPlayer.set(g.player, [...(byPlayer.get(g.player) ?? []), minute])
  }
  return [...byPlayer].map(([player, minutes]) => `${player} ${minutes.join(',\u00a0')}`)
}

/** "1st", "2nd", "11th", "23rd". */
export function ordinal(n: number): string {
  const teen = n % 100 >= 11 && n % 100 <= 13
  const suffix = teen ? 'th' : (['th', 'st', 'nd', 'rd'][n % 10] ?? 'th')
  return `${n}${suffix}`
}

/** "2 Dec", or "2 Dec 2025" when not this year. */
function formatDate(date: Date): string {
  return (date.getFullYear() === new Date().getFullYear() ? dayMonth : dayMonthYear).format(date)
}

function minutesAgo(iso: string): number {
  return Math.max(0, Math.floor((Date.now() - new Date(iso).getTime()) / 60_000))
}

/** As X tells when: "now", "5m", "3h", or "2 Dec". */
export function xAgo(iso: string): string {
  const m = minutesAgo(iso)
  if (m < 1) return 'now'
  if (m < 60) return `${m}m`
  if (m < 24 * 60) return `${Math.floor(m / 60)}h`
  return formatDate(new Date(iso))
}

/** As Reddit tells when: "just now", "5 min. ago", "11 hr. ago", "2 days
 *  ago", "3 mo. ago", "1 yr. ago". */
export function redditAgo(iso: string): string {
  const m = minutesAgo(iso)
  if (m < 1) return 'just now'
  if (m < 60) return `${m} min. ago`
  if (m < 24 * 60) return `${Math.floor(m / 60)} hr. ago`
  const days = Math.floor(m / (24 * 60))
  if (days < 30) return days === 1 ? '1 day ago' : `${days} days ago`
  if (days < 365) return `${Math.floor(days / 30)} mo. ago`
  return `${Math.floor(days / 365)} yr. ago`
}

/** As Instagram tells when: "5m", "3h", "2d", "4w", or "2 Dec". */
export function instagramAgo(iso: string): string {
  const m = minutesAgo(iso)
  if (m < 60) return `${Math.max(1, m)}m`
  if (m < 24 * 60) return `${Math.floor(m / 60)}h`
  const days = Math.floor(m / (24 * 60))
  if (days < 7) return `${days}d`
  if (days < 52 * 7) return `${Math.floor(days / 7)}w`
  return formatDate(new Date(iso))
}

/** "2 hours ago", or "2 Dec at 06:42". */
export function formatAgo(iso: string): string {
  const m = minutesAgo(iso)
  if (m < 1) return 'just now'
  if (m < 60) return plural(m, 'minute') + ' ago'
  if (m < 12 * 60) return plural(Math.floor(m / 60), 'hour') + ' ago'
  return `${formatDate(new Date(iso))} at ${formatTime(iso)}`
}

const compact = new Intl.NumberFormat('en', { notation: 'compact', maximumFractionDigits: 1 })

/** "1.2K", "98K", "1.5M" or "950". */
export const formatCompact = (n: number) => compact.format(n)

/** "1,284". */
export const formatCount = (n: number) => n.toLocaleString('en')

export function plural(count: number, word: string, pluralWord = `${word}s`): string {
  return `${count.toLocaleString('en')} ${count === 1 ? word : pluralWord}`
}

/** "1.2 GB", "340 MB" or "12 KB". */
export function formatBytes(bytes: number): string {
  const units = ['bytes', 'KB', 'MB', 'GB', 'TB']
  let n = bytes
  let i = 0
  while (n >= 1000 && i < units.length - 1) {
    n /= 1000
    i++
  }
  return `${i === 0 ? n : n.toFixed(n < 10 ? 1 : 0)} ${units[i]}`
}

/** The host of an address, without "www.". */
export function domainOf(url: string): string {
  try {
    return new URL(url).hostname.replace(/^www\./, '')
  } catch {
    return url
  }
}

/** An address without its scheme and "www.". */
export function bareURL(url: string): string {
  return url.replace(/^https?:\/\/(www\.)?/, '')
}
