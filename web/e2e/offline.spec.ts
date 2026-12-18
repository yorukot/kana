import { createServer, request as forward, type Server } from 'node:http'
import { expect, test } from '@playwright/test'
import { STUDIED, installed, kana, login, question } from './helpers'

test('can be installed', async ({ page }) => {
  await page.goto(STUDIED)
  const manifest = await (await page.request.get(`${STUDIED}/manifest.webmanifest`)).json()
  expect(manifest).toMatchObject({ name: 'Kana', start_url: '/', display: 'standalone' })
  for (const icon of manifest.icons) {
    const size = await page.evaluate(async (src) => {
      const image = new Image()
      image.src = src
      await image.decode()
      return `${image.naturalWidth}x${image.naturalHeight}`
    }, icon.src)
    if (icon.sizes !== 'any') expect(size).toBe(icon.sizes)
  }
  expect(manifest.icons.some((i: { purpose?: string }) => i.purpose === 'maskable')).toBe(true)
  // Chrome's own verdict.
  const devtools = await page.context().newCDPSession(page)
  await installed(page)
  const { installabilityErrors } = await devtools.send('Page.getInstallabilityErrors')
  expect(installabilityErrors.filter((e) => e.errorId !== 'in-incognito')).toEqual([])
})

test('practises without a connection and synchronises afterwards', async ({ page, context }) => {
  await login(page, STUDIED)
  await installed(page)
  await page.waitForFunction(() => document.querySelector('.hero'))
  await page.waitForLoadState('networkidle')
  const before = await (await page.request.get(`${STUDIED}/api/kana`)).json()

  await context.setOffline(true)
  await page.reload()
  await expect(page.getByText('You are offline.', { exact: false })).toBeVisible()
  await page.getByRole('button', { name: 'Start practice' }).click()

  const answered: string[] = []
  while (answered.length < 3) {
    if (await page.getByRole('button', { name: 'Got it' }).isVisible()) {
      await page.keyboard.press('Enter')
      continue
    }
    const k = await question(page)
    if (k) {
      answered.push(k.id)
      await page.getByLabel('Type the reading in romaji').fill(k.romaji)
      await page.keyboard.press('Enter')
    } else {
      answered.push('sound')
      await page.keyboard.press('?')
    }
    await expect(page.getByLabel('Type the reading in romaji')).toHaveClass(/locked/)
    await page.keyboard.press('Enter')
    await expect(page.getByLabel('Type the reading in romaji')).not.toHaveClass(/locked/)
  }
  // The answers survive closing the app while offline, even right after one.
  await page.reload()
  await expect(page.getByLabel('Type the reading in romaji')).toBeVisible()
  const { waiting, answers } = await page.evaluate(
    () =>
      new Promise<{ waiting: number; answers: number }>((done) => {
        const open = indexedDB.open('kana')
        open.onsuccess = () => {
          const tx = open.result.transaction(['kv', 'outbox'])
          const count = tx.objectStore('outbox').count()
          const session = tx.objectStore('kv').get('session')
          tx.oncomplete = () => (open.result.close(), done({ waiting: count.result, answers: session.result.answers.length }))
        }
      }),
  )
  expect(waiting).toBe(answers) // never an answer without its progress, or the reverse
  expect(waiting).toBeGreaterThanOrEqual(2)
  await page.keyboard.press('Escape')
  await expect(page.getByText(`${waiting} answers saved on this device`, { exact: false })).toBeVisible()

  // Reference and recordings work too.
  await page.getByRole('link', { name: 'Chart' }).click()
  await expect(page.getByText(/Saved on this device/)).toBeVisible()
  await page.getByRole('button', { name: /^し, shi/ }).click()
  expect(await page.evaluate(async () => (await fetch('/audio/clear/shi.mp3')).ok)).toBe(true)

  await context.setOffline(false)
  await page.evaluate(() => dispatchEvent(new Event('online')))
  await expect(page.getByText('You are offline.', { exact: false })).toBeHidden()
  await expect
    .poll(async () => {
      const after = await (await page.request.get(`${STUDIED}/api/kana`)).json()
      const versions = (d: { cards: { version: number }[] }) => d.cards.reduce((sum, c) => sum + c.version, 0)
      return versions(after) - versions(before)
    })
    .toBe(waiting)
})

test('keeps private data out of the cache and deletes it on logout', async ({ page }) => {
  await login(page, STUDIED)
  await installed(page)
  for (const name of ['Chart', 'Statistics', 'Settings']) {
    await page.getByRole('link', { name }).click()
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
  }
  await page.waitForLoadState('networkidle')
  const cached = await page.evaluate(async () => {
    const urls: string[] = []
    for (const name of await caches.keys()) for (const r of await (await caches.open(name)).keys()) urls.push(new URL(r.url).pathname)
    return urls
  })
  expect(cached.filter((url) => url.startsWith('/api'))).toEqual([])
  expect(cached.filter((url) => url.startsWith('/audio/'))).toHaveLength(90)

  const rows = () =>
    page.evaluate(
      () =>
        new Promise<number>((done) => {
          const open = indexedDB.open('kana')
          open.onsuccess = () => {
            const tx = open.result.transaction(['kv', 'outbox'])
            const a = tx.objectStore('kv').count()
            const b = tx.objectStore('outbox').count()
            tx.oncomplete = () => (open.result.close(), done(a.result + b.result))
          }
        }),
    )
  expect(await rows()).toBeGreaterThan(3)
  await page.getByRole('button', { name: 'Log out' }).click()
  await expect(page.getByLabel('Password')).toBeVisible()
  expect(await rows()).toBe(0)
  expect((await page.request.get(`${STUDIED}/api/settings`)).status()).toBe(401)
})

test.describe('updates', () => {
  let proxy: Server
  let release = ''
  // Stands in for a newer server: the same app with a different worker version.
  test.beforeAll(async () => {
    proxy = createServer((req, res) => {
      const headers = { ...req.headers }
      if (req.url === '/sw.js') {
        delete headers['accept-encoding'] // plain text, so it can be edited below
        delete headers['if-none-match']
      }
      const upstream = forward(STUDIED + req.url, { method: req.method, headers }, (r) => {
        if (req.url !== '/sw.js' || !release) {
          res.writeHead(r.statusCode!, r.headers)
          r.pipe(res)
          return
        }
        let body = ''
        r.setEncoding('utf8').on('data', (d) => (body += d))
        r.on('end', () => res.writeHead(200, { 'content-type': 'text/javascript' }).end(body.replace("'kana-' + \"", `'kana-' + "${release}`)))
      })
      req.pipe(upstream)
    })
    await new Promise<void>((r) => proxy.listen(9203, '127.0.0.1', r))
  })
  test.afterAll(() => proxy.close())

  test('wait until the learner accepts them, also during a session', async ({ page }) => {
    const BASE = 'http://127.0.0.1:9203'
    await login(page, BASE)
    await installed(page)
    await page.goto(`${BASE}/practice?mode=hiragana`)
    await expect(page.getByLabel('Type the reading in romaji')).toBeVisible()
    release = 'next-'
    await page.evaluate(async () => {
      const registration = (await navigator.serviceWorker.getRegistration())!
      await registration.update()
      while (!registration.waiting) await new Promise((r) => setTimeout(r, 50))
      ;(window as { untouched?: boolean }).untouched = true
    })
    await expect(page.getByText('A new version of Kana is ready.')).toHaveCount(0) // not in a session
    await page.keyboard.press('Escape')
    await page.getByRole('button', { name: 'Update now' }).click()
    await page.waitForFunction(() => !(window as { untouched?: boolean }).untouched)
    await expect(page.getByRole('navigation', { name: 'Main' })).toBeVisible()
    const names = await page.evaluate(() => caches.keys())
    expect(names).toHaveLength(1)
    expect(names[0]).toContain('next-')
  })
})

test('the kana list used by the tests is complete', () => expect(kana).toHaveLength(46))
