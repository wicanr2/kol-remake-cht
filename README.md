# 《武士傳說》繁體中文重製

**繁體中文** | [English](README.en.md)

這是 Origin Systems *Knights of Legend* 的繁體中文乾淨重寫專案。重製版用 Go 與
Ebitengine，執行期只讀經可重現流程抽出的 PNG；正式音訊使用 Ogg Vorbis。標題雷聲已通過人耳驗收與[正常播放驗證](docs/verification/audio/README.md)。

目前提供書本與建角、組隊、城鎮與世界探索、戰鬥、任務、結局及 kol-save-v3 保存。
本機完整版為 `v.1.0.7-20261024`，Linux、Windows、macOS 各提供純 EGA 與 EGA＋HD，共六包。
三平台引擎包與完整版均採按需讀圖及動態釋放；引擎包須自行匯入合法資料。
本機新版已含[v1.0.6修正、v1.0.7工具列與可選輔助](docs/verification/repack-v1.0.7-20261024.md)，並重新錄製操作影片。
開發版提供中英即時切換與獨立工具列：F2語言、F3字型、F4字級、F11原貌／HD。
下拉選單可用滑鼠或方向鍵與Enter操作，Esc返回，偏好獨立保存。英文沿用原版文字；
字級提供80至150%，長段落重排，密集原生格線限制到100%。
沒有手動語言偏好時依系統偵測，F2可改選語言或「跟隨系統」。中文與英文字型分開保存。
開發版英文與即時控制已完成代表性抽驗，已知限制及校對範圍見[英文支援](docs/spec/044-english-support.md)。
開發版另加入競技場升階賽材料獎品、六種鐵匠配方，以及原貌／HD兩種主題的物品小圖。
打造使用角色自己的材料與金錢，成品可裝備並沿既有格式保存；規則與驗證範圍見[競技場與鐵匠](docs/spec/045-arena-smith.md)及[物品小圖](docs/spec/046-item-icons.md)。以上功能尚未納入下載封包。
既有發行包尚未包含這批英文功能，候選未分享。
目前採[受控場景驗收](docs/spec/040-controlled-scene-acceptance.md)：允許鎖血與提高攻擊，
抵達指定場景後確認中文與畫面。登記場景已通過，結果見[驗收收據](docs/verification/controlled-scenes-20261011.md)。
本版包含住宅告示、中文目錄、結局排版修正、HD介面與頭像、四首原創室內樂，以及遊戲內F9配樂與F10畫面切換。
建立隊伍與[商店購買](docs/verification/player-path/town-shop-receipt.json)已有操作收據；七段結局已通過受控展示，
從新開局正常完成全部任務至結局仍未驗證。13類畫面與操作介面的HD已納入本版，見[完整HD驗收](docs/verification/hd-full-runtime-20261017.md)與[封包驗收](docs/verification/release-v1.0.3-20261017.md)。

## v1.0.7 與 v1.0.6 更新重點

v1.0.7 完整版包含以下兩版的修正與新增功能，純 EGA 與 EGA＋HD 均適用。
公開 v1.0.5 引擎包尚未包含這些更新；本機完整版入口見[開始遊玩](#開始遊玩)。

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
記憶體修正見[原驗收](docs/verification/windows-memory-20261017.md)，完整版見[六包驗收](docs/verification/repack-v1.0.7-20261024.md)。

<details>
<summary>本機完整版，已含遊戲與配樂資料</summary>

完整版含原作衍生資料，只留本機。純EGA約19至26 MB，EGA＋HD約1.27至1.30 GB。
兩類分別放在`full/ega/`與`full/ega-hd/`，各有三平台封包；[SHA-256清冊](dist-all/v.1.0.7-20261024/SHA256SUMS.json)可核對下載。

| 平台 | 純 EGA | EGA＋HD | 開啟方式 |
|---|---|---|---|
| Linux x86_64 | [AppImage，約 20 MB](dist-all/v.1.0.7-20261024/full/ega/kol-v.1.0.7-20261024-full-ega-linux-x86_64.AppImage) | [AppImage，約 1.27 GB](dist-all/v.1.0.7-20261024/full/ega-hd/kol-v.1.0.7-20261024-full-ega-hd-linux-x86_64.AppImage) | `chmod +x` 後執行；沒有 FUSE 可加 `--appimage-extract-and-run` |
| Windows AMD64 | [ZIP，約 19 MB](dist-all/v.1.0.7-20261024/full/ega/kol-v.1.0.7-20261024-full-ega-windows-amd64.zip) | [ZIP，約 1.29 GB](dist-all/v.1.0.7-20261024/full/ega-hd/kol-v.1.0.7-20261024-full-ega-hd-windows-amd64.zip) | 解壓後開啟 `kol.exe` |
| macOS ARM64／Intel | [universal ZIP，約 26 MB](dist-all/v.1.0.7-20261024/full/ega/kol-v.1.0.7-20261024-full-ega-macos-universal.zip) | [universal ZIP，約 1.30 GB](dist-all/v.1.0.7-20261024/full/ega-hd/kol-v.1.0.7-20261024-full-ega-hd-macos-universal.zip) | 開啟 `武士傳說.app`；只有建置與結構驗收 |

</details>

[124秒更新推廣影片](dist-all/v.1.0.7-20261024/promo/kol-v.1.0.7-20261024-updates-promo-1080p.mp4)
重新錄製建角、住宿重啟、人物切換、販賣、鐵砧、法術修改、連走、騎馬選項與攻擊部位，
再展示輔助工具列、永久角色強化、保存重載及快捷鍵，也只留本機。
[既有Release](https://github.com/wicanr2/kol-remake-cht/releases)與tag保持；本機交付只保留本頁最新版。

[HD圖像與配套檔案](assets/hd/)已完整加入GitHub，共832份，包含727張PNG；[HD配樂](assets/audio/hd/)另有4首OGG與2份清冊／授權文件。全數與本版封包輸入雜湊相符。[公開範圍與權利說明](docs/RELEASE-RIGHTS-REVIEW.md#儲存庫公開化與hd全量收錄)及[逐檔清冊](docs/verification/public-repository-20261017.json)保留來源、Git blob與SHA-256。既有素材manifest沿用驗收時文字，公開收錄不變更原作或第三方權利。
嚴格原版一致性與平台真機驗收另列後續研究，
目前狀態以 [CONTEXT.md](CONTEXT.md) 與 [工作清單](WORKLIST.md) 為準。

## 工具列與可選輔助

`v.1.0.7-20261024`本機六包已包含上方工具列與可選輔助；公開v1.0.5引擎包尚未包含。
規格見 [SPEC-042](docs/spec/042-assist-toolbar.md)。
[操作與保存驗收](docs/verification/assist-toolbar-20261024.md)附正式程式截圖及測試範圍。

![正式遊戲的工具列與輔助控制](docs/verification/assist-toolbar-20261024/quick-controls.png)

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
戰鬥輔助每次啟動都關閉。敵疲勞可選1、2、3、6倍，只增加疲勞累積量，休息回復保持。
免怯戰避免隊員因恐懼取消行動；不疲勞不會復活角色或免除傷害。「戰鬥輔助歸零」關閉這些效果。

![正式遊戲的永久角色強化面板](docs/verification/assist-toolbar-20261024/character-controls.png)

角色強化先選「目前發言者」或「全隊」，輸入下限，再按該列「套用」或「補足」。
欄位可用Ctrl+A清空，Backspace刪字。屬性下限使用人物頁單位，範圍1至170；
已學技能範圍1至200，預填200；金幣預填9000，只補不足部分。既有較高數值不降低，
也不增加未學武器技能。戰鬥結束後才能永久修改角色。

強化立即改變角色，住宿時隨正常存檔保存。關閉輔助不會還原已改的數值。
`toolbar.json`另存輸入偏好，不保存戰鬥輔助啟用狀態，也不改變`save.dat`格式。
本功能依玩家提供的修改說明實作；對方倉庫為空，沒有合併對方程式碼。

工具列字型使用粉圓2.1，離線轉為PNG後內嵌；[來源與雜湊](cmd/kol/toolbarfont/source.json)
及[OFL授權](cmd/kol/toolbarfont/OFL.txt)隨程式保存。

### 遊戲字型設定

開發版可由F3下拉或「畫面 F10 → 字型」依目前語言選字型。
中文提供「現有字型」與「粉圓柔邊」；英文另提供原版點陣、Source Serif 4、
Atkinson Hyperlegible Next及IBM Plex Mono。中英分別記住選擇，預設維持現有字型。
這項功能尚未納入上方的v.1.0.7六個完整版及影片。

![遊戲內粉圓字型設定](docs/verification/rounded-font-20261024/font-settings-ega.png)

- 用滑鼠點選「字型」分頁，再點選字型；鍵盤可用左右鍵切分頁、上下鍵或Tab移焦、Enter套用。
- 切換後立即預覽。預設使用現有字型，選擇另存於使用者設定目錄的`kol-remake-cht/toolbar.json`，重開遊戲仍保留。
- EGA與HD都能切換，粉圓支援中文、英文與英數字；字距與操作位置保持，缺字時沿用現有字模。
- 工具列及設定頁使用粉圓。Esc返回遊戲，返回後先放開按鍵。

三款現代英文字型採固定OFL來源，離線烘成PNG，不需安裝字型。
[字模、來源與授權](cmd/kol/englishfont/source.json)及[重生工具](tools/bake_english_fonts.py)隨專案保存。
原版點陣沿合法匯入的原作字模，不嵌入引擎；缺少的標點沿現有字模並記錄。

字型偏好不改角色存檔，也不需要住宿保存。來源採用與Zeliard相同的jf open粉圓2.1，
離線產生兩種尺寸的PNG後內嵌，不需安裝字型。[來源與雜湊](cmd/kol/roundedfont/source.json)、
[初版規格](docs/spec/043-rounded-game-font.md)與[初版驗收](docs/verification/rounded-font-20261024.md)另列。
英文與字級的後續範圍見[英文支援規格](docs/spec/044-english-support.md)。

遊戲操作與重製版快捷鍵如下。F1至F4、F11為開發版新增功能。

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

開發版互動模式沒有手動語言偏好時，自動偵測系統語言；中文使用繁中，其他未支援語言使用英文。
F2可即時選繁中、英文或「跟隨系統」。手動偏好優先於系統，明確`-lang`優先於已保存偏好。
原有320×200英文批次對拍入口保留。住宿存檔寫在使用者
設定目錄（Linux `~/.config/kol-remake-cht/`、macOS
`~/Library/Application Support/kol-remake-cht/`、Windows `%AppData%\kol-remake-cht\`），
用 `-load <路徑>` 讀回來。
v1.0.6起已加入自動讀回既有存檔，並修正試玩回報的選項、販賣與攻擊部位操作；目前v1.0.7完整版已包含，
見[驗證範圍](docs/verification/player-feedback-20261024.md)。目前下載的 v1.0.5 仍需明確 `-load`。
Windows 雙擊啟動後的錯誤日誌位於 `%AppData%\kol-remake-cht\kol.log`，前次紀錄為 `kol-previous.log`。

macOS 那一份沒有 Apple 開發者簽章，第一次開啟要在「系統設定 → 隱私權與安全性」
按「仍要打開」，或先執行 `xattr -dr com.apple.quarantine`。Windows 與 macOS
都還沒有真機驗收。

## 目前畫面

以下截圖沿用各批已驗證畫格，來源版本依各圖清冊。本次重建保持全部圖稿與配樂位元組。

### HD 總覽

![武士傳說HD總覽：書本、旅店、商店、人物裝備、城鎮、世界、戰場、傷勢、怪物、天候、事件與遊戲內畫面設定](docs/screenshots/hd-overview.png)

這12格涵蓋本版的主要圖形與操作介面，整張總覽為768×768。畫格來自本版實際AppImage與各批正式HD驗收，逐格來源見[總覽清冊](docs/screenshots/hd-overview.json)。小圖方便看整體風格，細節與同場景比較見下方。

### 英文對話

以下是開發版在Linux實際操作擷取的HD畫面，使用隔離的驗收隊伍；尚未納入上方下載版本。
對話沿用原版英文，遊戲中可切換語言、字型與字級。

旅店長對話，Source Serif 4字型、150%字級：

![開發版HD英文旅店長對話，Source Serif 4字型與150%字級](docs/verification/english-support-20261027/fonts-source-serif-dialogue.png)

競技場下注對話，現有字型、100%字級：

![開發版HD英文競技場下注對話，金額輸入中](docs/verification/english-support-20261027/arena-bet-draft-en.png)

兩圖均已檢查中英往返切換保持遊戲狀態，來源與圖片雜湊見
[字型驗收](docs/verification/english-support-20261027.md#系統語言依語言字型與服務驗收)及
[競技場驗收](docs/verification/english-support-20261027.md#競技場對話落敗結算與保存驗收)。
開發版英文已依代表性抽驗收尾，未驗範圍見[英文支援規格](docs/spec/044-english-support.md)。上述公開下載與本機完整版尚未重建納入英文及即時語言控制。

### 原版、中文 EGA 與 HD 的差異

| 項目 | 原版 DOS | 重製中文 EGA | 重製 HD |
|---|---|---|---|
| 畫布 | 320×200 | 960×600 | 1920×1200，保持原比例 |
| 美術 | 原版EGA像素圖 | 原版圖像以最近鄰放大 | 依核准風格重繪人物、場景、圖示與面板 |
| 文字 | 原版英文與點陣字型 | 繁體中文點陣字 | 原生HD繁體中文，採Noto Serif CJK TC |
| 比較來源 | 下方結局圖由dosgolem執行原版擷取 | 下方EGA圖由重製程式繪製 | 同場景HD圖由重製程式繪製 |

原版沒有繁體中文模式。下方「重製中文EGA／HD」比較的是同一場景切換前後的呈現；「原版DOS／HD」結局比較才包含原版執行畫面。HD改換美術與文字呈現，原地圖、規則和v3存檔格式保持。按F10即可在遊戲內切換並立即比較。

### HD 畫面

HD採1920×1200原比例，包含核准的操作介面、原生中文字、六人肖像與旅店老闆頭像。
旅店與設定截圖來自本版實際AppImage，縮圖最長邊768。13類圖形及操作頁均已納入本版；下方各批對比保留原驗收來源。HD圖片依場景按需讀取，快取容量受限；回到EGA會釋放，再切回時重新讀取目前需要的圖片。

手繪旅店門面與六人隊伍：

![HD 旅店門面、六人肖像與操作介面，1920×1200](docs/verification/hd-interface-runtime-20261012/door-hd.png)

![本版HD旅店頭像、原生中文字與配樂控制](docs/verification/release-v1.0.3-20261017/inn-hd-controls.png)

| 同一旅店的 EGA 畫面設定 | 同一旅店的 HD 畫面設定 |
|---|---|
| ![本版實際封包的EGA畫面設定](docs/verification/release-v1.0.3-20261017/game-menu-ega.png) | ![本版實際封包的HD畫面設定](docs/verification/release-v1.0.3-20261017/game-menu-hd.png) |

兩圖是同一隊伍、同一旅店。HD使用手繪隊員與老闆頭像、原生中文字及銅框面板；EGA保留像素美術與點陣文字。設定選項、人物狀態與操作位置保持，F10切換後可立即返回遊戲。

按 F10 或點下緣「畫面 F10」，即可在同一場景切換 EGA／HD；Esc 返回遊戲。
三組[同主題、同場景比較](docs/verification/hd-interface-runtime-20261012.md#同主題比較)沿用相同人物與門面。
圖片來源、畫格、SHA-256與權利分類見[正式介面截圖清冊](docs/verification/hd-interface-runtime-20261012/manifest.json)。
新版旅店及設定畫面來自實際AppImage，來源見[新版截圖清冊](docs/verification/release-v1.0.3-20261017/screenshots.json)。

### 完整 HD

目前玩家路徑使用的13類圖形及操作介面已接入同一手繪主題，包含片頭與翻書、天候、傷勢、走路與戰鬥標記、戰場及各操作子頁。新遊戲圖片及下方縮圖最長邊768，遊戲畫布保持1920×1200。下圖是同一受控場景的重製中文EGA／HD，已納入本版。

| 重製中文 EGA | 手繪 HD | 可見差異 |
|---|---|---|
| ![片頭EGA](docs/verification/hd-full-runtime-20261017/title-02-SET2PICS-05-ega.png) | ![片頭HD](docs/verification/hd-full-runtime-20261017/title-02-SET2PICS-05-hd.png) | 像素片頭改為手繪背景與覆蓋幀，保留原序列。 |
| ![書封EGA](docs/verification/hd-full-runtime-20261017/book-cover-ega.png) | ![書封HD](docs/verification/hd-full-runtime-20261017/book-cover-hd.png) | 書封重繪材質與字標，畫布保持原比例。 |
| ![翻書EGA](docs/verification/hd-full-runtime-20261017/book-open-018-ega.png) | ![翻書HD](docs/verification/hd-full-runtime-20261017/book-open-018-hd.png) | 書頁改用手繪底圖與原生中文，保留翻頁進度。 |
| ![雪景EGA](docs/verification/hd-full-runtime-20261017/weather-4-01-ega.png) | ![雪景HD](docs/verification/hd-full-runtime-20261017/weather-4-01-hd.png) | 地景、雪幕與介面換成HD，天候及所在位置相同。 |
| ![本版戰場EGA](docs/verification/release-v1.0.3-20261017/battle-ega.png) | ![本版戰場HD](docs/verification/release-v1.0.3-20261017/battle-hd.png) | 地形、單位、身體圖與操作圖示重繪，格位及戰鬥狀態相同。 |
| ![傷勢EGA](docs/verification/hd-full-runtime-20261017/body-1-1-ega.png) | ![傷勢HD](docs/verification/hd-full-runtime-20261017/body-1-1-hd.png) | 像素身體改為手繪身體與部位遮罩，傷勢數值相同。 |
| ![怪物群像EGA](docs/verification/hd-full-runtime-20261017/monster-native-encounter-ega.png) | ![怪物群像HD](docs/verification/hd-full-runtime-20261017/monster-native-encounter-hd.png) | 怪物改為手繪群像，保留數量、比例與前後遮擋。 |
| ![長對話排版EGA](docs/verification/hd-full-runtime-20261017/long-inn-ega.png) | ![長對話排版HD](docs/verification/hd-full-runtime-20261017/long-inn-hd.png) | 頭像、面板及中文字型改為HD，沿用相同對話內容。 |

[完整驗收](docs/verification/hd-full-runtime-20261017.md)分階段核對104種場景，中文缺字0、EGA往返零差、HD最多一色階；實際鍵鼠F10共120事件保持狀態。[比較頁](docs/verification/hd-full-runtime-20261017/review.html)及[截圖清冊](docs/verification/hd-full-runtime-20261017/manifest.json)保存來源與雜湊。自訂點陣內容、地圖索引與結構遮罩保持資料用途。結果依受控場景規則，不代表自然全程通關。

### 世界與戰鬥事件 HD

世界地點與野營、戰鬥勝敗、競技場人物及訊息卷軸已接入手繪HD。下列為同一受控場景的重製中文EGA／HD，縮圖最長邊768，已納入本版。

| 重製中文 EGA | 手繪 HD |
|---|---|
| ![野營EGA](docs/verification/hd-scene-events-runtime-20261017/world-05-ega.png) | ![手繪野營HD與紮營中文](docs/verification/hd-scene-events-runtime-20261017/world-05-hd.png) |
| ![戰鬥勝利EGA](docs/verification/hd-scene-events-runtime-20261017/combat-03-ega.png) | ![手繪戰鬥勝利HD與中文卷軸](docs/verification/hd-scene-events-runtime-20261017/combat-03-hd.png) |
| ![競技場人物EGA](docs/verification/hd-scene-events-runtime-20261017/arena-05-ega.png) | ![競技場手繪人物HD](docs/verification/hd-scene-events-runtime-20261017/arena-05-hd.png) |

[31場景驗收](docs/verification/hd-scene-events-runtime-20261017.md)確認中文、圖片與遊戲內F10；兩種視窗鍵鼠36事件保持狀態。原版DOS結局與HD對比見下方既有結局展示。天候、傷勢、戰場及片頭已完成上述完整HD驗收。

### 書本與操作子頁 HD

本版已接入手繪書頁、三個服務頭像、原生中文與編輯器控制。下列為同一程式、同一狀態的EGA／HD比較，已納入本版。

| EGA | HD |
|---|---|
| ![EGA角色選項](docs/verification/hd-native-ui-runtime-20261014/menu-ega.png) | ![HD手繪書頁與角色選項](docs/verification/hd-native-ui-runtime-20261014/menu-hd.png) |
| ![EGA甲冑店清單](docs/verification/hd-native-ui-runtime-20261014/town-shop-ega.png) | ![HD甲冑店兄弟與清單](docs/verification/hd-native-ui-runtime-20261014/town-shop-hd.png) |
| ![EGA法術編輯頁](docs/verification/hd-spell-scroll-runtime-20261014/editor-ega.png) | ![HD法術卷軸與十三欄編輯](docs/verification/hd-spell-scroll-runtime-20261014/editor-hd.png) |

[十五組比較頁](docs/verification/hd-native-ui-runtime-20261014/review.html)另含建角、編輯器、訓練、馬廄、法術與任務清單。
遊戲內F10切換、鍵鼠、兩種視窗與存讀檔已驗證。自訂點陣圖保留內容與色值；NPC、坐騎、裝備及動作圖示的後續結果見下方各批驗收，
範圍及來源見[正式驗收](docs/verification/hd-native-ui-runtime-20261014.md)。
法術編輯頁亦已[接入並驗證](docs/verification/hd-spell-scroll-runtime-20261014.md)，名稱輸入、左右選單與遊戲內F10切換保持狀態。

### 八十張角色頭像

八十張角色模板已補齊手繪HD，原核准六圖保留。以下為正式重製程式在同一角色狀態下的比較，已納入本版。

| 重製中文 EGA | 手繪 HD |
|---|---|
| ![EGA建立角色頭像](docs/verification/hd-character-templates-20261014/portrait-000-ega.png) | ![HD建立角色頭像](docs/verification/hd-character-templates-20261014/portrait-000-hd.png) |
| ![EGA有翼角色頭像](docs/verification/hd-character-templates-20261014/portrait-044-ega.png) | ![HD有翼角色頭像](docs/verification/hd-character-templates-20261014/portrait-044-hd.png) |

[五組對比](docs/verification/hd-character-templates-20261014/review.html)另含弓手與矮人。遊戲內F10可切換，16字元姓名完整縮放於原框；新增角色的頭像可隨v3保存重載。
人物裝備及NPC／坐騎的後續接入見下方各批驗收；角色模板的範圍、來源與限制見[本批驗收](docs/verification/hd-character-templates-20261014.md)。

### 68個原生HD動作圖示

68個動作圖示已沿同一銅色主題接入本版。下方展示相同圖號的來源PNG與正式原生HD，來源展示由重製程式繪製。
第28圖是城鎮徽章遮罩，保持資料用途。完整裝備頁的後續接入見下節；這批已納入本版。

| 來源PNG圖示展示 | 正式原生HD圖示 |
|---|---|
| ![68個來源PNG動作圖示，由重製程式繪製](docs/verification/hd-actions-runtime-20261015/source-symbols.png) | ![同主題68個原生HD動作圖示](docs/verification/hd-actions-runtime-20261015/native-symbols.png) |

[比較頁](docs/verification/hd-actions-runtime-20261015/review.html)另含正常旅店的繁中EGA／HD。遊戲內F10、兩種視窗與存讀檔已驗，圖示切換沿原控制器；來源與完整範圍見[正式驗收](docs/verification/hd-actions-runtime-20261015.md)。

### 完整物品與隊伍頁

完整物品17槽與六型隊伍已接入正式HD呈現，包含身體、裝備、武器、盾牌、手部遮擋與城鎮／野外背板。
下圖來自正常標題操作，六人由旅店招募；兩側沿相同角色、裝備及隊伍狀態。已納入本版。

| 重製中文 EGA | 正式 HD |
|---|---|
| ![女性精靈物品17槽EGA](docs/verification/hd-equipment-runtime-20261015/items-ega.png) | ![正式HD物品頁、完整裝備與原生中文](docs/verification/hd-equipment-runtime-20261015/items-hd.png) |
| ![正常招募六型隊伍EGA](docs/verification/hd-equipment-runtime-20261015/party-ega.png) | ![正式HD六型隊伍與原遮擋順序](docs/verification/hd-equipment-runtime-20261015/party-hd.png) |

[比較頁](docs/verification/hd-equipment-runtime-20261015/review.html)另含卸裝前臂、固定腰帶與預設／自訂盾面。
已知預設盾面匹配手繪HD，修改盾面保留原40×38點陣；原角色資料與v3格式保持。
中文、EGA回歸、兩種視窗的鍵鼠F10及正常存讀檔已核對，範圍見[正式驗收](docs/verification/hd-equipment-runtime-20261015.md)。
地圖、戰場與天候已納入本版；未抽測玩法邊界仍依工作清單處理。

### 七城 NPC 與四種坐騎

七城102張NPC與四種坐騎已補齊手繪HD，四張既有NPC保留。下方來自正式程式的相同受控狀態，包含繁中對話與坐騎資料頁；已納入本版。

| 重製中文 EGA | 正式 HD |
|---|---|
| ![七城NPC對話EGA](docs/verification/hd-npc-mounts-runtime-20261015/npc-t7-p10-ega.png) | ![手繪NPC與繁中對話HD](docs/verification/hd-npc-mounts-runtime-20261015/npc-t7-p10-hd.png) |
| ![重型戰馬人物資料頁EGA](docs/verification/hd-npc-mounts-runtime-20261015/mount-sheet-3-ega.png) | ![完整馬身與中文名牌HD](docs/verification/hd-npc-mounts-runtime-20261015/mount-sheet-3-hd.png) |

[七組比較](docs/verification/hd-npc-mounts-runtime-20261015/review.html)另含馬廄、雙人物及原構圖的橫置頭部。
110個場景的中文、圖片、EGA回歸及HD一色階核對通過；遊戲內F10可在同一場景切換，兩種視窗、鍵鼠與正常存讀檔已驗。
來源與完整範圍見[正式驗收](docs/verification/hd-npc-mounts-runtime-20261015.md)。地圖、戰場、傷勢、天候、片頭與事件均已納入本版。

### 32種怪物

32種怪物的資訊框與遭遇群像已接入手繪HD。下方由正式程式繪製，兩側使用同一受控狀態；已納入本版。

| 重製中文 EGA | 正式 HD |
|---|---|
| ![怪物資訊框EGA](docs/verification/hd-monsters-runtime-20261015/monster-10-info-01-ega.png) | ![手繪怪物資訊框HD](docs/verification/hd-monsters-runtime-20261015/monster-10-info-01-hd.png) |
| ![霧地幼蟲遭遇群像EGA](docs/verification/hd-monsters-runtime-20261015/monster-31-encounter-12-ega.png) | ![12隻霧地幼蟲手繪HD與透明遮擋](docs/verification/hd-monsters-runtime-20261015/monster-31-encounter-12-hd.png) |

[八組比較](docs/verification/hd-monsters-runtime-20261015/review.html)另含牛頭怪、獨眼巨人、小魔怪與火焰人形。128場景的中文、原生圖片、透明遮擋與EGA回歸已核對；遊戲內F10可在同一場景切換，兩種視窗、鍵鼠及正常存讀檔已驗。
來源、完整提示與驗收範圍見[正式收據](docs/verification/hd-monsters-runtime-20261015.md)。其餘圖形已接入上述完整HD。

### 七城門面與城門林地

七城102張門面及城門林地已接入手繪HD，原核准旅店保持。以下為正式重製程式在同一準備門位的EGA／HD，已納入本版。

| 重製中文 EGA | 正式 HD |
|---|---|
| ![石造門面EGA](docs/verification/hd-town-facades-runtime-20261015/twn1pics-003-ega.png) | ![手繪石造門面HD](docs/verification/hd-town-facades-runtime-20261015/twn1pics-003-hd.png) |
| ![海邊樹屋EGA](docs/verification/hd-town-facades-runtime-20261015/twn2pics-021-ega.png) | ![海邊手繪樹屋HD](docs/verification/hd-town-facades-runtime-20261015/twn2pics-021-hd.png) |
| ![住宅中文告示EGA](docs/verification/hd-town-facades-runtime-20261015/twn5pics-019-ega.png) | ![手繪住宅與原生中文告示HD](docs/verification/hd-town-facades-runtime-20261015/twn5pics-019-hd.png) |

[八組比較](docs/verification/hd-town-facades-runtime-20261015/review.html)另含工坊、石塔、水車、城門與林地。
103場景中文與畫面已核對；F10可在遊戲內切換，四場景兩種視窗的鍵鼠、完整城鎮狀態及v3存讀檔通過。
本組門面截圖中的其餘六城徽章沿EGA，七城原生HD徽章見下節；門面驗收範圍見[正式驗收](docs/verification/hd-town-facades-runtime-20261015.md)。

### 七城原生 HD 徽章

七城徽章已沿核准銅框與紋章風格接入，霍布城核准圖保留。以下為正式程式在相同受控城鎮狀態下的比較，已納入本版。

| 重製中文 EGA | 正式 HD |
|---|---|
| ![第一城徽章與門面EGA](docs/verification/hd-town-crests-runtime-20261015/twn1pics-000-ega.png) | ![第一城原生日輪條紋徽章HD](docs/verification/hd-town-crests-runtime-20261015/twn1pics-000-hd.png) |
| ![第二城帆船徽章EGA](docs/verification/hd-town-crests-runtime-20261015/twn2pics-000-ega.png) | ![第二城原生帆船與波浪徽章HD](docs/verification/hd-town-crests-runtime-20261015/twn2pics-000-hd.png) |
| ![第四城新月拱橋徽章EGA](docs/verification/hd-town-crests-runtime-20261015/twn4pics-000-ega.png) | ![第四城原生新月拱橋徽章HD](docs/verification/hd-town-crests-runtime-20261015/twn4pics-000-hd.png) |

[七組比較](docs/verification/hd-town-crests-runtime-20261015/review.html)另含樹木、城門、雙色紋章與保留的霍布城。
七城中文與圖形已核對，F10可在同一場景切換；兩種視窗的鍵鼠、完整城鎮狀態與v3存讀檔已驗。來源及限制見[正式驗收](docs/verification/hd-town-crests-runtime-20261015.md)。地圖、戰場與天候已完成上述完整HD驗收。

### 第一城連續手繪地圖

第一城已依原地圖位置呈現連續手繪，涵蓋城牆、街區、城堡與河橋。F10可在同一場景切換，隊伍與保存保持。下方為正式重製程式的同狀態比較，已納入本版；走路標記已完成完整HD驗收，全部城鎮及世界背景見下方全地圖入口。

| 重製中文 EGA | 正式 HD |
|---|---|
| ![第一城北側街區EGA](docs/verification/hd-town-maps-runtime-20261016/map-north-ega.png) | ![第一城連續手繪街區HD](docs/verification/hd-town-maps-runtime-20261016/map-north-hd.png) |
| ![第一城城堡與河岸EGA](docs/verification/hd-town-maps-runtime-20261016/map-castle-ega.png) | ![第一城手繪城堡與河岸HD](docs/verification/hd-town-maps-runtime-20261016/map-castle-hd.png) |
| ![第一城南側河橋EGA](docs/verification/hd-town-maps-runtime-20261016/map-bridge-ega.png) | ![第一城連續手繪河橋HD](docs/verification/hd-town-maps-runtime-20261016/map-bridge-hd.png) |

[比較頁](docs/verification/hd-town-maps-runtime-20261016/review.html)與[正式驗收](docs/verification/hd-town-maps-runtime-20261016.md)記錄42個區塊、中文、F10及存讀檔範圍。

### 第二城連續手繪地圖

第二城已接入42區連續手繪地圖，涵蓋環水城牆、城內湖岸、城堡與南門木橋。以下為正式重製程式在同一受控狀態下的比較，遊戲內可用F10切換EGA／HD；已納入本版。

| 重製中文 EGA | 正式 HD |
|---|---|
| ![第二城湖岸EGA](docs/verification/hd-town2-maps-runtime-20261016/map-lake-ega.png) | ![第二城連續手繪湖岸HD](docs/verification/hd-town2-maps-runtime-20261016/map-lake-hd.png) |
| ![第二城南門木橋EGA](docs/verification/hd-town2-maps-runtime-20261016/map-gate-ega.png) | ![第二城手繪南門木橋HD](docs/verification/hd-town2-maps-runtime-20261016/map-gate-hd.png) |
| ![第二城城堡與湖岸EGA](docs/verification/hd-town2-maps-runtime-20261016/map-keep-ega.png) | ![第二城手繪城堡與湖岸HD](docs/verification/hd-town2-maps-runtime-20261016/map-keep-hd.png) |

[比較頁](docs/verification/hd-town2-maps-runtime-20261016/review.html)與[正式驗收](docs/verification/hd-town2-maps-runtime-20261016.md)記錄全4096格、中文及鍵鼠F10驗證。原地圖、門位、通行與存檔格式保持；走路標記已納入完整HD，其餘五城及世界背景見下節。本批為受控場景驗收。

### 七城與世界連續手繪地圖

七座城鎮與世界地圖背景已補齊，沿原地圖座標呈現。新地圖素材採768×768以降低容量，遊戲畫布維持1920×1200。以下是同一受控場景的繁中EGA／HD縮圖，已納入本版。

| 重製中文 EGA | 手繪 HD |
|---|---|
| ![第三城街區EGA](docs/verification/hd-all-maps-runtime-20261017/town3-23-29-ega.png) | ![第三城連續手繪街區HD](docs/verification/hd-all-maps-runtime-20261017/town3-23-29-hd.png) |
| ![第六城木橋EGA](docs/verification/hd-all-maps-runtime-20261017/town6-11-53-ega.png) | ![第六城手繪木橋與河岸HD](docs/verification/hd-all-maps-runtime-20261017/town6-11-53-hd.png) |
| ![世界山脈與河岸EGA](docs/verification/hd-all-maps-runtime-20261017/town0-23-29-ega.png) | ![世界手繪山脈與河岸HD](docs/verification/hd-all-maps-runtime-20261017/town0-23-29-hd.png) |

[六組比較頁](docs/verification/hd-all-maps-runtime-20261017/review.html)另含城堡、高地與霍布城。遊戲內F10可在同一位置切換；中文、全部地圖格、鍵鼠及狀態保持見[驗收範圍](docs/verification/hd-all-maps-runtime-20261017.md)。這批歷史截圖的天候與城鎮頭盔沿當時圖形；本版已補齊HD，見上方完整HD對比。

### 事件畫面：原版與 HD

七段結局已納入本版，沿用手繪、紅黑銅框與原生 HD 中文。下方保留正式接入時的同主題比較與來源。
下方包含結局內容。原版由 dosgolem 受控執行擷取；HD 來自正式重製程式的受控場景入口。
原版以320×200像素圖搭配英文敘事；HD將相同事件重繪為手繪場景，改用繁中與1920×1200版面。保留段號與敘事順序，畫面配色、材質與文字排版會不同。

<details>
<summary>展開七段結局的原版／HD 截圖</summary>

| 原版 DOS，320×200 | 重製 HD，1920×1200 | HD重繪重點 |
|---|---|---|
| ![原版第0段：巨石門](docs/verification/hd-completion-20261014/original-ending-0.png) | ![HD第0段：巨石門](docs/verification/hd-ending-runtime-20261014/ending-0-hd.png) | 保留石門與人物構圖，補足岩壁、披風及金屬材質，英文改繁中。 |
| ![原版第1段：火炬洞窟](docs/verification/hd-completion-20261014/original-ending-1.png) | ![HD第1段：火炬洞窟](docs/verification/hd-ending-runtime-20261014/ending-1-hd.png) | 相同洞窟事件改為手繪，敘事使用HD中文字型。 |
| ![原版第2段：牢門](docs/verification/hd-completion-20261014/original-ending-2.png) | ![HD第2段：牢門](docs/verification/hd-ending-runtime-20261014/ending-2-hd.png) | 相同牢門場景改為手繪，圖文維持該段敘事順序。 |
| ![原版第3段：受囚的騎士](docs/verification/hd-completion-20261014/original-ending-3.png) | ![HD第3段：受囚的騎士](docs/verification/hd-ending-runtime-20261014/ending-3-hd.png) | 像素人物改為手繪，補足表情、鎖鏈與石牆細節。 |
| ![原版第4段：獲救](docs/verification/hd-completion-20261014/original-ending-4.png) | ![HD第4段：獲救](docs/verification/hd-ending-runtime-20261014/ending-4-hd.png) | 相同獲救事件重繪，英文對話改為原生繁中排版。 |
| ![原版第5段：陰影](docs/verification/hd-completion-20261014/original-ending-5.png) | ![HD第5段：陰影](docs/verification/hd-ending-runtime-20261014/ending-5-hd.png) | 相同陰影事件改為手繪，沿用統一紅黑銅框。 |
| ![原版第6段：離開牢房](docs/verification/hd-completion-20261014/original-ending-6.png) | ![HD第6段：離開牢房](docs/verification/hd-ending-runtime-20261014/ending-6-hd.png) | 重繪人物、手持鐐銬與門外暗處，段號及結尾敘事保持。 |

</details>

[完整比較頁](docs/verification/hd-ending-runtime-20261014/review.html)另附各段繁中 EGA。
七段中文、兩種視窗及48個實際 F10 設定事件通過，切換保留段號與狀態，HD往返完整畫格最多一色階。
正常住宿保存與新程序重載通過。本批不代表正常通關或整頁原版一致；
來源、畫格、權利、雜湊與限制見[結局驗收](docs/verification/hd-ending-runtime-20261014.md)。

### 早期中文 EGA 畫面

以下保留中文化收尾時的畫格，由當時鎖定的Docker工具鏈擷取。繁中畫面為960×600，使用16×18字模格。
圖片來源、輸入、畫格編號、SHA-256 與權利分類見[截圖清冊](docs/verification/cjk-closeout-20261011/manifest.json)。
城鎮及戰鬥來自正常標題、六人組隊與自然遭遇；建角畫面為展示入口。

| 中文目錄 | 建立角色 |
|---|---|
| ![中文目錄](docs/verification/cjk-closeout-20261011/zh-contents.png) | ![建立角色](docs/verification/cjk-closeout-20261011/zh-newchar.png) |

| 六人組隊 | 戰鬥規劃 |
|---|---|
| ![六人組隊](docs/verification/cjk-closeout-20261011/zh-party.png) | ![戰鬥規劃](docs/verification/cjk-closeout-20261011/zh-battle.png) |

既有英中並排畫廊與各自驗收範圍見[畫面索引](docs/screenshots/GALLERY.md)。
原版沒有繁中畫面，中文排版驗收與英文原版像素比較分開記錄。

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
