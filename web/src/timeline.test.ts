import { validatePlan } from './timeline'
import { expect, test } from 'vitest'
import { sessionMinutes } from './timeline'

test('example and five-hour limit', () => {
  expect(sessionMinutes([5, 10, 120])).toBe(135)
  expect(sessionMinutes([300])).toBe(300)
  for (const stages of [[], [301], [299, 2], [0], [-1, 5], [1.2]]) {
    expect(() => sessionMinutes(stages)).toThrow(RangeError)
  }
})


test('timeline matches the renderer limits, including full-stage transitions', () => {
  const first = { seconds: 1, beatHz: 6, rampSeconds: 0 }
  const last = { seconds: 17999, beatHz: 10.5, rampSeconds: 17999 }
  expect(validatePlan({ centerHz: 200, stages: [first, last] })).toBe('')
  for (const stages of [
    [], [last], [first, last, first], [first, { ...last, seconds: 1 }],
    ...[0, 1.5, NaN].map(seconds => [{ ...first, seconds }]),
    ...[0, -1, 400, Infinity].map(beatHz => [{ ...first, beatHz }]),
    ...[-1, 0.5, NaN].map(rampSeconds => [first, { ...first, rampSeconds }])
  ]) {
    expect(validatePlan({ centerHz: 200, stages })).toBeTruthy()
  }
  for (const centerHz of [3, 23997, NaN]) {
    expect(validatePlan({ centerHz, stages: [first] })).toBeTruthy()
  }
})
