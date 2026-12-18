import { expect, test } from 'vitest'
import answers from '../../internal/kana/testdata/answers.json'
import { character, characters, check, identify, isReading, normalize } from '../src/lib/kana'
import type { Track } from '../src/lib/types'

test('judges answers exactly like the server', () => {
  for (const a of answers) expect(check(character(a.id), a.track as Track, a.answer), JSON.stringify(a)).toBe(a.correct)
})

test('every accepted reading is normalised and recognised', () => {
  for (const c of characters)
    for (const reading of c.accepts) {
      expect(normalize(reading)).toBe(reading)
      expect(isReading(reading)).toBe(true)
    }
})

test('names the character that was typed by mistake', () => {
  expect(identify('NU')?.hiragana).toBe('ぬ')
  expect(identify('')).toBeUndefined()
})

test('tells wrong readings from typing slips', () => {
  for (const real of ['ga', 'zi', 'pya', 'sho', 'ja', 'fi']) expect(isReading(real), real).toBe(true)
  for (const slip of ['k', 'kj', 'aa', 'shii', 'q', '1']) expect(isReading(slip), slip).toBe(false)
})
