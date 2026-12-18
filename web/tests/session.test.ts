import { describe, expect, test } from 'vitest'
import steps from '../../internal/review/testdata/steps.json'
import { answered, introduced, nextStep, reconcile, start, summarize, type SessionData } from '../src/lib/session'
import type { CardState, Ease } from '../src/lib/types'
import { card, newCard } from './fake'

const order = (s: SessionData) => s.steps.map((x) => `${x.kind}:${x.cardId.split(':')[1]}`).join(' ')

test('predicts learning steps exactly like FSRS', () => {
  for (const s of steps) {
    const next = nextStep(s.state as CardState, s.remaining, s.result as 'again' | Ease)
    expect({ next: next.state, nextRemaining: next.remainingSteps }, JSON.stringify(s)).toEqual({ next: s.next, nextRemaining: s.nextRemaining })
    expect(next.gap === null).toBe(s.next === 'review')
  }
})

describe('a session', () => {
  const reviews = ['a', 'i', 'u', 'e', 'o'].map((id) => card('hiragana', id))

  test('asks for a new character after showing it', () => {
    let s = start('mixed', [newCard('hiragana', 'ka'), newCard('hiragana', 'ki'), newCard('hiragana', 'ku')])
    expect(order(s)).toBe('intro:ka intro:ki intro:ku')
    s = introduced(s)
    expect(order(s)).toBe('intro:ki intro:ku ask:ka')
  })

  test('brings a mistake back after three other cards', () => {
    const s = answered(start('mixed', reviews), false, 'good', 900)
    expect(order(s)).toBe('ask:i ask:u ask:e ask:a ask:o')
    expect(s.cards['hiragana:a']).toMatchObject({ state: 'relearning', version: 5 })
  })

  test('drops a review that was answered correctly', () => {
    expect(order(answered(start('mixed', reviews), true, 'good', 900))).toBe('ask:i ask:u ask:e ask:o')
  })

  test('ignores an answer while an introduction is on screen', () => {
    const s = start('mixed', [newCard('hiragana', 'ka')])
    expect(answered(s, true, 'good', 1)).toBe(s)
  })

  test('follows the server once it knows every answer', () => {
    let s = answered(start('mixed', reviews), false, 'good', 900)
    const server = card('hiragana', 'a', { state: 'review', version: 9 })
    expect(reconcile(s, server, 1)).toBe(s) // a newer answer is still on its way
    s = reconcile(s, server, 0)
    expect(order(s)).not.toContain('ask:a')
    expect(s.cards['hiragana:a']!.version).toBe(9)
  })

  test('never removes the question on screen', () => {
    const s = reconcile(start('mixed', reviews), card('hiragana', 'a', { version: 9 }), 0)
    expect(order(s)).toBe('ask:a ask:i ask:u ask:e ask:o')
  })

  test('summarises what happened', () => {
    let s = introduced(start('mixed', [newCard('hiragana', 'ka'), ...reviews.slice(0, 2)]))
    s = answered(s, false, 'good', 900) // a
    s = answered(s, true, 'good', 900) // i
    s = answered(s, true, 'easy', 900) // ka
    s = answered(s, true, 'good', 900) // a again
    expect(s.steps).toHaveLength(0)
    expect(summarize(s)).toEqual({ answers: 4, correct: 3, cards: 3, introduced: 1, missed: [{ cardId: 'hiragana:a', count: 1 }] })
  })
})
