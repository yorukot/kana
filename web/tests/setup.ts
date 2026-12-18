import 'fake-indexeddb/auto'
import { cleanup } from '@testing-library/svelte'
import { afterEach, vi } from 'vitest'

// Parts of the browser that jsdom does not have.
globalThis.matchMedia ??= ((media: string) => ({ matches: false, media, addEventListener() {}, removeEventListener() {} })) as never
globalThis.scrollTo = (() => {}) as never
HTMLDialogElement.prototype.showModal ??= function (this: HTMLDialogElement) {
  this.open = true
}
HTMLDialogElement.prototype.close ??= function (this: HTMLDialogElement) {
  this.open = false
  this.dispatchEvent(new Event('close'))
}
globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
} as never

/** Records playback without making sound. */
export const playback = { played: [] as number[], active: 0, overlapped: false, state: 'running' }
class FakeSource {
  buffer: { id: number } | null = null
  onended: (() => void) | null = null
  #on = false
  connect() {}
  start() {
    if (playback.active > 0) playback.overlapped = true
    this.#on = true
    playback.active++
    playback.played.push(this.buffer!.id)
  }
  stop() {
    if (this.#on) playback.active--
    this.#on = false
  }
}
globalThis.AudioContext = class {
  get state() {
    return playback.state
  }
  destination = {}
  createBufferSource = () => new FakeSource()
  decodeAudioData = async (data: ArrayBuffer) => ({ id: new Uint8Array(data)[0] })
  resume = async () => {}
} as never

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  vi.useRealTimers()
  Object.assign(playback, { played: [], active: 0, overlapped: false, state: 'running' })
})
