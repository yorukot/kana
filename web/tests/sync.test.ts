import { beforeEach, expect, test, vi } from 'vitest'
import { clear, kv, outbox } from '../src/lib/db'
import { answered, start, type SessionData } from '../src/lib/session'
import { loadPack, savePack, sync } from '../src/lib/sync.svelte'
import type { Queue, ReviewEvent, ReviewResult } from '../src/lib/types'
import { card, failure, fakeServer, plan } from './fake'

const event = (id: string, changes: Partial<ReviewEvent> = {}): ReviewEvent => ({
  id: `event-${id}-000000`,
  cardId: 'hiragana:a',
  baseVersion: 4,
  answer: 'a',
  responseMs: 900,
  reviewedAt: '2026-12-18T04:00:00Z',
  ...changes,
})

beforeEach(async () => {
  await clear()
  sync.reset()
  vi.spyOn(console, 'error').mockImplementation(() => {})
})

test('keeps answers while offline and sends them in order later', async () => {
  const server = fakeServer()
  server.offline = true
  await sync.add(event('1'), false)
  await sync.add(event('2'), false)
  await sync.flush()
  expect(sync.pending).toBe(2)
  expect(server.received).toHaveLength(0)

  server.offline = false
  await sync.flush()
  expect(server.received.map((e) => e.id)).toEqual([event('1').id, event('2').id])
  expect(sync.pending).toBe(0)
  expect(await outbox.all()).toHaveLength(0)
})

test('holds an answer until its ease is final, but stores it at once', async () => {
  const server = fakeServer()
  await sync.add(event('1'), true)
  await sync.flush()
  expect(server.received).toHaveLength(0)
  expect(await outbox.all()).toHaveLength(1) // survives closing the page

  await sync.release(event('1').id, 'hard')
  await sync.flush()
  expect(server.received).toMatchObject([{ id: event('1').id, ease: 'hard' }])
})

test('keeps answers when the login has expired', async () => {
  const server = fakeServer({
    'POST /api/reviews': () => {
      throw failure(401, 'unauthenticated', 'Please log in.')
    },
  })
  await sync.add(event('1'), false)
  await sync.flush()
  expect(sync.pending).toBe(1)

  server.routes['POST /api/reviews'] = fakeServer().routes['POST /api/reviews']!
  await sync.flush()
  expect(sync.pending).toBe(0)
})

test('keeps refused answers for the learner to see instead of dropping them', async () => {
  fakeServer({
    'POST /api/reviews': ({ events }: { events: ReviewEvent[] }) => ({
      results: events.map((e): ReviewResult => ({ id: e.id, outcome: e.cardId === 'hiragana:a' ? 'applied' : 'rejected', reason: 'unknown card', duplicate: false, correct: false, card: null })),
    }),
  })
  await sync.add(event('1', { cardId: 'hiragana:zz' }), true)
  await sync.add(event('2'), true)
  await sync.release(event('1').id, undefined)
  await sync.release(event('2').id, undefined)
  await sync.flush()
  expect(sync.pending).toBe(0)
  expect(sync.rejected).toMatchObject([{ rejected: 'unknown card', event: { cardId: 'hiragana:zz' } }])

  await sync.dismissRejected()
  expect(await outbox.all()).toHaveLength(0)
})

test('reports answers that a newer review replaced, once', async () => {
  const result = (duplicate: boolean) => ({
    'POST /api/reviews': ({ events }: { events: ReviewEvent[] }) => ({
      results: events.map((e): ReviewResult => ({ id: e.id, outcome: 'superseded', duplicate, correct: true, card: card('hiragana', 'a', { version: 9 }) })),
    }),
  })
  fakeServer(result(false))
  await sync.add(event('1'), false)
  await sync.flush()
  expect(sync.superseded).toBe(1)
  fakeServer(result(true))
  await sync.add(event('2'), false)
  await sync.flush()
  expect(sync.superseded).toBe(1)
})

test('tells the session how many answers about a card are still unsent', async () => {
  fakeServer({
    'POST /api/reviews': ({ events }: { events: ReviewEvent[] }) => ({
      results: events.map((e): ReviewResult => ({ id: e.id, outcome: 'applied', duplicate: false, correct: true, card: card('hiragana', 'a', { version: 5 }) })),
    }),
  })
  const seen: [number, number][] = []
  sync.onresult = (c, pending) => seen.push([c.version, pending])
  await sync.add(event('1'), false)
  await sync.add(event('2'), true) // answered while the first was being sent
  await sync.flush()
  expect(seen.at(-1)).toEqual([5, 1])
  sync.onresult = undefined
})

test('does not offer an answered card again from a downloaded session', async () => {
  fakeServer().offline = true
  const pack: Queue = { mode: 'mixed', generatedAt: '2026-12-18T04:00:00Z', cards: [card('hiragana', 'a'), card('hiragana', 'i')], plan: plan(2) }
  await savePack(pack)
  await sync.add(event('1'), false)
  expect((await loadPack('mixed'))!.cards.map((c) => c.kanaId)).toEqual(['i'])
})

test('stores an answer and the session it belongs to together', async () => {
  fakeServer().offline = true
  const session = start('mixed', [card('hiragana', 'a'), card('hiragana', 'i')])
  const transaction = IDBDatabase.prototype.transaction
  const opened: string[][] = []
  vi.spyOn(IDBDatabase.prototype, 'transaction').mockImplementation(function (this: IDBDatabase, stores, mode, options) {
    if (mode === 'readwrite') opened.push([stores].flat() as string[])
    return transaction.call(this, stores, mode, options)
  })
  await sync.add(event('1'), true, answered(session, true, 'good', 900))
  expect(opened).toEqual([['outbox', 'kv']]) // one transaction, so never half of it
  expect((await kv.get<SessionData>('session'))!.steps).toHaveLength(1)
})

test('clears everything private', async () => {
  fakeServer().offline = true
  await sync.add(event('1'), false)
  await kv.set('dashboard', { secret: true })
  await clear()
  expect(await outbox.all()).toHaveLength(0)
  expect(await kv.get('dashboard')).toBeUndefined()
})
