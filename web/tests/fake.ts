import { vi } from 'vitest'
import type { Card, Plan, ReviewEvent, ReviewResult, Settings, Track } from '../src/lib/types'

export const settings: Settings = {
  newPerDay: 5,
  newListeningPerDay: 5,
  sessionSize: 30,
  desiredRetention: 0.9,
  newOrder: 'hiragana-first',
  defaultMode: 'mixed',
  timezone: 'Asia/Taipei',
  autoAdvance: false,
  autoPlay: true,
  voice: 'clear',
  kanaFont: 'textbook',
  theme: 'system',
}

export function card(track: Track, kanaId: string, changes: Partial<Card> = {}): Card {
  return {
    id: `${track}:${kanaId}`,
    track,
    kanaId,
    status: 'due',
    slippery: false,
    state: 'review',
    recall: 0.85,
    stability: 10,
    difficulty: 5,
    remainingSteps: 0,
    reviews: 4,
    successes: 3,
    lapses: 1,
    lastReviewAt: '2026-12-08T04:00:00Z',
    dueAt: '2026-12-18T04:00:00Z',
    version: 4,
    ...changes,
  }
}

export const newCard = (track: Track, kanaId: string) =>
  card(track, kanaId, { status: 'new', state: 'new', recall: null, stability: 0, reviews: 0, successes: 0, lapses: 0, lastReviewAt: null, dueAt: null, version: 0 })

export const plan = (due = 0, fresh = 0): Plan => ({ due, new: fresh, newHeld: 0, newBeyondLimit: 0, estimateSeconds: (due + fresh) * 8 })

type Handler = (body: never, url: URL) => unknown
export interface FakeServer {
  routes: Record<string, Handler>
  offline: boolean
  /** Every review event received, in order. */
  received: ReviewEvent[]
  requests: string[]
}

/** Replaces fetch with a small scripted server. Throw a Response to fail. */
export function fakeServer(routes: Record<string, Handler> = {}): FakeServer {
  const server: FakeServer = {
    offline: false,
    received: [],
    requests: [],
    routes: {
      'GET /api/health': () => ({ status: 'ok' }),
      'GET /api/session': () => ({ authenticated: true, version: 'test' }),
      'GET /api/settings': () => settings,
      'PATCH /api/settings': (body: Partial<Settings>) => ({ ...settings, ...body }),
      'POST /api/logout': () => undefined,
      'POST /api/reviews': ({ events }: { events: ReviewEvent[] }) => {
        server.received.push(...events)
        return { results: events.map((e): ReviewResult => ({ id: e.id, outcome: 'applied', duplicate: false, correct: true, card: null })) }
      },
      ...routes,
    } as Record<string, Handler>,
  }
  vi.stubGlobal('fetch', async (path: string, init: RequestInit = {}) => {
    const url = new URL(path, 'http://localhost')
    const key = `${init.method ?? 'GET'} ${url.pathname}`
    server.requests.push(key)
    if (server.offline) throw new TypeError('Failed to fetch')
    if (url.pathname.startsWith('/audio/')) return new Response(new Uint8Array([url.pathname.split('/').at(-1)!.charCodeAt(0)]))
    const handler = server.routes[key]
    if (!handler) return Response.json({ error: { code: 'not_found', message: `no fake for ${key}` } }, { status: 404 })
    try {
      const result = await handler((init.body ? JSON.parse(String(init.body)) : undefined) as never, url)
      return result === undefined ? new Response(null, { status: 204 }) : Response.json(result)
    } catch (e) {
      if (e instanceof Response) return e
      throw e
    }
  })
  return server
}

export const failure = (status: number, code: string, message: string) => Response.json({ error: { code, message } }, { status })
