# Android 版觸控操作

日期：2026-12-10。狀態：READY。第 6 節 D1–D9 由使用者於 2026-12-10 全數採用建議，驗收只用模擬器。

本規格定 Android 版怎麼輸入：版面配置、命名方式、系統功能、背景與存檔，以及建置與驗收方法。
規則、戰鬥節奏與原版忠實度都不變。含素材的 APK 與完整版一樣只留本機，公開前另做權利審查。

## 1. 目前程式事實

| 項目 | 事實 | 出處 |
|---|---|---|
| 輸入模型 | 鍵盤與滑鼠都先轉成 token（`U` `D` `L` `R` `RET` `ESC` `BS` `SPACE` `<` `>`、字母、數字），再交給各狀態機 | `internal/game/input.go:24-108` |
| 滑鼠 | 左鍵點中可點區送該區 token，點空白處送 fallback（多半是 `RET`）；右鍵送 `SPACE`；滾輪送 `U`／`D`，只在可捲清單與地圖有效；地圖上點擊依隊伍位置轉成八方位一步 | `input.go:113-171`、`input.go:289-312`；右鍵依原版 RE-167 |
| 原版滑鼠 | 原版本來就收滑鼠，右鍵在其他條件不成立時回空白鍵 | `docs/re/RESEARCH-LOG.md:11185`（RE-167） |
| 工具列 | 上緣 48 px（以 960 寬計）十顆按鈕；另有 F1、F2、F3、F4、F5、F7、F8、F9、F10、F11、F12 與 Ctrl+Q | `internal/game/live_controls.go:13-17`、`toolbar.go:432-440`、`live_controls.go:187-230`、`main.go:1861-1863` |
| 畫布 | 原貌 320×200；中文與英文介面放大 3 倍成 960×600；比例都是 16:10 | `internal/book/layout_cjk.go:14` |
| 存檔與偏好 | 都放在 `userConfigDir()` 底下的 `kol-remake-cht/`；桌面用 `os.UserConfigDir()`，Android 用 App 傳入的私有目錄 | `internal/game/entry.go:36-41`、`main.go:2945-2955`、`toolbar.go:58-64` |
| 素材 | 以相對路徑讀，找不到時改到執行檔旁邊 | `main.go:2921-2940` |
| 程式結構 | 遊戲本體在 `internal/game`（`package game`），旗標解析與批次模式也在這裡；`cmd/kol` 只呼叫 `game.Main()`，Android 由 `mobile` 呼叫 `game.NewMobile` | `internal/game/entry.go`、`cmd/kol/main.go`、`mobile/mobile.go` |
| Ebitengine 2.9.9 | `ebitenmobile bind` 產生 Android AAR，最低 API 21；有多點觸控 API（`AppendTouchIDs`、`TouchPosition`、`inpututil.AppendJustPressedTouchIDs`、`TouchPressDuration`） | 模組快取 `cmd/ebitenmobile/main.go:89`、`input.go:363-379`、`inpututil/inpututil.go:544-628` |
| 文字輸入法 | `exp/textinput` 只支援 Windows、macOS 與網頁 | 模組快取 `exp/textinput/textinput.go:18` |
| 返回鍵 | 只有 Android 鍵碼 111（ESC）對應 `KeyEscape`；返回鍵（鍵碼 4）沒有對應，`EbitenView.onKeyDown` 對所有鍵回 `true` 把它吃掉 | 模組快取 `mobile/ebitenmobileview/keys_android.go:86`、`cmd/ebitenmobile/_files/EbitenView.java:136-142` |
| 設定目錄 | Go 在 Android 上走 Linux 分支，要有 `XDG_CONFIG_HOME` 或 `HOME`，App 程序通常兩者都沒有 | Go 1.26.7 `os/file.go:557` |
| 素材體積 | 原貌包解開 41 MB，其中執行檔 20 MB；HD 包 1.33 GB，其中 727 張 HD 圖 1.29 GB | `dist-all/v.2.0.0-20261209/full/` 的 Windows zip |

ebitenmobile 只能綁定非 `main` 套件，所以遊戲本體放在 `internal/game`，由 `mobile` 綁定。

## 2. 觸控對應原則

觸控分三層，越上層越優先：

1. **點按當左鍵**：點一下等於滑鼠左鍵，沿用既有可點區與 fallback。原版本來就支援滑鼠，大多數畫面不必另做按鈕。
2. **情境鍵**：原版只收特定按鍵的問句（Y／N、數字、文字），由遊戲依目前狀態顯示對應按鈕，按下時送同樣的 token。
3. **系統面板**：工具列與 F 鍵功能收進「☰ 選單」。這些是重製版新增功能，重排不影響原版忠實度。

所有觸控最後都變成既有 token，狀態機與存檔不需要知道輸入來自觸控。

| 手勢 | 送出 | 適用 |
|---|---|---|
| 點一下 | 等於滑鼠左鍵 | 全部畫面 |
| 長按約 0.5 秒 | 等於滑鼠右鍵，也就是 `SPACE` | 地圖以外的畫面，見 D6 |
| 上下滑 | 等於滾輪，送 `U`／`D` | 只限目前收滾輪的畫面 |
| 地圖上按住 | 依手指相對隊伍的方位，每拍送一步；節拍沿用鍵盤長按的 `input.RepeatMovement` | 城鎮戶外與野外走路 |
| 系統返回 | 見 D7 | 全部畫面 |

## 3. 只能靠鍵盤的操作與補法

下表的操作，遊戲邏輯只收鍵盤按鍵，原本滑鼠點不到。觸控依「觸控補法」一欄送出同樣的按鍵，遊戲邏輯不變；每一列由哪幾步驗到見[觸控驗收收據](../verification/android-touch-20261211.md)。

| 場景 | 只收的鍵 | 觸控補法 | 出處 |
|---|---|---|---|
| 目錄頁 | `5`、`6` | 目錄項目加可點區 | `internal/flow/flow.go:125-142` |
| 角色選項、選隊長 | `ESC`（回上一頁） | 返回鍵 | `flow.go:150`、`flow.go:252` |
| 選要編輯的角色 | `U`、`D`、`ESC` | 各列加可點區，加返回鍵 | `flow.go:303-332` |
| 建角的種族、副選項、職業、屬性、圖像 | `U`、`D`、`ESC` | 各層選項加可點區；屬性層的游標從 REROLL 開始，點空白只會重擲，要讓 ACCEPT STATS 也可點 | `internal/charcreate/charcreate.go:137-228` |
| 建角名字、法術名稱、MOUTH 問話 | 字母、空白、`BS` | 遊戲內英文鍵盤，見 D5 | `input.go:64-91`、`internal/town/keys.go:31-66` |
| 刪除角色 | `U`、`D`，確認窗只收 `Y`、`N` | 列加可點區，確認窗用「是／否」情境鍵 | `flow.go:229-247` |
| 圖像編輯器 | 存檔問句只收 `y`、`n`；另有 `d`、`u`、`c`、`ESC` | 情境鍵 | `internal/bitmapedit/bitmapedit.go:214-221` |
| 訓練要練幾點 | `1`–`5`；YES 與 U-TURN 在點數為 0 時都不動作 | 情境鍵 1–5 | `internal/town/train.go:322-341` |
| 資料頁與物品頁換人、物品頁「給誰」 | `1`–`6` | 情境鍵，標隊員名字 | `keys.go:93-136`、`keys.go:190-194` |
| 賭場金額 | `0`–`9`、`BS`，最多兩位 | 數字情境鍵 | `internal/town/arena.go:344-377` |
| 戰鬥「要逃跑嗎」「要撿嗎」 | `Y`、`N` | 「是／否」情境鍵 | `main.go:509-531` |
| 戰鬥法術選部位 | `1`–`6` | 情境鍵 1–6，標畫面上的選項 | `main.go:532-540` |

可點區的補齊放在共用程式，桌面滑鼠也一起受益。

文字欄的長度與可收字元照現有程式：名字 16 字、法術名 12 字、MOUTH 23 字（`charcreate.go:26-27`、`internal/town/spelledit.go:32`、`internal/town/mouth.go:10`）。
建角名字的程式收 ASCII 32–126，SPEC-005 記錄的原版只收字母與空白（`docs/spec/005-character-creation.md:99`）。
遊戲內鍵盤依原版只放字母與空白。

## 4. 競技場與領料頁的可點區

競技場與領料頁借建築畫面（RE-108），按鍵在 `InArena` 時交給城鎮那一層（`main.go:596-602`）。
可點區也取建築那一套：`flowTargets` 出城後遇到競技場或領料頁，回傳圖示列、清單列與領料頁的服務清單（`input.go:208-214`）；滾輪只在有清單的頁面有效（`input.go:307`）。
只用滑鼠就能在上場、確認、下注、押注與領料各頁選到 YES、NO、U-TURN。

2026-12-10 修正並驗證，見[驗收紀錄](../verification/arena-mouse-20261210.md)：單元測試 `internal/game/arena_mouse_test.go`，Linux 真窗原貌與 HD 各一份收據。
V2.0 六包是修正前建置，下次打包才包含本修正。押注金額仍只收鍵盤，觸控補法在第 3 期（第 3 節「賭場金額」）。

## 5. 版面

以 2400×1080 px、密度 2.625 的橫向手機為例，畫面是 914×411 dp。下表把遊戲內元素換算成 dp：

| 元素 | 邏輯尺寸 | 橫向 914×411 dp | 直向 411 dp 寬 |
|---|---|---|---|
| 遊戲區 | 16:10 | 658×411 | 411×257 |
| 中文清單列距 | 16／600 | 11 dp | 7 dp |
| 原貌清單列距 | 8／200 | 16 dp | 10 dp |
| 圖示 | 24×22／320×200 | 49×45 dp | 31×28 dp |
| 戰場格 | 16／200 | 33 dp | 21 dp |

Android 開發者文件建議觸控目標至少 48×48 dp（[無障礙指引](https://developer.android.com/guide/topics/ui/accessibility/apps)〈Use large, simple controls〉一節）。
直向時中文清單列距只有 7 dp，文字也太小，所以只做橫向。
橫向時圖示接近 48 dp，清單列距只有 11–16 dp，點錯列的機會高，處理方式見 D4。

20:9 手機橫放時，遊戲區兩側各剩約 128 dp。左側放系統鍵，右側放情境鍵，遊戲畫面不被遮住。
16:9 手機與平板兩側不足 96 dp，情境鍵改放畫面下緣的半透明列，只在需要時出現。
版面要避開瀏海與手勢列，邊距依 Android 回報的 WindowInsets 計算。

![Android 版面草稿](047-android-touch-layout.svg)

草稿畫了四種狀態：地圖走路、Y／N 問句、數字輸入、命名鍵盤。配置依 D1–D9 實作，按鈕的像素位置在第 3 期可微調。

## 6. 決策

| 編號 | 問題 | 選項 | 選定 | 影響 |
|---|---|---|---|---|
| D1 | 畫面方向 | 只橫向；橫直兩用 | 只橫向 | 直向時中文字與清單太小 |
| D2 | 情境鍵位置 | 兩側欄，窄螢幕改下緣半透明列；一律疊在遊戲畫面上 | 兩側欄加下緣後備 | 疊在畫面上會遮住圖示列與對話 |
| D3 | 地圖移動 | 點地圖走一步、按住連走，方向鍵預設關；方向鍵常駐 | 點按與按住，方向鍵做成可選 | 點按沿用原版滑鼠路徑；方向鍵占右側欄 |
| D4 | 清單點選 | 觸控時第一下移反白、再點同列才確認；與桌面相同，一點即確認 | 觸控用兩步確認 | 一點即確認時，點錯列會直接買錯、選錯 |
| D5 | 文字輸入 | 遊戲內英文鍵盤；系統輸入法 | 遊戲內鍵盤 | 系統輸入法要另寫 Java 端輸入連線，還要過濾中文、表情符號與自動修正 |
| D6 | 長按 | 長按等於右鍵空白鍵，地圖上改為連走；不用長按，只用情境鍵 | 長按等於右鍵 | 只用情境鍵時，每個收空白鍵的畫面都要多一顆按鈕 |
| D7 | 系統返回 | 有 ESC 的畫面送 ESC，否則選 U-TURN 圖示，再否則開選單；只送 ESC | 依序 ESC、U-TURN、選單 | 只送 ESC 時，城鎮、野外與戰鬥規劃段按返回沒有反應 |
| D8 | 切到背景 | 不自動存檔；能做回合存檔時自動做；新增任意時點的暫停快照 | 第一版不自動存檔 | 系統回收程序時，會失去上次住宿或 F5 之後的進度。自動存檔會改變存檔語意，暫停快照要新增存檔格式 |
| D9 | HD 版 | 第一版只出原貌版，HD 在記憶體量測後改用匯入；兩版同時出 | 先出原貌版 | HD 版 APK 約 1.3 GB，解開後占用加倍，手機記憶體尚未量測 |

選定欄是使用者於 2026-12-10 全數採用的建議。使用者同時決定不做實機驗收，只用模擬器。
最低支援版本採 ebitenmobile 預設的 API 21（Android 5.0）；建 image 時若 NDK 或 Go 要求更高，就跟著提高並記在 image 收據。

## 7. 技術做法

- **套件**：遊戲本體在 `internal/game`。`cmd/kol/main.go` 只呼叫 `game.Main()`；`mobile/` 給 ebitenmobile 綁定，素材核對後以 `game.NewMobile` 取回遊戲物件。行動平台才在 `init` 登記遊戲，桌面版的 `mobile.SetGame` 會直接 panic。
- **觸控讀取**：手勢分類寫成不碰 Ebitengine 的純函式（`internal/input/touch.go` 的 `TouchTracker`），在無頭容器裡可以測，輸出沿用既有 token。
  - 只追一根手指。放開時與按下處相差 10 dp 內算點一下，位置取按下處。
  - 按住 30 次更新不動算長按，送 `SPACE`（D6）。
  - 上下滑每 24 dp 送一格滾輪，手指往上推送 `D`。一次更新滑過幾格就送幾個 token（`pointerState.wheelSteps`），更新慢時不少捲。
  - 地圖連走與編輯器畫布用 `Claim` 接手整次按壓，不再分類。
- **指標**：滑鼠與觸控共用 `pointerState`（`internal/game/pointer.go`），可點區、兩步確認與滾輪只有一份。
- **情境鍵**：`contextKeys`（`internal/game/touch_keys.go`）依目前狀態（問句種類、文字欄、數字欄）算出可用按鍵，由 Go 畫在兩側欄或下緣列。隊員鍵標「編號 名字」，名字超過 8 字只留前 8 字加 `..`。訓練點數鍵只在問點數時出現，點數不夠那一句等空白鍵時收起（`Session.TrainingCount`）。
- **桌面觸控模式**：`-touch-ui 寬x高@密度` 以觸控版面開視窗，用滑鼠點按代替觸控，先在 Xvfb 驗證。
- **驗收快照**：觸控模式加 `-log-input` 時，每批輸入處理完記一筆 `display action=touch-state` 與快照。快照的 `touch` 節記情境鍵與其位置、可點區、鍵盤、系統鍵、畫布到螢幕的換算、幀率、押注金額與戰場指令列，驗收工具只靠這一節決定點哪裡。Android 的 Go 標準輸出進 logcat（tag `GoLog`），每行切成 1024 bytes，工具先接回整行。
- **啟動**：`MainActivity` 先呼叫 `go.Seq.setContext`，Ebitengine 才能經 JNI 讀螢幕密度；少了這步密度是 0，畫面全黑。接著在背景執行緒解素材，完成後呼叫 `Mobile.start`；遊戲在下一次 Update 載入。
- **安全區**：EbitenView 放在黑底外框裡。API 30 起外框依 `WindowInsets` 的系統列與瀏海範圍內縮，遊戲畫面不進入手勢列；API 29 以下視窗本來就排在系統列之內。兩側欄（第 3 期）也畫在內縮後的範圍裡。
- **路徑**：Java 傳兩個目錄給 Go：素材目錄 `getFilesDir()/assets-<lastUpdateTime>`，設定目錄 `getFilesDir()/config`。存檔與偏好的目錄都由 `userConfigDir()`（`internal/game/entry.go`）決定：行動版用 App 傳入的設定目錄，桌面版仍是 `os.UserConfigDir()`。系統語言由 Java 以 `Locale.toLanguageTag()` 傳入，Go 設成 `LANG`，沿用既有的語言偵測。
- **素材**：APK 的 `assets/kol/` 放與 EGA 完整版相同的素材組（`tools/stage_android_assets.py`），`kol-android-assets.tsv` 逐行列 SHA-256、位元組與相對路徑。首次啟動或 App 更新後（`lastUpdateTime` 改變），Java 把素材解到新目錄，寫入 `.complete` 再刪舊目錄。Go 依清單逐檔核對大小與 SHA-256，全數相符才切換工作目錄、建立遊戲；不符就在畫面印出原因。runtime 仍只讀 PNG 與 OGG。
- **設定變動**：Activity 重建會遺失 GL context，Ebitengine 遇到就結束程序。manifest 的 `configChanges` 列入建置工具允許的全部設定變動，由遊戲自己依新尺寸重排。
- **返回鍵**：Activity 的返回回呼呼叫 Go 端函式，依 D7 送 token。
- **背景**：EbitenView 已在 `onPause`／`onResume` 暫停與恢復遊戲，另外確認音樂停止。
- **架構**：手機用 arm64-v8a；模擬器驗收另出 x86_64。
- **建置 image**：`docker/Dockerfile.android` 含 JDK 17、Android SDK 命令列工具、platform 35、build-tools 36.1.0、NDK 27.3.13750724、模擬器與 API 35 x86_64 系統映像。不用 Gradle，以 javac、d8、aapt2、zipalign、apksigner 組 APK（使用者於 2026-12-11 選定）。只有建 image 時開網路，建置 APK 與跑模擬器用 `--network none`。
- **簽章**：本機側載用的簽章金鑰在容器內產生，不進 Git。

## 8. 分期與閘門

| 期 | 內容 | 閘門 |
|---|---|---|
| 0 | 修第 4 節競技場可點區 | 桌面滑鼠可選 YES、NO、U-TURN，Linux 真窗收據；2026-12-10 完成 |
| 1 | 使用者選定第 6 節 | 2026-12-10 完成，本規格轉 READY |
| 2 | 套件搬移、Android 骨架、原貌素材、路徑 | 模擬器安裝後顯示標題頁，中文正常；桌面三平台回歸通過；2026-12-11 完成（[收據](../verification/android-skeleton-20261211.md)） |
| 3 | 第 3 節可點區、情境鍵、遊戲內鍵盤、☰ 選單、手勢 | 第 3 節每一列都有觸控路徑，模擬器自動點按逐項通過；2026-12-11 完成，20:9、16:9 與桌面各 201 步（[收據](../verification/android-touch-20261211.md)） |
| 4 | 正常路徑與生命週期 | 見第 9 節 |
| 5 | 評估 HD | 模擬器量 HD 版記憶體，結果交使用者決定 HD 是否出 Android 版與發行方式 |

## 9. 驗收

- **模擬器**：主機有 `/dev/kvm`，Android 模擬器在 Docker 內以 KVM 執行。用 `adb shell input motionevent` 送按下、移動與放開，`screencap` 擷取畫面，`logcat` 收 token 紀錄與快照。`tools/android_touch_verify.sh` 開模擬器、裝 APK，依序跑 `tools/verify_touch.py` 的情境；同一支工具在桌面以 `-touch-ui` 與 Xvfb 跑同樣的情境。受控場景沿用 [SPEC-040](040-controlled-scene-acceptance.md)。
- **螢幕設定**：20:9 的 2400×1080、420 dpi 驗兩側欄；16:9 的 1920×1080、420 dpi 驗下緣後備列。觸控目標與文字大小用截圖換算成 dp 檢查。
- **系統版本**：主要驗收用建 image 時鎖定的一個近期 API；API 21 只驗安裝、啟動與讀檔。
- **正常路徑**：啟動、用觸控建角命名、城鎮購買與訓練、出城、戰鬥中回答逃跑與撿取、住宿存檔、強制停止、重開讀檔。
- **生命週期**：切到主畫面再回來、強制停止後重開、背景時音樂停止、Activity 重建（見第 10 節）。
- **桌面回歸**：共用可點區的修改要在 Linux 與 Wine 重跑既有滑鼠與鍵盤收據。
- **不做實機驗收**：使用者於 2026-12-10 選定。手感與實際握持時的可讀性沒有驗證。

## 10. 限制

- 模擬器用軟體繪圖，效能與記憶體數字不代表實機。
- 觸控狀態每次更新讀一次。軟體繪圖加上主機負載時，模擬器每秒只有 0.3–7 次更新，比一次更新還短的點按會被漏掉；驗收工具依快照記下的 tps 拉長按住時間，沒有反應就加倍再按。實機的更新頻率未量。
- 文字多的畫面在軟體繪圖下更新特別慢，桌面 Xvfb 也一樣；第 4、5 期量測。
- Activity 重建時遊戲程序會結束。Ebitengine 2.9.9 的 `EbitenSurfaceView` 在同一程序第二次建立 GL surface 時視為 context 遺失並結束程序（嚴格還原選項在此版未啟用）。`configChanges` 擋得住旋轉、語言、深色模式等設定變動，擋不住系統替 App 補套 overlay（logcat 記為 `ApplicationInfo updating`，新增的路徑含導覽列 overlay 與系統配色 `com.android.systemui-*.frro`）。模擬器上新裝後立刻啟動曾因此結束（已證實）；換桌布使系統配色改變時應該也會觸發（推論，未驗證）。第 4 期處理，處理前上次住宿或 F5 之後的進度會遺失。
- 沒有實機試玩，觸控手感與實機效能都未驗證。
- HD 版的記憶體需求未量測；模擬器的數字只作第 5 期參考。
- 原作素材的散布授權未確認。含素材的 APK 只在本機側載，不上傳、不建 Release。
