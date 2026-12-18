import type { Card, CardState, Ease, Mode } from './types'

// The order of a practice session, as plain data and pure functions. It has to
// run offline, so it mirrors the FSRS learning steps: a new card needs two
// correct answers and a forgotten card needs one before it leaves the session.
// The server still decides the real schedule; reconcile() follows it.

/** A card to show: first as an introduction, or as a question. */
export interface Step {
  cardId: string
  kind: 'intro' | 'ask'
}

export interface Answer {
  cardId: string
  correct: boolean
  ms: number | null
}

export interface SessionData {
  mode: Mode
  startedAt: number
  cards: Record<string, Card>
  steps: Step[]
  answers: Answer[]
  /** Cards that were new when the session started. */
  fresh: string[]
}

const LEARNING_STEPS = 2
// How many other steps come before a card returns.
const GAP = { intro: 2, again: 3, hard: 4, good: 8 }

export function start(mode: Mode, cards: Card[], now = Date.now()): SessionData {
  return {
    mode,
    startedAt: now,
    cards: Object.fromEntries(cards.map((c) => [c.id, c])),
    steps: cards.map((c) => ({ cardId: c.id, kind: c.state === 'new' ? 'intro' : 'ask' })),
    answers: [],
    fresh: cards.filter((c) => c.state === 'new').map((c) => c.id),
  }
}

function insert(steps: Step[], step: Step, gap: number): Step[] {
  const at = Math.min(gap, steps.length)
  return [...steps.slice(0, at), step, ...steps.slice(at)]
}

/** The introduction was read; ask for the character shortly afterwards. */
export function introduced(s: SessionData): SessionData {
  const [step, ...rest] = s.steps
  if (step?.kind !== 'intro') return s
  return { ...s, steps: insert(rest, { cardId: step.cardId, kind: 'ask' }, GAP.intro) }
}

/** What an answer does to a card's learning steps. A null gap means it is done. */
export function nextStep(
  state: CardState,
  remaining: number,
  result: 'again' | Ease,
): { state: CardState; remainingSteps: number; gap: number | null } {
  if (state === 'review') {
    return result === 'again'
      ? { state: 'relearning', remainingSteps: 1, gap: GAP.again }
      : { state: 'review', remainingSteps: 0, gap: null }
  }
  const learning: CardState = state === 'relearning' ? 'relearning' : 'learning'
  const all = state === 'relearning' ? 1 : LEARNING_STEPS
  const left = state === 'new' ? all : remaining
  if (result === 'again') return { state: learning, remainingSteps: all, gap: GAP.again }
  if (result === 'hard') return { state: learning, remainingSteps: left, gap: GAP.hard }
  if (result === 'good' && left > 1) return { state: learning, remainingSteps: left - 1, gap: GAP.good }
  return { state: 'review', remainingSteps: 0, gap: null }
}

/** Records the answer to the current question and schedules any repeat. */
export function answered(s: SessionData, correct: boolean, ease: Ease, ms: number | null): SessionData {
  const [step, ...rest] = s.steps
  const card = step && s.cards[step.cardId]
  if (!card || step.kind !== 'ask') return s
  const { gap, ...next } = nextStep(card.state, card.remainingSteps, correct ? ease : 'again')
  return {
    ...s,
    cards: { ...s.cards, [card.id]: { ...card, ...next, version: card.version + 1 } },
    steps: gap === null ? rest : insert(rest, { cardId: card.id, kind: 'ask' }, gap),
    answers: [...s.answers, { cardId: card.id, correct, ms }],
  }
}

/**
 * Adopts the server's view of a card. pending is the number of answers about
 * this card that the server has not seen yet; while there are any, the local
 * prediction is newer and stays.
 */
export function reconcile(s: SessionData, server: Card, pending: number): SessionData {
  if (!s.cards[server.id] || pending > 0) return s
  const cards = { ...s.cards, [server.id]: server }
  const waiting = s.steps.some((step) => step.cardId === server.id)
  const finished = server.state === 'review'
  // Never remove the step on screen.
  if (finished && waiting) return { ...s, cards, steps: s.steps.filter((step, i) => i === 0 || step.cardId !== server.id) }
  if (!finished && !waiting) return { ...s, cards, steps: insert(s.steps, { cardId: server.id, kind: 'ask' }, GAP.good) }
  return { ...s, cards }
}

export interface Summary {
  answers: number
  correct: number
  cards: number
  /** Cards answered wrongly at least once, worst first. */
  missed: { cardId: string; count: number }[]
  introduced: number
}

export function summarize(s: SessionData): Summary {
  const misses = new Map<string, number>()
  for (const a of s.answers) if (!a.correct) misses.set(a.cardId, (misses.get(a.cardId) ?? 0) + 1)
  const seen = new Set(s.answers.map((a) => a.cardId))
  return {
    answers: s.answers.length,
    correct: s.answers.filter((a) => a.correct).length,
    cards: seen.size,
    missed: [...misses].map(([cardId, count]) => ({ cardId, count })).sort((a, b) => b.count - a.count),
    introduced: s.fresh.filter((id) => seen.has(id)).length,
  }
}
