import { test, expect } from '@playwright/test'

test('switching output stops playback and changes sample', async ({ page }) => {
  await page.goto('/')
  const audio = page.locator('audio')
  const play = page.getByRole('button', {name:'試聽 6 秒'})
  await play.click()
  await expect(audio).toHaveJSProperty('paused', false)
  await page.getByRole('button', {name:'喇叭'}).click()
  await expect(audio).toHaveJSProperty('paused', true)
  await expect(audio).toHaveAttribute('src', '/monaural.wav')
  await expect(play).toBeVisible()
  await play.click()
  await page.getByRole('button', {name:'停止試聽'}).click()
  await expect(audio).toHaveJSProperty('paused', true)
})
