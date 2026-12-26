import { expect, test } from 'vitest'
import { renderPreview, rate } from './preview'
import sweep from '../../examples/sweep.json'

const plan = { centerHz: sweep.centerHz, stages: sweep.stages.map(s => ({ ...s, rampSeconds: s.rampSeconds ?? 0 })) }

test('actual preview samples follow the integrated sweep in both modes', () => {
  const { left, right } = renderPreview(plan, 0, false)
  const mono = renderPreview(plan, 0, true)
  expect(left.length).toBe(12 * rate)
  function integral(t: number, duration: number) {
    const x = Math.max(0, Math.min(1, t / duration))
    return duration * (x ** 3 - x ** 4 / 2) + Math.max(0, t - duration)
  }
  let error = 0
  for (let i = 0; i < left.length; i++) {
    const t = i / rate
    const cycles = 10 * t + 6 * integral(t - 3, 3) - 10 * integral(t - 8, 2)
    const gain = 0.06 * Math.min(1, t * 10, (left.length - 1 - i) * 10 / rate)
    const a = gain * Math.sin(2 * Math.PI * (200 * t - cycles / 2))
    const b = gain * Math.sin(2 * Math.PI * (200 * t + cycles / 2))
    error = Math.max(error, Math.abs(left[i] - a), Math.abs(right[i] - b),
      Math.abs(mono.left[i] - (a + b) / 2), Math.abs(mono.right[i] - mono.left[i]))
  }
  expect(error).toBeLessThan(1e-7)
})

test('later preview starts at preceding target and bounds memory for five hours', () => {
  const long = { centerHz: 300, stages: [plan.stages[0], { seconds: 17997, beatHz: 16, rampSeconds: 30 }] }
  const { left } = renderPreview(long, 1, false)
  expect(left.length).toBe(12 * rate)
  expect(left[12000]).toBeCloseTo(-0.06, 5)
  expect(renderPreview(plan, 2, false).left.length).toBe(4 * rate)
})
