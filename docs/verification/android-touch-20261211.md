# Android 觸控：第 3 節逐項自動點按

日期：2026-12-11。SPEC-047 第 3 期，工作清單 `android-touch-port`。

## 結果

閘門「第 3 節每一列都有觸控路徑，模擬器自動點按逐項通過」通過。總收據見 [receipt.json](android-touch-20261211/receipt.json)。

| 趟 | 螢幕 | 版面 | 情境 | 步數 | 結果 |
|---|---|---|---|---|---|
| zh-20x9 | 模擬器 2400×1080、420 dpi | 兩側欄 | 5 | 201 | 全部通過，沒有重試 |
| zh-16x9 | 模擬器 1920×1080、420 dpi | 下緣列 | 5 | 201 | 全部通過；book 第 1 步重按一次 |
| linux-xvfb | 桌面 `-touch-ui 1371x617@1.5` | 兩側欄 | 5 | 201 | 全部通過，沒有重試 |

模擬器為 API 35 x86_64、系統語言 zh-TW。APK 為原貌版，SHA-256
`b430977d2f836f3ce0ed3eef290c452d2e286f4de48cd70986e33924c78978a9`。
三趟用同一支 `tools/verify_touch.py`（SHA-256 `cdd52369…`），遊戲都以 seed 1 啟動（Android 預設亦為 1）。
16:9 的第一下（標題頁）在 120 秒內沒有被遊戲看到，驅動器放開後重按一次通過。當時 View 的上緣內縮正由 63 px 變成 0（logcat），推論是系統列收起期間觸控被丟掉，未證實。

第 3 節每一列由下列步驟驗到；步驟名稱即收據與截圖的檔名。三趟每一步都通過。

| 第 3 節的列 | 情境：步驟 |
|---|---|
| 目錄頁 5、6 | book：contents-6、contents-5 |
| 角色選項、選隊長的 ESC | book：select-back、menu-back（返回鍵） |
| 選要編輯的角色 | book：editpick-row2-preview、editpick-back、editpick-open |
| 建角的種族、副選項、職業、屬性、圖像 | book：race-elf-preview、race-elf、secondary-first、profession-first、stats-accept-preview、stats-accept、picture-down、picture-up、picture-accept |
| 建角名字 | book：name-A、name-bs、name-space、name-ok |
| 法術名稱 | spell：name-field、name-N、name-ok |
| MOUTH 問話 | book：inn-mouth、mouth-E、mouth-bs、mouth-ok |
| 刪除角色 | book：delete-pick、delete-no、delete-yes |
| 圖像編輯器 | book：editor-canvas-mode、editor-pen-down、editor-pen-up、editor-tools-mode、editor-exit、editor-save-no |
| 訓練要練幾點 | town：train-1、train-ok |
| 資料頁與物品頁換人、物品頁「給誰」 | town：portrait-1、sheet-switch-2、give-to-1 |
| 賭場金額 | arena：bet-5、bet-0、bet-9-ignored、bet-bs、bet-ok |
| 戰鬥「要逃跑嗎」「要撿嗎」 | battle：r1-flee-no、r3-answer-11-N、r4-flee-yes |
| 戰鬥法術選部位 | battle：r2-answer-12-1 |

第 2 節的手勢與系統鍵一併驗到：☰ 選單與返回鍵（book：menu-open、menu-close-by-back、inn-back-opens-menu、inn-back-closes-menu）、長按（book：inn-long-press）、上下滑（book：select-swipe-up、select-swipe-down）、地圖點一下與按住（book：walk-hold-L；town：walk-to-door；spell：walk-left；battle：walk-east）。

## 情境與夾具

| 情境 | 起點 | 核對的結果 |
|---|---|---|
| book | 新安裝，沒有存檔 | 建出名為 `ART I` 的精靈；刪除一名後名冊少一人；MOUTH 打成 `ELV`；地圖按住往左走三格 |
| town | 城 1 訓練所門邊 | 練 1 點後點數鍵收起；資料頁換到第二名；第二名把一件物品給第一名，件數 1、10 變成 2、9 |
| arena | 競技場那一格 | 押注金額依序為 5、50、50（第三位不收）、5，確定後進到押哪一方 |
| battle | 任務 0 西邊一格 | 逃走格答否重新規劃；施法時問部位，點 1；撿武器時問要不要撿，點否；逃走格答是，固定 seed 下判定為逃走（verdict 3） |
| spell | 城 1 法術所門邊 | 進法術編輯器的按鍵逐段換成觸控；名稱欄上限 12，打 `NOVA` 確定後名稱由 `Daynalon` 改為 `Nova` |

town、arena、battle、spell 依 [SPEC-040](../spec/040-controlled-scene-acceptance.md) 用受控場景，夾具由本機基底存檔改出，基底不進 Git：

| 情境 | 基底存檔（本機） | SHA-256 | 改動 |
|---|---|---|---|
| town | `local/issue-5-20261205/ega-party.json` | `799ef201371b…` | 位置改為城 1 訓練所門邊 (53,52)，同 `docs/verification/player-path/town-train.json` |
| arena | 同上 | 同上 | 世界座標改為競技場 (55,13)、次格 (4,4)；前兩名對調，由手持近戰武器的一名上場；兩人帳面位階改為 0 |
| battle | `local/issue-34-40-20261202/battle-reading-20261203/spell-cast.json` | `2f84d051a1d8…` | 第一名的法術 Pearl Might 效果 1 改為 6（部位），執行段才會問部位 |
| spell | `local/issue-34-40-20261202/spell-editor-columns/door-load.json` | `ad7e24fc7a90…` | 不改 |

完整雜湊與改動逐項記在總收據每個情境的 `fixture`。戰鬥用原版任務地點資料（八名 RUFFIAN），沒有覆寫。

## 做法

- 遊戲在觸控模式加 `-log-input`（Android 為啟動 Intent 的 `log_input`）時，每批輸入後記一份快照，快照的 `touch` 節記情境鍵、可點區、鍵盤、系統鍵與畫布換算。驅動器只靠這一節決定點哪裡，再用遊戲狀態核對每一步。
- 按下後等遊戲記 `touch down` 才放開；長按按到記下 `long-press`；上下滑先移第一段再等 `touch down`，到終點按到記下 `swipe-` 才放開。模擬器每秒只更新 0.2–6.4 次，而且跳動，照 tps 推算按住時間會把點一下按成長按，或短到遊戲看不到。
- Android 以 `adb shell input motionevent` 送觸控，加上 logcat 記下的遊戲區內縮（左 128、下 63 px）；返回鍵用 `KEYCODE_BACK`。桌面以 xdotool 移動與按下滑鼠，返回點左側欄的「返回」。
- 每一步截一張圖並記 SHA-256；截圖只作示意，核對看遊戲狀態。

## 修正過程

| 趟 | 現象 | 真因 | 處理 |
|---|---|---|---|
| 桌面多趟 | 上下滑被當成點一下；點按沒有反應 | 主機負載高時遊戲每秒只更新 0.2–7 次，短於一次更新的按壓看不到 | 先改依 tps 拉長按住時間，最後改為等遊戲紀錄 |
| 桌面 | 上下滑一次只捲一格 | 一次更新滑過好幾格，只送一個 token | `pointerState.wheelSteps` |
| 桌面 town | 點數不夠那一句時仍顯示 1–5 | `TrainingCount` 拿圖示編號比精靈圖號，永遠不成立 | 改用 `IconSprite(IconSpacebar)`，補單元測試 |
| 桌面 battle | 逃走格答否之後不是進執行段 | 原版答否是重新規劃本回合（RE-143） | 情境改為答否後重新規劃 |
| 桌面 spell | 開場點 ☰ 沒有反應 | 存檔還沒讀完；第二次是 tps 未量到時被當成 1，點一下按了 3 秒，主機變閒後超過長按門檻 | 遊戲記 `touch-ready`；未量到時當 60 |
| 20:9 第一趟（APK `ed86a9ee…`） | book 第 7 步上下滑被當成點一下，其餘四個情境通過 | 模擬器的 tps 跳動，上一份快照的 tps 不代表下一下 | 遊戲記 `touch down`，驅動器改等紀錄 |
| 20:9、16:9、桌面最終趟 | 全部通過 | | 本收據 |

## 觀察

- 遊戲內鍵盤是半透明面板，蓋住 MOUTH 問句與建角、法術名稱下方的文字。問句只剩隱約可見，玩家打字時看不清楚在回答什麼（見 [MOUTH 截圖](android-touch-20261211/zh-20x9/book-064-mouth-V.png)）。
- 鍵盤回顯列的游標 `_` 看起來像破折號。
- 圖像編輯器在工具模式仍顯示 d、u、c 情境鍵；工具模式只收方向鍵、Enter 與 ESC（`internal/bitmapedit`），點這三鍵沒有作用。
- 16:9 的下緣列與系統鍵都疊在遊戲畫面上：☰ 與「返回」蓋住左上第一位隊員的肖像與名字，情境鍵列蓋住訊息框（見 [16:9 部位截圖](android-touch-20261211/zh-16x9/battle-043-r2-begin.png)）。下緣列半透明是 D2 的設計，系統鍵的位置第 5 節沒有寫明。
- 模擬器軟體繪圖下，文字多的頁面每秒只更新不到 1 次（最低 0.2），桌面 Xvfb 也一樣。

## 限制

- 只驗第 3 節各列的觸控路徑與第 2 節的手勢。正常路徑、存讀檔與生命週期屬第 4 期。
- 受控場景不是正常玩家路徑，也不是原版 parity。
- 模擬器以 `-no-audio` 執行，軟體繪圖；fps、tps 與手感不代表實機。
- 截圖為模擬器與 Xvfb 擷取的執行畫面 PNG，含原作衍生畫面，依 2026-10-17 公開化決定保存，原作權利未改變。
  APK、logcat、完整截圖與各趟紀錄封存於 `docs/verification/local/android-touch-20261211/`，只留本機。
