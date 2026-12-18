import { api, ApiError, OfflineError } from './api'
import { isPersistent, kv, outbox, packKey, storeAnswer, type OutboxEntry } from './db'
import type { SessionData } from './session'
import type { Card, Ease, Mode, Queue, ReviewEvent, ReviewResult } from './types'
import { MODES } from './types'

const BATCH = 100
const RETRY_MS = [3_000, 10_000, 30_000, 60_000]

/**
 * Sends answers to the server. Every answer is written to IndexedDB first and
 * removed only after the server has confirmed it, so closing the tab, losing
 * the network or an expired login never loses one. Event ids make it safe to
 * send the same answer twice.
 */
class Sync {
  /** Answers waiting to be sent. */
  pending = $state(0)
  /** Answers the server refused, kept until the learner dismisses them. */
  rejected = $state<OutboxEntry[]>([])
  /** Answers kept as history only, because a newer review existed. */
  superseded = $state(0)
  /** This browser refuses storage, so unsent answers only live in this page. */
  volatile = $state(false)

  onresult: ((card: Card, pending: number) => void) | undefined

  #held = new Set<string>()
  #flushing: Promise<void> | undefined
  #again = false
  #failures = 0
  #timer: ReturnType<typeof setTimeout> | undefined

  /**
   * Stores an answer. A held answer is durable but not sent yet, so its ease
   * can still change. If the page dies while holding, it is sent next time.
   */
  async add(event: ReviewEvent, hold: boolean, session?: SessionData): Promise<void> {
    if (hold) this.#held.add(event.id)
    await storeAnswer(event, session)
    await this.refresh()
    if (!hold) void this.flush()
  }

  async release(id: string, ease: Ease | undefined): Promise<void> {
    if (ease) {
      const entry = (await outbox.all()).find((e) => e.event.id === id)
      if (entry) await outbox.put({ ...entry, event: { ...entry.event, ease } })
    }
    this.#held.delete(id)
    void this.flush()
  }

  async refresh(): Promise<void> {
    this.volatile = !(await isPersistent())
    const entries = await outbox.all()
    this.pending = entries.filter((e) => !e.rejected).length
    this.rejected = entries.filter((e) => e.rejected)
  }

  async dismissRejected(): Promise<void> {
    await outbox.remove(this.rejected.map((e) => e.seq!))
    await this.refresh()
  }

  /** Sends everything that is waiting. Safe to call at any time. */
  flush(): Promise<void> {
    if (this.#flushing) {
      this.#again = true
      return this.#flushing
    }
    clearTimeout(this.#timer)
    this.#flushing = this.#run().finally(() => {
      this.#flushing = undefined
      if (this.#again) {
        this.#again = false
        void this.flush()
      }
    })
    return this.#flushing
  }

  async #run(): Promise<void> {
    try {
      for (;;) {
        const waiting = (await outbox.all()).filter((e) => !e.rejected && !this.#held.has(e.event.id)).slice(0, BATCH)
        if (waiting.length === 0) break
        const { results } = await api.reviews(waiting.map((e) => e.event))
        await this.#settle(waiting, results)
      }
      this.#failures = 0
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) return // resumes after login
      if (!(error instanceof OfflineError)) console.error('sync failed', error)
      const delay = RETRY_MS[Math.min(this.#failures++, RETRY_MS.length - 1)]!
      this.#timer = setTimeout(() => void this.flush(), delay)
    } finally {
      await this.refresh()
    }
  }

  async #settle(sent: OutboxEntry[], results: ReviewResult[]): Promise<void> {
    const byId = new Map(results.map((r) => [r.id, r]))
    const done: number[] = []
    for (const entry of sent) {
      const result = byId.get(entry.event.id)
      if (!result) continue
      if (result.outcome === 'rejected') await outbox.put({ ...entry, rejected: result.reason ?? 'The server refused this answer.' })
      else done.push(entry.seq!)
      if (result.outcome === 'superseded' && !result.duplicate) this.superseded++
    }
    if (done.length === 0 && results.every((r) => r.outcome !== 'rejected')) throw new Error('the server confirmed nothing')
    await outbox.remove(done)

    const left = await outbox.all()
    const latest = new Map<string, Card>()
    for (const r of results) if (r.card) latest.set(r.card.id, r.card)
    for (const card of latest.values()) {
      this.onresult?.(card, left.filter((e) => !e.rejected && e.event.cardId === card.id).length)
    }
  }

  /** Forgets in-memory state after logout. */
  reset(): void {
    clearTimeout(this.#timer)
    this.#held.clear()
    this.pending = 0
    this.rejected = []
    this.superseded = 0
  }
}

export const sync = new Sync()

// --- downloaded sessions ---

/** Downloads the day's sessions and the chart, so that both work offline. */
export async function downloadPacks(): Promise<void> {
  await kv.set('reference', await api.reference())
  for (const mode of MODES) await savePack(await api.queue(mode))
}

export const savePack = (queue: Queue) => kv.set(packKey(queue.mode), queue)
export const loadPack = (mode: Mode) => kv.get<Queue>(packKey(mode))
