import { createHash } from 'node:crypto'
import { readdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join, relative, resolve } from 'node:path'
import { svelte } from '@sveltejs/vite-plugin-svelte'
import tailwindcss from '@tailwindcss/vite'
import type { Plugin } from 'vite'
import { defineConfig } from 'vitest/config'

/**
 * Writes dist/sw.js with the list of every built file. The cache version is a
 * hash of their contents, so it changes exactly when something they contain does.
 */
function serviceWorker(): Plugin {
  return {
    name: 'kana-service-worker',
    apply: 'build',
    writeBundle(options) {
      const dist = options.dir!
      const files = readdirSync(dist, { recursive: true, withFileTypes: true })
        .filter((entry) => entry.isFile() && entry.name !== '.gitkeep' && entry.name !== 'sw.js')
        .map((entry) => relative(dist, join(entry.parentPath, entry.name)).replaceAll('\\', '/'))
        .sort()
      const source = readFileSync(resolve(import.meta.dirname, 'src/sw.js'), 'utf8')
      const hash = createHash('sha256').update(source)
      for (const file of files) hash.update(file).update(readFileSync(join(dist, file)))
      const urls = files.map((file) => (file === 'index.html' ? '/' : `/${file}`))
      writeFileSync(
        join(dist, 'sw.js'),
        source
          .replace("'__VERSION__'", JSON.stringify(hash.digest('hex').slice(0, 12)))
          .replace("['__PRECACHE__']", JSON.stringify(urls)),
      )
    },
  }
}

export default defineConfig({
  plugins: [tailwindcss(), svelte(), serviceWorker()],
  resolve: {
    alias: {
      $kana: resolve(import.meta.dirname, '../internal/kana/kana.json'),
      $lib: resolve(import.meta.dirname, 'src/lib'),
    },
    // Component tests need Svelte's browser build.
    conditions: process.env.VITEST ? ['browser'] : undefined,
  },
  build: {
    target: 'es2023',
    // Inlined data: fonts would be blocked by our Content-Security-Policy.
    assetsInlineLimit: 0,
  },
  server: {
    fs: { allow: ['..'] },
    proxy: { '/api': 'http://127.0.0.1:8080' },
  },
  test: {
    environment: 'jsdom',
    include: ['tests/**/*.test.ts'],
    setupFiles: ['tests/setup.ts'],
  },
})
