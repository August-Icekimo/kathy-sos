# Kathy 開發交接｜v0.5 曲庫索引

**下一個目標是讓已授權的使用者在手機上選曲並播放。** 目前能聽完整的合成節拍，曲庫已建立本機索引。網頁尚未提供登入、私人曲目查詢、音樂播放或混音。

## 接手先看

1. 從儲存庫根目錄開啟 Codex，先讀 [AGENTS.md](../AGENTS.md)。本次歸檔包含 v0.3 至 v0.5 的開發成果與交接文件。從 `main` 建立新工作目錄時，請依 [README](../README.md#本機開發) 準備工具。私人來源設定、SQLite 索引與本機建置產物不隨 Git 同步。
2. 先確認本機狀態。下列指令都不會掃描 NAS。一般 `git diff` 看不到未追蹤檔的內容，需另外檢查。保留現有修改，避免兩個工作階段同時改同一批檔案。
3. 交接時既有試聽程序仍在監聽 8098，執行檔與磁碟上的新版不同。SQLite 首次建庫已由單次索引指令完成。重新建置不會更新執行中的程序。接手時請重新確認服務狀態，閱讀交接文件無須重啟服務。

```bash
git status -sb
git log -1 --oneline
git diff --stat
git ls-files --others --exclude-standard
git check-ignore .kathy/sources.json .kathy/library.sqlite
```

### 可貼給新 Codex 的第一則訊息

> 請先讀 AGENTS.md、docs/handoff.md 和 docs/integration/secure-gateway.md，核對目前分支、工作區異動和未追蹤檔。以現有 v0.5 為基礎，概述下一步、風險及待確認的管理參數。先整理私人曲庫的拒絕測試與需要 Gateway 維護者回答的問題。這一輪只做盤點，不改閘道、不重啟服務、不掃描 NAS、不向其他 Agent 傳訊。

## 已決定的方向

| 項目 | 實作與限制 |
|---|---|
| 行動播放器 | 純音訊、低干擾。每份方案最多 300 分鐘。預設中心 200 Hz，可調每段頻差、時長與漸變。前景試聽最多 12 秒，瀏覽器只存一份方案。 |
| 完整播放 | 預設 AAC-LC 128 kbps、48 kHz 立體聲、HLS／fMP4。主機按需生成約 6 秒的片段。瀏覽器不支援時可手動選 WAV，不自動增加流量。 |
| 曲庫 | 主機本機 SQLite，啟用 WAL。音樂保留在唯讀 NFS。來源可追加，預設遞迴，可逐個關閉。FFprobe 只取音軌和必要標籤。 |
| 增量更新 | 服務啟動後由獨立程序掃描，成功後不輪詢。以來源、相對路徑、檔案大小與修改時間比對。逐來源交易提交，掃描時不持有寫入交易。 |
| NAS 維護 | 維護可能中斷 20 分鐘以上。90 秒無進展標為離線，保留舊索引。等阻塞讀取返回後才重試，間隔為 1、2、4、5 分鐘，之後每 5 分鐘。狀態代表上次掃描，播放時仍需處理失聯。 |

本機私有設定與資料庫位於 `.kathy/`，均已排除於 Git 和網頁資源之外。不要複製到交接訊息、測試資料、前端建置目錄或提交內容。無須提供 NAS 密碼。新環境沒有此目錄仍可進行合成音測試。

## 下一個可測版本的建議順序

1. **定義拒絕行為。** 目前私人路由不存在，回傳 404。先與 Gateway 維護者確認[介接草案](integration/secure-gateway.md)，再以生成資料和測試身分撰寫失敗測試，通過後才串接私人資料。現有公開合成音路由沒有身分驗證，不能直接用來提供曲庫。
2. **實作最小曲庫。** 只查詢可用來源與有效音軌。客戶端傳曲目及音軌識別碼，伺服器依設定解析相對路徑。避免在回應與日誌揭露絕對路徑。資料夾瀏覽、標籤分類、搜尋和管理介面參數先與使用者討論。
3. **先打通一首歌。** 用生成的 MP3 與含多音軌的 MP4 驗證選曲、只輸出音訊、播放、暫停、定位、續播、撤銷權限與 NAS 中斷。確認授權後再安排私人曲目實機試聽。
4. **後續才做清單與混音。** 換曲時節拍連續，音樂與節拍音量獨立，結束淡出。再量測混音的聲道分離、延遲、長時間鎖屏與多人連播。以上為建議次序，未承諾版本日期。

## Codex 與 Opus 協作

Kathy 的 Codex 只改本儲存庫。Gateway 由專屬 Agent 維護，登入、角色政策、反向代理、部署與重載交給對方。跨專案需求、答覆及未決事項都整理在[閘道協作文件](integration/secure-gateway.md)，不要依賴兩邊的聊天記憶。

兩個 Agent 在同一台主機上仍需確認能連到同一個 Herdr server。交接時的 Desktop 工作階段找不到 Herdr CLI，尚未進行互傳測試。新工作階段可先用 `command -v herdr` 和 `herdr agent list` 核對可見性、名稱或 Pane ID。先前提過的名稱只是建議。確認對方身分並取得使用者授權後才傳訊，僅分享必要的介面需求。若無法連線，保留文件作為協作依據。

## 驗證與操作

從儲存庫根目錄執行。首次安裝見 [README](../README.md#本機開發)。原工作站若有本機工具環境，可用以下方式載入。

```bash
if [ -f .tools/activate ]; then source .tools/activate; fi
git diff --check
make check
go test -race ./internal/library ./cmd/kathy
```

`make check` 會重建執行檔，Playwright 需要可用的 loopback 8098，並以 `-scan=false` 啟動。若埠衝突先辨識既有服務。只需本機試聽時，建置後執行 `./bin/kathy -scan=false`。一般啟動會觸發索引，`-index-only` 和 `-rebuild` 也會讀取來源，勿用來跑自動化測試。所有測試只用生成資料。

| 已驗證 | 仍待驗證 |
|---|---|
| 交接前完整檢查、索引競態測試通過。生成資料驗證未變更不重掃、失聯保留、交易回滾、索引卡住時 HTTP 可用。 | 真實 NAS 維護中斷及恢復。20 分鐘失聯和 25 分鐘阻塞使用模擬時鐘。 |
| 使用者回報 iPhone、iPad、Android Firefox 的兩分鐘固定 AAC 樣本通過鎖屏。動態方案另有一次鎖屏通過回報。 | 動態測試裝置與時長未記錄。Android Chrome、實機鎖屏暫停與續播、五小時連播待測。 |
| 動態 AAC 解碼、漸變接縫、五小時末端定位、本機八個模擬用戶取首尾片段通過。 | 音樂與混音的品質及外網持續並發能力尚未量測。外網短測約 4.7 Mbps，不能據此保證同時播放人數。 |

## 程式入口

- [啟動與掃描程序](../cmd/kathy/main.go) · [增量掃描](../internal/library/library.go) · [SQLite 結構](../internal/library/store.go) · [中斷與重試](../internal/library/monitor.go)
- [HTTP 路由](../internal/api/api.go) · [合成音請求](../internal/api/demo.go) · [HLS 編碼](../internal/hls/hls.go) · [播放器](../web/src/Playback.svelte)
- [技術選型](../doc/technology-stack.md) · [串流量測](../doc/streaming.md) · [實機步驟](../README.md#實機步驟)
