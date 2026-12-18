import { defineConfig } from '@playwright/test'

// Two real servers: one with an empty database and one with simulated history.
const server = (name: string, port: number, prepare = '') => ({
  command: `rm -rf test-results/data/${name} && mkdir -p test-results/data/${name} && ${prepare} ../kana --data-dir test-results/data/${name} --port ${port}`,
  url: `http://127.0.0.1:${port}/api/health`,
  env: { KANA_PASSWORD: 'correct horse' },
  reuseExistingServer: false,
})

const channel = process.env.PLAYWRIGHT_CHANNEL ?? 'chrome'

export default defineConfig({
  testDir: 'e2e',
  outputDir: 'test-results/output',
  workers: 1, // the tests share the servers' state
  reporter: 'list',
  use: {
    ...(channel ? { channel } : {}),
    timezoneId: 'Asia/Taipei',
    launchOptions: { args: ['--autoplay-policy=no-user-gesture-required'] },
  },
  webServer: [
    server('fresh', 9201),
    server('studied', 9202, '(cd .. && go run ./tools/seed -days 30 web/test-results/data/studied/kana.db) &&'),
  ],
})
