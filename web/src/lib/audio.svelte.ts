import type { Settings } from './types'

/**
 * Plays the kana recordings. Web Audio is used instead of <audio> because it
 * starts without delay and makes it easy to never play two sounds at once.
 */
class Audio {
  /** The sound being played, or null. */
  playing = $state<string | null>(null)
  /** The browser refuses to play until the page is tapped. */
  blocked = $state(false)
  /** The last sound came from the device's synthetic voice, not a recording. */
  synthetic = $state(false)
  /** Which set of recordings to play; a folder in public/audio. */
  voice: Settings['voice'] = 'clear'

  #context: AudioContext | undefined
  #buffers = new Map<string, Promise<AudioBuffer>>()
  #source: AudioBufferSourceNode | undefined
  #request = 0

  #open(): AudioContext {
    if (!this.#context) {
      // Play even when an iPhone's ring switch is set to silent.
      const session = (navigator as { audioSession?: { type: string } }).audioSession
      if (session) session.type = 'playback'
      this.#context = new AudioContext({ latencyHint: 'interactive' })
    }
    return this.#context
  }

  #load(sound: string): Promise<AudioBuffer> {
    const path = `/audio/${this.voice}/${sound}.mp3`
    let buffer = this.#buffers.get(path)
    if (!buffer) {
      buffer = fetch(path)
        .then((r) => (r.ok ? r.arrayBuffer() : Promise.reject(new Error(`${path}: ${r.status}`))))
        .then((data) => this.#open().decodeAudioData(data))
      buffer.catch(() => this.#buffers.delete(path))
      this.#buffers.set(path, buffer)
    }
    return buffer
  }

  preload(sounds: Iterable<string>): void {
    for (const sound of new Set(sounds)) void this.#load(sound).catch(() => undefined)
  }

  /** Call from a tap or key press so that later sounds may start on their own. */
  unlock(): void {
    const context = this.#open()
    if (context.state !== 'running') void context.resume().catch(() => undefined)
  }

  /** Plays a sound, replacing whatever is playing. Resolves when it has started. */
  async play(sound: string, kana: string): Promise<void> {
    this.stop()
    const request = ++this.#request
    const context = this.#open()
    let buffer: AudioBuffer | undefined
    try {
      buffer = await this.#load(sound)
    } catch {
      buffer = undefined
    }
    if (request !== this.#request) return // something newer was asked for
    if (!buffer) {
      this.#speak(sound, kana)
      return
    }
    if (context.state !== 'running') {
      // resume() stays pending without a user gesture, so do not wait for long.
      await Promise.race([context.resume().catch(() => undefined), new Promise((r) => setTimeout(r, 150))])
      if (request !== this.#request) return
    }
    this.blocked = (context.state as string) !== 'running'
    if (this.blocked) return
    const source = context.createBufferSource()
    source.buffer = buffer
    source.connect(context.destination)
    source.onended = () => {
      if (this.#source === source) this.playing = null
    }
    this.#source = source
    this.synthetic = false
    this.playing = sound
    source.start()
  }

  stop(): void {
    this.#request++
    this.#source?.stop()
    this.#source = undefined
    if (this.synthetic && 'speechSynthesis' in window) speechSynthesis.cancel()
    this.playing = null
  }

  /** Fallback when a recording cannot be loaded. The interface labels it. */
  #speak(sound: string, kana: string): void {
    if (!('speechSynthesis' in window)) return
    const voice = speechSynthesis.getVoices().find((v) => v.lang.startsWith('ja'))
    if (!voice) return
    const utterance = new SpeechSynthesisUtterance(kana)
    utterance.voice = voice
    utterance.lang = voice.lang
    utterance.rate = 0.8
    utterance.onend = () => {
      if (this.synthetic) this.playing = null
    }
    this.synthetic = true
    this.playing = sound
    speechSynthesis.speak(utterance)
  }
}

export const audio = new Audio()
