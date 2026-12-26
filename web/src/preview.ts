import { validatePlan, type Plan } from './timeline'

export const rate = 48000
export const previewLimit = 12

// Start at the previous target so a later transition can be heard in isolation.
export function renderPreview(plan: Plan, start: number, mono: boolean) {
  const error = validatePlan(plan)
  if (error || !plan.stages[start]) throw new RangeError(error || '請選擇試聽階段')
  const stages = plan.stages.slice(start)
  const frames = rate * Math.min(previewLimit, stages.reduce((n, s) => n + s.seconds, 0))
  const left = new Float32Array(frames)
  const right = new Float32Array(frames)
  const fade = rate / 10
  const step = 2 * Math.PI / rate
  let previous = plan.stages[start - 1]?.beatHz ?? 0
  let l = 0, r = 0, frame = 0
  for (const stage of stages) {
    const ramp = stage.rampSeconds * rate
    const count = Math.min(stage.seconds * rate, frames - frame)
    for (let i = 0; i < count; i++, frame++) {
      const gain = 0.06 * Math.min(fade, frame, frames - 1 - frame) / fade
      const a = gain * Math.sin(l), b = gain * Math.sin(r)
      left[frame] = mono ? (a + b) / 2 : a
      right[frame] = mono ? left[frame] : b
      // Same midpoint smoothstep and continuous phase as internal/tone.
      const x = i < ramp ? (i + 0.5) / ramp : 1
      const half = (previous + (stage.beatHz - previous) * x * x * (3 - 2 * x)) / 2
      l += step * (plan.centerHz - half)
      r += step * (plan.centerHz + half)
      if (l >= Math.PI * 2) l -= Math.PI * 2
      if (r >= Math.PI * 2) r -= Math.PI * 2
    }
    if (frame === frames) break
    previous = stage.beatHz
  }
  return { left, right }
}
