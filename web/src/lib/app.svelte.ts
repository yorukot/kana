import { api, ApiError, listen, OfflineError } from './api'
import { audio } from './audio.svelte'
import { clear, kv } from './db'
import { sync } from './sync.svelte'
import type { Settings } from './types'

/** Login state, connectivity and settings, shared by every page. */
class App {
  phase = $state<'loading' | 'login' | 'ready' | 'unreachable'>('loading')
  online = $state(true)
  settings = $state<Settings>()
  version = $state('')

  constructor() {
    listen({
      online: (online) => {
        const back = online && !this.online
        this.online = online
        if (back) void sync.flush()
      },
      unauthenticated: () => {
        if (this.phase === 'ready') this.phase = 'login'
      },
    })
  }

  async start(): Promise<void> {
    addEventListener('online', () => void this.ping())
    addEventListener('offline', () => (this.online = false))
    document.addEventListener('visibilitychange', () => {
      if (document.visibilityState === 'visible') void sync.flush()
    })
    setInterval(() => {
      if (!this.online && document.visibilityState === 'visible') void this.ping()
    }, 15_000)

    // Show the last known settings immediately, then ask the server.
    const saved = await kv.get<Settings>('settings').catch(() => undefined)
    if (saved) this.#apply(saved)
    await sync.refresh().catch(() => undefined)
    try {
      const session = await api.session()
      this.version = session.version
      if (session.authenticated) await this.#enter()
      else this.phase = 'login'
    } catch (error) {
      if (!(error instanceof OfflineError)) console.error(error)
      // Carry on with what this device has, if anything.
      this.phase = saved ? 'ready' : 'unreachable'
    }
  }

  async login(password: string): Promise<void> {
    const session = await api.login(password)
    this.version = session.version
    await this.#enter()
  }

  async #enter(): Promise<void> {
    this.#apply(await api.settings())
    this.phase = 'ready'
    void sync.flush()
  }

  /** Logs out and removes private data from this device. */
  async logout(): Promise<void> {
    await api.logout()
    await clear()
    sync.reset()
    this.settings = undefined
    this.phase = 'login'
  }

  async save(changes: Partial<Settings>): Promise<void> {
    const before = this.settings
    if (before) this.#apply({ ...before, ...changes }) // show it at once
    try {
      this.#apply(await api.saveSettings(changes))
    } catch (error) {
      if (before) this.#apply(before)
      throw error
    }
  }

  #apply(settings: Settings): void {
    this.settings = settings
    const root = document.documentElement
    root.dataset.kana = settings.kanaFont
    audio.voice = settings.voice
    if (settings.theme === 'system') delete root.dataset.theme
    else root.dataset.theme = settings.theme
    localStorage.setItem('kana-theme', settings.theme)
    void kv.set('settings', $state.snapshot(this.settings))
  }

  async ping(): Promise<void> {
    await api.health().catch(() => undefined)
    if (this.online) await sync.flush()
  }
}

export const app = new App()

/** Loads data, falling back to the copy saved on this device when offline. */
export async function cached<T>(key: string, load: () => Promise<T>): Promise<{ value: T; stale: boolean }> {
  try {
    const value = await load()
    void kv.set(key, value)
    return { value, stale: false }
  } catch (error) {
    if (!(error instanceof OfflineError)) throw error
    const value = await kv.get<T>(key)
    if (value === undefined) throw error
    return { value, stale: true }
  }
}

export function describe(error: unknown): string {
  if (error instanceof OfflineError) return 'You are offline, and this page has not been saved on this device yet.'
  if (error instanceof ApiError) return error.message
  console.error(error)
  return 'Something went wrong. Reloading the page may help.'
}
