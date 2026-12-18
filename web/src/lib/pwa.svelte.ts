/**
 * Registers the service worker. A new version waits in the background until
 * the learner accepts it, so an update can never interrupt a session.
 */
class Pwa {
  updateReady = $state(false)
  /** Chrome's deferred install prompt, when the app can be installed. */
  installPrompt = $state.raw<(Event & { prompt(): Promise<unknown> }) | null>(null)

  #registration: ServiceWorkerRegistration | undefined
  #reloading = false

  async start(): Promise<void> {
    addEventListener('beforeinstallprompt', (event) => {
      event.preventDefault()
      this.installPrompt = event as Event & { prompt(): Promise<unknown> }
    })
    addEventListener('appinstalled', () => (this.installPrompt = null))
    if (!('serviceWorker' in navigator) || !import.meta.env.PROD) return

    const registration = await navigator.serviceWorker.register('/sw.js', { updateViaCache: 'none' })
    if (!registration) return // some privacy tools block registration without an error
    this.#registration = registration
    const watch = (worker: ServiceWorker | null) => {
      const ready = () => {
        // Without a controller this is the first install, not an update.
        if (worker?.state === 'installed' && navigator.serviceWorker.controller) this.updateReady = true
      }
      ready()
      worker?.addEventListener('statechange', ready)
    }
    watch(registration.waiting)
    registration.addEventListener('updatefound', () => watch(registration.installing))

    let checked = Date.now()
    document.addEventListener('visibilitychange', () => {
      if (document.visibilityState === 'visible' && Date.now() - checked > 3_600_000) {
        checked = Date.now()
        void registration.update().catch(() => undefined)
      }
    })
  }

  /** Switches to the waiting version and reloads the page. */
  applyUpdate(): void {
    const reload = () => {
      if (this.#reloading) return
      this.#reloading = true
      location.reload()
    }
    navigator.serviceWorker.addEventListener('controllerchange', reload)
    this.#registration?.waiting?.postMessage('activate')
    // If the switch gets stuck, load the new version from the server instead.
    setTimeout(() => void this.#registration?.unregister().then(reload), 4000)
  }

  async install(): Promise<void> {
    await this.installPrompt?.prompt()
    this.installPrompt = null
  }
}

export const pwa = new Pwa()
