# Kathy 技術選型

Kathy 的核心需求是讓手機使用者選好音樂與節拍後，能收起手機持續聆聽。每段方案最長 300 分鐘。為了讓小規模自架服務容易維護，採用模組化單體，以 Go 提供網頁與 API，將影音格式處理交給 FFmpeg 工具鏈。

## 已採用的開發與測試框架

| 範圍 | 選擇 | 理由與目前實作 |
|---|---|---|
| 行動介面 | Svelte 5、TypeScript、Vite、原生 CSS | 介面只需少量狀態。Vite 產出靜態檔，Svelte 控制設備切換與試聽，瀏覽器用原生 audio 元素播放 |
| 服務 | Go、net/http、Chi、embed | 將前端與生成的試聽音檔打包成單一執行檔。用標準 HTTP 檔案處理支援 Range，Chi 管理路由 |
| 音訊工具 | FFmpeg、FFprobe | 建置時由 Go 逐樣本合成固定頻差與平滑漸變，FFmpeg 封裝成四段 48 kHz 立體聲 WAV，測試時確認編碼。測試不依賴私人媒體 |
| 程式測試 | Go testing、httptest、Vitest、svelte-check | 驗證路由、部分內容讀取、方案時間上限與前端型別 |
| 聲學測試 | Python、NumPy、SciPy | 獨立分析實際輸出，檢查左右聲道主峰、對側漏音及音量包絡。Python 僅用於測試 |
| 端對端與 CI | Playwright、Make、GitHub Actions | 在手機尺寸的 Chromium 視窗測試播放、切換與停止。本機和 CI 共用 make check |

開發環境需求與指令見 [README](../README.md#本機開發)。確切依賴版本由 [Go 模組](../go.mod)、[前端鎖定檔](../web/package-lock.json)和[聲學測試依賴](../tests/acoustic/requirements.txt)記錄。

## 已選定方向，尚待實作

- **媒體來源**採唯讀目錄。由 FFprobe 辨識 MP3 與 MP4 的音軌，FFmpeg 取用音訊，保留原始檔。Kathy 不依賴 Jellyfin，也不另設媒體管理服務。
- **音訊路徑**規劃以前景 Web Audio API 即時試聽參數，正式播放由 Go 管理時間軸及 FFmpeg 工作階段，輸出混合好的立體聲串流。這可減少鎖屏後對瀏覽器即時合成的依賴。代價是調整音量與頻差時會有緩衝延遲，須實測。
- **個人資料**以 SQLite 保存偏好、方案與播放進度，透過 sqlc 產生 Go 查詢程式碼。小規模部署可省去獨立資料庫服務。個人資料與唯讀媒體分開存放。
- **前後端契約**以 OpenAPI 描述私人媒體與工作階段 API。登入與白名單由獨立閘道維護，Kathy 驗證身分並隔離個人資料。變更需求交由[閘道專屬維護者](../docs/integration/secure-gateway.md)處理。
- **行動端與部署**規劃 Web App Manifest、Service Worker 與 Rootless Podman、systemd Quadlet。正式部署前需確認私人內容的快取政策、認證續期與程序回收。

## 何時重新評估

1. **Go 與 Rust**。Go 先負責 HTTP、並行連線及子程序管理。若量測發現時間軸合成無法滿足相位連續性或負載需求，或需要前後端共用同一套 DSP，再評估 Rust 與 WebAssembly。
2. **串流格式**。以解碼後的左右聲道頻譜、混音延遲與頻寬比較候選編碼。現有 WAV 測試只驗證合成範例，不能代表有損編碼後的聲道分離。
3. **手機背景播放**。在 Android、iPhone、iPad 各自驗證五小時鎖屏、來電、換網與暫停續播。若網頁播放器無法穩定恢復，再評估原生背景音訊服務。
