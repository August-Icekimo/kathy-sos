<script lang="ts">
  import lockTest from '../../examples/lock-test.json'
  import type { Plan } from './timeline'

  let { plan, mono, disabled, beforePlay }: {
    plan: Plan
    mono: boolean
    disabled: boolean
    beforePlay: () => void
  } = $props()

  let format = $state('hls')
  let compressed = $state(false)
  let unsupported = $state(false)
  let testing = $state(false)
  let current = $derived(testing ? lockTest : plan)
  let player: HTMLAudioElement
  let active = $state(false)
  let failed = $state(false)
  let elapsed = $state(0)
  let stage = $derived.by(() => {
    let end = 0
    for (const [i, s] of current.stages.entries()) {
      end += s.seconds
      if (elapsed < end) return i + 1
    }
    return current.stages.length
  })

  export function stop() {
    failed = false
    unsupported = false
    if (!active) return
    active = false
    testing = false
    player.pause()
    player.removeAttribute('src')
    player.load()
    elapsed = 0
  }

  function fail() {
    if (!active) return
    stop()
    failed = true
  }

  function play(test = false, hls = false) {
    if (disabled && !test) return
    beforePlay()
    failed = false
    unsupported = hls && !player.canPlayType('application/vnd.apple.mpegurl')
    if (unsupported) return
    testing = test
    compressed = hls
    const values = {
      mode: mono ? 'monaural' : 'binaural',
      center: String(current.centerHz),
      stages: current.stages.map(s => [s.seconds, s.beatHz, s.rampSeconds].join(',')).join(';')
    }
    active = true
    if (!hls) {
      player.src = '/demo.wav?' + new URLSearchParams(values)
    } else if (test) {
      player.src = '/hls/' + values.mode + '/index.m3u8'
    } else {
      player.src = '/tones/' + values.mode + '/' + values.center + '/' + values.stages + '/index.m3u8'
    }
    player.play().catch(error => {
      if (error.name !== 'AbortError') fail()
    })
  }
</script>

<section aria-label="完整播放">
  <p>{testing ? (compressed ? 'AAC／HLS · 2 分鐘' : 'WAV 鎖屏測試 · 2 分鐘') : (format === 'hls' ? 'AAC／HLS' : 'WAV') + ' · 從第 1 段開始'} · {mono ? '喇叭' : '耳機'}</p>
  <audio controls preload="none" hidden={!active} aria-label="完整方案音訊" bind:this={player}
    ontimeupdate={() => elapsed = player.currentTime}
    onerror={fail} onended={stop}></audio>
  {#if active}
    <p>第 {stage} 段／共 {current.stages.length} 段 · 目標 {current.stages[stage-1]?.beatHz} Hz</p>
    <button onclick={stop}>停止完整播放</button>
  {:else}
    <label>完整播放格式
      <select bind:value={format} onchange={() => { unsupported = false; failed = false }}>
        <option value="hls">AAC／HLS · 約 59 MB／小時</option>
        <option value="wav">WAV · 約 691 MB／小時</option>
      </select>
    </label>
    <button disabled={disabled} onclick={() => play(false, format === 'hls')}>播放完整方案</button>
    <button class="test" onclick={() => play(true)}>WAV 鎖屏測試 · 2 分鐘</button>
    <button class="test" onclick={() => play(true, true)}>AAC／HLS 鎖屏測試 · 2 分鐘</button>
  {/if}
  {#if unsupported}<p role="alert">此瀏覽器未提供原生 HLS 播放，可手動選擇 WAV 完整播放。</p>{/if}
  {#if failed}<p role="alert">無法播放，請確認與 Kathy 主機的連線及格式支援後重試。</p>{/if}
  <p>請先調低音量。完整播放會將合成參數送到主機，建議使用 Wi-Fi。</p>
</section>

<style>
  section { border-top:1px solid #35615f; margin-top:22px; padding-top:8px }
  audio { width:100% }
  label { color:#adc8c2; font-size:14px }
  select { width:100%; padding:10px; margin:6px 0 14px; border:1px solid #416968; background:#16373d; border-radius:10px; color:white; font:16px system-ui }
  p { color:#adc8c2; font-size:14px; line-height:1.6; margin:10px 0 }
  button { width:100%; border:0; background:#ffce9f; color:#152d32; cursor:pointer; font:inherit; font-weight:bold; padding:13px; border-radius:30px }
  .test { background:none; color:#cfe3de; font-weight:400; margin-top:4px }
  button:disabled { opacity:0.5; cursor:default }
</style>
