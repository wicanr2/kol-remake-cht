# 《武士傳說》繁體中文重製

**繁體中文** | [English](README.en.md)

這是 Origin Systems *Knights of Legend* 的繁體中文乾淨重寫專案。重製版用 Go 與
Ebitengine，執行期只讀經可重現流程抽出的 PNG；正式音訊使用 Ogg Vorbis。標題雷聲已通過人耳驗收與[正常播放驗證](docs/verification/audio/README.md)。

目前提供書本與建角、組隊、城鎮與世界探索、戰鬥、任務、結局及 kol-save-v3 保存。
本機完整版為 `v.2.1.0-20261215`，Linux、Windows、macOS 各提供純 EGA 與 EGA＋HD，共六包。
三平台引擎包與完整版均採按需讀圖及動態釋放；引擎包須自行匯入合法資料。
V2.1 沿用 V2.0 全部功能，修正競技場與領料頁的滑鼠可點區，並以新版重錄繁中與英文推廣影片，見[V2.1 交付](docs/verification/repack-v2.1.0-20261215.md)。
V2.0 包含[v1.0.6修正、v1.0.7工具列與可選輔助](docs/verification/repack-v1.0.7-20261024.md)及下列新功能，見[V2.0 交付](docs/verification/repack-v2.0.0-20261209.md)。
工具列可即時切換：F2語言、F3字型、F4字級、F11原貌／HD。
下拉選單可用滑鼠或方向鍵與Enter操作，Esc返回，偏好獨立保存。英文沿用原版文字；
字級提供80至150%，長段落重排，密集原生格線限制到100%。
沒有手動語言偏好時依系統偵測，F2可改選語言或「跟隨系統」。中文與英文字型分開保存。
英文與即時控制已完成代表性抽驗，已知限制及校對範圍見[英文支援](docs/spec/044-english-support.md)。
V2.0 另加入競技場升階賽材料獎品、六種鐵匠配方，以及原貌／HD兩種主題的物品小圖。
打造使用角色自己的材料與金錢，成品可裝備並沿既有格式保存；規則與驗證範圍見[競技場與鐵匠](docs/spec/045-arena-smith.md)及[物品小圖](docs/spec/046-item-icons.md)。
公開 v1.0.5 引擎包尚未包含這些功能。
目前採[受控場景驗收](docs/spec/040-controlled-scene-acceptance.md)：允許鎖血與提高攻擊，
抵達指定場景後確認中文與畫面。登記場景已通過，結果見[驗收收據](docs/verification/controlled-scenes-20261011.md)。
本版包含住宅告示、中文目錄、結局排版修正、HD介面與頭像、四首原創室內樂，以及遊戲內F9配樂與F10畫面切換。
建立隊伍與[商店購買](docs/verification/player-path/town-shop-receipt.json)已有操作收據；七段結局已通過受控展示，
從新開局正常完成全部任務至結局仍未驗證。13類畫面與操作介面的HD已納入本版，見[完整HD驗收](docs/verification/hd-full-runtime-20261017.md)與[封包驗收](docs/verification/release-v1.0.3-20261017.md)。

## 更新重點

V2.1 完整版包含以下各版的修正與新增功能，純 EGA 與 EGA＋HD 均適用。
公開 v1.0.5 引擎包尚未包含這些更新；本機完整版入口見[開始遊玩](#開始遊玩)。

### V2.1：競技場與領料頁的滑鼠操作

出城後的競技場與領料頁，滑鼠點得到 NO 與 U-TURN，領料頁可點列領取（[驗收](docs/verification/arena-mouse-20261210.md)）。
Android 版觸控操作仍在開發，未隨本版交付，規格見 [SPEC-047](docs/spec/047-android-touch.md)。

### V2.0：英文介面、字型字級、鐵匠打造與戰鬥加速

| 玩家需求 | 新增功能 |
|---|---|
| 用英文遊玩，或隨時切回中文 | F2 即時切換繁中、英文或「跟隨系統」，英文沿用原版文字。 |
| 字太小或想換字型 | F3 依目前語言選字型，中文另有粉圓柔邊；F4 字級 80 至 150%，長段落重排。 |
| 比較原貌與 HD | EGA＋HD 版可按 F11 在同一位置切換原貌 EGA 與 HD；純 EGA 版會提示缺少 HD 素材。 |
| 取得新武器與護甲 | 競技場升階賽獎勵材料；鐵匠用角色自己的材料與金錢打造六種配方，成品可裝備並保存。 |
| 戰鬥太慢 | F8 加入重複射擊、未接敵快轉，以及選敵圓環 1×、1.5×、2× 播放速度，三項跨重啟保存。 |
| 長戰鬥中途離開 | 每輪開始按 F5 或點「戰鬥存檔」，重新啟動後回到同一回合。 |

操作細節見[工具列與可選輔助](#工具列與可選輔助)與[遊戲字型設定](#遊戲字型設定)，六包與推廣影片的驗收見[V2.0 交付](docs/verification/repack-v2.0.0-20261209.md)。

### v1.0.7：工具列與可選輔助

| 玩家需求 | 新增功能 |
|---|---|
| 集中調整畫面、配樂與輔助 | 新增上方工具列，提供原貌／HD切換、配樂、輔助、暫停與快捷鍵說明；支援滑鼠及鍵盤。設定頁開啟時遊戲暫停，返回時要求先放開輸入，避免誤觸遊戲操作。 |
| 降低疲勞與恐懼造成的難度 | 可分別開啟玩家不疲勞、敵疲勞1／2／3／6倍及免怯戰。每次啟動預設關閉，敵疲勞回復量保持原規則；不疲勞不會復活或免除傷害。 |
| 永久強化指定角色或全隊 | 可對目前發言者或全隊設定屬性下限、已學武器技能下限及金幣下限。技能預填200、金幣預填9000，只補不足部分，不降低既有較高數值。修改在住宿時保存，關閉輔助不會還原；戰鬥結束後才能永久修改角色。 |
| 清楚區分含HD與不含HD的完整版 | 三平台各提供純EGA及EGA＋HD，分別放在`full/ega/`與`full/ega-hd/`。兩類都包含本次修正、工具列、中文與配樂。 |

疲勞與怯戰本身屬於遊戲規則；v1.0.7 的強化是玩家自行選用的輔助。
完整操作與正式截圖見[工具列與可選輔助](#工具列與可選輔助)，測試範圍見[工具列驗收](docs/verification/assist-toolbar-20261024.md)。

### v1.0.6：試玩回報修正

| 原本遇到的問題 | 修正後的操作與結果 |
|---|---|
| 住宿已扣款，但重開找不到角色，必須手動搬動存檔或加`-load` | 啟動時自動讀回住宿保存的`save.dat`，恢復角色、裝備與金幣。一般續玩不需搬檔或額外參數；壞檔會顯示錯誤並停止，避免被預設狀態覆蓋。 |
| 騎馬遇敵或部分詢問選項的方向鍵無效，怎麼選結果都一樣 | 詢問選項接受方向鍵，也保留逗號／句號移動選項，再按Enter確認。 |
| 檢視人物或裝備時，無法用數字鍵換人 | 人物與裝備頁恢復以1至6切換隊員；送禮、付款或確認物品動作時仍依該流程處理。 |
| 建立角色命名時無法正常輸入大小寫 | 名稱輸入保留Shift及Caps Lock產生的大小寫。 |
| 武器店、防具店的販賣圖示沒反應，清單或法術修改選項點不到 | 接回背包物品販賣流程，並修正商店、招募、訓練、法術清單與編輯欄位的滑鼠點選。販賣可確認或取消，成交後住宿保存可保留金幣與物品變更。 |
| 選完武器攻擊方式，就直接跳到防禦，缺少攻擊部位 | 需要選部位的攻擊方式會先顯示上／中／下選項，再進防禦選擇；可選部位仍依攻擊方式與目標體型決定。 |
| 地圖方向鍵長按不會連走，滾輪又容易直接略過遭遇 | 地圖支援方向鍵長按連走；遇到門口、遭遇或詢問會停止，放開再按才繼續。滾輪可移動游標，不會確認遭遇或略過戰鬥訊息。 |

另已實際點選驗證護甲店鐵砧的合身調整與減重流程。護甲調整沿用既有功能，新物品打造另依[SPEC-045](docs/spec/045-arena-smith.md)。
詳細修正與驗證範圍見[試玩回報驗收](docs/verification/player-feedback-20261024.md)。

## 遊戲背景

故事發生在阿什塔拉瑞亞半島。人類、精靈與矮人原本各有聚落，巫師 Pildar 卻帶領
獸人、巨魔與食人魔大軍發動黑暗戰爭。矮人的要塞陷落，Shellernoon 遭到長年圍攻，
各族為守住家園付出慘重代價。

騎士 Seggallion 聯合人類、精靈與歸來的矮人軍隊，終於解除了圍城。Pildar 帶著殘部
退往湖中島嶼的黑塔。戰後十五年，各地修築道路、恢復貿易，逐漸重建生活。

如今 Seggallion 失蹤，北方襲擊不斷，森林裡的怪物也再度增多。玩家建立最多六人的
冒險隊，從旅店出發，在城鎮打聽消息、接取委託，再深入荒野與遺跡，為這片尚未恢復
安寧的土地尋找出路。背景依原版手冊的[阿什塔拉瑞亞王國](docs/manual/chapters/08-realm-of-ashtalarea.md#黑暗戰爭)
整理；隊伍與冒險流程見[開始冒險](docs/manual/chapters/01-getting-started.md)。

本作著重隊伍編成與回合規劃。玩家替每位隊員安排移動、攻擊與防禦，再觀看雙方行動；
裝備、傷勢和疲勞都會影響決策。回城後可治療、訓練、買賣裝備，並在旅店住宿保存。
玩法與操作見[繁體中文手冊](docs/manual/README.md)。

這套構想始於 1981 年四位玩家對紙筆與電腦角色扮演遊戲的討論。Todd Porter 後來製作
原型，與 Origin Systems 合作發行。開發經過見手冊的[《武士傳說》的誕生](docs/manual/chapters/00-front-matter.md)。

## 開始遊玩

目前公開引擎版為 [v.1.0.5-20261018](https://github.com/wicanr2/kol-remake-cht/releases/tag/v.1.0.5-20261018)。
GitHub提供六個引擎包，須自行匯入合法持有、已抽取且符合雜湊的遊戲資料。
匯入工具需要Python 3.11以上，命令與各平台存檔位置見包內`README.txt`。

| 平台 | 純 EGA 引擎包 | EGA＋HD 引擎包 |
|---|---|---|
| Windows AMD64 | [8.63 MB](https://github.com/wicanr2/kol-remake-cht/releases/download/v.1.0.5-20261018/kol-v.1.0.5-20261018-release-ega-windows-amd64.zip) | [8.67 MB](https://github.com/wicanr2/kol-remake-cht/releases/download/v.1.0.5-20261018/kol-v.1.0.5-20261018-release-ega-hd-windows-amd64.zip) |
| Linux x86_64 | [9.52 MB](https://github.com/wicanr2/kol-remake-cht/releases/download/v.1.0.5-20261018/kol-v.1.0.5-20261018-release-ega-linux-x86_64.AppImage) | [9.56 MB](https://github.com/wicanr2/kol-remake-cht/releases/download/v.1.0.5-20261018/kol-v.1.0.5-20261018-release-ega-hd-linux-x86_64.AppImage) |
| macOS ARM64／Intel | [16.09 MB](https://github.com/wicanr2/kol-remake-cht/releases/download/v.1.0.5-20261018/kol-v.1.0.5-20261018-release-ega-macos-universal.zip) | [16.13 MB](https://github.com/wicanr2/kol-remake-cht/releases/download/v.1.0.5-20261018/kol-v.1.0.5-20261018-release-ega-hd-macos-universal.zip) |

[SHA-256校驗碼](https://github.com/wicanr2/kol-remake-cht/releases/download/v.1.0.5-20261018/SHA256SUMS.txt)與[引擎包驗收](docs/verification/release-v1.0.5-20261018.md)可核對下載內容。
純EGA匯入912份資料，HD選項停用；EGA＋HD匯入1744份資料，可在遊戲中以F10切換。
兩版匯入後均有中文、四首配樂及獨立F9，沿用kol-save-v3。

HD圖片用到時才解碼與載入。快取有容量上限，久未使用的圖片會釋放；
回到EGA時釋放HD快取，再切回時重新讀取目前場景。讀圖失敗會回到EGA並顯示中文提示。
首次切HD需要等候讀圖，Windows真機時間尚未量測。
Linux／Wine實際封包開場、組隊與F10已在4 GiB記憶體上限驗證；macOS只有結構驗證，真機仍待驗。
記憶體修正見[原驗收](docs/verification/windows-memory-20261017.md)及[V2.0 交付](docs/verification/repack-v2.0.0-20261209.md#打包前修正的記憶體上漲)。

<details>
<summary>本機完整版，已含遊戲與配樂資料</summary>

完整版含原作衍生資料，只留本機。純EGA約27至38 MB，EGA＋HD約1.28至1.31 GB。
兩類分別放在`full/ega/`與`full/ega-hd/`，各有三平台封包；[SHA-256清冊](dist-all/v.2.1.0-20261215/SHA256SUMS.json)可核對下載。

| 平台 | 純 EGA | EGA＋HD | 開啟方式 |
|---|---|---|---|
| Linux x86_64 | [AppImage，約 28 MB](dist-all/v.2.1.0-20261215/full/ega/kol-v.2.1.0-20261215-full-ega-linux-x86_64.AppImage) | [AppImage，約 1.28 GB](dist-all/v.2.1.0-20261215/full/ega-hd/kol-v.2.1.0-20261215-full-ega-hd-linux-x86_64.AppImage) | `chmod +x` 後執行；沒有 FUSE 可加 `--appimage-extract-and-run` |
| Windows AMD64 | [ZIP，約 27 MB](dist-all/v.2.1.0-20261215/full/ega/kol-v.2.1.0-20261215-full-ega-windows-amd64.zip) | [ZIP，約 1.30 GB](dist-all/v.2.1.0-20261215/full/ega-hd/kol-v.2.1.0-20261215-full-ega-hd-windows-amd64.zip) | 解壓後開啟 `kol.exe` |
| macOS ARM64／Intel | [universal ZIP，約 38 MB](dist-all/v.2.1.0-20261215/full/ega/kol-v.2.1.0-20261215-full-ega-macos-universal.zip) | [universal ZIP，約 1.31 GB](dist-all/v.2.1.0-20261215/full/ega-hd/kol-v.2.1.0-20261215-full-ega-hd-macos-universal.zip) | 開啟 `武士傳說.app`；只有建置與結構驗收 |

</details>

[繁中推廣影片，120秒](dist-all/v.2.1.0-20261215/promo/kol-v.2.1.0-20261215-promo-zh-Hant-1080p.mp4)與
[英文版，120秒](dist-all/v.2.1.0-20261215/promo/kol-v.2.1.0-20261215-promo-en-1080p.mp4)
實際操作城鎮與旅店、F2語言、F3字型與F4字級、F11畫面切換、鐵匠打造、任務遭遇、F8戰鬥輔助、
戰鬥回合、F5回合存檔及重新啟動續玩，也只留本機。
[既有Release](https://github.com/wicanr2/kol-remake-cht/releases)與tag保持；本機交付只保留本頁最新版。

[HD圖像與配套檔案](assets/hd/)已完整加入GitHub，共832份，包含727張PNG；[HD配樂](assets/audio/hd/)另有4首OGG與2份清冊／授權文件。全數與本版封包輸入雜湊相符。[公開範圍與權利說明](docs/RELEASE-RIGHTS-REVIEW.md#儲存庫公開化與hd全量收錄)及[逐檔清冊](docs/verification/public-repository-20261017.json)保留來源、Git blob與SHA-256。既有素材manifest沿用驗收時文字，公開收錄不變更原作或第三方權利。
嚴格原版一致性與平台真機驗收另列後續研究，
目前狀態以 [CONTEXT.md](CONTEXT.md) 與 [工作清單](WORKLIST.md) 為準。

## 工具列與可選輔助

`v.2.1.0-20261215`本機六包已包含上方工具列與可選輔助；公開v1.0.5引擎包尚未包含。
規格見 [SPEC-042](docs/spec/042-assist-toolbar.md)。
[操作與保存驗收](docs/verification/assist-toolbar-20261024.md)附正式程式截圖及測試範圍。

![正式遊戲的工具列與輔助控制](docs/screenshots/current-assists-zh.png)

| 工具列 | 快捷鍵 | 操作 |
|---|---|---|
| 原貌／HD畫面 | 畫面設定內選取 | 直接切換圖像；純EGA版沒有HD素材時會提示 |
| 輔助 | F8 | 展開第二列，直接設定玩家不疲勞、敵疲勞倍率、免怯戰與角色強化 |
| 配樂 | F9 | 開關配樂 |
| 畫面 | F10 | 開啟既有畫面設定 |
| 暫停 | F7 | 暫停或繼續遊戲 |
| 快捷鍵 | 點選 | 查看工具列按鍵說明 |
| 收起 | F12 | 隱藏或顯示工具列，保留完整遊戲畫面 |

設定頁開啟時遊戲暫停。方向鍵或Tab移動焦點，Enter執行，Esc返回。
V2.0 的 F8 另提供重複射擊、未接敵快轉，以及選敵圓環的 1×、1.5×、2× 播放速度。
這三項會跨重啟保存。未接敵快轉只推進玩家已確認的回合，看見敵人就交回控制。[戰鬥加速規格](docs/spec/028-optional-battle-speed.md)
戰鬥輔助每次啟動都關閉。敵疲勞可選1、2、3、6倍，只增加疲勞累積量，休息回復保持。
免怯戰避免隊員因恐懼取消行動；不疲勞不會復活角色或免除傷害。「戰鬥輔助歸零」關閉這些效果。

![正式遊戲的永久角色強化面板](docs/screenshots/current-character-assists-zh.png)

角色強化先選「目前發言者」或「全隊」，輸入下限，再按該列「套用」或「補足」。
欄位可用Ctrl+A清空，Backspace刪字。屬性下限使用人物頁單位，範圍1至170；
已學技能範圍1至200，預填200；金幣預填9000，只補不足部分。既有較高數值不降低，
也不增加未學武器技能。戰鬥結束後才能永久修改角色。

強化立即改變角色，住宿時隨正常存檔保存。關閉輔助不會還原已改的數值。
`toolbar.json`另存輸入偏好，不保存戰鬥輔助啟用狀態，也不改變`save.dat`格式。
本功能依玩家提供的修改說明實作；對方倉庫為空，沒有合併對方程式碼。

工具列字型使用粉圓2.1，離線轉為PNG後內嵌；[來源與雜湊](internal/game/toolbarfont/source.json)
及[OFL授權](internal/game/toolbarfont/OFL.txt)隨程式保存。

### 遊戲字型設定

V2.0 可由F3下拉或「畫面 F10 → 字型」依目前語言選字型。
中文提供「現有字型」與「粉圓柔邊」；英文另提供原版點陣、Source Serif 4、
Atkinson Hyperlegible Next及IBM Plex Mono。中英分別記住選擇，預設維持現有字型。

![遊戲內繁中字型選單](docs/screenshots/current-fonts-zh.png)

- 用滑鼠點選「字型」分頁，再點選字型；鍵盤可用左右鍵切分頁、上下鍵或Tab移焦、Enter套用。
- 切換後立即預覽。預設使用現有字型，選擇另存於使用者設定目錄的`kol-remake-cht/toolbar.json`，重開遊戲仍保留。
- EGA與HD都能切換，粉圓支援中文、英文與英數字；字距與操作位置保持，缺字時沿用現有字模。
- 工具列及設定頁使用粉圓。Esc返回遊戲，返回後先放開按鍵。

三款現代英文字型採固定OFL來源，離線烘成PNG，不需安裝字型。
[字模、來源與授權](internal/game/englishfont/source.json)及[重生工具](tools/bake_english_fonts.py)隨專案保存。
原版點陣沿合法匯入的原作字模，不嵌入引擎；缺少的標點沿現有字模並記錄。

字型偏好不改角色存檔，也不需要住宿保存。來源採用與Zeliard相同的jf open粉圓2.1，
離線產生兩種尺寸的PNG後內嵌，不需安裝字型。[來源與雜湊](internal/game/roundedfont/source.json)、
[初版規格](docs/spec/043-rounded-game-font.md)與[初版驗收](docs/verification/rounded-font-20261024.md)另列。
英文與字級的後續範圍見[英文支援規格](docs/spec/044-english-support.md)。

遊戲操作與重製版快捷鍵如下。F1至F4、F11自V2.0起提供。

| 鍵 | 作用 |
|---|---|
| 方向鍵 | 移動 |
| `A` `S` `Z` `X` | 斜走 |
| `,` `.` | 移動畫面下方圖示列的白框 |
| Enter | 執行 |
| Esc | 回上一頁 |
| F1 | 快捷鍵說明 |
| F2 | 語言選單，中英立即切換 |
| F3 | 字型選單 |
| F4 | 遊戲字級選單 |
| F9 | 獨立開關配樂，預設開啟 |
| F10 | 開啟畫面設定；附 HD 素材的版本可切換 EGA／HD |
| F11 | 切換原貌／HD |
| Ctrl+Q | 離開 |

滑鼠可以直接點選單、清單與圖示列，右鍵等於 Esc，滾輪上下移動游標。點某一列
送出的是對應鍵盤操作；本專案接受滑鼠替代，只要求玩家操作結果等價。
不同畫面的滑鼠命中與正常玩家流程仍須逐項驗收，不以共用按鍵處理宣稱全部畫面已對拍。

互動模式沒有手動語言偏好時，自動偵測系統語言；中文使用繁中，其他未支援語言使用英文。
F2可即時選繁中、英文或「跟隨系統」。手動偏好優先於系統，明確`-lang`優先於已保存偏好。
原有320×200英文批次對拍入口保留。住宿存檔寫在使用者
設定目錄（Linux `~/.config/kol-remake-cht/`、macOS
`~/Library/Application Support/kol-remake-cht/`、Windows `%AppData%\kol-remake-cht\`），
用 `-load <路徑>` 讀回來。
v1.0.6起已加入自動讀回既有存檔，並修正試玩回報的選項、販賣與攻擊部位操作；V2.0完整版已包含，
見[驗證範圍](docs/verification/player-feedback-20261024.md)。目前下載的 v1.0.5 仍需明確 `-load`。

V2.0 可在每輪開始、第一位可規劃隊員的主指令列按 F5，或點 F8 工具列的「戰鬥存檔」。
續玩點存成相鄰的 `save.dat.battle.json`。一般啟動會接續有效的戰鬥存檔；可用
`-load save.dat` 指定旅店存檔。住宿更新存檔後，後續啟動會以新的旅店存檔為準。
[存讀檔規格](docs/spec/023-complete-save.md)

Windows 雙擊啟動後的錯誤日誌位於 `%AppData%\kol-remake-cht\kol.log`，前次紀錄為 `kol-previous.log`。

macOS 那一份沒有 Apple 開發者簽章，第一次開啟要在「系統設定 → 隱私權與安全性」
按「仍要打開」，或先執行 `xattr -dr com.apple.quarantine`。Windows 與 macOS
都還沒有真機驗收。

## 目前畫面

以下為 Linux 開發版遊戲視窗截圖，使用隔離存檔進入代表性場景。片頭、書本、建角與雪景由同版程式以受控場景擷取。上方列出的下載版發布較早，版本與驗收範圍見[目前狀態](CONTEXT.md)。

### 繁體中文與英文 HD 總覽

兩組依序展示旅店對話、城鎮、野外、怪物遭遇、戰鬥規劃及法術編輯。點圖可開啟完整總覽。

[![繁體中文 HD 總覽](docs/screenshots/current-overview-zh.png)](docs/screenshots/current-overview-zh.png)

[![English HD overview](docs/screenshots/current-overview-en.png)](docs/screenshots/current-overview-en.png)

### 英文介面與對話

上方工具列可用 F2 切換語言、F3 選字型、F4 調整字級、F8 開啟輔助選單、F11 切換原貌與 HD。戰鬥每輪開始規劃時，可在輔助選單存檔。[英文支援規格](docs/spec/044-english-support.md)

| 英文旅店對話，Source Serif 4、150% | 英文字型選單 |
|---|---|
| ![English inn dialogue in HD](docs/screenshots/current-inn-dialogue-en-hd.png) | ![English font menu in HD](docs/screenshots/current-fonts-en.png) |
| **英文野外任務問句** | **英文戰鬥規劃** |
| ![English quest prompt in HD](docs/screenshots/current-quest-en-hd.png) | ![English combat planning in HD](docs/screenshots/current-battle-en-hd.png) |
| **英文法術編輯器** | **英文原貌顯示設定** |
| ![English spell editor in HD](docs/screenshots/current-spell-editor-en.png) | ![English display settings in EGA](docs/screenshots/current-settings-en-ega.png) |
| **英文原貌旅店對話** | **英文戰鬥輔助選單** |
| ![English inn dialogue in Original mode](docs/screenshots/current-inn-dialogue-en-ega.png) | ![English combat assists toolbar in HD](docs/screenshots/current-battle-assists-en-hd.png) |

### 繁中原貌與 HD

原貌模式保留 EGA 像素美術，HD 使用手繪場景、角色與操作介面。兩種畫面都可遊玩繁體中文或英文。下列各列取自同一組場景輸入。遊戲中可按 F11 在同一位置切換。

| 繁中原貌 | 繁中 HD |
|---|---|
| ![原貌片頭騎士](docs/screenshots/current-title-ega.png) | ![手繪片頭騎士](docs/screenshots/current-title-hd.png) |
| ![原貌書封](docs/screenshots/current-cover-ega.png) | ![手繪書封](docs/screenshots/current-cover-hd.png) |
| ![原貌目錄](docs/screenshots/current-contents-ega.png) | ![手繪書頁與目錄](docs/screenshots/current-contents-hd.png) |
| ![原貌建角](docs/screenshots/current-character-ega.png) | ![手繪角色建角](docs/screenshots/current-character-hd.png) |
| ![原貌旅店門面](docs/screenshots/current-inn-door-zh-ega.png) | ![手繪旅店門面](docs/screenshots/current-inn-door-zh-hd.png) |
| ![原貌旅店與六人隊伍](docs/screenshots/current-inn-zh-ega.png) | ![手繪旅店與六人隊伍](docs/screenshots/current-inn-zh-hd.png) |
| ![原貌甲冑店清單](docs/screenshots/current-armor-ega.png) | ![手繪甲冑店與商品清單](docs/screenshots/current-armor-hd.png) |
| ![原貌雪景](docs/screenshots/current-snow-ega.png) | ![手繪雪景](docs/screenshots/current-snow-hd.png) |
| ![原貌怪物遭遇](docs/screenshots/current-encounter-zh-ega.png) | ![HD 怪物遭遇](docs/screenshots/current-encounter-zh-hd.png) |
| ![原貌戰鬥規劃](docs/screenshots/current-battle-zh-ega.png) | ![手繪戰鬥規劃](docs/screenshots/current-battle-zh-hd.png) |
| ![原貌畫面設定](docs/screenshots/current-settings-zh-ega.png) | ![HD 畫面設定](docs/screenshots/current-settings-zh-hd.png) |

目前截圖的程式、操作、狀態及檔案雜湊見[截圖清冊](docs/screenshots/current-manifest.json)。
各批素材驗收及原版 DOS 對照見[歷史截圖索引](docs/screenshots/README.md#歷史比較與驗收)。

## HD 範圍與驗收

本版已納入核准的四首原創中世紀室內樂：[標題與旅店](docs/verification/hd-music-20261012/review.html)、
[探索與戰鬥](docs/verification/hd-adventure-music-20261013/review.html)。試聽頁附OGG、分軌、三輪循環與來源授權。
配樂預設開啟，按F9或點下緣「配樂」獨立切換；切換EGA／HD時持續播放，開關只在本次遊玩有效。
接入與驗證見[配樂收據](docs/verification/hd-music-runtime-20261013.md)。現行發行包包含四首配樂及已驗收雷聲。

三平台完整版`v.1.0.3-20261017`已納入[13類圖形與操作介面](docs/verification/hd-completion-20261014.md#目前覆蓋)，包括書本、建角、商店與服務子頁、人物裝備、七城與世界地圖、戰鬥、傷勢、天候及事件。各批依受控場景核對中文、畫面與F10，資料及自訂點陣保留既有用途。

HD採1920×1200原比例。預設使用EGA；點下緣「畫面F10」或按F10選HD，即可在同一場景比較，Esc返回遊戲。切換在本次遊玩有效。鍵鼠、縮放、舊v3及正常住宿存讀檔的驗收見[遊戲內切換](docs/verification/display-switch-runtime-20261012.md)與[本版封包驗收](docs/verification/release-v1.0.3-20261017.md)。

[完整接入驗收](docs/verification/hd-full-runtime-20261017.md)列出來源與限制；[素材契約](docs/spec/039-hd-art-ui.md)保存尺寸、透明、索引與取樣規則。圖片展示、正常操作抽樣與原版一致性各依自己的收據範圍判讀。

## 專案起源

這個計畫起於華人老遊戲玩家對《武士傳說》的長期記憶：它把細緻的角色建立、紙娃娃
裝備、疲勞與預先規劃攻防帶進電腦角色扮演遊戲，卻也因每回合選項繁多、反覆確認和大型
戰場而顯得非常緩慢。這種「值得保存的深度」與「阻礙今日玩家接近的摩擦」正是重製的
出發點；它們目前只是玩家體驗假說，之後仍須以說明書與原版實玩逐項驗證。

魔旅士在 2010 年 4 月 16 日發表的
[〈Knights of Legend 武士傳說〉](https://morrisjfwong.com/blog/knights-of-legend-%E6%AD%A6%E5%A3%AB%E5%82%B3%E8%AA%AA-dos-game/)
是本專案的重要起源：他記得本作變化多、耐玩、畫面在當年相當出色，也具體描述戰鬥
難度高、普通遭遇可能拖上很久，以及隊伍編成、地形、斥候、逃跑與武器保管等玩家生存
經驗。他還提到自己期待中文使用手冊；這直接支持本專案把完整繁體中文說明書列為主要
交付物，而不只是附帶翻譯。

另一項可回查來源是
[《CRPG 通鑑》中文版〈傳說騎士〉](https://crpgbook.cn/2022/01/01/065-knights-of-legend/)，
該文整理了遊戲的開發背景、細緻世界觀與戰鬥系統，也同樣指出繁複操作和漫長戰鬥的
代價。這些文章說明「值得保存的系統深度」和「值得重新檢視的操作節奏」為何同時存在；
它們屬於玩家觀點與專案動機，不會被直接當成原版規則證據。

## 已確認的原版畫面

以下兩張外部截圖來自魔旅士的原文。它們已和固定原版
`COMBPICS.0` 的解碼結果做配準交叉驗證：左圖對應 archive 圖號 0，右圖對應圖號 1。
這項證據確認場景身分、幾何與方向，不代表 JPEG 與解碼 PNG 逐像素相同；量化結果見
[COMBPICS 視覺 oracle](docs/re/combpics-visual-oracle.json)。

| 戰鬥失利後逃跑（圖號 0） | 競技場戰敗（圖號 1） |
|---|---|
| [![《武士傳說》逃跑戰鬥畫面](https://morrisjfwong.com/blog/wp-content/uploads/2010/03/kol-flee-001a-s.jpg)](https://morrisjfwong.com/blog/knights-of-legend-%E6%AD%A6%E5%A3%AB%E5%82%B3%E8%AA%AA-dos-game/) | [![《武士傳說》競技場戰敗畫面](https://morrisjfwong.com/blog/wp-content/uploads/2010/04/war-lose-001a-s.jpg)](https://morrisjfwong.com/blog/knights-of-legend-%E6%AD%A6%E5%A3%AB%E5%82%B3%E8%AA%AA-dos-game/) |

圖片著作權屬原權利人；此處作研究來源標示與外部引用，不授予再利用或散布權。本儲存庫依使用者明確決定公開，收錄已驗證且有來源清冊的原版衍生PNG及HD。原作散布授權仍未確認；RRSAL-1.0不授予原作素材權利。現行範圍見[公開化審查](docs/RELEASE-RIGHTS-REVIEW.md#儲存庫公開化與hd全量收錄)，原始ZIP、EXE、PDF及音訊輸入仍不加入Git。

## 現況與入口

- 公開 GitHub 儲存庫：[wicanr2/kol-remake-cht](https://github.com/wicanr2/kol-remake-cht)
- 專案規則：[AGENTS.md](AGENTS.md)
- 目前真相與交接：[CONTEXT.md](CONTEXT.md)
- 唯一工作清單：[WORKLIST.md](WORKLIST.md)
- 工作歷程：[WORKLOG.md](WORKLOG.md)
- 逆向知識庫：[docs/re/README.md](docs/re/README.md)
- 規格狀態：[docs/spec/README.md](docs/spec/README.md)
- 中文說明書：[docs/manual/README.md](docs/manual/README.md)
- 目前畫面：[docs/screenshots/README.md](docs/screenshots/README.md)

79 頁玩家手冊與 5 頁參考卡已完成繁體中文 Markdown 校對。現行程式涵蓋建角、
城鎮、世界、戰鬥、任務與存讀檔；可玩性、最新正常玩家路徑和原版一致性分開驗收。
目前的實際缺口、證據等級與下一閘門以 [CONTEXT.md](CONTEXT.md) 和
[WORKLIST.md](WORKLIST.md) 為準；舊自評留在工作清單的歷史段落，逐輪進度見
[WORKLOG.md](WORKLOG.md)。

## 授權、致謝與聲明

本專案採**復古重製 source-available 授權條款 1.0（RRSAL-1.0）**，全文見
[`LICENSE`](LICENSE)。**這不是開源授權**——非商業限制不符合 OSI 的開源定義，
正確的說法是 source-available（原始碼公開的專有授權）。

- **非商業用途免費**，不必事先取得同意：使用、重製、散布、修改並散布修改版、
  做其他語言的版本。條件是保留條款全文、標明改了什麼與原始出處、不收費、
  不散布原版素材。
- **實況、影片、評論、報導、論文與展覽明示允許**，而且**平台分潤與觀眾贊助不算
  商業使用**。請署名作品名、作者與儲存庫網址。
- **商業用途要先洽談**：販售、付費或訂閱、隨商品或服務散布、廣告與內購、營利事業
  營運中使用、商業展覽。歡迎來信 <wicanr2@gmail.com>。
- **授權範圍不包含原版的任何東西**：Origin Systems 及其權利繼受人持有原版的執行檔、
  資料檔、美術、音樂、音效、地圖、遊戲文字與商標。本儲存庫裡由原版重生的 PNG、
  原版執行畫面截圖、譯文中保留的原版英文字串，以及由原版量測得出的位址與數值表，
  其中屬於原版的部分仍屬原權利人；條款第 2 條逐項寫明了界線。
- 第三方元件依各自授權：中文點陣字模烘製自 **Noto Sans CJK TC**（SIL Open Font
  License 1.1），HD字模使用Noto Serif CJK TC；配樂試聽使用FluidR3 GM音色庫（MIT）。執行期使用 **Ebitengine** 及其相依套件。

原版執行檔、資料、美術、地圖、音樂、音效與轉換後素材均受獨立權利限制；
程式碼授權不代表可散布這些內容。
