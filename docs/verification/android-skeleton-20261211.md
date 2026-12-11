# Android 骨架：模擬器顯示標題頁

日期：2026-12-11。SPEC-047 第 2 期，工作清單 `android-touch-port`。

## 結果

閘門「模擬器安裝後顯示標題頁，中文正常」通過。收據見 [receipt.json](android-skeleton-20261211/receipt.json)。

| 螢幕 | 實體像素 | 遊戲可用範圍 | 截圖 |
|---|---|---|---|
| 20:9 | 2400×1080、420 dpi | 865×387 dp | [ORIGIN 出品](android-skeleton-20261211/zh-20x9/01-title-origin.png)、[製作群](android-skeleton-20261211/zh-20x9/02-title-credits.png) |
| 16:9 | 1920×1080、420 dpi | 682×387 dp | [ORIGIN 出品](android-skeleton-20261211/zh-16x9/01-title-origin.png)、[製作群](android-skeleton-20261211/zh-16x9/02-title-credits.png) |

兩趟都在 API 35 x86_64 模擬器、系統語言 zh-TW 下執行。APK 為原貌版，SHA-256
`cda1b3f7f5303c97db60211b69ee5a523e2524939e3a1794a5b833f9fabf1330`。
素材 984 檔解到 App 私有目錄，Go 逐檔核對大小與 SHA-256 後載入遊戲。
截圖中工具列十顆按鈕、標題字幕與右下兩個提示都是中文，字形完整；遊戲區避開左側瀏海（128 px）與下方手勢列（63 px）。
120 秒時 App 仍在前景，logcat 沒有 context 遺失、Activity 重建或 ANR。

## 修正過程

| 建置與趟 | 現象 | 真因 | 處理 |
|---|---|---|---|
| dev 20:9 | 啟動約 14 秒後程序結束 | 以重啟框架切換語言，系統在 App 啟動後才套上導覽列 overlay，Activity 重建；Ebitengine 遇到第二個 GL surface 就結束程序 | 改成設定語言後整機重開，並等 overlay 啟用；manifest 的 `configChanges` 列入全部可宣告的設定變動 |
| dev2 20:9、dev2 20:9-r3、dev3 20:9 | App 存活，畫面全黑（r3 另有系統 UI ANR 對話框） | `MainActivity` 沒有呼叫 `go.Seq.setContext`，Ebitengine 經 JNI 讀不到螢幕密度，密度是 0，畫面尺寸算成無限大 | 補上呼叫；mobile 套件每十秒記一行遊戲狀態，logcat 看得到 Layout 收到的尺寸 |
| dev2 20:9-r2 | 程序結束 | 新裝的 App 由系統補套主題與導覽列 overlay（`ApplicationInfo updating`），Activity 重建 | 這類變動無法宣告，列入 SPEC-047 第 10 節，第 4 期處理；煙霧測試在安裝後等 30 秒再啟動 |
| dev4 20:9 | 標題出現，最下一行被切掉 | API 35 一律畫到螢幕邊緣，手勢列蓋住遊戲下緣 | 外框依 `WindowInsets` 內縮 |
| dev5 20:9、16:9 | 20:9 兩條解壓執行緒同時寫同一目錄，一條失敗；系統 UI 出現 ANR 對話框 | Activity 在 GL 建立前重建；主機負載高 | 解壓改為同一程序逐條進行；截圖前遇到 ANR 視窗先按返回 |
| dev6 20:9、16:9 | 兩種螢幕都通過 | | 本收據 |

每趟都在 `kol-android` 映像內以 KVM 跑模擬器，`--network none`、3 CPU、6 GB。沒有固定或重擲亂數的步驟。

## 觀察

製作群那一頁的字幕「製作」兩字與右下「配樂 開F9」框的上緣重疊。兩者都畫在 960×600 文字畫布的固定座標上
（`internal/ui/display_settings.go` 的 `MusicControl` 為 744–840, 576–600）。桌面版用同一畫布與座標，應同樣重疊（推論，未擷取桌面畫面核對）。

## 限制

- 只驗啟動到標題頁與中文顯示。觸控、聲音輸出（模擬器以 `-no-audio` 執行）、正常路徑與生命週期屬後續各期。
- 模擬器用軟體繪圖，tps 與 fps 不代表實機。
- 截圖為模擬器擷取的執行畫面 PNG，含原作衍生畫面，依 2026-10-17 公開化決定保存，原作權利未改變。
  APK、logcat 與各趟紀錄封存於 `docs/verification/local/android-skeleton-20261211/`，只留本機。
