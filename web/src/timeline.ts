export function sessionMinutes(stages: number[]): number {
  const total = stages.reduce((sum, value) => sum + value, 0)
  if (!total || total > 300 || stages.some(v => !Number.isInteger(v) || v <= 0)) {
    throw new RangeError('每段至少一分鐘，合計最多五小時')
  }
  return total
}
