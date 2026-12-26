<script lang="ts">
  import Playback from './Playback.svelte'
  import { onDestroy } from 'svelte'
  import { validatePlan, type Plan } from './timeline'
  import { previewLimit, rate, renderPreview } from './preview'
  import sweep from '../../examples/sweep.json'

  let { mono }: { mono: boolean } = $props()
  const key = 'kathy.plan.v1'
  let message = $state('')
  function load(): Plan {
    try {
      const stored = localStorage.getItem(key)
      if (stored) {
        const data = JSON.parse(stored)
        if (Array.isArray(data.stages) && Number.isFinite(data.centerHz) &&
            data.stages.every((s: Plan['stages'][number]) => Number.isFinite(s.beatHz)) &&
            !validatePlan(data)) {
          message = '已載入這台裝置的方案'
          return data
        }
        message = '儲存的方案無效，已載入範例'
      }
    } catch { message = '無法讀取本機方案，已載入範例' }
    return { centerHz: sweep.centerHz, stages: sweep.stages.map(s => ({ ...s, rampSeconds: s.rampSeconds ?? 0 })) }
  }

  let plan = $state<Plan>(load())
  let start = $state(0)
  let error = $derived(validatePlan(plan))
  let total = $derived(plan.stages.reduce((n, s) => n + s.seconds, 0))
  let length = $derived(Math.min(previewLimit, plan.stages.slice(start).reduce((n, s) => n + s.seconds, 0)))
  let context: AudioContext | undefined
  let source = $state.raw<AudioBufferSourceNode>()

  let playback: Playback
  export function stop() {
    playback.stop()
    stopPreview()
  }
  function stopPreview() {
    source?.stop()
    source = undefined
  }
  function edit() {
    stop()
    message = '變更尚未儲存'
  }
  function remove(index: number) {
    edit()
    plan.stages.splice(index, 1)
    plan.stages[0].rampSeconds = 0
    start = 0
  }
  function save() {
    if (error) return
    try {
      localStorage.setItem(key, JSON.stringify(plan))
      message = '已儲存到這台裝置的瀏覽器'
    } catch { message = '無法儲存，請確認瀏覽器允許本機儲存' }
  }
  async function listen() {
    if (source) return stopPreview()
    playback.stop()
    if (error) return
    try {
      context ??= new AudioContext()
      const ready = context.resume()
      const { left, right } = renderPreview(plan, start, mono)
      const buffer = context.createBuffer(2, left.length, rate)
      buffer.copyToChannel(left, 0)
      buffer.copyToChannel(right, 1)
      const node = context.createBufferSource()
      node.buffer = buffer
      node.connect(context.destination)
      node.onended = () => { if (source === node) source = undefined }
      source = node
      node.start()
      await ready
    } catch {
      stop()
      message = '試聽失敗，請確認瀏覽器允許播放音訊'
    }
  }

  onDestroy(() => { stop(); void context?.close() })
</script>

<svelte:document onvisibilitychange={() => { if (document.hidden) stopPreview() }} />
<h1>我的方案</h1>
<p>{error ? '每段至少 1 秒' : '合計 ' + Math.floor(total / 60) + ' 分 ' + total % 60 + ' 秒'} · 上限 300 分鐘</p>
<form oninput={edit} onsubmit={e => { e.preventDefault(); save() }}>
  {#each plan.stages as stage, i}
    <fieldset>
      <legend>第 {i + 1} 段</legend>
      <div>
        <label>時長 (秒)<input type="number" min="1" max="18000" required bind:value={stage.seconds}/></label>
        <label>頻差 (Hz)<input type="number" step="any" required bind:value={stage.beatHz}/></label>
        <label>漸變 (秒)<input type="number" min="0" max={stage.seconds} required disabled={!i} bind:value={stage.rampSeconds}/></label>
      </div>
      <button type="button" aria-label={'刪除第 ' + (i+1) + ' 段'} disabled={plan.stages.length === 1}
        onclick={() => remove(i)}>刪除</button>
    </fieldset>
  {/each}
  <button type="button" disabled={!!error || total >= 18000} onclick={() => {
    edit()
    plan.stages.push({ seconds: Math.min(60, 18000 - total), beatHz: 6, rampSeconds: 0 })
  }}>＋ 新增階段</button>
  <details>
    <summary>進階設定 · 中心 {plan.centerHz ?? '—'} Hz</summary>
    <label>全域中心頻率 (Hz)<input type="number" step="any" required bind:value={plan.centerHz}/></label>
  </details>
  <p>漸變計入該段時長，從上一段頻差開始。首段固定為 0 秒漸變。</p>
  <button class="save" disabled={!!error}>儲存至本機</button>
</form>
<small role="status">{error || message || '目前使用三段漸變範例'}</small>
<Playback bind:this={playback} {plan} {mono} disabled={!!error} beforePlay={stopPreview} />
<label>試聽起點
  <select bind:value={start} onchange={stopPreview}>
    {#each plan.stages as _, i}<option value={i}>第 {i + 1} 段</option>{/each}
  </select>
</label>
<button class="listen" disabled={!!error} onclick={listen}>
  {source ? '停止試聽' : error ? '試聽' : '試聽 ' + length + ' 秒'}
</button>
<p>前景試聽最多 {previewLimit} 秒 · 請先調低音量</p>

<style>
  h1 { font-size:23px; font-weight:500; margin:22px 0 0 }
  p,small { color:#adc8c2; font-size:14px; display:block; margin:8px 0 16px }
  fieldset { position:relative; border:1px solid #35615f; border-radius:16px; padding:12px; margin:12px 0 0; min-width:0; text-align:left }
  legend { color:#ffce9f; padding:0 6px }
  div { display:grid; grid-template-columns:repeat(3,minmax(0,1fr)); gap:8px }
  label { display:block; font-size:14px; color:#cfe3de }
  input,select { box-sizing:border-box; border:1px solid #416968; border-radius:9px; width:100%; font:16px system-ui; background:#16373d; color:white; padding:10px 6px; margin-top:5px }
  button,summary { color:#cfe3de; background:none; cursor:pointer; border:none; font:inherit; padding:12px }
  fieldset button { position:absolute; right:6px; top:-28px; font-size:14px; background:#0c2126; padding:6px 10px }
  .save,.listen { width:100%; border-radius:30px; background:#35615f; color:white }
  .listen { background:#35615f; color:white; font-weight:bold; margin-top:14px }
  :disabled { opacity:0.5; cursor:default }
</style>
