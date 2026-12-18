import AxeBuilder from '@axe-core/playwright'
import { expect, test } from '@playwright/test'
import { STUDIED, login } from './helpers'

const screens = {
  'small phone': { width: 320, height: 568 },
  phone: { width: 390, height: 844 },
  'phone landscape': { width: 844, height: 390 },
  tablet: { width: 820, height: 1180 },
  desktop: { width: 1280, height: 800 },
  wide: { width: 1920, height: 1080 },
}
const paths = ['/', '/chart', '/statistics', '/settings', '/practice?mode=hiragana', '/practice?mode=listening']

for (const [name, viewport] of Object.entries(screens)) {
  test(`fits a ${name}`, async ({ browser }) => {
    const touch = viewport.width < 900
    const context = await browser.newContext({ viewport, hasTouch: touch, isMobile: touch })
    const page = await context.newPage()
    await login(page, STUDIED)
    for (const path of paths) {
      await page.goto(STUDIED + path)
      await expect(page.locator('h1, .stage').first()).toBeVisible()
      await page.waitForLoadState('networkidle')
      const problems = await page.evaluate(() => {
        const found: string[] = []
        if (document.documentElement.scrollWidth > innerWidth) found.push(`page is ${document.documentElement.scrollWidth - innerWidth}px too wide`)
        for (const el of document.querySelectorAll<HTMLElement>('button, a, input:not([type=radio]), select')) {
          const r = el.getBoundingClientRect()
          if (r.width && r.height && !el.closest('p, small, .skip') && (r.width < 24 || r.height < 24)) found.push(`${el.outerHTML.slice(0, 60)} is only ${Math.round(r.width)}x${Math.round(r.height)}`)
        }
        return found
      })
      expect(problems, path).toEqual([])
    }
    await context.close()
  })
}

test('question, input and buttons stay visible above a phone keyboard', async ({ browser }) => {
  const context = await browser.newContext({ viewport: { width: 375, height: 375 }, hasTouch: true, isMobile: true })
  const page = await context.newPage()
  await login(page, STUDIED)
  await page.goto(`${STUDIED}/practice?mode=hiragana`)
  for (const part of [page.locator('.frame'), page.getByLabel('Type the reading in romaji'), page.getByRole('button', { name: 'I don’t know' })]) {
    await expect(part).toBeInViewport({ ratio: 1 })
  }
  expect((await page.locator('.frame .kana').boundingBox())!.height).toBeGreaterThan(60)
  await context.close()
})

for (const colorScheme of ['light', 'dark'] as const) {
  test(`has no accessibility violations (${colorScheme})`, async ({ browser }) => {
    const context = await browser.newContext({ colorScheme, reducedMotion: 'reduce' })
    const page = await context.newPage()
    const check = async (where: string) => {
      const { violations } = await new AxeBuilder({ page }).analyze()
      expect(violations.map((v) => `${where}: ${v.id} ${v.nodes.slice(0, 3).map((n) => n.target + ' ' + (n.any[0]?.message ?? '')).join(' | ')}`)).toEqual([])
    }
    await page.goto(STUDIED)
    await expect(page.getByLabel('Password')).toBeVisible()
    await check('login')
    await login(page, STUDIED)
    for (const path of paths) {
      await page.goto(STUDIED + path)
      await page.waitForLoadState('networkidle')
      await check(path)
    }
    await page.keyboard.press('?')
    await expect(page.getByText('It will come back in a moment', { exact: false })).toBeVisible()
    await check('feedback')
    await context.close()
  })
}
