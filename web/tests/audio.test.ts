import { beforeEach, expect, test, vi } from 'vitest'
import { audio } from '../src/lib/audio.svelte'
import { fakeServer } from './fake'
import { playback } from './setup'

const id = (sound: string) => sound.charCodeAt(0)
beforeEach(() => audio.stop())

test('a new sound replaces the one that is playing', async () => {
  fakeServer()
  await audio.play('ka', 'か')
  await audio.play('mi', 'み')
  expect(playback.played).toEqual([id('ka'), id('mi')])
  expect(playback.overlapped).toBe(false)
  expect(audio.playing).toBe('mi')
})

test('only the last of several quick requests is played', async () => {
  fakeServer()
  await Promise.all([audio.play('sa', 'さ'), audio.play('ta', 'た'), audio.play('na', 'な')])
  expect(playback.played).toEqual([id('na')])
})

test('downloads each recording once', async () => {
  const server = fakeServer()
  const spy = vi.fn(fetch)
  vi.stubGlobal('fetch', spy)
  audio.preload(['ya', 'ya', 'ra'])
  await audio.play('ya', 'や')
  expect(spy.mock.calls.filter(([url]) => url === '/audio/clear/ya.mp3')).toHaveLength(1)
  expect(server.requests.length).toBe(2)
})

test('follows the chosen voice', async () => {
  const server = fakeServer()
  audio.voice = 'archive'
  await audio.play('ya', 'や')
  audio.voice = 'clear'
  await audio.play('ro', 'ろ')
  expect(server.requests).toEqual(['GET /audio/archive/ya.mp3', 'GET /audio/clear/ro.mp3'])
})

test('says when the browser blocks sound', async () => {
  fakeServer()
  playback.state = 'suspended'
  await audio.play('ha', 'は')
  expect(audio.blocked).toBe(true)
  expect(playback.played).toEqual([])
})

test('labels the synthetic voice when a recording is missing', async () => {
  const speak = vi.fn()
  vi.stubGlobal('fetch', async () => new Response(null, { status: 404 }))
  vi.stubGlobal('SpeechSynthesisUtterance', class { constructor(readonly text: string) {} })
  vi.stubGlobal('speechSynthesis', { getVoices: () => [{ lang: 'en-US' }, { lang: 'ja-JP' }], speak, cancel: vi.fn() })
  await audio.play('wa', 'わ')
  expect(speak).toHaveBeenCalledWith(expect.objectContaining({ text: 'わ', lang: 'ja-JP' }))
  expect(audio.synthetic).toBe(true)
})
