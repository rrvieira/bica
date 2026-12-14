// The API's types are generated from its contract, api/openapi.json, into
// api.gen.ts: `make generate` after changing it.
import type { Problems as ProblemsResponse } from './api.gen'

export type {
  Account,
  Article,
  Comment,
  Cover,
  Day,
  Fragment,
  Days,
  Digest,
  InstagramPost,
  InstagramStories,
  Item,
  Link,
  Match,
  MatchSide,
  Media,
  Odds,
  QuotedTweet,
  RedditPost,
  SearchResult,
  SearchResults,
  Section,
  Settings,
  Status,
  Story,
  Tweet,
} from './api.gen'

import type { Days, Digest, SearchResults, Settings, Status } from './api.gen'

/** What is missing or invalid, by field. */
export type Problems = ProblemsResponse['problems']

export class ApiError extends Error {
  status: number
  /** What is wrong with what was sent, by field, if that is why. */
  problems?: Problems

  constructor(status: number, message: string, problems?: Problems) {
    super(message)
    this.status = status
    this.problems = problems
  }
}

interface RequestOptions {
  signal?: AbortSignal
  /** Sent as JSON. */
  body?: unknown
}

async function request<T>(method: string, url: string, { signal, body }: RequestOptions = {}): Promise<T> {
  const init: RequestInit = { method, signal }
  if (body !== undefined) {
    init.headers = { 'Content-Type': 'application/json' }
    init.body = JSON.stringify(body)
  }
  const res = await fetch(url, init)
  if (!res.ok) {
    const text = await res.text()
    let message = text.trim() || res.statusText
    let problems: Problems | undefined
    try {
      const data = JSON.parse(text) as { error?: string; problems?: Problems }
      message = data.error ?? message
      problems = data.problems
    } catch {
      // Not a JSON error, e.g. from a proxy: keep the text.
    }
    throw new ApiError(res.status, message, problems)
  }
  return (res.status === 204 ? undefined : await res.json()) as T
}

export const fetchStatus = (signal?: AbortSignal) => request<Status>('GET', '/api/status', { signal })

export const fetchDays = (signal?: AbortSignal) => request<Days>('GET', '/api/digests', { signal })

/** A day's digest, with no sections before any arrives. */
export const fetchDigest = (date: string, signal?: AbortSignal) =>
  request<Digest>('GET', `/api/digests/${encodeURIComponent(date)}`, { signal })

/** The items of the days kept that have the words of q, newest first. */
export const search = (q: string, offset: number, limit: number, signal?: AbortSignal) =>
  request<SearchResults>('GET', `/api/search?${new URLSearchParams({ q, offset: String(offset), limit: String(limit) })}`, { signal })

export const fetchSettings = (signal?: AbortSignal) => request<Settings>('GET', '/api/settings', { signal })

/** Saves the settings. Fails with problems when some are invalid. */
export const saveSettings = (settings: Settings) => request<Settings>('PUT', '/api/settings', { body: settings })
