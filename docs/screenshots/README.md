# remake 目前的畫面

## 現行首頁截圖

繁體中文與英文 HD 總覽、工具列與同場景比較都由目前開發版擷取。逐張輸入、場景狀態、操作、程式與 PNG 雜湊見[現行截圖清冊](current-manifest.json)。可在專案的 `hr-go-ebiten:1.26.7-2.9.9-r1` 容器，使用同版 Linux 執行檔、清冊列出的本機驗收存檔以及[截圖工具](../../tools/capture_readme_screenshots.py)重跑。工作樹唯讀掛載，另給工具一個目前使用者可寫的輸出目錄。

```sh
python3 tools/capture_readme_screenshots.py --binary /out/kol \
  --fixtures docs/verification/local/issue-34-40-20261202 --output /out/screens
```

## 歷史比較與驗收

歷史畫格對應各批驗收時的程式與輸入。代表性原版對照和各項 HD 素材的細部比較可由此回查。

| 當時的驗收內容 | 截圖與收據 |
|---|---|
| 完整 HD、片頭與翻頁、傷勢、天候 | [完整 HD 比較頁](../verification/hd-full-runtime-20261017/review.html) |
| 舊版 AppImage 與跨批次 HD 總覽 | [總覽圖](hd-overview.png)、[清冊](hd-overview.json)、[封包截圖](../verification/release-v1.0.3-20261017/screenshots.json) |
| 旅店、工具列與舊版英文對話 | [HD 介面](../verification/hd-interface-runtime-20261012.md)、[工具列操作](../verification/assist-toolbar-20261024.md)、[英文介面](../verification/english-support-20261027.md) |
| 野營、戰鬥勝負與競技場 | [事件驗收](../verification/hd-scene-events-runtime-20261017.md) |
| 角色選項、商店、法術與八十張角色頭像 | [子頁比較](../verification/hd-native-ui-runtime-20261014/review.html)、[角色頭像](../verification/hd-character-templates-20261014/review.html) |
| 動作圖示、物品欄、隊伍頁、NPC、坐騎與怪物 | [動作圖示](../verification/hd-actions-runtime-20261015/review.html)、[物品與隊伍](../verification/hd-equipment-runtime-20261015/review.html)、[NPC 與坐騎](../verification/hd-npc-mounts-runtime-20261015/review.html)、[怪物](../verification/hd-monsters-runtime-20261015/review.html) |
| 七城門面、徽章與連續地圖 | [門面](../verification/hd-town-facades-runtime-20261015/review.html)、[徽章](../verification/hd-town-crests-runtime-20261015/review.html)、[七城與世界地圖](../verification/hd-all-maps-runtime-20261017/review.html) |
| 七段結局，含原版 DOS 與劇情內容 | [結局對照](../verification/hd-ending-runtime-20261014/review.html) |
| 早期繁中 EGA 驗收 | [收尾截圖清冊](../verification/cjk-closeout-20261011/manifest.json)、[早期雙語畫廊](GALLERY.md) |

畫格來源與各批驗收範圍由對應收據記錄。[公開化審查](../RELEASE-RIGHTS-REVIEW.md#儲存庫公開化與hd全量收錄)

## 早期 EGA 畫廊與產生流程

更新日期：2026-09-02

**看圖請到 [GALLERY.md](GALLERY.md)**——42 張全部在那裡，英文與中文並排。
這一份講的是它們怎麼產生的。

這裡的每一張圖都由 `shots.spec` 的一行指令重生，不是手動截的。產生流程：

```
tools/run_kol_shots.sh docs/screenshots/shots.spec
python3 tools/build_screenshot_manifest.py
```

`tools/run_kol_shots.sh` 在鎖定映像 `eob-remake-go:1.26.7-ebiten2.9.9-audio` 內起一個
有界容器（`--network none`、2 CPU、3 GB），建置一次、起一次 Xvfb，再逐行跑完整份規格；
算繪走 Mesa llvmpipe 軟體路徑，因此輸出與 GPU 無關。
`MANIFEST.json` 記下每張圖的產生指令、輸入資產雜湊、尺寸、顏色數與 PNG SHA-256，
並就地驗證：解得開、尺寸符合模式、顏色數不少於 4，且**有對應對拍收據的畫面必須與那張
逐 byte 相同**——展示圖不是另外畫一份，就是通過對拍的同一批像素。

## 兩個模式

- **英文模式**（`en-*`，320×200）：原版解析度、原版抽出的 8×6／8×8 字模。
  這是和 DOS EGA 原版逐畫面對拍的模式，收據見 `../verification/remake-parity/`。
- **中文模式**（`zh-*`，960×600）：畫布放大三倍、美術最近鄰放大、文字改用 16×18 中文
  字模格。**這個模式不對拍**——原版沒有中文畫面，版面是 remake 自訂的。

## 標題序列

`TITLE.EXE` 的標題序列已由靜態腳本重播（RE-047）。下面兩張是同一輪展開後的第 66 與
第 89 個畫面。

| 暴風雨夜裡的騎士 | 戰士逼近 |
|---|---|
| ![標題序列：騎士](en-title-knight.png) | ![標題序列：戰士](en-title.png) |

## 書本

| 封面 | 目錄頁 |
|---|---|
| ![書本封面](en-book-cover.png) | ![目錄頁](en-book-contents.png) |

| 角色選項 | 角色清單 |
|---|---|
| ![角色選項頁](en-book-menu.png) | ![角色清單頁](en-book-roster.png) |

| 刪除確認 | HARBOR MASTER |
|---|---|
| ![刪除角色的確認視窗](en-book-delete.png) | ![HARBOR MASTER 訊息頁](en-book-harbor.png) |

## 建立角色

| 擲屬性 | 選角色圖像 |
|---|---|
| ![屬性頁](en-newchar-stats.png) | ![圖像層](en-newchar-picture.png) |

## 城鎮：半途之家旅店

| 單人隊伍 | 招募一名同伴之後 |
|---|---|
| ![旅店畫面](en-town-inn.png) | ![招募後的旅店畫面](en-town-inn-party2.png) |

## 城鎮：戶外地圖

從旅店按 DOOR 走出來就是布瑞提爾的街道。地圖視窗是 12×6 格、每格 16×16 的捲動磚塊圖，
隊伍是那頂會左右張望的頭盔。隊伍先在視窗內走，走到一定位置鏡頭才跟著捲一格；
DOOR 之類的圖示只在站得上的位置才出現，走開就整格淨空。

| 站在旅店門口 | 往東南走了兩步 |
|---|---|
| ![戶外地圖](en-town-outdoor.png) | ![移動後的戶外地圖](en-town-outdoor-moved.png) |

走到門的座標上，地圖視窗整個換成那棟建築的門面圖，圖示列只剩 DOOR 與 U-TURN 兩格。
布瑞提爾有 22 個這樣的門，從主城門、守衛室到旅店、武器師與住家都在其中。

![門口](en-town-door.png)

## 城鎮：走進建築

按下 DOOR 就進去了。畫面完全由資料組出來——建築名與人物名來自門座標表、肖像是
`TWN{n}PICS` 的偶數圖號、敘述是 `TOWNn.0` 裡 5-bit 打包的文字。布瑞提爾 21 棟建築
都走同一條路徑。

| 半途之家 | 克瑞卡瓦鐵匠鋪 |
|---|---|
| ![旅店進門](en-town-building.png) | ![鐵匠鋪進門](en-town-building-smithy.png) |

七座城 101 棟建築的名稱、人物、進門敘述與建築內對話都已翻成繁體中文：

| 半途之家 | 克瑞卡瓦鐵匠鋪 |
|---|---|
| ![中文：旅店進門](zh-town-building.png) | ![中文：鐵匠鋪進門](zh-town-building-smithy.png) |

## 城鎮：角色資料頁

建築內按 MIRROR 打開的那一頁。畫面上每一個數字都由角色記錄算出來：八個屬性的
畫面值是內部值的三分之二，身高體重查三張表，武器名是 5-bit 壓縮的字串。
整頁與原版逐像素相同，只差原版自己畫的滑鼠游標。

![角色資料頁](en-town-sheet.png)

## 繁體中文模式

![中文：建立角色的圖像層](zh-newchar-picture.png)

![中文：旅店畫面](zh-town-inn.png)

![中文：戶外地圖](zh-town-outdoor.png)

![中文：門口](zh-town-door.png)

| 角色選項 | 角色清單 |
|---|---|
| ![中文：角色選項頁](zh-book-menu.png) | ![中文：角色清單頁](zh-book-roster.png) |

| 刪除確認 | HARBOR MASTER |
|---|---|
| ![中文：刪除確認視窗](zh-book-delete.png) | ![中文：HARBOR MASTER](zh-book-harbor.png) |

![中文：招募後的旅店畫面](zh-town-inn-party2.png)

## 權利

畫面由 remake 繪製，但內容含原版衍生素材（`BOOKPICS`／`CHARPICS`／`KOLMPICS`／
`TWNxPICS` 等抽出的 PNG）與原版點陣字型，著作權仍屬原權利人。使用者 2026-09-01 的
private-repo 例外只涵蓋 PNG，**不等於公開散布權**；儲存庫轉為 public、建立 public fork、
GitHub Release 或公開 `dist-all/.../release/` 之前必須重新做權利審查。中文字模表另
衍生自 Noto Sans CJK（OFL 1.1），散布時要隨附授權全文。

## 這份收據不宣稱什麼

- 不宣稱遊戲可玩到結局。這些是截圖模式的輸出；接上輸入迴圈的是標題序列、翻書動畫、
  城鎮與野外的走動與對話、招募同伴、住宿存檔與角色資料頁。
- 角色建立頁的中文譯文多為暫譯，狀態記在 `../i18n/newchar-zh-Hant.json`。
- 建築內的買賣、訓練、AWARD、SCROLL 與資料頁上的另外三個圖示都還沒實作；
  戰鬥與任務也還沒有。
- 鏡頭跟隨的確切條件仍是強推論，不是從程式碼讀出來的。
- 角色資料頁只有英文模式，中文版面還沒做。
