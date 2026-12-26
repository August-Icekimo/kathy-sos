<script lang="ts">
  import Editor from './Editor.svelte'
  let editor = $state<Editor>()
  let custom = $state(false)
  const modes = [
    { id: 'binaural', name: '耳機', title: '雙耳節拍', detail: '左耳 197 Hz · 右耳 203 Hz' },
    { id: 'monaural', name: '喇叭', title: '單耳拍頻', detail: '左右聲道各含 197 Hz 與 203 Hz' }
  ]
  let mode = $state(modes[0])
  let sweep = $state(false)
  let audio = $state<HTMLAudioElement>()
  let playing = $state(false)
  let failed = $state(false)

  function stop() {
    editor?.stop()
    audio?.pause()
    playing = false
    if (audio) audio.currentTime = 0
  }

  async function toggle() {
    if (!audio) return
    if (!audio.paused) return stop()
    failed = false
    try { await audio.play() }
    catch (error) {
      if (!(error instanceof DOMException && error.name === 'AbortError')) failed = true
    }
  }
</script>

<section>
  <header>Kathy <span>Stream of Serenity</span></header>
  {#if !custom}
    <svg viewBox="0 0 340 165" aria-hidden="true">
      <defs>
        <linearGradient id="sun" x2="0" y2="1">
          <stop stop-color="#ffdaaa"/><stop offset="1" stop-color="#f39371"/>
        </linearGradient>
      </defs>
      <circle cx="170" cy="78" r="56" fill="url(#sun)" />
      <path fill="#285359" d="M0 72 Q46 35 139 89 T340 55 V165 H0"/>
      <path fill="#153a41" d="M0 98 Q50 116 175 85 T340 92 V165 H0"/>
      <path fill="#0c2126" d="M0 103 H340 V165 H0"/>
      {#each [60,38,48,26,17,6] as width, i}
        <path d={'M'+(170-width)+' '+(108+i*8)+' h'+width*2} stroke="#ffd2a1" opacity={0.8-i*0.12}/>
      {/each}
    </svg>
  {:else}
    <button onclick={() => { stop(); custom = false }}>‹ 返回範例</button>
  {/if}
  <div role="group" aria-label="播放設備">
    {#each modes as item}
      <button aria-pressed={mode.id === item.id} onclick={() => {
        stop()
        failed = false
        mode = item
      }}>{item.name}</button>
    {/each}
  </div>
  <article hidden={!custom} aria-label="個人方案">
    <Editor bind:this={editor} mono={mode.id === 'monaural'} />
  </article>
  {#if !custom}
    <div role="group" aria-label="頻差方案">
      {#each [false, true] as value}
        <button aria-pressed={sweep === value} onclick={() => {
          stop()
          failed = false
          sweep = value
        }}>{value ? '三段漸變' : '固定頻差'}</button>
      {/each}
    </div>
    <h1>{mode.title} · {sweep ? '10 → 16 → 6 Hz' : '6 Hz'}</h1>
    <p>{sweep ? '中心 200 Hz · 第 3 秒與第 8 秒開始漸變' : mode.detail}</p>
    <audio bind:this={audio} src={'/' + mode.id + (sweep ? '-sweep.wav' : '.wav')} preload="none"
      onplaying={() => playing = !audio?.paused} onpause={() => playing = !audio?.paused}
      onended={() => playing = false}></audio>
    <button class="listen" onclick={toggle}>{playing ? '停止試聽' : sweep ? '試聽 12 秒' : '試聽 6 秒'}</button>
    <small role="status">{failed ? '無法播放，請檢查試聽音檔。' : '純音測試 · 請先調低音量'}</small>
    <button onclick={() => { stop(); failed = false; custom = true }}>編輯我的方案 ›</button>
  {/if}
</section>

<style>
  section { color:#f4f0dd; font:16px system-ui,sans-serif; text-align:center; width:min(86%,360px); margin:auto; padding:clamp(24px,8vh,90px) 0 }
  header { font:italic 44px Georgia,serif }
  span,small { display:block; color:#adc8c2; font:14px system-ui; letter-spacing:1px; margin-top:10px }
  svg { margin:25px 0; width:100% }
  div { display:flex; padding:4px; background:#16373d; border-radius:30px }
  article + div { margin-top:10px }
  button { border:none; background:transparent; color:#cfe3de; font:inherit; padding:13px; flex:1; cursor:pointer; border-radius:30px }
  [aria-pressed=true] { background:#35615f; color:white }
  h1 { margin:32px 0 6px; font-size:24px; font-weight:500 }
  p { color:#adc8c2; margin:0 0 30px }
  .listen { background:#ffce9f; color:#152d32; font-weight:bold; width:100% }
  small { margin-top:18px }
</style>
