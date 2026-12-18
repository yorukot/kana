import data from '$kana'
import type { Track } from './types'

export interface Character {
  id: string
  hiragana: string
  katakana: string
  romaji: string
  accepts: string[]
  row: string
  column: number
  sound: string
  listeningAccepts?: string[]
}

export const characters = data as Character[]
const byId = new Map(characters.map((c) => [c.id, c]))

export function character(id: string): Character {
  const found = byId.get(id)
  if (!found) throw new Error(`Unknown kana: ${id}`)
  return found
}

/** The rows of the gojūon table, in order. */
export const rows = [...new Set(characters.map((c) => c.row))]

export function glyph(c: Character, track: Track): string {
  return track === 'katakana' ? c.katakana : c.hiragana
}

export const trackNames: Record<Track, string> = { hiragana: 'Hiragana', katakana: 'Katakana', listening: 'Listening' }

/** Must behave exactly like kana.Normalize in Go; tests share the same cases. */
export function normalize(answer: string): string {
  return answer
    .toLowerCase()
    .replace(/[Ａ-Ｚａ-ｚ]/g, (ch) => String.fromCharCode(ch.charCodeAt(0) - 0xfee0).toLowerCase())
    .replace(/[’‘＇]/g, "'")
    .replace(/[ \t\n\r\u3000\u00a0]/g, '')
}

/** Judges an answer locally for instant feedback. The server judges it again. */
export function check(c: Character, track: Track, answer: string): boolean {
  const accepts = track === 'listening' && c.listeningAccepts ? c.listeningAccepts : c.accepts
  return accepts.includes(normalize(answer))
}

/** The character an answer names, if any. */
export function identify(answer: string): Character | undefined {
  const a = normalize(answer)
  return a ? characters.find((c) => c.accepts.includes(a)) : undefined
}

// Readings outside the 46 basic ones that are still real: voiced and
// contracted sounds. Answering "gi" for き is a mistake; "kj" is a typo.
const otherReadings =
  /^(?:[gzdbpj][aiueo]|ji|dzu|dji|di|du|vu|(?:[kgsztdnhbpmrj]y|sh|ch|j)[auo]|(?:sh|ch|j)e|(?:t|d)[iu]|f[aieo]|xtsu|xtu|wi|we|l[aiueo])$/

/**
 * Whether the text could be a reading at all. Anything else is treated as a
 * slip of the fingers and is not submitted, so typos do not count as lapses.
 */
export function isReading(answer: string): boolean {
  const a = normalize(answer)
  return identify(a) !== undefined || otherReadings.test(a)
}
