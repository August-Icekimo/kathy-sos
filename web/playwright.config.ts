import { defineConfig } from '@playwright/test'

const baseURL = 'http://127.0.0.1:8098'
export default defineConfig({
  testDir: 'tests',
  webServer: { command: '../bin/kathy -scan=false', url: baseURL + '/api/health' },
  use: { baseURL, viewport: { width: 390, height: 844 },
    launchOptions: { executablePath: process.env.CHROMIUM_PATH } }
})
