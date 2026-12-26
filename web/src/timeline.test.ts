import { expect, test } from 'vitest'
import { sessionMinutes } from './timeline'

test('example and five-hour limit', () => {
  expect(sessionMinutes([5, 10, 120])).toBe(135)
  expect(sessionMinutes([300])).toBe(300)
  for (const stages of [[], [301], [299, 2], [0], [-1, 5], [1.2]]) {
    expect(() => sessionMinutes(stages)).toThrow(RangeError)
  }
})
