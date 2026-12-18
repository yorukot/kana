import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { expect, type Page } from '@playwright/test'

export const PASSWORD = 'correct horse'
export const FRESH = 'http://127.0.0.1:9201'
export const STUDIED = 'http://127.0.0.1:9202'

export const kana = JSON.parse(readFileSync(resolve(import.meta.dirname, '../../internal/kana/kana.json'), 'utf8')) as {
  id: string
  hiragana: string
  katakana: string
  romaji: string
  sound: string
}[]

export async function login(page: Page, base: string) {
  await page.goto(base)
  await page.getByLabel('Password').fill(PASSWORD)
  await page.keyboard.press('Enter')
  await expect(page.getByRole('navigation', { name: 'Main' })).toBeVisible()
}

/** Waits until the service worker has stored the app and controls the page. */
export async function installed(page: Page) {
  await page.evaluate(async () => {
    await navigator.serviceWorker.ready
    if (!navigator.serviceWorker.controller) await new Promise((r) => navigator.serviceWorker.addEventListener('controllerchange', r, { once: true }))
  })
}

/** Reads the question on screen. Undefined for a sound, which shows nothing. */
export async function question(page: Page) {
  const glyph = (await page.locator('.frame .kana').count()) ? (await page.locator('.frame .kana').textContent())!.trim() : ''
  return kana.find((k) => k.hiragana === glyph || k.katakana === glyph)
}

/** Answers until the session ends. answer() decides what to type. */
export async function play(page: Page, answer: (romaji: string, n: number) => string, limit = 200) {
  const asked: string[] = []
  for (let n = 0; n < limit; n++) {
    if (await page.getByRole('button', { name: 'Back to today' }).isVisible()) return asked
    const intro = page.getByRole('button', { name: 'Got it' })
    if (await intro.isVisible()) {
      await page.keyboard.press('Enter')
      continue
    }
    const k = await question(page)
    asked.push(k?.id ?? 'sound')
    await page.getByLabel('Type the reading in romaji').fill(k ? answer(k.romaji, n) : 'a')
    await page.keyboard.press('Enter')
    await expect(page.getByText(/^(Correct|Not quite\.)$/)).toBeVisible()
    await page.keyboard.press('Enter')
    await expect(page.getByText(/^(Correct|Not quite\.)$/)).toBeHidden()
  }
  throw new Error('the session did not end')
}
