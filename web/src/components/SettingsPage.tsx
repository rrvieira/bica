import { CircleAlert } from 'lucide-react'
import { useEffect, useState, type FormEvent } from 'react'
import { ApiError, fetchDays, fetchSettings, fetchStatus, saveSettings, type Days, type Problems, type Status } from '../api'
import { formatBytes, formatLongDate, plural } from '../format'
import { TextField } from './fields'
import { State } from './State'

interface Props {
  onSaved: () => void
  /** Called with whether there are changes not saved yet. */
  onDirtyChange: (dirty: boolean) => void
}

/** How long digests are kept, and how much they take. */
export function SettingsPage({ onSaved, onDirtyChange }: Props) {
  const [saved, setSaved] = useState<number | null>(null)
  const [draft, setDraft] = useState('')
  const [status, setStatus] = useState<Status | null>(null)
  const [days, setDays] = useState<Days | null>(null)
  const [problems, setProblems] = useState<Problems>({})
  const [loadError, setLoadError] = useState<string | null>(null)
  const [loads, setLoads] = useState(0)
  const [saving, setSaving] = useState(false)
  const [saveError, setSaveError] = useState<string | null>(null)

  useEffect(() => {
    const ctrl = new AbortController()
    Promise.all([fetchSettings(ctrl.signal), fetchStatus(ctrl.signal), fetchDays(ctrl.signal)])
      .then(([s, st, d]) => {
        setSaved(s.retentionDays)
        setDraft(String(s.retentionDays))
        setStatus(st)
        setDays(d)
        setLoadError(null)
      })
      .catch((err: Error) => {
        if (!ctrl.signal.aborted) setLoadError(err.message)
      })
    return () => ctrl.abort()
  }, [loads])

  const dirty = saved !== null && draft.trim() !== String(saved)
  useEffect(() => onDirtyChange(dirty), [dirty, onDirtyChange])
  useEffect(() => () => onDirtyChange(false), [onDirtyChange])

  if (saved === null || !status || !days) {
    return loadError ? (
      <State icon={<CircleAlert size={40} />} title="Couldn’t load the settings">
        <p>{loadError}</p>
        <div className="state-actions">
          <button type="button" className="btn" onClick={() => setLoads((n) => n + 1)}>
            Retry
          </button>
        </div>
      </State>
    ) : null
  }

  const save = async (ev: FormEvent) => {
    ev.preventDefault()
    setSaveError(null)
    const value = draft.trim()
    if (!/^\d+$/.test(value)) {
      setProblems({ retentionDays: 'Enter a whole number' })
      return
    }
    const retentionDays = Number(value)
    if (retentionDays > 0) {
      // Keeping fewer days deletes the others right away: say how many.
      const keepFrom = addDays(days.today, -(retentionDays - 1))
      const doomed = days.days.filter((d) => d.date < keepFrom)
      if (doomed.length > 0 && !window.confirm(`This deletes the digests of ${plural(doomed.length, 'day')}, from before ${formatLongDate(keepFrom)}, and their images and videos. Go on?`)) {
        return
      }
    }
    setSaving(true)
    try {
      const s = await saveSettings({ retentionDays })
      setSaved(s.retentionDays)
      setDraft(String(s.retentionDays))
      setProblems({})
      onSaved()
      setLoads((n) => n + 1)
    } catch (err) {
      const e = err as ApiError
      if (e.problems) setProblems(e.problems)
      else setSaveError(`Couldn’t save: ${e.message}`)
    } finally {
      setSaving(false)
    }
  }

  return (
    <form className="settings" onSubmit={save} noValidate>
      <section className="settings-section" aria-labelledby="settings-history">
        <h2 id="settings-history">History</h2>
        <p className="section-hint">
          {status.days === 0
            ? 'No digest is kept yet.'
            : `${plural(status.days, 'day')} kept, since ${formatLongDate(status.oldest!)}: ${plural(status.media.files, 'image or video', 'images and videos')}, ${formatBytes(status.media.bytes)}.`}
        </p>
        <TextField
          className="narrow"
          label="Days to keep"
          inputMode="numeric"
          value={draft}
          onChange={(v) => {
            setDraft(v)
            setProblems({})
          }}
          problem={problems.retentionDays}
          hint="Today’s included. Older digests are deleted, with their images and videos. 0 keeps them all."
        />
      </section>

      <section className="settings-section" aria-labelledby="settings-api">
        <h2 id="settings-api">Populators</h2>
        <p className="section-hint">
          They send each section with <code>PUT /api/digests/&lt;date&gt;/sections/&lt;key&gt;</code>, the date as YYYY-MM-DD or <code>today</code>.
          The <a href="/docs">API’s reference</a> tells the rest, and{' '}
          <a href="/api/openapi.json" target="_blank" rel="noreferrer">
            openapi.json
          </a>{' '}
          describes it to programs.
        </p>
      </section>

      <div className="form-actions">
        {saveError && <span className="form-error">{saveError}</span>}
        <button type="submit" className="btn primary" disabled={!dirty || saving}>
          {saving ? 'Saving…' : 'Save'}
        </button>
      </div>
    </form>
  )
}

/** The day n days after date, YYYY-MM-DD. */
function addDays(date: string, n: number): string {
  const d = new Date(`${date}T00:00:00Z`)
  d.setUTCDate(d.getUTCDate() + n)
  return d.toISOString().slice(0, 10)
}
