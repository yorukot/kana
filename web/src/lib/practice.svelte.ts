import { api, OfflineError } from './api'
import { app } from './app.svelte'
import { audio } from './audio.svelte'
import { kv, SESSION } from './db'
import { character, check, identify, isReading, normalize, type Character } from './kana'
import { answered, introduced, reconcile, start, type SessionData } from './session'
import { loadPack, sync } from './sync.svelte'
import type { Card, Ease, Mode } from './types'

const RESUME_WITHIN_MS = 12 * 3_600_000
const MAX_ANSWER_MS = 60_000

/** Reads the unfinished session left on this device, if it is still fresh. */
export async function savedSession(mode?: Mode): Promise<SessionData | undefined> {
  const saved = await kv.get<SessionData>(SESSION).catch(() => undefined)
  if (!saved?.steps.length || Date.now() - saved.startedAt > RESUME_WITHIN_MS) return undefined
  return mode === undefined || saved.mode === mode ? saved : undefined
}

export interface Feedback {
  correct: boolean
  /** What was typed, normalised. Empty for "I don't know". */
  typed: string
  /** The character that was typed by mistake, if it names one. */
  mistakenFor: Character | undefined
}

// crypto.randomUUID() is missing on plain http://, which is how people open a
// home server by its LAN address.
function uuid(): string {
  const b = crypto.getRandomValues(new Uint8Array(16))
  b[6] = (b[6]! & 0x0f) | 0x40
  b[8] = (b[8]! & 0x3f) | 0x80
  const hex = [...b].map((x) => x.toString(16).padStart(2, '0')).join('')
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`
}

/** Runs one practice session: what is on screen and what happens next. */
export class Practice {
  phase = $state<'loading' | 'intro' | 'ask' | 'feedback' | 'done' | 'empty'>('loading')
  data = $state.raw<SessionData>()
  feedback = $state.raw<Feedback>()
  /** Shown when the text cannot be a reading, so it was not submitted. */
  typo = $state('')
  /** Counts the screens shown, so the page knows when a new one appears. */
  turn = $state(0)
  /** Started from downloaded cards because the server was unreachable. */
  downloaded = $state(false)

  card = $derived.by((): Card | undefined => {
    const step = this.data?.steps[0]
    return step && this.data?.cards[step.cardId]
  })
  character = $derived(this.card ? character(this.card.kanaId) : undefined)
  progress = $derived({ done: this.data?.answers.length ?? 0, left: this.data?.steps.filter((s) => s.kind === 'ask' || s.kind === 'intro').length ?? 0 })

  #shownAt = 0
  #interrupted = false
  #eventId = ''
  #answerMs: number | null = null
  #onHide = () => {
    if (document.visibilityState === 'hidden') this.#interrupted = true
  }

  async open(mode: Mode, extra: number): Promise<void> {
    document.addEventListener('visibilitychange', this.#onHide)
    sync.onresult = (card, pending) => {
      if (this.data) this.#update(reconcile(this.data, card, pending))
    }
    const resumed = extra === 0 ? await savedSession(mode) : undefined
    if (resumed) {
      this.data = resumed
    } else {
      await sync.flush() // so the new queue reflects every answer given so far
      let cards: Card[]
      try {
        cards = (await api.queue(mode, extra)).cards
      } catch (error) {
        if (!(error instanceof OfflineError)) throw error
        cards = (await loadPack(mode))?.cards ?? []
        this.downloaded = true
      }
      if (cards.length === 0) {
        this.phase = 'empty'
        return
      }
      this.data = start(mode, cards)
    }
    audio.preload(Object.values(this.data.cards).map((c) => character(c.kanaId).sound))
    this.#present()
  }

  close(): void {
    document.removeEventListener('visibilitychange', this.#onHide)
    sync.onresult = undefined
    if (this.phase === 'feedback') this.next()
    audio.stop()
  }

  #update(data: SessionData): void {
    this.data = data
  }

  #save(data: SessionData): void {
    void (data.steps.length ? kv.set(SESSION, data) : kv.delete(SESSION))
  }

  #present(): void {
    const step = this.data?.steps[0]
    this.turn++
    this.feedback = undefined
    this.typo = ''
    this.#interrupted = false
    this.#shownAt = performance.now()
    if (!step) {
      this.phase = 'done'
      return
    }
    this.phase = step.kind
    if (step.kind === 'intro' || this.card?.track === 'listening') {
      void this.replay().then(() => (this.#shownAt = performance.now()))
    }
  }

  replay(): Promise<void> {
    const c = this.character
    return c ? audio.play(c.sound, c.hiragana) : Promise.resolve()
  }

  /** Leaves the introduction of a new character. */
  acknowledge(): void {
    if (this.phase !== 'intro' || !this.data) return
    this.data = introduced(this.data)
    this.#save(this.data)
    this.#present()
  }

  submit(text: string): void {
    if (this.phase !== 'ask' || !normalize(text)) return
    if (!isReading(text)) {
      this.typo = `“${text.trim()}” is not a kana reading. Check your typing.`
      return
    }
    this.#answer(text)
  }

  unknown(): void {
    if (this.phase === 'ask') this.#answer('')
  }

  #answer(text: string): void {
    const { card, character: c, data } = this
    if (!card || !c || !data) return
    const ms = Math.round(performance.now() - this.#shownAt)
    this.#answerMs = this.#interrupted || ms > MAX_ANSWER_MS ? null : ms
    const correct = check(c, card.track, text)
    this.feedback = { correct, typed: normalize(text), mistakenFor: correct ? undefined : identify(text) }
    this.typo = ''
    this.phase = 'feedback'

    // Store the answer before anything else can go wrong. It is held back
    // until the learner moves on, because "Hard" or "Easy" may still change it.
    this.#eventId = uuid()
    void sync.add(
      {
        id: this.#eventId,
        cardId: card.id,
        baseVersion: card.version,
        answer: text,
        responseMs: this.#answerMs,
        reviewedAt: new Date().toISOString(),
      },
      true,
      answered(data, correct, 'good', this.#answerMs),
    )
    if (app.settings?.autoPlay && !(correct && card.track === 'listening')) void this.replay()
  }

  /** Moves on from the feedback. ease only matters for a correct answer. */
  next(ease: Ease = 'good'): void {
    if (this.phase !== 'feedback' || !this.data || !this.feedback) return
    const { correct } = this.feedback
    this.data = answered(this.data, correct, ease, this.#answerMs)
    this.#save(this.data)
    void sync.release(this.#eventId, correct && ease !== 'good' ? ease : undefined)
    this.#present()
  }
}
