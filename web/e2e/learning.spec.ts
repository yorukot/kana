import { expect, test } from '@playwright/test'
import { FRESH, PASSWORD, kana, login, play } from './helpers'

test.describe.configure({ mode: 'serial' })

test('only the right password opens the app', async ({ page }) => {
  await page.goto(`${FRESH}/statistics`)
  await expect(page.locator('input')).toHaveCount(1)
  await page.getByLabel('Password').fill('wrong')
  await page.getByRole('button', { name: 'Log in' }).click()
  await expect(page.getByRole('alert')).toHaveText(/not right|wrong|incorrect/i)
  expect((await page.request.get(`${FRESH}/api/dashboard`)).status()).toBe(401)
  await page.getByLabel('Password').fill(PASSWORD)
  await page.keyboard.press('Enter')
  await expect(page.getByText('There is nothing to measure yet.', { exact: false })).toBeVisible()
  const [cookie] = await page.context().cookies()
  expect(cookie).toMatchObject({ httpOnly: true, sameSite: 'Lax' })
})

test('a beginner learns the first five characters', async ({ page }) => {
  await login(page, FRESH)
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Your first 5 characters')
  await page.keyboard.press('Enter')
  await expect(page.getByText('New hiragana character')).toBeVisible()
  await expect(page.locator('.reading')).toHaveText('a')

  // One mistake on the third question; it has to come back.
  let missed = ''
  const asked = await play(page, (romaji, n) => {
    if (!missed && n > 4) {
      missed = romaji
      return romaji === 'a' ? 'i' : 'a'
    }
    return romaji
  })
  expect(new Set(asked)).toEqual(new Set(['a', 'i', 'u', 'e', 'o']))
  expect(asked.filter((id) => id === missed).length).toBeGreaterThanOrEqual(3)
  await expect(page.getByText('Worth another look')).toBeVisible()

  await page.getByRole('button', { name: 'Back to today' }).click()
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Done for today')
  await expect(page.getByText('5 of 46 learned')).toBeVisible()
})

test('progress is on the server and extra characters are optional', async ({ browser }) => {
  const page = await browser.newPage() // another device
  await login(page, FRESH)
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Done for today')
  await page.getByRole('button', { name: 'Learn 5 more anyway' }).click()
  await expect(page.locator('.frame .kana')).toHaveText('か')
  await page.keyboard.press('Escape')

  await page.getByRole('link', { name: 'Chart' }).click()
  await page.getByRole('button', { name: /^あ, a\. Learned/ }).click()
  await expect(page.getByText(/Right/).first()).toBeVisible()
  await page.getByRole('link', { name: 'Statistics' }).click()
  await expect(page.getByRole('heading', { name: 'Answered right' })).toBeVisible()
  await page.close()
})

test('settings are kept', async ({ page }) => {
  await login(page, FRESH)
  await page.getByRole('link', { name: 'Settings' }).click()
  await page.getByRole('radio', { name: 'Dark' }).click()
  await page.getByRole('radio', { name: 'Mincho' }).click()
  await page.getByLabel(/New characters per day/).fill('9')
  await page.keyboard.press('Tab')
  await expect(page.getByRole('status').filter({ hasText: 'Saved' })).toBeVisible()
  await page.reload()
  await expect(page.getByLabel(/New characters per day/)).toHaveValue('9')
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
  await expect(page.locator('html')).toHaveAttribute('data-kana', 'mincho')
})

test('every recording decodes, is short and is not silent', async ({ page }) => {
  await login(page, FRESH)
  const sounds = [...new Set(kana.map((k) => k.sound))]
  expect(sounds).toHaveLength(45)
  const bad = await page.evaluate(async (sounds) => {
    const context = new AudioContext()
    const problems: string[] = []
    for (const voice of ['clear', 'archive'])
      for (const sound of sounds) {
        const response = await fetch(`/audio/${voice}/${sound}.mp3`)
        if (response.headers.get('content-type') !== 'audio/mpeg') {
          problems.push(`${voice}/${sound}: ${response.status}`)
          continue
        }
        const buffer = await context.decodeAudioData(await response.arrayBuffer())
        const peak = buffer.getChannelData(0).reduce((m, v) => Math.max(m, Math.abs(v)), 0)
        if (buffer.duration < 0.15 || buffer.duration > 1.2 || peak < 0.1 || peak > 1) problems.push(`${voice}/${sound}: ${buffer.duration.toFixed(2)} s, peak ${peak.toFixed(2)}`)
      }
    return problems
  }, sounds)
  expect(bad).toEqual([])
})
