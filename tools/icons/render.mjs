// Renders the PNG icons from their SVG sources with headless Chrome.
// Run from web/ (for its node_modules):  node ../tools/icons/render.mjs
import { createRequire } from 'node:module'
import { readFileSync, writeFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))
const icons = resolve(here, '../../web/public/icons')
const { chromium } = createRequire(resolve(process.cwd(), 'package.json'))('@playwright/test')

const browser = await chromium.launch({ channel: process.env.PLAYWRIGHT_CHANNEL || undefined })
const page = await browser.newPage()
const render = async (source, size, name) => {
  // iOS and maskable icons must not have transparent corners.
  const svg = readFileSync(source, 'utf8').replace('<svg ', `<svg width="${size}" height="${size}" `)
  await page.setViewportSize({ width: size, height: size })
  await page.setContent(`<style>*{margin:0}svg{display:block}</style>${svg}`)
  writeFileSync(resolve(icons, name), await page.screenshot({ omitBackground: true }))
}
await render(resolve(icons, 'icon.svg'), 192, 'icon-192.png')
await render(resolve(icons, 'icon.svg'), 512, 'icon-512.png')
await render(resolve(here, 'maskable.svg'), 512, 'maskable-512.png')
await render(resolve(here, 'maskable.svg'), 180, 'apple-touch-icon.png')
await browser.close()
