export function sessionMinutes(stages: number[]): number {
  const total = stages.reduce((sum, value) => sum + value, 0)
  if (!total || total > 300 || stages.some(v => !Number.isInteger(v) || v <= 0)) {
    throw new RangeError('每段至少一分鐘，合計最多五小時')
  }
  return total
}

export type Stage = { seconds: number; beatHz: number; rampSeconds: number }
export type Plan = { centerHz: number; stages: Stage[] }

export function validatePlan({ centerHz, stages }: Plan): string {
  if (!stages.length) return '請新增至少一個階段'
  if (!(centerHz > 0 && centerHz < 24000)) return '中心頻率須介於 0 與 24,000 Hz 之間'
  let total = 0
  for (const [i, { seconds, beatHz, rampSeconds }] of stages.entries()) {
    const label = '第 ' + (i + 1) + ' 段'
    if (!Number.isInteger(seconds) || seconds < 1) return label + '時長須為正整數秒'
    total += seconds
    if (total > 18000) return '方案總長不能超過 300 分鐘'
    if (!Number.isInteger(rampSeconds) || rampSeconds < 0 || rampSeconds > seconds ||
        (i === 0 && rampSeconds !== 0)) return label + '漸變秒數超出範圍或非整數'
    if (!(beatHz > 0 && centerHz > beatHz / 2 && centerHz + beatHz / 2 < 24000))
      return label + '頻差須大於零，且兩個純音都須介於 0 與 24,000 Hz 之間'
  }
  return ''
}
