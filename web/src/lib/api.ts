import type { CharacterDetail, Dashboard, Mode, Queue, Reference, ReviewEvent, ReviewResult, Settings, Stats } from './types'

/** The server answered with an error. */
export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
  ) {
    super(message)
  }
}

/** The server could not be reached. */
export class OfflineError extends Error {
  constructor() {
    super('The server cannot be reached.')
  }
}

type Listener = { online: (online: boolean) => void; unauthenticated: () => void }
let listener: Listener | undefined
/** Lets the app state react to connectivity and expired sessions. */
export function listen(l: Listener): void {
  listener = l
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  let response: Response
  try {
    const init: RequestInit = { method, cache: 'no-store', signal: AbortSignal.timeout(15_000) }
    if (body !== undefined) {
      init.headers = { 'Content-Type': 'application/json' }
      init.body = JSON.stringify(body)
    }
    response = await fetch(path, init)
  } catch {
    listener?.online(false)
    throw new OfflineError()
  }
  // A reverse proxy answering for a stopped server is "offline" too.
  if (response.status === 502 || response.status === 503 || response.status === 504) {
    listener?.online(false)
    throw new OfflineError()
  }
  listener?.online(true)
  if (response.status === 204) return undefined as T
  const json = await response.json().catch(() => undefined)
  if (!response.ok) {
    const error = json?.error ?? {}
    if (response.status === 401 && error.code === 'unauthenticated') listener?.unauthenticated()
    throw new ApiError(response.status, error.code ?? 'unknown', error.message ?? `The server answered ${response.status}.`)
  }
  return json as T
}

export const api = {
  health: () => request<{ status: string }>('GET', '/api/health'),
  session: () => request<{ authenticated: boolean; version: string }>('GET', '/api/session'),
  login: (password: string) => request<{ authenticated: boolean; version: string }>('POST', '/api/login', { password }),
  logout: () => request<void>('POST', '/api/logout', {}),
  dashboard: () => request<Dashboard>('GET', '/api/dashboard'),
  reference: () => request<Reference>('GET', '/api/kana'),
  character: (id: string) => request<CharacterDetail>('GET', `/api/kana/${encodeURIComponent(id)}`),
  queue: (mode: Mode, extra = 0) => request<Queue>('GET', `/api/queue?mode=${mode}&extra=${extra}`),
  reviews: (events: ReviewEvent[]) => request<{ results: ReviewResult[] }>('POST', '/api/reviews', { events }),
  stats: (days: number) => request<Stats>('GET', `/api/stats?days=${days}`),
  settings: () => request<Settings>('GET', '/api/settings'),
  saveSettings: (changes: Partial<Settings>) => request<Settings>('PATCH', '/api/settings', changes),
}
