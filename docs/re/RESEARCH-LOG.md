# 逆向研究紀錄

## RE-213：修改法術後的原版住宿保存

[正常住宿證據入口](20261003-spell-edit-inn-save.md)。已取得原版實際保存及正常重載，營養差異保留；325份Go與56bfb4c8正式建置保持。證據限所列欄位，不宣稱整段旅程同狀態。

RE-213從正常啟動、招募、購買與修改法術，經自然遇敵逃離回旅館，取得原版CHARDATA實際寫檔。原版574狀態、4次正常逃離；從實際檔正常重載及招募7狀態。Olear法術N／Strength、護符與骰式、金冠601及冒險點數2486和雙語重製保存相符。營養欄原版10／重製8；原版三次CAMPING、重製兩次，每次實際+2。差異保留，不宣稱旅程同狀態。雙語正式／觀察各380保存與16重載狀態，1584PNG及可比trace相同；兩人34物品槽與14持久欄位重載相符。正常旅店招呼後seed1，世界、戰鬥與住宿不重設；原版4次遇敵，重製一次，不宣稱整段骰序、整場或整頁parity。正式325份Go／56bfb4c8不變，保存格式v3保持。原版payload只留本機。22未完成／84完成保持。繁中法術注解A／B、怪物四套資料格式及既有未決事項維持原閘門。入口docs/re/20261003-spell-edit-inn-save.md。

## RE-212：原版法術名稱的正常輸入

[正常操作證據入口](20261003-spell-name-original.md)。RE-212修正正常法術名稱：有效輸入從空字串開始，確認後各單字字首大寫、其餘小寫，第12字自動確認；正式Left退格，英文補原版黑框白底輸入框。四條固定seed1的正常原版共789狀態，N與Abc Defghijk正常存錄的法術欄位及金冠647／冒險點數2476，兩語言相符。20張英文115×13輸入框零像素差，框外差異未豁免，不宣稱整頁或caret閃爍相位parity。正式／觀察6548PNG及可比trace相同，雙語各360自然失效圖與前版相同、取消其餘193圖相同。改名N及Strength後正常住宿保存各661狀態，金冠601／冒險點數2486，其他持久資料保持RE-210；正式重載各16狀態、兩人34槽與14欄位一致。三個反例失敗，新碼全部internal／cmd測試通過。正式325份Go，候選56bfb4c8；本名稱切片有限CONFORMED，整體SPEC-035保持READY。原版住宿保存、其他字元／空白邊界、完整戰鬥／替代路徑與任務／競技場parity仍開放。繁中注解A／B與怪物四套資料格式待原有決定。22未完成／84完成保持。入口docs/re/20261003-spell-name-original.md。

## RE-211：法術名稱的正常按鍵輸入

[接線缺口與驗收入口](20261003-spell-name-input.md)。正常文字接線有限CONFORMED；兩個舊碼反例與新碼全量測試、雙語名稱保存重載通過，4936正式／觀察PNG相同。原版名稱嚴格同狀態未知，SPEC-035仍READY。

## RE-210：正常持續法術與住宿保存

- [RE-210：正常持續法術與住宿保存](20261003-sustained-spell-chain.md)：正常原版自然失效、雙語正式失效與保存／重載已驗；4920正式／觀察PNG相同。骰條件不同，不宣稱整場同狀態。名稱輸入接線缺口新確認，SPEC-035保持READY。

## RE-209：正常法術編輯與持續效果玩家路徑

- [RE-209：正常法術編輯與持續效果玩家路徑](20261003-spell-lifecycle-player-path.md)：選單起點、正常 None／Strength 修改與扣款有限 CONFORMED。1283 條 bytes、13 個反例與全部 Go 通過，雙語正式／觀察 1600 PNG 相同。修改後保存及多回合失效仍待驗。

## RE-208：法術啟用旗標與倒數生命週期

[研究與工作區索引](20261003-spell-lifecycle.md)。局部有限CONFORMED：1313道原始指令與21個固定seed1案例先審查READY。正式疲勞法術取消與回合末失效時機已修；雙語正常632狀態／圖及新保存／重載保持。RE-207旗標／倒數定位勘誤保留歷史收據。正常多回合法術與自然視野顯示閘門仍待驗。

## RE-207：部位法術骰序與傷害反應

[研究與工作區索引](20261003-spell-reactions.md)。1148 道原始指令 bytes 與八個固定 seed 1 的 dosgolem 局部案例審查通過，實作前 READY，原版局部及正式回歸已有限CONFORMED；正常原版高傷害路徑仍待驗。

## RE-198：正常回合確認逃走與新保存鏈

[研究](20261003-normal-flee.md)及[唯讀重驗](../verification/normal-flee-20261003/verify.py)。
318碼輸入保持；雙語各133正常鍵／134狀態及PNG，本場8骰與既定角色抽樣、34槽、
暫存0、成本60、返回3300符合原版。新住宿各395正常鍵保存，正式重載各16狀態／
PNG及持久欄位還原。本場有限CONFORMED；父閘門、其他玩家分支及完整重製開放。

## RE-197：徒手結算續核（2026-10-03）

入口為[徒手分支與空槽傷害骰](20261003-unarmed-resolution.md)。一次性IDA 9.4匯出
確認徒手跳過持械選項修飾，全零傷害碼仍擲1個2面骰。正常勝利第4回合的兩筆
差異由額外選項骰與漏掉傷害骰抵消次數形成。新正式候選ca2ff7bf的100骰及既定角色終態抽樣全部相符，LastHurt25；雙語各270
正常狀態／PNG及新住宿保存／正式重載通過，限本場CONFORMED。

## RE-001：固定原版輸入與封裝身分

### 目標

- 遊戲／build：*Knights of Legend*，封裝確切來源與修改歷史未知
- 平台：DOS（`強推論`；來自 MZ executable 與安裝批次檔，尚未動態啟動）
- 原始資料位置：專案根目錄，Docker 唯讀掛載 `/kol`
- 可寫實驗位置：尚未建立；本輪沒有解包到工作樹
- 工具：Python 3.13 standard library（ZIP／hash／header）、Poppler `pdfinfo` 22.12.0、
  Pillow 11 image metadata；全部在 `--network none` 一次性 Docker 容器執行

### 問題

目前有哪些固定研究輸入？ZIP 是否完整？內含哪些 executable 與資料家族？

### 先前主張

| 主張 | 來源 | 證據狀態 | 衝突 |
|---|---|---|---|
| ZIP 是 DOS 版《武士傳說》 | 檔名與使用者提供內容 | 假說 | 尚未固定 executable 與版本 |
| 素材可抽成 PNG | 專案目標 | 待證實 | 尚未知來源格式與 palette |

### 證據

| Artifact | 觀察 | 獨立檢查 |
|---|---|---|
| `Knights-of-legend.zip`，SHA-256 `2b455e…9f46` | 76 項、無 comment，逐項 CRC 通過 | Python `ZipFile.testzip()` 回傳 `None` |
| ZIP 內 6 個 `.EXE` | 全部以 `4d5a`（MZ）開頭；逐檔雜湊見 generated manifest | 待 IDA Pro 9.4 header／segment 重驗 |
| ZIP timestamps | 多數是 1989；少數 gameplay／資料檔為 1998 | manifest 保留逐項 DOS timestamp |
| manual PDF，SHA-256 `4c80f5…7086a` | 79 頁、PDF 1.6、379.776×600.096 pt | Poppler 22.12.0 |
| reference card，SHA-256 `4815bc…abd3` | 5 頁、PDF 1.6、382.32×598.8 pt | Poppler 22.12.0 |
| 三張 JPEG | 地圖 625×625；盒面 644×960；盒背 664×961；均 RGB | Pillow 11 metadata |

### 結論

- 狀態：`強推論`
- 行為／身分：目前封裝含 DOS MZ 程式與配套資料，是 DOS 遊戲集合；CRC 完整。
- remake 對應：將此 ZIP SHA-256 作為目前唯一研究基準，runtime 不直接讀它。
- 剩餘不確定：1998 timestamps 的成因、是否含玩家存檔／修改資料、發行 revision、
  compiler／linker／overlay、圖像與音訊格式均未知。

### 重生方式

完整命令由 `tools/inventory_original.py` 實作，於唯讀 Docker mount 執行，輸出
`docs/re/original-inventory.json`。任何輸入雜湊、項目數、CRC 或逐項 SHA-256 改變都應
視為另一份 build，不得沿用後續位址與語意。

### 舊引用更新

- [x] `CONTEXT.md`
- [x] `WORKLIST.md`
- [x] `REMAKE-PLAN.md`
- [ ] 格式規格（尚未建立）
- [ ] 程式與測試（尚未開始）

## RE-002：六個 DOS executable 的 IDA 第一層指紋

### 目標

- 輸入：RE-001 manifest 中六個固定 SHA-256 executable
- 工具：IDA Pro 9.4，image `ida-pro-9.4-idapython:locked-v1`，image ID
  `sha256:6f6d59af49d0008c4109a5295b5f374bdc007e2d1ab28cb9de08779584de2780`
- 位址空間：IDA linear effective address；各檔 load base `0x10000`
- 輸出：`docs/re/ida-fingerprints/*.json`，schema `kol-ida-fingerprint-v1`

### 問題

IDA loader 如何分類六個 executable？哪些 segment／入口／library signature 可作後續
工具鏈分流？是否已有足夠證據宣稱 compiler 或 overlay？

### 證據

| 檔案／SHA-256 短碼 | IDA range／entry CS:IP | Segment／函式 | FLIRT log | 結論等級 |
|---|---|---|---|---|
| `KOL.EXE` `4f798b…d7b71` | `0x10000..0x132e8`；`1000:0248` | 4／2 | Quick C 1/2.01＋MSC 5.1 runtime candidate | 強推論 |
| `KOLBOOK.EXE` `2cada0…5832` | `0x10000..0x270e0`；`1000:6d5e` | 3／2 | 同上 | 強推論 |
| `KOLTOWN.EXE` `c2442c…b221` | `0x10000..0x30cc0`；`2f51:0012` | 3／0 | 無 | 未知 |
| `MAKEMODE.EXE` `3051cc…6c56` | `0x10000..0x226d8`；`1000:1964` | 3／2 | 同上 | 強推論 |
| `TANDYPIN.EXE` `036c39…cce3` | `0x10000..0x10070`；`1000:0000` | 2／0 | 無 | 未知 |
| `TITLE.EXE` `8a2879…fad6` | `0x10000..0x17248`；`1000:1cde` | 3／2 | 同上 | 強推論 |

六個 MZ header 的 `overlay_number` 都是 0。依 MZ page／last-page 欄位計算，`KOLBOOK`、
`KOLTOWN`、`MAKEMODE` 分別有 55、81、63 bytes 位於宣告映像尾端之後；這些小尾端目前
只列為 appended payload／padding 候選，不能稱為 overlay。其餘三檔差額為 0。

### 結論

- 狀態：部分 `強推論`、部分 `未知`。
- 四個 executable 可確認 IDA 找到同一 Microsoft runtime signature 候選與 `_main`
  入口；不能由 FLIRT 年代範圍鎖定精確 compiler／linker。
- `KOLTOWN` 的 0 relocation、非零初始 CS、巨大 data segment 與零函式結果需要以 IDA
  entry bytes／控制流另查，可能解釋為特殊 layout、packing 或自解碼，但目前都只是候選。
- `TANDYPIN` 僅 624 bytes，功能與工具鏈未知，不從名稱推定 Tandy pin driver 語意。

### KOLTOWN entry 窄追查

固定原始位置為 IDA linear EA `0x2f522`。含原始 bytes 與 32 條有限線性解碼的
`ida-fingerprints/KOLTOWN-entry.json` 只留本機並由 Git 精確排除；其中 stub 直接讀取：

- `[CS:0004] = 0x0000`：寫入 `ES+0x10`；
- `[CS:0006] = 0x131f`：`rep movsb` 長度；
- `[CS:000c] = 0x1f92`：加到 load segment 形成目的 segment；
- `[CS:000e] = 0x0001`：後續保留於 `DX`。

已證實的控制流是：`DS=CS`，以 `STD; REP MOVSB` 反向複製 `0x131f` bytes，然後 push
目的 segment 與 `0x0038`，用 `RETF` 轉移。這證實 entry 是搬移／轉接 stub；它是否同時
解壓、packer 的名稱及第二階段真正入口仍未知。IDA loader 的「Possibly packed file」與
0 relocation 可支持 packed／self-relocating 的強推論，不能單獨證明 packer 家族。

MZ 宣告檔長為 133,679 bytes，實際 133,760 bytes；尾端 81 bytes 全為 `0x1A`。因此
RE-002 先前的 appended payload／overlay 候選已被推翻，訂正為 DOS EOF padding（已證實）。

### 重生與工具勘誤

第一次最小探針錯用不存在的 `ida_kernwin.qexit`；雖產生 JSON，仍判定失敗且不採用。
改用 `idc.qexit` 後在全新一次性 DB 重跑，確認 schema、IDA 9.4、輸入 SHA-256、非空 JSON
與 UID/GID。正式證據只保存 JSON；暫存 `.i64`／log 不提交，避免攜入授權環境資訊。
entry probe 又經兩次失敗即關閉訂正：先修 `generate_disasm_line` 所屬 module，再修 MZ
last-page／pages 的 offset；最終輸出以 `trailing_bytes=81`、尾端全 `0x1A`、128 entry bytes
及輸入 SHA-256 作硬閘。

## RE-003：KOLTOWN EXEPACK 與 unpacked derivative

### 問題

Stage 2 是否為已知 packer？能否建立具 relocation、真正入口及 IDA 函式圖的研究映像？

### 固定證據

- 原始輸入：`KOLTOWN.EXE` SHA-256 `c2442c…b221`。
- IDA：9.4 locked-v1；packed 位址空間。
- Stage 2：packed EA `0x2f548..0x2f627`，104 instructions、12 direct xrefs。
- Marker：stub base `+0x117` 的 `Packed file is corrupt`。
- 解壓命令：`0xB0/0xB1` fill、`0xB2/0xB3` copy、low bit 是 last-block flag。
- Relocation：stub offset `0x12d` 起的 16-section table；逐項加 load segment。
- Final transfer：`CS:IP=1b8f:001c`，`SS:SP=2b48:07d0`。

上述 marker、資料格式、控制流及成功 consumer 共同證實 Microsoft EXEPACK；精確工具版本
未知。安全摘要見 `ida-fingerprints/KOLTOWN-stage2-summary.json`；含完整 bytes／disassembly
的 private JSON 只留本機 ignored。

### 解包與 IDA consumer

沿用既有 CC0 `unexepack.c`，來源 SHA-256 `0e1da11a…b03c`，在 GCC 13 容器原樣編譯。
輸出 derivative SHA-256 `01f6f9a9…d1d2`、138,528 bytes、2,281 relocations。IDA 9.4
重載入口為 unpacked EA `0x2b90c`；手動建立入口函式後辨識 337 functions，入口函式
`0x2b90c..0x2b9af` 有 63 instructions／7 call sites。

### 結論與 remake mapping

- Packer：Microsoft EXEPACK，`已證實`；版本 `未知`。
- Unpacked derivative：可作後續 IDA xref／函式邊界 oracle，仍待 SPEC-001 的 runtime
  memory 三點核對與 garbage-byte consumer gate，故 spec 保持 DRAFT。
- Remake 不移植 EXEPACK／DOS relocation／compiler startup；只使用它們抵達產品程式。
- 未達 READY 前不建立玩法 implementation。

### 勘誤

先前把 `KOLTOWN` 81-byte 尾端列為 appended payload／overlay 候選；已由全 `0x1A` 原始
bytes 推翻，改為 DOS EOF padding。先前「packer 未知」也由本節證據升級為已證實 EXEPACK。

## RE-004：DOSBox-X 執行期 oracle 啟動切片

### 固定工具與問題

- DOSBox-X 2026.06.02，既有 image `rich2-dosbox-dbg:latest`，原生唯讀 AI bridge。
- 原始 ZIP 仍以唯讀方式掛載；解壓副本只存在 `/tmp`，不加入版控。
- 問題：能否在 packed 程式自行解包後，擷取載入映像並與 CC0 derivative 比較？

### 目前結果

`-break-start` 實際停在 BIOS `F000:FFF0`，不是 MZ entry。IDA unpacked EA `0x103b3` 讀
第二個 C 參數 `argv`，`0x103b6` 取 `argv[1]`，`0x103b9..0x103bc` 以首字元減 ASCII `A`
形成 0..15 索引；因此最小合法命令列為 `KOLTOWN.EXE A`。startup 原始函式與全域摘要見
`ida-fingerprints/KOLTOWN-startup-summary.json`；完整指令只留 private JSON。

第一次啟動探針有三項已保留的勘誤：

1. 0.1／1／2／3 秒採樣時 DOS 尚未完成 BIOS／COMMAND.COM 啟動，不能解釋成 KOLTOWN 退出。
2. `cd Knights-of-legend` 依賴 DOS 8.3 長檔名映射，實際未進入遊戲目錄；改為直接把該
   目錄掛為 `C:`。
3. derivative MZ header 欄位 `0x0240` 的單位是 paragraph，故 header 是 `0x2400`
   bytes，不是 `0x240`；錯誤 dump 向前偏 `0x21c` 段，已作廢並重生。

修正後，第一輪持續執行採樣由 Microsoft runtime marker 推得 load segment `0824`。
第二次乾淨啟動預先設定 `23B3:001C`（`0824+1B8F:001C`）斷點，精確命中 EXEPACK final
transfer 後、C startup 前。runtime marker 再次獨立反推 `0824`，129,312-byte load image
SHA-256 為 `df79480d…67f6`。

比較器依 derivative 的 2,281-entry MZ relocation table，逐 word 驗證 runtime 值等於
derivative 值加 `0824`，全部通過；扣除 relocation 後整份 load image **0 byte 差異**。
另有五個分散 32-byte 錨點（unpacked IDA EA `0x10000`、`0x18000`、`0x20000`、
`0x28000`、`0x2ded8`）全部吻合，超過 SPEC-001 的三點最低要求。

### 結論

- KOLTOWN 的合法最小啟動參數 `A`：`已證實`（IDA argv consumer＋DOS 正常執行）。
- CC0 derivative 對此固定 build 的 canonical startup load image：`已證實`逐 byte 一致。
- 上游對一般 EXEPACK garbage bytes 的警告仍保留；本 build 在 startup 前實測零差異，故
  不存在會進入 code、relocation 或玩家資料 consumer 的實際差異。
- SPEC-001 可由 DRAFT 升 READY；只授權 derivative 作後續研究 oracle。

## RE-005：圖片容器索引與 LZW 解碼核心

### 問題與固定證據

如何由 `*PICS*` 候選選取單張圖？壓縮資料如何解碼？目前證據是否足以產生正式 PNG？

- 輸入 ZIP：SHA-256 `2b455e3c…9f46`；KOLTOWN derivative：`01f6f9…d1d2`。
- IDA Pro 9.4 locked-v1，unpacked linear EA；完整指令在本機 `*-private.json`。
- `sub_1A429`／`sub_1A4FE` 證實 `20 + index*2` 的 word offset table、byte 0 count、
  相鄰 offset 差與 offset 10 的最末 payload 長度。
- `sub_1A04E`／`sub_1A26B` 顯示 9-bit 起始、LSB-first、`0x100` 碼寬增加標記、
  `0x101` 起字典與 LZW 特例；語意為 `強推論`。
- 當時清冊有 42 個候選；後續 RE-007 補入 AWD PCGA／HERC 變體後為 44 個。30 個符合
  容器契約，共 960 個 payload。全部 offset 嚴格遞增且 payload 有界；當時
  `AWD1PICS.0` 的 520-byte 尾區尚未知，後由 RE-007 訂正分類。
- 一次性探針對 960 個 payload 完成解碼且無無效字典碼；只證明機械自洽，不證明像素。

### 結論與停止線

容器 index 契約為 `已證實`；LZW 變體為 `強推論`。尺寸、顯示 suffix、位平面、palette、
透明色、畫面方向及尾端 520 bytes 在 RE-005 當時都未關閉，因此尚不能產生正式 PNG，
也不能接 Go runtime。格式細節、固定顯示契約與後續訂正集中於 `image-formats.md`；當時
的下一窄任務是沿一個 consumer 完成來源到 blit 的垂直鏈並做原版視覺交叉驗證。

## RE-006：COMBPICS EGA 垂直鏈與外部視覺 Oracle

### 原版資料流

- KOL loaded-MZ EA `0x100d1..0x10219` 以 BIOS EGA query 選 mode `0x0d`，再呼叫
  `INT 10h` 設定模式；KOLTOWN EA `0x10032..0x10053` 由 BDA `0040:0049` 讀回模式。
- DGROUP offset `0x0670` 是 `pics\0pcga\0herc\0`；mode 4 選 PCGA、mode 7 選 HERC，
  mode 0Dh 使用 PICS。
- `sub_288D4` 載入 `COMBPICS` 後設定 `x=[1,38)` byte-columns、`y=[8,152)`，經
  `sub_1C907` → `sub_1A2BB` 做二階轉換，再以 `sub_19E9D` blit。
- `sub_1A2BB` 證實 big-endian 16-bit stream 分界、high-nibble-first 4-bit 色彩、repeat／
  literal RLE 與四 EGA bitplanes。前五張均展開為 `296×144=42,624` pixels。

### Palette 停止線與視覺對照

KOL／TITLE／KOLTOWN 的 IDA-defined code `INT 10h`／port I/O 清冊未見 palette 寫入；
TITLE 只重設模式與操作 speaker／timer／EGA plane，`MAKEMODE` 沒有 video I/O。依硬體
規格停止線，RGB 對應採成熟 DOSBox-X commit `63a4357` 的 mode 0Dh 與 `ega_palette`
契約（來源 SHA-256 `42044a6d…4060`），換算 6-bit 值為
`00/55/aa/ff`。此色彩是 `hardware-spec approximation`，不宣稱類比螢幕逐波形一致。

可丟棄探針產生 `COMBPICS[0]`、`[1]` 296×144 PNG，分別與魔旅士文章的同場景 JPEG
匹配。固定 crop／BICUBIC 的 RGB MAE 正配為 `20.12`、`19.17`，交叉錯配為 `62.00`、
`62.88`。原圖只留 ignored 工作區；安全 URL、SHA-256 與矩陣見
`combpics-visual-oracle.json`。

### 結論

COMBPICS 前五項的 LZW、二階 RLE、4-bit 索引、296×144 幾何、方向、EGA palette mapping
與同場景身分均為 `已證實`；JPEG 不能證明 byte-exact RGB。此結論只關閉單一 PICS／
mode 0Dh 分支，不能泛化到其他 archive、PCGA、HERC、透明圖或無副檔名 runtime 檔。
SPEC-002 當時仍為 DRAFT；RE-007 接續追查 `AWD1PICS.0` 尾端與三個無副檔名檔案。

## RE-007：AWD 工作區快照與角色圖片記錄表

### AWD 固定快照邊界

- 輸入 KOLBOOK SHA-256 `2cada028…e5832`；IDA Pro 9.4 loaded-MZ linear EA。
- KOLBOOK `_main` 以 `awd%dpics.0`／`awd%dpcga.0`／`awd%dherc.0` 選檔，分別從 far
  offset `0x0100`／`0x1000`／`0x2000` 呼叫 `sub_137C0`，長度一律為 `0x0fa0`。
- `sub_137C0`（`0x137c0..0x13843`）使用 `__dos_creat`、指定長度的 `__dos_write`、
  短寫檢查與 `__dos_close`；`sub_1374E`（`0x1374e..0x137c0`）則以最大 `0xffff`
  bytes 做整檔讀取。原始名稱、位址、指令與呼叫端保存在 ignored private JSON。
- KOLTOWN `sub_168F8` 建立 `awd%d%s` 檔名後呼叫索引 loader `sub_1A4FE`，故 PICS 的
  玩家顯示路徑只消費索引 payload，止於 byte 3480。

結論：三個 AWD 變體都是固定 4000-byte 編輯器工作區快照，`已證實`。PICS 在索引資料後
的 520 bytes 已排除於 KOLTOWN 圖片流，但內容仍未解析；分類為 opaque workspace tail，
不可改稱 padding，也不可輸出成 PNG。

### 固定角色圖片記錄表

- `CHARPICS`、`SHLDPICS`、`STEEDPIC` 實檔皆為 `0x2f80` bytes。
- KOLBOOK `sub_135DB` 整檔讀入 CHARPICS／SHLDPICS；`sub_11820`、`sub_1293E` 以
  `sub_137C0` 固定寫回 `0x2f80` bytes。
- KOLTOWN `sub_14DB1` 以 CHARDATA 的 `0x300`-byte 槽位計算圖片槽位 `0x2f8` bytes，
  每次複製 `0x17c` words，再依 DGROUP offsets `0x1744..0x176c` 寫 STEEDPIC、讀寫
  CHARPICS、讀寫 SHLDPICS，每次寫檔長度均為 `0x2f80`。
- `steedpics` 是另一個複數檔名；`sub_14779` 以最大 `0x7530` bytes 載入，不得和單數
  `STEEDPIC` 的固定記錄表混稱同一檔案。

結論：三個單數／無副檔名檔是 16 筆、每筆 760 bytes 的可變角色圖片記錄表，`已證實`；
記錄內像素寬高、位平面及透明規則仍為 `未知`。SPEC-002 的兩項 READY gate 已關閉，
但完整命名、manifest schema、失敗政策與權利審查未完成，故仍維持 DRAFT。

### 失敗紀錄與證據邊界

第一版 KOLBOOK IDA probe 使用 IDA 9.4 不存在的 `idc.get_segm_class`，未產生可採用輸出；
改用 `ida_segment.get_segm_class` 後在全新資料庫重跑。之後再明確匯出兩個底層 helper，
避免僅由呼叫端常數推測其 I/O 語意。安全摘要不含原版 bytes 或 disassembly。

## RE-008：TWN 邏輯分卷與全域圖號 24

### 舊結論勘誤

舊 v1 清冊把 `TWN*PICS.1/.2` 當成不符合 archive 形狀的獨立檔，因此只解碼 `.0` 第一卷，
報告 30 archive／960 payload。這個數字只覆蓋第一卷，不是完整邏輯 archive。舊摘要仍留在
Git 歷史；現行 v2 清冊改以 KOLTOWN consumer 的分卷契約重生。

### 分卷 reader 證據

- 固定 KOLTOWN derivative SHA-256 `01f6f9…d1d2`，IDA Pro 9.4，unpacked loaded-MZ
  linear EA；完整指令留在 `KOLTOWN-image-pipeline-private.json`。
- `sub_1A4FE` 在 `0x1a71c..0x1a770` 從 `.0` header 讀全域 offset 與最多五個累計門檻；
  `0x1a770..0x1a783` 以門檻選 `.0` 至 `.4`；`0x1a786..0x1a7c3` 對卷界最後一項改讀
  header offsets `10+volume*2` 的 last-length；其餘以相鄰 offset 差求長度。
- 固定 ZIP 中 TWN0..6 各有 `.0/.1`，TWN7 有 `.0/.1/.2`。第一卷 payload 從 byte 200
  起，續卷從 byte 0 起；每卷最後一項加 last-length 都精確等於實體檔案大小。
- 實際邏輯圖數為 25、34、30、26、26、30、26、46，合計比舊清冊多 62 張；30 個邏輯
  archive 總數為 1,022。v2 LZW 探針全部解碼，無越界或無效字典碼。

結論：`.1/.2` 是同一 TWN archive 的 continuation volume，分卷選擇、全域圖號、offset
基準與末項長度為 `已證實`。LZW 語意仍依既有證據標為 `強推論`，不能從 1,022 次機械
成功外推所有像素形狀。

### 全域圖號 24 垂直鏈

- `sub_2AAA8` `0x2aab1..0x2aab5` 傳常數 24 給 `sub_11302`。
- `sub_11302` 以 `twn%d%s` 選當前 town／顯示 suffix；圖號 24 在八組 archive 全部由
  `.1` 提供。town 0 設矩形 byte-column `[13,37)`、scanline `[58,154)`；其餘 town 設
  `[1,12)`、`[64,128)`。
- `sub_10F9C` 完整串接 `sub_1A4FE` → `sub_1C907`／`sub_1A2BB` → `sub_19E9D`。
  因 mode 0Dh 每 byte-column 為 8 pixels，兩種輸出分別為 192×96 與 88×64。
- 可丟棄探針對八張圖的像素數全部精確相符，palette index 均在 0..15；兩次 PNG 逐 byte
  相同。接觸表目視為 town 0 道路／提示畫面及七張人物肖像，無鏡像、旋轉、空白或明顯
  scanline 錯位。PNG 與接觸表只留 ignored 工作區，安全摘要 SHA-256 `642a68c6…ed54`。

結論：TWN 圖號 24 的分卷、LZW、二階 RLE、4-bit indices、幾何、方向與 blit 為
`已證實`；EGA RGB mapping 維持 `hardware-spec approximation`。圖片的劇情／人物語意
未由文字 consumer 證實，因此只以「全域圖號 24」稱呼，不作推測性命名。

## RE-009：MAKEMODE 的 CGA／Hercules 素材生成鏈

### 問題與固定證據

固定 ZIP 為何只有一般 `*PICS*`，KOLTOWN 卻有 `pics/pcga/herc` suffix consumer？缺少的
PCGA／HERC 是遺失素材、另一版發行物，還是可由工具生成？

- 輸入 `MAKEMODE.EXE`，SHA-256 `3051cc981e2cbf62237c1cbb788f4d10b84c8dea4dcd6c2aad67171cd2196c56`。
- IDA Pro 9.4 `locked-v1`，image ID `6f6d59af…e2780`，loaded-MZ linear EA；DGROUP EA
  `0x13210`。完整指令只留 ignored private JSON。
- `_main` 的模式提示 consumer 明確提供 CGA／Hercules 轉換；mode 1 suffix 為 `pcga`，
  mode 2 suffix 為 `herc`。長篇原版提示在版控摘要只留長度與 SHA-256，不提交全文。
- `_main` `0x1019d..0x103c4` 共 28 次呼叫 `sub_10464`。安全 probe 機械匯出每次的
  原始 call EA、base、image count 與 transform case；28 個 count 全部與 v2 邏輯清冊
  相符。表中不含 AWD 工作區與動態角色 CHARPICS。

### 轉換資料流

- `sub_10464` `0x10491..0x104e5` 以 `%spics.0` 讀來源 header；`0x10544..0x10565`
  依全域圖號選來源分卷並整檔讀取。
- `sub_114F4`（`0x114f4..0x116e4`）是 9-bit 起始、`0x100` 增寬標記的 LZW 解碼器，
  與 KOLTOWN decoder 結構獨立吻合。
- `sub_10464` 依 0..22 transform case 建立矩形；`0x10fb5..0x10fe0` 計算面積並呼叫
  `sub_11734`。後者將二階 RLE／nibble stream 展開為四個 EGA bitplanes。
- `sub_118A8`（`0x118a8..0x11964`）逐八像素合成 4-bit EGA index，套 16-entry mapping，
  再打包為兩個 2-bit bytes；`sub_11242` 接著重壓縮。
- `sub_10464` 以 `%s%s.%d`／`%s%s.0` 重建 header 與分卷，`sub_1142C` 透過
  `__dos_creat`／`__dos_write`／短寫檢查寫出 `basepcga.N` 或 `baseherc.N`。

### 結論與停止線

- PCGA／HERC 的一般圖片不是固定 ZIP 中遺失的靜態輸入，而是官方 MAKEMODE 由 EGA
  PICS 生成的衍生 archive：`已證實`。
- 28 組來源基名、圖數與輸出命名：`已證實`；全部圖數與獨立 v2 清冊一致。
- 解碼 → transform case → 4-plane 至 2-bit → 重壓縮的整體靜態鏈：`強推論`。尚未用
  MAKEMODE 動態輸出做 byte-level／runtime round-trip，Hercules 的單色／抖色規則也未關閉。
- 是否讓 CGA／Hercules 成為首版必要 theme 是產品範圍，不由 RE 代決。共同決策前停止
  深挖 23 個 transform case；仍可繼續不依賴該答案的 EGA PICS consumer 研究。

## RE-010：MONPICS 彩圖／遮罩垂直鏈

### IDA 尺寸與 consumer

- 輸入 `KOLTOWN-unpacked.EXE`，SHA-256 `01f6f9a9…d1d2`；IDA Pro 9.4
  `locked-v1`，unpacked loaded-MZ linear EA。正式 `.i64` 唯讀，探針只在 `/tmp` 副本執行。
- DGROUP offset `0x1370`、IDA EA `0x2f240` 至下一張表前共有 32 組兩-byte 記錄。
  `sub_22EFC` 以 `2 * word_3B262` 取出 8-pixel 寬度單位與 scanline 高度，建立置中矩形；
  `0x22fb9` 以同一偶數索引呼叫 `sub_10F9C` 載入 `mon%s`。
- `sub_2A975` 使用同一尺寸表，並在 `0x2aa0f` 令 `sub_16FA6` 消費
  `[2 * monster_index, 2 * monster_index + 1]`。這解釋實檔 64 個 payload 與 32 組尺寸。

### 像素驗證與勘誤

- 第一版探針錯把 64 個 payload 當 64 個怪物，尺寸表後半出現零值而失敗；回查下一張表
  `0x13b0` 與兩條索引運算後，訂正為 32 個怪物、每個兩筆資料。
- 第二版又把 COMBPICS 的二階 RLE 套到每一筆；奇數 payload 首二 bytes 不構成合法分界，
  探針在 index 1 失敗。逐筆長度與 `sub_16FA6` 範圍證明偶數是彩圖、奇數是遮罩。
- 32 個偶數 payload 全部精確展開為 `width_bytes * 8 * height` 個 4-bit index。32 個奇數
  payload 均為 `width_bytes * height + 1` bytes；前段以 MSB-first 展開為 1-bit 遮罩，
  多出的單一 byte 不進入可見矩形。
- 兩筆合成的 32 張 RGBA PNG 與接觸表均只留 ignored `workplace/`。人工抽查顯示完整、
  可辨識的怪物，沒有鏡像、反相、位元錯位或遮罩偏移。

### 結論與限制

32 組尺寸、偶數 4-bit EGA 彩圖、奇數 MSB-first 1-bit 遮罩、配對、方向與透明邊界為
`已證實`。奇數 LZW 輸出末端多出的單一 byte 不影響 consumer 尺寸，但成因未由終止碼
證實，維持 `強推論：壓縮流終止／padding artifact`。安全摘要只保存尺寸、雜湊與統計；
完整指令與 table bytes 在 ignored private JSON。SPEC-002 仍因其餘預定格式與 theme
範圍未關閉而維持 DRAFT，不接 production extractor 或 Go runtime。

## RE-011：PERPICS 六組人物彩圖／遮罩垂直鏈

### IDA consumer 與索引

- 輸入 `KOLTOWN-unpacked.EXE`，SHA-256 `01f6f9a9…d1d2`；IDA Pro 9.4 `locked-v1`，
  unpacked loaded-MZ linear EA。探針在全新 `/tmp` DB 執行，完整指令與 bytes 只存 private。
- 第一輪自動化因未等待 IDA auto-analysis 而只產生 `.i64`、沒有 JSON，不列成功證據；
  加入 `ida_auto.auto_wait()` 後在全新 DB 重跑通過。後續擴充探針也另用全新 DB 驗證。
- `sub_18F3A:0x18fdd` 直接消費 DGROUP `0x17d8` 的 `per%s`；`0x18ff3` 以
  `[portrait_index, portrait_index+6]` 呼叫 `sub_16FA6`。`sub_16FA6:0x16fe3/0x1706b`
  兩次呼叫 `sub_1A4FE`，`0x17087` 再呼叫 `sub_1BD17` 做遮罩 blit。
- 舊 fingerprint 的 near-offset occurrence 本身不足以證實 consumer；本輪參數資料流才將
  `per%s` 歸屬升為 `已證實`。另追查的 `sub_1CBA9` 已排除為媒體／磁碟提示流程。

### 幾何、像素與目視

- DGROUP `0x0168` 六筆三-byte 記錄配合固定 `y1=154`，給出 72×103、64×111、72×64、
  112×148、72×103、56×110 六種矩形；原始 operand、table bytes 與位址保留 private JSON。
- `PERPICS.0` 前六筆經 LZW 與二階 RLE 全部精確得到矩形所需 4-bit EGA pixels；後六筆
  全部等於 `width_bytes*height+1`，以前段 MSB-first bits 作遮罩後與彩圖逐像素吻合。
- 六張 RGBA PNG 與接觸表只留 ignored `workplace/`；人工抽查為完整直立人物，沒有鏡像、
  反相、plane 錯排、遮罩位移或裁切。安全摘要保存尺寸、雜湊與統計，不含原版 bytes。

### 結論與限制

六組尺寸、`[i,i+6]` 彩圖／遮罩配對、4-bit EGA、MSB-first 遮罩、方向及透明邊界為
`已證實`。每個遮罩末端多出的單一零 byte 不進入矩形，成因維持
`強推論：壓縮流終止／padding artifact`。SPEC-002 仍因其他 archive 與 theme 範圍未
關閉而保持 DRAFT；本結論不授權 production extractor 或 Go runtime。

## RE-012：KOLMPICS 圖號 28 的 EGA AND-mask

### archive 到 consumer

- 固定輸入與工具：`KOLTOWN-unpacked.EXE` SHA-256 `01f6f9a9…d1d2`、IDA Pro 9.4
  `locked-v1`、unpacked loaded-MZ linear EA；每次探針修改都在全新 `/tmp` DB 重跑。
- `sub_10000:0x1037a` 消費 DGROUP `0x165a` 的 `kolm%s.0`，`0x1038e` 以 `sub_19D98`
  把 archive 讀入原始全域 `word_39820`。完整運算元與 bytes 只留 private JSON。
- `sub_14047:0x14150/0x14154` 傳入 `word_39820`，`0x14158` 放入常數 `0x1c`，並於
  `0x1415c` 呼叫 `sub_1A429`；因此圖號 28 與 buffer consumer 為 `已證實`，不是 near-offset
  猜測。來源矩形 `[0,7)×[0,57)` 對應 56×57 pixels。

### 遮罩語意與視覺驗證

- 圖號 28 LZW 輸出 400 bytes；前 399 bytes 恰為 `7*57`，MSB-first 展開得到 3,192 bits，
  末端一個零 byte 不進入 consumer 矩形。
- 初版透明預覽沿用其他 archive 的 1=opaque，幾乎全空；未採為證據。回查
  `sub_1BD17:0x1bf4c..0x1bf53` 證實 EGA 式為 `(destination AND mask) OR color`，訂正為
  bit 1 保留背景／透明、bit 0 清除後覆寫／不透明。
- 修正後 bit-map 目視為右上切角、圓弧下緣的連續遮罩，沒有鏡像、scanline 錯位或亂碼。
  PNG 只留 ignored `workplace/`，安全摘要保存尺寸、bit count 與 SHA-256。

### 結論與限制

KOLMPICS 圖號 28 的來源、索引、56×57 幾何、MSB-first 位序、EGA AND-mask 語意與方向為
`已證實`。末端零 byte 的成因仍是 `強推論：壓縮流終止／padding artifact`。圖號 28 是
合成遮罩，不是可獨立當彩圖輸出的素材；其餘 82 個 KOLMPICS payload 保持未知，SPEC-002
仍為 DRAFT。

## RE-013：MISCPICS 完整 archive 垂直鏈

### 唯一 consumer 與路由

- 固定輸入 `KOLTOWN-unpacked.EXE` SHA-256 `01f6f9a9…d1d2`；IDA Pro 9.4
  `locked-v1`，unpacked loaded-MZ linear EA。探索與專用探針均使用全新 `/tmp` DB。
- `sub_10000:0x1060d/0x10621` 以 `misc%s.0` 載入 `word_2FBB8`。該全域全部 data refs
  僅 `0x105ec` 啟動配置、`0x10e62` cleanup、`0x111c0` consumer，排除旁路直接讀取。
- `sub_1103F` 證實 request code 34／35／71／72／73 依序映到 image 0／1／3／4／5；
  `0x111c7` 的 `mapped-6` 後索引集合不含 2。`sub_11262:0x11288` 解碼，`0x112f4`
  直接 blit。原始函式名、位址、operand 與 bytes 保留 private JSON。

### 幾何、像素與 placeholder

- IDA 矩形依序固定為 192×96、296×32、56×70、56×70、56×70。五個 payload 經 LZW
  與二階 RLE 後分別得到 18,432、9,472 與三組 3,920 個 4-bit indices，全部精確吻合。
- 接觸表目視為一張場景、一張橫幅及三張人物／標記圖；方向、scanline、plane 與裁切正常。
  consumer 是 direct blit，沒有 mask 證據，因此黑色索引保留為色彩，不轉 alpha。
- image 2 是唯一一-byte payload；控制流不會選到，且 buffer 沒有其他 consumer。它分類為
  `已證實：未引用非圖片 placeholder`，正式 manifest 應是 `excluded_non_image`、無 PNG。

### 結論

MISCPICS 六個 payload 已完整分類：五張已證實 EGA 彩圖與一筆已證實非圖片 placeholder。
來源、索引、尺寸、二階 RLE、4-bit palette bounds、方向及 direct-blit 透明政策均已關閉。
PNG 與接觸表只留 ignored `workplace/`；安全摘要只保存雜湊與統計。這不改變 SPEC-002
整體 DRAFT 狀態，也不授權 production importer。

## RE-014：COMBPICS 圖號 5／6 與全 archive 完成

### 舊結論範圍與新 consumer

- RE-006 只證實 `sub_288D4` 使用的前五張 296×144 圖，不能解釋 archive 的七筆；舊證據
  保留，不改寫成當時已完成。本輪另追 `sub_2B454`，補齊圖號 5、6。
- 固定輸入 `KOLTOWN-unpacked.EXE` SHA-256 `01f6f9a9…d1d2`、IDA Pro 9.4 `locked-v1`、
  unpacked loaded-MZ linear EA。完整函式與 bytes 只留 private JSON。
- `sub_288D4` 全部 call sites `0x2125c/0x2157b/0x215ac/0x2161f/0x216b5` 分別傳
  3／2／0／4／1；矩形固定 296×144。`sub_2B454` 全部 call sites `0x2abd2/0x2adcb`
  分別傳 6／5；矩形固定 88×64。兩組集合恰為 archive 0..6，沒有未歸屬 payload。

### 像素與視覺

- 七筆 LZW 後皆通過同一 big-endian 分界、high-nibble-first 二階 RLE；0..4 各得到
  42,624 pixels，5..6 各得到 5,632 pixels，所有 index 均在 0..15。
- 七張 ignored PNG 接觸表顯示五張戰鬥結果／場景與兩張肖像，方向、scanline、plane、
  裁切皆正常。圖號 0、1 仍引用 RE-006 的魔旅士文章同場景獨立交叉證據。

### 訂正後結論

COMBPICS 不再只是「前五項已證實」，而是全七筆的 consumer、尺寸、二階 RLE、4-bit EGA、
方向與 direct-blit 契約均為 `已證實`。這是對舊結論範圍的追加，不抹除 RE-006 當時限制；
SPEC-002 仍因其他 archive 與 theme 決策維持 DRAFT。

## RE-015：TITLE 的 SET0／SET1／SET2／FACE 全 archive

- 固定輸入 `TITLE.EXE` SHA-256 `8a2879d9…ad6`；IDA Pro 9.4 `locked-v1`、loaded-MZ
  linear EA。每次探針修改均建立全新 `/tmp` DB；完整指令、bytes 與 `.i64` 不入 Git。
- `_main` 在 `0x1021b/0x103e0/0x10558/0x10723` 將四個格式化檔名送入整檔 reader
  `sub_11058`。`sub_11666`／`sub_1170E` 證實索引 offset table，`sub_11133` 證實 mode
  0Dh 四 plane 矩形 blit；原始函式名與位址均保留在安全摘要。
- SET0／SET1／SET2 各由 `sub_10AF0` 完整使用 0..5，尺寸依序 88×70、104×84、
  160×125；FACE 的 18 個呼叫完整涵蓋 0..5，固定 112×80。
- 24 筆 LZW＋二階 RLE 像素數全部精確吻合，索引皆在 0..15。代表性 PNG 目視為山谷騎士
  動畫與正向臉部影格，方向、scanline、plane 與裁切正常；PNG 只留 ignored 工作區。
- 四個 archive 的來源、consumer、完整索引、尺寸、二階 RLE、4-bit EGA、方向與
  direct-blit 政策升為 `已證實`。SPEC-002 整體仍為 DRAFT，不授權 production importer。

## RE-016：TITLE 的 BACKPICS 全 14 張

- 固定 `TITLE.EXE` SHA-256 `8a2879d9…ad6`；IDA Pro 9.4 `locked-v1`、loaded-MZ linear
  EA。探索與最終探針每次修改均用全新 DB；完整指令與 `.i64` 只留 `/tmp`。
- `sub_10E9F:0x10e9f` 以 `back%s` 選檔；IDA 全部 30 個 code refs 只屬 `_main` 與
  `sub_10C86`，且每個呼叫均傳立即值圖號。集合恰為 0..13，沒有動態索引旁路。
- `sub_11728 → sub_11291 → sub_11A69 → sub_114F8` 串起 archive 選取、LZW 與二階
  RLE／四 EGA planes；`sub_11133` 提供 mode 0Dh blit 契約。
- 14 筆全部精確展開為 320×200、4-bit index 0..15。代表性 PNG 顯示山谷雷雨、閃電
  過場及製作名單，方向、scanline、plane 與裁切正常；PNG 僅留 ignored 工作區。
- BACKPICS 全 archive 的來源、consumer、完整索引、像素格式、尺寸、方向與無透明
  direct-blit 政策為 `已證實`。SPEC-002 仍維持 DRAFT，不建立 production importer。

## RE-017：KOLTOWN 的 ENDPICS 全七張

- 固定 `KOLTOWN-unpacked.EXE` SHA-256 `01f6f9a9…d1d2`；IDA Pro 9.4 `locked-v1`、
  unpacked loaded-MZ linear EA。字串探針最初未將 `end%s` 歸入函式，但原始 DGROUP offset
  唯一出現在 `0x2b821`；回查 IDA DB 證實它位於 `sub_2B80A`，不是未使用字串。
- `sub_2B80A` 的全部七個 caller 都來自 `sub_2B4A7`，立即值圖號依序為 0..6。
  探針同時硬閘門每個 call 前四筆矩形 assignment，避免人工抄錄成為唯一證據。
- 七張尺寸依序 168×122、192×111、296×93、176×97、168×123、192×102、184×98；
  LZW＋二階 RLE 像素數全數吻合，索引皆在 0..15。
- 七張 ignored PNG 目視為結局敘事人物／場景，方向、scanline、plane 與裁切正常。
  ENDPICS 全 archive 的 consumer、索引、幾何、像素格式與無透明 direct-blit 政策為
  `已證實`；SPEC-002 仍為 DRAFT。

## RE-018：KOLBOOK 的 BOOKPICS 全 14 張

- 固定 `KOLBOOK.EXE` SHA-256 `2cada028…5832`；IDA Pro 9.4 `locked-v1`、loaded-MZ
  linear EA。每次探針修改均使用全新 DB；完整指令與 `.i64` 僅留 `/tmp`。
- `_main:0x10292..0x102ac` 以 `book%s.0` 建檔名並整檔載入；另一個 raw word 命中
  `sub_172CC:0x172e2 mov al,5`，已排除為巧合，沒有冒充字串 consumer。
- `sub_1137B` 全部 caller 的常數集合為 0..13 與 100；100 在函式入口映為 9。
  圖號 0..3 是 320×200，4..12 是 112×31，13 是 248×22；幾何 operand 由探針硬閘門。
- 14 筆 LZW／二階 RLE 全部精確吻合矩形，索引在 0..15。PNG 目視為書本介面、章節標題
  與圖示列，方向、scanline、plane、裁切正常；PNG 僅留 ignored 工作區。
- BOOKPICS 全 archive 的來源、consumer、alias、索引、幾何、4-bit EGA 與無透明
  direct-blit 政策為 `已證實`。SPEC-002 整體仍為 DRAFT。

## RE-019：KOLTOWN WEATPICS 六組分層背景

### 問題與證據

固定 KOLTOWN derivative（SHA-256 `01f6f9a9…d1d2`）的 `weat%s.0` 是否可安全轉為
runtime-only PNG？IDA Pro 9.4 位址空間為 reconstructed unpacked MZ linear EA；原始名稱、
EA、bytes 與 disassembly 保留於 ignored private JSON，版控摘要為
`koltown-weatpics-layered-visual-probe.json`。

- `sub_2A0C6:0x2a0d5..0x2a11d` 將 group 乘 3，依序載入三個 payload。
- 全 18 筆分成六組 64×62；前兩層為 4-bit 色彩。group 0／1／2／5 第三層
  為 496-byte MSB-first 1-bit mask，group 3／4 為二階 RLE 後的四平面 mask。
- `sub_2A18E:0x2a1de..0x2a1e8` 已證實合成公式為 `(base AND mask) OR overlay`。
- 六張合成圖目視為晴空、雲景、風暴、降雨、降雪與夜景；故「野外天候／時段」
  為 `強推論`，不由縮寫檔名單獨宣稱。

### 勘誤、結論與 remake mapping

早期僅根據 caller 位置曾短暫歸為「戰鬥效果」；六張合成圖的直接視覺證據否定此說，
改為天候／時段背景候選。這項訂正保留於此，不重寫為從未誤判。

圖層角色、尺寸、像素值與合成公式為 `已證實`。mask PNG 是運算資料，不是 RGBA
alpha；runtime 可只讀 PNG，但必須依 manifest role 合成，不得把 mask 單獨顯示。
兩次全新 IDA DB 的 safe／private JSON 逐 byte 相同，SHA-256 分別為
`11ef4d0e…bc35`、`638bce39…ae4a`；兩輪 18 張圖層 PNG、6 張 composite 與摘要也逐 byte 相同，
摘要 SHA-256 `7bb4e514…bed9`。SPEC-002 維持 DRAFT，未授權 production importer。

## RE-020：AWD1PICS 全 24 張勳章圖示

### 原版資料流

- 輸入：`KOLTOWN-unpacked.EXE` SHA-256 `01f6f9a9…d1d2`；IDA Pro 9.4，reconstructed
  unpacked MZ linear EA。安全摘要為 `ida-fingerprints/KOLTOWN-awdpics-summary.json`。
- `sub_167D9:0x16839..0x168cb` 的 6×4 迴圈以 `4*outer+inner` 完整產生圖號 0..23；
  `0x168fc..0x168dd` 另遍歷五個角色槽。每個 packed 2-bit 值為 3 時才畫出對應圖示。
- `sub_168F8:0x16925..0x16940` 將矩形設為 3 byte-columns×21 scanlines，即 24×21；
  `0x16975..0x16978` 把圖號交給共用 loader `sub_10F9C`，再經 LZW、二階 RLE、
  四 EGA planes 與 direct blit。
- 固定 ZIP 只附 `AWD1PICS`；consumer 的角色槽 0..4 會建立 `AWD1..AWD5` 檔名。
  本切片只證實 bundled `AWD1PICS` 內容，不宣稱其餘四檔與它 byte-identical。

### 格式、視覺與結論

24 個 payload 均精確展開為 `24×21=504` 個 4-bit 色彩索引，無獨立 mask，故索引 0
也是色彩而不得自動轉透明。8×3 接觸表目視為正向的勳章、獎盃、盾牌、戒指與
紋章圖示，無鏡像、旋轉、plane 錯排或裁切。中文手冊第 41 頁與 Apple II 參考卡另證實
`Medal` 命令會顯示角色完成任務贏得的所有勳章。因此像素契約為 `已證實`，
「角色任務勳章圖示」為具獨立文件交叉支持的 `強推論`。

兩次全新 IDA DB 的 safe／private JSON 逐 byte 相同，SHA-256 為
`5684459b…df8`、`445767bb…af2`；兩輪 24 張 PNG、接觸表與視覺摘要也逐 byte 相同，
摘要與接觸表 SHA-256 為 `8c9ed5fe…b5fe`、`b11f2e05…14d3`。SPEC-002 維持 DRAFT。

## RE-021：SHLDPICS.0 四組角色盾牌

### 名稱分流與 consumer

- 固定 `KOLTOWN-unpacked.EXE` SHA-256 `01f6f9a9…d1d2`；IDA Pro 9.4，位址空間為
  reconstructed unpacked MZ linear EA。
- 無副檔名 `SHLDPICS`（12,160 bytes）只走 `sub_13D9A`／`sub_14DB1` 的固定角色記錄表
  讀寫；它與有 20-byte index header 的 `SHLDPICS.0` 是兩種格式，不得互相代替。
- 圖片基名 `shld` 只有四字元，因 IDA `Strings()` 預設最短長度而曾漏列。它在
  DGROUP EA `0x2e4de`、offset `0x060e`；真正 operand consumer 是
  `sub_18F3A:0x1929e mov ax,60Eh`。raw word 另兩個命中只是遠呼叫位址 bytes 巧合。
- `sub_18F3A:0x192b6..0x192c5` 將盾牌型別 `i` 映為 `[2*i,2*i+1]`；
  `sub_16FA6` 分別載入彩圖與 mask，最後在 `0x17087` 呼叫 `sub_1BD17` 合成。

### 幾何、遮罩與視覺

DGROUP `0x2e30a` 的前四組 byte-column／scanline 配對為 `(5,29)`、`(7,45)`、
`(6,63)`、`(6,61)`，即 40×29、56×45、48×63、48×61。偶數 payload 的二階 RLE
均精確展開為對應 4-bit EGA pixels；奇數 payload 則是 MSB-first 1-bit AND mask，
有效長度後各多一 byte。

`sub_1BD17` 的 `(destination AND mask) OR color` 證實 mask bit 1 保留背景／透明，
bit 0 清除後覆寫／不透明；PNG alpha 必須是 `1-mask` 而不是直接複製 mask。
四張 RGBA PNG 目視為兩張圓盾與兩張徽章形盾，邊界連續，無鏡像、旋轉、plane 錯排或裁切。
「角色盾牌圖」與像素契約為 `已證實`。

兩次全新 IDA DB 的 safe／private JSON 逐 byte 相同，SHA-256 為
`bfd58326…34fe`、`739147f4…6bcd`；兩輪四張 PNG、接觸表與摘要也逐 byte 相同，
路徑無關的最終摘要與接觸表 SHA-256 為 `13dd97ae…a6ef`、`079a90ad…0da9`。
早期摘要因寫入暫存 basename 而無法跨路徑重生，已作廢。SPEC-002 維持 DRAFT。

### 連帶勘誤：MONPICS／PERPICS PNG alpha

SHLDPICS 的同一 `sub_1BD17` consumer 證據顯示，MONPICS／PERPICS 早期探針的
`unpack_mask` 極性顫倒：它把 bit 1 當不透明，實際上 bit 1 是保留背景／透明。黑底
接觸表曾掩蓋不透明黑矩形，因此舊 PNG 與舊視覺摘要作廢。

兩探針已改為 `opaque=1-mask`，並用 8×8 棋盤背景重生 32 張怪物與六張人物。
輪廓正確露出棋盤，且兩輪全部 PNG、接觸表與摘要逐 byte 相同。MONPICS 摘要／接觸表
SHA-256 為 `7a5a5258…3b29`／`934f1eb3…f2b5`；PERPICS 為
`d6d87f46…9fc5`／`b1a90a2f…9ff8`。訂正不改變原始尺寸與配對結論，但取代所有舊 alpha 產物。

## RE-022：HANDPICS.0 十二組手部 sprite

### selector 與幾何

- 固定 `KOLTOWN-unpacked.EXE` SHA-256 `01f6f9a9…d1d2`；IDA Pro 9.4，位址空間為
  reconstructed unpacked MZ linear EA。
- `hand\0` 位於 DGROUP EA `0x2e4e3`、offset `0x0613`；`sub_18F3A:0x19493`與
  `0x19556` 以它建立 archive 檔名。
- `0x1941d..0x19422` 將 renderer class 乘 2，選擇同類別的兩個手部位置組；
  `0x194ab..0x194ba` 與 `0x1956e..0x1957d` 再各以 `2*group` 與 `2*group+1`
  載入彩圖、AND-mask。六個 renderer class 因此完整對應 archive 的 12 組／24 筆。
- DGROUP EA `0x2e492` 的 24-byte 表依序給出 12 組 byte-column／scanline。尺寸為
  class 0／1 各兩張 16×8，class 2 兩張 16×6，class 3 兩張 24×8，
  class 4 兩張 24×7，class 5 兩張 16×8。

### 像素、alpha 與結論

24 個 payload 全部依尺寸表精確展開；每組偶數索引為 4-bit EGA 彩圖，奇數索引為
MSB-first 1-bit AND-mask，且尾端多一 byte。`sub_16FA6`→`sub_1BD17` 證實
bit 1 保留背景／透明，PNG 使用 `alpha=1-mask`。

6×2 棋盤接觸表目視為六種角色外觀的成對手部 sprite，每列兩個相對位置的輪廓
正確露出棋盤，無旋轉、pair-order、plane 或裁切錯誤。但「第一／第二位置」不直接
宣稱為角色解剖學左／右手。格式、尺寸、配對、alpha 與手部身分為 `已證實`。

兩次全新 IDA DB 的 safe／private JSON 逐 byte 相同，SHA-256 為
`8067fa1f…d88b`、`ddd7637a…ce18`；兩輪 12 張 PNG、接觸表與摘要也逐 byte 相同，
摘要／接觸表 SHA-256 為 `a180983f…1b03`、`6ed86cb0…75b2`。SPEC-002 維持 DRAFT。

## RE-023：WEAPPICS.0 全 28 組角色武器 sprite

- 固定 `KOLTOWN-unpacked.EXE` SHA-256 `01f6f9a9…d1d2`；IDA Pro 9.4、重建 unpacked MZ
  linear EA。第一版探針把 `0x17ea` 猜成 `weap`，實際 bytes 是 `%s%s\0`，因此失敗即關閉
  且未產生摘要；回查指令後修正為 DGROUP `0x0609` 的 `weap\0` token 加 active renderer
  suffix，保留這項勘誤而不把舊假設藏起來。
- `sub_18F3A:0x19303..0x19415` 由角色裝備欄位算出 family、variant 與偶數 selector；
  六值基表為 `[0,10,14,28,38,42]`，family 5 的 variant 2／3 另有交換。這些名稱只作
  導覽；遊戲內武器分類名稱與各 family 合法 variant 範圍未由本切片宣稱。
- 56 筆完整配成 `[selector,selector+1]` 的 28 組彩圖／AND-mask。DGROUP `0x0402`
  幾何表逐組固定 48–192×5–63 pixels；二階 RLE 彩圖、MSB-first mask 與一-byte 非像素尾端
  全部吻合。六個 renderer class 的 28 組相對位置表亦收進安全摘要。
- 28 張 RGBA PNG 依 `sub_1BD17` 使用 `alpha=1-mask`；4×7 棋盤接觸表顯示弓、刃器、斧、
  長柄武器、錘與連枷，透明輪廓連續，未見旋轉、pair-order、plane-order 或裁切錯誤。
- 兩個獨立全新 IDA DB 的 safe／private JSON 均逐 byte 相同，SHA-256 分別為
  `ea84a195…4831`、`fa282fe0…17f9`；兩輪 28 張 PNG、接觸表與視覺摘要也逐 byte 相同，
  摘要／接觸表 SHA-256 為 `f3f48278…f9fb`／`9af11e5a…7346`。
- 新增可重生 IDA／PNG 探針與安全摘要；SPEC-002 只新增此窄分支，仍為 DRAFT，未接
  production importer 或 Go／Ebitengine runtime。

## RE-024：HEADPICS／TORPICS／LEGSPICS 全 162 組角色分層 sprite

- 固定 `KOLTOWN-unpacked.EXE` SHA-256 `01f6f9a9…d1d2`；IDA Pro 9.4、重建 unpacked MZ
  linear EA。`sub_18F3A:0x1903a..0x19164` 以 component 2→1→0 處理 legs／tor／head。
- 初版探針由 archive 名稱猜 `0x17de` 是 `%spics`，實際 bytes 為 `%s%s\0`，所以
  fail-closed 且未產生摘要。最終證據固定 DGROUP `0x05fa` 的
  `head\0tor\0\0legs\0` token 表、`%s%s` 與 active renderer suffix 的組合資料流。
- 每部件由角色存在欄位、`variant=byte[0x10e+16*component]&0x0f` 與
  `group=9*renderer_class+variant` 選 `[2*group,2*group+1]`。三 archive 各 54 組／108 筆；
  0..53 table slots 對應六類×九格，但合法存檔 variant 是否只取 0..8 仍未證實。
- DGROUP `0x017a`／`0x02be` 提供 162 組寬高／位置。HEAD 尺寸 24–56×8–52、TOR
  56–88×28–71、LEGS 48–56×13–84；324 筆彩圖、mask 與尾 byte 全部吻合。
- 162 張 RGBA PNG 使用 `alpha=1-mask`。三份 6×9 棋盤接觸表呈現協調的髮型／頭盔、
  衣甲／軀幹與褲裙／腿甲；分離片段保留合理透明間隙，未見旋轉、pair-order、
  plane-order 或裁切錯誤。
- 兩個最終全新 IDA DB 的 safe／private JSON 逐 byte 相同，SHA-256 分別為
  `87151ef1…1b1b`、`20a82ec0…c932`；兩輪 165 個 PNG 與視覺摘要也逐 byte 相同。
  視覺摘要／HEAD／TOR／LEGS 接觸表 SHA-256 分別為 `d01b16e1…f3ba`、
  `3a4bd8a0…92a3`、`3dc7994e…58bc`、`fc0c8382…d53e`。
- 新增可重生 IDA／PNG 探針與安全摘要；SPEC-002 維持 DRAFT，未接 production importer。

## RE-025：KOLPICS.0 混合 archive 與 raw-planar 勘誤

- 固定輸入是 `KOLTOWN-unpacked.EXE` SHA-256 `01f6f9a9…d1d2`，IDA Pro 9.4、重建
  unpacked MZ linear EA。先檢查同名 `KOL.EXE`，已證實它只是顯示模式偵測／launcher，
  不是 KOLPICS consumer；此排除結論保留，避免日後因名稱相同重走錯路。
- startup、`sub_1103F` 與 `sub_1E3A8` 完整覆蓋 active indices
  `[0,1,2,4,5,8,12,13]`；`[3,6,7,9,10,11]` 解碼後都只有一 byte，且沒有 consumer，
  分類為 placeholder、不輸出 PNG。
- 索引 1／2／4／5／13 的 caller 矩形分別是 320×200、296×32、288×155、288×77、
  288×78，二階 RLE 像素數完全吻合，為 `已證實`。
- `sub_19B29:0x19b41..0x19ba9` 每次從 source stride 256 的前 128 bytes 取四個 32-byte
  planes，MSB-first 組成 256 個 4-bit chunky pixels。索引 8／12 的下游
  `0x1eafe..0x1eb06` 以 `y<<6+x` 存取，因此 64 欄為 `已證實`；160 列只由 10,241-byte
  有效長度與目視推得，仍是 `強推論`。索引 0 的 256×5 也只列為 `強推論`。
- 初版曾把每 128 bytes 當相鄰一列而輸出 256×80，接觸表呈明顯交錯雜訊；這項目視反證
  促使回查 in-place source stride 與下游 64 欄 consumer。舊幾何已作廢，不得當證據。
- 兩份全新 IDA DB 的安全／私有 JSON 逐 byte 一致，SHA-256 為 `af3fe195…9e2`／
  `25193b3d…58d`；兩輪 PNG 與摘要亦逐 byte 一致。安全摘要見
  `ida-fingerprints/KOLTOWN-kolpics-summary.json`，視覺摘要見
  `kolpics-ega-visual-probe.json`。SPEC-002 維持 DRAFT。

## RE-026：KOLMPICS.0 全 83 筆

- 固定 `KOLTOWN-unpacked.EXE` SHA-256 `01f6f9a9…d1d2`、IDA Pro 9.4、重建 unpacked MZ
  linear EA。startup 以 `kolm%s.0` 預載 archive；`word_39820` 的直接 data refs 只進
  `sub_1103F`／`sub_11262` 與既有圖號 28 的 `sub_14047`，排除其他直接 consumer。
- router 證實 KOLMPICS 候選 request 集合為 0..28、31、36..70、74..82；29／30／
  32..35／71..73／100 轉交 KOLPICS 或 MISCPICS。archive 的 12 個一-byte payload
  `[1,29,30,32,33,34,35,70,71,72,73,82]` 分類為非圖片 placeholder。
- 圖號 0／2 依 caller 矩形與二階 RLE 精確得到 320×200／296×32；圖號 28 維持
  56×57 AND-mask、bit 1 透明。其餘 68 筆全部精確得到 480 pixels，並與兩個固定
  24×20 helper 契約吻合；`sub_27E20` 繼承 caller 幾何，因此相關個別圖號仍標強推論。
- 68 圖示接觸表呈現連續的手勢、武器、狀態符號、人物與方向箭頭，未見 RLE、plane-order、
  旋轉或裁切錯誤。這份目視支持共同 24×20 分組，但不取代動態 caller 證據。
- 兩個全新 IDA DB 的 safe／private JSON 逐 byte 相同，SHA-256 為 `79fceaaf…e5ba`／
  `c39152e8…71d2`；兩輪 PNG／摘要亦逐 byte 相同。安全摘要見
  `ida-fingerprints/KOLTOWN-kolmpics-routes-summary.json`，視覺摘要見
  `kolmpics-all-ega-visual-probe.json`。SPEC-002 維持 DRAFT，未接 production importer。

## RE-027：固定角色圖片記錄的 40×38 EGA 像素契約

- 固定 `KOLBOOK.EXE` SHA-256 `2cada028…e5832`；IDA Pro 9.4、loaded-MZ linear EA。
  KOLBOOK `sub_1293E` 先以 `rep movsw` 複製 `0x17c` words 的單筆記錄到暫存 segment，
  再將同一 segment 分別交給原尺寸與 4 倍顯示 wrapper。
- 原尺寸 EGA consumer `sub_15AEC:0x15aec..0x15b6e` 設 `CH=0x26` 列、每列
  `CL=0x14` bytes；每次先將 source byte 右移四次取 high nibble，再使用原 byte 取 low
  nibble。故單筆為 `38×20×2 = 1520` pixels，即 40×38、high-nibble-first 4-bit EGA，
  恰好耗盡 760 bytes。
- 4 倍顯示 consumer `sub_15B6E:0x15b6e..0x15c14` 使用同一 38×20 source loop，並將
  每個 nibble 擴展到四條 scanline，提供同程式內的獨立放大路徑交叉驗證。
- 兩份全新 IDA DB 的 safe／private JSON 逐 byte 相同，SHA-256 分別為
  `db71511e…b316`／`8bcbfc6e…815a`。三個來源各 16 筆皆機械解成 40×38 PNG；48 張
  ignored PNG 與接觸表已檢查，接觸表可見有效角色合成圖，也有空白或雜訊槽。
- 視覺摘要／接觸表 SHA-256 為 `7eede045…bb55`／`fd552865…37d1`。像素格式為
  `已證實`；逐槽角色、盾牌或坐騎語意及未使用槽狀態仍為 `未知`，不由目視自動命名。
  SPEC-002 仍為 DRAFT，未建立 production importer 或 Go／Ebitengine runtime。

## RE-028：CHARPICS.0 全 80 張角色模板

- 固定 `KOLBOOK.EXE` SHA-256 `2cada028…e5832`；IDA Pro 9.4、loaded-MZ linear EA。
  `sub_11820` 載入 `CHARPICS.0` 後，以 `sub_13D7D` 將選定圖號解碼到
  `word_20C2A+0x400`，再立即交給 `sub_15335` 顯示。
- `sub_13D7D:0x13d7d..0x13e25` 以 `20+2*image_index` 取得 offset，呼叫
  `sub_139A8` 解碼。固定 archive 恰有 80 筆，全部機械解碼為 761 bytes；RE-027 的
  40×38 consumer 只消費前 760 bytes，最後一 byte 全為 `0x00`，分類為非像素尾端。
- 80 張 ignored PNG 全部含 9–15 種 EGA 色彩；10×8 接觸表顯示方向一致的完整人物、
  武器、盾牌、服裝與坐騎組合，未見 nibble、列寬、旋轉或裁切錯誤。此目視支持「完整角色
  模板」分類，但不證實逐張職業、裝備或姿勢名稱。
- 兩份全新 IDA DB 的 safe／private JSON 逐 byte 相同，SHA-256 為
  `b4877736…ff30`／`18d44d22…f74b`；兩輪 80 張 PNG、接觸表與視覺摘要亦逐 byte 相同。
  視覺摘要／接觸表 SHA-256 為 `0bcb3709…7575`／`cd0a65db…a5a4`。
- 新增可重生 IDA／PNG 探針與安全摘要；SPEC-002 仍為 DRAFT，未接 production importer。

## RE-029：TWN0..7PICS 全 243 筆城鎮圖像

- 固定 `KOLTOWN-unpacked.EXE` SHA-256 `01f6f9a9…d1d2`；IDA Pro 9.4、重建
  unpacked MZ linear EA。安全探針保留原函式名、EA、operand 與 caller；完整指令只存
  本機 ignored private JSON。
- `sub_11302:0x11302..0x11390` 證實一般城鎮圖矩形：目前城鎮 selector 為 0 或圖號為
  奇數時使用 192×96；非零城鎮的偶數圖號使用 88×64。`sub_14047:0x14047..0x14189`
  另證實非零城鎮圖號 0 是 56×57 彩圖，與 `KOLMPICS.0` 圖號 28 的 AND-mask 依
  `(destination AND mask) OR color` 合成。`sub_15920` 證實 `twn%d%s` 檔名路由；`.1/.2`
  延續卷仍沿用 RE-008 已證實的 `sub_1A4FE` 分卷契約。
- 固定八包共 243 筆：TWN0 的 25 筆全部精確展開為 192×96；TWN1..7 的圖號 0 都是
  56×57，圖號 1 都是單一 byte 的非圖片 placeholder，偶數圖號 2 起都是 88×64，奇數
  圖號 3 起都是 192×96。故輸出 236 張 PNG，七筆 placeholder 明列排除。
- 三份接觸表人工抽查涵蓋 TWN0、TWN1、TWN7：TWN0 為連續場景；後兩包呈交錯人像、
  建築與場景，方向、色盤、透明輪廓及裁切一致。外觀只作視覺驗證，不據此命名 NPC、
  地點或劇情用途。
- 兩個全新 IDA DB 的 safe／private JSON 逐 byte 相同，SHA-256 為
  `123cf073…ca52`／`76b2f51d…f360`。兩輪 236 張個別 PNG、八張接觸表與摘要亦逐 byte
  相同；視覺摘要 SHA-256 為 `13a3b6d8…dce3`。安全摘要見
  `ida-fingerprints/KOLTOWN-twn-archives-summary.json`，視覺摘要見
  `twn-archives-ega-visual-probe.json`。
- TWN 的 EGA payload、幾何、遮罩與排除項已關閉；SPEC-002 仍為 DRAFT，因首版顯示
  theme 範圍尚待使用者決定，且尚未建立正式、原子化的全包抽取器。

## RE-030：KOLPICS raw-planar extraction geometry 勘誤

- 固定 `KOLTOWN-unpacked.EXE` SHA-256 `01f6f9a9…d1d2`；IDA Pro 9.4、重建
  unpacked MZ linear EA。這一節追加勘誤，不重寫 RE-025 當時的保守結論。
- `sub_19B29:0x19b41..0x19ba9` 每輪從 256-byte source stride 的前 128 bytes 讀四個
  32-byte planes，寫出 256 個 chunky color indices，並以 output offset 與 caller endpoint
  比較決定下一輪。圖號 0 caller 的 endpoint 是 `0x500`，因此正好是五個 converter block；
  其無損資料 PNG 形狀固定為 256×5。這是 renderer data serialization，不是螢幕矩形。
- 圖號 8／12 各有 10,241 decoded bytes：40 個完整 256-byte stride 加一個共同 `0x00`
  非像素尾 byte，故來源恰產生 10,240 indices。下游 `0x1eafe..0x1eb06` 以
  `y<<6+x` 存取，固定 64 欄；完整來源 grid 因此是 64×160。這只宣稱來源資料形狀，
  不宣稱單次玩家路徑會觸及每一格。
- 兩份全新 IDA DB 的 safe／private JSON 逐 byte 相同，SHA-256 為
  `a8ee8476…e63d`／`c6538475…45a5`。兩輪八張 PNG、接觸表與 v2 視覺摘要亦逐 byte相同；
  摘要／接觸表 SHA-256 為 `82281d7a…8f67`／`d6f3a288…524e`。接觸表與舊正確排列完全
  相同，未見 serialization 或 plane-order 退化。
- RE-025 的「160 列與圖號 0 幾何仍為強推論」現訂正為：original display geometry
  不適用；production extraction geometry 為已證實的 renderer-data PNG。六筆 placeholder
  仍排除，KOLPICS 全包不再有 `excluded_unknown`。SPEC-002 尚因 KOLMPICS 與 theme 決策
  維持 DRAFT。

## RE-031：KOLMPICS 68 筆圖示的 canonical extraction shape

- 固定 `KOLTOWN-unpacked.EXE` SHA-256 `01f6f9a9…d1d2`；IDA Pro 9.4、重建
  unpacked MZ linear EA。`sub_11722` 以三個 byte-columns×20 scanlines、`sub_23638`
  以 `x+3`／`y+20` 建立兩條獨立 24×20 consumer 契約。
- 排除圖號 0／2、圖號 28 AND-mask 與 12 筆 placeholder 後，其餘 68 筆全部經相同二階
  RLE 精確得到 480 個 4-bit indices。完整 archive-order 接觸表在 24×20 下呈現連續的
  手勢、武器、狀態、人物與方向圖示，沒有 row-width、plane-order、旋轉或裁切異常。
- 三項證據共同證實 68 筆的 canonical 24×20 lossless extraction shape。這不等於每個
  dynamic caller 都使用相同螢幕座標或 clipping rectangle；`sub_27E20` 的 caller-specific
  display geometry 仍未由本切片宣稱，不能拿 extraction PNG 尺寸冒充畫面 parity。
- 兩份全新 IDA DB 的 safe／private JSON 逐 byte 相同，SHA-256 為
  `93a4a3be…f6ef`／`cf44a187…a160`。兩輪 73 個 PNG 與 v2 摘要逐 byte 相同；摘要／接觸表
  SHA-256 為 `2647e6a6…572e`／`2f335771…15a`。
- KOLMPICS 全 83 筆現為 71 筆已證實來源與 12 筆 `excluded_non_image`，不再有
  `excluded_unknown`。完整 EGA extraction set 的 pending 因此歸零；SPEC-002 仍等待
  顯示 theme 決策與 production extractor 設計，未接 Go runtime。

## RE-032：TITLE PC Speaker cue 與 TANDYPIN 排除

- 輸入：`TITLE.EXE` SHA-256 `8a2879d924d9a9cb01e000bd548c348022c0f922288565015f7560ab8fc6fad6`；
  `TANDYPIN.EXE` SHA-256 `036c39f330a4fe09bc2729756816b869f1154515bf4befba190e767d4e3cdce3`。
- 工具／位址空間：IDA Pro 9.4；DOS MZ 載入後的 IDA linear effective address。安全摘要為
  `ida-fingerprints/TITLE-speaker-summary.json` 與 `TANDYPIN-residency-summary.json`。
- **已證實**：TITLE `sub_10F33` 啟用 PC Speaker、`sub_10F48` 關閉 speaker、`sub_10F5D`
  將除數寫入 PIT channel 2。`sub_10F75` 執行兩段音爆，每段 100 次除數更新；
  `sub_11953` 呼叫 `_rand` 並回傳 `rand() % N + 1`，`sub_11904` 為忙等延遲。
- **已證實**：`TANDYPIN.EXE` 入口執行 `INT 21h`、`AH=31h`，以 `DX=0x0401` terminate-and-
  stay-resident；入口沒有 speaker／PIT I/O，因此排除為獨立音訊素材或音效播放器。
- **限制**：`title-random-tone-burst` 只是導覽標籤；不宣稱原版語意名稱。依硬體時序停止線，
  不追逐週期 PIT／busy-wait parity。其餘 executable 尚未完成 cue 母體掃描。
- 可重生性：TITLE 與 TANDYPIN 各以兩個全新 IDA DB 執行，兩份 safe JSON 都逐 byte 相同。

## RE-033：全 executable 音訊 I/O 母體與正常流程 WAV oracle

- 六個 executable 均以兩個全新 IDA DB 窮舉 IDA-defined code 的 x86 `IN`／`OUT`。
  KOL／KOLBOOK／KOLTOWN-unpacked／MAKEMODE／TANDYPIN／TITLE 的 I/O 指令數依序為
  6／43／54／0／0／12，只有 TITLE 六個 instruction 命中 `0x61`／`0x42` 音訊埠。
- **已證實**：KOLBOOK 四個、KOLTOWN 兩個保守未解析的 `DX` I/O 點都有原始 EGA
  graph-register 註記，且位於 RE-027 等既有圖片 renderer 垂直鏈，排除為音訊。
- **已證實**：TITLE cue 八個 caller 位於 `_main`、`sub_10AF0`、`sub_10C86`，全都緊接
  `sub_11133` 圖片 blit；單次 cue 路徑隨後進入 `_kbhit`。這是正常 TITLE presentation flow。
- DOSBox-X 2026.06.02 依官方 `DX-CAPTURE /A /-D` 契約取得正常流程 WAV：48 kHz stereo
  PCM、38.229333 秒、7,340,076 bytes、peak -10.317424 dB，SHA-256
  `f2c5191545b3bae1f066c9328db184c9406541941c8a008426d95a8f2260936b`。四段非靜音窗見
  `title-audio-oracle.json`。
- **限制**：機械擷取證實非靜音輸出，不等於人耳驗收；DOSBox-X timing 不冒充原硬體
  wall-clock parity。WAV 為本機 ignored oracle，不加入 Git。

## RE-034：角色建立手冊契約與 CHARDATA 路由

- 手冊實體頁 4–5、27–31 與 Apple II 參考卡實體頁 2 固定角色建立順序、四種族、性別限制、
  不限次 reroll、圖像接受、16 名角色儲存上限與六人隊伍上限。
- 固定 ZIP 的 `CHARDATA` 是 12,288 bytes＝16×768；`CHARPICS` 是 12,160 bytes＝16×760。
  這與手冊 16 名上限交叉吻合，但不證實 record 內欄位。
- **已證實**：KOLBOOK loaded MZ 的 `chardata` 位於 EA `0x1945a`、DGROUP offset `0x021a`；
  `sub_134C2` 以 `arg_0<<4` 選 16-byte filename entry。五個立即 `arg_0=0` caller 位於
  `_main`、`sub_11820`、`sub_1293E`、`sub_135DB`。
- 兩個全新 IDA DB 的 safe JSON 逐 byte 相同，SHA-256 `e71a6ca3…ec5d`。
- **限制**：職業表數字是手冊標示的平均值，不能當亂數上下界。RNG、初始技能／物品 writer、
  768-byte 欄位與保存 transaction 仍未知；SPEC-005 維持 DRAFT。

## RE-035：KOLBOOK 職業屬性亂數與衍生公式

- 固定 `KOLBOOK.EXE` SHA-256 `2cada028…e5832`；IDA Pro 9.4 loaded-MZ linear EA。
  `_main:0x1001e..0x1015b` 以 BIOS `INT 1Ah` 的低 tick word 為一般 seed；顯示模式值 7
  分支改傳 16。`_rand` 唯一 caller `sub_14BE4` 已證實回傳 `rand()%N+1`。
- 本節初次把兩個 `[bx+7772h]` load 誤讀為同一 record offset，因而寫成骰式 byte 同時
  是基值。後續回查前一指令 `0x11cb6 add bx,8` 已否定該結論：offset 0..6 是骰式，
  offset 8..14 才是獨立內部基值。形成原因與訂正保留於 RE-036，不把舊誤判藏起來。
- EA `0x1a47b`、`0x1a47c`、`0x1a47d` 分別是力量／智力、力量／健康、體型／健康的
  無號整數平均，全部向下取整。欄位語意由手冊順序與公式交叉分級，不以改名代替證據。
- 兩個全新 IDA DB 的 safe／private JSON 逐 byte 相同，SHA-256 為
  當輪 `f8ff1103…187b`／`9575adcf…d7f`；此版本現由 RE-036 的修正版摘要取代。完整
  指令及 `.i64` 不進版控；本輪比對完成後已清除，可由固定探針與輸入重生。
- **限制（當時）**：尚未關閉 35 個職業 enum 與 16-byte 記錄逐項對應，也未證實 DOS library
  `_rand` 的完整序列；SPEC-005 維持 DRAFT，不進 production implementation。

## RE-036：職業記錄、名稱 selector 與屬性顯示量尺

- `BOOKDATA` 項目 2 固定為 424-byte 壓縮流；LZW 解成 625 bytes、SHA-256
  `848ad877…b321`，結構是 39×16-byte 記錄加一個零尾 byte。每筆 offset 0..6 是七個
  骰式 `D`，8..14 是七個內部基值 `B`，7／15 固定為零。內部公式訂正為
  `B + Σ roll(dice[D>>4])`，次數 `D&0x0f`。
- `sub_12677:0x126b3..0x126c4` 對十項內部屬性顯示
  `floor(value×100/150)`；因此手冊的 0–100 平均表不能直接與 raw byte 比較。
- `sub_14101` 以 CR 遍歷 `BOOKDATA` 文字項目；行 14..19 固定 HUMAN／ELVEN／DWARVEN／
  KELDEN 與 MALE／FEMALE enum，行 21..53 固定 33 個 menu names。`sub_11820` 的 selector
  將它們映到 12＋4＋6＋6＋8＋3＝39 筆記錄；男女精靈共用名稱而使用不同記錄。
- 矮人記錄 `[28..31]` 與 `[32..35]` 成對逐 byte 相同，對應手冊把八個 menu names 合併
  為四列共同數值；故「35 個手冊列」與「39 個 executable 記錄」不再互相矛盾。
- 最終兩個全新 IDA DB 的 safe／private JSON 逐 byte 相同，SHA-256 為
  `e3309787…1116`／`a6e07f2a…8401`；兩輪 archive safe／private 為
  `aaa112ef…cb2d`／`7d13f6ea…9b36`。private raw records 與 `.i64` 不進版控。
- **限制**：本輪尚未關閉初始技能／物品 writer、768-byte 存檔欄位與 DOS `_rand` 完整
  序列；SPEC-005 維持 DRAFT，不授權 production implementation。

## RE-037：角色 writer、起始武器與三檔保存順序

- 固定 `KOLBOOK.EXE` SHA-256 `2cada028…e5832`；IDA Pro 9.4 loaded-MZ linear EA。
  `sub_11820` 清空 768-byte CHARDATA slot，寫入名字、selector、職業、七項屬性、種族、
  起始金冠、武器模板與武器技能；同槽另寫 760-byte CHARPICS 與 SHLDPICS。
- EA `0x1940c` 的 39×2-byte 金冠表及 EA `0x19348` 的 39×5-byte 武器／技能 metadata，
  配合 BOOKDATA 項目 3 的 14×16-byte 武器模板，全部 39 筆均與中文手冊職業表一致。
  項目 4 則提供 760-byte 初始盾牌模板。
- 三份工作區依序保存為 `chardata` 0x3000 bytes、`charpics` 0x2f80 bytes、`shldpics`
  0x2f80 bytes。這只證實呼叫順序，不宣稱原版具跨檔案 transaction 或 rollback。
- `region%d.dat` 每筆 48 bytes、最多五筆；固定 ZIP 只有 REGION0。這五筆是**擴充地區**，
  由另外發行的地區磁片透過原版內建的 REGION INSTALLER 裝入；Origin 沒有發行過擴充，
  所以 `region1`…`region4` 開不到是原版的正常狀態。機制、位元組對位與原版訊息文字見
  [地區擴充片](20260911-region-installer.md)。固定 source→record offset 路由已收入
  安全摘要，所有 region 欄位語意仍標未知。
- 最終兩個全新 IDA DB 的 safe／private JSON 逐 byte 相同，SHA-256 為
  `39beef72…b178`／`099e0d2b…9f73`；archive safe／private 為
  `ae711e3b…2176`／`f42fbbf1…97bc`。完整函式、operand 掃描及 `.i64` 不進版控。
- **限制**：只關閉起始金冠、武器與武器技能，不能推廣成全部一般技能／物品。最小 writer
  offset 已建立，其他欄位 reader、圖像 selector、UI 邊界與失敗路徑仍未知；SPEC-005
  維持 DRAFT，不授權 production implementation。

## RE-038：writer coverage 與 KOLTOWN 最小 reader

- 固定 `KOLBOOK.EXE` SHA-256 `2cada028…e5832` 與 unpacked KOLTOWN derivative
  `01f6f9…d1d2`；兩者皆使用 IDA Pro 9.4 linear EA，從全新一次性 DB 匯出。
- **勘誤**：RE-037 將 CHARDATA `0x4a..0x51` 暫稱主要武器輔助區塊；回查 source
  `BOOKDATA` item 3 與完整 copy loop，證實它是主要武器模板 bytes 0..7，`0x52` 是同模板
  byte 13。舊稱不再作語意依據。
- writer coverage 固定 `0x28=(race+1)*16`、`0x29=floor(sum(meta[1:5])/200)` 與
  `0x7f=3` 等先前漏列的直接寫入。由於 slot 先完整清零，`sub_11820` 其後全部直接寫入均
  落在欄位表或 REGION route；沒有其他職業衍生起始技能／物品 writer。
- KOLTOWN `sub_147DD` 讀 16-byte 名字，`sub_14DB1` 讀 race／profession eligibility，
  `sub_14CCF` 讀 little-endian gold，`sub_18F3A` 讀主要武器模板並路由 renderer。這是角色
  建立所需最小 reader 交叉查核，不是完整 768-byte schema。
- KOLBOOK safe／private 兩輪 SHA-256 為 `2884a1ae…c129`／`6c00db3a…fdb6`；KOLTOWN
  safe／private 為 `16f8b24d…67ba`／`dcfa8c59…18e1`，各自逐 byte 相同。
- **限制**：武器技能仍由 writer＋手冊交叉證實，本切片不替其他一般技能命名；REGION
  欄位、正常 UI 邊界、圖像 selector 與失敗 rollback 仍未知。SPEC-005 保持 DRAFT。

## RE-039：KOLBOOK 角色建立 UI 返回與滿槽邊界

- 固定 `KOLBOOK.EXE` SHA-256 `2cada028…e5832`；IDA Pro 9.4 loaded-MZ linear EA，所有
  附加語意均保留原始 `sub_11820`、全域名稱、EA、instruction bytes 與控制流目的地。
- 名字 helper 容量為 `0x10` bytes；空第一 byte 且未取消會回到名字輸入，取消則離開建立。
  種族取消回名字、secondary 取消回種族；職業依 selector 回 secondary 或種族；屬性選項
  0 回完整擲骰起點，取消回職業。
- 肖像接受左／上／右／下，selector 在 `0..79` 循環；Return 接受，取消回 commit 前流程。
  slot scan 以 `0x300` stride 走到 `0x3000`，全 16 槽非空時於 `0x12061` 退出，早於
  `0x12064` 的記錄清零與後續 writes。
- 兩個全新 IDA DB 的 safe／private JSON 逐 byte 相同，SHA-256 為
  `9ecd4b76…aa82`／`ef84a41e…50c`。private 完整函式與 `.i64` 不進版控。
- DOSBox-X 實驗訂正啟動方式：直接 `KOLBOOK.EXE A` 只停在黑畫面；`KOL.EXE` 才是正常
  玩家入口並進入 EGA 開場動畫。尚未走到主選單，因此本節只宣稱靜態控制流已證實，正常
  UI 截圖、重名、16 字元終止呈現、保存失敗 rollback 仍未知；SPEC-005 維持 DRAFT。

## RE-040：正常 DOS 玩家路徑的角色建立 UI oracle

- 輸入為固定 `Knights-of-legend.zip`（SHA-256 `2b455e3c…9f46`），唯讀掛載後於容器
  tmpfs 重建遊戲目錄。容器映像 `rich2-dosbox-dbg:latest`（DOSBox-X 2026.06.02 SDL2），
  機器設定固定 `machine=ega`、`memsize=4`、`core=normal`、`cputype=386`、
  `cycles=fixed 3000`；設定檔 SHA-256 記在每份收據內。
- 擷取器 `tools/dosbox_character_ui_oracle.py` 以 X11 XTEST（`tools/x11_key_inject.py`）
  送鍵，並在畫面靜止到指定秒數後才送下一鍵。先前用 DOSBox-X `AUTOTYPE` 的固定時序
  盲打，同一顆按鍵在不同執行的反應延遲介於 1.5 秒到 11 秒，無法對齊選單層；改成畫面
  驅動之後四個情境全部穩定完成。
- 正常入口鏈已證實：`KOL.EXE` → TITLE 標題序列（循環動畫）→ 任意鍵離開 → KOLBOOK
  書本封面 → 任意鍵 → 目錄頁 → `5` → Character options → 反白條下移一格 →
  `CREATE CHARACTER` → New Character 名字層。
- **名字欄容量 16 個可見字元，輸入第 16 個字元即前進到種族層，不需 Return。**
  連送 17 個小寫字母時第 15 個字元顯示 `abcdefghijklmno`、第 16 個顯示
  `abcdefghijklmnop` 並同時開啟種族選單；第 17 個字元與其後兩次 Backspace 落在種族層
  而無作用。26 個檢查點在兩次全新執行之間只有一張名字層畫面因游標相位不同
  （0.0125%），其餘逐 byte 相同。擷取器送出的是未加 Shift 的小寫字母，畫面與
  `CHARDATA` 中的名字也是小寫，因此不對大小寫保存行為下任何結論。
- **空名按 Return 不前進**，畫面停在名字層，與 `sub_11820` 的「輸入 buffer 首 byte 為零
  時回到同一輸入點」一致。
- 取消目的地：種族→名字、性別→種族、職業→性別、屬性→職業，再往上依序回到性別、
  種族、名字層；回到名字層時名字與右頁摘要欄位皆清空。與 RE-039 的靜態控制流一致。
- `REROLL STATS` 重擲九個顯示值；HUMAN／MALE／BARBARIAN 連續兩次 reroll 的力量為
  88 → 85 → 89、體型 74 → 72 → 73、健康 75 → 75 → 74。
- 四個情境全程未接受屬性或角色圖像，`CHARDATA`、`CHARPICS`、`SHLDPICS` 的前後
  SHA-256 均未變動。
- **角色圖像 selector 恰好循環 80 張**：由 selector 0 向左一次得到的畫面，與由 0
  連續向右 80 次得到的畫面相同；再向右一次回到 selector 0。這在正常玩家路徑上證實
  RE-039 由靜態控制流得到的 `0..79` 循環。
- **接受圖像是保存點**：走完「ACCEPT STATS → 接受圖像」後畫面回到 Character options，
  `CHARDATA` 出現變動。兩輪都只寫入 slot 14，`CHARPICS`／`SHLDPICS` 的 SHA-256 未變
  （本批取 selector 0，其模板與該槽原有內容相同）。逐 offset 差異見
  `docs/verification/asset-parity/chardata-write-run{1,2}.json`；差異清單是「值有變動的
  byte」，不是 writer 覆蓋率。
- 六個情境各執行兩次全新流程並以 `tools/compare_character_ui_runs.py` 比對：
  `blank-name` 10/10、`name-length` 25/26、`escape-layers` 21/28、`reroll` 12/20、
  `accept-and-save` 12/16、`picture-cycle` 10/99 檢查點逐 byte 相同。全部差異都落在三類
  本來就不可能相同的畫面，且差異量已量化——TITLE 循環動畫落點 13.98%、名字欄閃爍
  游標 0.0125%、BIOS tick 播種的屬性數值 0.1%–0.25%。`picture-cycle` 的多數檢查點屬
  第三類，其角色圖像區塊另由 RE-041 的 parity 收據確認兩輪都 80/80 相同。
- **限制**：16 槽全滿的訊息與退出行為只有靜態控制流證據。固定 ZIP 的 `CHARDATA`
  十六槽都非全零，前十四槽有名字，第 15、16 槽名字為空但記錄非零；本批保存落在
  slot 14，支持「以名字首 byte 判斷槽位可用」的假說，但滿槽分支本身未由 UI 證實。
  重名處理、名字欄字元集合與大小寫保存方式仍未知。1,368 個去重畫格與收據已入
  private repo 的 `docs/verification/character-ui/`。

## RE-041：EGA production 抽取器與原版同狀態資產 parity

- `tools/extract_ega_assets.py` 由固定 ZIP（SHA-256 `2b455e3c…9f46`）產出
  `assets/original-derived-png/ega/`：30 個邏輯 archive、752 張 PNG，等於 SPEC-002
  已證實 PNG 單位的全部。輸出先建在暫存目錄、整批驗證後才替換，輸出根目錄被限制在
  `assets/original-derived-png/`。
- 抽取計畫直接取自 `docs/re/*-visual-probe.json` 的逐張紀錄；每張 PNG 都重讀驗證
  （簽章、chunk CRC、IHDR、解壓列數）並與該紀錄的 `png_sha256` 核對，任何一項不符即
  整批失敗。manifest 記錄各 archive 的 probe 檔與其上游 IDA 摘要雜湊。
- 組成方式分六類：direct RLE nibbles、固定 40×38 packed nibbles、彩圖＋AND-mask 配對、
  KOLMPICS 的 rle-color／and-mask／placeholder 混合、TWN 的共享 KOLMPICS 圖號 28 遮罩、
  KOLPICS raw-planar 與 WEATPICS 分層資料。26 筆非圖片 placeholder 明列排除。
- **原版同狀態 parity**：80 張 `CHARPICS` 模板對原版角色圖像選擇畫面，在
  `tools/locate_asset_in_frame.py` 搜出的 blit 座標 (208, 106) 上，兩輪擷取各 80/80
  逐像素相同（差異 0）。`BOOKPICS[0]` 對書本封面畫面 64,000 像素中只有 50 個不同，
  集中在 (160, 100) 起的 8×11 區塊，即原版畫的滑鼠游標。
- **限制**：其餘 29 個 archive 目前只有「與 visual probe 紀錄雜湊相符」這層驗證，
  沒有各自的原版同狀態畫面收據。KOLPICS 的 raw-planar 與 WEATPICS 的遮罩層是 renderer
  資料，不是原版顯示矩形。PCGA／HERC 未納入。

## RE-042：原版內嵌點陣字型

- 書本內文的字模由原版畫面反推：`RACE : HUMAN` 一行的 `HUMAN` 五個字模逐 byte 取出，
  在固定 ZIP 的所有檔案與所有 archive payload 中搜尋，命中 `BOOKDATA.0` 與 `KOLDATA.0`
  的第一個 payload。兩者解壓後為同一份 1,303-byte 區塊，SHA-256 `819e4f82…d318`。
- 該區塊的結構已固定：`0x000`–`0x2e7` 是 93 個 8-byte 字模（8 列），`0x2e8`–`0x515`
  是 93 個 6-byte 字模（6 列），最後 1 個 byte 不屬任何字模。兩套都由 ASCII 32 起算，
  逐 byte 一列點陣、MSB 在左，涵蓋 ASCII 32–124。小字型即書本內文所用者。
- `tools/extract_fonts.py` 產出 `assets/original-derived-png/fonts/`：兩張 RGBA 字模表
  （墨色不透明白、其餘透明）與含逐字模 hex、來源位移、字距的 manifest。
- 大字型已指認的畫面用途是角色圖像層右側的上下箭頭：codepoint 94（`^`）與 95（`_`）
  的字模就是箭頭圖形，逐 byte 命中（RE-046）。
- **限制**：大字型是否另有其他畫面用途尚未盤點。字模表以外的 744 bytes 之前區段沒有
  其他推測。ASCII 125 以上與非 ASCII 沒有字模，中文化必須另行處理。

## RE-043：書本文字版面與原版繪字規則

- `tools/locate_text_in_frame.py` 用抽出的字型在原版畫面上逐位置比對墨點顏色一致性，
  並要求文字框內的非墨點大多不同色（否則單色背景會整片誤命中）。
  `tools/extract_text_layout.py` 以同一機制產出 `docs/re/text-layout.json`，
  每個字串必須唯一命中，否則整批失敗。
- New Character 頁左半頁的靜態版面已固定：標籤全在 x=24；NAME 52、RACE 68、SEX 84、
  CLASS 100（行距 16）；屬性列自 STRENGTH 118 起每 6 px 一列到 BODY PTS. 172。
  冒號不緊接標籤而在固定字元欄：名字／種族／性別／職業列在字元欄 5（x=64），
  屬性列在字元欄 10（x=104）。顏色為 EGA 青（0,170,170），作用中的名字列為
  棕（170,85,0）。標題圖是 `BOOKPICS[10]`，位置 (32,16)，由資產搜尋逐像素命中。
- **原版繪字規則**已由逐像素比對證實：每個字模格先清成白底再畫墨色，但**空白字元
  不清底**——字串內的空白處會保留書頁的黃色斑點。最後一列的實際文字是 `BODY PTS.`。
- remake 依此規則重繪整頁後，與原版空白 New Character 畫面只差 31 個像素，全部落在
  名字欄位置：原版在種族層取消後於該處殘留一個字元（本例為前次名字首字 `t`，
  字模已逐 byte 命中）；成因未確認，remake 也尚未實作名字輸入狀態。
- **限制**：其餘畫面（角色選項、屬性數值、右頁選單）的文字版面尚未量測。中文化的
  字框限制已浮現：原版字模格是 8×6、字距 8，繁體中文字形無法放進同一格，
  版面策略必須另行決策。

## RE-044：TITLE 標題序列的原版畫面時間軸

- 觀察模式（全程不送按鍵）兩輪各擷取 100 秒，得 40／41 個去重畫格；收據與畫格存於
  `docs/verification/title-sequence/`。
- `tools/identify_frame_assets.py` 以抽取資產逐張逐像素比對，9 個畫格與 `BACKPICS`
  的全螢幕素材完全相同：圖號 4、5、6、7、8、9、10、11、12。
- 序列結構已固定：`BACKPICS[6]` 反覆作為段落之間的畫面，其間依序出現
  7、8 →（閃爍段）→ 6 → 9、10 →（閃爍段）→ 6 → 11、12 →（閃爍段，含 4、5）→
  10 → 6，約 86 秒後回到同一畫面重新開始。
- **限制**：閃爍段在少數畫格之間高頻交替，機制未確認，不由外觀推定是重繪、色盤動畫
  或逐段清除。畫格時間戳是主機牆鐘、取樣間隔 0.3 秒，因此時間是觀察值而非原版設計
  時序；逐幀時序對拍需另外固定週期與取樣方式。remake 尚未實作標題序列。

## RE-045：角色建立逐畫面對拍與展開跨頁的貼圖殘影

- remake 以固定腳本 `t e s t RET RET RET RET`（seed 1）重播名字→種族→性別→職業→
  擲屬性，九張畫面對原版 `reroll-run1` 的同狀態畫格。計畫
  `docs/verification/remake-parity/plan-newchar-steps.json`、收據 `newchar-steps.json`，
  9 對全通過，允許差異區以外零像素差。
- 殘餘差異只有四類，每一類都有機械證據：
  1. **頁尾殘影 112 px**（每一張都有）。原版把 `BOOKPICS[2]` 貼到前一個書本畫面之上時，
     左頁底緣有一條未被覆蓋的細帶：y=190 的 x=24–159、(162,192)、(163,197)、(164,197)、
     y=198 的 x=151–169。這 112 個像素**每一個都等於 `BOOKPICS[0]`**；封面與目錄頁在該帶
     內完全相同，因此分辨不出壓在下面的是哪一張。差異是雙向的——有的位置原版紅、素材黑，
     有的相反——所以不是解碼錯誤；`BOOKPICS[2]` 解出 64000 像素且與探針記錄的
     `pixel_sha256` 相符。以 `BOOKPICS[2]` 的黑色像素為條件全畫面檢查，只有 100 個
     透出前一畫面，因此也不是「索引 0 當透明」的整體規則。
  2. **名字輸入游標 8 px**：游標會閃爍，取樣落在哪一相位由畫面靜止的時點決定。
  3. **DOSBox 滑鼠指標 55 px**：remake 沒有這個元素。
  4. **屬性數值欄 163 px**：原版以 BIOS tick 播種，remake 以固定 seed 重播；骰式相同、
     點數不同。標籤與冒號不在允許區內，仍逐像素驗證。
- **標籤高亮規則**由整輪畫面簽章證實（`tools` 逐列統計棕／青像素，`picture-cycle-run1`
  與 `reroll-run1` 一致）：名字／種族／性別／職業層各自只有對應那一列是棕色；
  **擲屬性層十列屬性同時變棕**（frame-082，1668 px 由青轉棕）；**圖像層沒有作用中的列**
  （frame-084 起十四列全青）。
- **限制**：貼圖殘影的成因（貼圖矩形怎麼切）未反組譯確認，只證實「殘留內容等於前一畫面」。
  remake 直接畫 `BOOKPICS[2]`，因此不重現該細帶；要逐像素重現得先反組譯貼圖常式。

## RE-046：角色圖像層的版面與完整流程逐畫面對拍

- remake 以固定腳本 `z e d RET RET RET RET DOWN RET LEFT` 加 81 次 `RIGHT`（seed 1）
  重播完整建立流程並走完 80 張圖像的循環與兩端回繞，92 張畫面對原版
  `picture-cycle-run1` 的同狀態畫格。計畫
  `docs/verification/remake-parity/plan-newchar-pictures.json`、收據
  `newchar-pictures.json`，92 對全通過，允許差異區以外**零像素差**。
- 圖像層的版面由原版畫面機械量得：
  - 右頁上半是五行說明，青色，起點 (176,52)、行距 6：`USE ARROW KEYS` /
    `TO SELECT A` / `CHARACTER` / `PRESS RETURN` / `TO ACCEPT`。
  - 右頁下方是棕色的 `CANCEL   ACCEPT`，起點 (176,166)。
  - 角色圖像放在一個青色雙格外框內：框線在 x=206 與 x=248、y=105／144／152，
    兩格內部填黑。上格內部 41×38，圖像 40×38 貼在 (208,106)，左側留一欄黑。
  - 下格是名牌：角色名以書本內文字型（8×6）白字畫在黑底上，起點 (208,146)，
    不另清字模格。
  - 右側 (264,105) 與 (264,144) 各一個 8×8 字模，分別是大字型的 codepoint 94 與 95，
    逐 byte 命中；畫法與書頁文字相同（字模格先清成白底再畫黑墨）。
- 全部字串都是用 `tools/read_text_from_frame.py` 以抽出的原版字型逐格讀回的，不是人眼抄。
- 殘餘差異仍只有 RE-045 的四類：頁尾殘影 112 px、名字游標閃爍 8 px、滑鼠指標 55 px、
  屬性數值欄 152 px。80 張圖像的 blit 矩形 (208,106,40×38) 列為必須相同區，全部逐像素相同。
- **限制**：圖像層的接受動作（寫入 CHARDATA）尚未實作，因此 `accept-and-save-run1` 的
  三檔前後 SHA-256 收據還沒有 remake 側的對照。

## RE-047：TITLE 標題序列是一段可靜態讀出的線性腳本

- `TITLE.EXE` 的 `_main`（`0x10010`–`0x10af0`，1051 條指令）就是整段標題序列，不是資料表。
  新增 `tools/ida_probe_title_sequence.py` 匯出 `_main` 與其全部直接被呼叫者，並把每個
  呼叫點的引數解析出來（Borland 小模式的 `mov ax, IMM` + `push ax` 樣式）。兩個全新
  IDA DB 的 safe／private JSON 逐 byte 相同，安全摘要在
  `docs/re/ida-fingerprints/TITLE-sequence-summary.json`。
- **時間是精確的 BIOS tick，不是牆鐘**：`sub_11022`（`0x11022`）記下目前 `int 1Ah` 的
  tick，`sub_11039(n)`（`0x11039`）忙等到 tick ≥ 記錄值 + n。因此每一段等待都能靜態讀出。
  全螢幕畫面之間一律是 75 tick（≈4.12 秒）。
- 序列結構（`byte_1423A = 1` 的路徑，`0x101a4` 設定，代表第八次 `__dos_allocmem` 成功）：
  閃電 → SET0 動畫 → `BACKPICS[7]` → `[8]` → SET1 動畫 → `[9]` → `[10]` → SET2 動畫 →
  `[11]` 或 `[13]` → `[12]` → FACE 動畫 → `[10]` → 跳回開頭循環（`0x10a06`）。
  `byte_1423A = 0` 的路徑畫面順序與等待完全相同，只是少一份常駐緩衝。
- 先前記為「機制未確認的閃爍段」是 SET 動畫：`sub_10AF0(set)`（`0x10af0`）跑 4 圈，
  每圈把 SET 的第 0 張疊到 `BACKPICS[0]` 的離屏副本後整張送出，接著把第 1、2、3 張
  直接畫到顯示記憶體，等待依序是 3、4、4、2 tick；然後 `rand()%2` 選第 4 張疊
  `BACKPICS[1]` 或第 5 張疊 `BACKPICS[2]`，放一次雷聲，再等 5 tick。四圈之後接一次閃電。
  疊圖矩形隨 set 固定：SET0 (112,53,88×70)、SET1 (96,53,104×84)、SET2 (48,53,160×125)、
  FACE (104,80,112×80)，與四個 archive 的實際尺寸完全吻合。
- **兩處亂數**：SET 動畫每圈的閃光張數（第 4 或第 5 張）、以及 `[11]` 與 `[13]` 的選擇，
  都由 `sub_11953(2)`（`rand()%2+1`）決定，而 `_srand` 的種子是開機時的 BIOS tick
  （`0x100a8`／`0x100b2`）。**因此原版每次播放的閃電並不相同，逐幀對拍不可能要求完全一致。**
- 雷聲 `sub_10F75`（`0x10f75`）是喇叭噪音：兩輪、每輪 100 步，頻率為
  `500 × 輪次 + rand(10000) + 1000`；步進間隔是用開機期校正值算出的忙等，不是 tick 數，
  所以雷聲長度不能靜態讀出。
- **與觀察時間軸交叉核對**：靜態讀出的順序完整預測 `docs/verification/title-sequence/`
  observe-run1 的每一個轉換點（閃電 7.98／SET0 10.1–16.2／閃電 17.30／`[7]` 19.13／
  `[8]` 23.06／SET1 27.3–33.8／…／`[10]` 81.41／下一輪 85.48）。畫面間距觀察值
  3.80–4.08 秒與 75 tick 的 4.12 秒相差都在 0.3 秒的取樣間隔內。
- **限制**：雷聲長度、開機期的忙等校正值（`sub_118D1`）與 `sub_11AAC` 的作用尚未讀出。
  remake 尚未實作這段序列。

## RE-048：翻書動畫是表驅動的逐欄捲動

- `KOLBOOK.EXE` 的 `sub_114F5`（`0x114f5`–`0x11635`）是封面翻開成目錄頁的動畫。
  新增 `tools/ida_probe_function_script.py`（通用的呼叫腳本匯出）與
  `tools/ida_probe_kolbook_book_animation.py`（讀出兩張參數表）。
- 動畫由兩段迴圈驅動，參數表放在 DGROUP：
  - 第一段 `dgroup+0x64`，17 筆、每筆 2 bytes `(a, b)`，呼叫
    `sub_15745(a+0x14, b, a+0x14+b, 來源緩衝)`。
  - 中間一步 `sub_15745(0x14, 0, 0x14, 來源緩衝)`。
  - 第二段 `dgroup+0x86`，18 筆、每筆 3 bytes `(c, d, e)`，呼叫
    `sub_15745(c+2, d, e+2, 來源緩衝)`。
  - 每一步之後 `sub_14094(3)`，等 3 個 BIOS tick。
- `sub_15745` 依顯示模式分派；EGA（mode 0Dh）走 `sub_168B0`。`sub_168B0(arg0, arg2,
  arg4, buf)` 先呼叫 `sub_1690A(arg0, arg2)`，再把來源緩衝的第 `arg4` 個 byte 欄複製到
  畫面的第 `arg0+arg2` 個 byte 欄。
- `sub_1690A(start, span)` 把畫面上第 `start` 欄起的 `span` 個 byte 欄**整體左移一欄**：
  設 sequencer map mask 為 `0x0F`、graphics 寫入模式 1（latched copy），逐列 `movsb`。
- 只動第 10 列起的 180 列（偏移 `0x190 = 400 = 10×40`，計數 `0xB4 = 180`），
  欄的單位是 EGA 的 byte column（8 像素），四個平面一起搬（寫入模式 1 用 latch）。
- **模擬驗證**：以封面為起始畫面、目錄頁為來源，照上述規則跑 36 步，與原版
  `accept-and-save-run1` 的動畫畫格比對——18 張裡有 16 張**逐像素完全相同**；
  frame-008 與 frame-026 只差原版滑鼠游標（50／55 px）；frame-020 是取樣落在
  第 25 步與第 26 步之間的更新中途（前 84 列等於第 25 步、後 116 列等於第 26 步）。
- remake 端 `internal/book/animation.go` 依 `tools/extract_book_animation.py` 抽出的
  typed data 重播，`plan-book-open.json` 18 對全通過。
- **限制**：來源緩衝 `word_1A63C` 的填法尚未反追（實測內容等於目錄頁）；其他畫面之間
  是否也用同一組表未盤點；第二段的 `e` 欄與 `c+d` 不相等的用意未讀出，只照表重播。

## RE-049：角色選項頁、角色清單與 CHARDATA 的槽位版面

- 新增正常 DOS UI 情境 `list-characters`（目錄頁按 5 → 角色選項選單選 LIST CHARACTERS →
  角色清單 → 取消），兩輪的六個 checkpoint 畫面 SHA-256 逐一相同，三個角色檔全程未變。
- **角色選項頁**：標題圖是 `BOOKPICS[8]`，位置 (32,16)；選單在左頁 x=24、y=52、行距 6，
  由上而下是 `LIST CHARACTERS`、`CREATE CHARACTER`、`DELETE CHARACTER`、`EDIT PICTURE`、
  `EDIT SHIELD`、`HARBOR MASTER`，反白項為黑色、其餘青色。
- **角色清單頁**：左標題圖 `BOOKPICS[12]` 在 (32,16)、右標題圖 `BOOKPICS[9]` 在 (176,16)；
  名字在 x=24、所在地在 x=176，兩欄都是 y=52、行距 6、黑色。
- **`CHARDATA` 的槽位版面**（12,288 bytes ＝ 16 槽 × 768 bytes）：名字在槽位起點、
  以 NUL 結尾；所在地是位移 64 起的**固定 10 bytes**（不以 NUL 結尾）；城鎮代碼是位移
  144 起的 3 bytes。畫面上的所在地欄是「10 byte 所在地 ＋ 一個空白 ＋ 3 byte 城鎮代碼」，
  共 14 個字元。這三個位置不是猜的：用畫面讀回的 14 個名字在 `CHARDATA` 內搜尋，
  每一個都唯一命中槽位起點（偏移 0），所在地與城鎮再由畫面逐字比對確認。
  原版磁碟上 16 槽中有 14 槽已使用，另外 2 槽名字為空——與畫面上的 14 列一致。
- **兩段翻頁沿用 RE-048 的同一張參數表**，只是起點與來源不同。逐像素比對逼出兩條原版
  行為：**反白是動畫結束之後才畫上去的**（動畫期間整份選單都是青色），以及**離開選單
  進入清單時，原版先把反白拿掉再開始捲動**（frame-045 還有反白，frame-046 起沒有）。
  兩者都是把反白放錯位置時逐張差 281 px、放對之後差 0 px 得到的。
- 對拍收據：`plan-book-menu.json` 16 對、`plan-book-roster.json` 20 對，全部通過。
- **限制**：槽位其他欄位（種族、職業、屬性、金冠、裝備）的位移尚未反追；
  `HARBOR MASTER` 的功能未探；remake 建立的角色還不會寫回 `CHARDATA`。

## RE-050：角色寫入的逐 byte 重現與武器樣板來源

- 以 `--save-character-files` 重跑 `accept-and-save`，取得原版寫入前後的 `CHARDATA`。
  原版把角色寫進槽位 14，**只改動 58 個 byte**，全部落在槽位的 0x00–0x63 之間。
- 對照畫面上讀回的十個屬性值，槽位 `0x1d`–`0x23` 存的是**內部值**（畫面值＝
  `floor(內部值 × 100 / 150)`），逐一吻合。
- **金冠是 big-endian**：職業字表（dgroup+0x1CC）裡是 little-endian 的 `dc 05`＝1500，
  寫進槽位 `0x2b` 時是 `05 DC`。`KOLBOOK-character-writer-summary.json` 記成
  little-endian，該處為誤；big-endian 與原版讀圖片張數時的 `xchg al, ah` 一致。
- **職業 metadata（dgroup+0x108，39×5）的第一個 byte 是兩個 selector 的 nibble**：
  高 nibble 是副武器 selector、低 nibble 是主武器 selector（BARBARIAN `0x84` →
  HL(8)/GS(4)；RANGER `0x39` → LB(3)/BR(9)）。其後四個 byte 依序是副武器兩個技能值、
  主武器兩個技能值。兩筆記錄都吻合。
- **起始武器樣板來自 `BOOKDATA` 的第 3 個項目**：`_main` 在 `0x10257` 把它載到
  dgroup+0x79EE，`sub_11820` 以 `[bx+79EEh]` 定址。該項目解出 225 bytes ＝ 14 筆
  16-byte 記錄，與 `weapon_selector_map` 的 14 個 selector 一致。
- **武器 selector 到記錄索引的規則已讀出**（`0x12181`–`0x121f1`）：
  `var_12 = meta[i][0] & 0x0F − 1` 是主武器記錄索引；`var_14 = meta[i][0] >> 4`，
  非零時 `(var_14 − 1) × 16` 是副武器記錄的位移，為零則整段跳過——**沒有副武器的職業
  不會寫 `0x57` 與 `0x5f`**。39 筆職業裡有 21 筆沒有副武器。
- 樣板複製的去向：主武器整筆 16 bytes 到 `0x30`、前 8 bytes 到 `0x4a`、第 13 byte 到
  `0x52`；副武器前 8 bytes 到 `0x57`、第 13 byte 到 `0x5f`。
- **一個被推翻的推論，以及它為什麼撐得住那麼久**：只有 BARBARIAN 一筆資料時，把寫進槽位
  的武器 bytes 拿去搜尋，在 `ITEM.LST` 裡唯一命中記錄 7；GS(4)→7、HL(8)→11 兩點都成立，
  看起來就是「`ITEM.LST` 索引 ＝ selector ＋ 3」。跑第二個職業才發現 BR(9)→5、LB(3)→25
  不符。真正的來源根本不是 `ITEM.LST`——同樣的武器記錄同時出現在 `ITEM.LST` 與
  `BOOKDATA` 第 3 項，所以位元組搜尋會命中一個**正確但無關**的位置。
  **位元組相同不等於來源相同**；要確定來源只能讀定址的那段程式碼。
- **對拍結果**：`internal/chardata` 的 writer 對 BARBARIAN 與 RANGER 各 58/58 個 byte
  逐一相同，寫錯 0、多寫 0（`docs/verification/chardata-write/`）。兩筆是不同職業、
  不同武器、不同擲骰結果。
- **限制**：REGION 中繼資料的來源（`region_metadata_copy_map`）在本例中與槽位樣板相同，
  因此無法分辨原版是否真的寫過；武器記錄 16 個 byte 的內部欄位語意未知；
  39 筆職業都能寫出樣板，但只有 BARBARIAN 與 RANGER 有原版寫入可對照。

## RE-051：DELETE CHARACTER 的畫面、確認視窗與一個 byte 的刪除

- 新增三個正常 DOS UI 情境：`delete-character-probe`（進刪除畫面後直接取消）、
  `delete-character`（反白條上下移動、叫出確認視窗）、`delete-character-confirm`
  （實際回答 YES 刪除，再回答 NO 驗證取消分支）。後兩個各跑兩輪，13/13 與 15/15 個
  checkpoint 畫面 SHA-256 逐一相同——包含 TITLE 標題序列那一張。
- **刪除畫面就是角色清單頁**，標題圖、兩欄起點與行距都和 `LIST CHARACTERS` 相同，
  差別只有顏色語意：反白那一列是黑字、其餘青字，左右兩欄同時反白。反白條起點是第 0 列，
  上下移動不繞圈（送 Up 到第 0 列、Down 到末列都停住）。
- **確認視窗**：黑框白底 132×24 位於 (94,58)，投影是往右下各偏移 4 px、厚 4 px 的黑塊。
  兩行暗紅（EGA 170,0,0）文字 `ARE YOU SURE?` 在 (104,64)、`YES/NO` 在 (128,70)，
  由 `tools/read_text_from_frame.py` 以抽出的原版字型逐格讀回，不是人眼抄的。
  兩輪執行、清單長度不同（14 列與 13 列）時視窗位置完全相同。
- **視窗只認字母鍵**：送出 Down 與 Return 之後畫面逐像素沒有任何變化（`delete-character`
  的 checkpoint 10–12 是同一張 PNG）；`y` 才會刪除，`n` 取消。視窗開著時清單沒有任何
  一列反白。兩種回答都回到刪除清單，且反白條重置為第 0 列。
- **刪除只寫一個 byte**：把該槽位名字的第一個 byte 寫成 0。兩輪的 12288 bytes `CHARDATA`
  差分完全相同——只有 slot 1 的 offset `0x000` 由 `0x50` 變成 `0x00`，`CHARPICS` 與
  `SHLDPICS` 的 SHA-256 沒變。畫面上名冊往上補齊是「只列出已建立的槽位」造成的，
  不是資料搬移。
- **對拍結果**：`plan-delete.json` 8 對、`plan-delete-move.json` 5 對全部通過，允許差異
  只有原版滑鼠游標（55 px）與展開跨頁的頁尾殘影（112 px）。remake 的 `DeleteSlot`
  對同一份 `CHARDATA` 產出與原版**逐 byte 相同**的檔案
  （`docs/verification/chardata-delete/`）。
- **限制**：確認視窗按 ESC 的行為沒有量測；`Y`／`N` 大寫、滑鼠按鍵與「名冊為空時進入
  刪除畫面」都未測；`EDIT PICTURE`、`EDIT SHIELD`、`HARBOR MASTER` 仍未探。

## RE-052：書本剩下三項功能的入口——共用的角色選擇清單

- 新增六個正常 DOS UI 情境：`edit-picture-probe`／`edit-shield-probe`／
  `harbor-master-probe`（進入即取消）與對應的 `-enter`（選第一名角色後進入功能本身）。
  三個 `-enter` 情境都保存了角色檔，`CHARDATA`／`CHARPICS`／`SHLDPICS` 的 SHA-256
  全程未變。
- **四個功能共用同一張角色選擇清單**：`DELETE CHARACTER`、`EDIT PICTURE`、
  `EDIT SHIELD`、`HARBOR MASTER` 進入後的第一張畫面是**同一個 PNG**
  （SHA-256 `36eba7c1…`，四份收據完全相同）——角色清單頁加一條反白條，起點第 0 列。
  差別只在選定角色之後走到哪裡。
- **角色選項選單的 ESC 回到目錄頁**：由清單 ESC 回到選單（反白重置為第 0 項），
  再 ESC 回到目錄頁。三個 probe 情境都走出同一條路徑。
- **HARBOR MASTER 在只安裝一個 region 時是一張訊息頁**：展開跨頁上三行黑字
  `ONLY ONE REGION`(24,52)、`IS INSTALLED.`(24,58)、`PRESS ANY KEY.`(24,70)，
  第三行前空一列，沒有標題圖。按鍵回到角色選項。多個 region 的畫面沒有量測——
  那需要另一張角色磁碟。
- **`EDIT PICTURE` 與 `EDIT SHIELD` 是同一個點陣圖編輯器**，只是編輯對象不同
  （`CHARPICS` 對 `SHLDPICS`）。畫面由左側大編輯區、右上預覽與目前顏色、右側 16 色
  色盤、底部 8 個工具圖示組成，全部畫在紅磚底上而不是書頁上。**ESC 沒有作用**——
  連送三次畫面逐像素完全沒變，因此離開方式與工具操作都要另查參考卡，而且原版是
  滑鼠驅動的，現有的鍵盤 oracle 走不完。
- **對拍結果**：`plan-harbor.json` 1 對通過，允許差異只有滑鼠游標 55 px 與頁尾殘影
  112 px。編輯器沒有實作，因此沒有對拍。
- **限制**：編輯器的工具語意、色盤索引、寫回 `CHARPICS`／`SHLDPICS` 的時機與格式都未知；
  要往下做需要能送滑鼠事件的 oracle。

## RE-053：走出書本——Play the game 到旅店組隊

- 新增四個正常 DOS UI 情境：`play-the-game`、`town-icon-bar`、`town-icon-move`、
  `town-recruit-companion`。這是本專案第一次把 oracle 開出 `KOLBOOK` 之外，
  進入 `KOLTOWN` 的城鎮畫面。三個角色檔全程未變。
- **進入遊戲的鏈**：目錄頁按 `6`（Play the game）→ 共用的角色選擇清單（**和
  `DELETE CHARACTER` 等四個功能是同一張畫面**，SHA-256 相同）→ 選第一名角色當領隊 →
  載入城鎮，停在半途之家旅店（`Halfway House`，店主 `Devin Torlock`）。
  畫面左上是隊員頭像與名字前四個字母（手冊說的「只顯示前四個字母」得到證實），
  左側是店主肖像，中央是對話框，底部是圖示列。
- **圖示列不吃方向鍵**：在旅店送 Right／Left 之後畫面逐像素完全沒變。改用參考卡指定的
  `<`／`>` 才會移動白框——`>` 往右、`<` 往左，走到第 6 格再按 `>` 會**繞回第 1 格**。
  Return 執行白框所在的圖示。旅店的六個圖示依序是 DOOR、MIRROR、EAR、MOUTH、BED、
  COMPANION，和手冊列出的順序一致。
- **送 `<`／`>` 需要送鍵層自己補 Shift**：US 排列上它們是逗號／句號的 Shift 位，
  只查 keysym→keycode 會送成 `,`／`.`。`tools/x11_key_inject.py` 因此改成從
  keyboard mapping 的奇數位置判斷哪些 keysym 需要 Shift。
- **組隊流程**：COMPANION（第 6 格）→ 先問 `Look for characters on hard disk?`
  （兩個圖示，白框在第一個）→ Return → 列出**該旅店裡不在隊伍中的角色**
  （半途之家有 8 人，與 `CHARDATA` 中所在地為 `HALFWAY HO` 的 11 人扣掉領隊後一致）→
  上下方向鍵移動反白、Return 加入。加入後隊員頭像出現在畫面頂端領隊旁邊，
  回到旅店的一般圖示列。
- **招募不寫磁碟**：整個組隊流程跑完，`CHARDATA`／`CHARPICS`／`SHLDPICS` 的 SHA-256
  都沒有變。這與手冊一致——遊戲只在旅店選 `REST/SAVE/HEAL` 時才保存。
- **DOOR 直接離開旅店**：Return 在第 1 格會走到布雷特爾的戶外地圖（日期框、城鎮徽章、
  俯視地圖），也就是手冊印刷頁 15 描述的畫面。
- **限制**：圖示列的其餘五個圖示、戶外地圖的移動、隊伍上限六人、發言者切換（白框頭像）
  與 `REST/SAVE/HEAL` 的寫入都還沒量測；remake 也還沒有任何城鎮畫面。

## RE-054：旅店畫面的組成與圖示列的素材

- 新增 `tools/decompose_town_frame.py`：用抽出的全螢幕素材逐張與畫面相減取最小差異當
  底圖，再對差異像素做四鄰連通分群，並要求**分群之外的殘餘差異為零**。這個檢查是判斷
  底圖對不對的關鍵——只看「差異最小」會接受一張只是碰巧接近的圖。
- **旅店畫面的底圖是 320×200 的紅磚畫面**，`BOOKPICS[3]` 與 `KOLMPICS[0]` 是同一張圖
  （PNG SHA-256 `83e871eb…fe73` 相同），書本與城鎮各存一份。殘餘差異 0 像素，因此
  「底圖 ＋ 11 個矩形」就是這張畫面的完整組成。
- **圖示列已完全對上**：六格在 x = 32、64、96、128、160、192，y = 170，外框 24×22，
  框內 22×20 是 `KOLMPICS` 圖示的第 1..22 欄。六格逐像素零差異命中
  `KOLMPICS[5]`（DOOR）、`[20]`（MIRROR）、`[7]`（EAR）、`[6]`（MOUTH）、
  `[8]`（BED）、`[9]`（COMPANION），順序與手冊列出的一致。
  **注意：整張 24×20 圖示在畫面上會被外框蓋掉左右各一欄**，直接拿 24×20 去全畫面搜尋
  會零命中——這也是第一次搜尋失敗的原因。
- 其餘四塊的矩形：對話框 (102,84) 199×72、店主肖像 (8,64) 92×68、標題框 (102,58)
  199×24、隊員頭像 (14,1) 47×52（`CHARPICS[47]` 畫在 (16,2)，下方是名字前五個字元）。
- **店主肖像是 `TWN7PICS[12]`（88×64）畫在 (8,64)**，88×64 個像素全部相同，外框是素材
  自帶的，畫面上只多一層投影。
  找法值得記下來：先用「尺寸範圍 ＋ 位移搜尋」找了三輪都零命中，改成**從畫面上取一列
  60 個像素當指紋，去所有素材的像素緩衝區裡 `find`**，一次就命中。
  **不確定素材放在哪裡時，用畫面上的一列去搜尋素材，比拿素材去搜尋畫面便宜得多**——
  前者是一次字串搜尋，後者是尺寸猜測乘上位移猜測。
- **標題框與對話框**：兩個框都是白框黑底，右下同樣是偏移 4、厚 4 的投影。標題框
  (102,58) 195×20、對話框 (102,84) 195×68。**框內文字用 8×8 大字型**（書頁內文用的是
  8×6 小字型），字格從 x=104 起、行距 8、每行 24 格；標題兩行置中（起始格 ＝
  (24 − 字數) / 2 向下取整），台詞靠左。隊員名牌則用 8×6 小字型，只畫名字前五個字元。
- **隊員格**：外框 43×40（上格圖像）＋ 43×9（下格名牌）共用邊，整塊先填黑再畫
  `CHARPICS` 圖像與名字，右下同樣有偏移 4 的投影。**白框是發言者、亮藍框是其餘隊員**；
  招募之後新加入的成員成為發言者（frame-081 中第 1 格轉藍、第 2 格轉白）。
- **限制**：戶外地圖、商店、修道院尚未拆解；圖示列其餘五個圖示的行為未測。

## RE-055：旅店畫面的 remake 對拍

- `internal/town` 保存量得的版面與旅店狀態，`internal/ui` 依同一組數字重繪，
  `cmd/kol -scene inn` 輸出截圖。對拍計畫 `plan-town-inn.json` 八對：六個圖示白框位置、
  單人隊伍與招募後的兩人隊伍，**允許差異區之外全部零像素**，允許區只有原版滑鼠游標
  （每張 28–31 px）。
- 兩個原版收據不同（`town-icon-move-run1` 與 `town-recruit-companion-run1`），
  因此不是同一張畫面對自己。
- 中文模式一併補上（`-lang zh-Hant -scene inn`）：素材與版面兩倍放大，文字改用 16×18
  中文字格，台詞是預先斷行的暫譯。中文模式不對拍。
- **烘字模表的來源不只字串表**：城鎮樣本自帶的中文台詞不在 `docs/i18n/` 裡，
  第一次烘出來的表沒有那些字，畫面上會變成空白。`tools/build_cjk_font.py` 因此加了
  `--extra-json`，掃描任意巢狀 JSON 的字串值收集非 ASCII 字元。

## RE-056：城鎮戶外地圖的拆解——捲動的 16×16 磚塊圖

- 新增情境 `town-outdoor-move`：在旅店按 DOOR 走到戶外地圖，再用方向鍵移動幾步。
  三個角色檔全程未變。
- **戶外畫面的組成**（`tools/decompose_town_frame.py`，底圖同樣是那張紅磚圖）：
  地圖視窗 (103,57) 194×98（白框 1 px，框內 192×96 從 (104,58) 起）、城鎮徽章
  (24,85) 56×57、日期框 (14,57) 67×15、隊員頭像格 (14,1) 47×52、單一圖示格
  (32,170) 24×22。三個框都帶偏移 4、厚 4 的黑色投影，和旅店同一套。
- **徽章是 `TWN7PICS[0]`**（56×57，含 `KOLMPICS[28]` 共用 AND-mask）畫在 (24,85)，
  2,754 個不透明像素零差異。圖示是 `KOLMPICS[5]`（DOOR），零差異。
  日期框內是小字型白字：`Apr 1` 在 (24,59)、`AD  1100` 在 (16,65)。
- **地圖視窗不是一張固定圖，是捲動的磚塊圖**。三條證據：
  1. 從地圖上取八段 24 像素的指紋去 752 張 PNG 搜尋，**全部零命中**；同尺寸 192×96
     素材逐張對位比較，最好的一張也差 12,535／18,432 個像素。
  2. 移動時視窗以 **16 px** 為單位捲動：往右一步視窗不動（只有隊伍圖示動，98.7%
     相同），往右兩步水平位移 16 px 後 97.9% 相同，往下兩步垂直位移 16 px 後 97.7%
     相同。
  3. 以 16×16 切格時，位移 (0,0) 的 72 格只有 47 種不同內容（65%），其餘 255 種對齊
     都在 87% 以上——磚格對齊視窗原點。
  合起來：視窗是 12×6 格、每格 16×16 的捲動地圖。
- **磚圖來源仍未知**（假說）：`KOLPICS` 的 0／8／12 是 `sub_19B29` 轉換的 raw-planar
  資料，RE-030 已證實**不是** display rectangle，因此拿它們的 PNG 像素去搜尋本來就搜
  不到——這是磚圖來源的第一候選，但要讀 KOLTOWN 的地圖繪製路徑才能確定。
- **remake 還不能畫這張畫面**：底圖、徽章、日期框、頭像格與圖示格都對得上，但地圖
  視窗佔 18,432 個像素，沒有磚圖就畫不出來。把它列成「允許差異區」等於用允許掩蓋
  未實作，違反對拍判準，因此這一輪不實作、不對拍。
- **限制**：磚圖與地圖配置的格式、捲動的邊界規則、隊伍圖示的動畫都還沒查。

## RE-057：城鎮地圖的磚圖在 `TOWNn.0` 裡，格式是 16×16、四平面、plane-major

- **`TOWN0.0`…`TOWN7.0` 從來沒有被分析過**。既有的清冊工具 `is_candidate()` 只認名字
  含 `PIC` 的檔案，七個 50–65 KB 的城鎮資料檔因此一直不在 inventory 裡——
  這是**自己的過濾器有洞**，不是資料不存在。
- `TOWN7.0`（＋分卷 `TOWN7.1`）用 `*PICS` 同一套容器契約解得開：26 個 payload，
  LZW 解碼後的長度分佈是 3 × 12,289、21 × 2,049、1 × 513、1 × 116
  （尾端多一個 byte 是既有的 LZW 終止 byte）。
- **磚圖在 payload 0／1／2**：這三段解碼後首尾相接成一塊 36,864 byte 的區域
  （段內位移 0x0000／0x3000／0x6000），其中**前 4,096 byte 是地圖格子陣列**、
  其後 32,768 byte 是 **256 塊磚**（RE-059 由繪製迴圈定案）。把原版戶外畫面上
  72 個 16×16 磚塊轉成候選格式去搜尋，**67 塊命中**，而且：
  - 全部命中 `planar-plane-major`：16×16 磚 ＝ 4 個 EGA 平面，每平面 32 bytes
    （16 列 × 2 bytes），四個平面依序排列共 128 bytes。
    另外三種候選（high／low nibble 封裝、planar row-major）一塊都沒中。
  - **全部的 offset 都是 128 的倍數**，磚距乾淨。
  - 沒命中的五塊是畫面上 (2,3)–(3,4) 那一小片，正是隊伍圖示與其覆蓋處。
- **當時的編號假設是錯的**：本輪把三個 payload 當成各自 96 塊、合計 288 塊，於是推論
  「一個 byte 放不下」。實際的磚塊區從段內位移 0x1000 起算、共 256 塊，
  一格確實就是一個 byte（RE-059）。當時的六種指紋搜尋也全部只掃 2,048 byte 的
  payload，沒有掃 payload 0 的開頭——格子陣列正好在那裡。
- **限制**：21 個 2,049 byte payload 與 116 byte 表的用途未知；磚圖的色盤語意、
  動畫磚、以及其他六個城鎮是否共用同一格式都還沒查。

## RE-058：城鎮磚圖的載入路徑，以及兩個被推翻的假設

新增探索用探針 `tools/ida_probe_koltown_town_map.py`（安全摘要見
`ida-fingerprints/KOLTOWN-town-map-summary.json`）。輸入是本機的 unpacked
`KOLTOWN.EXE`（SHA-256 `01f6f9…d1d2`），338 個函式。

- **只看 xref 會得到假零**：`town%d.0`、`twn%d%s.0`、`twn%d%s.1`、`town%d` 這些字串的
  `DataRefsTo` 全部是空的。16-bit real mode 下程式碼是把 DGROUP 位移當**立即值**載入
  （`mov ax, 1776h`），IDA 不會因此產生 data xref。改掃立即值之後，18 個使用點一次浮現。
- **`sub_15920` 是城鎮資料載入器**：依目前城鎮編號（`word_2DF2C`）組出檔名，
  用 `sub_19D98` 把 `town%d.0`／`twn%d%s.0`／`twn%d%s.1` 讀進記憶體，
  然後用 `sub_1A4FE` 從 `town%d` 這個 archive 取出**payload 0、1、2**，
  分別放到同一個 segment（`word_30C8A`）的位移 **0x0000、0x3000、0x6000**，
  最後對 `word_30C8A+0x100` 呼叫 `sub_19B29`（RE-030 已證實的 raw-planar → 色盤索引轉換）。
  - 0x3000 ＝ 12,288，正是每個磚圖 payload 的解碼長度，**三個 payload 首尾相接**。
  - 這與 RE-057 的位元組證據互相印證：磚塊是一個平坦陣列，第 *n* 塊的位移是
    `n × 128`。陣列的起點與筆數由 RE-059 定案為位移 0x1000、共 256 塊。
- **`sub_1C80F` 是 nibble RLE**：版面是 `[0..2)` big-endian 的 N、`[2..N)` 控制位元組、
  `[N..)` nibble 資料流；控制位元組最高位為 0 時 `(值+1)` 是重複次數，為 1 時
  `(值−0x7f)` 是照抄的 nibble 數，輸出兩兩打包成 byte。`sub_1C907` 依 `word_2DF1E`
  在它與 `sub_1A2BB` 之間分流。

### 兩個被推翻的假設

1. **「`sub_2A0C6` 載入的是 `TOWNn.0` 的地圖區段」是錯的。** 把 sprintf 的格式字串
   立即值解回文字之後，`sub_2A01C`（0x1874）與 `sub_2A0C6`（0x187C）用的都是
   **`weat%s`**——那是天氣圖 `WEATPICS`，與城鎮地圖無關。它一次取 `3n`、`3n+1`，
   在 `n` 為 9 或 12 時另取 `3n+2`。
2. **「21 個 2,049 byte 的 `TOWN7.0` payload 是 nibble-RLE 的地圖區段」也是錯的。**
   把 `sub_1C80F` 的版面實作出來套上去，每一個 payload 的 big-endian 表頭都指向
   2,132–16,589，全部超出 payload 長度，一個都展不開。它們是別的東西。

### 六種資料側問法全部零命中（成因見 RE-059）

格子陣列後來由繪製迴圈解出（RE-059）：它在 `TOWN7.0` payload 0 的**開頭 4,096 byte**，
而下表六種問法全部只掃 21 個 2,049 byte 的 payload，或是套用了「288 塊磚」這個錯的
筆數。搜尋範圍與編號兩邊同時偏掉，才會六種問法一起回零。
（**寫下來是為了不要有人再問一次同一個問題**）：

| 問法 | 範圍 | 結果 |
|---|---|---|
| 一格一 byte 的磚塊編號 | `TOWN7.0` 全部 payload | 零命中 |
| 一格兩 byte（LE／BE）的磚塊編號 | 同上 | 零命中 |
| 只看「哪幾格相同」的相等關係 | 21 個 2,049 byte payload × 2 種格寬 × 8 種列距 × 全部起點 | 零命中 |
| 偏移不變的差分（編號整體加常數） | `TOWN7.0` ＋ `TWN7PICS` 全部 payload，byte／word LE／BE | 零命中 |
| `sub_1C80F` 的 nibble RLE | 21 個 2,049 byte payload | 表頭全部越界，展不開 |
| 掃「乘以 128」的算式找繪製迴圈 | 全部 338 個函式 | 只有 `mov cx,7` 的角色資料 stride，沒有地圖繪製 |

`word_30C8A` 也不是磚塊專用緩衝區：`sub_16986` 先把它當繪圖目標（`word_2DF12`），
之後才換成 `0A000h`（EGA 視訊段），所以它是**離屏畫面緩衝區**，城鎮的地圖與磚圖
載入時借用它的前 36 KB。

## RE-059：城鎮地圖格子陣列——`sub_115D1` 的繪製迴圈與 64×64 的一格一 byte

輸入是本機的 unpacked `KOLTOWN.EXE`（SHA-256 `01f6f9…d1d2`），IDA Pro 9.4
`ida-pro-9.4-idapython:locked-v1`，探針 `tools/ida_probe_koltown_town_map.py`；
資料側驗證用 `tools/probe_town_map_grid.py`，收據 `docs/re/town-map-grid.json`。

### 說明書先說了功能，反組譯再說怎麼做

`docs/manual/chapters/02-poking-around-town.md`：從旅店 DOOR 出來後，左邊窗格是日期與
城鎮徽章，大窗格是戶外地圖；隊伍是一頂會左右張望的頭盔，用方向鍵移動（參考卡另給
`A`／`S`／`Z`／`X` 斜走）。有路通到建築就進得去；站在門口時地圖會換成建築物的圖，
並出現 DOOR 與 U-TURN 圖示。走到城鎮邊緣會看到野外，此時 DOOR 切換到野外地圖。
`ROAD` 與 `SIGNPOST` 兩個圖示只在路上有作用。

### `sub_115D1`：12×6 的雙重迴圈（`已證實`）

```
sub_1C40D(0x68, 0x3A, 0x128, 0x9A)            ; 清出 (104,58)-(296,154) 的地圖視窗
for row = 0..5:                                ; 0x116c5 cmp var_2, 6
  for col = 0..11:                             ; 0x116b8 cmp var_4, 0Ch
    X = word_2FB50 + col + 0FFFBh              ; 鏡頭 X，欄位偏移 -5
    Y = word_2FB56 + row + 0FFFEh              ; 鏡頭 Y，列偏移 -2
    X = clamp(X, word_2DF68, word_2DF6A)       ; 0x1161a / 0x1163c
    Y = clamp(Y, word_2DF66, word_2DF6C)       ; 0x1162b / 0x1164d
    word_3AC5A = (X << 6) + Y                  ; 0x1165e mov cx,6 / shl / add
    tile = byte ptr word_30C8A:[word_3AC5A]    ; 0x11674 mov al, es:[si]
    byte ptr [2A48h + 12*row + col] = tile     ; 0x11690 畫面上 12×6 的磚塊快取
    sub_1CAC2(tile, 0x280*row + 91Dh + 2*col, word_30C8A)
```

- 目的位移 `0x280*row + 0x91D + 2*col` 是 320×200 EGA 平面的位址：每列 40 byte，
  `0x91D = 58*40 + 13` ＝ 螢幕 (104, 58)；`0x280 = 640 = 16 列 × 40`；一格橫向 2 byte
  ＝ 16 像素。與 RE-056 量到的視窗位置、格數完全一致。
- `word_2DF68`（X 下限）在 `0x109c4`／`0x10bfa` 靜態就是 `0`，
  `word_2DF6C`（Y 上限）在 `0x104e3`／`0x109d0`／`0x10c06` 靜態就是 `3Fh`。
  **Y 只有 64 個值**，這是格子陣列版面的關鍵。

### `sub_1CAC2` → `sub_1D1C6`：磚塊來源在段內位移 0x1000（`已證實`）

`sub_1CAC2` 只是依 `word_2DF1E` 分流的顯示模式派送：`0Dh` → `sub_1D1C6`（EGA）、
`9` → `sub_1D994`、`< 8` → `sub_1E211`（CGA）。EGA 那支的核心是：

```
0x1d1d8 mov cx, 7 / shl ax, cl        ; 來源位移 = tile * 128
0x1d1f2 mov cx, [bp+arg_4] / add cx, 100h / mov ds, cx   ; 來源段 = 緩衝段 + 0x100 paragraph
0x1d206 out dx, ax                    ; 3C4h sequencer map mask，ax 由 0102h 逐平面左移
0x1d207 movsb / movsb / add di, 26h   ; 每列 2 byte，跳到下一列（2 + 38 = 40）
```

`+0x100` paragraph ＝ **+0x1000 byte**。所以離屏段的前 0x1000 byte 不是磚圖：

| 段內位移 | 大小 | 內容 |
|---|---|---|
| `0x0000`–`0x0FFF` | 4,096 | 地圖格子陣列，索引 `(X << 6) + Y`，一格一 byte |
| `0x1000`–`0x8FFF` | 32,768 | 256 塊磚，每塊 128 byte，四平面 plane-major |

`sub_15920` 把 `TOWNn.0` 的 payload 0／1／2 放到 `0x0000`／`0x3000`／`0x6000`，
最後對 `word_30C8A + 0x100` 呼叫 `sub_19B29`，長度剛好是 `0x8000` ＝ 256 × 128——
**它處理的範圍與磚塊區一個 byte 不差**，格子陣列被排除在外。

### 資料側驗證：67 格全中，鏡頭唯一解（`已證實`）

把 `TOWN7.0` 的三個 payload 解碼後接成 0x9000 的緩衝區，取前 4,096 byte 當格子陣列，
磚塊編號改用 `(payload*0x3000 + payload 內位移 − 0x1000) / 128`，再用 RE-057 在原版
畫面上量到的 67 格當指紋，掃過 64×64 個鏡頭位置：

- **唯一命中 `(word_2FB50, word_2FB56) = (57, 8)`，67/67 全中**；次佳只有 12 格，
  沒有第二個接近的候選。
- 首輪比對有 7 格看起來不符（畫面 193、地圖 210），追下去發現**磚 193 與磚 210 的
  128 byte 完全相同**，比對器只是回報編號較小的那一個。整組磚有 3 群位元組相同的
  重複磚（最大一群 15 塊），共 19 塊、唯一磚 240 塊。
- 磚塊編號範圍 30–254，全部落在一個 byte 內；重新編號之後 payload 0 沒有任何一塊
  磚落在 `< 0x1000`，與版面表一致。
- 把陣列印成 64×64 的字元圖，可以直接看出建築的矩形、道路、以及城鎮外圍成片的
  空地磚（值 254，出現 1,680 次）。

### 這一輪修正了什麼

| 先前斷言 | 出處 | 現況 |
|---|---|---|
| `sub_2A0C6` 讀 `twn` archive | RE-058 | 格式字串是 `weat%s`，讀的是天氣圖 |
| 磚塊共 288 塊，一格放不進一個 byte | RE-057 | 256 塊，一格就是一個 byte |
| 格子陣列不在已知 payload 裡 | RE-058 | 在 payload 0 的開頭 4,096 byte |

### 還沒查的

其他六個城鎮是否共用同一版面、`word_2DF6A`（X 上限）在各城鎮的值、21 個 2,049 byte
payload 的用途、隊伍頭盔的動畫與覆蓋規則、以及走到邊緣切換野外地圖的條件。

## RE-060：隊伍標記的精靈、動畫與那圈算出來的黑色外框

RE-060 游標組訂正（RE-171）：單元 5–9 已由正常戰鬥目標與子選單畫格證實為動畫圓環，
詳見 [RE-171](20261001-target-cursor.md)。本節原始載入與遮罩證據保留；不代表重製版已接線或對拍。

### 精靈來源：KOLPICS payload 0 的十個 128 byte 單元（`已證實`）

`sub_10000:0x105d4` 用 `sub_1A4FE` 把 `kol%s` archive 的 payload 0 讀進段 `word_39824`
的位移 0，接著 `sub_19B29(word_39824, 0x500)`——**0x500 ＝ 1,280 byte ＝ 10 × 128**，
與城鎮磚塊同一種 16×16、四平面 plane-major 的格式。

`sub_11390` 選其中一個：索引是 `word_2DF48 + word_2DF24`。城鎮戶外畫面走
`word_2DF48 == 0` 那條分支（`0x113c4`），所以用的是單元 0–4；`word_2DF24` 在
`0x114cc`–`0x114f3` 由 `word_2DF26` 推進，碰到 4 就改 −1、碰到 0 就改 +1，
是**五格來回**的動畫，正好對上手冊寫的「頭盔會左右張望」。

既有的 `KOLPICS` 抽取把同一段當 renderer 資料排成 256×5，
`decode_planar` 每 256 byte 只取前 128 byte，因此看不到單元 1、3、5、7、9——
畫面上那一格用的正是單元 1。新增 `tools/probe_extract_party_marker_png.py`
把十個單元排成 16×160 的 atlas。

### 遮罩不是存的，是算出來的（`已證實`）

`sub_1D21D` 是 EGA 的合成路徑：

```
0x1d24d  ds:2A9Ah[0..15] = 0
0x1d25d  for plane in 1..4: for r in 0..15: 2A9Ah[r] |= sprite_word         ; 佔用位圖
0x1d279  for r: ax = w[r]; ax |= (ax << 1) | (ax >> 1); w[r] = ~ax           ; 膨脹後反相
0x1d29e  for plane, r: [2A9Ah+20h] = mask[r] & tile_word                     ; AND 背景
0x1d2c9  for 40h words: [var_2] = [2A9Ah+20h] | sprite_word                  ; OR 精靈
0x1d2e2  sub_1D1C6(0Ah, dest, seg)                                           ; 當一般磚塊畫出去
```

也就是「把精靈四個平面 OR 成佔用位圖 → 左右各膨脹一像素 → 反相當 AND 遮罩 →
`(磚塊 AND 遮罩) OR 精靈`」。膨脹範圍內、精靈自己沒用到的像素會變成黑色，
這就是標記四周那一圈外框。合成結果先寫進精靈段的第 `0x0A` 塊暫存磚，再照一般磚塊畫。

**位移是在 little-endian 的 16-bit word 上做的**，而畫面上左半 8 像素是低位元組——
所以 `<<1`／`>>1` 不會跨越位元組邊界，第 7 欄與第 8 欄之間不互相膨脹。
先照「一整列 16 像素」實作時，原版畫面上剛好有一個像素對不上（255/256）；
補上這條邊界規則之後是 256/256。

### 資料側驗證：從原版畫面反解狀態（`已證實`）

`tools/solve_outdoor_camera.py` 把畫面上 12×6 格的像素對回磚塊編號，
再用格子陣列解鏡頭，最後逐格試合成解出標記所在與動畫畫格。對
`town-outdoor-move-run1` 的 94 張畫格：

- 22 張是戶外畫面，**每一張的鏡頭都是唯一解**；其餘 72 張不是戶外畫面。
- 標記不一定在正中格：`word_2DF36`／`word_2DF38` 是它在視窗內的欄／列偏移。
  這一輪量到的序列是鏡頭 (57,8) 偏移 (0,0) → 偏移 (0,1) → 鏡頭 (58,8) 偏移 (0,1)
  → (1,1) → 鏡頭 (58,9) 偏移 (1,1) → (0,1)。
  **隊伍先在視窗內走，走到一定位置鏡頭才跟著捲一格**，兩者要分開記。
- 動畫畫格 0、1、2、3、4 全部出現過，與來回規則一致。
- 圖示列是看情境出現的：站在門口的畫格有 `KOLMPICS[5]`（DOOR），
  走開之後整格是底圖紅磚，連外框都沒有。

收據 `docs/verification/town-ui/outdoor-camera-solve.json`。

### remake 對拍

`docs/verification/remake-parity/plan-town-outdoor.json`：21 對逐畫面對拍全過，
允許區只有原版的滑鼠游標。排除兩張原版正在重繪的畫格（隊員格／徽章／日期框還沒畫完）。

### 還沒查的

鏡頭跟隨的確切條件（視窗內走到第幾格才捲動）、斜走鍵、`word_2DF48 == 5` 那組標記
用在哪個畫面、以及 `[bx+6AE4h]` 這個逐格旗標把背景換成磚塊 100 的時機。

## RE-061：城鎮的門座標表、建築配對，以及門口狀態

### 門的判定（`已證實`）

`sub_10000:0x106AB` 把 `TOWNn.0` 的 payload 3 讀進 DGROUP 位移 `4430h`
（IDA 線性位址 `0x32300` ＝ `DGROUP 0x2DED0 + 0x4430`）。`0x10A6D` 起的迴圈說明版面：

```
word_39A4E = word_2FB50 + word_2DF36          ; 隊伍地圖 X ＝ 鏡頭 X ＋ 標記欄偏移
word_39A54 = word_2FB56 + word_2DF38          ; 隊伍地圖 Y ＝ 鏡頭 Y ＋ 標記列偏移
for idx = 0, 2, 4 … while idx <= byte_32320 * 2:
    if [4430h + idx + 47h] == 隊伍X and [4430h + idx + 48h] == 隊伍Y:
        word_2FBC2 = idx                      ; ＝ 門序號 × 2
        sub_1198E()
```

| payload 3 位移 | 內容 |
|---|---|
| `0x20` | 門數（迴圈是 `<=`，實際讀到門數 ＋ 1 筆） |
| `0x27 + 2k` | 第 k 個城門在**世界地圖**上的 X／Y，由 `word_2DF62` 選（TOWN7 有 10 個，其餘 1 個）|
| `0x47 + 2i` | 第 i 個門的 X／Y |

**掃門迴圈接在移動後面**，所以「站在門的格子上」不等於「門口狀態」——
剛從建築物走出來時隊伍就在門的座標上，畫面仍是地圖。這一點由原版畫格證實：
`town-outdoor-move-run1` 的 068–076 站在 (57,8)（旅店門）卻顯示地圖與單一 DOOR 圖示。

### 建築的四份資料是同一個索引推出來的（`已證實`）

`sub_1198E` 對門口狀態做的事：

```
sub_11302(word_2FBC2 + 3)      ; 建築門面圖
word_2DF3C = 0                 ; 清空圖示列
sub_11703(2)                   ; DOOR
sub_11703(0Fh)                 ; U-TURN
var_2 = sub_11722(3)           ; 等玩家選；選 DOOR → sub_11A93() 進去
```

`sub_11302` 依索引奇偶決定貼圖矩形：奇數是 `(13, 58, 37, 154)` ＝ 螢幕
(104,58)–(296,154)，正好是地圖視窗；偶數是 `(1, 40h, 0Ch, 80h)` ＝ (8,64)–(96,128)，
正好是旅店老闆肖像的位置。`sub_11722` 畫圖示時是 `KOLMPICS[id + 3]`，
所以 DOOR（id 2）是 `KOLMPICS[5]`、U-TURN（id 15）是 `KOLMPICS[18]`。

因此門 *i* 對應：

| 資料 | 來源 |
|---|---|
| 門面圖 192×96 | `TWN{n}PICS[2i + 3]` |
| 人物肖像 88×64 | `TWN{n}PICS[2i + 2]` |
| 建築名與人物名 | `TOWNn.0` 的 payload `i + 4`（索引 ≥ `0x14` 再加 1） |

文字是「長度前綴 ＋ 末字元設高位元」：payload 9 的位移 0 是 `0D "Halfway Hous" E5`
（`E5` ＝ `'e' | 0x80`），位移 29 是 `Devin Torlock`——與旅店畫面標題框的兩行相同。

### 跨城交叉檢查

八座城的門數與 `TWN{n}PICS` 的偶奇配對數逐一相等：TOWN1 16／16、TOWN2 14／14、
TOWN3 12／12、TOWN4 12／12、TOWN5 14／14、TOWN6 12／12、TOWN7 22／22。
TOWN0 是野外地圖，門數 0。

TOWN7 的門 21（20, 36）有門面圖 45 與肖像 44，文字 payload 是全域索引 26，
在續卷 `TOWN7.1`（RE-165）。其餘 21 個門的文字在 `TOWN7.0` 的 0–25。

### 原版觀察與對拍

新增 oracle 情境 `town-enter-building`：離開門口再走回來。畫格 071 證實門口狀態——
地圖視窗換成 `TWN7PICS[13]`（除滑鼠游標外逐像素相同）、圖示列變成
`KOLMPICS[5]` 白框與 `KOLMPICS[18]` 藍框兩格。remake 的門口狀態對這一張畫格
逐畫面對拍通過，允許區只有滑鼠游標。

### 還沒解出來的：建築內文

畫格 072 顯示按下 DOOR 之後是**旅店那張版面**：肖像在 (8,64)、標題框兩行是
payload 9 的兩個字串、對話框是一段敘述文。那段敘述文**不以明文存在任何原始檔裡**——
`Once inside`、`fortress`、`counter`、`Presently` 等字在 75 個原始檔中全部零命中，
連 `TOWNn.0` 的 payload 也沒有。payload 9 的 2,049 byte 大半是零，
像是商店欄位而不是文字。**下一步是解這套文字編碼**；在那之前不實作進入建築。

## RE-062：城鎮文字是 5-bit 打包的——9,515 行全部解出

### 先排除的三條路

建築內文在**任何原始檔裡都沒有明文**：`Once inside`、`fortress`、`counter`、
`Presently` 這些字在 75 個檔案中全部零命中。接著試過的也都零命中：

| 問法 | 範圍 | 結果 |
|---|---|---|
| 全檔 XOR 1–255 | 75 個原始檔 | 零命中 |
| 全檔位移 ±1–255 | 同上 | 零命中 |
| 5／6 bit 打包，固定字母表 | 整檔、未定起點 | 零命中 |
| 掃 `and ..., 1Fh` 找解碼器 | 全部 338 個函式 | **一個都沒有** |

最後一列值得記下來：**解碼器不存在於 KOLTOWN.EXE 的這個形式裡**，
所以「找解碼器再讀格式」這條路在這裡走不通，得由資料自己說話。

### 三個文字庫（`已證實`）

`sub_1A8FD(記錄號, 文字庫)` 依 `0x0D` 分隔取第 N 段，是全遊戲的訊息入口
（KOLTOWN 裡有 331 個呼叫點）。文字庫是 archive 的 payload，LZW 解碼後才是明文：

| 檔案 | payload | 長度 | 內容 |
|---|---|---|---|
| `KOLDATA` | 1 | 6,486 | 395 筆城鎮／戰鬥 UI 訊息 |
| `BOOKDATA` | 1 | 2,674 | 73 筆書本 UI 與工作人員名單 |
| `ENDTXT` | 0 | 3,381 | 18 筆結局敘事 |

標記語法：`~Vxx`／`~Hxx` 是十六進位的垂直／水平座標，`~Cxx` 是顏色，
`@` 是換行，`|X` 是代換記號（`sub_1A8FD` 在 `0x1A961` 處理 `7Ch` ＝ `|`）。

### 建築內文的版面（`已證實`）

用畫面上的原文當 crib 去掃**位元偏移**，在 `TOWN7.0` payload 9 的位移 129 命中
`ONCE INSIDE THE WALLS`。命中點全部落在 `16k + 1`，而 15 byte × 8 ÷ 5 ＝ **24**，
正是城鎮對話框的欄數——版面因此確定：

```
位移 128 起，每 16 byte 一格：
  byte 0      這一格的字元數（1…24）
  byte 1…15   24 個 5-bit 字元，MSB-first
```

一格就是畫面上的一行。字元表只有 32 個位置，所以小寫是預設、大寫靠一個記號：

| 值 | 意義 | 依據 |
|---|---|---|
| 0 | 空白 | 13.74%，最高頻 |
| 1–26 | a–z | 頻率與英文吻合（e 9.2%、t 6.2%、o 6.7%、j 0.11%、q 0.06%）|
| 27 | `"` | 常結束整格，其後最常接大寫記號（開引號）|
| 28 | `,` | 其後接空白或大寫記號 |
| 29 | `.` | 其後最常接 `"`，其次是句尾 |
| 30 | 跳脫記號 | 3.70%，見下表 |
| 31 | `'` | 後面幾乎只接 s／t（`'s`、`'t`）|

跳脫之後是同一顆鍵的 shift 位置，與打字機一致：

| 序列 | 符號 | 證據 |
|---|---|---|
| `[30]` ＋ 字母 | 轉大寫 | 每句開頭與專名 |
| `[30][28]` | `;` | `me; all that shuffling` |
| `[30][29]` | `:` | `reads:`、`specialty:`、`Yelthusa: Tleslass` |
| `[30][30]` | `-` | `well-dressed`、`low-roofed`、`run-down`（49 例）|
| `[30][31]` | `?` | 句尾與引號前 |
| `[27][27]` | `!"` | `says"Hi, Fighter!"`、`"Welcome to Kazhad!"` |

套上完整符號表之後，9,515 行**沒有任何未定的跳脫序列**。

驗證：`TOWN7.0` payload 9 的前八格解出

> Once inside the walls／of the small fortress／you approach the larger／
> of two buildings.you／enter and stand at a／scarred wooden counter.／
> Presently a man appears／from a back room.

與原版畫格 072 的對話框逐行相同；第 48–51 格解出的正是旅店老闆那段開場白。

### 訊息的分組與畫面規則（`已證實`）

**一則訊息固定 4 格 ＝ 64 byte**，對話框一次顯示兩則（八行）。半途之家的訊息 0 與 1
合起來正是進門那段敘述，訊息 10 起是店主的十幾種反應，每則自成四行、語意完整。

畫面規則由原版畫格 072 的八行逐格讀回比對出來，只有兩條：

| 資料 | 畫面 |
|---|---|
| `.` | `.` ＋兩個空白，且下一個字母轉大寫 |
| `,` | `,` ＋一個空白 |

套上之後八行與原版**逐字相同**（`of two buildings.you` → `of two buildings.  You`）。
資料裡已有的空白照留，所以 `,␣` 會變成 `,␣␣`——與原版畫面一致。

### 還沒定案的

- **引號前後的空白**：`says␣[30][27][30]hi…` 在畫面上是 `says"Hi, …`，
  引號前那個空白被吃掉。符號數與畫面字數對得上（21 個符號扣掉 3 個跳脫記號 ＝ 18 字），
  所以是位置規則而不是解碼錯誤。
- **610 個略過的格**（總格數 10,125 的 6%）：字數 byte 超出 24，那些位置不是文字格，
  多半是同一份記錄裡的商店或數值欄位。已逐格列在收據裡，不是默默丟掉。

### remake 對拍

`docs/verification/remake-parity/plan-town-building.json`：半途之家的進門畫面
（肖像 `TWN7PICS[12]`、標題框兩行、對話框八行、圖示 `KOLMPICS[4]`）對原版畫格 072
逐畫面對拍通過，允許區只有滑鼠游標。畫面完全由三份 typed data 組出來，沒有寫死的字串。

### 產出

`tools/extract_town_text.py` → `assets/original-derived-data/town-text.json`：
七座城、101 棟建築、**9,515 行**。這是繁體中文化真正要翻的城鎮文字母體。

## RE-063：城鎮文字的繁體中文化——布瑞提爾 21 棟建築

原文的斷行是原版 24 欄的結果，中文模式一行只有 22 個 16×18 字格，所以譯文自己帶斷行，
不在執行期做斷字。譯文表 `docs/i18n/town-zh-Hant.json` 的結構是「城／門／欄位」，
欄位是建築名、人物名與進門敘述。

- 布瑞提爾（TOWN7）21 棟建築的名稱、人物與進門敘述共 168 行已翻好。
- `internal/town/i18n.go` 把譯文套進進門畫面：沒有譯文的欄位保留原文，
  畫面不會出現空白。
- 字模表 371 → **770 字**；文字安全矩形檢查 125 → **286 項**全過
  （新增標題框置中寬度、對話框行寬與行數）。
- 英文模式不受影響：十二份對拍收據 203 對全過。

還沒翻的：其餘六座城的 80 棟建築、建築內的後續對話（每棟十幾則）、
以及 `KOLDATA`／`ENDTXT` 兩份 UI 文字庫。

## RE-064：解碼器讀出來了——RE-062 的字元表由統計升級為已證實

RE-062 的字元表是用畫面 crib 加上下文統計反解的，當時掃 `and ..., 1Fh` 找不到解碼器。
這一輪換個入口找到了：從 `sub_11A93` 裡「和 0x40／0x80 有關的算式」往下追。

### `sub_14234(位移, 旗標)`：訊息繪製迴圈（`已證實`）

```
if 旗標 == 0: sub_1452D()                 ; 先清空對話框
word_349AC = 0
loop:
    sub_1B94F(1CF4h + word_349AC + 位移, 0)   ; 解一格文字進緩衝區 2D50h
    word_2DF14 = 0Dh                          ; 螢幕 byte 欄 13 ＝ x 104
    sub_1A8FD(0, 2D50h)                       ; 畫那一行
    word_2DF16 += 8                           ; 行距 8
    word_349AC += 10h                         ; 下一格，16 byte
while word_349AC < 40h
```

`1CF4h` 就是 `byte_2FBC4`（DGROUP 0x2DED0 + 0x1CF4 = 0x2FBC4）。迴圈上限 `40h` ＝ 64，
每格 `10h` ＝ 16——**一則訊息剛好 4 格**，與 RE-062 從資料反解的完全相同。
呼叫點傳進來的位移都是 0x40 的倍數：`0x80`／`0xC0` 是進門敘述的兩則，
其餘出現過 `0x100`…`0x540`，以及一個由 `add [bp+var_6], 40h` 算出來的變動值。

### `sub_1B94F(位址, 模式)`：5-bit 解碼器（`已證實`）

輸出緩衝是 `2D50h`，界線 `2D68h`——差 `18h` ＝ **24 個字元**，正是對話框欄數。
取位元的迴圈是 `test [si],dl` ＋ `rcl al,1` ＋ `ror dl,1`（MSB-first，每次 5 位元），
所以掃 `and ..., 1Fh` 當然找不到——**它根本沒有用遮罩**。

`ah` 是跳脫狀態（0 或 FF），逐值的處理：

| 值 | 未跳脫 | 已跳脫 |
|---|---|---|
| `0` | 空白（**不動跳脫狀態**）| 同左 |
| `1`–`1A` | `al \| 60h` ＝ 小寫 | `al \| 40h` ＝ 大寫，跳脫關閉 |
| `1B` | `!` ＋兩個空白，跳脫**打開** | `"`，並**往回刪掉前面的空白** |
| `1C` | `,` ＋一個空白 | 原始 byte `1Ch`（原版字型的自訂字符）|
| `1D` | `.` ＋兩個空白，跳脫**打開** | `:` |
| `1E` | 跳脫記號本身，不輸出 | `-` |
| `1F` | `'` | `?` ＋兩個空白，跳脫**保持打開** |

RE-062 用統計猜的七個符號**全部命中**。兩件當時列為「還沒定案」的也一併解開：

- **引號前的空白為什麼消失**：`FF1Bh` 那條分支有 `dec di / cmp [di],20h / jz` 的迴圈，
  它把輸出尾端的空白往回刪掉再寫 `"`。
- **`[1B][1B]` 為什麼是 `!"`**：第一個 `1B` 給 `!` 與兩個空白並打開跳脫，
  第二個在跳脫狀態下變成 `"` 並把那兩個空白吃回去。

因此 `s a y s _ [1E] [1B] [1E] h i [1C] [1E] f i g h t e r [1B] [1B]` 解出來是
`says"Hi, Fighter!"`——與原版畫面**逐字元相同**。

### 修正

抽取器改成照解碼器實作，`display` 不再另外補空白。先前兩個實作錯誤：
空白被誤寫成會清掉跳脫狀態（於是 `.  ` 之後的 `"` 變成 `!`），
以及刪空白時把兩個空白當成一個元素而刪不掉。9,515 行重解之後沒有任何未定跳脫序列。

## RE-065：城鎮地形擋路、地圖邊界的城門提示，以及圖示列的生命週期

固定輸入 `KOLTOWN-unpacked.EXE` SHA-256 `01f6f9a9…d1d2`，IDA Pro 9.4
`ida-pro-9.4-idapython:locked-v1`，探針 `tools/ida_probe_koltown_world_map.py`。

### 地形擋路是磚塊編號的位元圖（`已證實`）

移動之前，`sub_10000:0x1082D` 先算出目的地那一格：

```
ax = (dy + word_2DF38) * 12                  ; dy ＋ 標記列偏移
bx = dx + 1Dh + ax + word_2DF36              ; dx ＋ 標記欄偏移；1Dh ＝ 列 2 欄 5
al = [bx + 2A48h]                            ; 畫面上 12×6 格的磚塊快取
mask = [(tile & 7) + 5Eh]                    ; DGROUP 0x5E ＝ 01 02 04 08 10 20 40 80
if [(tile >> 3) + 4430h] & mask: jmp 10A6D   ; 不能走，整段移動作廢
```

`4430h` 是 `TOWNn.0` payload 3 載入的位址（RE-061），所以**位移 0x00–0x1F 是
「磚塊編號 → 不可通行」的位元圖**，一個 bit 一個磚塊、LSB 先。0x20 起是門數，
與既有版面接得上。

交叉檢查兩項：TOWN0（野外地圖）的位元圖**全為零**，也就是沒有任何磚塊擋路；
七座城各擋住 125–141 個磚塊編號，落在地圖上是 723–2,041 格。
八座城**全部 103 個門的座標都落在可通行的磚塊上**——踩不到的門是不會有的。

### 夾限的是鏡頭，不是隊伍（`已證實`）

移動之後 `0x1093D` 起把 `word_2FB50`／`word_2FB56` 夾限在四個界限之內，
每夾一次就把 `word_39A4E` 加一。夾限發生時：

```
word_2FBC2 = 0FFFFh
word_345DA = sub_1198E()
if word_345DA != 0: word_2DF60 = 1; 回移動迴圈          ; U-TURN
else:                                                    ; DOOR：離開城鎮
    word_2DF68 = word_2DF66 = 0; word_2DF6A = word_2DF6C = 3Fh
    word_2FB50 = [4430h + 27h + 2k]; word_2FB56 = [4430h + 28h + 2k]
    sub_29004()                                          ; 載入 town0 的野外地圖
```

夾限的是鏡頭，隊伍位置是鏡頭加上 0…1 的標記偏移，所以**隊伍最遠可以站到界限＋1**。
四個界限來自角色記錄（`word_39A52` 基底的位移 0x14／0x15／0x17／0x18）；
兩個上限都是 0 時整組換成 0…63，也就是新角色拿到的是完整 64×64。

`sub_1198E` 是門口與城門共用的同一支程序，差別只在 `word_2FBC2`：
不是 0FFFFh 就畫 `sub_11302(word_2FBC2 + 3)` 的建築門面圖，是 0FFFFh 就畫
`sub_1103F(22h)` ——MISCPICS 的圖 0，192×96，正好是地圖視窗（RE-013）。
說明書把它描述成「地圖會換成林地中的布雷特爾圖像」，兩邊對得上。

### 圖示列是一個會被清空重建的堆疊（`已證實`）

- `sub_11703(id)`：`icons[word_2DF3C++] = id`，表在 DGROUP 0x2DAE。
- `sub_11722(arg)`：逐格畫 `sub_1103F(icons[i] + 3)`，白框畫在 `word_2DF3A`；
  `arg == 1` 只重畫就回來，其餘進等待迴圈。
- `sub_1449C()`：`word_2DF3C = 0`、`word_2DF3A = 0`，再 `sub_1103F(2)` 重畫地圖視窗。

於是四個轉換都定下來了：

| 時機 | 圖示列 |
|---|---|
| 移動之後掃門落空（`0x10B0B`）| 清空，並重畫地圖視窗 |
| 踩到門或鏡頭被夾限（`sub_1198E`）| 清空 → DOOR → U-TURN，白框回第一格 |
| 選 U-TURN | `sub_1449C()` → DOOR，只剩一格 |
| 從建築物出來（`0x10C32`）| 先清空 → DOOR，只剩一格 |

`<`／`>`（`0x2C`／`0x3C`、`0x2E`／`0x3E`）在地圖迴圈與門口迴圈都會移動白框並繞回，
條件都是圖示列非空。

### 原版觀察與對拍

新增 oracle 情境 `town-map-edge`：從旅店門口往東兩步再一路往北走到地圖上緣
（路徑由格子陣列與剛解出的位元圖算出），再多按一次方向鍵、白框移到 U-TURN、回地圖。
`tools/solve_outdoor_camera.py` 對這一輪 124 張畫格反解，**每一張戶外畫格的鏡頭都是唯一解**，
序列是 (58,5)→(58,4)→(58,3)→(58,2)→(58,1)→(58,0)，標記偏移固定 (0,1)。
畫格 118／119 不是戶外畫面（換成林地圖），120 之後回到 (58,0) 且圖示列剩一格 DOOR。

remake 對拍 `docs/verification/remake-parity/plan-town-edge.json`：四對逐畫面全過，
允許區只有原版的滑鼠游標。玩家路徑 `docs/verification/player-path/town-edge.json`
用同一串按鍵走完 13 步，其中兩步與已對拍截圖逐 byte 相同。

### 還沒實作的

選 DOOR 之後的野外地圖本身。`sub_29004` 已經讀出輪廓：`word_2DF2C = 0`、
載入 `town0` 的 payload 3 與 4、標記固定在視窗的 (3,3)、八方向移動、
偏移在 0…7 之間繞回時鏡頭走 `word_322F6`（初值 1），並先掃六名隊員記錄的
位移 0x1BA 取最大值（沒有就 20）當旅行速度。remake 目前把「在城門選了 DOOR」
記成 `Session.LeftTown`，交給上層，不假裝已經走出去。

## RE-066：世界地圖的城鎮記錄——七座城的位置、界限、三字母代碼與磁碟

`sub_29004` 把 `TOWN0` 的 payload 3 讀進 `byte_2FBC4`（DGROUP 位移 `0x1CF4`）。
迴圈 `0x294A8` 逐一比對 22 筆 16 byte 的記錄；座標吻合就設 `word_2FBC2 = i` 進城。
`sub_29CA3` 把那一筆記錄拆開（`已證實`，位移直接來自反組譯）：

| 記錄位移 | 寫進 | 意義 |
|---:|---|---|
| +0／+1 | — | 這個地點在世界地圖上的 X／Y |
| +2 | — | 索引（城鎮 10–15、礦坑 0–9）|
| +3／+4 | `word_2FB50`／`word_2FB56` | 進城之後的鏡頭座標 |
| +5／+6 | `word_2DF68`／`word_2DF6A` | 城鎮地圖的 X 界限 |
| +7／+8 | `word_2DF66`／`word_2DF6C` | 城鎮地圖的 Y 界限 |
| +9…+11 | `byte_349AE`…`byte_349B0` | 三字母代碼 |
| +12／+13 | — | 磁碟代號；`word_3B266 = [+13] - 30h` |

結尾是：

```
word_2DF36 = word_2DF38 = 0
word_2DF2C = word_2FBC2 + 1
if word_2DF2C > 6:
    word_2DF62 = word_2DF2C - 7     ; 入城點索引
    word_2DF2C = 7
```

也就是**記錄 i 對應 `TOWN{i+1}`**，而記錄 6 之後全部落在 `TOWN7`，
用入城點索引 0–9 區分——這正好解釋 RE-061 量到的「TOWN7 有 10 個入城點」。

解出來的十六筆有資料的記錄：

| 記錄 | 世界座標 | 代碼 | 城鎮地圖界限 | 對應 |
|---:|---|---|---|---|
| 0 | (59, 37) | `BRT` | 0–63 × 0–63 | TOWN1 |
| 1 | (51, 4) | `HTN` | 0–63 × 0–63 | TOWN2 |
| 2 | (15, 10) | `THM` | 0–63 × 0–63 | TOWN3 |
| 3 | (6, 29) | `POT` | 0–63 × 0–63 | TOWN4 |
| 4 | (37, 38) | `SHL` | 0–63 × 0–63 | TOWN5 |
| 5 | (24, 57) | `OLN` | 0–63 × 0–63 | TOWN6 |
| 6–15 | 十處 | `MIN` | 各 16×16 一塊 | TOWN7 的入城點 0–9 |

十個礦坑把 `TOWN7` 的 64×64 地圖切成 16×16 的十六宮格中的十塊
（記錄 6 是 0–15 × 0–15、記錄 7 是 16–31 × 0–15，依此類推）。
說明書寫的 `Trollsbane, BRT` 就是這裡的三字母代碼。

### 城名

代碼配上城鎮對話裡的一手證據，六個名字全部對上：

- `BRT` ＝ Brettle（TOWN1 的「Fortress of Brettle」）
- `HTN` ＝ Htron——TOWN7 門 3 的台詞「south is Brettle, west is Thimblewald and
  the Hobe, north is Htron」，配上世界座標 (51, 4) 在最北。
- `THM` ＝ Thimblewald——同一句話說它在西邊，座標 (15, 10) 也在西北。
- `POT` ＝ Poitle's Lock（TOWN4 門 3 明寫 "Poitle's Lock"，門 11 是 Lockkeeper）
- `SHL` ＝ Shellernoon（TOWN5 門 0「Lord of Shellernoon」）。
  **原版資料一律拼作 Shellernoon**，說明書的 `Shellemoon` 是異拼；一手資料為準。
- `OLN` ＝ Olanth（TOWN6 門 0「The Abbey of Olanthen」）
- `MIN` ＝ 礦坑，也就是 the Hobe（TOWN7 門 0「The Hobe's Main Gate」）

### 野外地圖的其他版面

同一份 payload 3 裡：位移 `0x200 + 磚塊編號` 是逐磚塊的一個 byte；
`0x300` 起 32 byte 是野外的不可通行位元圖（查法與城鎮相同，只是基底不同）；
`0x323`／`0x33B` 各 24 個 byte 是特殊地點的 X／Y，命中會呼叫 `sub_2B0FF(i)`。

野外的移動有**次格座標**：`word_2DF36`／`word_2DF38` 在 0…7 之間繞回，
繞回時世界座標才走 `word_322F6`（初值 1）。隊伍標記是 2×2 像素的點，
畫在視窗第 3 列第 5 欄那一格內、偏移 `次格座標 × 2` 像素——
由 `town-leave-run1` 的畫格量到：按一次方向鍵，點只移動兩個像素，地圖不動。

## RE-067：城鎮居民的話題系統——LISTEN 與 MOUTH 怎麼挑訊息

RE-064 解出了文字怎麼存，但沒解出「哪一則什麼時候出現」。這一輪從
`sub_11A93` 的圖示分派往下追，整套機制都出來了。

### 圖示分派（`已證實`）

`sub_11A93` 建築內迴圈的分派表（`0x13D06` 起）與 `sub_11703` 推進圖示列的
編號對得上。圖示畫的是 `KOLMPICS[編號 + 3]`：

| 編號 | KOLMPICS | 圖 | 跳往 |
|---:|---:|---|---|
| 1 | 4 | 手按鍵（SPACEBAR）| — |
| 2 | 5 | 門（DOOR）| `0x13D64` 離開 |
| 3 | 6 | 嘴（MOUTH）| `0x1223B` 輸入問題 |
| 4 | 7 | 耳（LISTEN）| `0x1254E` 聽傳聞 |
| 5 | 8 | 床（REST）| `0x1264E` |
| 6 | 9 | 人（COMPANION）| `0x12903` |
| 0x11 | 20 | 鏡（MIRROR）| `0x13CF6` → `sub_15ABF` 角色資料 |

### 六個話題槽（`已證實`）

每棟建築的 payload 位移 `0x17`…`0x1C` 是六個 byte：**低 6 bit 是話題碼、
高 2 bit 是類別**。命中第 n 槽就顯示訊息 `20 + n`（`sub_14234(580h + n*40h, 0)`）。

### LISTEN

```
sub_14234(500h, 0)                     ; 訊息 18：問話的敘述
n = sub_1B5A8(6) - 1                   ; rand(6)：隨機挑一個起點
if (payload[17h + n] & 3Fh) != 0: 換下一格   ; 有關鍵字的槽要用 MOUTH 問
if [1AA4h + n] != 0: 換下一格          ; 這個槽已經講過
[1AA4h + n]++
sub_1A8FD(9Ah + (payload[17h + n] >> 6), KOLDATA)   ; 依類別選開場白
sub_14234(580h + n*40h, 0)             ; 訊息 20 + n
```

找不到就 `n--`（繞回 5），回到起點還沒找到就講 KOLDATA 記錄 `0x2E`／`0x5B`
（`"Any other gossip?"`／`"Not lately."`）。**LISTEN 只講話題碼為 0 的槽**——
掛了關鍵字的槽要玩家用 MOUTH 問到那個字才會講。`0x1258C` 是 `jz` 才往下走，
非零就換下一格；把這個條件讀反會讓 LISTEN 講出應該要問才有的內容。

`[1AA4h + n]` 這六個旗標在進門時清零（`sub_11A93:0x11AB6`）。
KOLDATA 記錄 `0x9A`…`0x9D` 是四句開場白：
`"What do you know?"`、`"How are things?"`、`"Any news in town?"`、
`"What news have you of the world?"`。

### MOUTH

```
sub_14234(500h, 0)                     ; 訊息 18
sub_1B5C8(2E3Ah, 17h)                  ; 讀入最多 23 個字元
整串轉小寫
for var_2 = 0; var_2 < 100h; var_2 += 4:
    sub_1B94F(0D39Eh + var_2, 1)       ; 解出一個關鍵字（最多四個字元）
    if 輸入的任何一個詞以這個關鍵字開頭:
        碼 = [0D39Eh + var_2 + 3]
        for n = 5 downto 0:
            if (payload[17h + n] & 3Fh) == (碼 & 3Fh):
                sub_14234(580h + n*40h, 0)     ; 訊息 20 + n
                回主迴圈
        who = [0D39Eh + 1C0h + (碼 & 3Fh)]
        if who != 0FFh and 城號 != 7:
            「I heard <who> talking about <that/them/him>.」
sub_14234(540h, 0)                     ; 訊息 19：我什麼都不知道
```

比對是**字首比對**：關鍵字最多四個字元，玩家輸入以空白分詞後逐詞比對。

### `sub_1B94F` 的 mode 1（`已證實`）

RE-064 讀的是 mode 0。mode 1 不一樣，差別全在 `0x1B962` 起那幾行：

| | mode 0 | mode 1 |
|---|---|---|
| 字數 | 第 0 個 byte 整個 | 第 0 個 byte 的**高 4 bit** |
| 位元流起點 | 第 1 個 byte 的 MSB | **第 0 個 byte 的 bit 3** |
| 跳脫狀態 | 關 | **開**（首字大寫）|

### payload 20 的版面（`已證實`）

`sub_10000:0x106C9` 把 `TOWNn.0` 的 payload 20 讀進 DGROUP 位移 `0xD39E`：

| 位移 | 內容 |
|---|---|
| `0x000 + 4i` | 64 筆關鍵字：三個 byte 的 mode 1 字串 ＋ 一個碼 byte |
| `0x100 + 8i` | 16 個人名，同樣是 mode 1 |
| `0x1C0 + 話題碼` | 這個話題該去問誰（人名索引，`0xFF` ＝ 沒有人知道）|

七座城共 305 個關鍵字，全部是四字元以內的字首，而且**按字典序排好**：
`aklo`、`band`、`bron`、`butl`、`dark`、`duke`、`elro`、`elve`…
人名解出來是 `benjamin`、`elmu`、`friar huxley`、`sir celegorn` 等，
與門的人物名對得上。

### 交叉檢查

101 棟建築共 **409 個非空話題槽**：每一個的話題碼都在該城的關鍵字表裡找得到，
而且每一個都有對應的訊息 `20 + 槽號`。**零例外。**

抽取器 `tools/extract_town_keywords.py` → `assets/original-derived-data/town-keywords.json`；
三份 UI 文字庫另由 `tools/extract_ui_text.py` 抽成 `ui-text.json`
（KOLDATA 395、BOOKDATA 73、ENDTXT 18 筆）。

### 招呼語（`已證實`）

讀完進門敘述按空白鍵之後（`sub_11A93:0x12017`）：

```
tier = sub_14371() / 6                 ; 聲望
if tier > 3: tier = 3
if tier != 0:
    sub_14234(700h + tier*40h, 1)      ; 訊息 26 + tier → 27／28／29
else:
    idx = [39A52 + 1Ah] << 7           ; 角色記錄位移 0x1A ＝ 性別
    if [39A52 + 1A0h] != 0: idx += 40h ; 會法術
    sub_14234(300h + idx, 1)           ; 訊息 10／11／12／13
```

也就是「男 ＝ 10、男法術 ＝ 11、女 ＝ 12、女法術 ＝ 13」；聲望不為零就整個換成
訊息 26 ＋ 等第。後面接 KOLDATA 記錄 45 的 `"What can I do for you?"`。
隊伍不只一人時，這一段之前還有一步先問誰開口，被討厭與被欣賞也各有訊息（RE-166）。
**這一刻白框也回到隊員身上**——進門那一段說話的是建築裡的人，所以隊員外框是藍的。

### 對拍

原版情境 `town-listen`（DOSBox-X），三對逐畫面對拍全過，允許區只有滑鼠游標：
招呼語與六格圖示列、LISTEN 的第一段（訊息 18 ＋ 開場白）、第二段（訊息 20）。
圖示列在 `y = 150…200` 這一段**逐 byte 相同**，六個圖示的順序與白框位置都對上。

## RE-068：野外地圖的畫面——版面、地形標籤與那個會閃的點

`sub_2A39B` 是野外畫面的重畫入口，矩形全部是它與 `sub_29B40` 的引數（`已證實`）：

| 元素 | 呼叫 | 矩形 |
|---|---|---|
| 底圖 | `sub_1103F(0)` | KOLMPICS 圖 0，與城鎮共用 |
| 地圖視窗 | `sub_1B7E9(67h,39h,128h,9Ah)` | (103,57)–(296,154)，與城鎮同一個 |
| 磚塊 | `sub_115D1()` | 共用同一支繪製迴圈，偏移一樣是 −5／−2 |
| 天候圖框 | `sub_1B7E9(0Fh,4Bh,50h,8Ah)` | (15,75)–(80,138)，內容區 (16,76) 64×62 |
| 標籤框 | `sub_1BA9D(0Eh,8Eh,50h,9Ch,0Fh)` | (14,142)–(80,156) |

### 標籤的兩行（`已證實`）

`sub_29B40` 把游標放在 byte 欄 2／列 0x90 與 byte 欄 3／列 0x96，各畫一筆 KOLDATA：

```
sub_1A8FD(word_2DF42 + 0D5h, KOLDATA)    ; 時段：DAWN／MID MORN／NOON／AFT NOON／TWILIGHT
sub_1A8FD(word_3499A + 0DAh, KOLDATA)    ; 地形：DESERT／RIVER／SWAMP／HILL／ROAD／FOREST／SHORE／PLAINS
```

**記錄自帶空白**（`"  DAWN ]"`），置中是靠那些空白做的；抽取時把空白去掉，
畫出來就會往左移兩個字。remake 因此另留一條「保留前後空白」的取字路徑。

地形碼由 `sub_29987` 算出來：`payload3[0x100 + 磚塊編號]` 取**最低那個 1 的位序**，
整個 byte 為 0 時是 7（PLAINS）。同一支還算出 `word_2FA2A = payload3[0x200 + 磚塊]`，
那是道路旗標，非零時圖示列會多出 ROAD 與 SIGNPOST。
時段 `word_2DF42` 是「`word_2DF40` 落在 `[12CCh + 2i]` 這五個門檻的哪一段」。

### 隊伍那個點（`已證實`）

視窗第 3 列第 5 欄那一格內，位置是「次格座標 × 2」像素；次格座標在 0…7 之間繞回，
繞回時世界座標才走一格。點是 2×2，而且**不是塗白，是把底下四個像素的 EGA 索引
與 15 互斥或**——`town-leave-run1` 的畫格量到 `0 → 15` 與 `8 → 7` 兩組對應，
後者排除了「OR 15」的解釋。它每隔幾個 tick 閃一次。

### 對拍

`docs/verification/remake-parity/plan-world.json` 四對全過：隊員格與日期框、
地圖視窗與那個點、標籤框、圖示列，允許區只有原版滑鼠游標。

### 還沒實作的：雲層動畫

`sub_2A18E:0x2A1B6` 每個 tick 把覆蓋層**整段以 16 byte 為單位向右旋轉一個位元**
（`rcr` 帶進位，從單位末端繞回開頭），再照 `(底圖 AND 遮罩) OR 覆蓋層` 合成。
旋轉範圍是 0x9B × 16 ＝ 2,480 byte，從覆蓋層起點算起正好蓋到 1-bit 遮罩的末端。
把它照「每列 64 像素繞回」或「兩列 128 像素繞回」重現，對原版畫格的最佳吻合都還差
四百個像素，**緩衝區的位元組版面因此尚未定案**。remake 目前畫的是未旋轉的合成圖，
對拍計畫用 `compare` 明寫每一對涵蓋的矩形，天候圖那一塊列在 `not_claimed`——
不是允許差異區，是還沒宣稱。

## RE-069：城門與世界地圖的座標是同一組

RE-065 讀到「在城門選 DOOR 之後 `word_2FB50 = [4430h + 27h + 2k]`」，
而 RE-066 讀到世界地圖城鎮記錄的前兩個 byte 是那個地點的世界座標。
兩張表逐一比對，**16 個入城點全部相同**：

| 城 | payload3 的 `0x27 + 2k` | 世界地圖記錄 |
|---|---|---|
| 1 | (59, 37) | 記錄 0 `BRT` (59, 37) |
| 2 | (51, 4) | 記錄 1 `HTN` (51, 4) |
| 3 | (15, 10) | 記錄 2 `THM` (15, 10) |
| 4 | (6, 29) | 記錄 3 `POT` (6, 29) |
| 5 | (37, 38) | 記錄 4 `SHL` (37, 38) |
| 6 | (24, 57) | 記錄 5 `OLN` (24, 57) |
| 7 | 十組，(30,24)…(4,3) | 記錄 6–15 `MIN`，逐一相同 |

所以那一欄不是「入城點在城鎮地圖上的位置」，而是**這個城門在世界地圖上的格子**。
進城的落點是另一組欄位（世界地圖記錄的 +3／+4，由 `sub_29CA3` 讀）。

`town-leave-run1` 那一輪的 `word_2DF62` 是 3，離開霍布之後落在 (40,23)，
與記錄 9 相同——remake 的玩家路徑走完同一串按鍵，畫面與野外對拍截圖逐 byte 相同。


## RE-070：野外走到城鎮入口——外觀圖、腳下那一格與進城的整組欄位

輸入：`KOLTOWN-unpacked.EXE`（SHA-256 `01f6f9a9…d1e2`）的 IDA Pro 9.4 資料庫，
探針 `tools/ida_probe_koltown_world_map.py` 經 `tools/run_ida_probe.sh` 於
`ida-pro-9.4-idapython:locked-v1` 執行；證據等級 `已證實`（逐指令讀出並以原版實跑對拍）。

### 走到城鎮入口那一格會發生什麼

`sub_29004` 的主迴圈在**世界座標真的變了**之後（`word_3AC5A != 0`，`0x293B7`
的分支否則整段跳過）依序做三件事：查地形擋路、掃 24 個特殊地點、掃 22 筆城鎮記錄。
第三段命中時：

```
word_2FBC2 = i                       ; 記錄編號
ax = sub_29BBB()
if ax == 0FFFFh: 離開野外迴圈（進城）
if ax == 0:      整頁重畫
else:            只重畫地圖視窗，回到等鍵盤
```

`sub_29BBB` 自己是那個提示：

```
sub_11302(payload3[0x395 + 16i] + 8) ; TWN0PICS[記錄索引 + 8]，192×96，畫滿地圖視窗
sub_1C14E()                          ; 清鍵盤緩衝區
sub_11703(2); sub_11703(0Fh)         ; DOOR、U-TURN
var_2 = sub_11722(3)
if var_2 == 2:  sub_29CA3(); return 0FFFFh          ; DOOR → 進城
sub_1449C()                                          ; 清圖示列
if word_2FA2A != 0: sub_11703(17h); sub_11703(18h)   ; 站在路上就補 ROAD、SIGNPOST
if var_2 == 0Fh: sub_11703(2); sub_11722(1); return 0FFh   ; U-TURN → 只剩一格 DOOR
```

`TWN0PICS` 有 25 張圖，全部 192×96。記錄索引 0–9 是礦坑與洞窟（圖 8–17），
10–15 是六座城（圖 18–23）；抽出來的 `twn0pics-011.png` 與原版提示畫面的
地圖視窗逐 byte 相同（差異 76 px 全部落在 DOSBox-X 的滑鼠游標上）。

### `sub_29CA3`：進城要搬的九個欄位

記錄長 16 byte，基底 `payload3[0x393 + 16i]`：

| 記錄位移 | 去向 | 意義 |
|---|---|---|
| +0／+1 | 比對 `word_2FB50`／`word_2FB56` | 這個地點在世界地圖的格子 |
| +2 | `sub_11302(值 + 8)` | 外觀圖索引 |
| +3／+4 | `word_2FB50`／`word_2FB56` | 進城之後的鏡頭座標 |
| +5／+6 | `word_2DF68`／`word_2DF6A` | 城鎮地圖的 X 界限 |
| +7／+8 | `word_2DF66`／`word_2DF6C` | 城鎮地圖的 Y 界限 |
| +9…+11 | `byte_349AE`…`byte_349B0` | 三字母代號（BRT、MIN…） |
| +13 | `word_3B266 = 值 − 30h` | 磁片編號（ASCII 數字） |

接著 `word_2DF36 = word_2DF38 = 0`（標記偏移歸零，隊伍就站在鏡頭那一格），
`word_2DF2C = i + 1`；`i + 1 > 6` 時再 `word_2DF62 = (i+1) − 7`、`word_2DF2C = 7`。
所以六座城是記錄 0–5，十個礦坑與洞窟共用 TOWN7 的地圖，用入城點 0–9 區分——
與 RE-069 由另一端（城門的離城座標）得到的對應完全一致。

### 腳下那一格是 (X, Y+1)

`sub_29987` 取地形的方式是：

```
word_2FA2A = payload3[0x200 + byte_30941]    ; 道路方向遮罩
v = payload3[0x100 + byte_30941]
word_3499A = (v == 0) ? 7 : v 最低位的 1 的位序
```

`byte_30941` 不是另外算出來的座標，而是**視窗緩衝區的第 0x29 個 byte**
（DGROUP 0x30918 + 0x29；0x29 ＝ 3×12＋5，第 3 列第 5 欄）。繪製迴圈與城鎮共用
`sub_115D1`，列偏移固定 −2，因此第 3 列畫的是 `Y + 1`：**野外的地形名稱、
道路旗標與地形擋路看的都是 `(X, Y+1)`，不是鏡頭座標那一格**。
擋路那一段讀 `viewbuf[0x29 + dx + 12*dy]` 也是同一個基底。

原版實跑印證：`world-enter-town-run1` 走到 (41,23)，標籤是 `FOREST`；
`grid[41][23]` 是磚塊 250（道路），`grid[41][24]` 是磚塊 85（森林）。
把 `Tile()` 改成 `(X, Y+1)` 之後，兩個畫面的標籤框與圖示列都與原版逐 byte 相同。

標籤本身放在 `word_3499A`，只有 `sub_297F2` → `sub_29B40` 會重畫
（`sub_29B40` 畫的是 KOLDATA 記錄 `0D5h + 時段` 與 `0DAh + 地形碼`）。
而走到城鎮入口的那一步會跳進 `sub_29BBB`，這段整個被略過——所以提示畫面上的
地形標籤停在**上一格**的地形。remake 也照這樣處理。

### 順帶讀出、還沒實作的兩件事

- ROAD（圖示 17h）與 SIGNPOST（18h）都走 `sub_29DDE`，差別是引數 0 或 1：
  `word_2FA2A` 是八個方向的道路位元遮罩，它先看目前方向 `word_2FB5E` 還通不通，
  不通就往兩側各找三格；SIGNPOST 先把目前方向記進 `word_2FBBA`，再從那裡逆時針
  掃一圈找**另一條**路。找到就設 `word_37D28 = 1` 並回傳一個模擬的方向鍵碼，
  由主迴圈當成玩家按鍵處理。`word_37D28` 設起來之後只准走道路磚塊
  （`0x2930C` 那段會把踏上非道路的一步退回）。
- `word_322F6` 是「次格繞回時世界座標走幾格」，起始 1。`0x29691` 的
  `xor word_322F6, 0Bh` 把它在 1 與 10 之間切換，而觸發它的是**鍵碼 2**，
  不是任何圖示；同一段還有鍵碼 1 直接把 `word_2FB50`／`word_2FB56` 印出來。
  兩個都是開發用的按鍵，不是玩家功能。

### 一個判讀陷阱

原版提示畫面比 remake 多一個 14×11 的白色左箭頭，位置在 (162,102)。
那不是遊戲元素，是 **DOSBox-X 的滑鼠游標**——同一輪的城門提示畫面同樣有它，
而更早的 `town-leave-run1`（游標停在別處）沒有。參考卡第 11 章寫的
「滑鼠：將箭頭移到圖示」就是這個游標。對拍計畫把它列為允許差異，不是遊戲行為。

## RE-071：道路是方向遮罩，ROAD 與 SIGNPOST 是同一支自動循路

輸入與工具同 RE-070；證據等級 `已證實`（表格逐 byte 倒出，並以原版實跑逐畫面對拍）。

### 道路表存的是八個方向

`payload3[0x200 + 磚塊編號]` 不是「這格是不是路」的布林值，而是**八個方向的位元遮罩**。
`sub_29DDE` 用 `byte_1312` 那張表取位元，四張表原樣倒出來是：

| DGROUP | 內容 | 值 |
|---|---|---|
| `0x1312` | 方向 → 位元 | `80 40 20 10 08 04 02 01`，方向 d 對應 `1 << (7 − d)` |
| `0x12F2` | 方向 → X 位移 | `0, +1, +1, +1, 0, −1, −1, −1` |
| `0x1302` | 方向 → Y 位移 | `−1, −1, 0, +1, +1, +1, 0, −1` |
| `0x12E2` | 方向 → 鍵碼 | `4800h 4900h 4D00h 5100h 5000h 4F00h 4B00h 4700h` |

方向 0 是正北，順時針數到 7 是西北；鍵碼就是 BIOS 的方向鍵掃描碼
（48h 上、49h PgUp、4Dh 右、51h PgDn、50h 下、4Fh End、4Bh 左、47h Home）。
IDA 另外命名的 `word_2F1B4`／`2F1B8`／`2F1BC`／`2F1C0` 其實是同一張鍵碼表的
第 1、3、5、7 項，也就是四個斜向。

### 選方向的規則

```
ROAD(17h)      → sub_29DDE(0)
SIGNPOST(18h)  → word_2FBBA = word_2FB5E; sub_29DDE(1)
```

- 目前方向 `word_2FB5E` 還有路就沿用；沒有就 `(dir − k) & 7`、`(dir + k) & 7`
  逐一試 k ＝ 1…3，兩側都沒有就把方向清成 0FFh。
- 引數非 0（SIGNPOST）或方向是 0FFh 時改掃一圈：由 `word_2FBBA`（沒有就 7）
  逆時針走，跳過 `word_2FBBA` 自己，取第一條有路的。SIGNPOST 因此是
  「這個路口的**另一條**路」。
- 找不到就回傳 0，什麼都不做。

### 走的那一步會先把隊伍拉回中線

正東西南北的四個方向另有一段修正：隊伍的次格座標偏離中線時改走一個斜向。
以正東為例，次格 Y > 4 就走東北、< 3 就走東南，3 與 4 視為已經在中線上。
北、南看的是次格 X，東、西看的是次格 Y。斜向方向不修正。

選定的那一步設 `word_37D28 = 1`，只准落在道路磚塊上——`sub_29004:0x2930C`
會把踏出道路的一步逐軸退回。這個旗標每次讀鍵前都清成 0（`0x29120`），
所以只作用在模擬出來的那一步。

### 圖示列的框色有三種

`sub_11722` 畫圖示列時，白框那一格是 0Fh、其餘是 9（亮藍）。但野外主迴圈自己
處理游標，`0x2973B` 與 `0x29765` 把**離開的那一格**畫成 **3（青色）**。
所以三種狀態分別是：目前這一格白、被選過又離開的青、還沒被選過的亮藍。
按下 Return 之後白框一律回到第 0 格（`0x29783`）。

### 對拍

`world-road-run1`：出城 → 往北十二步站上 (40,21)（腳下那一格是 (40,22)，磚塊 251，
遮罩 12h ＝ 方向 3 與 6）→ 連按七次 ROAD → SIGNPOST。remake 走同一串按鍵，
地圖視窗、地形標籤與圖示列在四個取樣點都與原版逐 byte 相同
（`plan-world-road`，10 對全過）。**唯一的差別是時段**：第八步時原版由 DAWN
變成 MID MORN，那是還沒實作的時間推進（`sub_297F2` 的 `word_2DF40` 倒數），
已列為不宣稱。

## RE-072：招募同伴——候選人怎麼挑、清單怎麼捲、受傷的招呼語

輸入與工具同 RE-070；`sub_11A93` 完整倒出（2,874 條指令）。
證據等級 `已證實`（清單行為由原版實跑逐畫面確認，受傷分支逐指令讀出並以資料驗證）。

### 兩個畫面

按下 COMPANION（圖示 6）之後：

1. 對話框畫 KOLDATA 記錄 392（`Look for characters on@~H0Dhard disk?`），
   圖示列換成 **KOLMPICS 10／11**——大拇指朝上與朝下，也就是 id 7 與 8。
2. 回答之後對話框改畫候選人清單，圖示列換成大拇指朝上與 U-TURN。

清單的版面就是對話框自己的字格：起點 (104, 86)、行距 8、一次八列。
反白那一列是白字，其餘是 **EGA 3（青色）**；右側第 23 格畫大字型碼位
94／95 的上下箭頭，**顏色是 EGA 4（紅色），而且兩個箭頭一直都在**，
不隨捲動位置消失（`town-recruit-list-run1` 的三個取樣點逐 byte 相同）。

上下方向鍵移動反白：**兩端都夾住，不繞回**；反白走到第八列之後清單一次捲一列。
半途之家有 11 位候選人，按 14 次向下之後停在第 11 位，再按沒有反應。

### 候選人是誰

角色檔位移 64 的 10 byte 所在地欄，與建築名稱轉大寫後的前 10 個字元相同：
`Halfway House` → `HALFWAY HO`。再比對位移 144 的三字母城鎮代碼，
並扣掉已經在隊伍裡的人。半途之家（TOWN7 入城點 3，代碼 `MIN`）因此得到
12 − 1 ＝ 11 位，與原版畫面上的 11 列逐一相同。

頭像取自存檔的 `CHARPICS`（16 × 760 byte）。16 格逐像素與 `CHARPICS.0` 的
80 張模板比對，**全部命中**，因此 typed data 記的是模板圖號；抽取器對不上就失敗。
槽位 0 命中模板 47，與旅店畫面對拍用的圖號相同。

### 受傷的招呼語

`sub_11A93:0x11F47` 讀的是**角色記錄位移 0x1B**：

```
if party[speaker].0x1B != 0:
    if byte_2FC00 & 40h: sub_1A8FD(72h)          ; 這棟建築能治療
    else: sub_1A8FD(2Bh); sub_1A8FD(2Ch)         ; "You are hurt! You should go to the abbey."
else:
    ...一般招呼語（RE-067）
```

`byte_2FC00` 是建築 payload 位移 0x3C 的旗標，bit6 就是給 REST 的那一位。
記錄 72h 是 `"Those wounds need tending."`。

資料側對得上：`CHARDATA` 位移 0x1B 只有 Poontang（1）、One tooth（1）與
Warder（20）非 0。原版招募 Poontang 之後的畫面正是那兩行，而領隊 Theodoric
（0x1B ＝ 0）進門時是一般招呼語。位移 0x1A 同樣讀出來是性別，
Moraine 與 Shyla 為 1，與 RE-067 由招呼語推出的性別一致。

### 對拍

`plan-town-recruit` 九對全過：問句、清單、反白移動、加入之後的隊員格、
標題框、招呼語與圖示列，逐 byte 相同，允許差異只有原版的滑鼠游標。
玩家路徑 `town-recruit` 14 步。

## RE-073：客棧住宿與修道院治療——價錢從哪來、存檔寫了什麼

輸入與工具同 RE-070。新增探針 `tools/ida_probe_koltown_rest_save.py`，
把 `sub_14DB1`（415 條）與 `sub_13E82`、`sub_144EF`、`sub_14D3A`、`sub_14CCF`
完整倒出，並附每一個 `sub_1A8FD` 呼叫點畫的是哪一筆 UI 記錄。
證據等級 `已證實`（價錢公式由 15 棟建築的資料與原版實跑一致確認，
存檔欄位逐指令讀出）。

### REST 是三條路，由建築旗標分岔

圖示列上的 REST 在兩種建築都會出現（`payload[0x3C]` 的 bit3 與 bit6，
見 RE-067）。按下去之後 `sub_11A93:0x1264E` 先看 bit6：

| 旗標 | 建築 | 行為 |
|---|---|---|
| bit6（0x40） | 修道院 | 治療。傷勢 0 就只講記錄 0x62，不收錢。 |
| bit3（0x08） | 客棧 | 住一晚：收錢、寫存檔、角色離隊。 |

### 修道院：每一點傷勢一個價

```
wounds = party[speaker][0x1B]
if wounds == 0: say(62h); return                 ; 0x12675
price  = wounds * payload[0x39]                  ; 0x126A3，8-bit 乘法
say(39h); say(53h); print(price); say(54h)       ; "If you need healing…it will cost you…gold, interested?"
if answer != YES: return                         ; 0x12717
if price > gold: say(56h); return                ; "Sorry, not enough gold crowns!"
gold -= price                                    ; 0x1276E
party[speaker][0x1B] = 0; party[speaker][0x9F] = 0
say(63h)
```

七間修道院的 `payload[0x39]` 是 9…12，也就是每一點傷勢 9 到 12 枚金幣。

### 客棧：價錢是 payload 的一個 16-bit 欄位

```
price = payload[0x38] << 8 | payload[0x39]       ; sub_14DB1:0x14E38
say(37h)                                         ; '"If you want to stay@'
if price == 0: say(38h)                          ; '~H0Djust grab an open room!"@'
else:
    say(53h); print(price); say(54h)
    if answer != YES: return
    if price > gold: say(56h); return
    gold -= price
```

八座城鎮共 10 間客棧，價錢 0、56、57、60、60、65、75、120。
半途之家（TOWN7 門 5）是 0x00 0x38 ＝ 56，與 `town-rest-run1` 畫面上的
「it will cost you 56 gold」相同；同一次以兩人隊伍再跑一次（`town-rest-two-run1`），
答完 `Whole party?` 之後報的仍是 56——**價錢是每人一晚的定價，不隨人數改變**。

隊伍人數大於 1 時先問記錄 0x35 `Whole party?`（`0x127C3`）。
回答 YES 就對六個槽位逐一跑住宿流程，NO 只跑目前發言的那一位。

### 金幣是角色自己的錢包

`sub_14CCF` 與 `sub_14D3A` 是同一個欄位的讀寫：角色記錄位移 0x2A、0x2B、0x2C
是**高位元組在前的 24-bit 金幣**。交易前 `sub_14CCF` 把它讀進
`word_30A6E:word_30A70`，交易後 `sub_14D3A` 寫回去。所以原版沒有共用錢包，
花的是當下那位發言者的錢。

### YES／NO 的回傳值

`sub_144EF` 推兩個圖示（7 大拇指朝上、8 朝下）之後等選擇，回傳值減 7：
**0 是 YES，1 是 NO**。價格問句、`Whole party?`、`Save character to hard disk?`
與 `Do you wish to quit?` 共用這一支。

### 住宿寫進存檔的欄位

付完錢之後 `sub_14DB1` 做的是完整的存檔（`0x14F74` 起）：

1. `int 21h/19h` 取得目前磁碟機。若不是 A:／B:（`var_A > 1`）就問記錄 0x189
   `Save character to hard disk?`；回答 NO 才 `int 21h/0Eh` 切到 A:。
2. 讀 `chardata`（16 × 0x300 byte）到緩衝區，逐槽比對前 16 個 byte 的名字，
   找到同名的槽就覆寫；找不到就用 `byte_30C20` 為 0 的第一個空槽；
   兩者都沒有就講記錄 0x64 並放棄。
3. 把當下的狀態寫進角色記錄：

   | 位移 | 內容 | 來源 |
   |---|---|---|
   | 0x2A–0x2C | 金幣（24-bit，高位在前） | `sub_14D3A` |
   | 0x2E–0x2F | 建築編號 | `payload[0x3A]／[0x3B]` |
   | 0x40–0x49 | 所在地（建築名前 10 字元轉大寫） | 建築名字串 |
   | 0x13 | 入城點 | `word_2DF62` |
   | 0x14／0x15／0x17／0x18 | 鏡頭夾限 | `word_2DF68／6A／66／6C` |
   | 0x90–0x92 | 三字母城鎮代碼 | `byte_349AE／AF／B0` |
   | 0x94 | 顯示模式 | `word_3B266` |
   | 0x97 | 城鎮編號 | `word_2DF2C` |
   | 0x99 | 城內 X | `word_2FB50 + word_2DF36` |
   | 0x9C | 城內 Y | `word_2FB56 + word_2DF38` |

4. `rep movsw` 把 0x300 byte 的角色記錄複製進緩衝區的那一槽，寫回 `chardata`；
   接著用同一個槽號（× 0x2F8）把 `steedpic`、`charpics`、`shldpics`
   三份 16 × 0x2F8 的圖檔一起改寫。
5. `party[slot][0] = 0`、`word_2DF2A -= 1`——**住宿存檔會把角色移出隊伍**。
   隊伍空了之後 `0x128AA` 問記錄 0x36 `Do you wish to quit?`，
   回答 YES 就 `sub_2DB2A("kolbook.exe", 0)` 交棒回書本程式。

這一串就是原版唯一的存檔入口：**住宿即存檔即離隊**。

### 資料側的三個交叉驗證

把上表拿去讀原版的 `CHARDATA` 就對得起來，而且對出兩件原本不知道的事：

* **0x2E／0x2F 就是建築 payload 的 `record_id`。** 14 名角色中 12 名是 86（0x56 ＝
  半途之家）、`place` 欄是 `HALFWAY HO`；另外兩名是 14（0x0E ＝ 巨魔剋星客棧）、
  `TROLLSBANE`。與建築 payload 讀出來的 `record_id` 逐一相同。
* **0x97／0x13／0x99／0x9C 是城鎮、入城點與城內座標。** Theodoric 讀出來是
  城鎮 7、入城點 3、座標 (57, 8)——正是 TOWN7 半途之家那扇門的座標。
* **0x90–0x92 是三字母城鎮代碼，不是日期。** 讀出來是 `MIN`，與角色清單畫面
  右欄顯示的城鎮代碼相同；`sub_14DB1:0x15101` 寫進去的 `byte_349AE/AF/B0`
  因此是當下城鎮的代碼。原版記錄裡目前**沒有**定位到日期欄位。

## RE-074：MIRROR 的角色資料頁——屬性是內部值的三分之二

輸入與工具同 RE-070。新增探針 `tools/ida_probe_koltown_mirror.py`（三輪，
分別倒出 `sub_15ABF`／`sub_16239` 與四支繪圖 helper，以及 DGROUP 的身高體重表）。
原版收據 `docs/verification/character-ui/town-mirror-run1`。
證據等級 `已證實`：每一個欄位都用原版存檔裡 Theodoric 的 byte 算過一次，
與原版畫面上的數字逐項相同。

### 建築內圖示的派工表

`sub_11A93:0x13D06` 是一串 `cmp ax, N` 的比較鏈，`ax` 是圖示編號：

| 編號 | 圖示 | 處理位址 |
|---:|---|---|
| 2 | DOOR | `0x12238` |
| 3 | MOUTH | `0x1223B` |
| 4 | LISTEN | `0x1254E` |
| 5 | REST | `0x1264E`（RE-073） |
| 6 | COMPANION | `0x12903` |
| 9 | 買賣 | `0x1290B` |
| 0Ah | 訓練 | `0x1318D` |
| 0Bh | HEAL | `0x135EF` |
| 0Ch | AWARD | `0x1375C` |
| 0Dh | SCROLL | `sub_17318` |
| 11h | MIRROR | `sub_15ABF`，回來時 `sub_152C6` 重畫城鎮 |

### 八個屬性：畫面值是內部值的 100/150

`sub_15ABF:0x15BCE` 起連續八次 `sub_161FC(值)`，每次都先把游標移到第 12 欄、
往下 8 px，再用 `%3d` 印出來。前六個直接讀角色記錄，後兩個是算出來的：

| 列 | 標籤（KOLDATA 記錄 73h） | 來源 |
|---|---|---|
| 1 | STRENGTH | `char[0x1D] × 100 / 150` |
| 2 | QUICKNESS | `char[0x1E] × 100 / 150` |
| 3 | HEALTH | `char[0x20] × 100 / 150` |
| 4 | FORESIGHT | `char[0x21] × 100 / 150` |
| 5 | CHARISMA | `char[0x22] × 100 / 150` |
| 6 | INTELLECT | `char[0x23] × 100 / 150` |
| 7 | BALANCE | `(char[0x23] + char[0x1D]) / 2 × 100 / 150` |
| 8 | ENDURANCE | `(char[0x20] + char[0x1D]) / 2 × 100 / 150` |

沒有出現在畫面上的 `char[0x1F]` 是體型。七個內部屬性因此是
0x1D–0x23：力量、敏捷、體型、健康、先見、魅力、智力，與說明書
`07-advanced-gamers.md` 的順序相同；說明書也明說「平衡是力量與智力的平均」、
「耐力由力量與健康計算」，與上表兩條算式一致。

Theodoric 的記錄是 130、100、116、102、103、94、109，套上去得
86／66／68／68／62／72／79／77，與 `frame-073` 上的八個數字逐一相同。
**畫面值是內部值的三分之二**——SPEC-005 說的「屬性是內部值，不是畫面值」
在這裡有了確切的換算。

### 抬頭：名字、性別、種族、職業、位階

`sub_16239` 畫的那一塊：

| 欄位 | 來源 | Theodoric |
|---|---|---|
| 名字 | 記錄位移 0 的 Pascal 字串，22 欄置中 | THEODORIC |
| 性別 | KOLDATA 記錄 `char[0x1A] + 4`（4 男 5 女） | MALE |
| 種族 | KOLDATA 記錄 `char[0x24]`（0…3 ＝ Human／Elven／Dwarven／Kelden） | KELDEN |
| 職業 | `sub_14307(char[0x1C] + 6, 槽位)` 回傳的記錄，靠右對齊到第 31 欄 | CLIFF GUARD |
| 位階（左） | KOLDATA 記錄 `0x74 + (char[0x29] / 5) × 5` | PEASANT |
| 位階（右） | `char[0x29] % 5 != 0` 時再畫 `0x74 + char[0x29]` | SERF |

身高與體重共用同一組 DGROUP 表，索引都是 `2 × char[0x1A] + char[0x24]`：

```
基準身高 = [DGROUP+0xB0 + idx]        ; 1C 10 1C 1C 1E 00 14
呎  = (char[0x1F] - 基準身高) / 12
吋  = (char[0x1F] - 基準身高) % 12    ; 印成 "%1d'%2d\""
基準呎 = [DGROUP+0xBC + idx]          ; 03 03 02 03 03 00 03
每呎磅 = [DGROUP+0xC8 + idx]          ; 41 32 4B 46 28 00 23
體重 = (呎 - 基準呎) × 每呎磅 + 吋 × 4  ; 印成 "%3d LBS"
```

Theodoric：idx ＝ 0×2＋3 ＝ 3，體型 116，基準 28 → 88 吋 ＝ 7 呎 4 吋；
體重 ＝ (7 − 3) × 70 + 4 × 4 ＝ 296。畫面上正是 `7' 4"` 與 `296 LBS`。

### 武器熟練度：四列，名字是 5-bit 壓縮

`0x15D2E` 起的迴圈跑 i ＝ 0…3，記錄位移 `0x4A + 13i`：

```
if char[0x4A + 13i] == 0: 跳過這一列
名字 = 5-bit 解碼(char[0x4A + 13i …])
OFF  = (char[0x53 + 13i] << 8 | char[0x54 + 13i]) / 10
DEF  = (char[0x55 + 13i] << 8 | char[0x56 + 13i]) / 10
```

**武器名的 5-bit 版面與城鎮文字不同**：第一個 byte 的高 nibble 是字數，
字元從第 4 個 bit 開始，每 5 個 bit 一個，1…26 對應 A…Z、0 是空白。
`assets/original-derived-data/weapon-templates.json` 的 14 筆記錄全部解得出來：
LONGSWORD、BATTLE AXE、LONG BOW、GREATSWORD、LT CROSSBOW、WAR HAMMER、
SCIMITAR、HALBERD、BROADSWORD、SELF BOW、MACE、SHORT SPEAR、LONG SPEAR、ELF BOW。
Theodoric 的第一列是 GREATSWORD、OFF 10、DEF 10（記錄裡是 100／100，除以 10），
第二列的第一個 byte 是 0，所以畫面上只有一列。

### 右下三欄與兩條長條

| 欄位 | 來源 |
|---|---|
| GOLD CROWNS | `sub_14CCF` 讀出來的 24-bit 錢包（RE-073），`% 9ld` |
| ADVENTURE PTS | `char[0x26] << 8 \| char[0x27]`，`%5u` |
| MOVEMENT RATE | `char[0x1BA]`（0 時當成 20），印出字元 `0x41 + 值` |
| 所屬教派 | `char[0x1A0]` 非 0 時畫那個 5-bit 名字（RE-121）|
| 頭銜 | `char[0x1A8]` 非 0 時畫，欄位是 `0x26 - (值 >> 4)`，靠右對齊 |

DAMAGE 與 NUTRITION 是兩條紅色長條，長度都是 `值 >> 3` 格（非 0 但不足一格
算一格），矩形寬 `8 × 格數`：DAMAGE 讀傷勢 `char[0x1B]`，NUTRITION 讀 `char[0x9F]`
——RE-073 的修道院治療正是把這兩個位移一起歸零。

### 圖示列

`0x1607E` 起：U-TURN（0Fh）、10h、6，再依條件加兩個——`char[0x200]` 非 0 加 12h，
`char[0x1DD]`…`char[0x1E1]` 任一非 0 加 13h。選 U-TURN 離開回城鎮，
其餘四個各自進另一個畫面（`sub_16986`、`sub_18D61`、`sub_166CC`、`sub_167D9`），
本輪沒有再往下追。

## RE-075：商店——商品表、明細欄位與買下之後東西放哪裡

輸入與工具同 RE-070。新增探針 `tools/ida_probe_koltown_shop.py`（`sub_1AAE8` 清單元件、
`sub_153FF` 商品明細、`sub_15720` 傷害／防護、`sub_1B8B8` 數字、`sub_157C6`、`sub_15896`）。
原版收據 `docs/verification/character-ui/town-shop-run1`／`run2`。
證據等級 `已證實`（商品表 35 棟建築全部解得出來，價錢與明細欄位逐位元讀出）。

### 商品表在建築 payload 的 0x100 起

TRADE 圖示由旗標 `payload[0x3C]` 的 bit1／bit4／bit5 給（RE-067），
按下去之後 `sub_11A93:0x1290B` 先看 bit5：**有 bit5 是馬廄**（走 `0x1291F`），
其餘走 `0x12D17` 的一般商品清單。

一般商品的表：

```
payload 0x100 起，一筆 16 byte，最多 32 筆；第一個 byte 是 0 就結束
  rec[0]  高 nibble 是名稱字數，名稱從第 4 個 bit 起用 5-bit 壓縮（同 RE-074）
  rec[8]  低 nibble 是價錢的高 4 位；高 nibble 是傷害／防護的加值（>7 是負的）
  rec[9]  價錢的低 8 位          → 價錢 = (rec[8] & 0x0F) << 8 | rec[9]
  rec[10] 負重（Enc）
  rec[11] 狀態（Cnd）／營養（Nut）
  rec[12] 低 2 位是類別：0 Item、1 Wield、2 Wear、3 Both
          bit0 另外決定顯示 Dmg 還是 Prt；/4 & 7 是骰面查表、/32 + 1 是骰數
  rec[13] bit1：單手／雙手
  rec[14] 高 nibble 是穿戴部位，低 2 位是防護百分比的檔次
```

馬廄的表另有版面：一筆 0x80 byte，名稱在 +0x70。城 1 的霍克羅夫馬廄讀出
DRAFT HORSE、LGT WARHORSE、MED WARHORSE、HVY WARHORSE 四匹。

八座城 35 棟商店的表全部解得出來，價錢也對得上手冊的武器比較：
匕首 80、短劍 96、長劍 128、闊劍 160、巨劍 400；毛皮帽 32、皮甲兜帽 45。

### 清單是招募同伴用的同一個元件

`sub_1AAE8(1, 0x0D, 0x56, 列數, 筆數, 緩衝區, 0x18)`：起點第 13 欄第 86 列、
一次八列、寬 24 格，捲動箭頭畫在第 `13 + 24 − 1 = 36` 欄、顏色 EGA 4（紅），
上箭頭碼位 0x5E、下箭頭 0x5F。**與 RE-072 的同伴清單逐項相同**——原版兩處共用這一支。
回傳值是 `(圖示編號 << 8) | 反白列`，圖示 0x0F（U-TURN）代表取消。

### 商品明細（`sub_153FF`）

選定之後把那 16 byte 複製到 DGROUP+0x9E28，再逐欄畫出來：

| 欄 | 記錄 | 內容 |
|---|---|---|
| 名稱 | — | 24 格內置中 |
| `Typ:` | 0xA3 ＋ 0xA4 + (rec[12] & 3) | Item／Wield／Wear／Both |
| `Hnd:` | 0xA8 ＋ 0xA9 + ((rec[13] & 2) >> 1) | 類別是 Wield 時才有：One／Two |
| `Pos:` | 0xAB ＋ 0xBB + (rec[14] >> 4) | 類別不是 Item 也不是 Wield 時的穿戴部位 |
| `Dmg:`／`Prt:` | 0xAC／0xAD | `rec[12]` 的 bit0 決定哪一個 |
| 數值 | — | 部位是 6 時印 `(rec[14] & 3) × 10 + 20` 加一個 `%`，否則印骰子範圍 |
| `Enc:` | 0xAE | `rec[10]` |
| `GC :` | 0xAF | 價錢 |
| `Nut:` | 0xB0 ＋ 0xB3 + rec[11] / 25 | 部位是 0x0A 且類別是 Item（食物）時 |
| `Cnd:` | 0xB1 ＋ 0xB7 + 門檻數 | 其餘情形；門檻是 `rec[11]` 超過 0x20／0x40／0x80 各加一 |
| `Fc :` | 0xB2 | 類別是 Wear 時的合身費用（`sub_157C6`） |

骰子範圍（`sub_15720`）是這樣算的：

```
骰數 = rec[12] / 32 + 1
骰面 = [DGROUP+0xD4 + ((rec[12] / 4) & 7)] + 1      ; 表是 02 03 05 07 09 0B 13 63
                                                     ; 加一之後就是 3 4 6 8 10 12 20 100
加值 = rec[8] >> 4；大於 7 就是負的 −(值 − 8)
印出 max(骰數 + 加值, 0) 、`-` 、骰數 × 骰面 + 加值
```

毛皮帽的 `rec[12] = 0x0A`：骰數 1、骰面 6、加值 0 → 防護 `1-6`。

### 買下之後

```
"Do you want this?"（記錄 0x31）→ 是
價錢 > 金幣: 說記錄 0x56「金幣不夠」
否則 金幣 -= 價錢
說記錄 0x32「Eat here?」；只有旗標 bit4 的店（酒館）才問，答是就當場吃掉
找背包空位：角色記錄 0xA0 起、一格 16 byte、共六格，第一個 byte 是 0 就是空的
全滿：說記錄 0xA2「Your backpack is full!」
否則把那 16 byte 抄進去
```

**背包因此是角色記錄 0xA0–0xFF 的六格**，每一格就是一筆商品記錄——
商店賣的東西與背包裡的東西是同一種版面。

### 買完之後的合身與穿戴

背包填好之後還有一整段（`sub_11A93:0x12FE5` 起），只有**會調整的店**
（旗標 byte 1 的 bit1）遇到部位 0…2（頭／軀幹／腿）的東西才走：

```
該有的尺寸 = [DGROUP+0x116 + rec[14] 的低 nibble]
           × [DGROUP+0x120 + 部位] × 角色體型(0x1F) / 100      ; sub_157C6
if 該有的尺寸 == rec[10]: 直接穿上                              ; 回 0
價錢 = [DGROUP+0xE0 + 0x12 × 部位 + 2 × 低 nibble]
說記錄 0x33「If you want this fitted」＋ 0x53 ＋ 價錢 ＋ 0x54
答應且付得起：扣錢、把 rec[10] 改成該有的尺寸、穿上
否則：說記錄 0x5D「I'll pack it for you.」，東西留在背包
```

三張表：

| 表 | 內容 |
|---|---|
| DGROUP+0xE0 | 合身價錢，[部位][低 nibble]：頭 5…80、軀幹 50…800、腿 30…480 |
| DGROUP+0x116 | 尺寸係數，用低 nibble 查：6 5 8 10 10 12 15 15 20 |
| DGROUP+0x120 | 部位係數：頭 1、軀幹 9、腿 6 |

穿上是 `sub_19A87(背包位移)`：把那 16 byte 與角色記錄 `0x100 + 16 × 部位`
那一格**對調**，部位 9（腰帶）例外，換到 0x30；部位 ≥ 10 就什麼都不做。
換完講記錄 0x5C「I'll put this on you.」。**穿戴槽因此是 0x100–0x19F 的十格加上 0x30**（RE-127 由物品頁的清單給出十七格的名稱）。

ddduhh 的體型是 105，毛皮帽的低 nibble 是 0、部位 0，
該有的尺寸 ＝ 6 × 1 × 105 / 100 ＝ 6，與記錄裡的 rec[10] ＝ 6 相同——
原版買完就直接穿上，收據 `town-shop-run2` 的 frame-200 正是那一句。

`sub_15896`（酒館「當場吃掉」）是 `char[0x9F] -= rec[11]`，夾在 0 以上，
再講記錄 0xC6。**0x9F 是飢餓度**：吃東西讓它下降，資料頁上那條 NUTRITION 就是它。

### TRAIN 的兩支：甲冑調整與鍛造

TRAIN 圖示由旗標 byte 1 的 bit1 與 bit3 給（`hi & 0x0A`，RE-067），按下去之後
`sub_11A93:0x1318D` 先看 bit1：

**bit1 是甲冑調整。** 掃過穿戴槽 0x100／0x110／0x120（頭、軀幹、腿），
對每一件跑一次合身計算：

```
if 每一件都合身: 說記錄 0x67「"You don't need to fit!"」，結束
每一件不合身的：說 0x3A ＋ (0xC7 + 部位) ＋ 0x3B
                「"The armor on your head needs to be adjusted!"」，各等一次空白鍵
講完問 0x33 ＋ 0x53 ＋ 總價 ＋ 0x54
答應且付得起：扣錢，把每一件的 rec[10] 改成算出來的尺寸
```

ddduhh 買下毛皮帽穿上之後按 TRAIN，原版說的正是記錄 0x67
（收據 `town-adjust-run1` 的 frame-202）——體型 105 算出來的尺寸 6 與記錄裡的 6 相同。
**不合身那一條路目前只有靜態證據**：原版存檔裡沒有尺寸不合的穿戴品，
沒辦法用正常玩家路徑走到，`"The armor on your` 與部位名之間有沒有空白也還沒對拍過。

**bit3 是鍛造**（`0x133CA`）：說記錄 0x68「"Show me your Ingot."」，
挑一件背包裡的東西，`rec[15] & 0x20` 不是錠就說記錄 0x69，
是的話用 0x3C ＋ 0x53 ＋ 價錢 ＋ 0x54 問要不要打。這一支還沒實作。

## RE-076：AWARD 的訓練——位階閘門、四門技能、數字欄與冒險點數

輸入與工具同 RE-070。新增探針 `tools/ida_probe_koltown_train.py`
（反查記錄 0x3E／0x3F／0x40／0x41／0x6B…0x70／0xD0 的呼叫點，並倒出
`sub_1B5C8` 文字欄、`sub_1B100` 等鍵、`sub_1CA6E`／`sub_1D01D` 游標）。
原版收據 `docs/verification/character-ui/town-train-run1`。
證據等級 `已證實`（整段流程在同一支函式裡讀得完，六張畫面已逐像素對拍）。

訓練沒有自己的函式，整段就在建築內部主迴圈 `sub_11A93` 裡，
從 `0x1375c` 到 `0x13ceb`。

### 先比位階：帳面與實得不同就去競技場

```
sub_14371()                     實得位階（同 RE-074 的計算）
角色 +0x29                      帳面位階
兩者不同 → 記錄 0x6B「"Go to the Arena!"」，結束
```

換句話說，**升階要先去競技場報到，訓練不會順便幫你升**。

### 學費從建築的兩個 byte 來

`byte_2FBFC << 8 | byte_2FBFD`（`0x13799`）就是這棟建築的價錢，
與客棧住宿、修道院治療共用同一組欄位（RE-073）。問句是
記錄 0x3E ＋ 0x53 ＋ 價錢 ＋ 0x54，答應之後比金幣（`word_30A6E`／`0x30A70` 是 32 位元），
不夠就記錄 0x56，夠就先扣錢再問記錄 0x6C「"In which skill?"」。
**學費在選技能之前就扣掉了**——後面任何一種擋下（技能太弱、太強、點數不夠）
都不會退錢。

### 四門技能在建築 payload 的 0x50 起

```
payload 0x50 起，一筆 0x0C byte，掃到 0x80 為止 → 最多四筆；rec[0] 是 0 就跳過
  rec[0]   5-bit 壓縮的名稱（mode 1，每個字第一個字母大寫）
  rec[8]   武器編號；高三位元（& 0xE0）非 0 才問攻擊還是防禦
  rec[0x0A] 這門課收的技能值下限
  rec[0x0B] 上限
```

清單用的還是 `sub_1AAE8`——與招募同伴（RE-072）、商店（RE-075）同一支元件，
第 13 欄第 86 列、一次八列、寬 24 格。

角色的武器熟練度在 `角色 +0x4A` 起、一筆 0x0D byte、掃到 0x7E 為止，同樣四列。
選定的那一門先在這四列裡找：**同武器編號的優先**，沒有就用第一個空列；
四列都滿又沒學過這一門，說記錄 0x6D「"You've learned enough!"」。

### 收不收這個學生，看的是畫面上那個值

`sub_14427(列 + 0x0A + 側 × 2)` 取出攻擊或防禦的內部值，除以 10 得到畫面值，
再與這門課的下限、上限比：低於下限說記錄 0x6E、高於上限說 0x6F。
兩句都由 `sub_172C1` 講，講完直接結束——學費已經收了。

### 「要幾點技能」是一格文字欄，不是圖示

問句是三段拼起來的：記錄 0x3F ＋ (0xCE ＋ 側) ＋ 0x40，下一列是記錄 0x41。
接著 `sub_1B5C8(0x2E3A, 2)` 開一格文字欄：

```
每次呼叫 sub_1B100(1) 等一個鍵
  a…z／A…Z／空白：一律收
  數字：只有 word_2DF58 不是 0 才收（訓練這一格設 1，所以收數字）
  收到就 sub_1C2DA 印出來，寫進緩衝區，筆尖往右一格
  退格／左方向鍵：印兩個空白退回去
  打滿 2 格等同按 Return
Return 才結束，末尾補 0
0x13bfb  ASCII 減 0x30 要落在 1…5，而且第二格必須是 0（只收一位數）
```

**欄尾那條橫槓不是字模。** `sub_1B100(1)` 每 5 拍把 `sub_1CA6E` 的參數
在 0x00／0xFF 之間反相，EGA 版 `sub_1D01D` 把那個 byte 直接寫進
`A000:((列 + 5 + 2 × word_2DF18) × 0x28 + 行)`——**筆尖那一格底下 8 px 寬、
1 px 高的一條線，會閃爍**。所以它比字模表第 64 格那個底線寬一個像素
（字模是 `0xFE`，游標是 `0xFF`）；remake 照著畫成一條 8×1 的線，
`count.png` 才對得起來。

### 點數與技能值

```
要付的點數 = 100 × 級數                      0x13c30
角色 +0x27（16 位元）是冒險點數；不夠說記錄 0xD0，結束
夠就扣掉，再把技能記錄的前 9 個 byte 複製進那一列
技能值 += 100 × 級數 / 10 ＝ 10 × 級數        0x13c7c
最後說記錄 0x70「"Let's train!"」
```

畫面值是內部值除以 10（同 RE-074），所以**一級就是畫面上的 1 點**，
一次最多五級、五百點。

### 對拍

`docs/verification/remake-parity/plan-town-train.json` 六對整頁 320×200，
除了原版自己畫的滑鼠游標之外逐像素相同：學費那一問、四門技能的清單、
攻擊還是防禦、空的數字欄、回顯 1 的數字欄、點數不夠那一句。
ddduhh 的冒險點數是 0，所以正常玩家路徑走到最後一句就是記錄 0xD0；
**加技能那一條路目前只有靜態證據與單元測試**，還沒有原版同狀態畫面。

## RE-077：野外的時刻、日曆、天候與換日

輸入與工具同 RE-070。新增探針 `tools/ida_probe_koltown_wilderness.py`
（`sub_297F2` 時刻推進、`sub_29987` 時段與天候、`sub_17095` 日期框、
`sub_2AAA8` 遭遇、`sub_2B0FF` 特殊地點，以及 DGROUP 的六張表）。
原版收據 `docs/verification/character-ui/world-clock-run1`／`run2`。
證據等級：時刻、日曆、日期框 `已證實`；天候的隨機漫步 **`已證實`**
（本檔最後一節設好狀態實跑過，九組逐項相同）；遭遇見 RE-078。

### 時刻是倒數的

`word_2DF40` 從 4200（`0x1068`，DGROUP+0x70 的初值，也是換日的重設值）往下數。
每走一步扣：

```
時刻 -= 2 × (地形成本 + 隊伍移動率)
```

地形成本表在 DGROUP+0x12B8，索引是地形碼（RE-070 的 0…7）：

| 地形 | DESERT | RIVER | SWAMP | HILL | ROAD | FOREST | SHORE | PLAINS |
|---|---|---|---|---|---|---|---|---|
| 成本 | 10 | 10 | 10 | 20 | 6 | 14 | 30 | 8 |

道路最省、丘陵與岸最貴，與說明書「公路最快、多石丘陵最難走、平原最好走」相符。
隊伍移動率取隊伍裡**最大**的那個（數字越大越慢，`sub_29004:0x290A6`…`0x290D7`），
角色欄位 `+0x1BA` 為 0 時代入 20。

式子由原版實測釘住：`world-clock-run2` 在平原上左右來回，第 15 次按鍵時刻
由 3416 降到 3360，跨過 DAWN 的下限 3367，標籤換成 MID MORN；第 14 次還沒跨。
平原 8 ＋ 移動率 20 得每步 56，只有這個值同時滿足「第 14 步不跨、第 15 步跨」。

**撞到不可通行的地形那一步不耗時間。** 原版擋下之後跳 `0x2958F` 把座標復原，
接著 `jmp 0x295DD` 跳過整支 `sub_297F2`。格內的次格移動則照樣耗時間——
「世界座標沒變」那一條路（`0x295C1`）仍然呼叫它。

### 時段是門檻查表

五段的下限在 DGROUP+0x12CC（五個 word）：3367、2527、1687、847、0，
對應 KOLDATA 記錄 0xD5…0xD9（DAWN／MID MORN／NOON／AFT NOON／TWILIGHT）。
時段是「第一個滿足 `時刻 >= 下限` 的那一段」（`sub_29987:0x29A07`）。
四個門檻把 4200 切成 833 ＋ 840 × 4。

### 換日

時刻扣成負的就換日（`sub_297F2:0x2982D`）：

1. 時刻重設成 4200。
2. 每名在隊上的角色，`+0x9F`（畫面上的 NUTRITION 條）**加上**當月的消耗量，
   上限 255。表在 DGROUP+0x12D6：`4 4 3 2 1 0 1 1 0 1 2 3`——一月最餓、
   六月與九月不餓，與說明書「嚴冬貧瘠、晚春與初秋最豐饒」相符。
   條子越長越紅，所以那個 byte 其實是「餓」不是「飽」。
3. 天候切到第 5 組，標籤印記錄 0xE2「CAMPING!」，畫一張圖，**停下來等一個鍵**；
   收掉之後天候設回第 1 組。
4. 日期推一天：`word_2FA2E`（日，從 0 起算）加一，等於當月天數就歸零並進位月份
   `word_2FBB4`，月份到 12 就歸零並進位年份 `word_30A8E`。每月天數表在
   DGROUP+0x12C0（`31 28 31 30 …`），**沒有閏年**。

### 日期框

`sub_17095` 畫兩行：月名（DGROUP+0x63A 起、一筆 4 byte 的 `Jan`…`Dec`）在 byte 欄 3、
日期（`word_2FA2E + 1`）在欄 4 接著印；`AD` 兩個字元在欄 2、年份（`word_30A8E + 0x44C`）
在欄 6。新遊戲的起點是 **1100 年四月一日**。

### 天候是每月各自有上下限的隨機漫步

只有**時段變換**時才擲（`sub_29987:0x29A83`）：

```
r = rand(0x80) − 1                      ; 0…127
上限 = 表[月] & 7、下限 = 表[月] / 8 & 7  ; 表在 DGROUP+0x1326
r < 表2[月]（DGROUP+0x131A）: 天候還沒到上限就 +1
否則 r < 100:                天候還沒到下限就 −1
表[月] > 0x7F 且天候 == 3:    再 +1
```

`表2` 是「轉壞」的機率門檻，冬天 40、盛夏 15——夏天最穩定。
`表` 把上下限包在一個 byte 裡：四月是 3（0…3）、一月是 139（1…3，而且
大於 0x7F 所以第 3 段還會再往上推一段，那是只有冬天看得到的第 4 組）。

### 遭遇：換時段時擲，怪物由地形與季節挑

`sub_29987:0x29A3E` 在**時段變換之後**呼叫 `sub_2A4E5`，那一支就是野外的隨機遭遇：

```
夜裡（天候第 5 組）表位再加 0x20
季節 = [0x1332 + 月]                     ; 0 冬 1 春 2 夏 3 秋
機率 = payload3[0x5DC + 季節 × 8 + 地形 + 夜裡加值] / 2
rand(100) >= 機率 → 這一次沒有遭遇
隊伍平均位階 = Σ 各隊員的實得位階 / 人數 + 1     ; sub_2A337
平均位階 < 11 且 rand(100) < [0x133E + 平均位階 − 1] → 走任務怪物那一條
否則最多試 0x1F 次：
  怪物 = rand(0x20) − 1
  payload3[0x61C + 怪物] & [0x1312 + 地形]  且
  payload3[0x63C + 怪物] & [0x1316 + 季節]  才收
```

`[0x1312]` 是八個地形的位元遮罩 `80 40 20 10 08 04 02 01`，
`[0x1316]` 是四個季節的 `08 04 02 01`。訊息是記錄 0xE7
「YOU HAVE BEEN AMBUSHED@BY]」＋ 數量 ＋ 0xE8「, LEVEL]」＋ 等級 ＋ 怪物名，
`world-clock-run1` 的 frame-220 就是這一張（1 隻 2 級 BINDERAK）。
全隊有坐騎時用記錄 0xE3「Attempt to ride away?」問要不要逃，
成功是 0xE4、失敗是 0xE5——與說明書〈伏擊〉一節相符。

**這一輪只讀出規則，還沒實作，也還沒對拍。** 怪物表本身（名稱、等級、圖號）
與遭遇之後的戰鬥都還沒解。

### 走到特定格子的兩件事

`sub_29004:0x29416` 比對隊伍座標與 `payload3[0x320]`／`[0x321]`＝(55, 13)，
命中就進 `sub_2AAA8`——那是**競技場與賭場**（記錄 0xEB「The Arena／The Tester」、
0xEC「A Gambling Booth／The Bet Taker」），不是遭遇。
`0x323`／`0x33B` 那 24 個特殊地點命中的是 `sub_2B0FF`，它用記錄 0xE9
「YOU ENCOUNTER THE FEARSOME CREATURES OF YOUR QUEST!」——任務怪物。兩支都還沒實作。

### 對拍

`docs/verification/remake-parity/plan-world-clock.json` 四對全過：
第 14 步與第 15 步的標籤框與日期框都與原版逐像素相同。
天候圖與地圖視窗列為**不宣稱**——換時段會重擲天候而 remake 的亂數不同源，
隊伍那個點還會閃爍。

## RE-078：野外的隨機遭遇——機率、怪物挑法、數量與等級

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_wilderness.py` 追加
`sub_2A4E5`（遭遇）與 `sub_2A337`（隊伍平均位階）；資料由
`tools/extract_monsters.py` 抽成 `assets/original-derived-data/monsters.json`。
證據等級：資料版面 `已證實`（32 隻怪物的名稱與兩張遮罩都讀得出來，
`world-clock-run1` 的 frame-220 對得上）；遭遇流程 **`已證實`**——本檔最後一節
用強制呼叫設好狀態實跑過，原版與 remake 算出同一個怪物、等級、隻數與站位組。

### 什麼時候擲

`sub_29987:0x29A3E`：**時段變換之後**才呼叫 `sub_2A4E5`，一天最多四次。
走進某一格不會擲——那是另外兩件事（見下）。

### 機率表在 TOWN0 的 payload 4

`sub_29004:0x2904F` 把 `TOWN0` 的 payload 4 讀進 `unk_301A0`，
而它正好接在 payload 3 的緩衝區後面，所以程式裡寫成 `byte_2FBC4[0x5DC + …]`。
以 payload 4 自己的位移看：

```
payload4[季節 × 8 + 地形]        白天的機率
payload4[0x20 + 季節 × 8 + 地形]  夜裡（天候第 5 組）的機率
payload4[0x40 + 怪物]            怪物出沒的地形遮罩
payload4[0x60 + 怪物]            怪物出沒的季節遮罩
```

機率要**除以 2** 才是百分比（`rand(100) >= 機率/2` 就沒事）。春天白天的一排是
沙漠 25、河 60、沼澤 35、丘陵 50、道路 30、森林 50、岸 50、平原 40——
除以 2 之後河邊 30%、道路 15%，與說明書「走公路比穿野地安全」相符。
季節由月份查 KOLTOWN DGROUP+0x1332 的 `0 0 1 1 1 2 2 2 3 3 3 0`（冬春夏秋）。

### 怎麼挑怪物

```
平均位階 = Σ 各隊員的實得位階 / 人數 + 1        ; sub_2A337
平均位階 < 11 且 rand(100) < [0x133E + 平均位階 − 1] → 走任務怪物那一條
否則最多試 0x1F 次：
  怪物 = rand(0x20) − 1
  地形遮罩 & [0x1312 + 地形] 且 季節遮罩 & [0x1316 + 季節] 才收
```

`[0x1312]` 是 `80 40 20 10 08 04 02 01`（bit 7 是地形 0），
`[0x1316]` 是 `08 04 02 01`（bit 3 是冬）。試滿 0x1F 次都沒收就當作沒有遭遇。

怪物本身是 `TOWN0` 的 payload 5…36，一筆 512 byte：第 0 個 byte 是名稱長度、
名稱接在後面。三十二隻依序是 MINOTAUR、SKELETON、CYCLOPS、TROLL、ORC、ETTIN、
OGRE、GOBLIN、HILL GIANT、CLIFF TROLL、HOBGOBLIN、GREAT ORC、WALBAR、GREMLIN、
GOLEM、RUFFIAN、MUCK THING、LIZARION、BLOM、BINDERAK、SALAMANDER、MIST GIANT、
ZOMBIE、GHOUL、SYLPH、DJINN、STONE OGRE、SLEDGE、BRIGAND、BANDIT、THUG、MIST GRUB。
說明書〈周遭地形〉說「巨人族在靠近山區的丘陵、殭屍與 Djinn 藏身森林」，
與遮罩對得上。其餘欄位（屬性、武器、圖號）要等戰鬥解出來才有意義，這一輪不寫。

### 數量與等級

```
級距 = rand(0x63) / 0x14                        ; 0…4
等級 = 平均位階 + [0x1348 + 級距 × 2]            ; 五個 word：−2 −1 0 +1 +2
等級 < 1 就當 1
重擲直到 數量 < [0x1352 + 6 × 級距 + 人數 − 1]   ; 數量 = rand(0x0C) − 1
畫面上的數量是 數量 + 1
```

`[0x1352]` 那 30 個 byte 依級距分成五排，每排六格對應隊伍人數 1…6，
所以人多會遇到比較多隻。訊息是記錄 0xE7「YOU HAVE BEEN AMBUSHED@BY]」＋數量
＋0xE8「, LEVEL]」＋等級＋怪物名；數量大於 1 會補 `S`，名稱以 `S` 結尾則補 `ES`。

### 能不能騎走

`word_2FA2C`（隊伍最慢的移動率）等於 20 就是有人沒坐騎，直接開打。
否則問記錄 0xE3「Attempt to ride away?」，答應之後
`rand(100) > 5 × 隊伍移動率` 才成功（記錄 0xE4），失敗是 0xE5。
移動率越小（坐騎越快）越容易脫身。

### 走到特定格子的另外兩件事

`payload3[0x320]`／`[0x321]` ＝ (55, 13) 那一格進 `sub_2AAA8`：
競技場與賭場（記錄 0xEB／0xEC）。`0x323`／`0x33B` 那 24 個特殊地點進 `sub_2B0FF`，
用記錄 0xE9「YOU ENCOUNTER THE FEARSOME CREATURES OF YOUR QUEST!」。兩支都還沒解完。

## RE-079：戰鬥的入口、畫面與模組範圍

輸入與工具同 RE-070。新增探針 `tools/ida_probe_koltown_combat.py`
（`sub_1E3A8` 全函式倒出、兩層呼叫圖、模組用到的 UI 記錄）。
原版收據 `docs/verification/character-ui/world-quest-run1`。
證據等級：入口與畫面版面 `已證實`（原版實跑走到，畫面已擷取）；
模組內部規則 `未知`（這一輪只畫範圍，沒有解玩法）。

### 怎麼走到戰鬥

三個入口都呼叫 `sub_1E3A8`：伏擊（`sub_2A4E5:0x2A94A`，RE-078）、
競技場（`sub_2AAA8:0x2B0D5`）、任務怪物（`sub_2B0FF:0x2B352`）。
另有一處 `sub_10000:0x10D13`：城鎮地圖上按鍵碼 0x63（`c`）會直接開一場
固定 1 級 LIZARION 的測試戰鬥——**原版實跑按下去畫面沒有任何反應**，
那條路在這個版本不通，別再試。

**任務怪物是唯一可重現的入口。** `sub_2B0FF(i)` 先檢查隊上有沒有人帶著這個任務：

```
欄位  = 角色 [0x1E2 + 6 × word_2DF70 + i / 4]
除數  = [0x7C + (i & 3)]        ; 1 4 16 64——一個 byte 塞四個 2-bit 欄位
(欄位 / 除數) & 3 == 1 才算數
```

那個 2-bit 欄位有**四個**狀態：0 沒接、1 接了、2 完成（`sub_28F5D`，RE-101）、
3 回報過（`sub_11A93:0x11CC1`，RE-107）。

原版 `CHARDATA` 裡只有三名角色帶旗標：第 2 名 Poontang 的 `[0x1E3] = 4`
（對應第 5 個特殊地點 (48, 21)）、第 8 與第 10 名的 `[0x1E2] = 1`
（對應第 0 個地點 (49, 40)）。選 Poontang 出城之後往東八格、往北兩格
走到 (48, 21)，原版就會講那一段敘述並問「Will you partake?」，
答應之後畫出滿版的怪物圖與記錄 0xE9「YOU ENCOUNTER THE FEARSOME CREATURES
OF YOUR QUEST!」，再按一次空白鍵就進戰鬥。收據 `world-quest-run1` 走的就是這一條。

### 畫面版面

三個框由 `sub_1BA9D`（左上、左下）與 `sub_1BA9D`（戰場）畫出來：

| 區塊 | 矩形 | 內容 |
|---|---|---|
| 左上 | (16, 2)–(136, 76) | 角色名與裝備欄：記錄 0x101 `W:@H:@T:@L:@S:@B:@`（武器／頭／軀幹／腿／盾／腰帶）|
| 左下 | (8, 82)–(142, 157) | 人形剪影與右側的直條 |
| 戰場 | (151, 7)–(296, 152) | 地形磚塊與參戰者 |

指令圖示列在畫面底部，畫的仍是 `KOLMPICS[編號 + 3]`；出現過的編號有
0x2A…0x2E、0x30、0x35、0x37…0x3A、0x3C…0x40，以及 7（YES）與 0x0F（U-TURN）。

### 任務地點的記錄（`已證實`）

`sub_2B0FF` 讀進來的 `TOWN0` payload `0x25 + i` 是 257 byte：

```
+0x00        怪物編號
+0x01        等級
+0x02        數量
+0x03…0x26   36 byte 的站位：12 敵人 Y、12 敵人 X、6 隊員 Y、6 隊員 X
             （複製到 DGROUP+0x2E0C，戰鬥從那裡取）
+0x80 起八列  一列 16 byte 的敘述：第 0 個 byte 是字數，
             之後從第 8 個 bit 起每 5 個 bit 一個字（`sub_1B94F`）
```

第 5 個地點解出來是「12 隻 3 級 BINDERAK」，敘述是
`From the rim of one of / the hills surrounding / the valley below, you /
see the spidery forms of / Binderaks running about / in what once was the /
druid's keep.  Slowly, / you approach its walls.`——與 `world-quest-run1`
的 frame-862 逐字相同。講完之後問記錄 0xEA「Will you partake?」。

### 戰場（`強推論`）

戰場是 64×64 格的磚塊圖（4,096 byte 的緩衝區），視窗一次看 9×9 格、一格 16×16。
磚圖是 `KOLPICS` 的 payload 8（帶任務時 12），80 塊磚，版面與城鎮磚塊相同。
一般遭遇的地形是**現場亂數生成**的：每一格擲 `rand(4)`，中 1 就填 0x0D、其餘 0x09，
再擲 100 次 `rand(6)` 加總得到一個數，照那個數把隨機格子改成 0x0A。
任務地點走另一條路（`word_34968 = 1`），地形不重新生成。

參戰者站位：一般遭遇的隊員固定在 X `33 31 33 31 33 31`、Y `30 30 32 32 34 34`；
敵人查五組陣型表（`0x0B8C` Y、`0x0BD4` X，一組 12 格），陣型是 `rand(5) − 1`——
西、南、東、北、東西夾擊各一組。任務地點則直接用記錄裡的站位。

### 模組範圍

`sub_1E3A8` 有 4,389 條指令，直接呼叫 62 支函式，其中六支超過 500 條
（`sub_26D76` 901、`sub_2374C` 833、`sub_24131` 699、`sub_2818D` 602、
`sub_228B7` 535、`sub_289EE` 467）。整個模組用到 89 種 KOLDATA 記錄，
涵蓋命中部位（頭、胸、雙臂、雙腿）、傷勢輕重（serious／terrible／grievous）、
昏迷與擊退、法術、戰利品（冒險點數與金幣）、逃走與升級。

### 已讀出的資料結構（`強推論`）

```
參戰者陣列  DGROUP+0x6712，18 筆 × 50 byte
  +0x00  種類（隊員填 0x13）
  +0x01  0 我方、1 敵方、2 空位
  +0x1F  X
  +0x20  Y
戰場磚塊    4096 byte 的緩衝區，隨機填 0x09／0x0D，再灑一些 0x0A
起始站位    隊員 [0x0B60]／[0x0B66]、敵人 [0x0BD4 + 12 × 陣型]，陣型 = rand(5) − 1
怪物記錄    TOWN0 payload 5 + 怪物編號（RE-078）
```

規劃整輪做完問記錄 0x108「Begin next round?」；0x109「Do you want to flee?」
不接在它後面，而是**執行段走完、還沒分勝負時**由 `0x21045` 那一段的條件決定
要不要問（RE-103 訂正了本段最初的順序）。等鍵一律走 `sub_1B100(5)`，
而且會直接比對字母鍵（`y`／`Y`／`n`／`N`）。
指令碼放在 `word_31122`，訊息用 `|A`…`|S` 這類代換碼組出來。**玩法尚未解出。**

## RE-080：戰場的畫面、視線與回合結構

輸入與工具同 RE-070。新增探針輸出 `workplace/analysis/koltown/combat-view.json`、
`combat-fieldraw.json`、`combat-los.json`、`combat-blit.json`、`combat-attack.json`、
`combat-hit.json`、`combat-tables.json`（最後一份含逐塊倒出的 DGROUP 表）。
畫面證據是 `docs/verification/character-ui/world-quest-run1` 的 frame-885…906。

### 戰場視窗是 9×9（`已證實`）

`sub_223C0` 的兩層迴圈都以 9 為界，畫面位移是 `0x280 × 列 + 0x153 + 2 × 欄`：
0x280 是一列磚（16 掃描列 × 40 byte），0x153 = (152, 8)，因此視窗內容區
144×144 剛好九列九欄。之前把最下面 32 px 當成訊息區是錯的——那兩列是
視線之外的黑磚。

格子取法：`buffer[((Y + 欄 − 4) << 6) + (X + 列 − 4)]`，兩軸都夾限在 0…63
（`0x2250C`…`0x2253B`）。**執行期緩衝區是 RLE 解出來的陣列的轉置**：
`sub_2B3D1:0x2B436` 把 `decoded[k × 64 + bx]` 依序寫進去，而繪製又照
`(Y << 6) + X` 取回來，兩次相反的擺法抵銷，所以解出來的位元組本身就是
`(X << 6) + Y`——第一個索引是參戰者的 X，也就是畫面上的列。

任務地點的地形不重新生成，但**灑樹叢那一段照跑**：`0x1E58A` 用 `word_34968`
只擋掉底色生成（`0x1E594`…`0x1E5E2`），分支落在 `0x1E5E5`，也就是灑的起點。
灑法是擲 100 次 1…6 加總得到次數，每次挑 `rand(0x1000) − 1` 一格，
**只有原本是 0x09 或 0x0D 的格子會被換成 0x0A**（`0x1E63C`／`0x1E65F`）。

### 視線（`已證實`）

任務戰場一進去只看得到視線通得到的格子。`sub_223C0:0x22414` 先把 81 格的
可見度（DGROUP 0x2E3A 起 81 byte）全填 0x7F，再對每一格呼叫 `sub_25D7A(3)`：
從行動者走一條 Bresenham 線到那一格，線上每一格若還是 0x7F 就呼叫
`sub_25F8A(3, 步數)` 定值，定出 3 就停，後面的格子維持 0x7F。繪製時
0x7F 的格子畫磚塊 0x4A（全黑）。

擋不擋視線查 DGROUP 0x10CE 起十個 byte 的位元圖，取位元用 `byte_1312`
（`80 40 20 10 08 04 02 01`）：

```
0x10CE: ff 80 01 ff f1 ff 17 f9 76 7f
位元有設 ＝ 擋。例：草地 0x09、石板路 0x0E、磚路 0x24 不擋；牆 0x29、石板 0x2D 擋。
```

例外有兩條，都在 `sub_25F8A:0x2602C`…`0x26095`，只對磚塊落在 0x23…0x2D
這一段時成立：**記錄 +0x1E 非零**（`0x2606C`，騎著的人視線高，整條線都穿得過），
或者行動者**站在 0x24 或 0x25 上**而且是視線的第一步（`arg_2 == 0`）。
（本段原先把 +0x1E 那一條寫成「為 0 才穿得過」，方向相反，見 RE-102。）

拿任務地點 5 的地形照這條規則算出來的 9×9 可見度，與原版 frame-886
逐格相同：最下面兩列只看得到隊伍那一欄，左右被 (16,39)…(16,43) 那排石板擋住。
中心格本身不會被標記（走線長度 0），原版另外畫（見下）。

### 參戰者怎麼畫（`已證實`）

`sub_223C0` 每畫一格就掃一次參戰者陣列（`0x225BF`）：站在那一格的人依
`[0x6AE4 + 格]` 記下要畫的精靈，隊伍前六名是「索引 + 1」、敵人是 7，
倒下的敵人 8、倒下的隊員 9，地上的東西 0x27。畫的時候傳「精靈編號 − 1」，
也就是磚圖 atlas 的第 0…8 塊（1…6 號人形、敵人、倒下敵人、倒下隊員）
與第 0x26 塊（一把劍）。

疊圖是 `sub_1D21D`：把精靈四個平面 OR 成剪影，每一列當成一個 16-bit word
往左右各推一格（`s | s<<1 | s>>1`）加寬，取反當遮罩去挖地形，再把精靈 OR 上去。
**word 是小端序，低 byte 是左半邊**，所以位移在第 7／8 像素之間會跨 byte——
照像素做左右擴張會差幾個點，照 word 做則與原版逐像素相同（已用 frame-906
的中心格驗證：0 px 差）。

目前輪到的那一格另外處理：繪製迴圈把它當成看不到（畫黑磚），
`sub_223C0:0x2278A` 起再畫一次行動者，最後 `sub_1B6DC(0D8h, 48h, 0E5h, 57h, 0Fh)`
在 (216,72)–(229,87) 套一圈白框。

### 參戰者記錄（18 筆 × 50 byte，DGROUP+0x6712）（`強推論`）

| 位移 | 內容 | 出處 |
|---|---|---|
| +0x00 | 種類（隊員 0x13） | `0x1E78D` |
| +0x01 | 0 我方／1 敵方／2 空位 | 各處 |
| +0x02 | 等級：隊員是八個攻防值加總 ÷ 1000 ＋ 1（`0x1EE64`…`0x1EF18`），敵人是 `word_3B26A / 5 + 1`、超過 5 就設 5（`0x1EE12`…`0x1EE5D`）。**這一格與 `word_3B26A` 是兩個尺度**：技能折算與金冠用原始等級，規劃鍵值與 AI 權重用這一格（RE-097） | `0x1EE12`…`0x1EF18` |
| +0x07 | 隊員取角色 [0x1A] | `sub_2198A` |
| +0x08 | 力量 × (510 − 營養) ÷ 510 | `sub_2198A:0x219CF` |
| +0x09 | 快捷 | `0x21A39` |
| +0x0A | 洞察（角色 [0x21]） | `0x21A56` |
| +0x0B | 體型（角色 [0x1F]） | `0x21A73` |
| +0x0C | 智力 | `0x21A90` |
| +0x0E | 累積傷害（上限 0x7F） | `sub_277F4:0x27811` |
| +0x0F | 這一回合招架過幾次 | `sub_26D76:0x2723A` |
| +0x10 | 昏迷門檻 ＝ (體型 ＋ 角色 [0x20]) ÷ 2 | `sub_21AC4:0x21C1F` |
| +0x11／+0x12 | 頭：現值／上限 ＝ 門檻 × 15 % | `0x21C52` |
| +0x13／+0x14 | 胸：15 % | `0x21D55` |
| +0x15…+0x18 | 右臂、左臂：各 20 % | `0x21C8B` |
| +0x19…+0x1C | 右腿、左腿：各 30 % | `0x21CF0` |
| +0x1F／+0x20 | X（畫面的列）／Y（畫面的欄） | `sub_223C0` |
| +0x21 | 出手順序陣列裡的參戰者編號 | `0x1EF58`、`sub_2616C` |
| +0x22 | 這一回合行動過了 | `0x1FAD2` |
| +0x23／+0x24／+0x25 | 攻擊選項／防禦選項／指令碼 | `0x1F11B`…`0x1F14F` |
| +0x28 | 方向 0…7（上、右上、右…左上） | `sub_24BB6`、`0x1F2E7` |
| +0x2D | 疲勞或負重（乘 20 扣攻擊值） | `sub_26D76:0x26E3A` |

`sub_22866(i)` 回報「退出戰鬥」：頭（+0x11）或胸（+0x13）被打到 0xFF 就算。

### 回合結構：規劃與執行兩段（`已證實`）

一個回合分成**規劃**與**執行**兩段，各排一次順序。

**規劃**（`0x1EF34`…`0x1FAE7`）先算鍵值：

```
基準 = (等級 − 1) × 10 + 洞察                      ; 記錄 +0x02、+0x0A
若是隊員且 word_30D00 ≠ 0：基準 ÷= 2 × word_30D00  ; 同一回合重排過才成立（RE-145）
傷勢 = 50 × 累積傷害 ÷ 上限                        ; sub_23683
基準 −= 基準 × 傷勢 ÷ 200
鍵值 = rand(100) + 基準                            ; 空位固定 0x7FFF
```

`sub_2616C` 是氣泡排序，鍵值由小到大；規劃**從索引 0 往後走**，
所以洞察低的先決定、洞察高的後決定。輪到誰就把指令碼、攻擊選項與防禦選項
寫進那一名的 +0x25／+0x23／+0x24：敵人由 `sub_2374C` 的 AI 填，
隊員畫戰場（`sub_223C0`）等玩家從圖示列選。一名決定完記 +0x22 = 1。

整輪決定完清掉左邊兩個框，印記錄 0x108「Begin next round?」，
圖示列是 YES（7）、U-TURN（0x0F），一般遭遇多一個 0x30
（`word_345DE == 0xFFFF` 才加）。選 U-TURN 跳回 `0x1EF3A` 重新規劃這一回合，
選 0x30 問記錄 0x109「Do you want to flee?」（直接比對 y／Y／n／N），
選 YES 才進執行段。

**執行**（`0x1FD21`…）另外排一次：

```
鍵值 = 快捷 − 快捷 × 傷勢 ÷ 200 − 負重 ÷ 10        ; 負重是 sub_24FD3 的 word_30C88
時間 = 拳腳(0x29) 8、移動(0x27) 6、射擊(0x23) 1，其餘查 [0x10B2 + 攻擊選項]
       （攻擊選項為 1 時再除以 2）
鍵值 −= (word_37CF0 ÷ 2) × 時間 ÷ 10
鍵值 += rand(100)，負數夾成 0
射擊時武器種類不是 0x12／0x16 就再除以 2；移動且攻擊選項為 0 也除以 2
```

排完**從陣列尾端往回走**（`word_2F972` 由 `word_2FBC0` 遞減），
也就是鍵值大的先動——快捷高的先出手。倒下或空位跳過；
輪到誰就把 +0x25／+0x23／+0x24 讀回來執行（`sub_26D76` 等）。

**逃走**（答 y）：離開戰鬥（`word_345DA` 與 `word_34966` 同時變成 0xFF），
收尾走賭金結算與掉東西那一段。條件與掉東西的規則見 RE-103——本段原先寫的
`((力量 + 智力) ÷ 2) × 等級 ÷ 3` 沒有對上位址，掉東西的機率實際上讀
`byte_3AC7D`（`0x21765`），而 `sub_2886C` 是名字比對不是擲骰。

### 指令列（`已證實`）

戰鬥的圖示列位置與城鎮相同：(32 + 32i, 171)，一格 24×20。七格逐像素命中
KOLMPICS 的 10、36、44、39、24、42、8，也就是命令碼（圖號 − 3）7、0x21、0x29、
0x24、0x15、0x27、5。**圖示內容看 frame-886…888 都一樣，但白框位置不同**：
剛進戰場時白框在第 0 格（frame-886），frame-887 與 888 已經各被 `>` 移過一格。
對拍要拿 frame-886 當基準（RE-082）。

| 命令 | 圖 | 意思 | 佐證 |
|---|---|---|---|
| 0x21 | 劍 | 武器攻擊 | `sub_26D76:0x27126` 印 0x130…0x139（whacks／chops…） |
| 0x29 | 拳 | 徒手攻擊 | `0x270F9` 印 0x128…0x12B（kicks／throws／butts／swings） |
| 0x23 | — | 射擊 | `0x270DF` 印 0x125…0x127（fires a missle…） |
| 0x27 | 走路的人 | 移動 | `sub_2374C:0x23B9B` 的 AI 選項 |
| 0x24 | 劍＋下箭頭 | 丟東西 | 記錄 0x10C／0x10D |
| 0x15 | 大劍＋下箭頭 | 撿東西 | 記錄 0x111…0x113 |
| 5 | 床 | 休息 | 記錄 0x119「is resting!」 |
| 7 | 大姆指 | 是／確定 | 與城鎮同一個圖 |

選了攻擊之後圖示列換成 KOLMPICS 18、45、58、59、60、61（frame-899），
也就是 U-TURN 加上 0x2A、0x37…0x3A 這五種攻擊式；命中部位另外用數字鍵選
（記錄 0x16C：「, 1 head, 2 chest, 3 right arm, 4 left arm, 5 right leg or 6 left leg.」）。
左下角那四個標籤 OPT／ATK／LOC／DEF／DIR 是記錄 0xFC…0x100。

方向 0…7 對到 3×3 的格子編號查 DGROUP 0x0B76（`01 02 05 08 07 06 03 00 04`），
也就是上、右上、右、右下、下、左下、左、左上；攻擊的目標格由
`sub_24BB6` 查 0x0FD8／0x0FE6 兩張指標表取位移再加上行動者座標。

### 指令列怎麼組（`已證實`）

圖示列是 `sub_11703(圖號)` 一格一格推出來的（推進 DGROUP 0x2DAE），
`sub_11722` 跑選單並回傳選中的圖號。掃過全部呼叫點之後，戰鬥用到的幾列是：

| 位置 | 圖號 | 用途 |
|---|---|---|
| `sub_228B7` | 7、0x22、0x23、0x21、0x29、0x0D、0x25、0x16、0x24、0x15、0x26、0x28、0x3F、0x27、5 | 主指令列，逐項看裝備與傷勢決定要不要放 |
| `sub_24131` | 7、0x0F | 選目標格：方向鍵移動標記，YES 確定、U-TURN 取消 |
| `sub_1E3A8:0x1F6BA` | 0x0F、0x2A…0x2E | 武器攻擊式，選中後查 [0x0B42 + 圖號 − 0x2A] 換成選項 0、1、2、5、8（RE-082） |
| `sub_1E3A8:0x1F7D9` | 0x0F、0x3C、0x3D、0x3E、0x3F、0x40、0x35 | 移動方式 |
| `sub_1E3A8:0x1F940` | 0x0F、0x2A、0x37…0x3A | 徒手攻擊式，選項 = 圖號 − 0x36（RE-082） |
| `sub_24AF8` | 0x0F、0x2A、0x30…0x34、0x36 | 防禦方式 |
| `sub_1E3A8:0x1FB38` | 7、0x0F、（0x30 只在一般遭遇） | 回合結尾的「Begin next round?」 |

原版 frame-887 的主指令列是 7、0x21、0x29、0x24、0x15、0x27、5，
逐像素命中 KOLMPICS 的 10、36、44、39、24、42、8（圖號 + 3）。

### 攻擊結算（`強推論`）

`sub_26AC2(行動者)` 先把武器的數字讀出來。隊員手上的武器識別在角色記錄 +0x3D，
拿它去比對四列武器（+0x52 + 13 × 列），對到就把那一列的攻防技能讀成
`word_34A12`（攻）與 `word_32380`（防）。武器欄位在角色記錄 +0x30
（徒手則是 +0x100 + [0x0FD2 + 選項]，射擊是 +0x70），欄位裡：

```
+0x08 基礎傷害      +0x0A 重量      +0x0B 耐久      +0x0C 傷害碼
+0x0D 種類          +0x0E 等級（盾牌用低四位）      +0x0F 旗標（bit 5 影響耐久扣法）
```

敵人走另一條：`sub_26C5F(0x17)` 讀怪物記錄的技能，再乘等級除以 5。

`sub_24FD3` 算負重（`word_30C88`）與盾牌等級（`word_34A0C`）：

```
係數 = 70 − (等級 − 1) × 5
重量 = 手上武器 +0x0A；word_37CF0 = 重量 × 係數 ÷ 100     ; 執行順序要用
重量 ÷= 2，再加上三件護甲（+0x100／+0x110／+0x120 的 +0x0A）
盾牌（隊員 +0x160、敵人 +0x60）存在、兩隻手臂都還在、而且武器不是雙手時：
    word_34A0C = 盾牌 +0x0E 的低四位；重量再加盾牌的 +0x0A
word_30C88 = 係數 × 重量 ÷ 100
```

攻擊分數與防禦分數（`sub_26D76`）：

```
攻擊值 = 記錄[+0x08] + word_34A12（武器攻擊技能）
攻擊值 −= 攻擊值 × 傷勢 ÷ 200 + 記錄[+0x0E] × 10 + 記錄[+0x2D] × 20 + 負重
攻擊分數 = 攻擊值 ÷ 10 + rand(100) + [0x110A + 14 × 攻擊選項 + 2 × 防禦選項]（16-bit 有號）

防禦值 = word_32380（武器防禦技能）÷ 這一回合招架次數 + 記錄[+0x09]
防禦值 −= 防禦值 × 傷勢 ÷ 200 + 記錄[+0x0E] × 10 + 負重
若有盾牌：防禦值 += 100 × 盾牌等級 + 200
防禦分數 = 防禦值 ÷ 10 + rand(100)
```

攻擊分數為負就是落空；攻擊分數 ≥ 防禦分數才命中，否則查
[0x11B2 + 11 × 防禦選項 + 攻擊選項] 取招架訊息 0x14F…0x158。

命中之後：

```
骰數 = 傷害碼 ÷ 32 + 1
骰面 = [0x00D4 + ((傷害碼 ÷ 4) & 7)]         ; 02 03 05 07 09 0B 13 63
傷害 = 基礎傷害(+0x08) + Σ rand(骰面) + 力量加成 + [0x1200 + 攻擊選項]
力量加成 = ((記錄[+0x08] − 70) ÷ 8) × (70 − 傷勢) ÷ 100
傷害 += [0x120C + (攻擊分數 − 防禦分數) ÷ 20]      ; 餘裕愈大加愈多
傷害超過上限就扣裝備耐久（`sub_22084`，扣光了那件裝備整個清成 0）並夾回上限
命中部位：擲 rand(100)，在 [0x121C + 6 × 列] 的累積機率裡找第一個 ≥ 的位置，
          列號 = [0x122E + 攻擊選項]（三列：0 是偏上半身、2 是偏腿）
```

`sub_277F4(傷害, 部位, 種類)` 把傷害記到 +0x0E（上限 0x7F），累積到 +0x10
就把頭與胸設成 0xFF（倒下）；部位欄位是 `+0x11 + 2 × 部位`，扣到 0 以下設 0xFF
（那一肢廢掉）。同時 `記錄[+0x2D] += 傷害`——挨打會讓下一次攻擊值變低。
訊息是 0x140「The」＋ 0x141/0x142（blow／spell）＋ 0x143 ＋ 0x144 + 部位，
再依傷害輕重接 0x14A…0x158。

### 還沒走完的

射擊專用的 `sub_268D4`／`sub_26D3C`、法術 `sub_2818D`、戰利品與升級 `sub_289EE`，
以及主指令列 `sub_228B7` 逐項的裝備條件。敵人那一手（`sub_2374C`）見 RE-081。

## RE-081：敵人那一手怎麼決定

輸入與工具同 RE-070。新增探針 `tools/ida_probe_koltown_enemy_ai.py`，輸出
`workplace/analysis/koltown/enemy-ai.json`：`sub_2374C` 全 833 條、十七支被呼叫者
逐條反組譯、呼叫端視窗 `0x1F0C0`…`0x1F170`、十二塊 DGROUP 原樣位元組與七個環的
位移陣列。

### 回傳約定（`已證實`）

`sub_2374C` 不碰參戰者記錄的決策欄位，它把結果放進三個全域，由呼叫端寫回
（`0x1F104`…`0x1F14F`）：

| 全域 | 寫進 | 意思 |
|---|---|---|
| `word_31122` | +0x25 | 指令碼 |
| `word_30A78` | +0x23 | 攻擊選項 |
| `word_30916` | +0x24 | 防禦選項 |

方向（+0x28）與射擊目標則由 `sub_2374C` 自己寫。呼叫的前提是 `+0x01 != 0`
（那一名是敵方），否則規劃段改畫戰場等玩家選（`0x1F155`）。

### 怪物記錄與傷勢（`已證實`）

`sub_22296(i)` 把 `word_39A48` 指到 `DGROUP + 0xCD92 + ((i − 6) << 7)`——執行期的
怪物記錄表，一筆 128 byte，索引是參戰者編號減 6（隊員佔 0…5）。開頭讀兩個
位元組當閾值：

```
word_322F8 = 怪物記錄[+0x0D]      ; 一般的忍受度
word_322FC = 怪物記錄[+0x0E]      ; 已經在撤退時的忍受度
```

執行期那份 128 byte 的記錄，開頭 32 byte 是從 DGROUP `0xB966` 複製過來的
（`sub_1E3A8:0x1EBB4`，一次 0x20 個 byte），而 `0xB966` 是 `sub_1A4FE` 從
`MONSTERS` archive 讀進來的**怪物記錄本身**。所以那兩格就是原版資料檔裡的
`+0x0D`／`+0x0E`——名稱欄（`+0x00`…`+0x0C`：長度加最多 12 個字元）之後、金冠骰式
（`+0x0F`）之前那兩格。三十二隻的值已由 `tools/extract_monsters.py` 抽成
`flee_at`／`flee_recover`：

| 值 | 誰 |
|---|---|
| 100 / 0 | SKELETON、GOLEM、MUCK THING、SALAMANDER、ZOMBIE、SYLPH、DJINN |
| 30 / 30 | GREMLIN |
| 50 / 40 | BLOM |
| 55…80 / 10…50 | 其餘二十四隻 |

比的是**疲勞比例**（RE-130 更正，當初讀成傷勢比例）：
`sub_23683(i)` 算 `word_2FB4A = 50 × 疲勞 ÷ (力量 ＋ 健康)`，整支 AI 的分岔幾乎都在
比這個值。100／0 那七隻**永遠不撤退**——比例到不了 100，而到 100 的那一刻人就倒了
（RE-131）。

`sub_236AB()` 算這一手的時間額度，兩個全域拿同一個值（式子見 RE-131）：

```
free = 記錄[+0x10] − 記錄[+0x0E]                      ; 昏迷門檻 − 累積傷害
word_30D06 = word_2FBB6
           = [0x1C50+2i] + [0x1C50+2i] ÷ 2 − 疲勞 − 累積傷害 × 10 + free × 2
```

### 同心環搜尋（`已證實`）

戰場的搜尋單位是以行動者為中心的方環。環號 `word_349B2` 為 0…6，格數在
`[0x0FC0]`＝`08 10 18 20 28 30 38`，位移陣列由 `[0x0FD8 + 2×環]`（X）與
`[0x0FE6 + 2×環]`（Y）兩張指標表指出去。環 0 就是八個相鄰方向，順序與 RE-080 的
方向編號相同：

```
環 0  dx −1 −1  0  1  1  1  0 −1
      dy  0  1  1  1  0 −1 −1 −1     ; 左上起順時針
環 r  起點 (−r, 0)，沿邊順時針走一圈，格數 8r
```

`sub_24BB6(環, 索引, 篩選)` 等於 `sub_24C35(篩選, X + dx, Y + dy)`：掃參戰者陣列，
找站在那一格上、通過篩選的人，命中就把編號寫進 `word_3237E` 並回 1。篩選是位元遮罩：

| bit | 條件 |
|---|---|
| 0x01 | 必須是我方（+0x01 == 0） |
| 0x02 | 必須是敵方（+0x01 != 0） |
| 0x04 | +0x1E 必須非零 |
| 0x08 | +0x1E 必須為零 |
| 0x10 | +0x05 必須為零，而且只在智力擲骰通過時才檢查 |
| 0x20 | 指令碼必須是 0x0D 或 0x23 |

一律排除空位（+0x01 == 2）、自己與已經退出戰鬥的人（`sub_22866`）。實際用到的
遮罩是 0x11、0x18、0x19、0x1A、0x31。

`sub_2531C(上一個索引, 篩選)` 在同一個環上往前找下一個命中格：第一次傳 0xFFFF
就從 `rand(該環格數 − 1) − 1` 起跳並記在 `word_345DC`，繞回起點回 0xFFFF。
**起點是隨機的**，所以同樣的戰況不會總是選同一個目標。

`sub_24E2B(環, 索引)` 判那一格能不能站：磚塊編號查 `[0x0FC8]` 起十個 byte 的
位元圖（取位元同樣用 `byte_1312`），位元有設就是擋路。這張與 RE-080 的擋視線
位元圖（0x10CE）是兩張不同的表：

```
擋路   0x0FC8: 00 10 9a ff f1 ff 17 ff d0 7f
擋視線 0x10CE: ff 80 01 ff f1 ff 17 f9 76 7f
```

### 智力擲骰（`已證實`）

`sub_252CB(值, 門檻)` 回報 `值 × 等級 ÷ 3 > 門檻`。開頭先擲一個
`word_3AC5E = rand(100)` 存起來，整支 AI 共用這一個骰：

```
sub_252CB(記錄[+0x0C] 智力, word_3AC5E)
```

通過才做戰術判斷（`sub_253E7`），也才會在挑目標時檢查 0x10 那一位。等級越高、
智力越高越容易通過——這是原版把「聰明的怪物」做出來的方式。

### 決策樹（`已證實`）

依序判，先成立的先出：

1. **兩隻手臂都廢**（+0x15 與 +0x17 都 ≥ 0x80）→ 直接跳到移動。
2. **撤退狀態**（+0x29 != 0）：傷勢 < `word_322FC` 就清掉旗標回到正常判斷，
   否則往下走第 3 條。
3. **傷勢 ≥ `word_322F8`**（`0x23835`…`0x238C1`）：八個方向掃一次「貼著我的隊員」
   （`sub_24BB6(0, 方向, 0x19)`）：
   - **有人貼著** → 跳到移動段（往外逃）。那裡再檢查一次傷勢，但進得來就一定成立。
   - **八個方向都沒人** → 看兩個旗標：
     - `+0x29 == 0`（還沒進入撤退狀態）→ 指令碼 5（原地喘息），並記 `+0x29 = 1`
     - `+0x2A == 0`（已在撤退，但上一手沒挨打）→ 同上
     - 兩個都非零（已在撤退而且還在挨打）→ 跳到移動段，繼續逃
5. **手上那一格空著**（怪物記錄 `[word_39A48 + 0x20]` 為零，也就是 +0x20 那筆
   16 byte 的武器記錄第一個 byte 是 0）：**參戰者記錄**的 +0x2B 非零就清掉去找方向，
   否則指令碼 0x26（撿，攻擊選項 0、防禦選項 2）。兩個偏移分屬兩份記錄，
   而且 +0x2B 那一條走不到——見 RE-116。
6. 其餘走**找目標**：智力擲骰過就先 `sub_253E7` 反制掃描；沒有結論就在環上
   找目標，可見（`sub_25D0F`）且環號 < 4 又有右臂就射擊（指令碼 0x23，並把目標
   座標記進 `[0x1A74 + 2i]`／`[0x1B36 + 2i]`、+0x1D = 1），否則貼近打（0x21）。

找不到任何目標時（`sub_2531C` 繞完一圈都是 0xFFFF）改走 `0x240B9`：從隨機方向
起繞八格，第一個能站又沒人的方向就往那裡移動。

### 貼近打那一段的三個選項怎麼填（`已證實`）

`0x23CD6`…`0x23D8B`。進來時 `word_30A78`（攻擊選項）已經有值：環 0 找到目標那一條
設 `0x0B`（`0x23C81`，同時 `word_30916 = 7`），反制掃描那一條是從對手抄來的。

```
word_31122 = 0x21                       ; 武器攻擊
word_34A08 == 0 → 式 = sub_2578F() + 2  ; 抽攻擊式，超過 0x0A 就退回 1
否則            → 式 = 1
舊 = word_30A78 ; word_30A78 = 式
式 == 1  → word_30916 = 2
舊 == 0  → rand(2) == 1 ? word_30916 = 0 : 2
否則     → 部位 = sub_2590F(舊)          ; **列號是「進來時的攻擊選項」**
           部位 == 0     → word_30916 = 0
           部位 + 1 > 6  → word_30A78 = 0、word_30916 = 1
           否則          → word_30916 = 部位 + 1
```

`word_34A08` 是**被困住過幾次**：`sub_2374C` 開頭歸零，移動段繞完八個方向都站不下
而且傷勢還沒到門檻時加一（`0x23994`），非零之後攻擊式就固定是 1。

**`word_30916` 寫進 `+0x24`，而那一格在這一名被攻擊時是防禦選項**（RE-105）——
也就是說敵人選的「命中部位 ＋1」同時就是它的招架姿態，同一格兩種用途
（`sub_26D76` 看 `d.Guard != 0` 才算招架次數）。**貼近打那一手要填的是三個選項，
不是只有攻擊式**；少填 `+0x24` 的話敵人被打時一次都不會招架，而單元測試看不出來。

`0x23CA7` 另有一條擾動：種類非零的怪物有 1/3 機率（`rand(3) == 1`）放棄攻擊改成
移動，所以敵人不會每回合都撲上來。

### 目標在哪一格 → 方向（`已證實`）

貼近打之前先用 `sub_25D7A(1)` 沿視線走一步，得到下一格座標，再查
`[0x10D8]`＝`07 00 01 00 06 00 02 00 05 04 03`：

```
索引 = (下一格Y − Y + 1) + 4 × (下一格X − X + 1)
```

九格解出來的方向與 RE-080 由 `0x0B76` 反推的定義（上、右上、右、右下、下、
左下、左、左上）完全一致，是獨立的第二個來源。那個方向站不了人就依序試
方向 −1、方向 +1，都不行才走隨機繞圈。

### 移動決定走多遠（`強推論`）

決定移動之後（`0x239D7`）先寫 +0x28 = 方向，再把三個基礎權重抄進暫存陣列
`byte_37CF8`／`37CF9`／`37CFA`（來源 `byte_3496A`／`3496B`／`3496C`），
然後照狀況打折：

```
兩腿都還在（+0x19、+0x1B 都 < 0x80）而且環號 < 7 → byte_37CFA = 0
否則：環號 < 2 → byte_37CFA ÷= 2
傷勢 > 49 → byte_37CFA ÷= 2
sub_251B0(0, 6)：word_2F940 = 6 × word_30C88（負重）
sub_2526C()：把 word_30D06 ÷ word_2F940 夾在 1/3…1
byte_37CFA = byte_37CFA × word_30D06 ÷ word_2F940，做兩次
```

三個權重加總（為零就當 1）之後，第 2 與第 1 項正規化成 `值 × 255 ÷ 總和`，
再擲 `rand(256) − 1` 做輪盤，選出 0、1 或 2：

```
word_31122 = 0x27（移動）
word_30A78 = 選中 + 0x3C          ; 移動方式圖號 0x3C／0x3D／0x3E
word_30916 = 選中 == 0 ? 2 : 0
```

三張基礎權重表的來源**已經由 RE-092 解出來**：戰鬥初始化時從 DGROUP `0x1092`／
`0x10A6`／`0x10AE` 複製過來，內容分別是 `6 6 5 4 6 4 4 6 6 5`、`1 3 4 4 4 4 2`
與 `12 24 72`。當初找不到是因為只搜了**具名參照**——實際的寫入是
`mov [bx+6A9Ah], al` 這種帶基底暫存器的形式，具名符號掃不到，要對位址做範圍掃描。

### 加權輪盤（`已證實`）

`sub_25A3A(n)` 是攻擊式與命中部位共用的抽樣器。權重放在暫存陣列
`[-0x61D8]`（DGROUP 0x9E28）的兩段：`tmp[i]` 是基礎權重、`tmp[0x10 + i]` 是
情境權重。

```
for i in 0…n−1:
    w = tmp[0x10 + i] 自乘「等級」次        ; w^等級
    w ÷= [0x10C6 + 等級]                    ; 01 01 02 04 08 10 20 40 ＝ 2^(等級−1)
    acc[i] = w
總和 = Σ acc[i] × tmp[i]（為零就當 1）
總和反覆 ÷ 255 直到裝得進 16 bit，同樣的次數套回每一項
r = rand(256) − 1；逐項扣 acc[i]，扣成負的就選中；掃完沒中回 0
```

`w^等級 ÷ 2^(等級−1)` 讓等級越高的怪物越偏向權重高的選項，低等級的接近均勻亂選。

`sub_2578F()` 抽武器攻擊式：基礎權重來自 `[0x6AD2]`，情境權重是
`[0x0FF4 + 10 × 防禦選項 + i]`，再乘上「這一式能不能用」——
`[0x109C + i] & 怪物記錄[+0x2D]` 有交集算 2、沒有算 1。`sub_2590F(攻擊式)`
抽命中部位：基礎權重 `[0x1A9A]`，情境權重同一張 `[0x0FF4]` 但列號換成攻擊式，
其中索引 < 2 或 == 6 的三項另外乘 `word_2F940 ÷ word_30D06`。
`[0x0FF4]` 是 16 列 × 10 byte 的權重矩陣，已原樣收在探針輸出裡。

`[0x6AD2]` 與 `[0x1A9A]` 兩張基礎權重表和 `byte_3496A` 同一個來源，
內容見 RE-092：`6 6 5 4 6 4 4 6 6 5` 與 `1 3 4 4 4 4 2`。

### 反制掃描（`已證實`）

智力擲骰過關才跑 `sub_253E7()`：繞著自己那一環，對每個找到的我方算一個優先度，
取最高的，並把對方的攻防選項抄過來。

| 優先度 | 情形 | 抄什麼 |
|---|---|---|
| 5 | 對方已規劃、要用武器攻擊（0x21）、而且方向對著我 | 對方的 +0x23、+0x24 |
| 4 | 對方還沒規劃 | 攻擊選項 0x0B、防禦選項 7；若對方指令是 0x21 且 rand(2)==1 就改抄對方的 |
| 3 | 對方已規劃、要近戰（0x21／0x29）、方向對著我，但上一列沒成立 | 攻擊選項 0x0B、對方的 +0x24 |
| 2 | 對方有防禦選項 | 攻擊選項 0、對方的 +0x24 |
| 1 | 對方要移動（0x27） | 同上，另外呼叫 `sub_25653` 側翼 |

「方向對著我」的判準是 `對方的 +0x28 XOR 我看到他的方向 == 4`——方向編號差 4
就是正對面。掃完一圈有結論就寫 `word_30A78`／`word_30916` 回 1，否則回 0
讓主流程繼續往下判。**「已規劃」那幾列還會再經過一個共同出口重算一次優先度**，
所以 5 與 3 不是最終分數；逐條的算式見 RE-104。

`sub_25653(目標)` 是側翼：從自己現在的方向出發，依方向編號的奇偶決定要掃幾格
（奇數 5 格、偶數 6 格），算出自己站在對方的哪一側再把方向偏過去，繞到目標側面。
逐條的算式與那個 `> 8` 的夾法見 RE-104。

### 還沒走完的

三張基礎權重表的來源**已由 RE-092 解出**；`byte_2EF75` 還沒定位。指令碼 0x26
的意思與 `sub_25D7A` 各個 mode 的差異還沒解。

參戰者記錄那幾個旗標，**+0x29／+0x2A／+0x2D 已經解出來**（寫的人確實在別支，
但都在 `sub_1E3A8` 與 `sub_26D76` 裡）：

| 位移 | 意思 | 誰寫 |
|---|---|---|
| +0x2D | **從上一次輪到自己之後挨的傷**，逐次累加 | `sub_26D76:0x2762E`、`sub_2818D:0x285AF` |
| +0x2A | 上一手的 +0x2D | `0x20E64` 一手執行完的收尾搬過來 |
| +0x29 | 撤退狀態 | AI 自己：`0x2381D` 清 0、`0x238C1` 設 1 |

`0x20E64` 那個收尾同時把 +0x2D 與 **+0x0F（招架次數）歸零**——兩格都是「這一手」
的計數，不是整場的。

**+0x2B 在這一份執行檔裡找不到任何把它設成非零的地方**：三處參照分別是
`0x203E0`（敵人開始規劃時清 0）、`0x23BD4`（AI 讀）與 `0x23BF0`（AI 清 0），
八種定址方式都掃過了。AI 那一條「+0x2B 非零就改成隨機方向移動」因此走不到。
先照實記，不當成「一定是死碼」——整塊寫入的 writer 靜態掃不到（RE-098 的教訓）。

`+0x1D`（**已上弦**）與 `+0x1E`（**騎在坐騎上**）的語意已由 RE-093 解出，這裡補
writer：前者在裝填那一手做完設 1（`0x207E9`）、射出去清 0（`0x20860`），主指令列
推出射擊圖示時也設 1（`sub_228B7:0x229F5`）；後者在移動方式選到第 3 式以後設 1
（`sub_26384:0x263C6`），下馬清 0（`0x20740`）。

只剩 `+0x05`。它是 `sub_21FCD(i, kind)` 依 `kind` 設的四格之一
（kind 0 → `+0x04`＝1 且 `+0x03` 由 0 變 1；kind 1 → `+0x05`；kind 2 → `+0x06`；
kind 3 → `+0x03`＝2），而 `kind` 來自 `sub_21E0B` 讀裝備欄位再經 `sub_22376` 換算
——**是某件裝備賦予的能力**，四格分別是什麼還沒解。AI 只在一個地方看它
（篩選遮罩 0x10：`+0x05` 為零、而且只在智力擲骰通過時才檢查），所以那一格影響的
是「聰明的怪物挑不挑得到某些目標」。

> **這一段當初寫著「這幾項要靠執行期取樣，不是再多讀幾支函式能補上的」。**
> 那句話錯了：三張表就是再多讀一支函式（`sub_1E3A8` 的初始化那一段）補上的。
> 教訓寫成規則——**找不到 writer 時，先確認搜的是「具名參照」還是「位址」**。
> 帶基底暫存器的寫入（`mov [bx+6A9Ah], al`）不會出現在具名符號的 xref 裡，
> 要對位址做範圍掃描才看得到。

## RE-082：戰場上玩家那一手

輸入與工具同 RE-070。新增探針 `tools/ida_probe_koltown_battle_commands.py`，輸出
`workplace/analysis/koltown/battle-commands.json`：`sub_228B7`（535 條）、
`sub_24131`（699 條）、圖示列元件與四支條件判斷逐條反組譯，主指令列選完之後的
分派段（`0x1F3B0`…`0x1F6BA`）與三列子選單各一個位址視窗，另加八塊 DGROUP 位元組。

### 裝備記錄的基底（`已證實`）

`sub_22278(i)` 與 RE-081 的 `sub_22296(i)` 是一對，設同一個全域：

```
隊員（sub_22278）：word_39A48 = DGROUP + 0xBB88 + 0x300 × i     ; 角色記錄，一筆 768 byte
敵人（sub_22296）：word_39A48 = DGROUP + 0xCD92 + ((i − 6) << 7) ; 怪物記錄，一筆 128 byte
```

`sub_228B7` 另外用 `word_39A52 = 0x300 × i` 當位移，欄位一律以
`[word_39A52 + 位移 − 0x4478]` 取，也就是同一塊角色記錄。

### 主指令列逐項的條件（`已證實`）

`sub_228B7(行動者)` 先清空圖示堆疊，推 YES（7），數一下廢掉的手臂
（+0x15、+0x17 有幾個 > 0x80，記在 `word_2FBB2`），兩隻都廢就跳過所有武器類圖示。
之後逐項判：

| 圖 | 條件 |
|---|---|
| 0x22 | 有武器（[0x30] != 0）、傷害碼 bit0 為 1、種類 bit1 不與單臂衝突、種類高三位元為零、種類不是 6／0x0A／0x0B、+0x1D 為零 |
| 0x23 | 同上但種類是 6／0x0A／0x0B，或 +0x1D 非零；推完設 +0x1D = 1 |
| 0x21 | 種類高三位元非零而且 +0x1E 為零 |
| 0x29 | +0x1E 為零 |
| 0x0D | 沒有武器，而且 0x200…0x2F0 每 0x10 一筆之中有非零的 |
| 0x25 | 有武器、[0x190] 非零、種類高三位元非零 |
| 0x16 | 沒有武器或 [0x190] 為零，而且 [0x190] 非零 |
| 0x24 | 同上但 [0x190] 為零，且種類高三位元非零 |
| 0x15 | 有武器 |
| 0x26 | +0x1E 為零，而且地上東西的座標表（[0x2BAE]／[0x2D9E]，16 筆）有一筆與自己同格 |
| 0x28 | +0x1E 非零、腳下那一格能站（`sub_24E2B(0, 8)`）、而且沒有別人同格（`sub_227C0`） |
| 0x3F | +0x1E 非零時無條件 |
| 0x27 | +0x1E 為零，而且至少一隻腿還在（+0x19 或 +0x1B < 0x80） |
| 5 | 無條件，永遠是最後一格 |

`sub_24E2B(0, 8)` 用的是環 0 的第 9 項：環 0 的位移陣列除了八個方向之外還多一項
`(0, 0)`，所以索引 8 就是「腳下這一格」。`sub_227C0(i)` 掃全部參戰者找有沒有
別人與 i 同格且沒退出戰鬥。

### 選完之後的分派（`已證實`）

`sub_11722` 回傳選中的圖號，`0x1FA02` 起是分派表：

| 圖號 | 去哪 | 做什麼 |
|---|---|---|
| 5、0x15、0x16、0x24、0x25、0x26 | `0x1F3B2` | 攻擊選項與防禦選項都設 0，直接收尾 |
| 0x0D | `0x1F3C1` | 背包清單 → 用法清單 → 選目標格 |
| 0x21 | `0x1F6A3` | 選目標格 → 武器攻擊式 |
| 0x23 | `0x1F7A2` | 防禦選項 0 → 選目標格（mode 2） |
| 0x27、0x3F | `0x1F7C2` | 選目標格 → 移動方式 |
| 0x28 | `0x1F914` | 指令碼直接改成 0x28，選項 0／2 |
| 0x29 | `0x1F929` | 選目標格 → 徒手攻擊式 |

收尾都走 `0x1FA6D`：`word_37CF2`／`word_30A78`／`word_30916` 寫進 +0x25／+0x23／
+0x24。這是 RE-081 那三個全域的鏡像寫回點——敵人在 `0x1F104`、玩家在 `0x1FA6D`，
兩邊寫同樣的三個欄位。

### 三列子選單（`已證實`）

**武器攻擊式**（`0x1F6BA`，圖示 0x0F、0x2A…0x2E）：
`攻擊選項 = [0x0B42 + 圖號 − 0x2A]`，表是 `00 01 02 05 08`。選項為 1 時防禦選項
直接設 2 收尾；選項非 0 會先跑 `sub_24A02`（見下）；之後一律跑防禦式選單。

**徒手攻擊式**（`0x1F940`，圖示 0x0F、0x2A、0x37…0x3A）：
`攻擊選項 = 圖號 − 0x36`，負數夾成 0，值域 0…4。

這兩列的用途與 RE-080 原本的標註相反，判準有三個：分派表把武器（0x21）送到
`0x1F6BA`、徒手（0x29）送到 `0x1F940`；徒手的裝備欄查 `[0x0FD2 + 選項]`
（`00 50 60 00 40 10`，只有六筆），值域必須 ≤ 5，只有 `圖號 − 0x36` 裝得下；
而 `[0x0B42]` 給出的 0…8 正好是 `[0x110A + 14 × 攻擊選項]` 那張 128-byte 表的
九列。徒手的四個圖示（0x37…0x3A）也剛好對上 RE-080 已證實的四句徒手訊息
0x128…0x12B（kicks／throws／butts／swings）。

**移動方式**（`0x1F7D9`，圖示 0x0F、0x3C…0x3E、0x3F、0x40、0x35）分兩組：

```
+0x1E 為零           → 推 0x3C、0x3D；+0x03 非零再推 0x3E
+0x03 == 2 或 +0x1E 非零 → 讀腳下磚（sub_24E2B(0, 8) 順便設 word_3499A）
                          磚不是 0x0C 或 +0x1E 非零 → 推 0x3F、0x40、0x35（RE-148）
攻擊選項 = 選中的圖號本身
防禦選項 = 選中 0x3C 時 2，其餘 0
```

防禦選項那一條與 RE-081 敵人 AI 的「輪盤選 0 就填 2、否則 0」獨立吻合——
敵人的三個候選就是 0x3C／0x3D／0x3E。

**防禦方式**（`sub_24AF8`，圖示 0x0F、0x2A、0x30…0x34、0x36）：
`防禦選項 = 圖號 − 0x2F`，負數夾 0，等於 7 時減 1。0x35 不在列上，所以
0x36 補回 6，值域 0…6。

**體型比較那一列**（`sub_24A02`，圖示 0x0F 加 0x41 或 0x2F／0x41／0x42）：
面前那一格沒有符合遮罩 0x18 的人就只推 0x41；有人就比體型
（目標 +0x0B − 自己 +0x0B），差距 < 100 才多推 0x2F，另外推 0x41、0x42。
選中之後 `攻擊選項 += 圖號 − 0x40`（0x2F 先換成 0x40）。

### 選目標格（`已證實`）

`sub_24131(mode)` 是游標互動迴圈，回 0xFFFF 表示取消。

```
mode 1（近戰、移動）：游標起點是面前那一格（方向查 [0x0B76] 換成 3×3 格），
                     夾在 3…5，而且不准停在中心 (4,4)——移到中心就再往同方向走一步
mode 2（射擊、用物品）：起點是上次記住的目標（[0x1A74 + 2i]／[0x1B36 + 2i]），
                     夾在 0…8，而且不准落在 2…6 的內圈——方向鍵移進去會把位移乘三
                     跳到外圈（之後不再夾），滑鼠點進去才還原成上一格（`0x24519`）
```

按鍵除了八個方向鍵（0x4800 上、0x4B00 左、0x4D00 右、0x5000 下與四個斜向）之外，
掃描碼 0xFF 是滑鼠：座標落在 X 0x130…0x250、Y 8…0x98 之內就換算成格
（`(X − 0x130) ÷ 0x20`、`(Y − 8) ÷ 0x10`）。`.`／`>` 與 `,`／`<` 移圖示列的白框，
空白鍵翻 `word_303FC` 重畫。

游標停在有人的格上會切換右側資訊框顯示的對象（`word_37D2A` 改成精靈編號 − 1，
編號 6 時查 `[0x1C90 + 格]`），`sub_2324F` 印那個人的資料——**敵人的細節要智力
檢定才看得到**（`sub_252CB(對方智力, word_3B264)` 不成立就只印簡略）。游標離開
有人的格就還原成自己。

Return 確定：白框不在第一格（`word_2DF3A != 0`，也就是選了 U-TURN）回 0xFFFF；
否則

```
mode 2：[0x1A74 + 2i] = 自己X + 列 − 4；[0x1B36 + 2i] = 自己Y + 欄 − 4，回 0
mode 1：+0x28 = [0x0B6C + 3 × (列 − 3) + (欄 − 3)]，回 0
```

`[0x0B6C]` 是 `07 00 01 06 08 02 05 04 03`，與 `[0x0B76]`（`01 02 05 08 07 06 03 00 04`）
互為反表，八個方向逐一往返一致，中心格對到 8（無效方向）。這是 RE-080 方向定義的
第三個獨立來源。

### 兩段死碼（`已證實`）

`0x247E7` 與 `0x2483F` 兩段都被前一條無條件跳躍跳過，永遠走不到：前者把索引 6
起的參戰者頭部設 0xFF 再結算，後者重畫所有參戰者。看起來是原版留下的除錯鍵
（按 1 清場、按 2 重畫），不進 remake。

### 還沒走完的

角色記錄的 +0x190、+0x200…+0x2F0（0x0D 的清單來源，一筆 0x10 byte、最多 16 筆，
名稱是 5-bit 壓縮）、參戰者記錄的 +0x03（移動方式的門檻）、+0x1D（射擊過了）、
+0x1E（不能動）、+0x26／+0x27（用物品選的物件與用法）語意都還沒定。
圖示 0x15／0x24／0x16／0x25／0x26 的條件已經讀出來，但條件與 RE-080 由 KOLDATA
記錄推出的語意（丟／撿）還沒對上，暫不改動那一份的標註。磚塊 0x0C 在移動方式列的
作用見 RE-148。

## RE-083：主指令列的原版同狀態對拍

輸入與工具同 RE-070。remake 這一側是
`docs/verification/remake-parity/shots/world-quest/field.png`，由
`tools/run_kol_shots.sh` 依 `workplace/specs/quest-intro.txt` 重生；原版那一側是
`docs/verification/character-ui/world-quest-run1/frames/frame-886.png`。

### 白框初值在第 0 格（`已證實`）

`sub_11722` 先把每一格畫出來、框成亮藍（`sub_1B90B(格, 9)`），迴圈結束再單獨把
第 0 格框成白色（`0x1178D` 的 `sub_1B90B(0, 0x0F)`）。所以剛進戰場時白框一定在
最左邊那一格。

`sub_228B7` 傳給 `sub_11722` 的 `word_2EA1A + 4` 不是起始位置而是模式：
`sub_11722` 只比它等於 1（跳過選單迴圈）與等於 6（設 `word_2DF48`）兩種。

這一點決定了對拍的基準。原版那一輪的按鍵序列（`world-quest-run1` 的 checkpoint
108…110）是「進戰場 → `>` → `>` → Return」，收據記的畫格是**按鍵前**的穩定畫面，
所以 frame-886 才是剛進戰場、白框在第 0 格的那一張；frame-887 與 888 的圖示內容
相同，只有白框分別移到第 1、2 格。

### 七格逐像素相同（`已證實`）

Poontang 手上是 Long Spear（種類 0x9E、傷害碼 bit 0 為 1），四肢健全，穿戴欄的
第十格是空的。照 RE-082 的條件組出來是 YES、武器攻擊、徒手、丟、撿、移動、休息，
KOLMPICS 圖號是命令碼加三。圖示列整區 (32, 170) 216×22 共 4,752 個像素與
frame-886 **零差異**，含七個圖示、六個亮藍框與第 0 格的白框。

這一對用的是原版角色檔裡真實的裝備數字，不是反推出來的最小條件，所以它同時證實
了 RE-082 那幾條條件的取值方向。

### 順帶修掉的一個回歸

裝備 typed data 的抽取（`tools/extract_character_roster.py`）把 `equipment` 放進了
`sheet` 這一層，而 `internal/roster` 的 `Slot.Equipment` 是從槽位這一層讀。兩邊
對不上，所以 `Worn` 一直是十格全 nil——指令列因此只組得出空手的四格，SPEC-009 的
近戰結算也拿不到武器。抽取器已改成把 `equipment` 放在槽位層並重生 typed data。

**這個回歸不會被單元測試抓到**：規則層的測試自己餵 `Member`，走不到 JSON 那一段。
抓到它的是拿原版畫格對拍。

## RE-084：執行段的順序與那一手怎麼做出來

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_battle_commands.py` 的
`execution` 視窗（`0x1FD00`…`0x20900`，1,000 條）、`attack_target` 視窗
（`sub_26D76` 的開頭）與 `sub_26384`（移動，207 條）。

### 鍵值（`已證實`）

規劃整輪做完、玩家在「Begin next round?」答應之後，執行段**另外排一次順序**
（`0x1FD21`…`0x1FF4A`）。每一名先把自己的編號寫進 +0x21，空位跳過，其餘算：

```
sub_23683(i)                                 ; word_2FB4A = 傷勢
鍵值 = 快捷(+0x09) − 快捷 × 傷勢 ÷ 200
sub_24FD3()                                  ; word_30C88 負重、word_37CF0 武器速度
鍵值 −= word_30C88 ÷ 10
時間 = 指令 0x29 → 8
       指令 0x27 → 6
       指令 0x23 → 1
       其餘     → [0x10B2 + 攻擊選項]，而且攻擊選項 == 1 時再 ÷ 2
鍵值 −= (word_37CF0 ÷ 2) × 時間 ÷ 10
鍵值 += rand(100)
鍵值 < 0 就夾成 0
```

`[0x10B2]` 是 `00 0f 07 07 07 06 06 06 08 08 08 00 00 02 01 02`。

射擊（0x23）另外打折：讀射擊武器欄的種類（`word_39A48` ＋ 隊員 0x3D／敵人 0x2D），
**不是 0x12 也不是 0x16 就把鍵值除以 2**（`0x1FEDE`…`0x1FF06`）。

`sub_2616C` 排序是鍵值**小到大**，而執行迴圈從陣列尾端往回走
（`word_2F972` 由 `word_2FBC0` 遞減，`0x1FF5B`），所以**鍵值大的先動**——
快捷高、負重輕、指令快的先出手。

### 兩處原版的 dead code（`已證實`）

- 移動（0x27）且攻擊選項為 0 時，原版算了 `鍵值 ÷ 2`，但 `idiv` 之後
  **沒有寫回** `[0x2D78 + 2i]`（`0x1FF2F`…`0x1FF3E`）。對照射擊那一條
  （`0x1FEF2`）就有寫回。所以這一條折扣實際上不生效。
- 選目標格那一段的起點檢查（RE-082）是同一類：算了、判了，結果沒有用。

### 一手的分派（`已證實`）

執行迴圈取 `actor[尾端][+0x21]` 當行動者，跳過已退出戰鬥的與空位，把 +0x25／
+0x23／+0x24 讀回三個全域，然後：

| 指令 | 做什麼 |
|---|---|
| 0x27、0x3F | `sub_26384` 移動 |
| 0x15 | 撿：掃 `[0x2BAE]` 十六格找空的，把自己的座標寫進去；十六格都滿就印記錄 0x10C |
| 0x21、0x29 | 攻擊選項為 0 就把指令歸零，否則 `sub_26D76(1)` |
| 0x0B | 防禦選項設 2，印記錄 0x118 |
| 0 | 印記錄 0x117 |
| 5 | `sub_2625A()` 為零時印記錄 0x119「is resting!」 |

### 怯戰（`強推論`）

攻擊類的指令（0x21、0x23、0x0D、0x26、0x29 之一）在做之前多一道檢定
（`0x200AA`…`0x2016A`）：

```
條件：word_3AC58 != 0、行動者是我方（+0x01 == 0）、這一手是攻擊類、而且 +0x06 == 0
門檻 = ((力量(+0x08) + 智力(+0x0C)) ÷ 2) × 等級(+0x02) ÷ 3
rand(100) >= 門檻 → 指令改成 0x0B
```

門檻的式子與 RE-080 的逃走判定同型。推論等級是 `強推論`：`word_3AC58` 與參戰者
記錄 +0x06 的語意還沒定，只知道它們是這道檢定的兩個開關。

### 攻擊打到誰（`已證實`）

`sub_26D76(arg_0)` 開頭先取自己的方向（+0x28），`arg_0` 非零時用
`sub_24BB6(0, 方向, 8)` 看面前那一格有沒有人：

- 沒有：徒手（0x29）印記錄 0x11F、其餘印 0x120，整支就結束——**揮空**。
- 有：`sub_24BB6` 已經把那一名的編號寫進 `word_3237E`，那就是目標。

遮罩 8 只有 bit 3（+0x1E 必須為零），**沒有分敵我**——面前站著自己人也打得到。
之後才是 `sub_26AC2`（武器數字）、`sub_23683`（傷勢）與 SPEC-009 的整條數字鏈。

## RE-085：移動那一手

輸入與工具同 RE-070。`sub_26384`（207 條）由探針
`tools/ida_probe_koltown_battle_commands.py` 倒出。

### 一次只走一格（`已證實`）

執行段遇到指令 0x27 或 0x3F 就呼叫 `sub_26384`。整支函式只把座標加一次環 0 的
位移，**沒有點數、沒有步數迴圈**：

```
方式 = 攻擊選項(+0x23) − 0x3C          ; 圖號 0x3C…0x40 → 0…4；0x35 → 負 → 5
方式 > 2 → actor[+0x1E] = 1
方向 = actor[+0x28]
新X = actor[+0x1F] + [0x0C4E + 2 × 方向]
新Y = actor[+0x20] + [0x0C3C + 2 × 方向]
擋住了 → 印記錄 0x10A；沒擋 → 寫回座標、印記錄 0x10B
```

先前把「移動指令 0x27 的點數規則」列為待解（RE-080 末段、SPEC-008）是把移動方式
當成了距離。移動方式只有兩個作用：方式 3…5 會把 +0x1E 設起來，以及在執行段的
鍵值裡當時間成本（固定 6，不看方式）。

### 三種擋法（`已證實`）

依序判，任何一項成立就走不動：

1. **地形**：`sub_24E2B(0, 方向)` 說目的地那一格擋路。但 +0x1E 非零時有例外——
   目的地的磚塊編號（`word_3499A`，`sub_24E2B` 順便設的）落在 0x20…0x22、
   等於 0x2E、或大於 0x37 才真的擋，其餘擋路磚都穿得過去。
2. **腳下**：+0x1E 非零而且腳下那一格的磚是 0x0C 時走不動。
3. **有人**：`sub_24BB6(0, 方向, 遮罩)`，遮罩在 +0x1E 為零時是 8、非零時是 4。
   也就是**沒有 +0x1E 的人擋沒有 +0x1E 的人，有 +0x1E 的人擋有 +0x1E 的人**。
4. **界限**：新座標兩軸都要落在 4…0x3B。戰場陣列是 64×64，但可走的只有中間
   4…59，最外圈四格進不去。

### +0x1E 的行為（`強推論`）

把 RE-082 與這一支合起來，+0x1E 這個旗標的行為是：

| 狀態 | 指令列 | 移動方式 | 地形 | 誰擋你 |
|---|---|---|---|---|
| 為零 | 有 0x29 徒手、0x27 移動、0x26 | 0x3C、0x3D（+0x03 非零再加 0x3E） | 照 `[0x0FC8]` 位元圖 | +0x1E 為零的人 |
| 非零 | 換成 0x28、0x3F | 0x3F、0x40、0x35 | 大部分擋路磚穿得過去 | +0x1E 非零的人 |

後三種移動方式要 +0x03 為 2（只有 Kelden），而且腳下磚不是 0x0C 或 +0x1E 已經非零
（RE-148）；選了它們就會把 +0x1E 設成 1。行為上像騎乘：踩到某種格子才騎得上去、騎著能跨越地形、下來是另一個
指令。**但原版沒有任何文字或圖形證據支持這個命名**，所以 remake 只照行為實作，
欄位名沿用位移。

### 訊息（`已證實`）

`sub_2625A()` 回零時才印：走不動是記錄 0x10A、走了一步是 0x10B，兩者都印完等一個鍵
（`sub_1B100(5)`），走了一步還會重畫戰場再等一次。`sub_2625A` 的語意未定，
它在執行段的三個地方都當成「要不要印訊息」的開關。

## RE-086：訊息的代換碼

輸入與工具同 RE-070。`sub_1A8FD`（178 條，331 個呼叫點）與 `sub_265F3`
（226 條，只有一個呼叫點）由探針
`tools/ida_probe_koltown_battle_commands.py` 倒出。文字取自
`assets/original-derived-data/ui-text.json` 的 KOLDATA 395 筆。

### 兩個記號（`已證實`）

`sub_1A8FD` 逐字掃記錄時只認四種記號（`0x1A94D`…`0x1A9B3`）：

| 記號 | 處理 |
|---|---|
| `0x0D` | 記錄結束 |
| `\|` (0x7C) | 讀下一個字元交給 `sub_265F3` 代換 |
| `]` (0x5D) | 換成一個空白 |
| `@` (0x40) | 換行：X 回到 `word_2FB58`，Y 加 `2 × word_2DF18 + 6` |
| `~` (0x7E) | 後面三個字元是 `Vxx`／`Hxx`／`Cxx` 的參數 |

`]` 只是「保證這裡有一個空白」，它常出現在句尾（`The]`、`, and]`），
因為下一段文字會直接接在後面。

### 十一個代換碼（`已證實`）

`sub_265F3` 是一張 `cmp`／`jmp` 的分派表（`0x267F9` 起）。行動者是
`word_37D2A`、目標是 `word_3237E`，兩邊都用參戰者記錄的 +0x07（性別，
隊員取角色記錄 0x1A）選代名詞：

| 碼 | 代換成 | 出處 |
|---|---|---|
| `\|A` | 目標的所有格：`KOLDATA[0x110 − 性別]`（his／her） | `0x26618` |
| `\|B` | 行動者的所有格 | `0x26641` |
| `\|C` | 目標的受格：`KOLDATA[0x10E + 性別]`（him／her） | `0x2666A` |
| `\|D` | 行動者的受格 | `0x26691` |
| `\|E` | 行動者手上武器的名字：隊員讀角色記錄 +0x30、敵人讀怪物記錄 +0x20，5-bit 解碼 | `0x266B8` |
| `\|F` | 目標的名字：隊員直接印角色記錄開頭的 C 字串；敵人先印 `KOLDATA[0x140]`（`The]`）再印怪物名字表 `0xB967` | `0x26714` |
| `\|G` | 行動者的名字：`sub_2687F`，與 `\|F` 同一套規則，只是換成 `word_37D2A` | `0x2675D` |
| `\|H` | `[0x9D20 + 16 × word_30D02]` 的 5-bit 名稱 | `0x26765` |
| `\|I` | 行動者角色記錄 **+0x190** 那一格的 5-bit 名稱 | `0x26795` |
| `\|N` | `sub_1B8B8(word_30D02)`（還沒讀，看起來是印數字） | `0x267C4` |
| `\|S` | `[0x9E28]` 那一塊暫存區的 5-bit 名稱 | `0x267D3` |

代換之前，`word_345E0` 非零時會先補一個空白（`0x265FC`）。KOLDATA 裡每一句帶代換碼
的訊息都需要這個空白才讀得通（`kicks|B leg` → `kicks his leg`），所以 remake 一律補。

### 每一手開頭先印名字（`已證實`）

執行段每做一手都先呼叫 `sub_2685A`（`0x2005E`）：清一次（`sub_1C1A4`）、印行動者的
名字（`sub_2687F`）、再印一個空白。所以畫面上看到的整句是

```
<行動者的名字> <記錄展開之後的內容>
```

例如「Poontang is resting!」、「The BINDERAK moves!」。`sub_2687F` 與 `|F` 是同一套
規則：隊員直接印角色記錄開頭的 C 字串，敵人先印 `KOLDATA[0x140]`（`The]`）再印
怪物名字表 `0xB967`——差別只在讀的是 `word_37D2A`（行動者）還是 `word_3237E`（目標）。

### 順帶關掉一個未知欄位（`強推論`）

`|I` 讀的是角色記錄 +0x190，而 KOLDATA 0x114 是 `puts|B|I in|B belt`
（「把<某物>放進腰帶」）。RE-082 只知道 +0x190 會影響指令列上 0x16／0x24／0x25
三格要不要出現，語意未定；配上這一句，它是**腰帶上那一格裝備**的可能性很高。
仍標 `強推論`：沒有第二個獨立來源，而且指令列那三格的動作語意也還沒對上。

### 攻擊訊息怎麼組（`已證實`）

RE-080 記的鏈配上原文就完整了：

```
0x140 "The]"          → "The "
0x141 "blow" / 0x142 "spell"
0x143 " hits|F's]"    → " hits <目標名>'s "
0x144 + 部位          → head／chest／right arm／…
0x14A… 依傷害輕重     → " doing little damage!"…
```

其他常見的：`0x117 "does nothing."`、`0x118 "is frozen in terror!"`、
`0x119 "is resting!"`、`0x10A "is blocked from moving!"`、`0x10B "moves!"`、
`0x11F "staggers about."`、`0x120 "whips|B|E through the air."`
（「揮空」那一句會把行動者的武器名填進去）。

## RE-087：訊息框的版面

輸入與工具同 RE-070。`sub_1C1A4`／`sub_1C1BF`／`sub_1C2DA`／`sub_1C311`／
`sub_1103F` 與 `sub_1DE84` 的開頭由探針
`tools/ida_probe_koltown_battle_commands.py` 倒出。

### 先進緩衝區，收尾才排版（`已證實`）

訊息不是邊組邊畫的：

```
sub_1C1A4()      word_2E57C = 1（進緩衝）、word_345E0 = 0（長度歸零）
sub_1C2DA(字元)  緩衝模式下寫進 [0x1B60 + word_345E0++]，否則直接畫
sub_1C1BF()      離開緩衝，把整段斷行之後逐字畫出來
```

執行段每做一手先呼叫 `sub_2685A`（`sub_1C1A4` ＋ 行動者的名字 ＋ 一個空白），
接著 `sub_1A8FD` 把記錄的內容也送進緩衝，最後 `sub_1C1BF` 一次排版。
所以「行動者的名字」與訊息本體是同一段文字，斷行時一起算。

### 版面與斷行（`已證實`）

`sub_1C1BF` 開頭把游標設成固定值：

```
word_2DF14 = 3       ; X，byte 欄（`sub_1DE84:0x1DE9F` 的 shl ax, 3 → 像素 24）
word_2DF16 = 0xA8    ; Y，掃描列 168
word_2DF18 = 0       ; 0 是小字型 8×6，非零是大字型 8×8
sub_1103F(0x23)      ; 剪裁區設成欄 1…0x26、列 0xA4…0xC4
```

斷行的迴圈（`0x1C1FD`…`0x1C29F`）：

```
斷點候選 = 0x21 − word_2DF14        ; 第一行 ＝ 33 − 3 ＝ 30
while 斷點候選 < 長度:
    從候選往回找第一個空白當斷點
    印 起點…斷點−1
    word_2DF16 += 6；word_2DF14 = 3   ; 換行，行高 6
    起點 = 斷點 + 1，再跳過連續的空白
    斷點候選 = 起點 + 0x21            ; 第二行起是 +33，與第一行不對稱
印剩下的
```

第一行 30 個字元、之後每行 33 個，兩者不對稱——原樣照抄。整段找不到空白時原版
會一路往回掃出緩衝區，remake 改成硬斷在行寬處，不讀界外。

### 字元怎麼落地（`已證實`）

`sub_1C311` 依 `word_2DF1E` 選繪製器（0x0D、9、< 8 三種顯示模式），EGA 走
`sub_1DE84`：

```
像素 X = word_2DF14 << 3        ; byte 欄 × 8
像素 Y = word_2DF16             ; 掃描列
先 sub_1C40D(x, y, x + 8, y + 8) 清一塊 8×8，再畫字模
字模位址：word_2DF18 == 0 → 0x252E + 0x2E8 + (字 − 0x20) × 6      ; 小字型
          word_2DF18 != 0 → 0x252E + (字 − 0x20) × 8              ; 大字型
```

清的高度是 8 而行高是 6，所以相鄰兩行會蓋掉彼此頂端兩列；也因為是**逐字元格**
清，沒有字的格子會保留底下原本的畫面——戰鬥的訊息就這樣蓋在圖示列那一塊上。

### remake 的驗證（remake 自我一致，**不是** parity）

`workplace/specs/exec-msg.txt` 走完「進戰場 → 選休息 → Begin next round? → 執行」，
再用 `tools/read_text_from_frame.py` 從 (24, 168) 逐格比對原版字模，讀回
`Poontang is resting!`——字模、起點與行高都對得上。

**這不是同狀態對拍**：`world-quest-run1` 那一輪 oracle 的按鍵序列沒有走進執行段
（checkpoint 108…123 都在規劃與戰場之間），所以沒有原版畫格可比。要 parity 得
另錄一輪走到執行段的 oracle。

## RE-088：攻擊的訊息鏈

輸入與工具同 RE-070。`sub_26D76` 印訊息那三段（`0x270A0`…`0x27620`）與
`sub_277F4`（546 條）由探針 `tools/ida_probe_koltown_battle_commands.py` 倒出。
文字取自 KOLDATA 0x125…0x171。

### 第一句：動作與結果（`已證實`）

一次攻擊會印兩句，中間各等一次鍵。第一句是「誰對誰做了什麼、結果如何」：

```
動作（依指令碼）
  0x21 武器  → [0x12F + 攻擊選項]（whacks／chops／hacks…），再接 0x13A `|B|E at|F`
  0x29 徒手  → [0x127 + 攻擊選項]（kicks|B leg／throws|B body／butts|B head／
               swings|B fist），再接 0x127 ` at|F`
  0x23 射擊  → 武器種類 > 0x7F 印 0x126「throws a boulder」，否則 0x125
               「fires a missle」，再接 0x127

結果
  攻擊分數為負（落空）：取絕對值，> 0x1E 印 0x13B「 but misses|C completely!」、
      > 0x0A 印 0x13C「 but misses|C.」、否則 0x13D「 but narrowly misses|C.」
  被擋：印 0x15E「 who]」再印 [0x15F + 招架碼]（0x15F…0x168 十句）
  命中：印 0x13E「 who cannot parry the blow!」
```

**招架碼查的是 `[0x11B2 + 11 × 目標的防禦選項 + 攻擊選項]`，訊息基底是 0x15F**
——RE-080 原本記成「0x14F…0x158」，那一段是傷害那一句的記錄，不是招架。
另外有一條修正：招架碼算出來是 4 而且目標的體型減行動者的體型大於 100 時，
碼改成 2（`0x27417`）。

武器攻擊的選項值域是 {1, 2, 5, 8}（0 會在執行段被歸零），所以實際只會用到
0x130 whacks、0x131 chops、0x134 thrusts、0x137 slices 四句；0x12C…0x12F
在資料裡是佔位的 `f`。

### 第二句：傷害（`已證實`）

`sub_277F4(傷害, 部位, 種類)` 先把傷害記進去（累積上限 0x7F，累積到 +0x10 就把
頭與胸設成 0xFF 並記下「倒下」），再開一段新的訊息：

```
0x140「The]」＋ [0x141 + 種類]（blow／spell）＋ 0x143「 hits|F's]」＋ [0x144 + 部位]

傷害為 0            → 0x14A「 doing little damage!」
倒下                → 0x14B「 making|C]」，接著
                      sub_22229 為零 → 0x14C「collapse」＋ 0x14D「 from blood loss!」
                      怪物記錄 +0x10 > 0x7F → 0x14E「shatter into pieces!」
                      其餘 → 0x14F「die」＋ 0x14D
那一肢廢了（部位欄 > 0x7F）
    部位 > 1（手腳） → 0x152「 making that limb useless!」，並把目標的指令碼清成 0；
                      部位 > 3（腿）再把目標的 +0x03 也清成 0
    部位 0／1（頭胸）→ 目標是敵方印 0x151「 killing it instantly!」、
                      我方印 0x150「 making|C unconscious!」
其餘                → 0x153「 causing a]」＋ 輕重 ＋ 0x154「 wound!」
                      傷害 < 0x10 → 0x155 serious（並把傷害歸零）
                      傷害 < 0x18 → 0x156 terrible
                      其餘        → 0x157 grievous
```

腿廢掉會清 +0x03——而 +0x03 正是 RE-085 裡「移動方式第三格出不出現」的門檻。
兩邊合起來看，+0x03 與腿的狀態相關，這是 +0x1E／+0x03 那一組旗標的另一條線索。

### remake 的驗證（remake 自我一致，**不是** parity）

`workplace/specs/exec-hit.txt` 從任務地點走進戰場，往下移動四步貼到最近那一隻
BINDERAK（隊員站 (14,41)、那一隻站 (19,41)），再用武器攻擊式選項 1 打一下。
`tools/read_text_from_frame.py` 從 (24, 168) 讀回兩句：

```
第一句  Poontang whacks his Long Spear at The BINDERAK who cannot parry the blow!
第二句  The blow hits The BINDERAK's chest killing it instantly!
```

第一句三行、第二句兩行，斷點都落在空白上，第一行剛好 30 個字元——與 RE-087 的
斷行規則一致。動作句 0x130（`[0x12F + 1]`）、0x13A 的 `|B|E at|F`、命中的 0x13E，
以及第二句的 0x140／0x141／0x143／[0x144 + 1]／0x151 全部對上。

句首的「The blow」與 `|F` 展開的「The BINDERAK」都是 0x140，兩個 The 是原版的
行為，不是重複代換。

**這不是同狀態對拍**：`world-quest-run1` 那一輪 oracle 沒有走進執行段，沒有原版
畫格可比。

### 還沒走完的

`0x27B77` 之後是擊退與昏迷（用到 0x158「The blow stuns|F]」、0x159「The force of
the blow knocks|F]」與 0x15A…0x15C），還沒讀。法術那一套（0x169…0x171）同樣未讀。
倒下那一句的 collapse／shatter 兩個分支條件（`sub_22229` 與怪物記錄 +0x10）語意
未定，實作一律走 die；上面那一次是頭胸廢掉走 0x151，沒有經過這個分支。

## RE-089：執行段的原版畫面

新增 oracle 情境 `world-quest-execute`（`tools/dosbox_character_ui_oracle.py`），
輸出 `docs/verification/character-ui/world-quest-execute-run1`（969 個畫格）。
前綴沿用 `world-quest-site` 走到戰場那一段，接著讓 Poontang 在指令列上往右按到
最後一格、按 Return、答應「Begin next round?」，再連按二十次空白鍵推訊息。

**為什麼不照 remake 的路徑走**：原版的敵人會動（`sub_2374C` 的 AI），每一手都印
一句再等鍵，而 remake 的敵人那一手還沒實作（RE-081）。兩邊的按鍵數與訊息內容因此
對不起來，這一份要的是**訊息框的版面**，那與誰動的無關。

### 五件事（`已證實`）

1. **訊息區整條在執行段被換掉**。規劃段與「Begin next round?」時 (8,164) 起
   296×32 那一條還是紅磚底圖（frame-963／965 主色 `(170,0,0)`）；進執行段之後
   換成白底加一片亮黃的圖案（frame-966：白 5,488、黃 2,900、黑 864）。範圍與
   `sub_1103F(0x23)` 設的剪裁區（欄 1…0x26、列 0xA4…0xC4）完全吻合。
   **那張底圖還沒認出來**：不是 KOLMPICS 圖 2（那一張是紅底 296×32，把兩邊各自的
   主色當背景比形狀也只對得上 5,843/9,472）。
2. **文字是白底黑字**。字模格內非墨點是白色、墨點是黑色——與先前 remake 用的
   黑底白字相反。
3. **訊息整段轉成大寫**。KOLDATA 裡是 `moves!`、`does nothing.`，畫面上是
   `THE RUFFIAN MOVES!`、`POONTANG DOES NOTHING.`。與角色資料頁同一種處理
   （RE-074）。
4. **起點與行高與 RE-087 從反組譯讀出來的一致**：文字從 (24, 168) 起、行高 6。
   `tools/read_text_from_frame.py` 以原版字模逐格比對讀得回來，沒有偏移。
5. **移動成功要按兩次鍵**。`THE RUFFIAN MOVES!` 出現在 frame-966 與 967 兩張
   連續畫格上（中間按了一次空白鍵）——正是 RE-085 讀到的
   「印訊息 → 等鍵 → 重畫戰場 → 再等鍵」。

### 那一輪打的不是任務怪（`已證實`）

畫面上動的那一隻叫 **RUFFIAN**，而任務地點 5 的記錄寫的是 BINDERAK。這不是差異：
**那一輪根本沒走到任務地點**。frame-958 上寫著

```
YOU HAVE BEEN AMBUSHED
BY 1 LEVEL 1
RUFFIAN!
```

也就是路上被隨機遭遇攔下來了。收據的畫格編號也印證：從「往東第 43 步」起畫面就在
frame-961／962 之間反覆，後面那三十幾次方向鍵一步都沒走。挑怪的規則見 RE-090。

### remake 這一輪修掉的

白底黑字、整段轉大寫、整條訊息區換掉、移動成功等兩次鍵。訊息區底圖見 RE-090。

## RE-090：戰場上的敵人是誰

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_monster_name.py`
倒出 `sub_2687F`、`sub_2A4E5`、`sub_2B0FF`、`sub_1A4FE` 與四處把名字緩衝當參數
傳出去的位置。

### 名字只有一份（`已證實`）

`sub_2687F` 印行動者的名字（`|G` 走同一支，`|F` 換成目標）：

```
0x26888  word_37D2A < 6 ？
  是（隊員）→ sub_1A8FD(0, 0xBB88 + 0x300 × word_37D2A)   角色記錄開頭的 C 字串
  否（敵人）→ sub_1A8FD(0x140, 0x9E5C)   KOLDATA 的 `The]`
             sub_1A8FD(0, 0xB967)      名字緩衝區的第 0 筆
```

敵人那一邊**不帶索引**——一場戰鬥裡所有敵人共用 DGROUP+0xB967 這一份名字。原版一場
戰鬥只放同一種怪，這是結構上的保證，不是巧合。

### 那份名字從哪來（`已證實`）

`sub_1A4FE(fmt, 記錄號, ds:0xB966, word_34A0A + 0x400)` 把一筆記錄讀進
DGROUP+0xB966 這塊共用緩衝。全庫只有四處這樣用：

| 位址 | 場合 | `fmt` | 記錄號 |
|---|---|---|---|
| `0x1E412` | 戰鬥初始化（`sub_1E3A8`，`arg_0` 非零時） | `0x1844` | `word_3B262 + 5`，而 `word_3B262` 前一行硬寫 `0x11` |
| `0x2A65F` | 野外隨機遭遇（`sub_2A4E5`） | `0x1884` | 挑中的怪物編號 `+ 5` |
| `0x2B049` | `sub_2AAA8` | `0x1890` | `rand(16) − 1 + 5` |
| `0x2B2C5` | 任務（`sub_2B0FF`） | `0x189C` | 任務記錄的第 0 個 byte `+ 5` |

四處都把編號加五之後才當記錄號——`monsters.json` 的 32 個名字對應的是編號 0…31，
記錄 5…36。抽取器已經是按編號存的，`quest-sites.json` 的 `monster` 欄可以直接用。

### 任務戰鬥的怪物（`已證實`）

`sub_2B0FF(arg_0)` 的 `arg_0` 是任務地點編號 0…23：

- 旗標位址 `char[i][0x1E2 + 6 × word_2DF70 + arg_0 ÷ 4]`，除數
  `[0x7C + (arg_0 & 3)]` ∈ {1, 4, 16, 64}，`值 ÷ 除數 & 3 == 1` 才算這名角色接了
  這個任務（`0x2B108`…`0x2B16D`，掃六名角色，一筆 0x300）
- 任務文字 `sub_1A4FE(0x1896, arg_0 + 0x25, …)`
- 讀回來的緩衝：`+0` 是怪物編號、`+1` → `word_3B26A`（怪物**等級**，RE-097）、
  `+2` → `word_30C6C`（隻數）、`+3` 起 36 byte 複製到 `0x2E0C`、`+0x29` 起 16 byte
  複製到 `0xB956`。抽取器把這兩格分別存成 `quest-sites.json` 的 `level` 與 `count`
- 玩家答應（`sub_144EF`）之後 `word_3B262 = 怪物編號`，
  `sub_1A4FE(0x189C, 編號 + 5, …)` 換成怪物那一筆，再 `sub_2A975(編號)`

這一組數字與 `quest-sites.json` 的 `quest_byte`、`quest_divisor`、`payload`、
`monster`、`count` 五個欄位完全對上（地點 5：byte 483 = `0x1E3`、除數 4、
payload 42 = `0x25 + 5`），抽取器解對了。

### 野外隨機遭遇（見 RE-078）

`sub_2A4E5` 的挑怪規則 **RE-078 已經解出來了**，而且比這一輪讀到的完整：機率表在
`TOWN0` 的 payload 4、地形遮罩 `[0x1312]` 與**季節**遮罩 `[0x1316]`、數量與等級的
擲法、能不能騎走。這一輪只補一件 RE-078 沒有的事——挑中之後
`sub_1A4FE(0x1884, 怪物編號 + 5, ds:0xB966)` 把那一筆讀進名字緩衝，畫面上的名字
就是從這裡來的。

### 訊息區的底圖（`已證實`）

執行段鋪在 (8,164) 296×32 的那一張是 **MISCPICS 的圖 1**——一張卷軸，白紙面配黃色
的捲邊與軸心。拿 `world-quest-execute-run1` 的 frame-966 逐像素比對，9,472 個像素
中 8,986 個相同（94.9%），差的 486 個都是寫在紙面上的字。RE-089 當時比的
KOLMPICS 圖 2 只對得上 0.7%，KOLPICS 圖 2 是 3.8%。

## RE-091：一場戰鬥怎麼結束

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_battle_victory.py` 倒出
`sub_289EE`（467 條）、`sub_28F5D`、`sub_288D4`、`sub_26C5F`、`sub_22278`
與 `sub_1E3A8` 裡的七個窗。訊息記錄取自
`assets/original-derived-data/ui-text.json`。

remake 先前只判「隊伍全倒」，把怪物全部打死不會結束（SPEC-008 的已知限制）。
這一條把四個結束條件、兩種獎勵與三組訊息全部解出來。

### 每一輪之後數兩個數（`已證實`）

`0x20FA9`…`0x21042`，每個回合走完就掃一次全部參戰者：

```
倒下的隊員 = 0 ; 倒下的敵人 = 0
for i = 0 … word_2FBC0:              ; 參戰者總數
    if 參戰者[i][+0x01] == 2: 跳過    ; 這一格已經不算數
    if sub_22866(i) == 0:     跳過    ; 還站著
    if i < 6: 倒下的隊員 += 1
    else:     倒下的敵人 += 1
```

`word_345DA` 是倒下的隊員數、`word_34966` 是倒下的敵人數。**這兩個全域在別處被當
通用暫存重用**（例如 `0x2137D` 拿 `word_34966` 放金冠的骰數），讀碼時不能只看名字。

### 四個結束條件（`已證實`）

依序判斷，先中的先算：

| 條件 | 結果 |
|---|---|
| 倒下的隊員 ＝ `word_2DF2A`（隊伍人數） | 打輸 |
| 倒下的敵人 ＝ `word_30C6C`（敵人數） | 打贏 |
| 倒下的隊員 ＝ 0 | 繼續打 |
| `word_345DE` ≠ `0xFFFF` | 有人升級，先處理 |

`word_345DE` 是「這一輪升級的那個角色的記錄位移」，開場設成 `0xFFFF`
（`0x1E3D2`），`word_37D2A = word_345DE / 0x300` 換回角色索引。**誰設它還沒追。**

`word_345DA` 與 `word_34966` 同時等於 `0xFF` 是**逃走**那一條（`0x21592`）。

### 打贏（`已證實`）

`0x211CB` 起：

1. `sub_28F5D()`、清訊息，`word_3237E = 6`（把 `|F` 的目標指向第一個敵人）
2. 印記錄 **0x174**（`You have defeated|F`）
3. 敵人數 > 1 就補英文複數：名字最後一個字元是 `S` 就印 `ES`（並且
   `word_345E0 -= 1`，那是「代換前補空白」的開關），否則印 `S`
4. 印 `!`，等一次鍵

**冒險點數**（`0x21270`…`0x212CF`）：

```
總額 = Σ 每一個敵人 i：sub_26C5F(0x17) 之後的 word_34A12 + word_32380
每人 = 總額 ÷ 2 ÷ 隊伍人數
```

`sub_26C5F(0x17)` 讀的是怪物記錄 `+0x17` 與 `+0x19` 的兩個大端 16-bit，也就是攻擊
技能與招架技能（拆解見 RE-096）。用的是記錄裡的原值，不是讀技能時再乘等級的那一份。

結果放 `word_30A7A:word_30A7C`，同時複製到 `word_30D02`——那正是 `|N` 要印的數
（RE-086）。隊伍人數不等於 1 才印記錄 **0x175**（`Each player]`），單人跳過。

**金冠**（`0x21360`…`0x21413`）：

```
骰數 = (怪物記錄[+0x0F] ÷ 16) & 7
骰面 = [0x00D4 + (怪物記錄[+0x0F] & 7)]      ; 2 3 5 7 9 11 19 99
總額（32-bit）= Σ word_3B26A（敵人等級）輪：Σ 骰數 + 1 次：rand(骰面)
每人 = sub_2DDF0(總額, 隊伍人數)              ; 32-bit 除法
每人 < 2 就歸零
```

骰式只讀**第一隻怪**的（`sub_22296(6)`），同場其他怪的 `+0x0F` 沒有讀。外層用
`word_3B26A` 遞減當計數並把它減到 0；**那是敵人的等級**（RE-097），所以等級越高
金冠越多。

發錢（`0x2141C`…`0x21472`）：掃六名角色（步進 `0x300`，上限 `0x1200`），角色記錄
開頭非零才算數；每個人 `sub_14427(0x27)` → 加 `word_30A7A` → `sub_14465(0x27, …)`
寫回冒險點數，金冠則是 `word_30A6E:word_30A70 += 每人金額`。

最後 `word_30D02 = 每人金額`，印記錄 **0x177**（`|N gold crowns!`），等鍵，
呼叫 `sub_289EE(0)`。

記錄 **0x176**（`receives|N adventure points, and`）印在 `0x21344`，就接在隊員名字
那個迴圈之後。`已證實`

### 打輸與逃走（`已證實`）

打輸（`0x214DE`）：記錄 **0x140**（`The]`）＋ 敵人名字 ＋ 複數 ＋
**0x178**（`s have`）或 **0x179**（` has`）＋ **0x17A**（` defeated you!`）。
複數的判斷與打贏那邊相同。

逃走（`0x215A8`）：`sub_288D4(0)`、記錄 **0x17B**（`You flee for your]`），
隊伍人數 ＝ 1 印 **0x17C**（`life!`）、否則 **0x17D**（`lives!`）。

升級（`0x21611`）：`sub_288D4(4)`、`sub_2685A()` 印名字、記錄 **0x17E**
（`you have gained a level!`）、`sub_22278(角色)`、**角色**記錄 `[+0x29] += 1`、
`sub_289EE(1)`。

這條路要 `word_345DE != 0xFFFF` 才走得到，而戰鬥初始化把它設成 `0xFFFF`（`0x1E3D2`），
只有城鎮那三支會改。**野外打贏不會升級**，升級屬於城鎮那一側（RE-096）。

### 掉落物品（`已證實`）

`sub_289EE(0)` 的前半：

```
rand(100) >= 0x14 就什麼都不掉        ; 20% 機率
把 item.lst（DGROUP 0x185E 的檔名）載到 word_2FB5C 那個 segment
挑一隻怪：rand(敵人數)
掃 0x9D20 每 16 byte 一格，找第一個開頭為 0 的空槽
取 (rand(0x3D) − 1) × 16 那一筆，複製進空槽      ; 61 種物品
```

`0x9D20` 正是 `|H` 讀的那張表（RE-086），也就是訊息裡的「你找到了 X」。

掉落物**沒有座標**。它們不落在地上，而是直接進 `0x9D20` 這個池子；`sub_289EE` 的
後半就是把那 16 格排成清單讓玩家挑走（RE-096）。

### 還沒解的

- `sub_22866` 怎麼判定「能不能收下一件戰利品」（remake 目前自己用身體點數判倒下）
- `sub_288D4(n)` 那五個編號的語意（0 逃走／2 打輸／3 打贏／4 升級都出現過）
- 參戰者記錄 `+0x01` 等於 2 代表什麼

## RE-092：敵人 AI 的三張基礎權重表其實是靜態的

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_weight_tables.py`：對三張表的
位址做範圍掃描分出讀寫，並倒出 `sub_1E3A8` 的 `0x1EB80`…`0x1ED80`。

RE-081 把 `sub_2374C` 的決策樹解完之後，結論是三張基礎權重表
（`byte_3496A`／`3496B`／`3496C`、`[0x6AD2]`、`[0x1A9A]`）在解包後的靜態影像裡是
`0xFF`，「要執行期取樣才定得了值」。**那個結論是錯的。**BSS 的內容只有兩種來源
——程式碼寫進去，或從檔案載入——兩條都掃得到，而這三張表是戰鬥初始化時複製的。

### 三張表在戰鬥初始化時被填（`已證實`）

`sub_1E3A8` 的 `0x1EC49` 起，由 `byte_399D6` 選兩條路之一：

```
byte_399D6 ≠ 0 →  從怪物的載入緩衝取（0x1EC5F…0x1ECCC）
    for i = 0…9 : [0x6AD2 + i] = [0xB966 + 0x1A0 + i]     ; 攻擊式，10 筆
    for i = 0…6 : [0x1A9A + i] = [0xB966 + 0x1AA + i]     ; 部位，7 筆
    for i = 0…2 : [0x6A9A + i] = [0xB966 + 0x1B1 + i]     ; 移動三式，3 筆

byte_399D6 = 0 →  從 DGROUP 的靜態表取（0x1ECCF…0x1ED38）
    for i = 0…9 : [0x6AD2 + i] = [0x1092 + i]
    for i = 0…6 : [0x1A9A + i] = [0x10A6 + i]
    for i = 0…2 : [0x6A9A + i] = [0x10AE + i]
```

`0xB966` 就是 RE-090 那個共用載入緩衝——戰鬥開場 `sub_1A4FE` 把怪物那一筆讀進去，
所以「怪物自帶的權重」是那一筆記錄的 +0x1A0 起。

### 靜態預設值（`已證實`）

| 表 | DGROUP | 筆數 | 內容 |
|---|---|---:|---|
| 攻擊式基礎權重 | `0x1092` | 10 | `6 6 5 4 6 4 4 6 6 5` |
| 部位基礎權重 | `0x10A6` | 7 | `1 3 4 4 4 4 2` |
| 移動三式基礎權重 | `0x10AE` | 3 | `12 24 72` |

移動那一組 `12 24 72` 加起來是 108，比例約 1 : 2 : 6——**衝刺的權重最重**，
與原版敵人常常直接衝過來的印象相符。部位那一組 `1 3 4 4 4 4 2` 是頭、胸、
右臂、左臂、右腿、左腿的順序（RE-088 的部位表），頭最少、四肢均等。

### 那個旗標恆為零（`強推論`，已由 RE-159 推翻）

> RE-159：`byte_399D6` 就是載入緩衝 `0xB966 + 0x1A0`，由載入怪物記錄寫入；30 隻非零。

`byte_399D6`（DGROUP `0xBB06`）**全庫只有一個使用者**，就是 `0x1EC49` 那一次讀；
逐條掃過所有 operand 落在它附近的指令，**沒有任何 writer**。它落在 BSS
（靜態影像是 `0xFF`），而 DOS 的 C runtime 會把 BSS 清零，所以執行時應該恆為 0
——也就是**永遠走預設表那一條**，怪物自帶的權重走不到。

推論等級是 `強推論` 而不是 `已證實`：靜態掃描抓不到透過指標的間接寫入。要證實得在
執行期讀一次那個 byte。不過即使將來發現有 writer，預設表也還是其中一條真實路徑。

### 順帶：這一段還做了另一件事

`0x1EBA2`…`0x1EC46` 是**把載入緩衝複製成每一隻敵人的怪物記錄**：

```
for i = 6 … word_2FBC0:                     ; 每一個敵人
    序號 = i − 6
    前 32 byte ： [0xCD92 + (序號 << 7) + j] = [0xB966 + j]
    變體 = (rand(4) − 1) × 0x60 + 0x20
    後 96 byte ： [0xCD92 + (序號 << 7) + 0x20 + j] = [0xB966 + 變體 + j]
```

所以一筆 128 byte 的怪物記錄是「32 byte 共通 ＋ 96 byte 從四組變體隨機挑一組」。
同一場戰鬥裡每一隻的後 96 byte 可能不同——這解釋了為什麼原版同種怪的能力會有差異。

### 對 RE-081 的更正

RE-081 的「要執行期取樣」已經不成立，三張表都讀出來了。那一條的推論等級因此可以從
`強推論` 升到 `已證實`——決策樹本身早就是逐指令讀出來的，缺的只有這三張表。

## RE-093：執行段的分派只認十個指令碼

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_battle_items.py` 倒出
`0x2065E`…`0x20A80`。

### 十個，不是全部（`已證實`）

執行段的分派是一串 `cmp word_31122, n`，只比這十個值：

| 指令碼 | 做什麼 |
|---|---|
| `0x21`／`0x29` | 武器攻擊／徒手 → `sub_26D76(1)` |
| `0` | 印記錄 0x117（`does nothing.`） |
| `5` | 休息 → `sub_2625A` 回 0 才印記錄 0x119 |
| `0x28` | 騎乘 → 先用 `sub_227C0` 看那一格有沒有人（RE-124）|
| `0x22`／`0x23` | 投擲／射擊 → `sub_26D76(0)`，但先看要不要裝填 |
| `0x0D` | **施法** → `sub_2818D` |
| `0x27`／`0x3F` | 移動／下馬 → 第二輪掃描 `sub_26384` |

**`0x15`、`0x16`、`0x24`、`0x25`、`0x26` 一個都不在。**它們在**同一支的前一段**
（`0x20189`…`0x20621`）就處理掉了——`sub_1E3A8` 的「做出這一手」分成前後兩半，
前半是丟／撿／切換，後半才是這張分派表。規則見 RE-094。

### `0x0D` 是施法，不是背包（`已證實`）

`0x208ED` 對 `0x0D` 呼叫的是 `sub_2818D`，而 RE-081 已經把那一支認成法術
（訊息 0x16B 是 `casts|S at|F.`）。remake 原本把 `0x0D` 命名成 `CmdPack`
（背包清單），是從指令列那一格的圖號推的，推錯了。

### 射擊前要先裝填（`已證實`）

`0x20799` 起：讀角色記錄 `+0x3D`（手上武器的種類），**不是** 6／10／11 而且
`+0x1D` 為零時，這一手變成裝填——設 `+0x1D = 1`、印記錄 **0x15D**
（`places a bolt in|B|E!`）、把指令碼歸零，這一回合就沒了。下一回合再選射擊才真的射
（`+0x1D` 已經是 1，走 `sub_26D76(0)`）。

種類 6／10／11 那三種武器不用裝填，直接射。射完 `0x20860` 把 `+0x1D` 清回 0、
指令碼設成 `0x22`。

### 移動方式決定走幾格（`假說`）

`0x209AA` 起的第二輪掃描依攻擊選項（移動方式的圖號）呼叫 `sub_26384` 不同次數：

| 移動方式 | 呼叫次數 |
|---|---|
| `0x3C` 步行／`0x3F` | 0 |
| `0x3D` 奔跑 | 1（要 `+0x04` 非零） |
| `0x3E` 衝刺 | 1 ＋ 2（`+0x04` 非零時） |
| `0x35` | 1 ＋ 1 |

**這和 RE-085 的「一次只走一格」看起來衝突**，但兩者未必矛盾：RE-085 讀的是
`act` 那一輪，這是第二輪掃描，可能是同一格移動的兩段，也可能真的會多走。
`sub_26384` 一次走多遠、`+0x04` 是什麼，都還沒讀，所以整節標**假說**，
**不實作**。要解得先讀 `sub_26384`。

## RE-094：戰場上的丟、撿與切換

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_battle_pickup.py` 用訊息記錄號
反查處理點（比掃指令碼準：七個記錄各只有一個 `mov ax, <記錄>`），
`tools/ida_probe_koltown_battle_items.py` 倒出 `0x20150`…`0x20660`。

### 三個指令碼的語意（`已證實`）

remake 原本從指令列的圖號推語意，**三個都推錯了**：

| 指令碼 | 實際是 | 原本猜的 |
|---|---|---|
| `0x15` | **丟** | 撿（`CmdPickUp`） |
| `0x26` | **撿** | 地面（`CmdGround`） |
| `0x24`／`0x25`／`0x16` | **切換**（手上武器與腰帶武器對調） | 丟（`CmdDrop`）與兩個未知 |

判準是訊息：`0x15` 那一段印記錄 0x10D `drops|B|E!`，`0x26` 那一段印 0x111
`You have found a|H.  Do you want to pick it up?`，切換那一段印 0x114
`puts|B|I in|B belt`——而 `|I` 就是角色記錄 +0x190（腰帶）的名字（RE-086）。

### 戰場上的物品格

十六格，三張平行的表：

| 表 | DGROUP | 一格 | 內容 |
|---|---|---|---|
| 物品 | `0x9D20` | 16 byte | 物品記錄，第一個 byte 為 0 就是空格 |
| X | `0x2BAE` | 1 byte | 丟在哪一格的 X |
| Y | `0x2D9E` | 1 byte | Y |

`0x9D20` 正是 `|H` 讀的那張表（RE-086），也是 `sub_289EE(0)` 掉落物品放進去的地方
（RE-091）。

### 丟（`0x15`，`0x20189`）

```
掃十六格找第一個空的
全滿 → 印記錄 0x10C（cannot drop|B|E!），這一手就沒了
找到第 i 格：
    [0x2BAE + i] = 參戰者記錄[+0x1F]       ; 丟在自己腳下這一格的 X
    [0x2D9E + i] = 參戰者記錄[+0x20]       ; Y
    印記錄 0x10D（drops|B|E!）
    角色記錄 +0x30 起 16 byte（手上那件）複製進 [0x9D20 + 16i]
```

### 撿（`0x26`，`0x202CC`）

```
掃十六格：
    空格跳過
    [0x2D9E + i] 不等於自己的 Y → 跳過
    [0x2BAE + i] 不等於自己的 X → 跳過
    找到腳下這一格的東西：
        word_30D02 = i                     ; |H 要印的物品索引
        是隊員 → 印記錄 0x111 問要不要撿，等鍵；`n`／`N` 就不撿
        是敵人 → 直接撿
```

**只撿得到自己腳下那一格的東西**——X 與 Y 都要對上。

記錄 0x112（`|G, you must drop or belt your|E to pick this up!`）與 0x113
（`|G, this is the quest item!  Run for the exit!`）在同一段的後面，分別是「手上滿了」
與「這是任務物品」兩條分支（RE-162）。

### 切換（`0x24`／`0x25`／`0x16`，`0x2050E`）

```
sub_22278(行動者)
for i = 0…15:
    交換 角色記錄[+0x30 + i] 與 角色記錄[+0x190 + i]     ; 手上 ←→ 腰帶
交換完：
    腰帶那一格非空 → 印記錄 0x114（puts|B|I in|B belt）
    手上那一格是空的 → 再印一個 `!`
    否則 → 印記錄 0x115
```

`+0x30` 是手上那件、`+0x190` 是腰帶那件，兩邊都是 16 byte 的物品記錄。
說明書的 `SWITCH`（交換備戰武器與腰帶武器）對得上。

### 後續

`sub_22278` 把 `word_39A48` 指到角色記錄 `0xBB88 + 0x300 × i`；0x112／0x113 的條件、
撿起來放進哪一格與撿完的 `+0x25` 見 RE-162。

## RE-095：擊退、打暈，以及戰場的兩套座標

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_battle_items.py` 倒出
`0x27B60`…`0x27E20` 與三張表。

### 擊退的判定（`已證實`）

攻擊命中、傷害訊息印完之後（`0x27B77`）：

```
體型差 = 行動者記錄[+0x0B] − 目標記錄[+0x0B]
rand(100) >= 體型差 → 什麼都不做
```

**機率就是體型差的百分比**：差 40 就是四成，同體型或更小完全推不動。

### 往哪個方向推（`已證實`）

先把「目標在我哪一邊」換成 `[0x123A]` 的索引：

```
索引 = (目標欄 < 我欄 ? 0 : 目標欄 == 我欄 ? 4 : 8)
     + (目標列 < 我列 ? 1 : 目標列 > 我列 ? 2 : 0)
```

`[0x123A]` 每三個 byte 一組，`rand(3) − 1` 從三個候選裡挑一個——**推的方向有隨機性**，
不是固定往正後方：

| 索引 | 目標在 | 候選方向 |
|---:|---|---|
| 0 | 正左 | 6 7 0 |
| 1 | 左上 | 5 6 7 |
| 2 | 左下 | 4 5 6 |
| 5 | 正上 | 0 0 0 |
| 6 | 正下 | 3 4 5 |
| 8 | 正右 | 0 1 2 |
| 9 | 右上 | 1 2 3 |
| 10 | 右下 | 2 3 4 |

索引 3、7 與 4（同格）用不到，原版就是 `0 0 0`。

### 兩條路（`已證實`）

挑到的方向那一格沒人（`sub_24BB6(0, 方向, 8)`）而且站得下（`sub_24E2B`）：

```
目標的欄 += [0x0C1C + 2×方向] ; 列 += [0x0C2C + 2×方向]
印 0x159（The force of the blow knocks|F]）
手上是空的 → 0x15C（backwards!）
否則      → 0x15A（backwards,）＋ 0x15B（and|A|H falls to the ground!）
```

推不動：

```
手上是空的 → 什麼都不印
否則      → 0x158（The blow stuns|F]）＋ 0x15B
```

兩條路最後都 `sub_223C0(目標)`（讓對手掉武器）並把目標的指令碼歸零——
**被擊退或打暈的人這一回合還沒做的那一手就沒了**。

### 戰場有兩套座標，差一個轉置（`已證實`）

這一條解開了一個一直沒對過的疑點。

| 表 | 加到 | 環 0 的值 |
|---|---|---|
| `[0x0FD8]`（環的 X 位移） | `+0x1F` | `-1 -1 0 1 1 1 0 -1` |
| `[0x0FE6]`（環的 Y 位移） | `+0x20` | `0 1 1 1 0 -1 -1 -1` |
| `[0x0C1C]`（方向的 X 位移） | `+0x1F` | `0 1 1 1 0 -1 -1 -1` |
| `[0x0C2C]`（方向的 Y 位移） | `+0x20` | `-1 -1 0 1 1 1 0 -1` |

同一個欄位、兩組不同的位移，所以**環索引與方向編號不是同一套**：
`環索引 = (6 − 方向編號) mod 8`。RE-081 寫的「環 0 的順序與方向編號相同」不成立。

由 `[0x0B6C]` 定的方向 0 是「上」（列減一），而 `[0x0C2C][0] = -1` 是加到 `+0x20` 的
——所以 **`+0x1F` 是欄、`+0x20` 是列**。`[0x123A]` 的候選方向逐項對得上（正上推 0、
正右推 2、右下推 3），是獨立的第二個證據。

**remake 的軸是反過來的**：`Actor.X` 是列、`Y` 是欄。戰場格子陣列在抽取時就轉置過
（RE-080），環位移表抄進 `ring0` 時也把原版的 X 欄放進了 `Row`——兩次對調抵消，
所以 remake 的 `ring0` 索引**等於方向編號**，畫面與移動方向都正確（四對戰場對拍
是它的證據）。

> 這種「兩個錯誤互相抵消」的狀態很脆弱：任何一邊被「修正」成與原版一致，另一邊
> 就會壞掉。`ring0` 與 `Cell` 的註解都寫明了，不要單獨改其中一個。

### 還沒讀的

`sub_223C0`（掉武器）與 `sub_269BA` 的細節、`sub_22229`（決定要看 `+0x30` 還是
`+0x20` 那一格）的語意。

## RE-096：戰後結算——冒險點數、金冠與戰利品

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_after_battle.py` 與
`tools/ida_probe_koltown_message_index.py` 倒出 `sub_1E3A8` 的 `0x211C0`…`0x21700`、
`sub_289EE` 的 `0x28B20`…`0x28D60`，以及 `sub_22296`。

### 先修正一個找錯的地方

RE-091 把冒險點數記成「`sub_26C5F(0x17)` 未解讀」，並猜結算在 `sub_289EE`。兩件事
都不對：獎勵整段都在 `sub_1E3A8` 裡（`0x21258`…`0x214B7`），`sub_289EE` 是它結束前
呼叫的**戰利品分配畫面**。

找法值得記下來：`sub_1A8FD(記錄號, 緩衝)` 是全庫唯一的訊息輸出入口，呼叫點前面必定有
一條 `mov ax, imm` 把記錄號推上堆疊。掃過全部 331 個呼叫點回推常數，301 個一次解出，
「哪一段程式印哪一句」就成了一張可查的表。要找某句玩家看得到的字是誰印的，不必再逐支
反組譯。索引在 `workplace/analysis/koltown/message-index.json`。

### `sub_26C5F` 讀的是什麼（`已證實`）

```
sub_26C5F(off):
    word_34A12 = (byte[p + off]     << 8) + byte[p + off + 1]
    word_32380 = (byte[p + off + 2] << 8) + byte[p + off + 3]
```

`p` 是 `word_39A48`，由 `sub_22278`（角色）或 `sub_22296`（怪物）先設好：

```
sub_22296(i) : word_39A48 = DGROUP + 0xCD92 + ((i − 6) << 7)
```

也就是**從當前記錄的 `off` 起讀兩個大端 16-bit**。`off = 0x17` 時讀的是攻擊技能與
招架技能——`extract_monsters.py` 早就把這兩欄抽成 `attack_skill`／`parry_skill` 了。

### 獎勵只在 `word_345DE == 0xFFFF` 時發（`已證實`）

`0x2124E` 的閘門。`word_345DE` 在戰鬥初始化（`0x1E3D2`）設成 `0xFFFF`，城鎮那三支
（`sub_2A4E5`／`sub_2AAA8`／`sub_2B0FF`）會設成別的值。不等於 `0xFFFF` 時整段獎勵
跳過，改走 `0x21611` 的**升級**路徑——那條路把 `word_345DE / 0x300` 當角色索引、
`記錄[+0x29] += 1`，再呼叫 `sub_289EE(1)`。

所以**升級不屬於戰後結算**，野外打贏不會升級。它是城鎮那一側的事，留給城鎮那一輪。

### 冒險點數（`已證實`）

```
總和 = 0
for i = 6 … word_2FBC0:                  ; 每一個參戰的敵人
    sub_22296(i)                          ; 指向第 i−6 隻的怪物記錄
    sub_26C5F(0x17)
    總和 += word_34A12 + word_32380       ; 攻擊技能 ＋ 招架技能
每人 = (總和 / 2) / word_2DF2A            ; 先除 2，再除隊伍人數
```

`word_2DF2A` 是隊伍人數（加入／離開時 ±1）。注意兩件事：**不看敵人死了沒**，參戰過
就算；用的是怪物記錄 `+0x17` 的**原值**，不是 `sub_26AC2` 讀技能時再乘等級的那一份。

發放在 `0x2141C`：對 `0xBB88` 起每 768 byte 一格、第 0 byte 非零的角色，
`sub_14427(0x27)` 讀出目前的冒險點數、加上去、`sub_14465(0x27, …)` 寫回。

### 金冠（`已證實`）

```
sub_22296(6)                              ; 只讀第一隻怪
b      = 記錄[+0x0F]
骰數   = (b / 16) & 7
面數   = [0x00D4 + (b & 7)]               ; 2 3 5 7 9 11 19 99
總額 = 0
while (word_3B26A-- != 0):                ; 敵人的等級（RE-097）
    for k = 0 … 骰數:                     ; 骰數 ＋ 1 顆
        總額 += rand(面數)
每人 = 總額 / 隊伍人數                     ; 32-bit 除法 sub_2DDF0
if 每人 < 2: 每人 = 0
```

**外層次數是 `word_3B26A`，不是敵人數**——那是敵人的等級（RE-097），等級越高金冠
越多；而且**骰式只讀第一隻怪的**，同場其他怪的 `+0x0F` 根本沒讀。

發放同樣在 `0x2141C` 的迴圈裡，`word_30A6E:70` 是角色的金冠（32-bit）。

### 那三句話怎麼排（`已證實`）

```
0x174  "You have defeated|F"      ; |F 展開敵人名字
       敵人數 > 1 → 名字結尾是 'S' 補 "ES"、否則補 "S"
       '!'
       隊伍人數 ≠ 1 → 0x175 "Each player]"
       隊伍人數 = 1 → 逐一印那一位的名字（記錄號 0，緩衝指到 0xBB88 + 768i）
0x176  "receives|N adventure points, and"   ; |N 讀 word_30D02 = 冒險點數
0x177  "|N gold crowns!"                    ; |N 讀 word_30D02 = 每人金冠
```

先前 `RewardRecords` 因為算不出冒險點數而只報金冠，現在兩個數都有了。

### 戰利品分配（`已證實`）

`sub_289EE(0)` 在報完獎勵之後被呼叫（`0x214B2`）。它前半產生掉落物、後半是玩家介面：

```
掉落：件數 = rand(敵人數)
      每件挑一個空的物品格，複製 16 byte 進去，
      再把 +0x0B（狀況）覆寫成 rand(255)

分配：掃 0x9D20 的 16 格，非空的收成一張清單
      清單是空的就直接結束
      畫框 (4,7)-(0x80,0x98)，印 0x181 "~H02~V09Items Found:"
      每一格用 sub_1B94F 展開成名字，接 0x0D 排成選單
      sub_1AAE8(…) 回傳值：低 byte 是絕對列號、高 byte 是白框那一格的圖示編號
                    （RE-115；戰利品最多十六件，所以呼叫端只取低 4 bit）
      狀態 0x0F 且 word_2DF20 = 0 → 取消，結束
      掃六名隊員，記錄 +0x01 非零且 sub_22866(i) = 0 的收成候選
      候選 0 個 → 結束；1 個 → 直接給；多個 → 印 0x182 "~H02~V09Characters:" 再選一次
```

**掉落物沒有座標**——先前找不到誰寫 `0x2BAE`／`0x2D9E` 是對的，因為它們根本不落在
地上。`0x9D20` 那 16 格在戰鬥中是地面物品、戰鬥結束後就是戰利品池，所以打到一半丟在
地上沒撿的東西，戰後會一起出現在這張清單裡。

### 還沒讀的

`sub_22866`（隊員能不能收下一件戰利品的判準）。`sub_1B94F` 由 RE-067 解出
（5-bit 打包字串的兩個模式），`sub_1AAE8` 的完整協定由 RE-115 解出。

## RE-097：隨機遭遇的擲點流程逐條核對，以及金冠輪數的來源

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_ambush.py` 倒出 `sub_2A4E5`
（381 條）、`sub_2A337`，以及 `sub_1E3A8` 的開頭與六張 DGROUP 小表。

RE-078 是靠讀碼推出來的（`強推論`），實作之前逐條再對一次。**流程完全吻合**，
機率、遮罩、試 0x1F 次、級距與數量上限都對得上，等級可以升到 `已證實`。

### 三張小表（`已證實`）

```
0x1312  80 40 20 10 08 04 02 01           ; 地形位元，bit 7 是地形 0
0x1316  08 04 02 01                        ; 季節位元，bit 3 是冬
0x1332  00 00 01 01 01 02 02 02 03 03 03 00 ; 月份 → 季節
0x133E  21 21 21 16 16 16 11 11 11 11      ; 平均位階 1…10 走任務怪那一條的機率
0x1348  FFFE FFFF 0000 0001 0002           ; 級距 → 等級修正（−2 −1 0 +1 +2）
0x1352  2  4  6  8 10 12                   ; 級距 0，隊伍人數 1…6 的數量上限
        2  3  4  5  6  7                   ; 級距 1
        1  2  3  4  5  6                   ; 級距 2
        1  1  2  2  3  3                   ; 級距 3
        1  1  2  2  3  3                   ; 級距 4
```

等級越高（級距越大）遇到的隻數越少，人多則越多。

### `word_3B26A` 是怪物的等級（`已證實`）

這一條推翻了 RE-096 對金冠的一個說法。`sub_2A4E5:0x2A7D1` 在進戰鬥之前
`word_3B26A = 等級`，`word_30C6C = 數量`、`word_345DE = 0xFFFF` 也在同一段設好，
然後才呼叫 `sub_1E3A8(0)`。

`sub_1E3A8` 開頭是一個閘門（`0x1E3B1`）：**參數為 0 就跳過整段預設值**
（`0x1E3BA`…`0x1E417`：怪物 0x11、一隻、等級 1、地圖 `rand(3)−1`）。遭遇與任務
兩條路都傳 0，所以那個 `word_3B26A = 1` 落不到玩家身上——**金冠的外層輪數是敵人的
等級，不是常數 1**。等級越高，同一種怪掉的金冠越多。

remake 的 `GoldReward` 因此改吃 `Actor.Level`。先前實跑量到的 25 與 43 枚是 1 級怪，
一輪，數字不受影響。

### 騎走與那另一條岔路（`已證實`）

```
var_6 = (rand(3) − 1) × 2                    ; 0、2、4：要印哪一段敘述
if word_2FA2C != 20:                          ; 20 表示有人沒坐騎，直接開打
    sub_2A46E(怪物, var_6)                    ; 框 ＋ 四行敘述（RE-112）
    印記錄 0xE3「Attempt to ride away?」
    答否 → 往下打
    答是 → 怪物是 0xFF 或 rand(100) > 5 × 移動率 就脫身（0xE4），
           否則失敗（0xE5）
if 怪物 == 0xFF:                              ; 治療的遭遇，不是任務怪
    sub_2A46E(0xFF, var_6 + 1)；var_6 == 4 就直接結束
    否則印 0xE6「Will you be healed?」，答應之後把六名角色的
    [+0x1B] 與 [+0x9F] 清零
    return
```

角色記錄 `+0x1B` 是開場帶的傷（RE-080 用它填 `Wounds`），`+0x9F` 未定。

> **這一段當初把 `sub_2A46E`／`sub_2A437` 標成「畫那一隻與收掉」，把 0xFF 那一條
> 叫成「任務怪」。兩個都錯**：前者畫的是框與四行敘述，後者的記錄 0xE6 是
> 「Will you be healed?」——那是**治療的遭遇**。逐條的碼與更正見 RE-112。

### 開打前設好的其他全域

```
word_30C6C = 數量 + 1        ; 敵人數
word_3B26A = 等級
word_37CF6 = rand(5) − 1     ; 0…4，敵人站位組的索引（RE-098；sub_1E3A8 的預設是 rand(3) − 1）
word_34968 = 0
word_345DE = 0xFFFF          ; 走獎勵那一條（RE-096）
```

訊息是記錄 **0xE7**（`YOU HAVE BEEN AMBUSHED@BY]`）＋數量＋**0xE8**（`, LEVEL]`）
＋等級＋怪物名；數量大於 1 補 `S`，名字以 `S` 結尾改補 `ES`——與打贏那一句
（RE-091）同一套。

### 還沒解的

`sub_2A975`（開打前對怪物編號做的事）、角色記錄 `+0x9F`，以及戰場地形圖的來源
（`word_37CF6` 已由 RE-098 確定是站位組的索引，不是地圖編號）。
`sub_2A46E`／`sub_2A437` 已由 RE-112 解出。

## RE-098：戰場站位有兩條路，隨機遭遇走的是固定表

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_placement.py`（對 DGROUP 位移做
範圍掃描）與 `tools/ida_probe_koltown_after_battle.py`（`sub_1E3A8` 的
`0x1E41A`…`0x1EA10`）。

### 先記一個找法

`0x2E0C` 這張站位表**沒有具名 xref**——它全部是 `mov [bx+2E0Ch], al` 這種帶基底
暫存器的存取，靜態符號掃描結構上抓不到（RE-092 踩過同一個坑）。改成對**位移範圍**
掃 operand：走過每一支函式的每一條指令，把任何一個 operand 的值落在
`0x2E0C`…`0x2E30` 的都記下來，一次就找到唯一的 writer 與四個 reader。

副作用是會撈到假陽性——`call sub_1CBA9` 的 far 呼叫 operand 剛好落在範圍內。
濾掉分支與呼叫指令就乾淨了。

### `word_34968` 是兩條路的開關（`已證實`）

`sub_1E3A8:0x1E68C`：

```
word_34968 == 0 → 跳到 0x1E8C6，走「固定表」那一條
word_34968 != 0 → 走 0x1E696，先把 0xB956 那 16 byte 複製進 0x9D20（任務地點自帶
                  一件地上的物品），再從 0x2E0C 讀站位
```

任務地點（`sub_2B0FF:0x2B1AD`）設 1，隨機遭遇（`sub_2A4E5:0x2A82B`）設 0。

### 任務地點那一條（`已證實`）

`sub_2B0FF:0x2B204` 把 payload `+3` 起 36 byte 複製到 `0x2E0C`，`sub_1E3A8` 再讀：

```
隊員 n： [+0x1F] = [0x2E0C + 0x1E + n]      ; 欄，payload 的 party_x
         [+0x20] = [0x2E0C + 0x18 + n]      ; 列，payload 的 party_y
敵人 j： [+0x1F] = [0x2E0C + 0x0C + j]      ; 欄，monster_x
         [+0x20] = [0x2E0C + j]             ; 列，monster_y
```

與 `quest-sites.json` 的四個欄位一一對上，抽取器解對了。

### 訓練戰與競技場那一條（`已證實`）

`word_345DE` 是「這一場要升階的那一名」的角色記錄位移（`0x300 × i`，見 RE-108），
一般戰鬥是 `0xFFFF`。它 `>= 0` 時 `sub_1E3A8` 的兩個迴圈都改走另一條。

隊員迴圈（`0x1E6BE`…`0x1E823`；`var_2` 從 0 每次加 `0x300`，`word_39A54` 才是
0…5 的序號，`word_39A4E` 是觀眾序號）：

```
word_345DE <  0     → 0x1E784，一般那一條（讀 0x2E0C 表）
word_345DE != var_2 → 0x1E72C：[rec+0x01] = 2                ; 不參戰
                               [rec+0x1F] = [0x12B2 + k]     ; 欄，觀眾席
                               [rec+0x20] = [0x12AC + k]     ; 列
word_345DE == var_2 → 0x1E79E：[rec+0x1F] = 0x14             ; 欄 20
                               [rec+0x20] = 0x1F             ; 列 31
```

敵人迴圈（`0x1E826`）：

```
word_345DE >= 0 → 0x1E830：byte_3470F = 1     ; 記錄 6 的 +0x01（在場）
                           byte_3472D = 0x16  ; 記錄 6 的 +0x1F（欄 22）
                           byte_3472E = 0x1F  ; 記錄 6 的 +0x20（列 31）
```

那三個全域**就是參戰者記錄 6**：記錄基底 DGROUP `0x6712`、一筆 `0x32`，第 6 筆是
`0x6712 + 0x32 × 6 = 0x683E`，加 DGROUP 基址 `0x2DED0` 得 `0x3470E`；
`0x3470F`／`0x3472D`／`0x3472E` 正好是它的 `+0x01`／`+0x1F`／`+0x20`。
IDA 把它們命名成三個獨立的 byte，是因為那幾條指令用的是絕對位址而不是
`[bx+…]`，符號掃描看不出它們屬於同一筆記錄。

所以**競技場與訓練戰的站位是固定的**：上場那一名在欄 20、列 31，唯一那隻敵人在
欄 22、列 31，其餘隊員站觀眾席而且不參戰。競技場在開打前設的
`word_37CF6 = rand(5) − 1`（RE-108）因此**不影響這一場**——陣型表只有隨機遭遇
那一條會讀。

觀眾席那兩張表（各六個 byte）：

```
0x12B2  欄  10 10 2F 2F 2F 00      ; 16 16 47 47 47 0
0x12AC  列  19 23 24 1E 1F 00      ; 25 35 36 30 31 0
```

配起來是 (16,25)、(16,35)、(47,36)、(47,30)、(47,31)——上場那一名站 (20,31)、
對手站 (22,31)，觀眾在兩側。第六格是 0：隊伍最多六人、上場一名，觀眾最多五個，
所以那一格永遠排不到人。兩張表的長度也有旁證——`0x12B8` 起是另一張表
（`sub_297F2` 用 `word_39A54` 索引，扣時刻用的那一張），正好接在 `0x12B2` 的六個 byte 之後。

### 表的內容怎麼讀出來的

`.i64` 的資料段沒有把這一區倒成有內容的 `db`，但**初始化資料就在 unpacked EXE
裡**，只要知道 DGROUP 在檔案裡的起點。用一張已知內容的表定位：任務旗標的除數表
（`0x7C` = `01 04 10 40`，RE-110）在檔內只出現一次，位置 `0x2034C`，所以
DGROUP 的檔內起點是 `0x2034C − 0x7C = 0x202D0`。

正對照拿隨機遭遇那六組敵人站位驗（`0x0BD4`／`0x0B8C`，各 72 byte）——**全部逐
byte 對上**已經寫進 `ambush.go` 的那份表。定位對了才讀新的那兩張。
`tools/read_dgroup_table.py` 是這支讀取器。

### 隨機遭遇那一條（`已證實`）

`0x1E8C6`…`0x1EA08`，站位全部來自 DGROUP 的四張表：

```
隊員 n： [+0x1F] = [0x0B66 + n]              ; 33 31 33 31 33 31
         [+0x20] = [0x0B60 + n]              ; 30 30 32 32 34 34
敵人 j： [+0x1F] = [0x0BD4 + 12 × word_37CF6 + j]
         [+0x20] = [0x0B8C + 12 × word_37CF6 + j]
```

隊員永遠站在欄 31…33、列 30…34 那一小塊；敵人依 `word_37CF6` 選一組十二格，
每一組都排在另一側。表裡有**六組**，而 `word_37CF6 = rand(5) − 1` 只選得到 0…4，
第六組沒有使用者。

`word_37CF6` 因此是**站位組的索引**，不是先前猜的戰場地圖編號（RE-097 那一條更正）。

### 戰場的地形圖還沒解

`0x1E4C0`：`word_39A4E = 8`，`word_345DE != 0xFFFF` 時改成 `0x0C`；接著
`sub_1A4FE(0x2D50, word_39A4E, …)` 載入那一筆，再 `sub_19B29(word_30C8A + 0x100,
0x8000)` 解一次。記錄號是**固定的**，不隨地點變——這與「24 張地圖對應 24 個任務
地點」（`battle-tiles` 的 manifest）對不上，還要再讀。沒有地形圖就開不了戰場。

## RE-099：戰場的地形是擲出來的，不是載入的

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_after_battle.py` 的
`0x1E41A`…`0x1EA10`，以及 `tools/ida_probe_koltown_ambush.py` 的檔名表。

### 先記一次差點犯的錯

追隨機遭遇的最後一塊時，我一度要下「戰場地形圖的來源還沒解」的結論。**`Generate`
早就寫在 `internal/battle/field.go` 裡**，註解連位址（`0x1E594`…`0x1E5E2`）都標好了。
`rulebook/00` 那條「要說解不出來之前先 grep 自己的 `docs/` 與程式碼」在這裡又成立
一次——這一次是自己幾天前寫的程式碼。

### `word_39A4E` 是磚圖的 payload，不是地圖（`已證實`）

`0x1E4C0`：`word_39A4E = 8`，`word_345DE != 0xFFFF`（訓練戰）時改成 `0x0C`；
接著 `sub_2D3FA(0x2D50, 0x184A, 0x670 + 5 × word_2DF64)` 把檔名組出來、
`sub_1A4FE` 載入那一筆。

檔名表（DGROUP `0x1840` 起）解出來是：

```
0x1844  "town0"
0x184A  "kol%s"
0x1850  "mon%s"
0x1856  "comb%s"
0x185E  "item.lst"
```

`%s` 由 `0x0670` 的副檔名表填：`"pics"`／`"pcga"`／`"herc"`，每個 5 byte，
由顯示模式 `word_2DF64` 選。所以 EGA 下組出來的是 **KOLPICS**，記錄 8 就是
`battle-tiles-08.png` 那張磚圖（訓練戰的 12 是 `battle-tiles-12.png`）——
抽取器早就把兩張都抽出來了。

### 地形逐格擲（`已證實`）

`0x1E58A` 的分支：`word_34968 == 0`（隨機遭遇）才走 `0x1E594`：

```
for i = 0 … 0x0FFF:                  ; 64 × 64
    [地圖 + i] = rand(4) == 1 ? 0x0D : 0x09
```

任務地點跳過這一段（地形從 `TOWN0` 的 payload 61…84 載入，就是 24 張
`battle-map-NN.png`），但**兩條路都會走**接下來的灑點（`0x1E5E5`）：

```
數量 = Σ 100 次 rand(6)              ; 平均 350
```

remake 的 `battle.Generate` 與 `Field.Scatter` 就是這兩段。

### 這一塊補完之後

隨機遭遇的四個必要條件——擲點規則（RE-078／RE-097）、站位（RE-098）、地形
（本條）與磚圖——全部齊了，`battle.NewAmbush` 因此開得起一場戰鬥。

## RE-100：施法

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_spell.py` 一次倒出 `sub_2818D`
（602 條）、`sub_265F3`、`sub_277F4` 與兩張 DGROUP 表。指令碼 `0x0D` 由執行段分派到
這裡（RE-093）。

### 法術放在角色記錄裡（`已證實`）

```
法術記錄 = 角色記錄 + 0x200 + 16 × 參戰者[+0x26]
複製 16 byte 到 0x9E28
```

**角色記錄 `0x200` 起、每 16 byte 一筆、共十六筆就是法術**。`Member.PackCount`
那個「語意未定」的欄位（RE-080 末段）數的正是這個——指令列因此在「有法術」時才
放出施法那一格（`0x22A82`），語意現在對上了。

法術記錄與商品記錄同版面（RE-075），所以名字、`+0x0C` 傷害碼那一套都能沿用。

### 三個欄位（`已證實`）

複製過去之後程式只讀三格：

| 位移 | 內容 |
|---|---|
| +0x0C | 效果編號 |
| +0x0D | **持續回合**的骰式 |
| +0x0E | **效果強度**的骰式；bit 7 是「這一手要不要選目標格」 |

兩個骰式的拆法與武器傷害碼同一套：`(值 ÷ 2) & 0x3F`，低三位查 `[0x00D4]`
（`2 3 5 7 9 11 19 99`）得骰面、`÷ 8 + 1` 得骰數。擲出來的兩個總和分別是持續回合
（`var_10`）與效果強度（`var_C`）。

### 有沒有東西可以施（`已證實`）

`0x281ED`…`0x28281`：`+0x0E` 的 bit 7 決定看哪一邊——沒設就用施法者的方向
（`sub_24BB6`），有設就用選好的目標格（`sub_24C35`）。都沒人就印
**0x169**（`casts a spell, but nothing is there!`）收工。

接著看目標擋不擋得住（`0x28284`…`0x2835C`）：目標倒下（`sub_22866`）就直接算數，
否則拿法術記錄 `+0x08`…`+0x0B` 那四格的高低 nibble 與目標的 `+0x1D`（隊員）或
`+0x28`（敵人）比——高 nibble 相同、而且該格 ≥ 0x50 時低 nibble 也要夠大。
一格都沒中就印 **0x16A**（`casts a spell, but it has no effect!`）。

過了就印 **0x16B**（`casts|S at|F.`）。

### 三種效果（`已證實`）

**效果 6：指定部位**（`0x2845E`）。要選目標格的法術隨機挑一個部位
（`rand(6) − 1`）；否則畫出目標的人形（隊員按性別 `0x47 + [角色+0x1A]`、敵人
`0x49`），印 **0x184**（`Select an area to]`）＋ **0x186**（`hurt`）或
**0x185**（`heal`）＋ **0x16C**（部位清單），等一個 `1`…`6`。

施法者的 `+0x27` 非零是**負面**：目標 `+0x2D` 加上強度，再 `sub_277F4(強度, 部位, 1)`
造成傷害。零是**正面**：那個部位的血量加上強度，上限是它自己的上限
（`+0x11 + 2 × 部位` 與後面那一格），腿被治好而且對象是隊員時再 `sub_21D94`。

**效果 5**（`0x286AB`）：`[0x322E + 2 × 參戰者]` 加或減「強度 × 2」。負面是加、
正面是減——**那一格是疲勞累計**。（下限那一段是死碼：比的是位址常數不是值，
所以疲勞減得到負數，見 RE-129。）

```
sub_23683(i):  word_2FB4A = 50 × [0x322E + 2i] ÷ [0x1C50 + 2i]
攻擊結算（`0x27298`）：扣掉 攻擊值 × word_2FB4A ÷ 200
每回合（`0x20D6E`）：[0x322E + 2i] -= word_30D06 ÷ 10，下限 0
休息（`0x20B02`，指令碼 5 且 +0x2D 為零）：[0x322E + 2i] × 7 ÷ 10
```

所以疲勞越高攻擊被扣得越多，休息一回合恢復三成。`[0x1C50 + 2i]` 是折算的基準，
語意還沒解。remake 這一版對效果 5 什麼都不做——`[0x322E]` 那一條鏈還沒進戰鬥的
規則層（`Actor.Fatigue` 是另一格 `+0x2D`）。`強推論`

**效果 1…4、7、8**（`0x28704`）：查 `[0x12A4 + 效果 − 1]` 得到參戰者記錄的欄位偏移
再加減強度（正面上限 0xFF、負面下限 0）。表是 `08 09 0A 0C 2C 2C 2E 2F`：

| 效果 | 欄位 | 已知語意 |
|---:|---|---|
| 1 | +0x08 | 力量 |
| 2 | +0x09 | 快捷 |
| 3 | +0x0A | 洞察 |
| 4 | +0x0C | 智力 |
| 7 | +0x2E | 攻擊技能的罰值，一點抵十（RE-129）|
| 8 | +0x2F | 防禦技能的罰值，一點抵十（RE-129）|

第 5、6 項（`2C`）用不到——那兩個效果在前面就被自己的分支接走了。
效果 0 或大於 8 直接收工，什麼都不做。

### 效果掛在身上（`已證實`）

效果 1…8 那一條會設目標的 `+0x0D = 1` 與 `+0x30 = 持續回合 + 1`；部位那一條
（效果 6）反而把 `+0x0D` 設成 0。`sub_1E3A8:0x20F63` 在回合開始時印
**0x173**（`'s spell wears off!`），所以 `+0x30` 是倒數。

### 最後那一句（`已證實`）

```
0x16D「The spell has a]」
0x16E + min(強度 ÷ 8, 3)     ; mildly／markedly／strongly／powerfully
' '
0x106 + 施法者[+0x27]         ; Positive／Negative
0x172「 effect.」
```

### 參戰者記錄補三格

| 位移 | 內容 | 出處 |
|---|---|---|
| +0x26 | 選中的法術（0…15） | `0x281AE` |
| +0x27 | 效果方向：0 正面、1 負面 | `0x2850D`、`0x28844` |
| +0x30 | 法術剩幾回合 | `0x28730` |

### 還沒解的

`[0x1C50]`（疲勞折算的基準）、參戰者記錄 `+0x2C`／`+0x2E`／`+0x2F`、
擋招那一段比的四格（法術記錄 `+0x08`…`+0x0B`）到底是什麼屬性，以及**法術的母表在哪**
——目前只知道它被存在角色記錄裡，還不知道角色是從哪裡學會的。

## RE-101：任務標成完成

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_quest_flag.py` 倒出 `sub_28F5D`
（58 條）與 DGROUP `0x007C` 的四個除數。旗標的位址算法與 RE-079 解出來的讀取端
（`sub_2B0FF:0x2B108`）是同一套，這一條講的是**寫入端**。

### 誰呼叫（`已證實`）

`sub_28F5D` 只有兩個呼叫點，都在 `sub_1E3A8`（戰鬥主迴圈）裡：

| 呼叫點 | 前置條件 |
|---|---|
| `0x211CB` | `word_34966 == word_30C6C`——擊倒數等於怪物總數，也就是打贏 |
| `0x21176` | 玩家答應記錄 **0x109**（`Do you want to flee?`）而且 `word_39A54 != 0` |

打贏那一條的順序是：先 `sub_28F5D`（標旗標），再 `sub_1C1A4` 與記錄 **0x174**
（`You have defeated|F`），之後才是冒險點數與金冠（RE-096）。remake 的 `State.Step`
照這個順序。

**帶著東西逃掉才算完成。**`0x21045`…`0x21104` 逐一掃六名參戰者，只看隊員
（`+0x01 == 0`），`+0x1F` 或 `+0x20` 等於 4 或 0x3B 的才算數——那兩格是戰場座標，
而可走區就是 4…0x3B（RE-085），所以條件是**站在最外圈、腳已經在戰場邊上**。
`word_3AC5A` 記有幾個人站到了邊上；接著 `sub_22278(i)` 把 `word_39A48` 指到那名
角色的記錄，`sub_2886C(0x30)` 再問一次「他手上拿的是不是那件東西」，是的話記進
`word_39A54`。

`sub_2886C(位移)` 不擲骰：它把 `word_39A48[位移 + i]` 與 `[0xB956 + i]` 逐 byte 比
十六格，全同回 1，並且**隨機遭遇一律回 0**（`0x28875` 先看 `word_34968`）。
位移 0x30 是角色記錄裡手上那件東西的名字（RE-086 的 `|E` 讀的就是這一格），
所以問的是「手上那件是不是任務要的那一件」。`0xB956` 那十六個 byte 是任務 payload
的 `+0x29` 複製過來的（`sub_2B0FF:0x2B1C4`，RE-113）。

`word_39A54` 非零就問「要逃嗎」；`word_39A54` 為零時還有第二條路——
`word_3AC5A == word_2DF2A`（全隊都站到邊上，`word_2DF2A` 是隊伍人數，記錄
0x17C `life!`／0x17D `lives!` 就是照它選單複數）也問。兩個都不成立連問都不問，
直接回戰鬥。答 `y` 而且真的有人帶著那件東西，就在 `0x21176` 把任務標成完成，
然後從 `0x211AD` 走戰鬥的共同出口。

也就是說任務不必打完——**搶到東西、走到戰場邊上、逃掉，一樣記完成**。
remake 還沒實作戰鬥中的逃走（`ambush.go` 的 `CanRideAway` 是野外遭遇開打前
那一次，RE-098），做的時候這一步不能漏。

### 只有任務戰鬥會做（`已證實`）

`0x28F66` 第一件事就是 `cmp word_34968, 0`，是零就整支跳掉。`word_34968` 是
「這一場是不是任務地點」的開關（RE-098）：隨機遭遇設 0（`sub_2A4E5:0x2A82B`）、
任務地點設 1（`sub_2B0FF:0x2B1AD`）。所以**伏擊打贏不會動任何旗標**。

### 位址算法（`已證實`）

```
起點  = 6 × word_2DF70 + 0x1E2          ; 0x28F70，一組六個 byte
byte  = 起點 + word_30A72 ÷ 4           ; 0x28F80
除數  = [0x7C + (word_30A72 & 3)]       ; 1 4 16 64
角色  = 0xBB88 + 0x300 × i，i 走 0…5    ; 0x28FEF 的 `add var_4, 300h`
```

`word_30A72` 是任務地點編號 0…23、`word_2DF70` 選哪一組六 byte，兩個都與讀取端
（RE-079）用的是同一對全域。**六名角色一律走完**，不看誰在隊上、也不看誰在場。

### 沒接的人也會被標成完成（`已證實`）

`0x28FB9` 是這一段的關鍵，它只比 bit 1：

```
0x28FB9  and ax, 2
0x28FBC  cmp ax, 2
0x28FBF  jnz 0x28FC4      ; 不是 2 就往下寫
0x28FC1  jmp 0x28FEF      ; 已經是 2，跳過這名角色
```

值為 0（沒接這個任務）落在「不是 2」那一邊，所以**照樣被寫成 2**。寫法是
`0x28FCD` 起的「先 `and` 掉那一位、再 `or` 上它的兩倍」：

```
al = 除數 xor 0xFF ; [byte] &= al      ; 0x28FCD、0x28FD9——清掉這個 2-bit 欄位
al = 除數 × 2      ; [byte] |= al      ; 0x28FDD、0x28FEB——填 2 進去
```

`0x28FC4` 順便把 `word_34968` 設成 `0xFFFF`——它本來就是非零（不然整支跳掉了），
所以對「是不是任務地點」的判讀沒有影響。**那個值是給結局用的**：任務地點那一側
在戰鬥回來之後看它等不等於 0xFFFF，等於才檢查要不要播結局（RE-106）。

**「接了」那一位元的作用只在入口**：`sub_2B0FF` 要有人的欄位等於 1 才讓玩家踏上
那個地點（RE-079）。打完之後全隊一起記完成，這是原版的行為，不是簡化。

### remake 的落點

`internal/battle/victory.go` 的 `MarkQuestDone`／`markQuestDone`，由
`execution.go` 的 `Step` 在 `VerdictWon` 時呼叫。`word_34968` 用 `Site.Index >= 0`
表示。`Member.Quests` 只存一組六 byte，等於把 `word_2DF70` 固定在 0——原版
`CHARDATA` 裡的三名帶旗標角色都落在這一組（RE-079），還沒看到會換組的路徑。

### 還沒解的

`word_2DF70` 什麼時候會不是 0。（`word_34968 = 0xFFFF` 已由 RE-106 解出；
任務要的那件東西那十六個 byte 在 `0xB956`，由 RE-113 解出。）

## RE-102：射擊的彈道

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_throw.py` 倒出 `sub_26D76`
（901 條）與戰鬥收尾整段，`tools/ida_probe_koltown_missile.py` 補上
`sub_25F8A`（160 條）與 `sub_24C35`（183 條）。

### 一支函式三種手（`已證實`）

`sub_26D76(arg_0)` 同時是近戰、徒手、投擲與射擊。`arg_0` 只決定一件事：
非零才先問「面前那一格有沒有人」（`sub_24BB6(0, 方向, 8)`），沒有就印
**0x11F**（`staggers about.`，徒手）或 **0x120**（`whips|B|E through the air.`）
收工。射擊那一條傳 0（`0x20824`），所以跳過這個檢查。

之後分岔的是全域 `word_31122`（目前的指令碼），不是參數：

| `word_31122` | 走哪一段 |
|---|---|
| 0x23（射擊）| `0x26EAD` 的彈道 |
| 其餘（0x21 武器、0x29 徒手、0x22）| `0x26FC4` 的攻擊選項修正表 |

**0x22 沒有自己的段落**，因為它走不到這裡。執行段的分派把 0x22 與 0x23 一起送進
`0x20799`（`0x20785`），而 0x22 那一手在那裡就被攔成「裝填」、指令碼歸零，
跳過 `sub_26D76`。它是**還沒上弦的射擊武器**那一格，不是投擲——三段證據串起來
見 RE-105。

### 走線（`已證實`）

`sub_25D7A(mode)` 是 Bresenham，起點 `word_39A3E`／`word_39A40`、游標
`word_39A42`／`word_39A44`。射擊在 `0x26EAD` 把**記住的目標格**
（`[0x1A74 + 2i]`／`[0x1B36 + 2i]`，RE-081）放進起點、把行動者的位置放進游標，
所以線是從行動者往目標走。四種 mode：

| mode | 用途 |
|---|---|
| 0 | 彈道（`0x26EF9`）|
| 1 | 只走一步，給「往目標移動」用（`0x25EDF` 立刻回 0）|
| 2 | 規劃段的游標（RE-081）|
| 3 | 視線，把結果寫進 9×9 的 `[0x2E3A]`（RE-079）|

主軸每步走一格、誤差項滿了副軸才走一格，起點那一格不判——迴圈一開頭就先位移
（`0x25E19`）。remake 的 `walkLine` 是這一段，視線與彈道共用。

### 每一格判什麼（`已證實`）

`sub_25F8A(mode, 第幾步)` 回 1 表示停下來，回 0 表示可以再往前。停下來的原因
寫在 `word_30A74`：

| 值 | 意思 | 出處 |
|---|---|---|
| 1 | 樹 | `0x25FDD` |
| 2 | 半路的人 | `0x2610C` |
| 3 | 牆或碎石 | `0x260A2` |

判的順序是：

1. **樹**（磚塊 0x0A，只有 mode 0 認）：扣 **0x23** 點命中值，扣完還 ≥ 0 就穿過去
2. **擋不擋**：`[0x1312 + (磚 & 7)]` AND `[0x10CE + (磚 ÷ 8)]`，非零就是擋——
   與視線同一張表（RE-079）
3. **例外**（磚塊落在 0x23…0x2D）：記錄 **+0x1E 非零**整條線都穿得過，
   或者站在 0x24／0x25 上而且是第一步
4. **人**：`sub_24C35(0, 游標)` 找站在那一格的，扣掉他**體型的一半**
   （`+0x0B ÷ 2`）。走到目標格本身不算擋路（`0x260BA`）

第 3 條的 `+0x1E` 這次讀反過來了：**非零才穿得過**，也就是騎著的人視線高。
RE-079 原先寫成「+0x1E 為 0 才穿得過」，方向相反，該段已更正；remake 的
`seesOver` 與 `Field.Visible` 跟著補上騎乘那一條。

命中值扣成負之後原版會跳回同一格再判一次（`0x2612B` → `0x260B1`），而
`sub_24C35` 沒有「已經找過」的記憶，每次回同一個人——要靠 16-bit 有號數繞回正值
才出得來。remake 扣一次就停，結果與原版繞完之後相同。

### `sub_24C35(旗標, x, y)`（`已證實`）

掃參戰者找站在 (x, y) 的一名，找到就把編號寫進 `word_3237E` 回 1。空位
（+0x01 == 2）、自己（`word_37D2A`）與已退出的（`sub_22866`）一律跳過，
旗標再篩：

| 位元 | 篩掉誰 |
|---|---|
| 0x01 | 我方（`+0x01 == 0`）|
| 0x02 | 敵方 |
| 0x04 | 沒騎的（`+0x1E == 0`）|
| 0x08 | 騎著的 |
| 0x10 | `+0x05` 為零的（要先 `sub_252CB(智力, word_3AC5E)` 成立）|
| 0x20 | 指令碼不是 0x0D 也不是 0x23 的 |

### 射到哪、印什麼（`已證實`）

彈道停下來之後：

- `word_30A74` 是 1 或 3 → 印 **0x121**（`fires a missle into a]`）接
  **0x122**（`tree!`）或 **0x123**（`wall!`），這一手結束
- 沒被擋 → `sub_24C35(1, 停下來那一格)` 找敵方，沒有再 `sub_24C35(0, 同一格)`
  找任何一名；兩次都沒有就印 **0x124**（`fires a missle but nothing is there!`）
- 有目標 → 印 **0x125**（`fires a missle`）或 **0x126**（`throws a boulder`），
  接 **0x127**（` at|F`）

### 攻防分數（`已證實`）

射擊的攻擊分數是 `0x26E08`…`0x26EA0` 那一段，也就是 `(力量 + 攻擊 − 傷勢 −
累積傷害 × 10 − 疲勞 × 20 − 負重) ÷ 10 + rand(100)`，**沒有攻擊選項修正表**
——那一段在 `0x26FC4`，射擊跳過了。彈道再從這個值扣掉沿路的樹與人。

防禦分數換成 `目標[+0x09] ÷ 2`（快捷的一半，`0x271E3`），然後 `jmp 0x2728C`
接回共用的折算（傷勢、累積傷害、負重、盾牌）。跳過去的那一段裡有「防禦選項為 0
就直接命中」與招架次數 +1，所以**射擊不看防禦選項，也不會讓對手多算一次招架**。

分數不夠時印的是 **0x13F**（`but misses completely!`）而不是招架句
（`0x273A5`）。防禦分數是負的一律當 0 再比（`0x27454`），命中餘裕不會因此灌水
——這一條近戰也適用，remake 原本漏了，這次一併補上。

半路被人接下來的那一發（`word_30A74 == 2`）另有一條：攻防**兩邊都換成
`rand(100)`**（`0x27153`），彈道算出來的命中值不算數。

### remake 的落點

`internal/battle/missile.go` 的 `Shoot`／`MissileShot`、`attack.go` 的
`MissileDefenceValue`／`MissileDefenceScore`／`ResolveMissile`、`execution.go` 的
`shoot`（含 RE-093 的裝填那一步）與 `enemyAt`。走線抽成 `sight.go` 的
`walkLine`，視線與彈道共用。

### 還沒解的

`sub_22229` 回傳的是什麼（`0x27083` 用它決定印射箭還是丟石頭）、
`sub_27FC1` 的飛行動畫。（0x22 已由 RE-105 解出。）

## RE-103：戰鬥中的逃走

輸入與工具同 RE-070。反組譯來自 `tools/ida_probe_koltown_throw.py` 的視窗
`0x20F00`…`0x21800`，`sub_2886C` 的全文在 `battle-drop.json`。

### 什麼時候問（`已證實`）

每個回合走完先數兩邊倒下的人（`0x20FA9`…`0x21042`，RE-091 的四個判斷）。
四個都不成立——也就是還沒分勝負——才落到 `0x21045` 的逃走判定：

```
word_3AC5A = 0 ; word_39A54 = 0
對六名參戰者 i：
    +0x01 != 0（不是隊員）跳過
    +0x1F 或 +0x20 等於 4 或 0x3B 才算數     ; 站在可走區的最外圈
    word_3AC5A += 1
    sub_22278(i)                             ; word_39A48 指到這名角色的記錄
    sub_2886C(0x30) 非零 → word_39A54 += 1
```

`+0x1F`／`+0x20` 是戰場座標，可走區是 4…0x3B（RE-085），所以條件是**腳踩到最
外圈**；兩軸任一個到邊就算，不必站在角上。倒下的人不排除——這一段只比 `+0x01`。

問不問由兩條路決定（`0x21116`）：

| 條件 | 結果 |
|---|---|
| `word_39A54 != 0` | 問 |
| `word_39A54 == 0` 而且 `word_3AC5A == word_2DF2A`（全隊都到邊上）| 問 |
| 兩個都不成立 | 不問，直接排下一回合（`0x2119B`）|

問的是記錄 **0x109**（`Do you want to flee?`），`y`／`Y` 才算答應，`n`／`N` 回
戰鬥，其餘的鍵重問（`0x21149`…`0x21198`）。

### `sub_2886C(位移)` 是名字比對（`已證實`）

```
word_34968 == 0 → 回 0                        ; 隨機遭遇一律不算
for i in 0…15:
    word_39A48[位移 + i] != [0xB956 + i] → 回 0
回 1
```

十六個 byte 全同才算數。位移 0x30 是角色記錄裡**手上那件東西的名字**
（RE-086 的 `|E` 讀的就是這一格），所以問的是「他手裡拿的是不是任務要的那一件」。
`0xB956` 那十六個 byte 是任務 payload 的 `+0x29` 複製過來的
（`sub_2B0FF:0x2B1C4`），開打時再複製一份到戰場物品的第 0 格（RE-113）。

**任務不必打完。**搶到那件東西、走到戰場邊上、逃掉，`0x21176` 照樣把任務標成
完成（RE-101）。答應之後從 `0x211AD` 走戰鬥的共同出口。

### 逃走的收尾（`已證實`）

出口那一段依 `word_345DA`（倒下的隊員）與 `word_34966`（倒下的敵人）分三條：

| 條件 | 走哪一條 |
|---|---|
| `word_34966 == word_30C6C` | 打贏（`0x211CB`，RE-096）|
| `word_345DA == word_2DF2A` 或 `word_345DE != 0xFFFF` | 打輸，印 0x140 ＋ 名字 ＋ 0x178／0x179 ＋ **0x17A**（` defeated you!`）|
| `word_345DA == 0xFF` 而且 `word_34966 == 0xFF` | 逃走，`sub_288D4(0)` 之後印 **0x17B**（`You flee for your]`）接 **0x17C** `life!`／**0x17D** `lives!`，單複數看 `word_2DF2A`（隊伍人數）|

兩個計數同時設成 0xFF 只有逃走格答 y 的 `0x1FCF5` 一處；戰場邊上答 y 帶著本回合
`0x20FA9` 數到的倒下計數出去，一般戰鬥不印任何一句（RE-146）。

三條路最後都會走到 `0x21607` 起的收尾：升級（`word_345DE != 0xFFFF` 時
`sub_2685A` ＋ 記錄 **0x17E** ＋ 角色記錄 `[+0x29] += 1` ＋ `sub_289EE(1)`）、
賭金結算、以及掉東西。

### 賭金與掉東西（`已證實`）

賭金（`0x216C9`…`0x2175B`）：`[0x1B2A + 2i]` 是第 i 名的賭注，非零才算——
加進 32 位元的金錢（`word_30A6E`／`word_30A70`），再依正負印 **0x17F**
（`wins a bet!`）或 **0x180**（`loses a bet!`）。輸掉那一場時
（`0x21688`）這張表會先整排取負再結算。

掉東西（`0x21765`…）只在 `word_3AC5A == 0` 時做，機率讀 `byte_3AC7D`：

```
word_39A4E = byte_3AC7D
對六名參戰者 i：
    +0x01 != 0 跳過；sub_22866(i) 為 0（還沒退出）跳過
    sub_22278(i)
    位移 word_2FB5A 從 0xA0 起，跳過 0x170 那一格：
        rand(100) < word_39A4E 才可能掉
        sub_2886C(位移) 非零（這一格是任務要的那件）就不掉
```

也就是**任務物品掉不掉**——同一支比對函式在這裡當保險。`byte_3AC7D` 那個機率
是誰算的還沒對上。

### 升級不在戰鬥模組（`已證實`）

`0x21611` 那一段要 `word_345DE != 0xFFFF` 才做。探針
`tools/ida_probe_koltown_writers.py` 走過 338 支函式的每一條指令比對 operand 的
值，**寫這個全域的只有四處**：

| 位址 | 寫什麼 |
|---|---|
| `sub_1E3A8:0x1E3D2` | 0xFFFF——戰鬥一開始就清掉 |
| `sub_2A4E5:0x2A940` | 0xFFFF——隨機遭遇 |
| `sub_2B0FF:0x2B348` | 0xFFFF——任務地點 |
| **`sub_2AAA8:0x2AFE6`** | `ax`——**競技場** |

也就是說**只有競技場打完會升位階**，任務戰鬥與野外遭遇一律走不進 `0x21611`。
這與訓練那一側的規則對得起來：帳面位階（角色記錄 `+0x29`）與實得位階
（`sub_14371`）不同時，訓練會叫玩家「Go to the Arena!」（RE-074）。
升級本身就是 `[+0x29] += 1`，一次一級。

`0x21688` 那一段（賭注整排取負）也只有競技場才有意義，同一個結論。

### operand 掃描抓不到的兩個

`byte_3AC7D`（掉東西的機率）只有 `0x21765` 一處**讀**。任務要的那件東西
（`0xB956`）當初也掃不到 writer，**因為位址算錯了**：`[bx-46AAh]` 是 `0xB956`
不是 `0xB926`，改對之後 `sub_2B0FF:0x2B1C4` 那個複製一眼就看得到（RE-113）。
教訓寫成規則——**掃不到 writer 時先把位址重算一次**，再去懷疑「整塊複製看不到」。

### remake 的落點

`internal/battle/flee.go` 的 `OnFieldEdge`／`FleeOffer`／`Flee`／`OfferFlee`，
`State.QuestItem` 是 `0xB956` 那件東西的名字。問句接在 `Step` 走完之後：
`PromptFlee` ＋ `StageFlee`，只認 `y`／`n` 兩個鍵，別的鍵不動——與原版
`0x21158`…`0x21190` 相同。

**掉東西還沒做**，要先有裝備欄十二格的 typed data。升級照上面的結論歸到競技場
那一側，不放在戰鬥模組。

順帶訂正 RE-079：那裡把 0x109 寫成接在 0x108「Begin next round?」答否之後，
實際上兩者無關。remake 的「Begin next round?」答否因此改成重排這一輪
——U-TURN 那一格的原版行為還沒對上位址。

## RE-104：敵人的射擊與視線

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_enemy_ai.py` 倒出 `sub_2374C`
（833 條）與它呼叫的十九支，另加決策樹那一段的視窗 `0x23C1A`…`0x24060`。

### `sub_25D0F` 回 0 才是通得到（`已證實`）

```
游標已經等於起點 → 回 0
sub_25D7A(2) 回 0（走完沒被擋）→ 回 0
走完之後游標回到起點 → 回 0
其餘 → 回 1
```

**回傳值是反的**：0 表示「線通得到」。兩個呼叫點都拿 `jz` 接著做事——
`0x20F38` 通得到才畫戰場、`0x23EB0` 通得到才考慮射擊。

`sub_25D7A(2)` 是走線的第三種 mode（RE-102）：不比樹、不看人、不畫東西，
只有地形擋不擋視線那一張表算數。remake 把它做成 `Field.LineOfSight`，
並且**把回傳值翻正**——這一側回 true 就是通得到，免得每個呼叫點都要記得反著讀。

### 射擊那一條（`已證實`）

環上找到目標之後（`0x23E4F`…`0x23F53`）：

```
起點 = 目標的 +0x1F／+0x20     ; word_39A3E／word_39A40
游標 = 自己的 +0x1F／+0x20     ; word_39A42／word_39A44
sub_25D0F() != 0 → 回去在同一環找下一個（0x23DEC）
word_349B2 >= 4 → 貼近打
自己的 +0x00 為零 → 貼近打
自己的 +0x15（右臂）>= 0x80 → 貼近打        ; 原版連比兩次同一格
否則：
    +0x1D = 1                               ; 直接算成已裝填
    [0x1A74 + 2i] = word_36A1C              ; 目標那一格
    [0x1B36 + 2i] = word_37BEE
    word_31122 = 0x23                       ; 射擊
    word_30A78 = 0                          ; 攻擊選項 0
```

**敵人不必花一回合裝填**——`+0x1D` 直接設 1，玩家那一側要先花一手（RE-093）。

`word_349B2` 是環號，從 **1** 起算相鄰的那一圈（`0x23DDE`），到 7 為止。
remake 的環號從 0 起算同一圈，所以門檻是 `ring < 3`；環 0 在前面就被貼身攻擊
接走了，真的會射的是環 1 與環 2。

remake 的落點是 `internal/battle/ai.go` 的 `enemyShoot` 與 `EnemyShootRing`。
線通不到時 **remake 換下一環，原版是回頭在同一環繼續找**——`findInRing` 一次只
回一名，兩者只在「同一環有多名目標而先挑到的那名被擋住」時不同。

### 反制掃描 `sub_253E7`（`已證實`）

`sub_2531C(上一格, 0x19)` 繞相鄰那一圈（起點第一次傳 0xFFFF 就是隨機），對每一名
鄰居算一個優先度 `var_10`，留下最高的那一個，掃完之後把 `var_2` 寫進 `word_30A78`、
`var_8` 寫進 `word_30916`，並把那一格的方向寫回自己的 `+0x28`。

鄰居**這一回合還沒行動**（`+0x22 == 0`，`0x255A6`）時只有一條路：優先度 4、
攻擊選項 0x0B、防禦選項 7；它的指令碼是 0x21 而且 `rand(2) == 1` 時改用它的
`+0x23`／`+0x24`。**已經行動過**的那一條分成兩段——先看要不要給高分：

| 情形 | 優先度 | 攻擊選項 | 防禦選項 |
|---|---:|---|---|
| 指令碼 0x21，而且**正對著自己**（`+0x28 xor 格號 == 4`）| 5 | 它的 +0x23 | 它的 +0x24 |
| 指令碼 0x21／0x29、正對著自己，但前一項沒成立 | 3 | 0x0B | 它的 +0x24 |

——**接著一定會落到共同出口**（`0x2553C`）再算一次：指令碼 0x27（移動）給 1、
`+0x24` 非零給 2、其餘給 4，攻擊選項一律 0、防禦選項一律抄它的 `+0x24`，
而且**只有算出來的分數 `>=` 目前最高分才覆蓋**。所以上面那兩行的 5 與 3 不是
「最終分數」，是「要贏過共同出口那一次重算才留得住」——5 永遠留得住（共同出口
最高只到 4），3 只在共同出口算出 1 或 2 時留得住。

掃完一圈之後優先度還是 0 就回 0（沒有結論，主幹改走找目標）；最高優先度是 1
（鄰居在移動）時另外呼叫 `sub_25653`（側翼）。

`word_30916` **是防禦選項**（`0x1FA6D` 把它寫進 `+0x24`，RE-105）——主幹在別的
分支把同一個全域當成別的東西用（`0x23D8B` 寫的是 `sub_2590F` 的回傳），
那是 Borland 慣見的全域重用。**反制掃描抄來的防禦選項其實留不到最後**：
接下來一定走貼近打那三個選項（`0x23D08`）而那裡無條件重設 `word_30916`，
所以真正被用到的只有攻擊選項那一格。

### 側翼 `sub_25653`（`已證實`）

只改方向，不改位置——移動是執行段的事。對方沒有攻擊選項（`+0x23 == 0`）就直接回。
從自己現在的方向 `+0x28` 出發往上數，依自己方向編號的奇偶決定步幅與掃描長度：
**奇數走 2 格、掃到第 5 格；偶數走 1 格、掃到第 6 格**。數到某一格的編號等於
**對方的方向**時就知道自己站在對方的哪一側：`k == 4`（正對面）放棄，`k < 4`
把對方的方向減一個步幅、`k > 4` 加一個步幅，得到的方向就是要偏過去的那一格。
那一格被磚塊擋住（`sub_24E2B`）或站著自己人（`sub_24BB6(0, 方向, 0x1A)` 的
遮罩 0x02＝`+0x01` 非零）就放棄，否則寫回自己的 `+0x28`。

原版把加完之後的方向夾在 **`> 8`** 而不是 `> 7`（`0x256F7`），所以偏出 8 的時候
它會落在 0…7 之外；remake 照樣算，越界當成擋住直接放棄。

### remake 的落點

`internal/battle/ai.go` 的 `counterScan`、`flank` 與 `flankBlocked`，
由 `PlanEnemy` 在撤退之後、環 0 之前呼叫，前面擋一個
`EnemyIntellectCheck`（`sub_252CB`）。找到結論之後 `rand(3) == 1` 走移動、
其餘走武器攻擊（`0x23C4C`）。

### 還沒解的

沒有武器時的指令碼 0x26。反制掃描挑目標的篩選遮罩 0x10 要的 `+0x05`
（某件裝備賦予的能力，RE-081）也還沒解——這一版沒有任何地方設它，
那個條件恆真，所以聰明的怪物挑得到的目標比原版可能多一些。

## RE-105：0x22 不是投擲，是「還沒上弦」

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_plan_dispatch.py` 倒出規劃段的
分派與收尾，`tools/ida_probe_koltown_writers.py` 補掃 `word_37CF2` 的寫入者。

### 三段碼串起來（`已證實`）

| 位址 | 做什麼 |
|---|---|
| `sub_228B7:0x22D44` | 選中的圖號寫進 `word_37CF2` |
| `0x1FA02` | 分派表——**沒有 0x22**，它落 default（`0x1FA6A`）直接走收尾 |
| `0x1FA6D` | `+0x25 = word_37CF2`、`+0x23 = word_30A78`、`+0x24 = word_30916` |
| `0x20785` | 執行段對 **0x22 與 0x23** 都跳 `0x20799` |
| `0x20799` | 種類不是 6／0x0A／0x0B 而且 `+0x1D` 為零 → 裝填，指令碼歸零 |

指令列上 0x22 那一格的出現條件（RE-083）**正好是**「種類不是 6／0x0A／0x0B、
`+0x1D` 為零」；0x23 那一格是「種類是那三種，或 `+0x1D` 非零」，而且推完就設
`+0x1D = 1`。

兩邊接起來的結論是：**選 0x22 一定變成裝填**，這一回合就沒了；下一回合
`+0x1D` 非零，同一格換成 0x23，那時才真的射出去。射完 `0x20860` 又把 `+0x1D`
清回 0，回到 0x22。

所以 **0x22 與 0x23 是同一件事的兩個階段，不是「投擲」與「射擊」**。
`sub_26D76` 裡沒有一處比 0x22 —— 它根本走不到那裡（RE-102 把這件事記成
「0x22 的行為沒有證據」，現在有了）。

### `word_30916` 是防禦選項（`已證實`）

`0x1FA6D` 的三行把 `word_37CF2`／`word_30A78`／`word_30916` 分別寫進
`+0x25`／`+0x23`／`+0x24`，也就是**指令碼／攻擊選項／防禦選項**。RE-104 把
`sub_253E7` 寫進 `word_30916` 的值標為「語意未定」，現在定了：那是要對手用的
防禦選項。（反制掃描本身已在 RE-104 的補讀之後實作。）

`0x1F9E0` 另有一條：`word_30A78` 與 `word_30916` 都是 0 時把指令碼改成 5
（休息）。

### remake 的落點

常數 `CmdThrow` 改名成 `CmdLoad`（`commands.go`），規劃段落 `commit(i, icon, 0, 0)`
（原版那兩個選項沿用殘留值，remake 取 0——裝填那一手不看它們），執行段與射擊
共用 `State.shoot`。分派表認不得的圖號改由 `chooseCommand` 的 default 記進
`Plan.Unimplemented`，不再靠 0x22 那一格當唯一的記錄點。

## RE-106：結局的觸發與流程

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_ending.py` 倒出 `sub_2B4A7`
（273 條）、它呼叫的每一支，以及唯一的呼叫點 `0x2B3A9` 前後那一段。
七張 ENDPICS 的來源與幾何見 RE-017。

### 誰觸發（`已證實`）

結局接在**任務戰鬥打完之後**（`sub_2B0FF` 的尾端）：

```
0x2B34E  sub_1E3A8(0)                       ; 打這一場
0x2B36B  word_34968 != 0xFFFF → 跳過
0x2B375  var_4 = 0
0x2B37D    角色記錄[+0x00] 為零 → 下一位     ; 這一格沒有角色
0x2B38F    角色記錄[0x1DD + word_2DF70] == 0x17 才成立
0x2B3A9    sub_2B4A7()                      ; 結局
0x2B3B1  var_4 += 0x300，走完六名
```

**`word_34968 == 0xFFFF` 是 `sub_28F5D` 設的**（`0x28FC4`，RE-101）——那一支在
標任務完成時順手把它從 1 換成 0xFFFF。RE-101 把這個賦值記成「語意還沒對上」，
現在對上了：它是「這一場真的標到了東西」的旗標，回到任務地點那一側用來決定
要不要檢查結局。沒標到就不檢查。

判準是角色記錄 `[0x1DD + word_2DF70]` 等於 **0x17**。任務旗標區在
`0x1E2 + 6 × word_2DF70`（RE-079），這一格在它前面五個 byte；`word_2DF70` 為 0 時
就是 `[0x1DD]`。**那一格是「已回報的任務數」**——回報一次加一（RE-107），
而最終任務要回報滿 0x17（23）個才接得到。二十四個地點編號 0…23，最後一個是
最終任務，打完它就播結局，三邊對得起來。

### 流程（`已證實`）

`sub_2B4A7` 是一條直線，七段：

```
sub_1CBA9(2)                                  ; 進結局的畫面模式
sub_1A4FE(0x18B0, 0, byte_37D2C, …)           ; 載 ENDTXT payload 0
每一段：
    sub_2B845()                               ; 依 word_2DF1E 選清畫面的方式
    word_3499E／word_349A0／word_34A06／word_34A0E = 矩形
    sub_2B80A(圖號)                           ; 檔名 `end%s`，載入並畫
    sub_1A8FD(記錄, 0x9E5C) × 2 或 3
    sub_1B100(0)                              ; 等一個鍵
sub_1103F(0) ; sub_1CBA9(4)
sub_1A4FE(0x18B8, 1, …) ; sub_1CBA9(1)        ; 換回城鎮那一側
```

圖與文字的配對是固定的：

| 圖 | ENDTXT 記錄 | 矩形（左欄, 上列）–（右欄, 下列）| 換算成像素 |
|---:|---|---|---|
| 0 | 0、1 | (1, 13)–(22, 135) | 168×122 |
| 1 | 2、3 | (15, 41)–(39, 152) | 192×111 |
| 2 | 4、5 | (1, 50)–(38, 143) | 296×93 |
| 3 | 6、7、8 | (1, 50)–(23, 147) | 176×97 |
| 4 | 9、0x0A | (17, 12)–(38, 135) | 168×123 |
| 5 | 0x0B、0x0C、0x0D | (0, 46)–(24, 148) | 192×102 |
| 6 | 0x0E、0x0F、0x10 | (16, 45)–(39, 143) | 184×98 |

**四個全域是矩形的四個邊**：`word_3499E` 是左欄、`word_349A0` 是上列、
`word_34A06` 是右欄、`word_34A0E` 是下列。欄乘八得像素，右欄減左欄乘八就是
RE-017 量到的圖寬，下列減上列就是圖高——**七張全部吻合**，這是四個全域語意的
交叉驗證。

ENDTXT 有 18 筆記錄，這裡用掉 17 筆（0…0x10）；**最後一筆沒有任何呼叫點**。

文字自帶 `~Vxx`／`~Hxx` 定位（例如記錄 0 的 `~V08~H17`），所以每一段的字擺在
圖的哪一側是文字自己決定的，程式不另外算。

### 還沒解的

第 18 筆 ENDTXT 給誰用。（`[0x1DD]` 與 0x17 已由 RE-107 解出。）

## RE-107：任務的回報、接取門檻與最終任務

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_writers.py` 的 operand 掃描
找出角色記錄 `[0x1DD]` 的五個使用點，`tools/ida_probe_koltown_progress.py`
倒出每一處的前後文。

### `[0x1DD + 群組]` 是「已回報的任務數」（`已證實`）

回報在建築內的主迴圈裡（`sub_11A93:0x11C28`…`0x11CD0`，訓練也在同一支）：

```
var_8 = byte_2FBFA & 0x7F              ; 這棟建築對應的任務地點編號
var_6 = var_8 ÷ 4                      ; 旗標的第幾個 byte
var_8 = [0x7C + (var_8 & 3)]           ; 除數 1／4／16／64
對六名角色（var_2 一筆 0x300）：
    角色記錄[+0x00] 為零 → 跳過
    欄位 = (角色[0x1E2 + 6 × word_2DF70 + var_6] ÷ 除數) & 3
    欄位 != 2 → 跳過                    ; 只收「已完成」的
    角色[0x1E2 + …] |= 除數             ; 2 or 1 ＝ 3
    角色[0x1DD + word_2DF70] += 1       ; 已回報的任務數加一
```

所以那個 2-bit 欄位有**四個**狀態，不是三個：0 沒接、1 接了、2 完成、**3 回報過**。
RE-079 與 RE-101 只解到 2，這一格是第三個值的來源。

`byte_2FBFA` 是建築自己的欄位：**低七位是任務地點編號、bit 7 是「最終任務」旗標**
（`0x11C33`、`0x1456D`、`0x145C6` 三處都這樣讀）。它與價錢那兩格
（`byte_2FBFC`／`byte_2FBFD`，RE-073）同屬一塊，整塊由建築 payload 複製進來——
operand 掃描只找得到讀取，找不到寫入。

**它對到 payload 的 0x36**（RE-109 驗證）：先用 `icon_flags[1] & 4` 篩出真的收
任務物品的 23 棟，那一格的低七位全部落在 0…23，bit 7 只有一棟設。
先前把 102 棟全列時看到 90／100／110／120 那種超界的值，是因為沒有篩選——
沒有那個旗標的建築，那一格根本不是任務編號。

### 接任務要旗標為 0，最終任務另有門檻（`已證實`）

`sub_14564:0x1459C`…`0x145F2`：

```
欄位 = (角色[0x1E2 + …] ÷ 除數) & 3
欄位 != 0 → 不能接（已經接了、完成了或回報過了）
byte_2FBFA <= 0x7F → 照常給任務（0x145F5）
byte_2FBFA > 0x7F（最終任務）：
    角色[0x1DD + word_2DF70] < 0x17 → 回 4        ; 擋下來
    否則照常給
```

**0x17（23）就是這裡的門檻**，與結局的判準是同一個值（RE-106）：回報滿二十三個
任務才接得到最終那一個，打完它就播結局。二十四個任務地點編號 0…23，
最後一個是最終任務——這樣三邊就對起來了，RE-106 標成 `假說` 的那一句可以升成
`已證實`。

### 另外兩個使用點（`部分解出`）

- `sub_15ABF:0x160CD`：`[0x1DD]` 與 `[0x1DE]` 都是 0 時走一條分支，前面剛畫完
  角色記錄 `[0x200]`（法術）那一格的圖示（`sub_11703(0x12)`），像是角色資料頁上
  「有沒有任務在身」的圖示。
- `sub_167D9:0x167F6`：對 `[0x1DD + i]` 逐格看非零，非零就 `sub_16239`。
  看起來是任務的一覽畫面，還沒逐條讀。

### remake 的落點

`internal/ending` 的 `TriggerValue` 註解改成已證實；接取與回報還沒實作——
那是城鎮那一側的事（建築內主迴圈），等城鎮那一輪再做。

## RE-108：競技場——升階、對手與下注

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_arena.py` 倒出 `sub_2AAA8`
（541 條）與它呼叫的每一支。升級掛在這一側的理由見 RE-103：`word_345DE` 唯一
寫進真值的地方是 `0x2AFE6`。

### 誰進得去（`已證實`）

`sub_2AAA8` 的唯一呼叫點是 `sub_29004:0x29442`。進來先畫圖示列（DOOR 與
U-TURN），選 DOOR（回傳 2）才進場。標題是記錄 **0xEB**
（`The Arena@The Tester`）。

候選由 `0x2AC0F`…`0x2AC77` 掃六名角色決定，兩個條件（`0x2AC4F`、`0x2AC5C`）：

```
角色記錄[+0x00] 為零 → 跳過
帳面位階 = 角色記錄[+0x29]
sub_14371() == 帳面位階 → 跳過        ; 實得與帳面一樣，不用升
帳面位階 >= 0x18（24）→ 跳過          ; 位階上限
合格：[0x9E28 + i] = 1，var_A = 0x300 × i
```

`sub_14371` 是實得位階（RE-074 的計算，訓練那一側用同一支比對，
不同就叫玩家「Go to the Arena!」）。**位階上限是 24。**

沒有人合格就依隊伍人數印記錄 **0xFA**（`None of you are ready`）或
**0xF9**（`You are not ready`）離開。

隊伍只有一人就直接用那一名；多人印記錄 **0xED**（`Which one wishs to fight?`）
讓玩家選，選到不合格的印 0xF9 重選。

選好之後記錄 **0xEE**（`Are you sure you wish to enter?`）確認，
答否印 **0xEF**（`Return when you have gained courage!`）離開。

### 下注（`已證實`）

隊伍只有一人就跳過整段直接開打。多人的話換到賭場：記錄 **0xEC**
（`A Gambling Booth@The Bet Taker`）、**0xF0**（`You follow him down a tunnel…`），
再問 **0xF1**／**0xF2**（單人／多人的「要不要下注」）。答否就開打。

下注迴圈（`0x2AE13`…`0x2AFDB`）：

| 情形 | 結果 |
|---|---|
| 選到上場的那一位（`word_39A52 == var_A`）| 記錄 **0xF4**（`You cannot bet!`）|
| 那一位已經下過注（`[0x1B2A + 2i] != 0`）| 記錄 **0xF5**（`You cannot bet again!`）|
| 其餘 | 記錄 **0xF6**（`How much?`）|

金額由 `sub_1B5C8(0x2E3A, 2)` 讀**兩位數字**，換算是
`10 × (第一位 − 0x30) + (第二位 − 0x30)`，所以**上限是 99**。第一位是零就取消。
金額大於那名角色的錢包（`sub_14CCF` ＋ `word_30A6E`／`word_30A70`）印記錄
**0x56**（與訓練共用的「錢不夠」）。

再問記錄 **0xF7**（`Betting on your friend?`）：

- 答**是** → 金額原樣寫進 `[0x1B2A + 2i]`（`0x2AFBD`）
- 答**否** → 先取負再寫（`0x2AFAF` 的 `neg`），並印記錄 **0xF8**（`Good friends, eh?`）

也就是**負值＝賭他會輸**。戰後結算（`0x216EF`，RE-103）看那一格的正負決定印
**0x17F**（`wins a bet!`）或 **0x180**（`loses a bet!`），而打輸那一場時
`0x21688` 會把整排先取負——兩邊配起來，賭中的一律變成正值。

`sub_144EF` 這個 y／n 問句**回非零是「否」**（`0x2AD65` 拿它接 0xEF 那一句就看得出來）。

### 對手（`已證實`）

`0x2AFE3`…`0x2B00C`：

```
word_345DE = var_A                    ; 打完之後 0x21611 靠它決定誰升階
word_3B26A = sub_14371() + 1          ; 對手等級 ＝ 實得位階 ＋ 1
word_30C6C = 1                        ; 一隻
word_37CF6 = rand(5) − 1              ; 陣型
word_34968 = 1                        ; 走「任務地點」那一條（RE-098）
```

之後 `0x2B0D5` 呼叫 `sub_1E3A8` 開打（RE-079 記的三個戰鬥入口之一）。

打完回來走的是戰鬥的共同收尾（RE-103）：`word_345DE != 0xFFFF` 就升階
——`sub_2685A` ＋ 記錄 **0x17E**（`you have gained a level!`）＋
角色記錄 `[+0x29] += 1` ＋ `sub_289EE(1)`，接著賭金結算。

**升階一次只加一級**，所以帳面追上實得要打好幾場。

### 還沒解的

`sub_14CCF` 取的是哪一份錢包（角色自己的還是隊伍共用的）。`sub_2B454` 的兩張肖像見
RE-156。

`word_37CF6` 這一場**不會被讀到**：站位走的是 RE-098 的「訓練戰與競技場那一條」，
上場那一名與那隻敵人都用固定格，陣型表只有隨機遭遇那一條會讀。同一條分支也決定了
**只有上場那一名參戰**，其餘隊員的記錄 `+0x01` 設成 2 並排到觀眾席。

## RE-109：任務物品交在哪裡

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_hooks.py` 倒出
`sub_11A93:0x11B20`…`0x11C33`，也就是 RE-107 那一段回報的**前面**——回報不是
進門就發生，是**交出東西**才發生。

### 條件與流程（`已證實`）

```
0x11B5A  byte_2FC01 & 4 為零 → 整段跳過        ; icon_flags 第二個 byte 的 bit 2
對六名角色（var_2 一筆 0x300）：
    角色記錄[+0x00] 為零 → 跳過
    var_A 從 0x30 走到 0x1A0，每次 +0x10       ; 身上一格十六 byte
        0x40 ≤ var_A ≤ 0x9F 跳過（`0x11B8D`／`0x11B96`）
        逐 byte 比 角色[var_A + i] 與 [0x1CF4 + 0x2E0 + i]，i 走 0…15
        十六格全同 → 把 [0x1CF4 + 0x2F0 + i] 複製回去（換成另一件）
                     再走回報那一段（`0x11C33`，RE-107）
```

`[0x1CF4]` 是**目前這棟建築的 payload** 在 DGROUP 的落點——`0x11BAE` 沒有乘任何
索引，讀的就是剛載入的那一份。所以 `0x2E0` 與 `0x2F0` 是 payload 自己的位移。

### 資料對上了（`已證實`）

拿 `icon_flags[1] & 4` 去篩七座城的 102 棟，得到 **24 棟**（含門 21），而且：

- payload `0x36` 的低七位全部落在 **0…23**，每個地點一棟（地點 10 在 TOWN7 門 21，RE-165）
- **bit 7 只有一棟設**：TOWN7 的 `The Assembly Building`，值 0x84
  ——任務 4、而且是**最終任務**（RE-107 的門檻就是為它設的）
- `0x2E0` 起十六 byte 用 5-bit 名稱解得出來：`Truth Sword`、`Village Flag`、
  `White Quill`、`Gavel Of Oak`、`Kelder Crown`、`Parth Flask`…
- `0x2F0` 有的是另一件（`Kelder Crown` → `Flying Cloak`）、有的全零（不給東西）

RE-107 原本把 `byte_2FBFA` 對到 payload 0x36 之後看到 90／100／110／120 這種
超界的值，於是標成未解——**那是因為把 102 棟全列了**。沒有 `icon_flags[1] & 4`
的建築那一格根本不是任務編號。加上篩選就完全對上，那一段可以升成已證實。

### 身上哪幾格會被掃（`已證實`）

`var_A` 從 0x30 起每 0x10 一格，**不到 0x1A0 為止**——`0x11CF2` 的 `jge` 是先加
再比，所以最後一格是 0x190，一共十七格。跳過 0x40…0x9F（`0x11B8D`／`0x11B96`）。
角色記錄 0x30 是手上那件（RE-086）、0x100 起是穿戴欄與背包（RE-080）；
跳掉的那一段是四列武器技能（RE-080 的 `+0x52 + 13 × 列`），不是物品。

### remake 的落點

`tools/extract_town_buildings.py` 多帶四個欄位：`quest_site`、`quest_final`、
`quest_wants`／`quest_wants_bytes`、`quest_gives`／`quest_gives_bytes`。
規則層是 `internal/town/quest.go`：`CarriedOffsets`（要掃的十七格）、
`QuestFlag`／`SetQuestFlag`（四個狀態）、`TurnIn`（交付與回報）、
`CanTakeFinal`（最終任務的門檻）。

`tools/extract_character_roster.py` 多帶 `carried`：那十七格原樣的十六 byte，
比對要逐 byte 相同，typed 的 `equipment` 丟掉了原始位元組所以不夠用。

**交叉驗證**：拿 23 件任務物品的位元組去比原版十四名角色身上那十七格，
**一件都沒有中**。這是合理的——那是全新存檔，任務都還沒做。負面結果先做過
正對照才敢採信：同一批位元組用建築那一套 5-bit 名稱解碼器解得出
`Long Spear`、`Barbut Helm`、`Platemail`、`Greatsword`，位移是對的。

接線做完了：`roster.Slot` 多帶 `Progress` 與 `Carried`，`town.Candidate` 與
`town.Member` 跟著帶，`Session.enter` 進門時呼叫 `turnInQuests`，結果放進
`Session.TurnedIn`。**原版交付時不印任何訊息**，所以 remake 也不印，
只把結果記下來讓上層決定要不要說。

### 還沒解的

任務 10 的回報處（在 TOWN0，抽取器目前從 TOWN1 起）、
`0xB956`（戰鬥中逃走比的那一份，來自任務 payload 的 `+0x29`）與這裡的 `0x2E0`
是不是同一件東西。

## RE-110：接任務

輸入與工具同 RE-070。探針 `tools/ida_probe_koltown_quest_take.py` 與
`tools/ida_probe_koltown_quest_offer.py` 倒出 `sub_14564`（156 條）、
呼叫它的 `0x1242E` 前後文，以及放敘述與問句的兩支輔助函式。

RE-107 只讀到門檻那幾行（旗標要是 0、最終任務另外要求已回報數 ≥ 0x17）。
這一條把整段接取讀完。

### 入口是建築內的問話（`已證實`）

`sub_14564` 只有一個呼叫者 `0x1242E`，而它在 `0x12398`…`0x12466` 那段
**關鍵字比對**迴圈裡：玩家在建築內講的字與 `[0x1CF4 + 0x17 + 槽]` 的低六位比對，
比中的槽決定要放哪一段回應。槽 5 是特別的一格：

```
0x12414  槽 != 5 → 走一般回應（0x12442）
0x1241D  byte_2FC01 & 4 為零 → 走一般回應
0x1242E  call sub_14564
0x12436  回 0 → 跳回主迴圈（0x11E8E），不再放回應
         回非 0 → 走一般回應：sub_14234(0x580 + 槽×0x40, 0)
```

`byte_2FC01` 是建築 payload 的 `0x3D`，也就是 `icon_flags[1]`——**和收任務物品
用的是同一位**（RE-109 的 `0x11B5A`）。同一棟建築給任務也收任務物品，
資料側因此只要一個旗標。

### 旗標、除數與門檻（`已證實`）

```
0x1456D  編號 = byte_2FBFA & 0x7F                  ; 建築 payload 0x36 的低七位
0x14579  var_6 = 編號 / 4                          ; 旗標的第幾個 byte
0x14585  除數 = [0x7C + (編號 & 3)]                ; 四格表
0x14595  欄位 = ([0x1E2 + 群組×6 + var_6] / 除數) & 3
0x145BD  欄位 != 0 → 跳 0x146BA                    ; 已經接了、完成了或回報過了
0x145C6  byte_2FBFA > 0x7F（最終任務）：
             [0x1DD + word_2DF70] < 0x17 → 回 4    ; 擋下來
```

`[0x7C]` 那四個 byte 倒出來是 `01 04 10 40`——**1、4、16、64**，與 remake
`town.QuestDivisors` 逐格相同。原本那是從「一個 byte 塞四個 2-bit 欄位」推出來的，
現在有表可指。

### 給任務那一段（`已證實`）

```
0x145F5  sub_14234(0x100, 0)   ; 敘述第一段四行
         sub_14234(0x140, 1)   ; 第二段四行（旗標 1 表示不先清）
         sub_144C3             ; 圖示列縮成 SPACEBAR，等一個鍵
         sub_14234(0x180, 0)
         sub_14234(0x1C0, 1)
         sub_144C3
0x1463F  sub_1452D；sub_1A8FD(0x42, …)   ; 記錄 0x42：要接嗎
0x14654  sub_144EF → ax                  ; YES 回 0、NO 回 1
         ax != 0 → 記錄 0x71             ; 拒絕
         ax == 0 → 記錄 0x43             ; 接受
0x1468E      [0x1E2 + 群組×6 + var_6] |= 除數      ; 欄位 0 → 1（接了）
0x146AF  sub_144C3；回 0
```

**設旗標用的是 `or`，不是加**（`0x146AB`）：欄位本來就是 0（前面擋過了），
或上除數正好把它變成 1。

`sub_14234(位移, 旗標)` 是「放四行文字」：`word_349AC` 從 0 走到 0x40，每次 +0x10，
拿 `[0x1CF4 + 位移 + word_349AC]` 那十六個 byte 走 5-bit 解碼再畫，每行往下 8 個
像素。所以任務敘述佔建築 payload 的 **0x100…0x1FF**，四組各四行。
旗標為 0 時先清一次文字區（`sub_1452D`）。

`sub_144EF` 是那個問句的答案：清圖示列、放圖示 7 與 8（YES／NO）、等玩家選，
回傳「選中的圖號 − 7」。**0 是 YES**。

### 已經接過的兩條路（`已證實`）

```
0x146BA  欄位 == 1（接了）或 2（完成）→ 0x146CC：
             sub_14234(0x100, 0)／(0x140, 1)／sub_144C3／(0x180, 0)／(0x1C0, 1)
             回 0                                  ; 再講一次同一段敘述
0x1471C  欄位 == 3（回報過）→ 回 5
```

回傳值：0 是「這一槽處理完了」、4 是最終任務門檻不足、5 是已經回報過。
非 0 會讓呼叫端改放一般的關鍵字回應。

### remake 的落點

還沒實作。要動的是城鎮那一側的問話：`town.Session` 目前有 LISTEN 與 MOUTH
兩條，關鍵字槽的資料在 `assets/original-derived-data/town-keywords.json`，
但抽取器沒有輸出 payload `0x100…0x1FF` 的任務敘述。接上去要三件事：
抽取器補那四組文字、`Door` 補「給任務」那一位（與 `QuestSite` 同一個旗標）、
`Session` 在槽 5 命中時走 `TakeQuest`。

## RE-111：任務一覽畫面

輸入與工具同 RE-110。探針倒出 `sub_167D9`（99 條）與它畫每一格的 `sub_168F8`
（58 條）。呼叫者是 `0x161BD`，也就是角色資料頁那一層。

### 只列「回報過」的（`已證實`）

```
0x167E2  sub_1CBA9(0x64)；sub_1449C
0x167F3  var_8 = 角色記錄 + 0x1DD
群組 0…4（var_2）：
  0x1680A  [0x1DD + 群組] == 0 → 跳過這一組     ; 一件都沒回報就不畫
  0x1681C  sub_16239                            ; 版面
  0x16826  var_A = 角色記錄 + 0x1E2 + 6×群組
  byte 0…5（var_4）：
     var_C = [var_A + var_4]
     欄位 0…3（var_E）：
        編號 = 4×var_4 + var_E                  ; 0…23
        0x1686E  (var_C & 3) == 3 才畫           ; **只有回報過的**
        0x1687C  sub_168F8(編號, 群組,
                           1 + 5×(編號 % 8),     ; 左欄
                           0x3C + 0x23×(編號 / 8))  ; 上列
        var_C >>= 2
  0x168D4  sub_144C3                            ; 一組一頁，等一個鍵
0x168E6  sub_1CBA9(word_3B266)
```

### 一格長什麼樣（`已證實`）

`sub_168F8(編號, 群組, 左欄, 上列)`：

```
0x16901  sub_2D3FA(0x2D50, 0x17C4, 群組 + 1, 0x670 + 5×word_2DF64)
0x16925  word_3499E = 左欄；word_349A0 = 上列
0x16931  word_34A06 = 左欄 + 3；word_34A0E = 上列 + 0x15
0x16943  sub_1BA9D(左欄×8 − 3, 上列 − 2, 右欄×8, 下列, 0x0A)   ; 框
0x16971  sub_10F9C(編號, 0x2D50)                                ; 畫圖，圖號＝任務編號
```

四個全域與結局用的是同一組（RE-106）：左欄、上列、右欄、下列。
一格三欄寬（24 像素）、0x15 列高；欄距 5、列距 0x23。二十四個任務排成
**八欄三列**：`編號 % 8` 決定欄、`編號 / 8` 決定列。框的顏色是 0x0A。

### 入口與圖檔（`已證實`）

角色資料頁的圖示分派（`0x161C8`…`0x161ED`）比的是圖示碼：

| 碼 | 去哪 |
|---:|---|
| 6 | `sub_18D61` |
| 0x0F | 離開資料頁（`0x1616E`）|
| 0x10 | `sub_16986` |
| 0x12 | `sub_166CC` |
| **0x13** | **`sub_167D9`**（任務一覽）|

`sub_2D3FA(0x2D50, 0x17C4, 群組 + 1, 0x670 + 5×word_2DF64)` 組出來的是檔名：
`0x17C4` 是 `"awd%d%s"`，`%d` 是組別加一、`%s` 由顯示模式在
`"pics"`／`"pcga"`／`"herc"` 之間選（與 RE-098 的 `kol%s` 同一張表），
所以 EGA 下第 0 組是 **AWD1PICS**——RE-057 早就把那二十四張 24×21 的圖抽出來了，
內容是勳章、獎盃、盾牌與戒指。`sub_10F9C(編號, 0x2D50)` 就是共用的載入器。

### remake 的落點

`internal/town/questlist.go`：`BadgeAt` 算格子、`QuestBadges` 篩出回報過的、
`QuestGroups` 跳過沒東西的組；`Session.OpenQuestList` 掛在資料頁的第 19 個圖示上，
`internal/ui` 在資料頁之後蓋一層徽章。那一格圖示本身是條件出現的——
原版看 `0x1DD`…`0x1E1` 有沒有東西，remake 看 `Member.Progress`。
實跑收據 `docs/verification/player-path/quest-list`（觀察：原版名冊的角色一件都
沒回報過，所以存檔是工具造的）。

### 還沒解的

`sub_16239`（405 條）畫的版面——它是資料頁那一層的繪製，三個地方都呼叫
（`0x15ADD`、`0x166D5`、`0x1681C`），一覽畫面是先畫它再蓋徽章。

## RE-112：遭遇的四行敘述與騎走那一問

輸入與工具同 RE-070。這一輪讀的是既有的整份反組譯
`workplace/analysis/koltown/KOLTOWN-unpacked.EXE.asm`（`sub_2A437`、`sub_2A46E`、
`sub_2A4E5:0x2A667`…`0x2A70F`、`sub_1B94F`），另外用 `tools/read_dgroup_table.py`
確認兩個位址落在 BSS。

### `sub_2A437` 畫的是任務地點那個框（`已證實`）

```
sub_1BA9D(60h, 37h, 128h, 98h, 0Fh)   ; (96,55)–(296,152)
word_2DF14 = 0Dh                      ; 文字游標欄 13 → x = 104
word_2DF16 = 41h                      ;           列 65 → y = 65
```

**與任務地點那一頁是同一個框**（RE-079 的 `QuestBox`／`PromptBox`），行距 8 也相同。
`sub_2A4E5` 在三個地方呼叫它：印四行敘述之前、答完騎走之後（清掉重印結果那一句），
以及 `sub_2B0FF` 印戰利品清單之前。

### `sub_2A46E` 印的是四行敘述，不是怪物圖（`已證實`）

```
sub_2A46E(arg_0 = 怪物編號, arg_2 = 敘述索引)
    sub_2A437()
    base = 0BB26h
    if arg_0 == 0FFh: base = 2350h + (arg_2 << 6)
    for i = 0; i < 40h; i += 10h:
        sub_1B94F(base + i, 0)        ; 5-bit 打包文字 → 緩衝區 0x2D50
        word_2DF14 = 0Dh
        sub_1A8FD(0, 2D50h)
        word_2DF16 += 8
```

一格 16 byte、四格共 64 byte，走的是**城鎮對話那一種文字格**（`sub_1B94F` 的
mode 0，RE-064）：第一個 byte 是字數，字元從下一個 byte 起每 5 個 bit 一個。

`0xBB26` 就是**怪物記錄的 +0x1C0**：一筆記錄 512 byte，`sub_2A4E5:0x2A64D` 把它讀進
DGROUP `0xB966`（RE-078 已經記了名稱在 `0xB967`），所以 `0xB966 + 0x1C0 = 0xBB26`
正是記錄末端那 64 byte。

解出來是**遇到這一隻時印的四行敘述**。三十二隻全部解得出通順的英文，例如：

| 怪物 | 敘述 |
|---|---|
| MINOTAUR | `An extremely pungent / smell assaults your / nose.  Suddenly, you / hear a strange noise.` |
| SKELETON | `You approach the scene / of an ancient battle. / Bodies of the fallen / lie rotting in the sun.` |
| BINDERAK | `You notice the spiders / are awfully large in / this area.  Suddenly, a / form bolts towards you.` |

`tools/extract_monsters.py` 因此多一個 `encounter` 欄；正對照是**其餘每一個欄位
逐 byte 不變**，只多這一欄。

### 只有問得出「要不要騎走」時才看得到（`已證實`）

`0x2A667` 的閘門是 `word_2FA2C == 20` 就整段跳過——20 是「有人用走的」
（移動率 0 代入的值，RE-077）。**有人沒坐騎的隊伍連那四行敘述都看不到**，
畫面直接跳到滿版怪物圖。原版名冊裡的角色移動率全是 0，所以正常玩法目前到不了
這一頁（買坐騎的馬廄商品表還沒解）。

問句與兩個結果都是 KOLDATA 記錄：

| 記錄 | 文字 |
|---|---|
| 0xE3 | `@~H0DAttempt to ride away?`（開頭的 `@` 就是敘述與問句之間那一列空白）|
| 0xE4 | `~H0DRiding skillfully, you@leave the unknown@behind!` |
| 0xE5 | `You cannot ride away.` |

兩個結果都接 `sub_144C3`（等一個鍵），失敗那一句按完才真的開打。擲的是
`rand(100) > 5 × word_2FA2C`（`0x2A6BF`）。

### 0xFF 那一條是治療，不是任務怪（`已證實`）

記錄 0xE6 是 **`~H0DWill you be healed?`**。低位階隊伍才擲得到這一條
（`sub_2A337` 回的平均位階 < 0x0B，而且 `rand(100) < [0x133E + 位階 − 1]`），
答應之後把六名角色的 `+0x1B`（開場帶的傷）與 `+0x9F` 清零。敘述走的是同一支
`sub_2A46E`，但基底換成 `0x2350 + (敘述索引 << 6)`，索引用的是 `var_6 + 1`
（1、3、5）；`var_6 == 4` 那一次只印敘述、不問。

### remake 的落點

`internal/world` 的 `Prompt`（三種 `PromptKind`：任務地點、騎走、只等一個鍵）、
`Session.SetPrompt`／`DismissNotice`，`internal/battle` 的 `Monster.Encounter`，
`cmd/kol` 的 `OnTimePart`／`OnPromptAnswer`。實跑收據
`docs/verification/battle-rideaway/`（觀察：名冊的移動率是換過的）。

同一輪順手修掉一個一直都在的差異：**那一頁蓋著地圖時方向鍵還走得動**。原版那兩處
等的是 `sub_144EF`／`sub_144C3`，答完之前收不進任何輸入，所以 `Session.Walk`
現在也在 `Prompt != nil` 時直接回 false。

### 那六段敘述的來源（`已證實`，RE-128 那一輪解出）

DGROUP `0x2350` 在 BSS，而且**整份反組譯零個參照點**——xref 與 operand 兩種問法
都是零。零不是答案：換一個過濾器掃 `sub_1A4FE`（archive 載入器）的每一個呼叫點，
就看到 `sub_29004:0x2905E` 把 **`TOWN0` 的 payload 4** 載進 `byte_301A0`
（＝ DGROUP `0x22D0`），而 `0x2350` 正是它的 `+0x80`。

版面是六段 × 四行 × 16 byte，**每行的第 0 個 byte 是要解幾個 5-bit 值**，其餘
15 個 byte 是那些值。這是 5-bit 名稱的第二種用法：建築與商品那一種
（`packed_name`）是「高 nibble 是字數、字元從第 4 個 bit 起」，最多 15 個字；
這一種整個 byte 都是字數，一行最多 24 個。不照字數截斷，句尾就會拖出一串垃圾
字母——六段全部如此，而且看起來像「解對了只是有雜訊」。

六段解出來是成對的三組：遠處的煙與香味／走近看到誦經的僧侶、戰場與倒下的人／
披斗篷的療者走過來微笑、馬蹄聲與塵土／Brettle 騎兵隊呼嘯而過。原版先印偶數段
再問要不要騎走，沒騎走才印奇數段——第三組（第 4 段）只印敘述、不問
（`0x2A72B`），因為騎兵只是路過。

答應治療之後逐格掃六名角色，那一格有人就把傷勢（`+0x1B`）與飢餓（`+0x9F`）
設成零（`0x2A759`…`0x2A794`）。

### remake 的落點（治療那一條）

`tools/extract_wilderness_scenes.py` → `assets/original-derived-data/wilderness-scenes.json`；
`battle.LoadWildernessScenes`、`battle.AmbushHealer`／`HealerChance`／
`HealerNoAskScene`、`town.HealParty`、`world.PromptHealing`。實跑收據
`docs/verification/player-path/world-healer`：種子 23、full-chain 那六名角色
（平均位階 2），野外第 14 步擲到這一條，答應之後全隊傷勢歸零。

### 還沒解的

那六段敘述的繁體中文譯文還沒做——它們不在既有那三個文字庫裡。

## RE-113：撿那一手的問句與兩條分支

輸入與工具同 RE-070。讀的是既有的整份反組譯
`workplace/analysis/koltown/KOLTOWN-unpacked.EXE.asm` 的
`sub_1E3A8:0x202CC`…`0x2050E`（撿那一段）、`sub_2886C`（是不是任務要的那一件）與
`sub_2B0FF:0x2B1C4`（誰填那十六個 byte）。

### 掃十六格，隊員才問（`已證實`）

```
for var_2 = 0; var_2 < 0x10; var_2++:
    if [0x9D20 + 16 × var_2] == 0: continue          ; 空格
    if [0x2D9E + var_2] != 記錄[+0x20]: continue      ; 列不對
    if [0x2BAE + var_2] != 記錄[+0x1F]: continue      ; 欄不對
    if 記錄[+0x01] == 0:                              ; 隊員才問
        sub_1C1A4(); sub_1A8FD(0x111); sub_1C1BF()
        sub_1B100(5) 讀鍵：'n'/'N' → 跳過這一格（回迴圈）
                            'y'/'Y' → 往下撿
                            其他鍵 → 重讀
    撿：sub_22229(i) 非零 → 目標欄位 +0x20，否則 +0x30
        目標欄位已經有東西 → 印 0x112，這一手到此為止
        否則把 16 byte 搬過去，原格清空
        word_32382 == 0 而且 sub_2886C(目標欄位) 成立 → word_32382++、印 0x113
        [0x2BAE + var_2] = 0xFF；記錄[+0x25] = 0x15；跳出迴圈
```

**一手只撿得起一件**——搬完就跳出迴圈；答否才會繼續問同一格上的下一件。

問句那一筆是記錄 **0x111**（`You have found a|H.  Do you want to pick it up?`）：
它自己就是一句完整的話，而且由 `sub_1C1A4` 另起一段訊息，**前面不接動作者的名字**。
0x112 與 0x113 同理，兩筆的開頭本來就是 `|G`。

### `sub_2886C` 比的是 `0xB956`，不是 `0xB926`（`已證實`，更正 RE-103）

```
sub_2886C(位移):
    word_34968 == 0 → 回 0          ; 隨機遭遇沒有任務物品
    16 個 byte 逐一比 word_39A48[位移 + i] 與 [bx-46AAh]
    全部相同才回 1
```

`[bx-46AAh]` 是 DGROUP **`0xB956`**（`0x10000 − 0x46AA`）。RE-103 把它寫成 `0xB926`，
並且記著「那十六個 byte 由誰填還沒解」——**兩件事一起解決了**：位址算錯，而 `0xB956`
正是 RE-079 記的「任務 payload 複製過來的那一塊」。`sub_2B0FF:0x2B1C4` 就是那個複製：
來源是怪物／任務記錄的 **`+0x29`** 起十六個 byte（`0xB966 + 0x29`），目的地 `0xB956`。

### 開打時那一件會放到地上第 0 格（`已證實`）

`sub_1E3A8:0x1E68C` 在 `word_34968 != 0`（任務戰鬥）時把 `0xB956` 那十六個 byte
複製到 `[bx-62E0h]` = **`0x9D20`**，也就是戰場物品的第 0 格。所以任務要的那一件
**一開場就躺在戰場上**，玩家要走過去撿起來再跑到邊上——記錄 0x113
（`this is the quest item!  Run for the exit!`）與 RE-103 的逃走判定因此串成一條。

**remake 只做了一半**：那一件是什麼已經進 `quest-sites.json` 的 `quest_item` 欄，
`NewQuest` 也拿它填 `State.QuestItem`；**還沒放到戰場上**，因為那一格的座標
（`[0x2BAE]`／`[0x2D9E]` 的第 0 筆）由誰填還沒讀，所以任務戰鬥目前仍走
「全隊都到邊上」那一條。

### remake 的落點

`internal/battle` 的 `GroundUnder`／`TakeItem`／`askPickUp`／`AnswerPickUp`、
`PromptPickUp` 與 `ActResult.Plain`；`cmd/kol` 的 y／n 分支與不加名字那一條。
實跑收據 `docs/verification/battle-pickup/`（沒有換過輸入）。

### 一個實跑才看得見的洞

`Plan.Env`（`CommandEnv`）**從來沒有人填**，一直是零值，所以「撿」那一格在遊戲裡
從來沒有出現過——地上明明有東西也選不到，而單元測試各自傳自己的 `CommandEnv`，
一路都是綠的。補上 `State.CommandEnv(i)` 之後才走得到這一手。
**「呼叫端要填的欄位沒有人填」這一類洞，型別系統與單元測試都擋不住**，
只有把整條路走一遍才看得見。

### 那一件東西是什麼（`已證實`）

任務地點 payload 的 `+0x29` 起十六個 byte 就是那一件東西的記錄，版面與商店的商品
相同（RE-075）。二十四個地點各解出一個名字：

| 地點 | 東西 | 地點 | 東西 | 地點 | 東西 |
|---:|---|---:|---|---:|---|
| 0 | Gavel Of Oak | 8 | Flask Of Oil | 16 | Parth Flask |
| 1 | Village Flag | 9 | Silk Cloak | 17 | Ruby Choker |
| 2 | White Quill | 10 | Stone Mallet | 18 | Pirate Chest |
| 3 | Truth Sword | 11 | Blue Vial | 19 | Statuette |
| 4 | Shackles | 12 | Serpent Wand | 20 | Gold Bracer |
| 5 | Kelder Crown | 13 | Gold Chalice | 21 | Teddy Bear |
| 6 | Ship Wheel | 14 | Pirate Hat | 22 | Shade Ring |
| 7 | Coat Of Arms | 15 | Hidden Staff | 23 | Sheller Ward |

`tools/extract_quest_sites.py` 因此多一個 `quest_item` 欄，`NewQuest` 拿它填
`State.QuestItem`——任務戰鬥裡「帶著它站到邊上」那一條（RE-103）這才真的比得出東西。

站位表就在它前面（`+3` 起 12＋12＋6＋6 = 到 `+0x27` 為止），所以 **`+0x27`／`+0x28`
是緊接著的兩個 byte**。二十四個地點的值都落在 5…56，正好是戰場可走區
（4…0x3B）的範圍；`sub_2B0FF:0x2B1F0` 在 `byte_39826` 非零時把它們抄進
`byte_30C6E`／`byte_30A7E`，而後者在競技場那一支被設成 `0x80`——**與戰場物品那張
X 表的「不在場」哨兵相同**（`0x1E569`）。看起來就是那一件東西在戰場上的座標，
但那兩個全域**被誰讀還沒解**，所以資料裡原樣留成 `hint_bytes`，不當座標用。

### 順帶推翻：`[0x1370]` 不是「圖號」，是尺寸表（`已證實`）

SPEC-011 一直把遭遇圖列在「不授權」裡，理由寫的是「`[0x1370 + 怪物 × 2]` 取那一隻的
圖偏移，那張表還沒倒出來」。**那個說法從一開始就是錯的**——RE-010 早就把 `0x1370`
解成**尺寸表**（8-pixel 寬度單位與 scanline 高度，`sub_22EFC` 用 `2 × word_3B262`
取），`sub_2A975` 用的是同一張。畫的就是 `MONPICS[怪物編號]`，沒有中間那一層。

正對照：

```
tools/run_python_tool.sh tools/read_dgroup_table.py \
    --exe workplace/analysis/koltown/KOLTOWN-unpacked.EXE 0x1370:64 0x13B0:24
```

三十二筆 `(寬度單位 × 8, 高度)` 與 `assets/original-derived-png/ega/MONPICS/`
的 PNG 尺寸**逐筆相同**（8×47 → 64×47、5×41 → 40×41、…、11×64 → 88×64）；
`0x13B0` 那二十四個 byte 與 `battle.MonsterSpots` 也逐 byte 相同。

**教訓**：不授權清單上的理由也會過期，而且過期的方式不是「後來解出來了」，
是「當初就抄錯了隔壁那條 RE 的結論」。**清單上的每一條都要指得出證據，
指不出就是還沒查，不是還沒解。**

### 勘誤：那兩個全域不是「只有寫沒有讀」（RE-128 那一輪）

先前記著「`byte_30C6E`／`byte_30A7E` 在 KOLTOWN 裡只有寫沒有讀，靜態 grep 到此
為止」。**那是「查詢回空」的第四種形狀：過濾器有洞。** xref 只看得到絕對定址的
存取，而那兩個是**陣列的第 0 格**——其餘各格走 `[bx + 2BAEh]` 這種相對定址，
一個 xref 都不會產生。改用 DGROUP offset 的字面值掃 operand 文字，兩個陣列
各有五到七個命中，其中就有讀的：

| 位址 | 誰 | 做什麼 |
|---|---|---|
| `0x2BAE + i` | — | 第 i 件戰場物品的**欄** |
| `0x2D9E + i` | — | 第 i 件戰場物品的**列** |
| `0x201F5`／`0x2020D` | `sub_1E3A8` | 丟東西：抄行動者的 `+0x1F`／`+0x20` |
| `0x202F8`…`0x20329` | `sub_1E3A8` | 撿東西：比對行動者站的那一格 |
| `0x226C5`／`0x226D9` | `sub_223C0` | **讀**：掃全部物品，欄與列都對上才把那一格的地圖磚換成 `0x27` |
| `0x26A47`／`0x26A5E` | `sub_269BA` | 寫 |

`byte_39826` 也解了：它是 DGROUP `0xB956`，就是**任務要的那件東西那十六個 byte
的第 0 格**（RE-113 自己解出來的那一塊）。`sub_2B0FF:0x2B1E2` 看它非零才把第 0 件
戰場物品的座標設成 `byte_3985D`／`byte_3985E`——也就是「這一場有任務物品才把它
放上場」。

### 任務物品放在戰場哪一格（`已證實`）

`sub_2B0FF(arg_0)` 開頭就把 `arg_0` 拆成 `arg_0 / 4` 與 `arg_0 & 3`，配上
`6 × word_2DF70 + 0x1E2`（角色記錄的任務旗標）——**`arg_0` 是任務地點編號 0…23**，
不是怪物編號。所以 `0x2B193` 載的 `TOWN0` payload `arg_0 + 0x25` 就是**那個任務
地點的記錄**，remake 早就在抽它（`extract_quest_sites.py`）。

那兩個 byte 因此是：

| 記錄位移 | 抄到 | 意思 |
|---|---|---|
| `+0x27` | `byte_30C6E` ＝ `[0x2D9E + 0]` | 任務物品的**列** |
| `+0x28` | `byte_30A7E` ＝ `[0x2BAE + 0]` | 任務物品的**欄** |

條件是 `byte_39826`（＝ `0xB956`，任務物品那十六個 byte 的第 0 格）非零——
「這一場有那件東西才把它放上場」。戰場是 64 × 64，二十四個地點的值全部落在
0…63 之內。

remake 的落點：`extract_quest_sites.py` 的 `quest_item` 改成走 `good()`（記錄的
版面與商店的商品相同，撿起來要拿它去打），加一個 `spot`；`battle.QuestItem` 內嵌
`Item` 並帶 `Spot`；`NewQuest` 把它放進 `Ground[0]`。

### 還沒解的

`sub_22229`（決定搬到 `+0x20` 還是 `+0x30`）的判準。

## RE-114：打字那一格的完整版面——欄位、字型與閃爍的橫槓

輸入與工具同 RE-070。讀的是既有的整份反組譯
`workplace/analysis/koltown/KOLTOWN-unpacked.EXE.asm` 的
`sub_1B5C8`（文字欄本體）、`sub_1B100`（等鍵，含游標的反相計時）、
`sub_1C2DA` → `sub_1C311` → `sub_1CE04`（EGA 畫一個字元）與
`sub_1CA6E` → `sub_1D01D`（EGA 畫游標）。原版收據
`docs/verification/character-ui/town-mouth-run1`（新增情境 `town-mouth`），
對拍計畫 `docs/verification/remake-parity/plan-town-mouth.json`。
證據等級 `已證實`（版面逐像素對上原版畫面）。

RE-076 讀的是訓練那一格的用法。這一節把同一支函式的**版面**補齊，
四個呼叫點共用同一個緩衝區 DGROUP `0x2E3A`：

| 呼叫點 | 用途 | 欄位起點 | 長度 | 收數字 |
|---|---|---|---|---|
| `0x1223B` | MOUTH 問話 | `word_2DF14 = 0x0D` | 0x17 | 否 |
| `0x1353E` | 賭場的金額 | 沿用前一句 | 0x0C | 否 |
| `0x13BEE` | 訓練要幾點技能 | 沿用前一句 | 2 | **是** |
| `0x17C9C` | 有框的那一格 | `0x0C`／列 `0x5B`，反白 `word_2DF1C = 0xFF` | 0x0C | 否 |

### `sub_1B5C8(緩衝區, 上限)`（`已證實`）

```
word_2DF1A = 0x0F                       ; 四個平面一起寫 → 顏色 15
loop:
  c = sub_1B100(1)                      ; 模式 1：等鍵，同時閃游標
  收 'a'…'z'、'A'…'Z'、' '；word_2DF58 非零才收 '0'…'9'
  收到就 sub_1C2DA(c)、buf[n++] = c；n 等於上限時把 c 換成 0x0D
  c == 8（退格）或 0x4B00（左方向鍵）而且 n != 0：
      sub_1C2DA(' ')       ; 蓋掉筆尖那一格的橫槓，欄位 +1
      n--; word_2DF14 -= 2 ; 退兩格
      sub_1C2DA(' ')       ; 蓋掉剛才那個字元，欄位 +1
      word_2DF14--         ; 淨效果：欄位往回一格
  word_2DF20（ESC 按下）非零，或 c == 0x0D 才離開
buf[n] = 0
sub_1C2DA(' ')                          ; 收工前把筆尖那一格的橫槓蓋掉
```

**ESC 不是「取消輸入」而是「取消整件事」**：`sub_1B100` 進來先把 `word_2DF20` 清零，
讀到 0x1B 就設 1，四個呼叫端回來第一件事都是看它。緩衝區裡打到一半的字仍然留著。

### 字元怎麼畫（`已證實`）

`sub_1CE04`（EGA，`word_2DF1E == 0x0D`）：

```
sub_1C40D(行 × 8, 列, 行 × 8 + 8, 列 + 8)      ; 先把 8×8 那一格清掉
di = 列 × 0x28 + 行                            ; 一列 40 個 byte
word_2DF18 == 0 → si = 0x252E + 0x2E8 + (c − 32) × 6，畫 6 條掃描線（小字）
word_2DF18 != 0 → si = 0x252E + (c − 32) × 8，畫 8 條（大字）
每條先 out 3C4h（map mask ← word_2DF1A），再 xor word_2DF1C（反白遮罩）
畫完 word_2DF14++
```

**欄位是 byte 不是像素**：`word_2DF14` 一格等於 8 個像素，`word_2DF16` 才是掃描線。
所以 MOUTH 的 `word_2DF14 = 0x0D` 就是畫面的 x = 104。

### 游標是一條線，不是字模（`已證實`）

`sub_1B100` 的模式 1 每一輪 `sub_1A8DF(1)` 等一個 BIOS timer tick，
計數器從 10 遞減，歸零就把參數在 `0x00`／`0xFF` 之間反相並重設成 5。
換算是 **5/18.2 ≈ 0.27 秒翻一次**，一個亮暗週期約 0.55 秒。

`sub_1D01D`（EGA）把那個 byte 直接寫進：

```
A000:((word_2DF16 + 5 + 2 × word_2DF18) × 0x28 + word_2DF14)
```

map mask 先設成 `0x0F`，所以亮的時候是顏色 15、暗的時候是 0。
一個 byte 就是**筆尖那一格底下 8 px 寬、1 px 高的一條橫槓**。
`+ 2 × word_2DF18` 是字型的高度差：小字 6 條掃描線，橫槓在第 5 條；
大字 8 條，橫槓在第 7 條——兩種字型的橫槓都貼在字模格的最後一條。

### 版面在畫面上量到的值（`已證實`）

原版 `town-mouth-run1` 的畫格（旅店 Halfway House，訊息 18 之後）：

| 量到的 | 值 |
|---|---|
| 第 0 格的左緣 | x = 104 ＝ `0x0D × 8` |
| 每格步進 | 8 px |
| 字模所在的掃描線 | y = 120…124（小字，第 6 條是空的）|
| 橫槓 | y = 125，x = 104 + 8i，寬 8、高 1 |

畫格 058（空）與 062（打了兩個字元）橫槓是亮的，059／063／065 是暗的——
**同一條腳本跑出來的畫格會落在不同相位**，所以對拍只能挑亮的那幾張，
拿暗的去比會差出正好 8 個像素。

退格是完全可逆的：畫格 065 →（退格）063 →（再打一次）065，
三張的 SHA-256 兩兩相同，畫面連一個 byte 都沒有殘留。

### 圖示列在打字期間不收（`已證實`）

按下 MOUTH 前後（畫格 056 → 058）的差異外接矩形是 `(104, 86, 191, 40)`——
只有對話框那 40 條掃描線變了，**底下那排圖示與白框原樣留著**，白框還停在 MOUTH。
鍵盤這時整段被 `sub_1B5C8` 佔住，所以圖示看得見、按不動。

remake 原本在 `StartAsk` 把圖示列收掉，這一輪改成不動它。對拍
（`plan-town-mouth.json`）兩對都只差原版自己畫的滑鼠游標那一塊。

## RE-115：清單元件 `sub_1AAE8` 的參數與協定

輸入與工具同 RE-070。讀的是既有的整份反組譯
`workplace/analysis/koltown/KOLTOWN-unpacked.EXE.asm` 的 `sub_1AAE8`（清單本體）、
`sub_1B033`（重畫一列）、`sub_1BA9D`（框）、`sub_11703`／`sub_11722`（圖示列），
以及 `sub_289EE:0x28C21`／`0x28DCC`（戰利品與領取者兩張清單）。
證據等級 `已證實`（整支函式讀得完，招募與商店兩處的既有對拍與這裡算出來的座標一致）。

RE-072、RE-075 與 RE-076 都提過這一支，但只記了呼叫參數的值。這一節解出語意。

正對照是招募與商店那兩張已經對拍過的清單：它們的呼叫是
`sub_1AAE8(1, 0x0D, 0x56, 8, n, 緩衝區, 0x18)`，照這一節的語意算出來是
x = 0x0D × 8 = 104、y = 0x56 = 86、寬 24 欄、一次 8 列、捲動箭頭在第
`0x0D + 24 − 1 = 36` 欄；remake 的 `DialogBox`（`TextX: 104, TextY: 86, Cells: 24`）、
`ListRows = 8` 與 `ListColumn = 23`（相對欄，104 + 23 × 8 = 288 = 36 × 8）逐項相同，
而那兩張清單的對拍是零像素差。

### 參數（`已證實`）

```
sub_1AAE8(旗標, 行, 列, 可見列數, 總筆數, 緩衝區, 寬度)
```

| 參數 | 語意 |
|---|---|
| 旗標 | bit1 決定捲動時清除區的寬度：設了是 12 欄，沒設是 16 欄 |
| 行 | 第一列的左緣，單位是 byte 欄（× 8 才是像素）|
| 列 | 第一列的上緣，單位是掃描線 |
| 可見列數 | 一次顯示幾列；**等於總筆數就不畫捲動箭頭** |
| 總筆數 | 緩衝區裡有幾列 |
| 緩衝區 | 以 `@`／`0x0D`／`0` 分列的字串 |
| 寬度 | 欄數。捲動箭頭畫在第 `行 + 寬度 − 1` 欄；滑鼠命中的清單本體是 `0 … 寬度 − 2` |

行距不是參數，是那一支自己算的 **`6 + 2 × word_2DF18`**——小字 6、大字 8，
與 RE-114 的字型高度同一個開關。

### 繪製與顏色（`已證實`）

```
word_2DF22（有滑鼠）而且 可見列數 != 總筆數：
    顏色 4（紅），第 (行 + 寬度 − 1) 欄畫碼位 0x5E（上）與 0x5F（下）
顏色 3（青），從 (行, 列) 逐字印：
    '@'／0x0D／0    → 換列，並把下一列在緩衝區的起點記進 [0x668A + 列 × 2]
    '~' ＋ 一個字母 ＋ 兩位十六進位 → 跳到那一欄（只設欄，不設列）
    其餘           → sub_1C2DA 印出來
超過可見列數之後只掃換行符，不畫
```

**選中那一列是換文字顏色，不是框起來也不是反白底**：`sub_1B033(顏色, 列, 緩衝區)`
從 `[0x668A + 列 × 2]` 取起點把整列重畫一次，選中傳 `0x0F`、離開時傳 `3` 還原。
畫字元本來就會先清掉那 8×8 格（RE-114 的 `sub_1CE04`），所以重畫等於換色。

### 互動（`已證實`）

每一輪 `sub_1B100(4)` 等鍵。回 `0xFF` 是滑鼠事件：

```
欄 = 滑鼠x / 16 − 行            ; 滑鼠是 640 座標系，畫面是 320
列 = (滑鼠y − 列起點) / 行距
點在右邊那兩欄（寬度 − 2 … 寬度）：
    列 <= 2            → 反白跳到第 0 列，當成按了 0x4800（上）
    可見列數 − 2 … 可見列數 → 反白跳到最後一列，當成按了 0x5000（下）
點在清單本體（0 … 寬度 − 2，0 … 可見列數）：
    點在已反白那列 → 當成按了 Return
    否則           → 反白移到那一列
```

鍵盤：上下方向鍵移反白，**撞到邊界才捲動**——捲動時用
`sub_1B779` 把 `(行 × 8, 列起點)` 到 `((行 + 清除寬) × 8, 可見列數 × 行距 + 列起點)`
整塊填成 0，再逐列重畫。`,`／`<` 與 `.`／`>` 移的是**圖示列的白框**（`word_2DF3A`，
繞圈），Return 或 ESC 離開。

### 回傳值（`已證實`）

```
([0x2DAE + word_2DF3A] << 8) | (捲動位移 + 反白列)
```

高 byte 是**白框停在哪一格的圖示編號**（`0x2DAE` 是圖示列的表，`sub_11703` 一格一格
append，`word_2DF3C` 是格數）；低 byte 是**絕對列號**，已經把捲動位移加進去了。
呼叫端比的是高 byte 等於 `0x0F`（U-TURN）就當取消，另外還要看 `word_2DF20`（ESC）。

### 戰利品那兩張清單（`已證實`）

`sub_289EE` 的兩處呼叫參數完全相同：

```
word_2DF18 = 1                              ; 換大字，行距因此是 8
掃 0x9D20 的十六格，非空的把格號記進 [0x9E28 + n++]
n == 0 → 結束
sub_1BA9D(4, 7, 0x80, 0x98, 0x0F)           ; 框 (4,7)–(128,152)
sub_1A8FD(0x181 或 0x182)                   ; "~H02~V09Items Found:"／"…Characters:"
逐格用 sub_1B94F 展開成名字寫進 0x2E3A，每列以 0x0D 結尾，最後補 0
sub_1449C(); sub_11703(7); sub_11703(0x0F); sub_11722(1)   ; 圖示列＝YES ＋ U-TURN
sub_1AAE8(1, 1, 0x13, n, n, 0x2E3A, 0x0D)
```

所以清單在**行 1（x = 8）、列 0x13、寬 13 欄、一次 n 列**，而且因為可見列數等於
總筆數，**永遠不畫捲動箭頭**——最多十六件，十六列 × 8 剛好放得進框裡。
緩衝區用的是 `0x2E3A`，與打字那一格（RE-114）同一塊。

### remake 的落點

`battle.SpoilList` 原本猜的是 `Col: 2, Row: 0x11`，改成 `Col: 1, Row: 0x13` 並補上
`Cells: 13`；選中那一列原本畫一個白框，改成與招募、商店同一套換色（選中白、
其餘青）——那兩張清單本來就走同一支元件。

底下那一條圖示列也照著接上了：`sub_1449C()` 先把整條清成 `sub_1103F(2)` 的底圖
（`(1, 0xA4)–(0x26, 0xC4)`，也就是 x = 8…304、y = 164…196），再放 YES 與 U-TURN
兩格、白框在第 0 格。**那一塊與執行段那張卷軸是同一塊**（`MessageBox` 是
(8, 0xA4) 296×32），所以報完獎勵的那幾句在清單出現的同時就被蓋掉了。
`,`／`<` 與 `.`／`>` 移白框，Return 時白框停在 U-TURN 就是取消。

原版收據裡沒有戰利品畫面（要打贏一場而且擲中兩成的掉落），所以這一段全部
只有靜態證據，`battle-spoils` 的 `not_claimed` 照實寫。

## RE-116：手上空著的怪物會先去撿一件

輸入與工具同 RE-070。讀的是既有的整份反組譯
`workplace/analysis/koltown/KOLTOWN-unpacked.EXE.asm` 的 `sub_2374C:0x23BC2`…`0x23C1A`
（決策樹那一條）、`sub_22278`／`sub_22296`（`word_39A48` 指到哪一份記錄）與
`sub_1E3A8:0x203E0`（撿完之後清 `+0x2B`）。證據等級 `已證實`。

### 兩份記錄，別搞混（`已證實`）

`word_39A48` 是「這一名的本體記錄」，隊員與怪物指到不同的地方：

```
sub_22278(i) : word_39A48 = DGROUP + 0xBB88 + 0x300 × i        ; 角色記錄，768 byte
sub_22296(i) : word_39A48 = DGROUP + 0xCD92 + ((i − 6) << 7)   ; 怪物記錄，128 byte
```

**參戰者記錄是另一份**：`0x6712 + 0x32 × i`，一筆 50 byte，RE-081 的欄位表講的是它。
RE-081 把這一條寫成「怪物記錄 [+0x20] 為零」，其實 `+0x20` 讀的是 `word_39A48`
那一份，`+0x2B` 才是參戰者記錄——**兩個偏移分屬兩份記錄**。

### 那一條（`已證實`）

```
al = [word_39A48 + 0x20]                ; 怪物記錄手上那一格（16 byte 的物品記錄）
al != 0 → 反制掃描那一段（0x23C1A）
al == 0：
    [參戰者 + 0x2B] != 0 → 清成 0，跳 0x240B9（找方向移動）
    否則                 → word_30916 = 2、word_30A78 = 0、word_31122 = 0x26
```

怪物記錄的 `+0x20` 是**手上那件武器**（`tools/extract_monsters.py` 的
`WEAPON_OFFSET`，一格 16 byte；`+0x30`／`+0x40`／`+0x50` 是三件護甲、`+0x60` 是盾牌）。
物品記錄第一個 byte 是 0 就是空的——與地面那十六格的空格判斷同一條規則（RE-113）。
所以這一條是：**手上沒有武器的怪物，這一回合去撿地上的東西**。

指令碼 `0x26` 就是撿（RE-113 的那一支），攻擊選項 0、防禦選項 2。

### `+0x2B` 那一條走不到（`已證實`）

`[參戰者 + 0x2B]` 在整份反組譯裡只有兩個寫入點，**兩個都寫 0**：
`0x23BF0`（就是這一條自己）與 `0x203E0`（撿那一手把東西放進手上那一格時）。
沒有任何地方把它設成非零，所以「沒有武器就改成移動」那一條分支在遊戲裡永遠不成立。

這與 RE-113 的 `byte_30C6E`／`byte_30A7E`（只有寫沒有讀）是同一類：**原版留著
寫得出來但觸發不了的分支**。remake 照著實作，理由記在這裡，測試也釘住形狀。

### 整條分支在原版資料下也走不到（`已證實`）

再往外一層看：`assets/original-derived-data/monsters.json` 的**三十二隻怪全部都有
武器**（`weapon` 沒有一筆是 `null`，也就是記錄 +0x20 那十六個 byte 沒有一筆全零）。
所以「手上那一格空著」在原版資料下從來不成立——除非戰鬥中把武器丟掉，而敵人 AI
不會選丟那一手（指令碼 0x15 只在玩家的指令列上）。

**這也是這一條不影響任何既有收據的原因**：長路徑打的是原版名冊裡的怪，
`Unarmed` 一路都是 false。

### remake 的落點

`Actor` 加 `Unarmed`（怪物記錄 +0x20 那格空著）與 `PickedUp`（參戰者 +0x2B）；
`PlanEnemy` 在撤退之後、反制掃描之前插這一條；`TakeItem` 對敵人那一側把
`Unarmed` 清掉並把 `PickedUp` 歸零，對應原版 `word_39A4E = 0x20`（放進手上那一格）
加上 `[+0x2B] = 0`。

武器的數字**跟著換**：`GroundItem` 帶著那一件的 `Weapon`，`DropItem` 丟出去時
存進去、`TakeItem` 撿起來時搬進 `Actor.Weapon`，掉落物則由 `SpoilItem` 內嵌的
`Item` 換算（`CombatWeapon`）。原版本來就是整筆 16 byte 搬進 `+0x20`／`+0x30`，
傷害骰、負重與種類都在那十六個 byte 裡（RE-113）。

**先前只留名字**：撿到什麼都照原本手上那件的數字打，而隊員那一側（`TakeItem`
的 `m != nil` 分支）也有同一個洞——兩邊一起修掉。

## RE-117：移動段怎麼挑方向，以及繞不出去的三條路

輸入與工具同 RE-070。讀的是既有的整份反組譯
`workplace/analysis/koltown/KOLTOWN-unpacked.EXE.asm` 的 `sub_2374C` 的
`0x238E8`…`0x2399C`（沒有目標的繞法）、`0x23F56`…`0x240B6`（有目標的繞法）、
`0x2396E`…`0x23994`（繞不出去）與 `0x23CD6`（`word_34A08` 在攻擊式那裡的用途），
以及 `sub_24E2B`（地形位元圖）。證據等級 `已證實`。

RE-081 把移動段記成「朝目標走一步」，那只是第一步；被擋住之後還有三層退路。

### 有目標時試三個方向（`已證實`）

```
0x23F56  方向 = [0x10D8 + (下一格Y − Y + 1) + 4 × (下一格X − X + 1)]   ; 往目標走一步
         sub_24BB6(0, 方向, 0x18) == 0 且 sub_24E2B(0, 方向) == 0 → 走（0x2399C）
0x24021  方向 − 1（−1 繞成 7）同樣兩個檢查 → 走
0x2406A  方向 + 1（8 繞成 0）同樣兩個檢查 → 走
0x240B9  三個都不通 → 退回「沒有目標」那一條
```

`sub_24E2B(kind, dir)` 是**地形能不能走**：用方向表 `[0x0FD8 + kind × 2]`／
`[0x0FE6 + kind × 2]` 取那一格的座標，讀出磚號之後查位元圖
`[0x0FC8 + 磚 ÷ 8] & [0x1312 + 磚 mod 8]`——與 RE-081 記的走路位元圖同一張。
`sub_24BB6(0, dir, 0x18)` 是那一格有沒有人。

### 沒有目標就從隨機方向繞一圈（`已證實`）

```
0x238E8  var_4 = var_6 = rand(8) − 1              ; **隨機起點**
0x23903  三個檢查（sub_24E2B、sub_24BB6 遮罩 0x10、sub_24EF9）都過 → 走
0x2394F  var_4 = (var_4 + 1) mod 8；回到起點就是繞完一圈
```

**起點是隨機的**，不是固定從方向 0 開始。remake 先前的 `stepToward(i, -1)` 是從 0
掃起——那個簡化讓「目標正好在正上方」的測試剛好會過，換一個相對位置就不成立。

### 繞不出去的三條路（`已證實`）

```
0x2396E  傷勢 < word_322F8（撤退門檻）→ 跳 0x23CD6，改成原地揮武器
         否則 rand(3) == 1        → 跳 0x238C1，回撤退段（指令碼 5，記 +0x29 = 1）
         否則                     → word_34A08 加一，跳回 0x23BC2 重跑決策樹
```

**沒有重試上限**：原版靠那 1/3 的擲骰跳出去，期望三次。remake 加了一道上限
（`EnemyStuckRetries`），到頂就出指令碼 0（什麼都不做，執行段印記錄 0x117）。

### `word_34A08` 的用途（`已證實`）

`0x23CD6` 的貼近打那一段開頭就比它：

```
word_31122 = 0x21
word_34A08 == 0 → 式 = sub_2578F() + 2（超過 0x0A 退回 1）
否則            → 式 = 1
```

所以「這一次規劃裡被困住過」的怪物**不再抽攻擊式，固定用第 1 式**。
`sub_2374C` 開頭把它歸零，所以它是**一次規劃之內**的計數，不跨回合。

### remake 的落點：**已接上**（2026-09-05）

`Actor` 加 `Stuck`（`word_34A08`）、決策樹從「手上有沒有武器」那個分岔起抽成
可重入的 `planTactics`、`stepToward` 走三個方向與隨機起點、`enemyStuck` 走三條
退路、`enemyStrike` 在 `Stuck` 非零時不抽式。攻擊與射擊的朝向另外抽成
`facingToward`——那一條要的是「朝哪一格」，不是「一步走得到哪一格」，
原本共用 `stepToward` 會在八格都站不下時拿到 -1。

它**改變戰況**——敵人多走一步、少印一則訊息，後面的按鍵就全部錯位——三條長路徑
的固定按鍵序列因此整條作廢。重生的辦法是三支新工具：`tools/run_driver.sh`
（把 driver 整段跑在**同一個容器**裡，省掉每輪三秒的容器啟動；arena 第一場
從 50 分鐘掉到 88 秒）、`tools/regen_long_path.py`（照舊軌跡把路徑切成交錯的
戰鬥段與非戰鬥段，戰鬥段交給 driver 現場打完，其餘照抄）與
`tools/remap_receipt_steps.py`（拿里程碑自己的條件到新軌跡依序找第一個符合的步）。
`arena` 1770 → 2393 個 token、`full-chain` 938 → 957、`full-chain-ending`
1003 → 1572，三條都重新驗過。

重生時踩到的兩個坑，兩個都會產生「自洽但錯」的結果：

- **非戰鬥段的開頭那一個 token 不能抄**。它是把上一場戰鬥推出去的那一下，
  而 driver 已經自己按到「回野外」才停；在野外再按一次 SPACE，野外的 token 表
  沒有這個字，整條腳本就死在那裡。
- **里程碑的條件太弱會對到錯的步**。`full-chain` 的「回到世界地圖」原本只寫
  `world.x`／`world.y`，而那兩個值在戰場裡也沒變，於是對到還在播戰後獎勵的
  前一步。改成寫 `"battle": null`——`verify_full_path.py` 與
  `remap_receipt_steps.py` 都把 null 讀成「這一步沒有這一段」，
  用「有沒有退出戰場」當條件，比拿沒在變的座標可靠。

**順帶抓到一個測試的洞**（這一項留下了）：`TestEnemyClosesInThenAttacks` 原本用
`&Field{Tiles: make(...)}`，而磚 0 雖然走得過去卻**擋視線**（`sightBits[0]` 是
0xFF），所以那一場敵人根本看不見目標，走的是「沒有目標」那一條——固定從方向 0
掃起時剛好朝著目標，測試才過。**它驗的不是它以為在驗的東西。**換成隨機起點
就露餡了；地形改用 `NewField()`，這個修正與行為無關，所以留著。

## RE-118：反制掃描那個篩選遮罩要的 `+0x05` 恆為零

輸入與工具同 RE-070。讀的是 `sub_21E0B`（開打前掃穿戴欄）、`sub_21FCD`（依裝備
設四個旗標）與 `sub_22376`（取位元欄位），正對照是
`assets/original-derived-data/items.json` 與 `character-roster.json`。
證據等級 `已證實`。

RE-081 把反制掃描的篩選遮罩 0x10 記成「要的 `+0x05` 還沒解，這一版沒有任何地方
設它，條件恆真」。追下去發現**原版也是恆真**——那一格在原版資料下永遠是 0。

### 誰設那四格（`已證實`）

```
sub_22376(值, 高位元, 位元數) = (值 >> (高位元 + 1 − 位元數)) & ~(0xFFFF << 位元數)
sub_21FCD(i, kind)：
    kind == 0 → [+0x04] = 1；[+0x03] 為 0 就設成 1
    kind == 1 → [+0x05] = 1
    kind == 2 → [+0x06] = 1
    kind == 3 → [+0x03] = 2
```

`sub_21E0B` 對角色記錄的**四格穿戴欄** `0x130`／`0x150`／`0x170`／`0x180` 各做一次：
那一格的種類 byte（格內 `+0x0D`）大於 0x7F 才算有東西，
`kind = sub_22376(種類, 1, 2)` ＝ **種類 byte 的最低兩個位元**。

穿戴欄的版面是「部位 0…8 在 `0x100 + 16 × 部位`，部位 9（手上那件）在 `0x30`」
（`tools/extract_character_roster.py`），所以那四格是**部位 3、5、7、8**——
原版名冊裡放的是斗篷、靴、頸飾，第 8 格沒有人裝。

### 為什麼恆為零（`已證實`）

`ITEM.LST` 六十一筆裡，`position` 落在 3／5／7／8 的只有三件：
Fur Boots、Fur Cape、Leather Cape，**種類 byte 都是 0**，最低兩位元因此是 0
→ `kind = 0` → 設的是 `+0x04` 與 `+0x03`，不是 `+0x05`。
原版名冊十六槽裡那四格的東西（斗篷、靴、Black Choker）種類 byte 同樣是 0。

`kind = 1` 的物品確實存在（種類 byte 89、93、117、181，最低兩位元是 1），
但它們**全部是武器**（`position` 9），而武器放在 `+0x30`，不在 `sub_21E0B`
掃的那四格裡。

**所以 `+0x05` 沒有任何路徑可以變成 1**，反制掃描那個 0x10 的篩選條件在原版
恆真。remake 的行為與原版相同，這一項不是缺口。

**教訓**：「這一版沒有設它，所以條件恆真」這種說法要往前多走一步——**原版有沒有
設它**是另一個問題，而答案可能是「也沒有」。把它掛在待辦上等於替原版發明了一個
它沒有的功能。

## RE-119：馬廄賣什麼、多少錢

輸入與工具同 RE-070。讀的是 `sub_11A93` 的 `0x1290B`（TRADE 分岔）、
`0x1291F`…`0x12A11`（四匹的清單）與 `0x12A14`…`0x12B94`（明細與折抵）。
抽取器 `tools/extract_town_buildings.py`。證據等級 `已證實`。

RE-075 讀出「馬廄的表一筆 0x80 byte，名稱在 +0x70」，但沒往下讀欄位。

### 分岔（`已證實`）

TRADE 按下去先看建築旗標 `payload[0x3C]` 的 **bit5**：有就是馬廄
（`0x1291F`），沒有走一般商品清單（`0x12D17`）。八座城裡有五間馬廄。

### 清單（`已證實`）

```
for 位移 = 0x100; 位移 < 0x300; 位移 += 0x80:        ; 固定四筆
    sub_1B94F(payload + 位移 + 0x70, 1)             ; 名稱，5-bit mode 1
    抄進 0x2E3A，補 0x0D
sub_1449C(); sub_11703(7); sub_11703(0x0F); sub_11722(1)   ; 圖示列 YES ＋ U-TURN
sub_1AAE8(1, 0x0D, 0x56, 4, 4, 0x2E3A, 0x18)               ; 與一般商店同一格版面
```

**永遠是四筆**——迴圈的界限寫死在 `0x300`，不看第一個 byte 是不是 0（RE-115 的
清單元件因此也永遠不畫捲動箭頭：可見列數等於總筆數）。

### 那一筆裡的欄位（`已證實`）

| 位移 | 內容 | 出處 |
|---|---|---|
| `+0x00` | `STEEDPIC` 的圖號 | `0x12A47` 傳給 `sub_1A4FE` 畫圖 |
| `+0x70` | 名稱，5-bit mode 1 | `0x12A86` |
| `+0x78`／`+0x79` | 價錢，大端 16 位元 | `0x12B1C`…`0x12B3E` |

五間馬廄的表**完全相同**：

| 圖號 | 名稱 | 價錢 |
|---:|---|---:|
| 0 | Draft Horse | 200 |
| 1 | Lgt Warhorse | 400 |
| 2 | Med Warhorse | 800 |
| 3 | Hvy Warhorse | 1600 |

**價錢是乾淨的倍增數列**，這本身就是欄位解對了的正對照——`+0x78`／`+0x79` 若
取反或錯位，讀出來會是 0xC800、0x9001 那種散亂的值。

### 折抵（`已證實`）

明細那一頁印記錄 0xCD 之後算價錢：

```
價錢 = [payload + 位移 + 0x78] << 8 | [+0x79]      ; 32 位元
折抵 = ([角色 +0x1B8] << 8 | [角色 +0x1B9]) / 2
價錢 − 折抵 <= 0 → 價錢 = 50（0x32）
否則             → 價錢 −= 折抵
```

折抵讀的 `[角色 +0x1B8]`／`[+0x1B9]` **就是身上那一匹的價錢**——見下一節：
坐騎記在 `+0x1B0` 起十六個 byte，而那十六個 byte 的第 8、9 格正是價錢。
所以這是以舊換新，**折到不足 50 就收 50**。

### 買下之後（`已證實`）

```
0x12C51  錢包（word_30A6E／30A70，32 位元）減掉價錢
         [角色 +0x1B0] 非零（本來就有一匹）→ 先印記錄 0x65
         印記錄 0x66
0x12CC9  for j = 0…0x0F:  [角色 + 0x1B0 + j] = [payload + 位移 + 0x70 + j]
0x12CF2  再把 STEEDPIC 那張圖搬進角色的坐騎圖槽：
         來源 (word_2FB5C + 0x200):0，目的 0x8B4E + (角色槽號 × 0x2F8)，0x2F8 個 byte
```

**坐騎就是角色記錄 `+0x1B0` 起那十六個 byte**，內容直接抄自馬廄那一筆的
`+0x70`…`+0x7F`——名稱在前、價錢在 `+8`／`+9`。這與折抵那一段讀的
`+0x1B8`／`+0x1B9` 對得起來（`0x1B0 + 8 = 0x1B8`），兩處是同一份資料。

一匹馬另佔角色圖像區 `0x2F8` 個 byte，索引是角色槽號——與 `CHARPICS`／`SHLDPICS`
同一種「一槽一張」的排法。

### 交叉檢查：原版名冊裡沒有人有坐騎（`已證實`）

把 `CHARDATA` 十六槽的 `+0x1B0`…`+0x1BF` 逐槽掃過，**十六槽全是零**。
這同時證實兩件事：那十六個 byte 的「空」判準與物品格一樣（全零就是沒有），
而且**馬廄是取得坐騎的唯一入口**——原版玩家想騎馬得自己去買。

「全隊都有坐騎才問得出來」的那一頁（騎走，RE-112）因此在原版的正常玩法上
也得先去馬廄買——名冊裡沒有人一開始就有。

### remake 的落點

`tools/extract_town_buildings.py` 的馬廄分支補上 `picture` 與 `price` 兩欄。
買賣那一條在 RE-120 接上（清單、明細、折抵、扣錢、寫進角色與兩張畫面）。

## RE-120：坐騎的圖、腳程與那兩張畫面

輸入與工具同 RE-070。這一輪跑的是新探針
`tools/ida_probe_koltown_steed.py`（輸出 `workplace/analysis/koltown/steed.json`），
另外讀既有的 `quest-list.json` 裡 `sub_16239` 的全文與整份反組譯的 `sub_1452D`。
證據等級 `已證實`。

RE-119 解出馬廄賣什麼、多少錢，但**圖沒接、腳程沒接**。這一節補完。

### 兩個檔案不是同一份（`已證實`）

原版 ZIP 裡與坐騎有關的檔案有兩個，很容易弄混：

| 檔案 | 大小 | 內容 |
|---|---:|---|
| `STEEDS.0` | 2101 | **模板**：四筆 LZW payload，各解出 761 byte |
| `STEEDPIC` | 12160 | **角色槽**：16 × 760，玩家買下之後那一張擺這裡 |

命名不對稱（模板叫 `STEEDS` 而不是 `STEEDPICS.0`）是唯一的陷阱；`CHARPICS`／
`CHARPICS.0`、`SHLDPICS`／`SHLDPICS.0` 兩對倒是規則的。版面則完全相同：一筆
760 byte、40×38、一個 byte 兩個像素（高 nibble 在前），末尾多一個非像素的 byte。

明細那一頁的載入呼叫證實了來源是前者：

```
0x12a43  word_30A6C = word_2FB5C + 0x200 ; 目的地（段）
0x12a4c  word_30A6A = 0                  ; 目的地（偏移）
0x12a68  sub_1A4FE(0x16E0, 圖號, word_30A6A, word_30A6C, word_34A0A + 0x400)
```

第一個引數 `0x16E0` 是 DGROUP 位移，`DGROUP + 0x16E0 = 0x2F5B0` 正是字串
`'steeds'`——`sub_1A4FE` 拿它接上副檔名開檔（`sub_2D3FA` 組檔名、`sub_1A866` 開）。
四張圖抽出來是四匹不同的馬，`tools/probe_extract_steeds_png.py` 的接觸表看得出來。

### 明細那一頁的版面（`已證實`）

進這一頁先呼叫 `sub_1452D`，那一支只做兩件事：

```
sub_1B779(0x67, 0x55, 0x127, 0x96, 0)   ; 對話框內部 (103,85)–(295,150) 清成黑
word_2DF14 = 0x0D; word_2DF16 = 0x56    ; 游標回到對話框左上角
```

所以後面三段的座標全是確定的，不必猜清單元件收尾時游標停在哪：

| 東西 | 呼叫 | 像素 |
|---|---|---|
| 圖 | `sub_1C53D(段, 0x0E, 0x56, 0)` | (112, 86)，40×38 |
| 名字 | 游標 `+(7, 0x10)` 之後 `sub_1A8FD(0, 0x2D50)` | 欄 0x14、列 0x66 |
| 問句 | 游標欄設回 `0x0D`、列再 `+0x18` | 欄 0x0D、列 0x7E |

`sub_1C53D(段, 欄, 列, 偏移)` 的欄是 byte 欄（× 8 才是像素），列是掃描線；
第一與第四個引數合起來是圖的 far pointer。同一支在角色資料頁的呼叫
（下一節）把這個語意釘死。

### 角色資料頁右上角那一塊（`已證實`）

`sub_16239:0x1625e` 起：

```
[角色 + 0x1B0] == 0 → 整段跳過            ; 沒坐騎就沒有這一塊
word_2DF18 = 0                            ; 換小字
sub_1B779(0x106, 2, 0x131, 0x2F, 0)       ; (262,2)–(305,47) 清成黑
sub_1C53D(ds, 0x21, 2, 0x8B4E + 槽 × 0x2F8)  ; 圖畫在 (264, 2)
sub_1B6DC(0x105, 1, 0x132, 0x28, 0x0F)    ; 圖的白框 (261,1)–(306,40)
sub_1B6DC(0x105, 0x28, 0x132, 0x30, 0x0F) ; 名牌白框 (261,40)–(306,48)
sub_1B7E9(0x105, 1, 0x132, 0x30)          ; 兩格共用的投影
word_2DF16 = 0x2A; word_2DF14 = 0x22      ; 名字印在 (272, 42)
sub_1B94F(0xBB88 + 槽 × 0x300 + 0x1B0, 1) ; 名字解到 0x2D50
for i = 0; i < 4; i++: 印 [0x2D50 + i]    ; **只印四個字元**
```

最後那個迴圈的界限寫死在 4，遇到 0 提早停——`Lgt Warhorse` 在名牌上是 `LGT`。
46 px 寬的名牌本來就放不下十二個字，這不是截斷失誤，是原版的版面。

`sub_1C53D` 在這裡的第一個引數是 `ds`、第四個是 `0x8B4E + 槽 × 0x2F8`，與明細
那一頁的「段 + 0」對照，證實了引數順序是 `(段, 欄, 列, 偏移)`。

### 腳程就是坐騎那十六個 byte 裡的一格（`已證實`）

`sub_29004:0x290A6` 算隊伍腳程：

```
for 槽 = 0; 槽 < 0x1200; 槽 += 0x300:
    [0xBB88 + 槽] == 0 → 跳過              ; 這一格沒人
    rate = [0xBB88 + 槽 + 0x1BA]
    rate == 0 → rate = 0x14                ; 用走的
    word_39A4E = max(word_39A4E, rate)      ; 取最慢
word_2FA2C = word_39A4E
```

`0x1BA − 0x1B0 = 0x0A`：**腳程是坐騎記錄的第 10 個 byte**，也就是馬廄那一筆的
`+0x7A`。四匹的值是輕型戰馬 4、中型 6、重型 8、駄馬 10，全都比「用走的」20 快：

| 圖號 | 名稱 | 價錢 | `+0x7A` |
|---:|---|---:|---:|
| 0 | Draft Horse | 200 | 10 |
| 1 | Lgt Warhorse | 400 | 4 |
| 2 | Med Warhorse | 800 | 6 |
| 3 | Hvy Warhorse | 1600 | 8 |

原版名冊十六槽的 `+0x1BA` 全是零（RE-119 已逐槽掃過），所以「有人用走的」
成立，`word_2FA2C == 20`，RE-112 的騎走那一問看不到——**買一匹就看得到了**。

### 折抵的判準是差額，不是「不足 50」（`已證實`）

`0x12B79` 比的是 `價錢 − 折抵 <= 0`，滿足才收 50；差額落在 1…49 照收差額。
四匹的價錢是 200 起的倍增數列、折抵是其中一匹的一半，實際玩得到的組合裡
差額不會落在那個區間，兩種寫法結果相同——但公式要照原版。

### remake 的落點

- `tools/extract_town_buildings.py` 的馬廄分支多一欄 `movement`（記錄 `+0x7A`）。
  正對照是其餘每一個欄位逐 byte 不變。
- `tools/probe_extract_steeds_png.py` 產 `docs/re/steeds-ega-visual-probe.json`，
  `tools/extract_ega_assets.py` 的計畫多一行 `STEEDS`，四張 PNG 進
  `assets/original-derived-png/ega/STEEDS/`。
- `town.Session` 的 TRADE 分岔走四匹的清單、明細頁畫圖與名字、扣錢、寫進
  `Member.Steed`，同時把資料頁的腳程換成那一匹的；資料頁右上角照上面的版面
  畫圖與名牌。存檔多一個 `steed` 欄，重載之後腳程才不會退回用走的。
- 順帶修好一個會踩到別人的東西：`extract_ega_assets.py` 的原子替換原本會把
  `assets/original-derived-png/ega/BATTLE/`（`extract_battle_tiles.py` 的產物）
  一起刪掉，現在會先把不在計畫裡的子目錄搬進 staging。

**還沒接的**：買下之後原版會把 `STEEDS` 那張圖抄一份進角色圖像區
（`0x12CF2`，一槽 0x2F8 byte）再由資料頁讀那一槽；remake 的兩張畫面都是照
`Picture` 現查 PNG，所以沒有搬圖這一步。看得到的差別是零，但存檔格式因此
與原版的 `STEEDPIC` 不對應——真要回寫原版檔案時得補。

## RE-121：SCROLL 是入會與買法術，法術的母表就在建築 payload 裡

輸入與工具同 RE-070。這一輪跑的是兩支新探針
`tools/ida_probe_koltown_spell_scroll.py`（`workplace/analysis/koltown/spell-scroll.json`）
與 `tools/ida_probe_koltown_scroll_order.py`（`scroll-order.json`）。證據等級 `已證實`。

RE-074 的派工表把建築內圖示 `0x0D`（SCROLL）指到 `sub_17318`，但那一支一直沒讀。
SPEC-012 第 10 節列的「法術的母表（角色是從哪裡學會的）」答案也在這裡。

### 這一格做兩件事（`已證實`）

`sub_17318` 從頭到尾是「加入教派」與「買法術」兩段，中間夾一張兩列的選單：

```
[角色 + 0x23] < byte_2FBFA → 直接跳到買法術那一段     ; 智力門檻
sub_1429C() != 0           → 已經有教派，跳過入會
否則                        → 入會那一段
選單：第 0 列 買法術、第 1 列 sub_178E0（法術書）
```

`byte_2FBFA` 是建築 payload 的 `0x36`（RE-107 已釘住這個對應），對這一類建築是
**智力門檻**——同一格在給任務的建築是任務地點編號，語意隨建築類型變。

### 入會（`已證實`）

```
0x17346  記錄 0x44「"If you want to join@」
0x17356  記錄 0x45「~H0Dthe]」
0x17366  sub_172E9()                      ; 教派名：DGROUP 0x1D44 的 5-bit mode 1
0x1736b  記錄 0x46「 Order]」
0x1737b  價錢 = byte_2FBFC << 8 | byte_2FBFD          ; payload 0x38／0x39
0x173a8  記錄 0x53 ＋ "%ld" ＋ 記錄 0x54             ; 與住宿、治療同一套句型
0x173f0  sub_144EF()                      ; 等 YES／NO
0x173fd  錢包 < 價錢 → 記錄 0x56，結束
0x17438  [角色 + 0x170] != 0 → 掃背包 0xA0…0x100 找空格；全滿 → 記錄 0xA2
0x174a0  扣錢（sub_14D3A 寫回三個 byte）
0x174bc  payload[0x2F0 …] 十六個 byte → 角色的那一格       ; 入會信物
0x174e6  payload[0x50  …] 十六個 byte → 角色 [+0x1A0]      ; 所屬教派
0x1750c  sub_14234(0x440, 0)
0x17526  記錄 0x48「"You are now a member of@」＋ 教派名 ＋ '!' ＋ '"'
```

`sub_172E9` 印的 DGROUP `0x1D44` 就是 `byte_2FBFA`（`0x1D2A`）往後 0x1A，
也就是 **payload `0x50`**——與抄進角色 `+0x1A0` 的那十六個 byte 同一塊。
所以「教派」是一筆 16 byte 的記錄，名字用 5-bit mode 1 打包在裡面。

`sub_1429C` 是「這名角色是不是這個教派的成員」：`[角色 + 0x1A0] == 0` 回 0
（還沒入會），否則逐 byte 比 payload `0x50` 起 **8 個 byte**，全同回 1、
有一格不同回 `0xFFFF`（別的教派）。呼叫端只看非零，所以**入會一次就換不了**。

### 買法術（`已證實`）

```
0x17677  掃 payload 0x100…0x200，一筆 0x10，第一個 byte 非零就把名字
         （sub_1B94F mode 1）寫進 0x2E3A，每列 0x0D 結尾
0x176ff  sub_1449C(); 圖示列 YES ＋ U-TURN
0x1772d  sub_1AAE8(1, 0x0D, 0x56, 8, 8, 0x2E3A, 0x18)   ; **可見列與總筆數都寫死 8**
0x1777c  掃角色 0x200…0x300 找空的法術槽；全滿 → 記錄 0x6D
0x177ce  位移 = 0x100 + (選中列 << 4)
0x177e2  價錢 = payload[位移 + 0x0F] × 10
0x17803  記錄 0x49「"If you want this spell@」＋ 0x53 ＋ "%ld" ＋ 0x54
0x1785b  sub_144EF()；不答應就結束
0x17870  錢包 < 價錢 → 記錄 0x56
0x1789d  扣錢
0x178b9  payload[位移 …] 十六個 byte → 角色的空法術槽
```

**法術的母表就是建築 payload `0x100` 起那一塊**——與一般商店的商品表同一個位移、
同一個 stride，只是這裡固定畫八列、價錢在 `+0x0F` 而不是 `+0x08`／`+0x09`。
角色的法術區是 `0x200`…`0x2FF`，十六格，一格 16 byte，全零就是空的。

### 錢包是二十四位元（`已證實`，交叉印證）

`sub_14CCF` 讀、`sub_14D3A` 寫，兩支都只碰角色 `+0x2A`／`+0x2B`／`+0x2C`：

```
word_30A6E:word_30A70 = [+0x2A] << 16 | [+0x2B] << 8 | [+0x2C]
```

與 `tools/extract_character_roster.py` 的 `GOLD_OFFSET, GOLD_BYTES = 0x2A, 3`
（RE-073）逐項相同。這一節不改任何既有斷言，只是多一組獨立證據。

### 資料頁那一列不是盔甲與盾牌（`已證實`，更正 RE-074）

入會抄的十六個 byte 落在角色記錄 `0x1A0`…`0x1AF`，而 RE-074 把 `0x1A0` 與 `0x1A8`
讀成「盔甲」與「盾牌」。**是教派名與頭銜**：那十六個 byte 拆成兩個八 byte 的
5-bit 名字，三棟解出來分別是

| 建築 | `+0x00` | `+0x08` |
|---|---|---|
| 城 7 The Hostel | Blue Gem | Illusionist |
| 城 1 Wizard's Tower | White Pearl | Magician |
| 城 6 Joolie the Mysticist | Dark Stone | Mystic |

原版名冊十六槽這兩欄全是零，所以兩種解讀在畫面上都看不出差別——當初的證據是
欄位位置，這次的證據是**唯一的寫入點**。RE-074 那一列印字的規則本身沒有變
（`0x26 - (值 >> 4)` 是靠右對齊，值的高 nibble 就是 5-bit 名字的字數），
`tools/extract_character_roster.py` 與 `town.Sheet` 的欄位名跟著改成
`order`／`title`。

### 選單第 1 列是法術編輯器（`部分`）

`sub_178E0`（824 條）掃角色的十六格法術做成清單、把槽號記進 `[0x9E28 + n]`，
用同一支清單元件選一筆（`0x179e8`：一次最多八列、總筆數 n），選中之後把那
十六個 byte 抄進 `0x9E28` 當工作副本，接著進一個**欄位編輯迴圈**：

```
var_10 = 0                                  ; 欄位游標
迴圈：
    sub_1874E()                             ; 畫編輯畫面
    sub_18350(var_10)                       ; 畫游標停的那一欄
    sub_1B100(4) 等鍵
    0x4800／0x4B00（上、左）→ var_10 − 1，繞到 0x0C
    0x4D00／0x5000（右、下）→ var_10 + 1，繞回 0
    …
```

**十三個欄位**（0…0x0C 繞圈），所以「Modify a spell」是讓玩家改法術的參數，
不是只看看而已。

### 這一頁的骨架（`已證實`）

```
掃 0x200 起十六格：非空的就把 5-bit 名字解到 0x2D50、抄進 0x2E3A 那個清單緩衝
                   （每筆以 0x0D 結尾），槽號記進 [0x9E28 + n]
圖示列 sub_11703(7)、sub_11703(0x0F)、sub_11722(1)
選 = sub_1AAE8(1, 0x0D, 0x56, min(筆數, 8), 筆數, 0x2E3A, 0x18)   ; RE-115 那一支
選 >> 8 == 0x0F → 離開
否則：把那一筆十六個 byte 抄進 0x9E28 當工作副本，欄位游標 var_10 = 0
迴圈：
    sub_1874E()                 ; 畫底：sub_1103F(0x1D)（KOLPICS 第 1 張整頁）、
                                ;       標籤記錄 0x4D、六條分隔線、圖示列 7 與 0x0F
    sub_18350(var_10)           ; 名字置中在 y=0x29；十三欄的顏色寫在 [0x9E38 + i]，
                                ;       游標那一欄是 3、其餘 0x0F
    鍵 = sub_1B100(4)
    0x4800／0x4B00（上、左）→ var_10 − 1，−1 繞到 0x0C
    0x4D00／0x5000（右、下）→ var_10 + 1，0x0D 繞回 0
    0xFF（滑鼠）            → 依游標位置直接跳到那一欄
    `<` `>` `,` `.`         → 圖示列的游標在兩格之間切（`word_2DF3A ^= 1`）
    0x0D                    → 游標在 0x0F 就離開，否則編輯目前這一欄
```

標籤記錄 `0x4D` 是
`~V36~H0BCLASS~H17SUBCLASS~V68~H07STAT~H12RANGE DUR  DMG~V82~H07Adventure Point Cost..@Gold Crown Cost.......`
——所以畫面分三帶：y=0x36 的 CLASS／SUBCLASS、y=0x68 的 STAT／RANGE／DUR／DMG、
y=0x82 的兩個成本。記錄 0x4A「`Record changes in Spellbook?`」與 0x4B／0x4C
「`"That one is unknown to the Order of the@`」也都在這一支裡。

### `0x44B6` 是法術參數的字典（`強推論`）

`sub_18350` 畫值的時候，每一格都拿記錄裡的一個半位元組去查 DGROUP `0x44B6`
起的一張大表，區塊以 0x100 為單位：

| 區塊 | 內容 |
|---|---|
| `+0x00`／`+0x10` | 名稱字串位址的低／高 byte（左欄那四行用） |
| `+0x400`／`+0x500` | 另一組名稱字串位址（右欄那四行用） |
| `+0x600`／`+0x700` | **冒險點數成本**，逐格累加進 `word_2FBBC:2FBBE`（32-bit） |
| `+0x800`／`+0x900` | **金冠成本**，逐格累加進 `word_2FB48` |
| `+0x110`…`+0x150` | `+0x0C` 那一格自己的名稱與兩種成本 |

畫面上的位置：左欄從 x=7、右欄從 x=0x15，各四行往下每行 8 px；y=0x72 那一列是
`+0x0C`（x=7）與 `+0x0E`（x=0x12）；x=0x18 與 x=0x1D 另有兩格；最後
y=0x82 印冒險點數成本、y=0x8A 印金冠成本——**兩個成本是累加出來的，不是欄位**，
所以改參數會即時看到花費變多少。

### 十三個欄位各改哪一格（`已證實`）

按下 Enter（游標在第一格）之後先在 (0x67,0x55)–(0x127,0x96) 開一個選單框，
選項從 `0x44B6` 那張表的某一段收集到 `2E3A`（遇到空字串就停），再用同一支清單元件
（一次八列）讓玩家挑。挑完寫回工作副本：

| 欄位 | 選項來源（`0x44B6` ＋） | 筆數上限 | 寫回工作副本 |
|---:|---|---:|---|
| 0…4 | `0x000`／`0x010` | 0x10 | `+7`…`+0x0B` 的**高 nibble** |
| 5…8 | `0x400 + (那一格的高 nibble)`／`+0x500` | 0x10 | `+8`…`+0x0B` 的**低 nibble** |
| 9 | `0x100`／`0x110` | 0x10 | `+0x0C` 整個 byte |
| 0x0A | KOLDATA 記錄 0x50 起兩行 | 2 | `+0x0E` 的 **bit7** |
| 0x0B | `0x260`／`0x290` | 0x18 | `+0x0D`（保留 bit0 與 bit7，其餘來自 `0x200 + 選`）|
| 0x0C | `0x260`／`0x290` | 0x30 | `+0x0E`（同上）|

**教派會擋**：欄位 0…4 選完之後先查 `[0x1CF4 + 0x60 + 選]`，那一格是 0 而且選的
不是第 0 項就不寫回，改印記錄 0x4B ＋ 0x4C（`"That one is unknown to@` ＋
`the Order of the@`）加上 `sub_172E9` 印的教派名。所以能改成什麼，看角色入的是
哪一個教派（RE-121 的 `+0x1A0`）。

### 改完要付代價（`已證實`）

`sub_18350` 每畫一格就把該格的兩種成本累加起來：冒險點數進
`word_2FBBC:2FBBE`（32-bit）、金冠進 `word_2FB48`。離開時：

```
sub_1103F(0)                                   ; 清頁
sub_1BA9D(0x28, 0x58, 0x118, 0x63, 0x0F)       ; 問句框
印記錄 0x4A「Record changes in Spellbook?」
sub_144EF() 等 y／n
答是：
    冒險點數不夠（比 word_30A6E:30A70）→ 印一句、等鍵、不寫回
    金冠不夠（`sub_14427` 取錢包，比 word_2FB48）→ 同上
    都夠 → 扣冒險點數與金冠（`sub_14465`），把工作副本那十六個 byte
           寫回角色記錄那一格，`sub_152C6` 收尾
```

所以「Modify a spell」是**花錢改法術參數**：改得越多、選的效果越強，冒險點數與
金冠就要得越多，而且教派限制了能選哪些效果。

remake 這一側還沒接，按下去只記一筆。

## RE-122：疲勞的上限與效果 7／8 打的那兩個全域

輸入與工具同 RE-121。證據等級 `已證實`（兩支函式都讀得完）。
**兩個全域的語意在 RE-129 解出**：`word_34A12` 是攻擊技能、`word_32380` 是防禦
技能，`+0x2E`／`+0x2F` 是它們的罰值；分母那一格是健康。下面兩小段留原始讀法。

SPEC-012 第 10 節列了三個洞，這一節填掉其中兩個的一半。

### 疲勞的分母（`已證實`）

`sub_23683` 把疲勞折算成 `50 × [0x322E + 2i] ÷ [0x1C50 + 2i]`。分母只有
`sub_21AC4`（把角色／怪物記錄搬進參戰者記錄那一支）寫：

```
[0x1C50 + 2i] = [參戰者 + 0x08] + ([參戰者 + 1] ? [本體 + 0x15] : [本體 + 0x20])
```

`+0x08` 是力量。所以**疲勞的分母是「力量 ＋ 本體記錄裡的某一格」**，隊員與怪物
取的格不同（`word_39A48` 的 `+0x15` 與 `+0x20`，見 RE-081 對兩份記錄的區分）。
那兩格是**健康**（RE-129）。當時擔心的「`+0x20` 在怪物那一側 RE-116 讀成手上的
武器」是兩份不同的記錄搞混了：`+0x20` 在怪物記錄裡是武器、在角色記錄裡是健康，
兩邊都沒錯。

### 效果 7／8（`已證實`，語意未解）

全檔只有 `sub_26CD5` 讀參戰者記錄的 `+0x2E`／`+0x2F`：

```
sub_26CD5(參戰者):
    word_34A12 -= [參戰者 + 0x2E] × 10      ; 夾在 0 以上
    word_32380 -= [參戰者 + 0x2F] × 10      ; 夾在 0 以上
```

呼叫點是 `0x26b1b` 與 `0x26bca`。所以效果 7／8 加的那兩格，作用是**把某兩個
戰鬥數值各減十倍**。那兩個是攻擊技能與防禦技能（RE-129，由取用點
`sub_26D76:0x26E1C` 定下來），效果 7、8 因此就是 `MAGIC.0` 屬性表的
`Off. Skill` 與 `Def. Skill`。

## RE-123：角色資料頁那三個圖示的去向，法術一覽解完

輸入與工具同 RE-070。新探針 `tools/ida_probe_koltown_sheet_pages.py`
（`workplace/analysis/koltown/sheet-pages.json`）。證據等級 `已證實`。

RE-074 記下資料頁圖示列的四個去向卻沒往下讀。分派那一段（`sub_15ABF:0x161c8`）
逐條比對如下，與 remake 既有的圖示編號相同：

| 圖示 | 去向 | 內容 |
|---:|---|---|
| 0x06 | `sub_18D61` | 隊伍立繪：六名角色的頭／軀幹／腿疊在一張離屏圖上 |
| 0x0F | 離開 | 回城鎮 |
| 0x10 | `sub_16986` | 物品那一頁，開頭也是畫立繪（`sub_18F3A(0)`）|
| 0x12 | `sub_166CC` | 法術一覽 |
| 0x13 | `sub_167D9` | 任務一覽（RE-111 已解）|

### 法術一覽（`已證實`）

```
sub_16239()                                   ; 先重畫整頁（含坐騎那一塊）
sub_1449C()                                   ; 清圖示列
for 欄 = 0…1:
  for 列 = 0…7:
    位移 = 0x200 + (欄 << 7) + (列 << 4)
    [角色 + 位移] == 0 → 欄 = 2、列 = 8         ; **整個停下來，不是跳過**
    sub_1BA9D(0xC0×欄 + 0x0E, 0x0D×列 + 0x3A,
              0xC0×欄 + 0x70, 0x0D×列 + 0x42, 0x0F)
    sub_1B94F(0xBB88 + 位移, 1)                ; 名字，5-bit mode 1
    word_2DF14 = 0x18×欄 + 2; word_2DF16 = 0x0D×列 + 0x3C
    sub_1A8FD(0, 0x2D50)
sub_11703(0x0F); sub_11722(0)                  ; 圖示列只剩 U-TURN，白框在第 0 格
```

十六格排成兩欄各八列：左欄是槽 0…7、右欄是 8…15。框的四個邊與文字的字格座標
都由上面兩條算式決定，remake 的 `SpellCellAt` 直接照抄。**遇到空的一格就整個
停下來**這一點值得記：原版把兩層迴圈的計數都推到界限，所以中間有洞的話後面
那些也不畫——不過法術本來就是往前填的，實務上碰不到。

### 另外兩頁還沒接

`sub_16986`（物品，318 條）與 `sub_18D61`（隊伍立繪，162 條）都從
`sub_18F3A` 畫立繪開始：`sub_18D61` 把六名角色依 `[0x66A + ([+0x1A] << 2) + 種族]`
分成六層由後往前畫，`sub_16986` 只畫第 0 名再列出身上那些東西。兩頁都要先解
`sub_18F3A` 怎麼把 `HEADPICS`／`TORPICS`／`LEGSPICS` 疊起來，這一輪沒做。

### remake 的落點

`internal/town/spelllist.go` 是那一頁的版面與開關，`internal/ui/town.go` 的
`drawSpellCells` 畫它。資料頁的圖示列本來就在有法術時多一格（RE-074），
現在按下去會開一覽，U-TURN 回資料頁。收據 `town-scroll` 的第 22 步。

## RE-124：三個一直掛著的小洞，兩個是「原版沒有」

輸入與工具同 RE-070。新探針 `tools/ida_probe_koltown_mount_drop.py`
（`workplace/analysis/koltown/mount-drop.json`）。證據等級 `已證實`。

### `sub_227C0` 不是騎乘，是「這一格上還有沒有別人」（`已證實`，更正 RE-094）

RE-094 的執行段分派表把 `0x28`（騎乘）那一列寫成「→ `sub_227C0`」。那一支整個
讀完之後看得很清楚，它與騎乘無關：

```
sub_227C0(i):
    for j = 0 … word_2FBC0:
        j == i 跳過
        [j + 0x1F] != [i + 0x1F] 跳過          ; 座標 x
        [j + 0x20] != [i + 0x20] 跳過          ; 座標 y
        sub_22866(j) != 0 跳過                 ; 已經退出戰場
        回 1
    回 0
```

**是「這一格被別人佔著嗎」**。兩個呼叫點分別在執行段（`0x2071d`）與指令列
（`0x22c94`）——後者正是 remake 的 `CommandEnv.Occupied` 早就在用的那一個
（RE-093）。分派表那一列該讀成「騎乘那一手先檢查那一格有沒有人」，
騎乘本身做什麼還在後面，這一輪沒讀到。

### 指令碼 0x28 是**下馬**，不是騎乘（`已證實`，更正 RE-093／RE-094）

執行段那一列整段是（`0x2070f`…`0x20774`）：

```
word_31122 == 0x28:
    sub_227C0(行動者) != 0 → 印記錄 0x11A（`is blocked!`）
    否則：
        [行動者 + 0x1E] = 0
        [行動者 + 0x25] = 0
        印記錄 0x11B（`lands!`）
    sub_1C1BF(); 等一次鍵
```

`lands!` 加上「把 `+0x1E` 清掉」——這一格是**下馬**。指令列那邊也對得上：
0x28 只在「腳下站得住而且那一格沒別人」時才出現（`0x22C5E`），因為要有地方落腳。
**上馬**早就解出來了，是移動方式選到第 3 式以後（`0x263BD` 把 `+0x1E` 設成 1，
RE-085），remake 的 `move()` 一直都有做。所以 0x3F 是「騎著移動」，
執行段與一般移動同一支。

原版同時把 `+0x25` 也清成 0；那一格在哪裡被讀還沒解，remake 沒有它。

**remake 的落點**（2026-09-05）：兩個指令碼的名字原本寫反了，改成
`CmdLand`（0x28）與 `CmdMountedMove`（0x3F）。執行段的 `CmdLand` 先問
`sharesCell`，那一格有人就印 `BlockedByRecord`（0x11A），否則清掉 `Flag1E`
再印 `LandsRecord`（0x11B）。指令列那邊的出現條件（腳下站得住且沒別人）
早就在 `commands.go` 裡了，這一輪只是把它接到對的那一手上。

### `sub_2625A` 是「這一手要不要印訊息」（`已證實`）

RE-085 記下「`sub_2625A` 的語意未定，它在執行段的三個地方都當成要不要印訊息的
開關」。整支讀完：

```
sub_2625A():
    行動者 = word_37D2A
    [行動者 + 1] != 1 → 回 0                    ; 陣營不是 1 的一律印
    (x, y) = 行動者的 +0x1F／+0x20
    for j = 0 … 5:                              ; 前六格是隊員那一側
        [j + 1] == 2 → 跳過
        |x − jx| > 6 或 |y − jy| > 6 → 跳過
        暫時把 word_37D2A 換成 j，呼叫 sub_25D0F()
        回 0 → 整支回 0                          ; 有人看得到
    回 1
```

**回 0 才印**（RE-085 已經記下這個方向）。所以規則是：陣營 1 那一側的動作要有
隊員在 ±6 格內而且 `sub_25D0F` 說看得到才印訊息，其餘一律印。`sub_25D0F` 的語意
還沒單獨讀，但從用法看是「這一格看得見嗎」。

**remake 的落點：已接上**（2026-09-05）。`messageSeen` 走同一套判斷
（`MessageRange = 6`，視線借地形那一份 `LineOfSight`，騎著的隊員腳下算
`MountedSight`）。移動那三句與 `CmdRest` 都先問它，看不到就**整段跳過**——
連走成功之後那次重畫都不做，不是只少印一行字。

### 逃走之後不會掉東西：機率恆為零（`已證實`）

RE-095 讀到逃走那一段會擲 `rand(100) < byte_3AC7D` 決定掉不掉東西，並記下
「`byte_3AC7D` 那個機率是誰算的還沒對上」。答案是**沒有人算**：

```
byte_3AC7D  db ?    ; DATA XREF: sub_1E3A8:loc_21765↑r
```

整份反組譯裡它只有**一個讀取點、零個寫入點**，而位址 `0x3AC7D` 落在
`Loaded length: 1F920h` 之外（載入映像到 `0x2F920` 為止），是 BSS——開機清零之後
再也沒有人動過。`rand(100) < 0` 永遠不成立，所以**原版逃走之後一件東西都不會掉**。

與 RE-118 的 `+0x05` 同一種結案：看起來是 remake 的缺口，其實是原版沒有。
`word_3AC5A`（同一段的另一個閘門）就有一堆寫入點，是真的計數器，兩者不要混。

### 立繪的合成還沒讀完（`部分`）

`sub_18F3A`（677 條）是資料頁那兩頁的共用起點。開頭已經看得出來：

```
var_8 = ([角色 + 0x1A] << 2) + [角色 + 0x24]        ; 體型檔次 × 4 ＋ 種族
word_3499E = [0x168 + 3 × var_8 + 0] + arg_0
word_349A0 = [0x168 + 3 × var_8 + 1]
word_34A06 = [0x168 + 3 × var_8 + 2] + arg_0
```

一組三個 byte 的表決定三個參數，之後才去載 `HEADPICS`／`TORPICS`／`LEGSPICS`。
`sub_18D61`（隊伍那一頁）用同一個 `var_8` 算式把六名角色分層由後往前畫。
整支還沒讀完，資料頁的物品與隊伍兩頁因此還沒接。

## RE-125：鍛造那一條解完了，但入口條件對不上原版資料

輸入與工具同 RE-070。讀的是既有的 `workplace/analysis/koltown/train-probe.json`
裡 `sub_11A93` 的全文（2,874 條，2026-09-03 那一輪就倒出來了）的
`0x133CA`…`0x135EC`。**不必再跑 IDA**。證據等級 `已證實`（流程），
`未知`（入口條件）。

RE-075 記下「TRAIN 的鍛造（旗標 byte 1 的 bit3）：挑背包裡的錠打成東西」，
一直沒往下讀。整段是：

```
0x133ca  記錄 0x68「"Show me your Ingot."」，等一次鍵
0x133e4  sub_1716A() 選背包的一格；回 0 就走人
0x133f8  var_6 = 角色 + [0x9E28 + 0x20 + 選項]      ; 那一格在角色記錄裡的位移
0x1341f  把那十六個 byte 抄進 0x9E28 當工作副本
0x1343d  sub_14CCF()                                ; 讀錢包
0x13442  [副本 + 0x0F] & 0x20 == 0 → 記錄 0x69「"This isn't an Ingot!"」，走人
0x13470  價錢 = ([副本 + 0x08] & 0x0F) << 8 | [副本 + 0x09]
0x1349b  記錄 0x3C「"If you want this forged@」＋ 0x53 ＋ %ld ＋ 0x54
0x134f3  sub_144EF()；答不要就走人
0x13503  錢包 < 價錢 → 記錄 0x56，走人
0x1353e  扣錢
0x1354d  [副本 + 0x0F] ^= 0x20                      ; 把那一位翻掉
0x13552  [副本 + 0x0C] |= 3
0x1355c  記錄 0x3D「"Name this weapon."」
0x1356c  sub_1B5C8(0x2E3A, 0x0C)                    ; 打字，最多十二個字元（RE-114）
0x1357c  ESC 或空字串 → 走人
0x13597  sub_14D3A()                                ; 錢包寫回角色
0x1359c  sub_1C0F6(0x2E3A, 0x9E28)                  ; 把打的名字打包成 5-bit 寫進副本
0x135b4  把副本十六個 byte 抄回角色那一格
0x135d2  記錄 0x6A「"Your weapon is forged!"」，等一次鍵
```

**價錢欄的取法與商店的商品表逐位元相同**（`(rec[8] & 0x0F) << 8 | rec[9]`，
RE-075），所以「錠」就是一件普通的十六 byte 物品記錄，鍛造是花它自己的標價
把它變成一件武器，再讓玩家取名字。

### 入口條件對不上（`未知`）

判準是**物品記錄 `+0x0F` 的 bit5**。原版八座城的商品表裡叫「Ingot」的只有一筆
——城 5 Journeys' End Stores 的 **Copper Ingot**（250 金幣，
`c1be102c80971df400fa19ff00010000`）——而它的 `+0x0F` 是 `0x00`，bit5 是**零**。
拿它去鍛造會聽到「This isn't an Ingot!」。

反過來掃：整份商品表裡 `+0x0F` 有 bit5 的只有六筆，全是 Cloth Pants 與
Leather Hood。

所以這一條**原版玩家從商店買得到的東西走不到**。可能的解釋有三種，這一輪都沒有
證據：那一位在戰場撿到或任務拿到的物品上才會是 1；`+0x0F` 在背包裡與在商品表裡
語意不同；或者 `sub_1716A` 選的不是背包而是別的清單。

remake 因此**不實作**：流程照抄容易（打字那一格與 5-bit 打包都是既有零件），
但做出來的是一條玩家走不到的路，而且入口條件錯了就會讓錯的東西變成武器。
先把碼讀完記在這裡，等哪天有「+0x0F 的 bit5 是什麼」的證據再接。

## RE-126：角色立繪怎麼疊出來

輸入與工具同 RE-070。讀的是既有的整份反組譯的 `sub_18F3A`（0x18F3A…0x196A3，
七層疊圖）、`sub_18D61`（0x18D61…0x19180，隊伍那一頁）與 `sub_16FA6`
（0x16FA6…0x17089，載一張圖再貼上去）；資料由
`tools/extract_portrait_layout.py` 從 `KOLTOWN-unpacked.EXE` 的 DGROUP 抽出，
`tools/verify_portrait_layout.py` 拿 212 張已抽出的 PNG 對答案。證據等級 `已證實`
（第七層那一段是 `強推論`，見末段）。

### `sub_16FA6` 說明了那四個全域是什麼（`已證實`）

```
sub_16FA6(彩圖編號, 遮罩編號, 檔名):
    sub_1A4FE(檔名, 彩圖編號, …)                      ; 載進緩衝
    面積 = (word_34A06 − word_3499E) × (word_34A0E − word_349A0)
    sub_1A4FE(檔名, 遮罩編號, …)                      ; 遮罩接在後面
    sub_1BD17(緩衝, word_3499E, word_349A0, word_34A06, word_34A0E)
```

四個全域是**貼圖矩形**：`word_3499E`／`word_349A0` 是左上，`word_34A06`／
`word_34A0E` 是右下。而「面積」是那兩個相減的乘積——所以 x 那一軸的單位是
**byte 欄**（EGA 平面模式一個 byte 橫跨八個像素），y 才是掃描列。
RE-087 記的「版面固定在 byte 欄 3」是同一套座標。

### 七層的順序與各自的表（`已證實`）

`sub_18F3A(arg_0)` 的 `arg_0` 是整個人往右挪幾個 byte 欄。體型組合
`v = [+0x1A] × 4 + [+0x24]`（性別 × 4 ＋ 種族），原版資料下只有 0…5——
女性只有種族 0 與 1，這與職業名稱「非人族與女性精靈用低六號那一筆」是同一件事。

| 層 | 圖庫 | 編號 | 位置表 | 尺寸表 | 條件 |
|---|---|---|---|---|---|
| 1 體型 | `PERPICS` | 彩圖 `v`、遮罩 `v+6` | `0x168 + 3v`（x、y、x2；y2 固定 0x9A）| 同左 | 一律 |
| 2 腿 | `LEGSPICS` | `2×s`、`2×s+1` | `0x2BE + 6s + 4` | `0x17A + 6s + 4` | 那一格穿戴欄非空 |
| 3 身 | `TORPICS` | 同上 | `0x2BE + 6s + 2` | `0x17A + 6s + 2` | 同上 |
| 4 頭 | `HEADPICS` | 同上 | `0x2BE + 6s` | `0x17A + 6s` | 同上 |
| 5 盾 | `SHLDPICS` | `2t`、`2t+1` | `0x442 + 8v + 2t` | `0x43A + 2t` | `+0x160` 非空且不是雙手武器 |
| 6 武器 | `WEAPPICS` | `w`、`w+1` | `0x472 + 0x38v + 2×(w/2)` | `0x402 + 2×(w/2)` | 手上有武器 |
| 7 手 | `HANDPICS` | `2h`、`2h+1` | `0x5DA + 2h` | `0x5C2 + 2h` | 一律（第二隻手要雙手武器）|

- **外觀號 `s`**：`s = 9v + (穿戴欄 [+0x10E + 16×層] 的低 nibble)`，層 0／1／2 分別是
  頭、身、腿，畫的順序是 2 → 1 → 0（腿先、頭最後）。每個體型組合九套，六組共 54 套，
  正好是 `HEADPICS`／`TORPICS`／`LEGSPICS` 各 54 組。
- **武器號 `w`**：`w = [0x5F2 + ([+0x3D] >> 5)] + 2 × ([+0x3E] & 0x0F)`，
  `0x5F2` 那八個 byte 是**payload 索引**的基底（0、10、14、28、38、42、50、0），
  組號要再除以 2。位置表按體型分，尺寸表不分。
  種類 5 的樣式 2 與 3 對調（`xor 1`）——原版資料裡那兩把的圖是反的。
- **手號 `h`**：`h = 2v`，第二隻手是 `h+1`；`HANDPICS` 12 組正好是六個體型各兩隻。
- 貼圖矩形一律是「位置表給左上，尺寸表加上去得右下」，只有體型那一層直接給兩個角落。

### 隊伍那一頁的疊法（`已證實`）

`sub_18D61` 先掃六格角色記錄，把非空的收成一張表，再**由後往前**畫六輪：
第 `n` 輪只畫 `[0x66A + v] == 6 − n` 的人，並把 `[0x680 + 2×已畫人數]` 當
`arg_0` 傳給 `sub_18F3A`。

```
0x66A  03 05 01 06 02 04          ; 體型組合 → 層次（6 最遠、1 最近）
0x680  0004 000d fffa 0008 fff4 0000   ; 第 n 個畫的人往右挪幾個 byte 欄
```

畫完把畫面模式切回 0xA000，再用 `sub_1B6DC`／`sub_1B7E9` 畫那個框。

### 那一串表首尾相接（`已證實`）

`0x168` 起到 `0x63A` 中間**一個 byte 的空隙都沒有**：6 筆體型位置接 54×3 尺寸、
接 54×3 位置、接 28 筆武器尺寸、4 筆盾尺寸、6×4 盾位置、6×28 武器位置、
12 筆手尺寸、12 筆手位置、8 筆武器基底、六個圖庫名（`head`／`tor`／`legs`／
`weap`／`shld`／`hand`），再接物品那一頁的十七筆清單位移（RE-127）。之後是
十二個月份名（`0x63A`…`0x66A`，與這裡無關），`0x66A` 起才是隊伍頁那三張，
中間 `0x67F` 是把 word 表推到偶數位址的填充。圖庫名要接上 `0x670` 的模式後綴（`pics` ＝ EGA、`pcga`、`herc`）
才是檔名，體型那一層另外用 `per%s`。

**筆數與 PNG 對得上**：`tools/verify_portrait_layout.py` 拿 212 張抽出來的 PNG
逐張比對，表說「`w` 個 byte 欄寬、`h` 條掃描列」，PNG 就必須是 `w × 8` 像素寬、
`h` 像素高——**零處不符**。接龍加上這 212 張，是版面讀對了的證據；只有其中一項
都可能是巧合。

### 第七層去找一個不存在的檔案（`強推論`）

`arg_0 == 0` 而且 `[+0x190]` 非空時還有第八次貼圖，位置固定在最左邊
（x ＝ 2 個 byte 欄，y 從 0x99 往上減）：

```
0x1965F  sprintf(緩衝, "kol%s", "weap", 模式後綴)     ; ← 格式只有一個 %s
         sub_16FA6(w, w+1, 緩衝)
```

格式字串是 `kol%s`（DGROUP `0x17FC`），第一個字串參數是 `0x609` ＝ `weap`，
組出來的檔名是 **`KOLWEAP`——原版 ZIP 裡沒有這個檔**（40 個 archive 逐一比對過）。
多推的那個模式後綴沒有被吃掉，看起來是「本來要寫 `%s%s`」的筆誤。

**條件在原版資料下成立**：`CHARDATA` 的 16 筆裡，角色 0 與角色 6 的 `[+0x190]`
分別是 0xA3 與 0xA1，`[+0x19D]`／`[+0x19E]` 也都非零，而這兩人的 `[+0x30]`（手上
那件）是 0——看起來是「背著、沒拿在手上」的那一件。所以只要把他們放進隊伍再開
資料頁，原版就會去載一個不存在的 archive。`sub_1A4FE` 找不到檔案時做什麼還沒讀，
所以「畫不出東西」目前是推論，不是量到的結果；要拿原版當 oracle 實跑一次才能定案。

remake 這一側先照推論做：**不畫這一層**，並在同狀態驗證時把這兩名角色的隊伍頁
列進去，等原版畫面出來再回頭改。

### `+0x190` 是腰帶那一格（`已證實`）

`+0x30` 與 `+0x190` 是兩格獨立的欄位：`sub_18F3A` 用前者決定第六層畫不畫
（手上有沒有武器），後者是第七層自己的來源。物品那一頁把十七格逐一命名
（RE-127），`+0x190` 在清單上叫 **BELT**、`+0x30` 叫 **WEAPON**。

原版名冊十六槽把這件事講得很清楚——**Theodoric 與 Jax 手上空著，而腰帶那一格
分別是 Greatsword 與 Battle Axe**；其餘十二人反過來，武器在手上、腰帶空。
兩格放的都是 `position` ＝ 9 的東西，所以第七層畫的是「腰間佩著的那一把」，
位置固定在最左邊、從底部往上量，也對得起來。

交任務物品掃的那十七格（RE-109）也把 `0x190` 算在內：`0x30` 一格 ＋ 背包六格
（0xA0…0xF0）＋ `0x100`…`0x190` 十格。

typed data 因此多帶一個 `belt`，`Equipment` 十格的形狀不動（第十格仍是手上那件）：
戰鬥的攻擊值、商店的買賣與負重全綁在「手上那一格」，而**「買來的武器放進哪一格」
還沒有證據**——沒有證據就不動已經有收據的那一條。


## RE-127：資料頁的物品那一頁

輸入與工具同 RE-070。讀的是既有的整份反組譯的 `sub_16986`（0x16986…0x16D0A），
資料由 `tools/extract_portrait_layout.py` 一起抽出。證據等級 `已證實`
（清單元件與明細那兩支還沒讀完，見末段）。

### 整頁的骨架（`已證實`）

```
sub_18F3A(0)                                  ; 立繪畫在左邊，不位移
迴圈：
  sub_19E9D(word_30C8A, 0, 0, 0x28, 0xC8)     ; 離屏整頁拷到畫面
  sub_1B779(0xFF, 3, 0x131, 0x9B, 0)          ; (255,3)–(305,155) 清成黑
  sub_1B6DC(0x0F, 2, 0x131, 0x9C, 3)          ; (15,2)–(305,156) 的框
  sub_1BB57(0xFE, 3, 0xFE, 0x9C, 3)           ; x = 254 的直線
  sub_1B7E9(0x0F, 2, 0x131, 0x9C, 3)          ; 同一圈的投影
  選 = sub_196A9(3, 0x20, 4, 0x11, 0x8D, 0x9E5C, 上一次的選)
  選 == 0xFFFF               → 整頁重畫
  選 >> 8 == 0x0F 或 word_2DF20 != 0 → 離開
  否則 → 那一格的明細
```

畫面因此分成三塊：左邊是立繪、中間是清單、`x = 254` 右邊那一條窄欄。

### 清單的十七項就是身上那十七格（`已證實`）

選中的編號拿去查 `0x618` 那張 word 表，得到角色記錄的位移：

```
0x618  0100 0110 0120 0130 0140 0150 0160 0170 0180 0190
       0030 00A0 00B0 00C0 00D0 00E0 00F0
```

**穿戴欄十格 ＋ 手上那件 ＋ 背包六格**——與交任務物品掃的那十七格（RE-109）是同一組，
只是順序不同：那邊由小到大，這邊把 `0x30` 排在穿戴欄後面。這也再一次確認
`0x190` 是穿戴欄自己的一格而不是手上那件（RE-126）。

### 選到的那一格（`已證實`）

```
sub_1BA9D(0x3E, 0x3A, 0x101, 0x7D, 0x0F)      ; (62,58)–(257,125) 的明細框
word_2DF1A = 0x0F; word_39A56 = 選
那一格的第 0 個 byte != 0：
    word_2DF16 = 0x42
    把那十六個 byte 抄到 DGROUP+0x9E28
    sub_153FF(8); sub_18857(選)               ; 畫明細
否則（那一格空著）：
    word_2DF14 = 8; word_2DF16 = 0x4C
    sub_1A8FD(0xCA, …)                        ; 第一句
    選 > 0x0A → sub_1A8FD(0xCC, …)            ; 背包那六格用另一句
    否則     → sub_1A8FD(0xCB, …)
                sub_1A8FD(0x8E + min(選, 0x0B), …)   ; 部位的名稱
                sub_1C2DA(0x21)
    sub_144C3                                 ; 等一次鍵
```

所以空格會印出「你這個部位沒有東西」——部位名稱是 KOLDATA 記錄 `0x8E` 起那一串，
索引就是清單編號（夾在 0x0B）。

### 十七格各叫什麼（`已證實`）

清單的文字是 KOLDATA 記錄 `0x8D`，十七項用 `@` 分隔，順序與 `0x618` 的位移表一一對齊：

| 清單 | 名稱 | 位移 | | 清單 | 名稱 | 位移 |
|---:|---|---|---|---:|---|---|
| 0 | HEAD | 0x100 | | 9 | **BELT** | 0x190 |
| 1 | TORSO | 0x110 | | 10 | **WEAPON** | 0x30 |
| 2 | LEGS | 0x120 | | 11…16 | POCKET ×6 | 0xA0…0xF0 |
| 3 | BODY | 0x130 | | | | |
| 4 | HANDS | 0x140 | | | | |
| 5 | FEET | 0x150 | | | | |
| 6 | SHIELD | 0x160 | | | | |
| 7 | NECK | 0x170 | | | | |
| 8 | RING | 0x180 | | | | |

空格那三句也對得上：記錄 `0xCA` 是 `    You have nothing@`，接著穿戴欄那十一格
印 `0xCB`（`    on your]`）加 `0x8E + min(選, 0x0B)`＝ `Head`…`Weapon`；
背包那六格改印 `0xCC`（`    in your pocket!`）。

這張表順帶定下兩件事：立繪那一層的盾是 SHIELD（部位 6），而 `+0x190` 是 BELT。

### 清單元件（`已證實`）

`sub_196A9(旗標, X, Y, 列數, 記錄號, 文字庫, 上次的選)`：物品頁傳的是
`(3, 0x20, 4, 0x11, 0x8D, 0x9E5C, …)`，也就是**清單畫在 (32, 4)、列高 9、十七列**。

畫的部分：旗標 bit0 為真時先數過 `記錄號` 個 `0x0D` 跳到那一筆，之後逐字元畫——
`@`／`0x0D`／`0` 換行（`word_2DF16` 加列高、`word_2DF14` 回到 X），畫滿 `列數` 列
就停；`~` 後面兩個十六進位字元換算成新的 X。每一列的起點記進 `[0x668A + 2 × 列]`，
之後靠它回頭重畫某一列。

選的部分（`0x19800` 的迴圈）：

```
畫目前這一列：word_2DF16 = 列高 × 選 + Y；sub_1B033(0x0F, 選, 文字庫)
鍵 = sub_1B100(4)
鍵 == 0xFF（滑鼠）且游標落在清單裡 → 那一列 ＝ (滑鼠Y − Y) / 9
        與目前同一列 → 當成 Enter；否則把舊的畫回顏色 3，選 ＝ 那一列
鍵 == 0x5000（↓）→ 畫回 3、選 ＋1，到底回 0
鍵 == 0x4800（↑）→ 畫回 3、選 −1，到頂回 列數−1
鍵 ∈ '1'…'6'    → 掃十六槽找第 n 個非空的角色；不是目前這個就**回 0xFFFF**
鍵 ∈ ',' '<'／'.' '>' → 圖示列的游標左右移，sub_1B90B(游標, 9／0x0F) 換框色
鍵 == 0x0D 或 word_2DF20 → 收工
收工：把那一列畫回 3、記下 word_39A56 ＝ 選
      回傳 ([0x2DAE + 圖示游標] << 8) | 選
```

**未選的列是顏色 3、選中的是 0x0F**，這與資料頁其他清單同一套。回傳值把「圖示列
選到哪一格」放在高位元組，所以物品頁那邊比的 `選 >> 8 == 0x0F` 是圖示，不是列號；
回 `0xFFFF` 代表玩家按數字換了角色，整頁重畫。

### 選到一格之後（`部分`）

`sub_18857(清單編號)` 先照那一格的內容組出圖示列（`sub_11703` 一個一個加，
`sub_11722(0)` 讓玩家選），再依選到的圖示分頭做事：

```
一定有 0x0F（U-TURN，remake 的 IconUTurn）
選 != 0x0A 且 [byte_37D04] & 1        → 加 0x16
選  > 0x0A 且 [byte_37D04] & 3 == 2   → 加 0x10
選 == 0x0A 且 [byte_37D04] & 3 == 3   → 加 0x1C
隊伍不只一人（word_2DF2A != 1）        → 加 0x0E
一定有 0x15
選  < 0x0B                            → 加 0x14
[byte_37D06] / 16 == 0x0A             → 加 3
```

`byte_37D04`／`byte_37D06` 是剛才抄進 DGROUP+0x9E28 那十六個 byte 的 `+0x0C`
與 `+0x0E`——也就是那件東西的種類與部位。選到 U-TURN（或滑鼠那一路）就回上一層；
選到別的圖示會把 `byte_2DF50` 設成 1，物品頁那邊看到它就整頁重畫。

跳表（`0x18C94`）與每一條做的事：

| 圖示 | 出現條件 | 動作 | 訊息 |
|---|---|---|---|
| 0x0F | 一律 | 回上一層 | — |
| 0x16 | 不是 WEAPON 那一格，且 `+0x0C` bit0 | **拿到手上**：搬進 `0x30` | — |
| 0x10 | 背包那六格，且 `+0x0C` 的低兩位元 ＝ 2 | **穿上**：`sub_157C6` 先檢查合身，過了才搬進 `0x100 + 部位 × 16` | 不合身印 0x27 `Too small to wear!` |
| 0x1C | WEAPON 那一格，且 `+0x0C` 的低兩位元 ＝ 3 | **掛到腰帶**：搬進 `0x190` | — |
| 0x0E | 隊伍不只一人 | **給隊友**：列出隊伍、等 `'1'`…`'6'`，找對方第一個空背包格 | 0x28 `Give to whom?`／滿了 0x29 `Their backpack is full!`／成功 0x2A `The Object is traded!` |
| 0x14 | 清單編號 < 0x0B（穿戴欄或手上） | **放回自己的背包**：找第一個空的 `0xA0`…`0xF0` | 滿了 0xD3 `Your backpack is full!` |
| 0x15 | 一律 | **丟掉**：問過才把那十六個 byte 清成 0 | 0xD1 `Are you sure?` → 0xD2 `It is dropped!` |
| 3 | 那件東西的部位 ＝ 10 | **吃掉**：畫一個 (102,87)–(256,106) 的框、`sub_15896` 把飢餓度 `char[0x9F]` 減掉 `rec[11]`，再把那一格清成 0 | 0xC6（`sub_15896` 自己講的那一句） |

搬東西一律走 `sub_18CD5(來源, 目標)`；穿上時的目標是
`0x100 + (+0x0E 的高 nibble) × 16`——**部位就寫在那件東西自己身上**，
與商店那一側的 `position` 是同一個欄位（RE-075）。

這張表順帶回答了先前的疑問：**「買來的武器放進哪一格」不是由商店決定的**。
玩家在這一頁自己把東西拿到手上（0x16 → `0x30`）或掛到腰帶（0x1C → `0x190`），
兩格因此各有各的入口。

### 明細與合身檢查是商店那兩支（`已證實`）

進 `sub_18857` 之前的 `sub_153FF(8)` 就是**商店的商品明細**（RE-075 已經解過並
實作成 `Inn.Detail`），只是換一個模式參數；穿上時的 `sub_157C6` 是同一節解過的
**合身檢查**（該有的尺寸 ＝ 骰底 × 部位係數 × 體型 / 100），部位 10 那一條的
`sub_15896` 是酒館「當場吃掉」——`char[0x9F] -= rec[11]`，也就是**食物**。
三支都已經在 remake 裡。

### 對過原版畫面（`已證實`）

新增 oracle 情境 `town-sheet-items`／`town-sheet-party`
（`tools/dosbox_character_ui_oracle.py`），實跑原版走到這一頁。輸出在
`workplace/observe/sheet-items2/`（85 個去重畫格、19 個檢查點）。對上的有：

- **清單那十七列**與名稱、位置（右邊窄欄）、反白色都相同。
- **左上角那個小框**：`TORSO:`／`PLATEMAIL T`／`7-17    208` 三行，畫在 y = 40
  ——正是 `0x124` 表裡「種族 3、第 1 列」那一格。
- **選中之後的動作圖示列**：Platemail T 在 TORSO（種類 Wear）算出來是三格
  ——U-TURN、丟掉、放回背包，與畫面上一致。
- **明細**：`TYP:WEAR  POS:TRSO` / `FAT:7-17  ENC:208` / `GC :1680  CND:NEW`，
  與商店那一支同一個版面，只是**整段大寫**（資料頁的 `word_2DF54` 旗標，RE-074）。
- **空格那一句**：`YOU HAVE NOTHING ON YOUR BODY!`，畫在大框裡。

抓到三處 remake 與原版不同，兩處已經改掉：

1. 物品與隊伍那兩頁是**換頁**，不是蓋在資料頁上——原版按下去之後屬性與武器框
   都不見了。
2. 明細沒有轉大寫。
3. 背景那一張木屋內裝沒有畫。

### 背景是 KOLPICS 那三張（`已證實`）

`sub_1103F(n)` 依編號分到三種檔名（`kol%s`／`twn%d%s`／`town%d`），而且會先把 n
折算一次：`n < 0x24` 就減 0x1C、`n == 0x64` 換成 0x0D。折算之後 ≤ 5 或 ≥ 0x0C 的
走 `kol%s` ＋ 模式後綴 ＝ **KOLPICS**。所以：

| 呼叫 | 折算後 | 貼圖矩形（byte 欄 × 掃描列）| 尺寸 | 對到的 PNG |
|---|---:|---|---|---|
| `sub_1103F(0x20)` | 4 | (2,3)–(0x26,0x9E) | 288×155 | `kolpics-004` |
| `sub_1103F(0x21)` | 5 | (2,3)–(0x26,0x50) | 288×77 | `kolpics-005` |
| `sub_1103F(0x64)` | 0x0D | (2,0x50)–(0x26,0x9E) | 288×78 | `kolpics-013` |

**三張的尺寸與矩形逐一相符**。`word_2DF2C` 非零時畫 0x21 ＋ 0x64（木屋內裝的上下
兩半），為零時改用 0x20 那一張整張；`word_2DF2C` 是所在城鎮編號、野外為 0（RE-150）。

接上去之後 remake 這一頁與原版畫格 `frame-076` 的差異降到 5.7% 的像素，再把清單
換成大字（`word_2DF18` 進這一頁時是 1，只有小框那一段才切成 0）之後降到
**3.7%**（320×200 裡 2,396 點）——**清單那十七列現在是逐點相同的**。

剩下的差異集中在兩處：立繪腳邊那一帶（y 125…149）與圖示列那一列（y 150…174）。
前者還沒查；後者至少有一個已知原因——白框的預設位置：原版 `sub_11722(1)` 把游標
放在第二格，remake 放在第一格，因為 remake 的 Enter 是「按下白框那一格」，而原版的
Enter 由清單元件自己吃掉（同時是「選中那一列」與「按下白框」）。

### 還沒讀完的（`未知`）

剩下那 3.7% 的像素差在哪（立繪腳邊與圖示列那兩帶），以及圖示編號
0x10／0x14／0x15／0x16／0x1C 對到 KOLPICS 的哪幾張圖。

**remake 現行的偏差**：`Worn[9]` 目前當成「手上那件」在用（戰鬥的攻擊值、商店的
買賣與負重都綁著它），而原版那一格是 BELT、手上那件在 `0x30`。要對齊得連同這一頁的
搬移動作一起做，在那之前不動已經有收據的那一條（RE-075／RE-080）。

## RE-128：`MAGIC.0` —— 法術的參數字典

輸入與工具同 RE-070，另加原版 `Knights-of-legend/MAGIC.0`（1,268 byte）。
證據等級 `已證實`。

RE-121 解出法術編輯器（SCROLL 選單第 1 列）之後，還缺「十三個欄位的選項從哪來」。
`sub_18350` 把每一格拿去查 DGROUP `0x44B6`，而那個位址落在 BSS——載入映像只到
DGROUP+0x1A50。追寫入點的時候差點得到「零個寫入點、恆為零」的假結論：整份反組譯
裡 `44B6h` 出現 27 次全是讀取。**用線性位址再找一次才對**——DGROUP+0x44B6 ＝
`0x32386`，IDA 把它命名成 `byte_32386`，而開機那一支寫得清清楚楚：

```
sub_10000+536:
    sub_1A4FE("magic", 0, ds:offset byte_32386, …)   ; 0x1664 那個字串就是 "magic"
```

同一段前面幾行用同一支載入器把 `"koldata"` 的 payload 1 讀進 `byte_37D2C`
（＝ DGROUP+0x9E5C，UI 文字庫）——兩者是同一套。

### 這個檔案（`已證實`）

`MAGIC.0` 一個 payload、1,068 個壓縮 byte，用 `TOWN0` 那一套 LZW 解開得到
**4,097 byte**。緩衝 `byte_32386` 宣告 0x21D4 個 byte，容得下。

表的區塊以 0x100 為單位，字串位址存成低／高兩個 byte，換算是
**`低 + (高 − 8) × 256`**（高位那 8 是載入時的 segment 偏移）：

| 區塊 | 內容 | 已解出的值 |
|---|---|---|
| `0x000`／`0x010` | 欄位 0…4（CLASS）的選項 | None／Human／Elven／Dwarven／Kelden／Elemental／Giant／Legendary／Undead |
| `0x100`／`0x110` | 欄位 9（STAT）的選項 | None／Strength／Quickness／Foresight／Intellect／Fatigue／Body／Off. Skill／Def. Skill |
| `0x260`／`0x290` | 欄位 0x0B／0x0C 的選項 | 骰式字串：`1-3`、`2-6`、`3-9`…`8-24`、`1-4`…`8-32`、`1-6`… |
| `0x400`／`0x500` | 欄位 5…8（SUBCLASS）的選項，一組 16 筆、依高 nibble 分組 | 含 `All` |
| `0x600`／`0x700` | 每個值的**金冠**成本（16-bit）| Golem 100、Salamandar 400 |
| `0x800`／`0x900` | 每個值的**冒險點數**成本（16-bit）| Golem 50、Salamandar 200 |
| `0x120`…`0x150` | `+0x0C` 那一格自己的兩種成本 | `0`／`50`／`70`／`60`／`40`／`90`／`100`／`80`／`80`，兩種資源同額 |
| `0x200` | 骰式選單第 n 項寫回記錄的值 | `0x00`、`0x10`…`0x70`、`0x02`、`0x12`… |
| `0x240`／`0x248` | 骰數的兩種成本（單 byte）| `20`／`40`／`80`／`120`／`160`／`200`／`240`／`250` |
| `0x250`／`0x258` | 骰面的兩種成本（單 byte）| `20`／`40`／`60`／`80`／`100`／`120`／`140`／`160` |

所以法術的「種族」「屬性」「骰式」這些名稱**不在 KOLDATA 裡，而在 MAGIC.0**
——這個檔案先前從來沒有被解過，remake 也沒有讀它。

### 每一段的實際內容（`已證實`）

`tools/extract_magic.py` 抽出來、`tools/verify_magic_dictionary.py` 對過答案：

- **CLASS**（九筆）：None／Human／Elven／Dwarven／Kelden／Elemental／Giant／
  Legendary／Undead。
- **SUBCLASS**：**依 CLASS 分組**——Human…Kelden 那四組是清一色的 `All`，
  Elemental 是 Golem／Sylph／Djinn／Salamandar，Giant 是 Goblin…Mist Giant 十二隻，
  Legendary 是 Minotaur…Walbar 八隻，Undead 是 Gremlin／Ghoul／Zombie／Skeleton。
  **二十八個名字裡二十七個一字不差地出現在 `monsters.json` 的三十二隻裡**，
  唯一的例外是原版自己的拼字不一致：`MAGIC.0` 寫 `Salamandar`、`TOWN0` 的怪物表
  寫 `SALAMANDER`。所以 CLASS／SUBCLASS 是「這個法術對哪一類、哪一種怪物有效」。
- **STAT**（九筆）：None／Strength／Quickness／Foresight／Intellect／Fatigue／
  Body／Off. Skill／Def. Skill。
- **骰式**（四十八筆）：`1-3`、`2-6`…`8-24`、`1-4`…`8-32`、`1-6`…每八筆一組。
- **成本**：索引就是那一格的整個 byte（高 nibble ＝ CLASS、低 nibble ＝ SUBCLASS）。
  對 Golem（0x51）要 100 金冠 ＋ 50 點冒險點數，對 Salamandar（0x54）要 400 ＋ 200
  ——**越強的怪物，讓法術對它有效就越貴**。這是唯一兩種資源不同額的一張表；屬性、
  骰式與射程那三張兩邊都一樣，所以只有這一張分得出誰是誰。

### 法術編輯器那一頁（`已證實`）

`sub_178E0` 掃十六個法術槽，有名字的列成清單（`sub_1AAE8`），選中的那十六個
byte 抄進工作副本 DGROUP `0x9E28`；副本後面十三個 byte（`0x9E38` 起）是每一欄
的顏色，游標停著的那一欄是 3、其餘 `0x0F`。上下左右在 0…12 之間繞圈
（`0x17ABD`／`0x17AE5`），滑鼠點擊由 `0x17B03` 那一段換算成同一組編號。

| 欄位 | 記錄位移 | 選單來源 | 造價 |
|---|---|---|---|
| 0 | `+0x00`…`+0x07` | `sub_1B5C8` 收 12 個字，`sub_1C0F6` 打包 | 免費 |
| 1…4 | `+0x08`…`+0x0B` 高 nibble | `0x000`／`0x010`（CLASS）| 整個 byte 查 `0x600`／`0x800` |
| 5…8 | 同四格低 nibble | `0x400`／`0x500` 的第「高 nibble」組 | 同上（同一格只算一次）|
| 9 | `+0x0C` | `0x100`／`0x110`（STAT）| `0x120`（金冠）／`0x140`（點數）|
| 0x0A | `+0x0E` 的 bit7 | KOLDATA 0x50／0x51（`Short`／`Long`）| `100 × 值 + 100`，兩種同額 |
| 0x0B | `+0x0D` | `0x260`／`0x290` 的前 24 項 | `sub_18296` 兩張表相加 |
| 0x0C | `+0x0E` | 同表全部 48 項 | 同上 |

畫面版面寫在 KOLDATA 記錄 `0x4D` 裡，那一筆自己帶座標：`CLASS`／`SUBCLASS`
在 y=0x36、`STAT`／`RANGE DUR  DMG` 在 y=0x68、`Adventure Point Cost..` 與
`Gold Crown Cost.......` 在 y=0x82。所以欄位 0x0A 在這一頁上叫 **RANGE**——
同一個 bit 在戰鬥那邊決定施法前選不選格子（RE-012），在這裡是射程遠近。

三件跟著證實的事：

- 屬性落在 3…6 時持續回合那一欄連畫都不畫（改印 KOLDATA `0x52` 的 `----`），
  那一欄的錢也不收（`0x1869E`…`0x186CA`）。
- 骰式寫回只換中間六個位元：`and 0x81` 之後 or 上 `[0x200 + n]`，bit0 與 bit7
  留給別人（`0x180FC`…`0x1811B`）。
- `0x200` 那張表順帶交叉驗證了戰鬥的骰面表：`sub_18296` 印的單顆上限是
  `[DGROUP 0xD4 + i] + 1`，而 `MAGIC.0` 的骰式字串是 `1-3`／`1-4`／`1-6`／
  `1-8`／`1-10`／`1-12` 六組——`{2,3,5,7,9,11}` 加一逐項對上，與
  `internal/battle` 的 `diceSides` 同一張表。

離開時（`0x18122`）問 KOLDATA `0x4A`「Record changes in Spellbook?」，答應就
先比金冠、再比冒險點數，兩關都過才扣款並把十六個 byte 蓋回記錄。訊息與扣的資源
是對得上的：金冠不夠印記錄 `0x56`（`"Sorry, not enough gold crowns!"`），點數不夠
印記錄 `0xD0`（`"Sorry, not enough Adventure Points!"`）。

**哪一張成本表是哪一種資源，由這一段的比較對象決定，不是由畫面上的標籤。**
`0x600`／`0x700` 加總的那個值拿去跟 `sub_14CCF` 讀出來的金幣比（`0x18173`），
`0x800`／`0x900` 那個跟 `sub_14427(0x27)` 比——而 `sub_14427(n)` 讀的是角色記錄
`[n-1]`（高）`[n]`（低）的 16-bit 大端，`0x27` 就是 `ADVENTURE_OFFSET` ＝ `0x26`
那一欄。

跟著要說的是：**原版畫面把那兩行的標籤印反了。** `Adventure Point Cost..` 那一行
印的是 `word_2FBBC:BE`（金冠，`0x18702`），`Gold Crown Cost.......` 那一行印的是
`word_2FB48`（冒險點數，`0x18736`），而扣款與那兩句訊息都照真正的資源走。
remake 照原樣畫。

### 勘誤：欄位 0 是法術名稱，不是第五個目標類別

先前把記錄 `+0x07` 的高 nibble 當成「第五個目標類別」，理由是編輯器有十三欄
而護符只有四格。倒完 `sub_178E0` 之後推翻：欄位 0 走的是 `sub_1B5C8` 文字
輸入那條路，`sub_18350` 的造價也只累加四格護符。

`+0x07` 的高 nibble 是 5-bit 打包名的尾巴。原版名冊唯一那筆法術的記錄開頭是
`bb`，高 nibble ＝ 11 個字元（Vartwelyrmi），字元佔 bit 4…58，最後一個字元的
低三位正好落在 `+0x07` 的高 nibble——所以那裡讀出來的 `2` 是 `i` 的一部分，
不是 Elven。

### 教派准哪幾類（`已證實`）

欄位 1…4 選 CLASS 時 `[0x1CF4 + 0x60 + 選項]` 是零就不准，改印 KOLDATA `0x4B`
＋ `0x4C` ＋ 教派名（`0x17FB1`…`0x18043`）。那個 `0x1CF4` **就是建築 payload
的緩衝**——同一支在 `0x17684` 用 `[0x1CF4 + 0x100]` 讀這一棟賣的八筆法術，而
RE-121 早就證實法術在 payload `0x100` 起。所以允許表接在教派記錄（`+0x50`，
十六個 byte）後面的 `+0x60`，一類一個 byte。

抽出來六個教派剛好把八類分完，零重疊零遺漏：

| 教派 | 智力門檻 | 准的類 |
|---|---:|---|
| Blue Gem | 90 | Dwarven、Kelden |
| White Pearl | 100 | Human、Elven |
| Secret Storm | 100 | Giant |
| Dark Stone | 100 | Undead |
| Red Mist | 110 | Elemental |
| Black Onyx | 120 | Legendary |

門檻由低到高剛好對著目標由弱到強。原版名冊裡 Warder 的教派是 Black Onyx，
他身上那筆 Vartwelyrmi 用的正是 Legendary／Blom——獨立的交叉驗證。

### 連帶更正 RE-121：買完法術直接離開 SCROLL

抄完那十六個 byte 之後 `sub_17318` 就 `retf`（`0x178DA`），畫面回到建築的招呼語。
要再買一筆得重按 SCROLL。原版對拍的畫格與反組譯一致；remake 原本回清單，已改。

### 同狀態驗證（`已證實`）

原版與 remake 走同一條玩家路徑：名冊第 14 名 ddduhh 從特羅斯班客棧走 78 步到
巫師塔，入會 500、買下 Daynalon 340，再按一次 SCROLL 進編輯器。
收據 `docs/verification/remake-parity/receipt-town-spell-edit.json`：整頁
320×200 逐點比對，**允許區之外零像素差異**，兩個允許區是原版的滑鼠游標與
底圖第 145 列那排網點。

畫面因此驗到三件先前只有反組譯支持的事：欄位 0 是法術名稱而且置中（游標停在
上面所以是紅字，其餘是黑字——這一頁的底圖換過調色盤，EGA 索引 3 與 0x0F 量出來
是亮紅與黑）；Body 這個屬性不吃持續回合，DUR 那一欄印 `----`；名字置中的算式是
「字數**加一**」再折半（`0x183A3` 數長度的迴圈先取再進位）。

### 連帶更正 RE-126／127：資料頁那兩頁

同一輪對拍把物品與隊伍立繪那兩頁也對完了，四處更正：

- **`sub_1BA9D` 是複合的**：`sub_1B779` 填內部、`sub_1B6DC` 畫框、`sub_1B7E9`
  投影。所以用它畫的每一個框都自帶一圈四像素的黑帶（右邊 `x1+4…x2+4`、
  下面 `y2+1…y2+4`），物品頁左上那個小框與兩頁的外框都少了它。
- **`sub_1103F(0)` 是整頁圖**，不是把框內填黑：它蓋掉整個旅店畫面，連頂端的
  隊員格都不留。
- **隊伍立繪那一頁的圖示列縮成一格 SPACEBAR**：那一頁不是選單，`sub_18D61`
  收尾就是 `sub_144C3`。
- **腰帶那一格另外橫放在畫面左下角**（`0x19585`…`0x1969B`）：圖庫與手上那件
  相同，但位置不查 `weapon_pos`——x 固定在第 2 個 byte 欄、下緣固定在第 153 列。
  **只有 dx 是 0 時才畫**，所以隊伍那一頁看不到它。RE-126 當時判斷「組出來的
  檔名在原版資料裡不存在」，原版畫面推翻了這一項：Theodoric 的 `+0x190` 是
  Greatsword，畫面上那把劍就橫在他腳邊。

兩頁因此都整頁對到允許區外零像素差異（收據 `receipt-town-sheet-items.json`、
`receipt-town-sheet-party.json`）。

### 還沒做的

兩個各一像素等級的未解項，都已經明列在收據的允許區裡：

- 法術編輯器的底圖第 145 列：抽出來的 KOLPICS 那張整頁圖在這一列有交錯網點，
  原版執行時是純白。只差那一列、只差網點的其中一相，與這一頁畫的東西無關。
- 物品頁外框左緣第 7 列的一個灰點：原版那一格畫的是木屋背景的灰而不是外框的青，
  整條左緣只有這一格如此。

## RE-129：攻防技能的罰值與疲勞的分母——RE-122 兩個洞都填掉了

輸入同 RE-070（`KOLTOWN-unpacked.EXE`，SHA-256
`01f6f9a95c4adf8e9da59fa83bae57aa282e5576767b41bfc2f23302aeb9d1d2`）。
新探針 `tools/ida_probe_koltown_skill_penalty.py`
（`workplace/analysis/koltown/skill-penalty-private.json`）。證據等級 `已證實`。

RE-122 把兩件事各推進一半就停住：疲勞的分母是「力量 ＋ 本體記錄裡某一格」，
效果 7／8 是「把某兩個全域各減十倍」。兩個都缺同一件東西——**那些全域是什麼**。
補法是把取用點一起倒出來，而不是繼續盯著寫入點看。

### `word_34A12` 是攻擊技能、`word_32380` 是防禦技能（`已證實`）

`sub_26AC2(i)` 是「這一刻的攻防技能」那一支，三個呼叫點全在攻擊結算裡
（`0x26df4`、`0x27242`、`0x2747f`）：

```
sub_26AC2(i):
  word_32380 = word_34A12 = 0
  sub_22229(i) 非零（＝敵人）：
      sub_26C5F(0x17)                       ; 從本體記錄讀兩個大端 16-bit
      word_34A12 = word_34A12 × word_3B26A ÷ 5
      word_32380 = word_32380 × word_3B26A ÷ 5
      sub_26CD5(i)
  否則（＝隊員）：
      在本體記錄 +0x52 起四筆、一筆 13 byte 裡找 [本體 + 0x3D]
      找到第 k 筆 → sub_26C5F(0x53 + 13k)、sub_26CD5(i)
```

`sub_26C5F(off)` 把 `[本體 + off]`、`[本體 + off + 1]` 併成大端 16-bit 放進
`word_34A12`，`off + 2`、`off + 3` 那一組放進 `word_32380`。怪物記錄 `+0x17`
起正是攻防技能各一組（`tools/extract_monsters.py` 的 `SKILL_OFFSET`），
`word_3B26A` 就是遭遇的等級——remake 早就照 `攻擊技能 × 等級 ÷ 5` 算了
（`internal/battle/state.go`）。隊員那一側找的是「手上那件武器屬於哪一列」，
四列的攻防值同 RE-080。

取用點在 `sub_26D76:0x26E1C`：`word_3237C = word_34A12 + [參戰者 + 0x08]`，
也就是 remake 的 `AttackValue()` 那一行「力量 ＋ 攻擊技能」。

### 所以 `+0x2E`／`+0x2F` 是攻防技能的罰值（`已證實`）

```
sub_26CD5(i):
    word_34A12 -= [參戰者 + 0x2E] × 10      ; 夾在 0 以上
    word_32380 -= [參戰者 + 0x2F] × 10      ; 夾在 0 以上
```

`sub_26AC2` 每次要用都重算一遍，所以那兩格不改記錄裡的技能本身，是**每次取用時
才折算的罰值，一點抵十**。對照 `MAGIC.0` 的屬性表（None／Strength／Quickness／
Foresight／Intellect／Fatigue／Body／**Off. Skill**／**Def. Skill**，RE-128），
第 7、8 項正是這兩個——效果編號與屬性名一一對上。

**全庫掃描確認沒有第二個寫入點。** 直接以 `[reg+2Eh]`／`[reg+2Fh]` 觸碰參戰者
記錄的指令只有 `sub_26CD5` 那兩條讀取（正對照：這兩條必須出現，否則是掃描有洞）。
法術寫進去的路徑是 `0x287E2` 那條泛用的 `mov [bx], al`，`bx` 由 `0x12A4` 表
算出來，字面上看不到 `2Eh`。而法術過期時把屬性搬回來的 `sub_2198A`（隊員）與
`sub_2215A`（敵人）只寫 `+0x07`…`+0x0C`——**罰值不會隨法術過期還回來**，
一整場都算數。

### 原版沒有為罰值那兩格把正負反過來（`已證實`）

`0x2878E` 那一段對六個欄位一視同仁：

```
施法者 [+0x27] 非零（負面）→ 值 −= 強度，夾在 0 以上
零（正面）                 → 值 += 強度，夾在 0xFF 以下
```

而效果 5 的疲勞（`0x286AB`）**有**反過來（負面是加、正面是減）。所以照原版跑，
「正面」的法術把罰值加上去＝把對方的攻防技能扣掉強度的十倍，「負面」的法術反而是
把罰值減回來（本來就是 0 的話什麼都不會發生）。這是原版自己的正負錯置，
remake 照抄，不代它修。

順帶：效果 5 那一段的下限檢查是死碼——`mov ax, 322Eh` ／ `cmp ax, 0` ／ `jb`
比的是**位址常數**而不是那一格的值，`jb` 永遠不成立，所以疲勞減得到負數。
RE-100 記的「減不到零以下」要更正。

### 疲勞的分母是「力量 ＋ 健康」（`已證實`）

`sub_21AC4` 寫分母的那兩條：

```
敵人：[0x1C50 + 2i] = [參戰者 + 0x08] + [本體 + 0x15]
隊員：[0x1C50 + 2i] = [參戰者 + 0x08] + [本體 + 0x20]
```

`+0x08` 是力量。`[本體 + 0x15]`（怪物）與 `[本體 + 0x20]`（角色）在同一支的下一段
又以 `word_39A4E` 的身分參與體力總量：`[參戰者 + 0x10] = ([參戰者 + 0x0B] ＋
那一格) ÷ 2`，再依 15%／20%／30%／15% 拆成六個部位的上限。**那一格是健康**：
怪物記錄的 `STAT_OFFSETS` 已列 `+0x15` 是 health，角色記錄的 `0x1D + 3` 是健康。
RE-122 擔心的「`+0x20` 在 RE-116 讀成手上的武器」是兩份不同的記錄——`+0x20` 這個
位移在怪物記錄裡是武器、在角色記錄裡是健康，兩邊都沒錯。

### 順手解出的一格：每回合的時間額度

`sub_236AB` 算 `word_30D06`＝`word_2FBB6`：

```
dmg  = [參戰者 + 0x0E]                       ; 累積傷害
free = [參戰者 + 0x10] − dmg                 ; 昏迷門檻還剩多少
word_30D06 = [0x1C50+2i] + [0x1C50+2i] ÷ 2 − [0x322E+2i] − dmg × 10 + free × 2
```

（除法先做再相加，不是乘 1.5。）疲勞越高、傷得越重，這一回合能做的事越少。
remake 這一側還沒接。

### remake 這一輪接上的

- `Actor` 加 `SkillPenaltyOff`／`SkillPenaltyDef` 兩格。
- `Actor.OffenceSkill()`／`DefenceSkill()`：技能減罰值乘十，下限 0；
  `AttackValue()` 與 `DefenceValue()` 改用它們。
- `castStat` 的效果 7、8 不再是 `default: return`，照泛用那一段寫進罰值。

疲勞那一條鏈（效果 5、`word_2FB4A`、每回合衰減、休息回復三成）證據已經齊，
但要動到攻擊結算的數字，另外排一輪。

## RE-130：`[0x322E + 2i]` 不是累積傷害——remake 的 `Injury()` 對錯了兩組值

輸入同 RE-070。新探針 `tools/ida_probe_koltown_fatigue_source.py` 與
`tools/ida_probe_koltown_fatigue_readers.py`（輸出
`workplace/analysis/koltown/fatigue-source-private.json`、
`fatigue-readers-private.json`）。證據等級 `已證實`。

RE-129 定下分母是「力量 ＋ 健康」之後，`sub_23683` 那條式子與 remake 的實作對不
起來：remake 把它寫成 `50 × 累積傷害 ÷ 昏迷門檻`，也就是參戰者記錄的
`+0x0E ÷ +0x10`。**那是兩組不同的東西**：

```
[0x1C50 + 2i] = [參戰者 + 0x08] + 健康        ; 力量 ＋ 健康      （0x21B3B／0x21B6C）
[參戰者 + 0x10] = ([參戰者 + 0x0B] + 健康) ÷ 2 ; (體型 ＋ 健康) ÷ 2 （0x21C39）
```

分母既然不同，分子也得重查。判準是**誰在寫它**。

### 全庫掃描：`[bx+322Eh]` 的每一條指令（`已證實`）

正對照是 `sub_23683` 的讀取與 `sub_21AC4` 的歸零，兩條都在結果裡，所以這份清單
是掃到的、不是掃不到：

| 位址 | 動作 |
|---|---|
| `0x21B86` | 開打時歸零 |
| `0x286D3`／`0x286E6`／`0x286FB` | **法術效果 5**：負面加、正面減（下限那段是死碼）|
| `0x20B0B`／`0x20B1B` | 休息：`× 7 ÷ 10` |
| `0x20D6E`…`0x20D88` | 每一手收尾：`−= word_30D06 ÷ 10`，夾在 0 以上 |
| `0x23694` | `sub_23683` 讀它算比例 |
| `0x23323`／`0x2372C` | 戰鬥狀態列與時間額度讀它 |

**傷害落到身上那一支（`sub_277F4`）不在名單裡。** 它寫的是 `[bx+0Eh]`（累積傷害）
與對手的 `[bx+1Fh]`／`[bx+20h]`。所以 `[0x322E + 2i]` 與累積傷害是兩個獨立的累計：
前者只有法術效果 5 會加，另外靠每一手的時間額度衰減、休息再減三成——它就是
`MAGIC.0` 屬性表第 5 項的 **Fatigue**（第 6 項 Body 對應的正是「選部位」那個效果，
兩項一起把這張表釘死）。

### 所以 `word_2FB4A` 是疲勞比例，不是傷勢比例（`已證實`）

`word_2FB4A = 50 × 疲勞 ÷ (力量 ＋ 健康)`。全庫掃它的讀取點（各帶前後文）得到
六個地方，remake 都有對應的實作，**位置全對、值全錯**：

| 位址 | 原版的式子 | remake |
|---|---|---|
| `0x1EFFF` | 規劃鍵值 `−= 鍵值 × 比例 ÷ 200` | `PlanKey` |
| `0x1FD90` | 執行鍵值：快捷 `−= 快捷 × 比例 ÷ 200` | `execution.go` 的排序鍵 |
| `0x26E61` | 攻擊值 `−= 攻擊值 × 比例 ÷ 200` | `AttackValue` |
| `0x2729B` | 防禦值 同上 | `DefenceValue`／`MissileDefenceValue` |
| `0x274C6` | 力量加成 `× (70 − 比例) ÷ 100` | `DamageRoll` |
| `0x20D9A`／`0x2374C` | 比例 ≥ 100 印力竭；敵人 AI 拿它比撤退門檻與 49 | `ai.go` |

remake 這六處都傳 `Injury() = 50 × 累積傷害 ÷ 昏迷門檻`。**後果是傷得越重打得越差，
而原版沒有這一條**——原版只有 `累積傷害 × 10` 那個線性項（remake 也有，
`a.Damage*10`）。疲勞在沒有人施效果 5 的法術時是 0，那五條乘法項因此全部消失。

### 每一手的衰減要整套時間額度才接得起來

`0x20D40` 那一段是：`word_30D06` 為負就加倍、否則折半，然後
`疲勞 −= word_30D06 ÷ 10`，夾在 0 以上。負的額度會讓疲勞**上升**——那是負重與
重傷的回饋迴路。但 `word_30D06` 由 `sub_236AB` 在這一手**開始**時算好，
`0x20B22` 到 `0x20D40` 之間那五百多個 byte 才是花掉它的地方，而 remake 沒有時間
額度這個系統。所以這一項先不接，缺口寫在 SPEC-012。

休息那一條倒是接得起來：`[參戰者 + 0x2D]` 為零（這一手沒挨打）而且指令碼是 5
（`CmdRest`）就 `疲勞 = 疲勞 × 7 ÷ 10`，而且**跳過**那一段衰減。

## RE-131：一手的時間額度，以及力竭會當場放倒人

輸入同 RE-070。新探針 `tools/ida_probe_koltown_time_allowance.py`（輸出
`workplace/analysis/koltown/time-allowance-private.json`）。證據等級 `已證實`。

RE-130 把疲勞的來源縮到兩條：法術效果 5，以及每一手收尾的
`疲勞 −= word_30D06 ÷ 10`。當時判斷後者「要整套時間額度才接得起來」而擱置——
**那個判斷太保守**。把 `word_30D06` 從算出來到被讀掉那一整段倒出來之後發現，
它不是行動點數，沒有任何地方拿它當「還能不能動」的閘門；它只是一個**每一手結算
一次的計量**，唯一的去處是疲勞與敵人 AI 的權重。所以接得起來。

### 額度怎麼算、怎麼花（`已證實`）

`sub_236AB` 在一手開始時算好（`word_30D06` 與 `word_2FBB6` 拿同一個值）：

```
free = [參戰者 + 0x10] − [參戰者 + 0x0E]              ; 昏迷門檻 − 累積傷害
word_30D06 = [0x1C50+2i] + [0x1C50+2i] ÷ 2 − [0x322E+2i] − 累積傷害 × 10 + free × 2
```

接著三個地方從裡面扣：

| 位址 | 扣掉 |
|---|---|
| `0x20B40` | 這一手挨的傷（`+0x2D`）× 5 |
| `0x20BC0` | `word_2F940`＝指令成本 × 速度 ＋ 姿態乘數 × 負重（`sub_251B0`／`sub_268D4`）|
| `0x20D1E` | 施法那一手的成本（`0x20BCE`…，只在指令碼 `0x0D` 時）|

指令成本的索引在 `0x20B4A`：移動與騎乘移動 0、射擊 9、徒手 8、武器攻擊查
`[0x10B2 + 攻擊選項]`，其餘 0。姿態乘數在 `sub_268D4`：移動查
`[0x10E4 + (攻擊選項 − 0x3C)]`（為負當第 5 格）、下馬固定 2、武器與徒手查
`[0x10BE + 防禦選項]`，其餘 1；騎著再加倍。四張表一次倒出來，邊界互相接得起來
（`0x10C6` 那一張正好是 RE-081 已知的 `01 01 02 04 08 10 20 40`，當正對照）：

```
0x10B2 指令成本    00 0F 07 07 07 06 06 06 08 08 08 00
0x10BE 姿態乘數    00 02 01 02 02 02 02 00
0x10E4 移動乘數    02 03 06 02 04 04
0x10EA 護符成本    64 C8 96 FA 00 00 FA 50 C8 00 00 78 64 00
0x10F8 效果成本    00 78 96 8C 82 C8 C8 64 64 00
0x1102 骰式成本    1E 32 46 5A 6E 82 D2 00
```

施法的成本（`0x20BCE`…`0x20D1E`）：把法術那 16 個 byte 複製到暫存區，四格護符裡
挑 `[0x10EA + 高 nibble]` 最大的那一格，加上它的低 nibble 乘十六、
`[0x10F8 + 效果]`，再加「骰數加一 × `[0x1102 + 骰面碼 + 1]`」；要選目標格的法術
（強度碼 bit 7）把後面那一項加倍。**骰面碼 7（99 面）查的是表尾之後那一個
byte**——攻擊選項修正表 `[0x110A]` 的第一格 `0x46`。原版讀出界，照抄。

最後（`0x20D30`）：`+0x1E` 非零（騎著）才做「額度為負就加倍、否則折半」，
沒騎的直接用原值，然後 `疲勞 −= 額度 ÷ 10`，夾在 0 以上。

**額度為負時疲勞會上升**，而額度裡有 `− 累積傷害 × 10`，所以傷得越重疲勞漲得越快，
疲勞本身又再扣額度——這就是「受傷 → 疲勞 → 撤退」那條迴路。沒有它，
`FatigueRatio()` 一整場都是 0，RE-081 那一整套撤退判斷是死碼。

### 力竭不是印一句話而已（`已證實`）

`0x20D9A`：`word_2FB4A ≥ 100` 就走 `0x20DA4`——先印行動者的名字，再依身分印一句：

| 記錄 | 原文 | 誰 |
|---|---|---|
| 0x11C | `collapses from exhaustion!` | 隊員 |
| 0x11D | `dies from blood loss!` | 怪物，本體記錄 `+0x10` 的 bit 7 為零 |
| 0x11E | `shatters into pieces!` | 怪物，bit 7 非零 |

然後 `[參戰者 + 0x11] = [參戰者 + 0x13] = 0xFF`、`[參戰者 + 0x25] = 0`，
再 `sub_269BA`、`sub_223C0`（重畫戰場）、`sub_1C1BF`、`sub_1B100(5)`。
`+0x11`／`+0x13` 是頭與胸——**力竭當場倒下**，與被打倒同一個結果。

`+0x10` 這一格三十二隻裡只有 SKELETON 是 `0x80`；CYCLOPS、CLIFF TROLL、SLEDGE、
MIST GRUB 是 `0x01`（低位的語意還沒解），其餘全零。所以只有骷髏會「碎成一地」。

### remake 這一輪接上的

- `Actor.TimeAllowance()`、`commandTimeIndex`／`encumbranceMultiplier`／`CastTime`、
  `State.EndTurnFatigue`（`internal/battle/fatigue.go`）。
- `ActResult.Exhausted` 帶回力竭那一句的記錄編號，`cmd/kol` 接在這一手的訊息後面。
- `tools/extract_monsters.py` 補抽 `+0x10`（`flags` 與 `shatters`）。

### 兩個權重修正也跟著解開（`已證實`）

SPEC-008 把「部位權重對索引 < 2 或 == 6 的三項要乘 `word_2F940 ÷ word_30D06`」
列為不授權，理由是那兩個全域的語意未解。現在解了：

```
sub_251B0(a, b):  word_2F940 = a × 武器速度 + b × 負重
sub_2526C():      把「word_30D06 ÷ word_2F940」夾進 1/3…1
sub_2578F（攻擊式）：sub_251B0(15, 1) → 最後一項 × 額度 ÷ 花費      ; 只會壓低
sub_2590F（部位）  ：word_30D06 = word_2FBB6                        ; 先設回完整額度
                    sub_251B0([0x10B2 + 攻擊選項], 2)
                    索引 0、1、6 各 × 花費 ÷ 額度                    ; 1…3 倍
```

所以動作越貴、額度越少，命中部位越偏向那三項。兩支都接上了。

### 徒手拿的是穿戴品（`已證實`）

`sub_251B0` 在「`+0x22` 非零（這一回合規劃過了，RE-081）而且這一手是徒手」時，
速度那一項改從角色記錄取 `[0x0FD2 + 攻擊選項] + 0x100 + 0x0A`。往上追
`sub_26AC2` 的同一條分支（`0x26BDA`）才看清楚**那不只是速度**：`var_4` 是
「這一手用哪一件東西」的位移，接著 `0x26BFC` 起用它讀出種類、傷害碼與基礎傷害
（`word_34A16`／`word_30A76`／`word_34998`），也就是整組傷害骰。

`0x0FD2` 是 `00 50 60 00 40 10`，加 `0x100` 之後除以一格 `0x10`，得到的槽號對上
穿戴欄十格（HEAD／TORSO／LEGS／BODY／HANDS／FEET／SHIELD／NECK／RING／BELT，
RE-127）：

| 攻擊選項 | 槽 | 也就是 |
|---:|---|---|
| 1 | 5 FEET | 踢 |
| 2 | 6 SHIELD | 盾擊 |
| 3 | 0 HEAD | 頭槌 |
| 4 | 4 HANDS | 拳 |

四式與四格穿戴品一一對上——這本身就是這張表讀對了的證據。選項 0 在執行段就被歸零
（`0x2067C`），選項 5 用不到。

其餘幾種的 `var_4`：怪物拿本體記錄 `+0x20`（武器）或 `+0x70`（射擊，`0x26B43`），
隊員的武器攻擊拿角色記錄 `+0x30`（手上那件，RE-127）。

remake 因此加了 `Actor.UnarmedWeapon[6]` 與 `AttackWeapon(式)`：命中折半那一條、
傷害骰與額度的速度項都改從它取。

**怪物那一側沒有這個機制**（2026-09-10 以讀取監看證實，見
[那幾格根本沒被讀](20260910-monster-unarmed-slots.md)）：四式的 `var_4` 一律指向
本體記錄 `+0x20`（武器），把武器那一格整格清零也不改變。當初留的問題「同一張表
加 `+0x30` 落在 `0x30`／`0x80`／`0x90`／`0x70`／`0x40`，那幾格是什麼」——答案是
**那幾格根本沒被讀**，所以 `+0x80`／`+0x90` 越過 128 邊界那件事不會發生。
同一份探針對隊員跑正對照，四式各自落在 `+0x100` 起的四個槽，與上表逐項相符。

## RE-132：原版的亂數，以及拿 dosgolem 當 oracle 的第一步

輸入同 RE-070（`KOLTOWN-unpacked.EXE`，SHA-256
`01f6f9a95c4adf8e9da59fa83bae57aa282e5576767b41bfc2f23302aeb9d1d2`）。新探針
`tools/ida_probe_koltown_rand.py`（`workplace/analysis/koltown/rand-private.json`）。
證據等級 `已證實`。

### 為什麼要解這個

remake 的對拍一直卡在同一件事：**每改一次戰鬥數字，長路徑收據的固定按鍵序列就
作廢**，要用 driver 重生戰鬥段，一輪數小時。根本原因是兩邊的亂數沒有對應關係——
只能把某一次的結果凍成截圖，不能問「原版在同一個種子下會擲出什麼」。

### 原版那一支（`已證實`）

```
srand(n)   sub_2D526:  word_2F4D0 = n;  word_2F4D2 = 0        ; 種子是 32 位元，高 word 歸零
rand()     sub_2D538:  種子 = 種子 × 0x000343FD + 0x00269EC3
                       回 (種子 >> 16) & 0x7FFF
rand(n)    sub_1B5A8:  rand() % n + 1                          ; 回 1…n
```

`0x000343FD` ＝ 214013、`0x00269EC3` ＝ 2531011——就是 Microsoft C 那一支
`rand()`。32 位元乘法走 `sub_2DE8C`（長整數乘法 helper），高位 word 遮 `0x7Fh`
就是那個 `& 0x7FFF`。

播種只有一處：`_main:0x10010` 的 `int 1Ah` 取 BIOS tick，低 word 存進
`word_349AC`，`0x1013C` 推給 `srand`。tick 的低 word 落在 0…65535，
**與 remake 的 `-seed` 同一個空間**。全庫掃 `word_2F4D[02]` 只有 `sub_2D526`
與 `sub_2D538` 兩支碰它，沒有第三個寫入點。

### remake 之前用的是別的常數

`cmd/kol` 的 `lcg` 是 `1664525 / 1013904223`（Numerical Recipes 那一組），
而且取的是 `state >> 16` 沒有遮 15 位元。**兩邊的序列從來沒有對過。**
已改成 `internal/rng`，逐條照抄上面那三支。

### dosgolem：原版跑得起來

[dosgolem](https://github.com/wicanr2/dosgolem) 是無頭、決定性、可以 import 的
DOS 執行器。接法照它 README：`go.work` 接本機副本，`tools/go_docker.sh` 偵測到
旁邊有一份就唯讀掛在 `/dosgolem`，對拍測試放在 `-tags oracle` 之下。

| 量到的 | 值 |
|---|---|
| `KOLTOWN.EXE`（原版，自解壓）| 16,105 道指令之後跳進垃圾——解壓那一段沒跑對 |
| `KOLTOWN-unpacked.EXE` | **跑得動**：開了 13 個資料檔，`Unimplemented()` 是空的 |
| 位址映射 | `IDA()` 對 entry／`_main`／`rand`／`srand` 四處的 bytes 逐條相同 |
| `OnCall` | `_main` 1 次、`srand` 1 次（正對照過了）|
| 開機到等輸入這一段 | `rand` 與 `rand(n)` 都是 **0 次**——這是事實，不是 hook 沒掛上 |

最後一列先做了正對照才敢下結論：`_main` 與 `srand` 都觸發得到，所以「抽 0 次」
是原版真的沒抽（`internal/oracle` 的 `TestOnCallFires`、`TestBootDrawsNothing`）。

### 對拍的接法：強制呼叫，不等遊戲自己抽（`已證實`）

等遊戲走到會抽亂數的地方，得先解出開機、選單、建隊、進戰鬥每一步的按鍵序列。
實測跑滿 2.6 億道指令、送 12 批鍵仍然是 0 次；而**中間任何一步錯了，看到的都是
「一次都沒抽」**，與「原版根本不抽」長得一模一樣。

改用 dosgolem 新加的 `Call`：壓好種子，直接把原版的 `rand()` 當函式庫呼叫。
走的是同一段機器碼、同一份全域種子，所以驗到的就是原版的實作。

| 對拍項目 | 結果 |
|---|---|
| `_main` 進入時的種子 | `1`（MS C runtime 的初值）——同時證明映射、DS 與種子位址都對 |
| `rand()` | 6 個種子 × 500 抽，逐次相同；收尾的 32 位元種子也相同 |
| `rand(n)` | n ∈ {2,3,4,6,8,10,12,20,100,1000} 各 40 次，逐次相同 |
| 花費 | **0.02 秒**（原本的路子跑 4 億道指令還抽不到） |

**這一層驗的是常式的實作，不是呼叫時機。** 誰在什麼時候抽、抽幾次，仍然只能靠
實際跑過遊戲確認——那是 dosgolem 第四層（`apps/kol/`）的事，還沒做。

### `rand(0)` 在原版會當機（`已證實`）

原版沒有除零保護：`rand(0)` 直接吃 `run-time error R6003 - integer divide by 0`，
行程帶著回傳碼 255 離開（`TestRollOfZeroCrashesOriginal`）。

`rng.Roll(0)` 回 0 因此是**故意的不一致**——讓 remake 不要跟著崩，不是在對齊原版。
反過來說：**remake 只要有一條路徑真的傳了 0 進去，那條路徑在原版就走不到**，
因為玩家在原版會看到當機。收到 0 是上游算錯的信號，不是安全的預設值。

### 修在 dosgolem 那一側的三件事

分支 `kol-force-call`，三件都是「錯了不會報錯」那一類：

1. **`Call`**（`ce78896`）——強制呼叫，見上一節。
2. **`At()` 比法**（同上）。原本比 `(Seg, Off)` 結構相等，而 `IDA()` 會把位址
   正規化成 offset 0…15；KOL 是 far call 的大模式，每一支常式的 CS 是它自己那一段，
   所以 `At(IDA(x))` 永遠不成立，**只會安靜地跑滿指令上限**。改成比線性位址。
   `DS()` 的 DGROUP 基底同一輪補上 `SetDGroup`／`SyncDGroupFromDS`——預設值是
   rich2 專用的常數，換執行檔不重設就讀到別的東西。
3. **FAT 的 8.3 截斷**（`1e204ce`）。原版開 `steedpics`（9 個字元），真檔名是
   `STEEDPIC`。不截就回「找不到檔」，而原版不檢查開檔結果——它會一路跑進沒有映射
   的記憶體才停（實測 180 萬道指令，`跑出可用記憶體：DCFA:0103`），**看起來像
   模擬器壞了**。修好之後遊戲目錄不必再放別名。

## RE-133：規則對拍——寫記憶體、釘死骰值、呼叫原版的常式

輸入同 RE-132。工具是 dosgolem 的 `kol-force-call` 分支（`ce78896`…`633fd66`）。
證據等級 `已證實`。

### 換掉的那個問題

RE-132 的收尾停在「原版跑不到會抽亂數的地方」，而往下走的路看起來是「寫 dosgolem
第四層驅動遊戲」。**那是解錯的題目。**

要驗的是**規則**：同一組輸入，原版與 remake 算出同一個數。輸入可以直接寫進原版的
記憶體，規則可以直接呼叫原版的常式。至於亂數——兩邊的序列**本來就不會一樣**
（種子、抽取順序、抽幾次都不同），把骰值釘成常數就好，剩下的差異只剩規則本身。

所以一條規則的對拍是三步：

```
寫記憶體設好輸入 → 釘死骰值 → 呼叫常式讀結果
```

不必等遊戲走到那一步，不必解出按鍵序列，也不必讓兩邊的亂數對齊。

### 前提：DGROUP 基底（`已證實`）

筆記裡的 `ds:XXXX` 全部以 DGROUP 為基底，而 dosgolem 的預設值是 rich2 專用的常數。
`prepare()` 跑到 `_main` 之後抄程式自己的 `DS`，再比對筆記說的 IDA 線性 `0x2DED0`
——兩者相同。**這一步不做的話，底下每一個 `ds:` 位址都在讀別的東西，而且不報錯。**

### 對拍過的四條（`已證實`）

| 常式 | 是什麼 | remake 那一側 | 涵蓋 |
|---|---|---|---|
| `sub_23683(i)` | `50 × ds:322E+2i ÷ ds:1C50+2i` → `word_2FB4A` | `Actor.FatigueRatio()` | 12 組疲勞／體力 |
| `sub_26CD5(i)` | 兩個罰值 × 10 折進 `word_34A12`／`word_32380`，夾 0 | `OffenceSkill()`／`DefenceSkill()` | 12 組技能／罰值 |
| `sub_2526C()` | 把 `word_30D06 ÷ word_2F940` 夾進 1/3…1 | `battle.ClampEffort()` | 12 組額度／花費，四條分支都走到 |
| `sub_1B5A8(n)` ＋ stub | 釘死 `rand()` 之後 `rand(n)` 回 `固定值 % n + 1` | — | 5 個固定值 × 5 種面數 |

前三支是 RE-129／130/131 那一輪解出來的數字鏈，也是這一輪之前**只有靜態證據**的
部分。`sub_23683` 尤其重要：remake 原本把它寫成「50 × 累積傷害 ÷ 昏迷門檻」，
五處都吃它——現在是原版自己在執行期回的數在背書。

第四條是**能力的前提**：stub 要在原版自己的呼叫鏈上生效（攔底層的 `rand()`，
上層的 `rand(n)` 跟著決定性），否則「上層規則 → 擲骰」那類對拍一條都做不了。

### 每一支都要有負對照

綠燈本身不算數：常式沒被呼叫到、記憶體沒被改，而 remake 剛好算出同一個數，
看起來與「對上了」一模一樣。所以每一支都放了至少一組**沒跑就會紅**的輸入——
`sub_23683` 先把輸出格寫成 `0xDEAD`；罰值那支用「罰值大於技能」（沒跑會讀到原值）；
夾擠那支用「花費超過三倍」（沒跑會讀到原本的一對數）。

### 第五條：一手的花費，順帶抓到一個缺口（`已證實`）

`sub_251B0(a, b)` 是 `word_2F940 = a × 武器速度 + b × 負重`。照著設兩個全域再呼叫，
原版**一律回 0**——而輸出格確實被寫了，所以常式跑了。

原因是它**開頭就先呼叫 `sub_24FD3`**（RESEARCH-LOG 之前只記了那條式子，沒記這件事），
從穿戴品把速度與負重重新算一遍，把寫進去的值蓋掉；空白的記錄算出來就是 0。
把 `sub_24FD3` stub 掉之後十組全部對上。

**這揭露了 remake 的一個缺口。** 原版每次算花費都重算，所以戰鬥中撿起、丟下或換走
手上那件武器，負重與武器速度會立刻反映；remake 的 `items.go` 只換 `Weapon`，那兩格
停在開場算的那一次。影響是一整條鏈：花費 → 疲勞 → 撤退判斷，而攻擊分數與執行鍵值
也各自減去負重。

修法是 `Actor.ReloadGear()`，在撿起、丟下與換到腰帶三處呼叫；`Actor` 因此多存
`LoadLevel`／`ArmourWeight`／`ShieldWeight` 三個輸入（`LoadLevel` **不是** `Level`
——隊員是技能推出來的戰鬥等級、怪物是遭遇等級，而 `Level` 那一格對怪物另外除以 5）。

這是這套方法抓到的第一個缺口，而且**是「原版回了 0」這個看起來像失敗的結果帶出來的**
——把它當成測試寫錯而調參數，就會錯過。

### 敵我旗標在參戰者記錄 `+0x01`（`已證實`，實跑探出來的）

`sub_22229(i)` 判斷「是不是敵人」。十八筆空白記錄全部回 0，所以**判準不是索引**。
定位法是逐格探測：把記錄的第 k 個 byte 設成 1，看回傳值變不變——五十次呼叫，
只有 `k = 1` 讓它回非零。

這比開 IDA 便宜得多，而且答案是原版自己在執行期給的。remake 的 `Side` 對應這一格。

### 第六條：敵人的技能按等級縮放（`已證實`）

`sub_26AC2(i)` 對敵人走 `sub_26C5F(0x17)` 讀怪物記錄那兩組大端 16-bit，各乘
`word_3B26A`（遭遇等級）除以 5。設好 `word_39A48`（本體記錄的 near 指標）、
參戰者 `+0x01`、怪物記錄的 `+0x17`…`+0x1A` 與等級之後，十組全部對上 remake 的
`monster.AttackSkill * site.Level / 5`。

**整數除法的截斷位置是重點**：先乘後除與先除後乘差得出來，而差出來的那一兩點
會一路走進命中判定。

順帶量出 16 位元的環繞邊界：`技能 × 等級` 超過 65535 就繞回去（6554 × 10 那一組
原版回 0，直接算是 13108）。**實際資料到不了那裡**——`monsters.json` 的攻擊技能
最大 300，乘上等級上限 10 是 3000。記在這裡是為了讓它是「已知且走不到」，
不是「不知道」。

### 第七條：負重與武器速度本身（`已證實`）

`sub_24FD3` 就是上一輪抓到缺口的那一支。它**不吃參數**，用「當前行動者」的全域——
照怪物那一側設好資料再傳 slot 進去，原版一律回 0。

輸入的位置是**逐格探出來的**（把記錄的第 k 個 byte 設成 0xFF，看輸出變不變）：

| 位置 | 是什麼 |
|---|---|
| 參戰者 0 | 當前行動者（`sub_24FD3` 讀的就是它） |
| `ds:BB88 + 0x3A` | 手上武器的重量（武器格在 `+0x30`，不是 `+0x20`）|
| `ds:BB88 + 0x10A`／`+0x11A`／`+0x12A` | 三件護甲的重量（HEAD／TORSO／LEGS）|
| 參戰者記錄 `+0x02` | 等級（係數 `70 − (等級−1) × 5`）|

八組全部對上 `battle.Encumbrance()`。**這個手法第二次奏效**——敵我旗標那次五十次
呼叫問到 `+0x01`，這次七百多次問到四格，都比讀反組譯快而且答案是原版給的。

溢位邊界也量了：`係數 × 總重` 是**有號** 16 位元乘法，超過 32767 就變負。等級 1 的
係數 70，門檻是總重 **468**（實測 468 相同、469 起原版回負數）。實際資料到不了
——怪物護甲重量最大 267、武器負重最大 100（折半算 50），加起來 317。但這個邊界
**比技能那一格近得多**（那一格要 6554 × 10），所以記在這裡。

### 第二個缺口：盾牌不是永遠算數的（`已證實`）

`sub_24FD3` 的盾牌那一段有條件。逐格探測問出來的（把記錄的第 k 個 byte 設 0xFF，
看 `word_34A0C` 變不變）：

| 位置 | 是什麼 |
|---|---|
| 參戰者記錄 `+0x15`／`+0x17` | **兩隻手臂**（部位 2、3，`+0x11 + 2×部位`）|
| 武器格 `+0x0D` | 種類 byte，**雙手**那一位元在裡面 |
| 參戰者記錄 `+0x01` | 敵我旗標（換一筆記錄讀，不是條件本身）|

所以原版的判斷是**盾牌要在、兩隻手臂都還在、手上那件不是雙手武器**，而且**每次
算負重都重新判斷一遍**。

remake 把盾牌等級當成建戰鬥時定下的常數——手臂被打斷、或撿起一把雙手武器之後，
防禦值裡的 `100 × 等級 + 200` 都還在加。修法是 `Actor.EffectiveShieldGrade()`，
`DefenceValue()` 與 `MissileDefenceValue()` 兩處都改用它。

**這是同一支常式抓到的第二個缺口。** 第一個是「換武器之後負重沒重算」——兩個都源自
同一件事：**原版每次取用都重算，remake 快取了**。

### 第三個缺口：換武器要換技能那一列（`已證實`）

照那個模式找下去，第三個就在 `sub_26AC2` 的隊員分支：拿手上武器的種類 byte
（角色記錄 `+0x3D`，也就是武器格 `+0x30` 的 `+0x0D`）去 `+0x52` 起四筆、一筆
13 byte 裡找，找到哪一列就用哪一列的攻防。

實跑驗過四列都選對，而且**種類不在四列裡時攻防都是 0**
（`TestPartySkillRowFollowsWeaponClass`）。

remake 在建戰鬥時選一次就不再換（`cmd/kol` 的 `battleMember`），所以撿起不同種類的
武器之後技能還是舊那一列。修法是 `Actor.WeaponRows` 整份帶著 ＋ `ReloadSkills()`，
在撿起、丟下、換腰帶三處與 `ReloadGear()` 一起呼叫。怪物那一側不吃這一條——它的
技能在本體記錄 `+0x17`，與手上那件無關。

**三個缺口、同一個模式。** 找法是機械的：把 `Actor` 上「建戰鬥時算一次」的欄位
逐個對回原版的取用點，看原版是不是每次都重算。

### 其餘欄位對過了

| 欄位 | 原版怎麼算 | 判定 |
|---|---|---|
| `Strength` | 開打時依飢餓折算一次（`sub_2198A`）| **一致**，戰鬥中飢餓不變 |
| `Stamina` | `[0x1C50+2i]` 只由 `sub_21AC4` 在開打時寫 | **一致**——法術改的是 `+0x08`（力量），碰不到這一格 |
| `Threshold` | 體型與健康，戰鬥中不變 | **一致** |
| `Level`／`LoadLevel` | 開打時算 | **一致** |
| `ArmourWeight`／`ShieldWeight`／`UnarmedWeapon` | **會變**——護甲耐久扣光那件裝備整個清成 0（`sub_22084`）| **缺口，但耐久本身還沒實作** |

### 第四項：裝備耐久（`未實作`）

物品記錄 `+0x0B` 是耐久（RE-075）。原版在傷害超過武器上限時扣它，扣光了**那件裝備
整個清成 0**（`sub_22084`）——連帶負重、盾牌與徒手拿的那一格都會變。

remake **完全沒有這一格**：`Item` 與 `Weapon` 都沒有耐久欄位，抽取器也沒抽
（`+0x0B` 在 `Record` 那串十六 byte 裡取得到，只是沒解出來用）。所以這不是「快取了
沒重算」，是整條沒做。

扣法**實跑量到了**（`TestProbeDurabilityRoutine`，設好記錄直接呼叫）：

```
sub_22084(位移, 次數):
    位移是相對 [ds:BB78] 指的那份記錄
    記錄[位移 + 0x0F] 的 bit 5 沒設就不扣
    新耐久 = 記錄[位移 + 0x0B] − 32 × 次數
    新耐久為負 → 那一格 16 byte 整個清成 0
    剛好 0 不清（實測 32 − 32 → 耐久 0、格子還在）
```

呼叫端有**六個**，兩類（`ida_probe_koltown_durability.py`）：

| 呼叫點 | 位移 | 次數 | 在做什麼 |
|---|---|---|---|
| `0x21E5F`／`0x21EC9`／`0x21F33`／`0x21F9D` | `0x130`／`0x150`／`0x170`／`0x180` | 常數 **1** | 穿戴欄那四格，前面都先讀 `+0x0D`（種類）餵 `sub_22376` |
| `0x275F8` | `var_2`＝`0x30`（手上武器），指令碼 `0x29` 時改成 `[0x0FD2 + 移動方式] + 0x100`（徒手那一格）| `var_E − var_4` | 攻擊結算裡；回傳值拿去 `cmp ax, 0` 分支 |
| `0x277D4` | `var_C` | `var_A`（`var_E − var_A`，夾在 0 以上）| 傷害落到身上那一段 |

那四個區域變數在本檔最後幾節解出來了（`sub_26D76` **呼叫得動**，先前判定
「跑不完」是因為沒傳參數）：`var_E` 是這一擊的傷害、`var_4` 是武器的上限
（`骰數 × 骰面 + 1 + 基礎`）、`var_C` 是穿戴欄位移、`var_A` 是次數。
`0x275F8` 那一處的 `var_E − var_4` 確實是「傷害減上限」，與 SPEC-009 對照無誤。

所以耐久這一條現在是：**扣除規則與觸發時機都已證實**——超過武器上限時
`sub_22084(物品格, 傷害 − 上限)`，扣光了把 `+0x25` 清 0。實作照
`retro-remake-spec-gated-workflow` 的閘門走，spec 升 READY 之後再進 production。

### 哪些常式**不能**這樣呼叫

`sub_26D76`（攻擊分數與防禦分數）試過了：把三支上游（`sub_24FD3`／`sub_26AC2`／
`sub_23683`）與 `rand(n)` 都 stub 掉、設好力量與快捷之後直接呼叫，**跑滿一百萬道
指令沒有回來**（停在 `0AE9:0B9E`，畫面全黑）。

它不是純函式——那一支是整個攻擊結算：算完分數還要印訊息、扣裝備耐久、更新畫面。
要對拍它得先有完整的戰場狀態，那已經等於「驅動遊戲」了。

**這條界線本身是結論**：這套方法適用於「讀幾個全域、寫幾個全域」的規則常式；
會碰畫面、訊息或等輸入的那一層要換別的辦法。判準很直接——跑不完就是跑不完，
不必猜。

### 還沒驗的

**呼叫時機。** 誰在什麼時候呼叫這些常式、一回合抽幾次骰，這一層問不到——要能驅動
原版走到戰鬥才行。那也是收據基準重生的前置（見 `WORKLIST.md`）。

**攻擊結算的整條數字鏈**（命中、傷害、部位）。`sub_26D76` 直接呼叫不成立（見上），
所以那一段目前仍只有靜態證據。

### 原版開機之後卡在哪（探測結果）

8.3 截斷修好之後，原版**十三個資料檔全部開得起來**（`Missing()` 是空的），然後停在
IDA `0x1B126`…`0x1B566` 那一段裡打轉——兩百次取樣落在 29 個不同位址、分布均勻，
所以是一支常式在跑，不是自旋。

排除掉的三類假設，每一條都有正對照：

| 假設 | 怎麼問的 | 結果 |
|---|---|---|
| 缺檔案而跑飛 | `Missing()` | 空的；十三個檔全開到了 |
| 在等硬體 | `PortReads()` | **一個埠都沒讀過** |
| 在等鍵盤 | 逐個送空白／Enter／ESC／Y／N／1／A，每次再跑一千萬道 | 七個鍵都不動，位置仍在那一段內 |

另外兩個路標：**視訊模式從頭到尾是 03h**（連圖形模式都沒切進去），畫面 64000 個
像素全是 0。所以它卡在「載完資料、還沒開始畫」之間。

停止點 `0x1B145` 的 bytes 是 `7f03 e90600 c706aa446f02 813eb444b8…`——
`jg +3` ／ `jmp +6` ／ `mov word [ds:44AA], 26Fh` ／ `cmp word [ds:44B4], …`。
兩個 DS 偏移換算成 IDA 是 `0x3237A` 與 `0x32384`，就在 `word_32380`（防禦技能）
旁邊那一帶。

### 那不是「在等」，是**已經飛掉了**（`已證實`）

反組譯（`tools/ida_probe_koltown_boot_stall.py`）加上執行期探測，把整條鏈拆開來：

1. **第 1,666,590 道指令**：IDA `0x1DC59` 那個 `inc bx ／ cmp bx, dx ／ jnz` 的搬移
   迴圈用 `ES:BX` 從 0 寫到 `DX = 0x190`——而當下 **`ES = 0000`**（`Regs()` 量到）。
   線性 `0x0000`–`0x0320` 整片被覆寫，那正是**中斷向量表**。
2. `int 08h` 的向量因此變成垃圾（`8101:01CA`），`int 09h` 也一樣。
   dosgolem 開機時把 256 個向量全部指到 StubSeg 的 `iret`，所以**是程式寫壞的**，
   不是模擬器沒填。而且不走 `int 21h AH=25h`（那一支實作正確），是直接寫記憶體。
3. **第 1,815,001 道指令**：計時器中斷送出去，`CS:IP` 被換成那個垃圾位址。
   最後一道正常指令是 `mov es, dx`——它改不了 `CS`，換 `CS` 的是中斷。
4. 程式從那裡開始「執行」全 0 的記憶體（`add [bx+si], al` 一路解得下去），
   最後落進 `sub_1B100`（輪詢 `int 33h` 的公用常式，49 個呼叫端）的迴圈中間。

**表面症狀完全誤導**：滑鼠輪詢 655,491 次、一個鍵都推不動、畫面全黑——看起來像
「在等玩家點畫面上的東西」。實際上程式早在 15 萬道指令之前就死了。判準是
`sub_1B100` 的 prologue（`0x1B100`…`0x1B11E`）**一次都沒執行**，而迴圈體跑了
65 萬次——**跳進迴圈中間**只可能是飛進去的。

### 根因：KOLTOWN 要有人先設好圖形模式（`已證實`）

`ES` 的來源是 `word_2FB54`——**視訊記憶體的段**。全庫只有兩個寫入點，都在 `_main`：

```
0x1004D  cmp word ds:4Eh, 4  → mov word ds:1C84h, 0B800h     ; CGA 320×200
0x100xx  cmp word ds:4Eh, 9  → （Tandy 那一條）
0x100BB  cmp word ds:4Eh, 7  → mov word ds:1C84h, 0B000h     ; 單色
```

`ds:4Eh` 來自 `_main` 第 306 道的 `mov al, es:[0449]`（`ES = 0`）——**BIOS 資料區的
目前視訊模式**。dosgolem 冷啟動把 `0040:0049` 填成 3（彩色 80×25 文字，DOS 的預設），
**三條分支一條都不中**，於是視訊段留在 0，後面每一支繪製常式都拿 `ES = 0` 去寫。

**KOLTOWN 不是從 DOS 提示字元直接跑的。** 它是主程式設好圖形模式之後 EXEC 起來的
子程式；少了那個前置狀態，它會把中斷向量表當成畫布。

把 `0040:0049` 設成 4 之後：視訊段是 `B800`、向量表完好（`int 08h` 仍是 StubSeg）、
程式跑滿四千萬道指令停在 `sub_1B100` 裡輪詢滑鼠 675,302 次——**這一次是真的在等
玩家點畫面**。三種模式的差別：

| 啟動模式 | 視訊段 | 開了幾個檔 | 滑鼠輪詢 |
|---:|---|---:|---:|
| 3（dosgolem 預設）| **0000** | 13 | 655,491（飛掉之後的假象）|
| 4（CGA 320×200）| B800 | 4 | 675,302 |
| 9（Tandy）| **0000** | **19** | 1 |
| 7（單色）| B000 | 4 | 675,248 |

模式 9 那一條沒設視訊段卻開了最多檔，值得再看；但 KOL 的圖形是 CGA 320×200，
主線走模式 4。

畫面仍然「全黑」是因為 `Indexed()` 讀的是 `A0000`——CGA 模式 4 的視訊記憶體在
**`B8000`**。要看畫面得另外讀那一塊。

### 正確的啟動模式是 09 或 0D，不是 4（`已證實`）

把 `0040:0049` 的每一個值都試過（`TestProbeAllBootModes`），判準四個一起看：

| 啟動模式 | 開了幾個檔 | B8000 非零 | A0000 非零 | 結果 |
|---:|---:|---:|---:|---|
| 3（dosgolem 預設）| 13 | 0 | 0 | 飛掉，向量表被寫壞 |
| 4（CGA）| 4 | 172 | 0 | 畫一點就停 |
| 7（單色）| 4 | — | — | 同上 |
| **9（Tandy）** | **19** | **24,480** | 0 | **走到 `TOWN7.0`** |
| **0D（EGA）** | **19** | 0 | 605 | **走到 `TOWN7.0`** |
| 其餘 | 5 | 0 | 0 | `AH=4Ch` 直接離開 |

只看一個判準會誤判：模式 4 設了視訊段卻只開 4 個檔；模式 0D 開了 19 個檔而
`word_2FB54` 是 0（EGA 不用那一格，它走 A0000）。**走得遠與走得對是兩件事。**

09 與 0D 都開到 `TOWN7.0`——原版**載入到城鎮了**。

### 對 oracle 來說 Tandy 比 EGA 好用

模式 09 的視訊記憶體是**線性的**（B8000，4 bit 一個像素），dosgolem 不需要任何額外
邏輯就存得對，所以畫面直接讀得出來（24,480 個非零像素）。EGA 的 0D 要走位元平面
（Sequencer 的平面遮罩、Graphics Controller 的寫入模式），dosgolem 沒有那一層，
寫入大半落空——同一個狀態只剩 605 個像素。

**這不影響規則對拍**：要驗的是規則，畫面只是路標。KOL 自己支援 Tandy（`_main` 認
模式 9），所以拿它當驅動路徑是原版走得到的路，不是繞道。

### 畫面解得出來（`已證實`）

Tandy 模式 09h 的版面與 CGA 模式 4 同一個家族但**四段交錯**：一列 160 bytes、
四個 bit 一個像素，第 y 列在 `(y%4) × 0x2000 + (y/4) × 160`。dosgolem 的
`Tandy16()` 照這個解，KOL 這一側讀出來的色號分布是

```
色號 0：14,802   色號 4：47,302   色號 12：1,836   色號 15：36   （7 與 8 各個位數）
```

**集中在四個色號、有規律的空間結構**——不是雜訊。⚠ 色號分布本身**證明不了解碼
參數對**：段數記錯時讀的是同一批 bytes，分布幾乎不變，變的是像素的位置。

存成 PNG 人眼看過了（`TestDumpTownScreenPNG`，設 `KOL_ORACLE_SHOT` 才輸出）：
**是一張木紋框架，三塊橫向木板**——解碼參數對，錯了會是四張交疊的梳子。
顏色偏紅是因為套的是 CGA 標準十六色盤；原版可能另外設過 `3D9` 埠的色盤，
那一格還沒查。

### 下一個障礙：載入完成之後停在 `sub_1A1xx` 的迴圈

走到 `TOWN7.0`、畫面畫出木紋框架之後，程式停在 IDA `0x1A1BC`…`0x1A1EE` 之間，
**跑滿 2.4 億道指令沒有離開**。那一段是

```
mov cx, [2528] ／ mov dx, [252A] ／ add cx, ax ／ mov es, dx
mov ax, es:[bx] ／ mov [bp-14], ax
add word [bp-1C], 1 ／ mov bx, [bp-1C] ／ mov [bx+2A9A], al
cmp word [bp-14], -1 ／ jz 出去
```

——跟著一條鏈結串列走到 `-1`，一邊把東西填進 `ds:2A9A` 起的表。

指標本身**是有效的**：`ds:2528` ＝ `2EFF:0000`，它指向的記憶體全是 `FF`，
也就是鏈的終止值就在那裡。所以不是「指標沒設好」那一類。

畫面在前兩億道指令內從 24,480 個非零像素長到 **49,198** 之後**不再變**，而滑鼠
只輪詢 1 次——**它不在等輸入，是在空轉**。

終止條件為什麼不成立**量出來了**：取樣四百次，`[bp-14]`（目前走到的節點）**永遠是
`0x07A0`**——那張表在 `2EFF:0F40`（＝ `0x07A0 × 2`）存著 `0x07A0`，**指向自己**。
長度 1 的環，永遠走不到 `-1`。同時 `[bp-1C]`（寫入索引）一直遞增環繞，
`mov [bx+2A9A], al` 每一圈都在寫越界。

所以問題在**那張表怎麼被填的**，不在走訪的迴圈本身。

寫入點用 `WatchLinear`（這一輪加給 dosgolem 的：`WatchWrites` 只收 DGROUP 偏移，
涵蓋不到配置來的記憶體）逐次抓下來：

| 步數 | 位址 | 值 | 寫的人 |
|---:|---|---|---|
| 514,968 | `+0x0F40` | `0x0262` | IDA `0x1A246` |
| 515,140 | `+0x0F42` | `0x53` | 同上 |
| 1,133,129 | `+0x0F42` | `0x79` | 同上 |
| 1,703,747…757 | `+0x0F40`…`+0x0F42` | **`44 44 44`** | IDA `0x1C873` |
| 2,781,042 | `+0x0F40` | **`0x07A0`** | IDA `0x1A246` |

`44 44 44` 是 ASCII 的 `'DDD'`——**那塊記憶體被當成文字緩衝區用過**。所以它不是
一張專用的鏈結表，是**共用的暫存區**，而走訪迴圈讀到的是另一種用途的殘留。

最後把 `0x0F40` 寫成 `0x07A0` 的是 `0x1A246`，也就是**走訪迴圈自己那一支**
（迴圈在 `0x1A1BC`…`0x1A1EE`）。`0x07A0 × 2 = 0x0F40`——它把那一格寫成指向自己。

### `sub_1A04E` 是 LZW 解壓器（`已證實`）

反組譯出來的：初始化把前 256 項的**前綴設成 `-1`、後綴設成自己**，起始碼長 9 bit、
碼上限 `0x1FF`、下一個字典項從 `0x101` 開始；`word_303F8/FA` 指的是前綴表、
`[bx+6B4Ch]` 是後綴表、`[bx+2A9Ah]` 是輸出堆疊。**字典初始化是對的**，所以節點自環
只可能是輸入資料錯了。

參數是 `(輸入段, 輸入位移, 輸出位移, 輸出段, 長度)`。

### 輸入資料真的錯了（`已證實`）

`FileOps()`（這一輪加給 dosgolem 的：記每一次 `AH=42h` seek 與 `AH=3Fh` 讀的參數）
把兩種載入路徑並排出來：

| 檔 | 操作序列 | 解壓輸入 |
|---|---|---|
| `kolmpics.0` | 一次讀整個檔（65535 → 得 11974）進 `460C0` | `460C:012C` |
| `magic.0` | 讀 300（檔頭）→ **seek 到 200** → 從 200 讀 1068 | 正常 |
| `koldata.0` | 讀 300 → **seek 到 200** → 從 200 讀 750 | 正常 |
| **`town7.0`** | 讀 300（檔頭）→ **從 0 再讀 8825，沒有 seek** | **`32FF:0000`** |

`0x12C` ＝ **300**，正是檔頭大小——成功那次的解壓輸入就是「緩衝區 ＋ 檔頭」。
而 `town7.0` 那次的位移是 **0**，等於把檔頭本身餵給解壓器（讀進來的資料逐 byte
等於檔案的位置 0，比對過）。

### 根因：模擬層的 handle 號碼只增不減（`已證實`）

`town7.0` 漏掉的那次 seek 是**模擬層造成的**，不是遊戲的狀態不對。

真 DOS 從 JFT 挑第一個空位發 handle，所以「開→關→開」拿到同一個小號碼，
一個程式同時開得起 20 個。dosgolem 原本只增不減，開關三十幾次之後號碼爬到 23。
遊戲拿 handle 當自己那張表的索引，表裡存著「這個 handle 上次 seek 到哪」——
越界之後新開的檔繼承了別人的位置，於是判斷「已經在 200」而跳過 seek。
上一個檔 `MAGIC.0` 剛好就 seek 到 200。

改成挑第一個空位（上限 20，滿了回 `AX=4`）之後，`seek town7.0 位移 200`
立刻出現，城鎮載入從 19 個檔走到 35 個。

診斷的洞一起補上：`FileOps()` 現在也記開、關與**失敗的呼叫**。原本 handle
無效就直接返回不留紀錄，那正是這次差一步就要歸咎到遊戲邏輯上的原因。

### `KOL.EXE` 是主程式，其餘是 overlay（`已證實`）

從 `KOL.EXE` 跑起來，它做的第一件事是把視訊模式設成 `0Dh`（EGA 320×200），
然後用 **`int 21h AH=4Bh AL=03h`（載入 overlay）** 把 `TITLE.EXE` 搬進自己配好的
記憶體，再 far call 進入點。**不是 EXEC 子程式**——`TITLE.EXE`／`KOLBOOK.EXE`／
`KOLTOWN.EXE` 都是同一支主程式的 overlay，DOS 版遊戲在 640 KB 底下換場景的標準做法。

參數區 `ES:BX` 是兩個 word：`+0` 載入段、`+2` 重定位因子。

沒實作的症狀不像少了一個服務：Microsoft C runtime 收到 CF 之後印
`run-time error R6006 - bad format on exec` 再以回傳碼 255 離開，看起來像那支
EXE 檔壞了。`Unimplemented()` 裡的 `int 21h AH=4B AL=03` 才是線索。

### 記憶體服務的界線要真的動（`已證實`）

`KOL.EXE` 一開始跑的是「把記憶體配光」的慣用法：

```
迴圈： bx=1 / ah=48h / int 21h / jc 收工     ; 配 1 段
       bx=0FFFFh / ah=4Ah / int 21h / jc 重試 ; 撐到最大
       es:[0]=cx / cx=es / jmp 迴圈           ; 串成鏈
```

`AH=4Ah` 擴大成功卻不推進配置指標的話，這個迴圈**永遠不會結束**——它一路配到
程式自己的映像上，`mov es:[0], cx` 把自己的 `int 21h` 改成了 `int 19h`。
症狀是**記憶體裡的碼跟檔案裡的對不上**，看起來像模擬器把記憶體寫爛了。

`avail` 寫成 `MemTop - seg` 還會在指標越過 `MemTop` 之後 uint16 環繞成 `0FFFFh`，
配置變成永遠成功。縮小也要把空間還回去：`KOL.EXE` 配光之後縮回四段、緊接著就要
那四段，不還的話它以回傳碼 255 離開，主控台只留一行 `run-time error R6006`。

### 整條鏈通了：原版第一次走到可互動畫面（`已證實`）

`KOL.EXE` → `TITLE.EXE`（片頭，`BACKPICS`／`SET0PICS`／`SET1PICS`／`SET2PICS`／
`FACEPICS` 依序播完後循環，按鍵可中斷）→ `KOLBOOK.EXE`。

城鎮那條走到底：載入 35 個檔之後停在 `sub_1B100` 輪詢 `int 33h`，
**滑鼠輪詢每四千萬道指令增加約 69 萬次**——它在等玩家操作，不是空轉。

畫面是建築物內的對話：角色頭像、隊員圖示、文字框、程式自己畫的小手游標。
在文字框上點一下，對話推進到下一段，底部長出六個圖示的指令列。

`Click` 對這個遊戲要帶兩個選項（都加進 dosgolem 了）：

- `NoCursorWait()`：KOL 從來不叫 `int 33h AX=4`，游標是自己畫的。預設那個
  「等程式設過游標位置」永遠不會成立，`Click` 跑滿預算之後回失敗，
  看起來像遊戲當掉了。
- `Frame((*Oracle).Tandy16)`：Tandy 模式 09h 的視訊記憶體不在 `A0000`，
  預設取樣永遠是全 0，於是每一次點擊都回 `NoResponseError`，
  看起來像每一次都點空了。

### 野外遭遇：設好狀態之後兩邊算出同一個結果（`已證實`）

RE-078 的遭遇流程原本是 `強推論`（逐指令讀出，沒有實跑）。原版跑得動之後這一條
對完了——**比的是機制，不是亂數**：骰值一律釘死只為了讓亂數不介入，隊伍平均位階
（`sub_2A337`）也釘死，兩邊因此吃同一組輸入。

原版那一側有三個前置：

1. **資料要先載入。** `_main` 剛進來時 `payload3` 還是空的，機率算出來一律 0，
   `rand(100) >= 0` 恆真——**不論骰值釘成什麼都回「沒有遭遇」**，看起來像原版
   根本沒有那條分支。先跑到城鎮地圖，表就在記憶體裡了（機率實測落在 4…50）。
2. **`word_2FA2C = 20`**（隊裡有人沒坐騎）跳過「Attempt to ride away?」那一問。
   原版自己就有這條路，不是繞過它的邏輯。
3. **`Call` 等不到返回是正常的**：算完之後原版接著畫戰場、停在 `sub_1B100`
   等滑鼠。結果那時已經寫進全域了。

流程上的四個擲點（依呼叫端釘死骰值逐條逼進去）：

| 呼叫端 | 擲 | 作用 |
|---|---|---|
| `0x2a554` | `rand(100)` | 遭遇機率，`>=` 就結束 |
| `0x2a584` | `rand(100)` | 治療者門檻，`<` 就走治療者（**不挑怪物**）|
| `0x2a5ba` | `rand(0x20)` | 挑怪物，最多 32 次 |
| `0x2a670` | `rand(3)` | 場景，**兩條路都擲** |
| `0x2A79F` | `rand(0x63)` | 級距（`÷ 0x14`，夾在 4）|
| — | `rand(12)` | 隻數，**重擲到小於上限**為止 |
| `0x2A819` | `rand(5)` | 敵人站位組 |

結果寫進四個全域，與 remake 的 `RollAmbush` ＋ `RollForce` 逐項相同
（`internal/oracle` 的 `TestAmbushOutcomeMatchesOriginal`）：

| 位階 | 級距原值 | 怪物 | 等級 | 隻數 | 站位組 |
|---:|---:|---:|---:|---:|---:|
| 3 | 1 | 0 | 1 | 1 | 0 |
| 3 | 0x14 | 0 | 2 | 1 | 2 |
| 5 | 0x28 | 0 | 5 | 1 | 4 |
| 1 | 1 | 0 | 1 | 1 | 1 |
| 8 | 0x62 | 0 | 10 | 1 | 3 |

`word_3B262` 怪物編號、`word_3B26A` 等級、`word_30C6C` 敵人數（已經加一）、
`word_37CF6` 站位組。第四列是**下限的負對照**：位階 1 加級距修正 −2 得 −1，
原版與 remake 都夾成 1。

順帶量到的兩件事：**城鎮地圖上每走一步抽 0 次骰**（遭遇判定是野外的事），
以及在當下的地形與季節，怪物編號 0 符合、編號 1 不符合。

### 天候：設好狀態之後兩邊走到同一組（`已證實`）

RE-077 的天候原本是 `強推論`（式子逐指令讀出，沒有實跑）。

天候在 **`word_2DF5A`**（IDA `0x2DF5A`，DGROUP+0x8A）。那個全域原本沒有名字——
時段變換前後對 DGROUP 做差分留下兩個都是 `0 → 1` 的候選（`ds:0048` 與 `ds:008A`），
把兩格設成不同的值再擲一個小骰，照 `NextWeather` 該變的那一格才是它。

只有**時段變換**時才擲。時段是「第一個滿足 `時刻 >= 下限`」的那一段，目前時段記在
`word_2DF42`——把時刻設成 2000（NOON 那一段）而時段還記著 0，變換就成立。

九組逐項相同（`internal/oracle` 的 `TestWeatherMatchesOriginal`）：

| 月 | 進 | 骰 | 出 | 規則 |
|---|---:|---:|---:|---|
| 四月 | 1 | 1 | 2 | `roll < 30` 往壞一格 |
| 四月 | 3 | 1 | 3 | 已到上限，不動 |
| 四月 | 2 | 50 | 1 | `30 <= roll < 100` 往好一格 |
| 四月 | 0 | 50 | 0 | 已到下限，不動 |
| 四月 | 2 | 120 | 2 | `roll >= 100` 完全不動 |
| 一月 | 2 | 1 | **4** | 推到第 3 段之後再多一段（下雪）|
| 一月 | 1 | 50 | 1 | 一月的下限是 1，不動 |
| 八月 | 0 | 1 | 1 | 八月上限 1 |
| 八月 | 1 | 20 | 0 | 八月門檻 15，骰 20 往好 |

### 攻擊結算：入口與出口都找到了（`已證實`）

`sub_26D76` 先前列為「不能直接呼叫」。實際上可以——先前是**根本沒傳參數**。

開頭的碼（從記憶體讀出來解的，不必開 IDA）：

```
b8 32 00      mov ax, 50            ; actorStride
f7 2e 5a 9e   imul word [ds:9E5A]   ; ★ 當前行動者索引
b9 12 67      mov cx, 0x6712        ; actorBase
8a 47 28      mov al, [bx+0x28]
83 7e 06 00   cmp word [bp+6], 0    ; ★ arg0：0 走攻擊那一條
```

- **當前行動者索引在 `ds:9E5A`**（`× 50 + 0x6712` 就是參戰者記錄）。
  這一格原本沒有名字。
- **`arg0 == 0` 才走攻擊**。`arg0 != 0` 只跑 11.7 萬道就返回，一支子常式
  都沒呼叫——那個「什麼都沒發生」的路徑，正是先前判定「不能直接呼叫」的原因。

最小狀態：兩名參戰者的「力量 ＋ 健康」（`ds:1C50 + 2i`）不能是 0，否則
`sub_23683` 直接 `R6003 integer divide by 0` 讓原版離開；再加等級（`+0x02`）、
敵我旗標（`+0x01`）與這一回合的招架次數（`+0x0F`，防禦值的除數）。
設好之後攻防技能與疲勞比例各被呼叫兩次——攻守雙方各一次。

出口用**雙輸入差分**找：單跑一次的差分有七百多個 word，絕大多數是畫面緩衝
（`ds:1AAA` 起那一大片）；兩組只差一個輸入的執行，差異就只剩結果。
基礎攻擊 70 → 120（加 50）之後只有三個 word 不同：

| 位址 | 攻擊 70 | 攻擊 120 | 是什麼 |
|---|---:|---:|---|
| `ds:671A`（`0x345EA`）| 0x2846 | 0x2878 | 輸入本身（參戰者記錄 `+0x08`）|
| `ds:1C76`（`0x2FB46`）| 112 | 117 | 加 5 |
| `ds:44AC`（`0x3237C`）| 32 | 37 | 加 5 |

攻擊值加 50、兩個結果各加 5——正是 RE-133 那條「攻擊值 ÷ 10」。

那兩個結果各是什麼也問出來了：`ds:1C76` 只跟攻擊者的 `+0x08` 走（加 50 → 加 5，
也就是 ÷10），`ds:44AC` 只跟攻擊者的 `+0x09` 走（加 50 → 加 50，不除）。

**對手還沒進到算式裡。** 改防禦者的 `+0x08`／`+0x09` 沒有反應，把整筆參戰者 1
或 2 的記錄塗成 0xFF 也一樣——目標不在參戰者記錄裡。`+0x23`／`+0x25` 都沒反應，
`+0x24` 會讓兩個值一起變（`ds:44AC` 成了有號的 −219），但那比較像是換了查表的
選項而不是指定目標。

### 攻擊結算的全域對照（`已證實`，IDA ＋ 實跑）

實跑問到「對手還沒進來」就到頂了，所以開了一支探針一次問完
（`tools/ida_probe_koltown_attack_resolve.py`）。`sub_26D76` 有 **901 道指令**，
兩個呼叫端（`0x20689`、`0x20824`），只參照 **23 個全域**：

| 全域 | `ds:` | 參照 | 是什麼 |
|---|---|---:|---|
| `word_37D2A` | `9E5A` | 20 | **當前行動者索引**（`× 50 + 0x6712` 就是記錄）|
| `word_3237C` | `44AC` | 17 | **攻擊值**：`0x26E22` 寫入 `記錄[+0x08] + word_34A12` |
| `word_3237E` | `44AE` | 16 | 防禦值那一側 |
| `word_2FB46` | `1C76` | 14 | **攻擊分數**（`0x27035` 寫入，÷10 那一條）|
| `word_31122` | `3252` | 14 | **指令碼**：`0x26FCA` 拿它比 `0x29`（貼近打），中了就 `攻擊分數 = 攻擊值`，不除 10 |
| `word_30A78` | `2BA8` | 11 | 這一手打第幾下（`+1` 之後當計數，`> 1` 才查 `word_34A16`）|
| `word_2F942` | `1A72` | 8 | 開頭清成 0 |
| `word_30A74` | `2BA4` | 6 | 模式旗標（比 1 與 3 決定印哪一段）|
| `word_39A48` | `BB78` | 3 | 指向當前記錄的指標（同 RE-133 的耐久那一支）|
| `word_2FB4A` | `1C7A` | 3 | 疲勞比例（`sub_23683` 的輸出）|

**指令碼在 `word_31122`，不在參戰者記錄的 `+0x25`**——這是先前設 `+0x25` 毫無
反應的原因。子常式的呼叫點也都對上了：`sub_26AC2`（攻防技能）3 處、
`sub_23683`（疲勞比例）3 處、`sub_24FD3`（負重）2 處、`sub_22084`（扣耐久）2 處，
而 `sub_2526C`／`sub_251B0`（額度）**一處都沒有**——那兩支不在這一支裡。

### 攻擊分數的骰前算式：兩邊算出同一個數（`已證實`）

反組譯逐條讀出來的那一段（`0x26E08`…`0x26EA0`）：

```
sub_26AC2(當前行動者)                          ; 武器攻防技能 → word_34A12
sub_23683(當前行動者)                          ; 疲勞比例 → word_2FB4A
word_3237C = 記錄[+0x08] + word_34A12          ; 力量 ＋ 武器攻擊技能
var_10 = 記錄[+0x2D] × 20                       ; 這一輪挨的傷
var_12 = 記錄[+0x0E] × 10                       ; 累積傷害
word_3237C −= word_3237C × word_2FB4A ÷ 200 + var_12 + var_10
sub_24FD3()                                     ; 負重 → word_30C88
word_3237C −= word_30C88
word_3237C = word_3237C ÷ 10 + rand(100)        ; ★ 攻擊分數
```

與 remake 的 `Actor.AttackValue()` 逐項相同（`internal/oracle` 的
`TestAttackScoreMatchesOriginal`，七組）：

| 力量 | 技能 | 疲勞比例 | 累積傷害 | 這輪的傷 | 負重 | 兩邊 |
|---:|---:|---:|---:|---:|---:|---:|
| 70 | 30 | 0 | 0 | 0 | 0 | 60 |
| 70 | 30 | 40 | 0 | 0 | 0 | 58 |
| 70 | 30 | 0 | 3 | 0 | 0 | 57 |
| 70 | 30 | 0 | 0 | 2 | 0 | 56 |
| 70 | 30 | 0 | 0 | 0 | 25 | 57 |
| 90 | 45 | 60 | 4 | 3 | 30 | 47 |
| 120 | 200 | 20 | 1 | 1 | 10 | 74 |

**三支子常式都要釘住**（`Stub` 讓它們不執行），技能、疲勞比例與負重才保持
寫進去的值——驗的是 `sub_26D76` 自己那段算式，不是那三支（RE-133 已經各自對過）。

⚠ 漏掉 `sub_26AC2` 的症狀很好認：`word_34A12` 被重算成 0，於是**每一組的差都剛好
等於「技能 ÷ 10」**——看起來像 remake 多加了一項，實際上是原版那一側的技能被吃掉了。

### 防禦分數與命中判定（`已證實`）

**防禦者索引在 `word_3237E`（`ds:44AE`）**——先前改防禦者的記錄毫無反應，就是因為
那一格是 0，「對手」指到攻擊者自己。原版那一段（`0x27204`…`0x2737F`）：

```
記錄[+0x24] == 0 → word_2F942 = 0，整段跳過   ; ★ +0x24 就是防禦選項（Guard）
記錄[+0x0F] += 1                               ; ★ 招架次數先加一，再拿來除
sub_26AC2(防禦者)                              ; 武器防禦技能 → word_32380
word_3237C = word_32380 ÷ 記錄[+0x0F] + 記錄[+0x09]
sub_23683(防禦者) / sub_24FD3()                ; 疲勞比例、負重
word_3237C −= 防禦值 × 疲勞比例 ÷ 200 + 記錄[+0x0E] × 10 + 負重
word_34A0C < 0x80 → word_3237C += 100 × 盾牌等級 + 200
word_2F942 = word_3237C ÷ 10 + rand(100)       ; ★ 防禦分數
word_2F942 < 0 → 落空
word_2FB46 >= word_2F942 → 命中                ; ★ 命中判定
```

三個先前不知道的全域都定了：`word_3237E` 防禦者索引、`word_2F942` 防禦分數、
`word_2FB46` 攻擊分數（`word_3237C` 只是中間值，攻守兩邊共用）。

**沒有盾牌是 `word_34A0C >= 0x80`**。寫 `0xFFFF` 想表示「沒有」反而會被當成有號的
−1 落進「有盾牌」那一條，加上 `100 × (−1) + 200`——防禦分數因此多了 100，
看起來像公式錯。

七組與 remake 的 `Actor.DefenceValue()` 逐項相同（`TestDefenceScoreMatchesOriginal`）：
技能、敏捷、招架次數、疲勞比例、累積傷害與負重各有一組只動它的負對照。

**remake 那一側原本就對**：`Resolve` 在 `DefenceScore` 之前 `if d.Guard != 0
{ d.Parries++ }`，與原版「`+0x24` 為 0 就整段跳過、否則 `+0x0F` 先加一」一致。

### 傷害鏈（`已證實`）

`0x2748C`…`0x27645` 逐條讀出來的，補上了 RE-133 缺的全域名稱：

```
指令碼 != 0x23 →                               ; 0x23 那一條沒有力量加成
    var_A = (記錄[+0x08] − 70) ÷ 8              ; **無號除**
    sub_23683(當前) ; var_A = (70 − word_2FB4A) × var_A ÷ 100   ; ★ 力量加成
var_C = word_30A76 ÷ 32 + 1                     ; ★ 骰數（傷害碼在 word_30A76）
var_E = sub_26D3C(word_34998)                   ; 基礎傷害
var_2 = [((word_30A76 ÷ 4) & 7) + 0xD4]         ; ★ 骰面：02 03 05 07 09 0B 13 63
var_4 = var_C × var_2 + 1 + var_E               ; ★ 上限
指令碼 != 0x29 且 (word_34A16 & [word_30A78 − 2 + 0x109C]) == 0 → var_4 × 2
重複 var_C 次：var_E += rand(var_2)             ; ★ 傷害骰
var_E += var_A                                  ; 力量加成
指令碼 == 0x21 → var_E += [word_30A78 + 0x1200]
var_A = (word_2FB46 − word_2F942) ÷ 20          ; 餘裕
var_A >= 0 → var_E += [var_A + 0x120C]
var_E > var_4 → sub_22084(物品格, var_E − var_4) ; ★ 扣裝備耐久，扣光就把 +0x25 清 0
                var_E = var_4                    ; 夾回上限
var_E < 0 → var_E = 0
防禦者記錄[+0x2D] += var_E                       ; ★ 傷害加到「這一輪挨的傷」
```

`word_30A76`（`ds:2BA6`）是傷害碼、`word_30A78`（`ds:2BA8`）是這一手打第幾下、
`word_34998` 是 `sub_26D3C` 的參數（基礎傷害的來源）。傷害的落點是**防禦者記錄的
`+0x2D`**，也就是 remake 的 `Actor.Hurt`——與攻擊分數扣的那一項同一格。

六組與 remake 的 `DamageRoll` 逐項相同（`TestDamageMatchesOriginal`）：
骰數、骰面、基礎傷害與骰值各有一組只動它的負對照。

| 傷害碼 | 骰數 × 骰面 | 基礎 | 骰值 | 兩邊 |
|---:|---|---:|---:|---:|
| 0 | 1 × 2 | 0 | 1 | 1 |
| 0 | 1 × 2 | 5 | 1 | 6 |
| 32 | 2 × 2 | 0 | 1 | 2 |
| 4 | 1 × 3 | 0 | 1 | 1 |
| 8 | 1 × 5 | 2 | 3 | 5 |
| 76 | 3 × 7 | 4 | 2 | 10 |

⚠ **命中之後原版先印訊息再 `sub_1B100` 等玩家點滑鼠**，傷害在那之後才算。
不釘住那一支，擲骰序列只有攻防那兩次——看起來像「命中了但傷害是 0」。
釘住之後序列成了 `[100 100 骰面 100 …]`：攻擊分數、防禦分數、傷害骰、命中部位。

### 命中部位與護甲減傷（算式 `已證實`，落點還沒對）

命中部位（`0x27665`…`0x276AC`）：

```
var_2 = 1                                       ; 預設列 1
指令碼 == 0x21 → var_2 = [word_30A78 + 0x122E]  ; 換列
var_C = rand(100)
i 從 0 到 5：var_C <= [0x121C + 6 × var_2 + i] → 部位就是 i
```

三列的內容與 remake 的 `locationOdds` 一致，判準也一樣（第一個 `>=` 擲出來的值）。

`sub_26D76` 的結尾（`0x276E7`…）是**護甲減傷**：部位左移四位得穿戴欄位移
（`0` 與 `>= 0x40` 各有一條調整），加 `0x100` 之後以 `word_39A48`（當前記錄指標）
為基底，讀那一格的 `+0x0C` 傷害碼與 `+0x08`，用同一張骰面表擲。

⚠ **肢體的扣傷不在這一支裡。** 兩組只差部位那一擲的執行，防禦者記錄的 50 個
byte **一個都沒有差別**——這一支只算傷害與護甲。

### 把傷害記到身上：`sub_277F4`（`已證實`）

位址剛好接在結算那一支結束（`0x277F4`）之後，參數是 `(傷害, 部位)`。
六格部位在防禦者記錄的 `+0x11`／`+0x13`／`+0x15`／`+0x17`／`+0x19`／`+0x1B`
（頭、胸、右臂、左臂、右腿、左腿），累積傷害在 `+0x0E`、昏迷門檻在 `+0x10`。

七組與 remake 的 `Actor.Take` 語意相同（`TestTakeDamageMatchesOriginal`）：
一般扣傷、剛好扣光、扣過頭、累積傷害到門檻（頭胸一起廢）、累積傷害夾在 `0x7F`。

**一個表示差異**：廢掉的那一肢**原版寫 −1（記錄裡是 `0xFF`），remake 寫 0**。
兩邊所有判準都是「`<= 0` 就算廢」，所以行為一致；但記錄裡的值不同，
存檔或畫面若讀那一格就會差。登記在 `WORKLIST.md`。

**攻擊結算的完整鏈到此對完**：攻擊分數 → 防禦分數 → 命中判定 → 傷害 →
命中部位 → 扣傷。

### 之後

1. 色盤：原版有沒有寫 `3D9`（`PortWrites()` 問得到）。
2. 用點擊序列把原版推進戰鬥，重生 13 份失效的收據基準。

## RE-134：鍛造與耐久——說明書與原版資料的交叉驗證

2026-10-28補充：[金屬錠來源範圍勘誤](#re-134金屬錠來源範圍勘誤)否定下方全域無錠推論；原歷史與位址保持。

輸入：`docs/manual/chapters/*.md`（已校對的繁中說明書）與
`assets/original-derived-data/` 的三份物品母體。證據等級 `已證實`
（三個母體逐筆掃過，說明書逐句對照）。

### 鍛造：原版資料裡沒有可鍛造的錠

說明書講得很清楚（`03-at-the-armorers` 印刷頁 20–21）：

> **ANVIL（鐵砧）**：在盔甲店要求工匠把盔甲調整合身；欲調整的盔甲必須先穿在身上。
> 在武器店，只有**找到**可供鍛造的金屬錠後，鐵砧才可用來訂製武器或物品。

**「找到」不是「買到」**——這正好對上 RE-125 的第一個假設。但三個母體逐筆掃過
之後，那個假設也不成立：

| 母體 | 筆數 | `+0x0F` 有 bit5 的 |
|---|---:|---|
| 八座城的商品表 | — | 6 筆，全是 Cloth Pants 與 Leather Hood |
| `ITEM.LST` 戰場掉落 | 60 | **2 筆**：Cloth Pants（`0x70`）、Leather Hood（`0x70`）|
| 任務物品 | 24 | **0 筆** |

而唯一叫「Ingot」的東西（城 5 的 Copper Ingot，250 金幣）`+0x0F` 是 `0x00`。

所以 **`sub_11A93:0x133CA` 那一條在原版走不到**：拿任何一件錠去鍛造都會聽到
「This isn't an Ingot!」。說明書描述的是設計意圖，資料沒跟上——1989 年的遊戲
常見的形狀。RE-125 記的「入口條件 `未知`」到此結案為 **`已證實`：沒有入口**。

remake 維持不實作，理由從「條件不明」變成「原版走不到」。

**盔甲店的 ANVIL 是另一條**（調整合身：太大的可以調掉多餘重量、太小的不行，
收少量費用），說明書寫得比武器店那一條詳細，而 RE-125 沒有讀那一段的碼。
那一條在原版是走得到的——**它才是值得補的**。

### 耐久：說明書只把它當顯示欄位

說明書從頭到尾**沒有提到武器或盔甲會磨損、損壞或需要修理**。`CND`（狀況）
只出現在兩個地方：物品畫面的欄位表（`02-poking-around-town` 印刷頁 13：
`TYP`／`POS`／`DMG`／`ENC`／`GC`／`CND`，盔甲另有 `FC`／`PRT`），
以及出售時「遊戲顯示其目前狀況與價值後，會詢問是否出售」。

反組譯那一側是完整的（RE-133 ＋ 本檔的攻擊結算幾節）：`sub_22084(物品格, 次數)`，
`記錄[+0x0F]` 的 bit5 沒設就不扣、新耐久 ＝ `+0x0B` − 32 × 次數、為負整格清 0；
六個呼叫端裡四個是穿戴欄那四格（次數固定 1），兩個在攻擊結算裡
（傷害超過武器上限時，次數是 `傷害 − 上限`）。新品的 `+0x0B` 是 255，所以能扣八次。

**但判準是同一個 bit5**——與鍛造那一條共用。全部物品母體裡只有 Cloth Pants 與
Leather Hood 有那一位，所以**原版真正會被扣耐久的只有那兩件布皮裝**。

這解釋了為什麼說明書沒寫：那個機制在實際遊戲裡幾乎不會被玩家看到。
remake 要不要實作因此是**成本效益問題而不是忠實度問題**——照抄要動抽取器、
`Weapon`、`DamageRoll` 與兩處重算，而玩家能觀察到的差別只有那兩件裝備。

## RE-135：怪物記錄 `+0x10` 的 bit 0 是「令人生畏」

輸入與工具同 RE-070（`KOLTOWN-unpacked.EXE`，SHA-256
`01f6f9a95c4adf8e9da59fa83bae57aa282e5576767b41bfc2f23302aeb9d1d2`）。
探針 `tools/ida_probe_koltown_clouds_and_monster_flag.py`（全庫掃讀取點）與
`tools/ida_probe_koltown_iconbar_and_cloudcaller.py`（把落點的四支倒出來），
對拍 `internal/oracle/battle_test.go` 的 `TestMonsterTemplateCopyMatchesOriginal`。

RE-131 解出這一格的 bit 7 是「碎成一地」。剩下的 bit 0 —— CYCLOPS、CLIFF TROLL、
SLEDGE 與 MIST GRUB 四隻是 `0x01` —— 一直掛著沒解。

### 怪物記錄走相對定址，xref 看不到（方法）

怪物記錄的位址是算出來的（`word_39A48` 加位移），不是絕對位址，所以
`+0x10` 的讀取點**一個 xref 都沒有**。改成全庫掃反組譯字面：
「讀某個暫存器 `+10h` 的 byte」共七處，兩處是 bit 7（RE-131 已解），
四處是**參戰者**記錄的 `+0x10`（昏迷門檻，另一張表），剩下一處是 `0x22172`。

### `sub_2215A`：把怪物模板搬進參戰者記錄（`已證實`）

```
sub_22296(i)：word_39A48 = 0xCD92 + ((i − 6) << 7)
```

怪物本體記錄一筆 **128 byte**，從**參戰者索引 6** 起算（0…5 是隊伍）。
**外面先寫好 `word_39A48` 沒有用**——`sub_2215A` 進門第一件事就把它重算掉；
第一次拿 dosgolem 做雙輸入差分量到「零差異」就是踩在這裡，不是狀態沒設對。

```
sub_2215A(i)：
    sub_22296(i)
    word_2FB4E = 記錄[+0x10]
    word_3AC58 = sub_22376(word_2FB4E, 0, 1)      ; ＝ 值 & 1
    參戰者[i] +0x08 ← 記錄[+0x11]     力量
               +0x09 ← 記錄[+0x12]     快捷
               +0x0A ← 記錄[+0x13]     洞察
               +0x0B ← 記錄[+0x14]     體型
               +0x0C ← 記錄[+0x16]     智力
```

`+0x15`（健康）**故意跳過**——那一格由 `sub_21AC4` 拿去算昏迷門檻。

`sub_22376(值, 高位元, 位元數)` 的原文覆核過：
`(值 >> (高位元 + 1 − 位元數)) & ~(0xFFFF << 位元數)`，代入 `(值, 0, 1)` 就是 bit 0。

對拍四組（旗標 `0x00`／`0x01`／`0x80`／`0x81`）逐項相同：`word_3AC58` 只跟著
bit 0 走，五格屬性都搬到位，`+0x15` 那一格沒有被搬。

### `word_3AC58` 的用途：怯戰檢定（`已證實`）

`word_3AC58`（`ds:CD88`）全庫只有一個讀取點，在 `sub_1E3A8:0x200AA`——
執行段裡「做出這一手」之前：

```
word_39A4E = (指令碼 ∈ {0x21, 0x23, 0x0D, 0x26, 0x29}) ? 1 : 0
若 word_3AC58 == 0            → 跳過
若 參戰者[+0x01] != 0          → 跳過      ; 只有隊員會怯戰
若 word_39A4E == 0            → 跳過
若 參戰者[+0x06] != 0          → 跳過      ; 免疫
門檻 = ((參戰者[+0x08] + 參戰者[+0x0C]) ÷ 2 × 參戰者[+0x02]) ÷ 3
若 sub_1B5A8(100) >= 門檻      → 指令碼 = 0x0B
```

指令碼 `0x0B` 在 `0x2062B`：把防禦選項 `+0x24` 設成 2，印記錄 **0x118**
`is frozen in terror!`。remake 早就實作了這一段（`CmdFlinch`），
**缺的一直是誰把指令碼改成 `0x0B`**。

判準逐項：

| 項目 | 內容 |
|---|---|
| 誰觸發 | 場上的怪物本體記錄 `+0x10` 的 bit 0 |
| 誰受害 | 只有隊員（記錄 `+0x01` 為 0）；怪物不判 |
| 哪些指令 | 武器攻擊 `0x21`、射擊 `0x23`、施法 `0x0D`、撿東西 `0x26`、徒手 `0x29` |
| 免疫 | 記錄 `+0x06` 非零 |
| 門檻 | `((力量 ＋ 智力) ÷ 2 × 等級) ÷ 3`，兩次都是無號整數除 |
| 判定 | 擲 100 **大於或等於**門檻就怯戰——門檻愈高愈撐得住 |

原版的閘門讀的是全域，而那一格由 `sub_2215A` 寫入。兩個呼叫端：
`0x22132`（開打時 `i` 從 6 掃到 `word_2FBC0`，逐隻設定）與
`0x20F30`（輪到某一隻怪物行動時重算它的數值）。所以嚴格說 `word_3AC58` 是
**最後一隻被設定的怪物**的那一位。一場戰鬥只放同一種怪物（RE-090），
remake 直接讀 `State.Monster.Fearsome`，行為相同。

### 參戰者記錄 `+0x06` ＝ 免疫怯戰（`強推論`）

`sub_21FCD(索引, 種類)` 依種類寫四格之一：

| 種類 | 動作 |
|---|---|
| 0 | `+0x04 = 1`；`+0x03` 為 0 時再設成 1 |
| 1 | `+0x05 = 1` |
| 2 | `+0x06 = 1` |
| 3 | `+0x03 = 2` |

呼叫端是 `sub_21E0B`，種類來自某件裝備記錄的一個 2 位元欄
（`sub_22376(值, 1, 2)`）。**哪一件裝備、哪一個位元還沒解**，所以 remake 這一格
目前一律是 0，等於沒有人免疫。RE-081 記的「`+0x03`…`+0x06` 各自是什麼還沒解」
到此解掉一格。

同一條門檻公式在 `0x1FC1C` 還有第二個用處（對六名隊員逐一判，之後看武器種類的
高三位再呼叫 `sub_269BA`），那一段的觸發情境還沒解，登記待查。

### remake 對照

`internal/battle/execution.go` 的 `FlinchThreshold` 與 `checkFlinch`；
怪物那一位由 `tools/extract_monsters.py` 抽成 `fearsome`。
單元測試 `TestFlinchCheck` 蓋門檻邊界、五個指令、免疫、敵我與非攻擊指令。

## RE-136：雲層動畫 `sub_2A18E` ——反組譯的版面用 dosgolem 實跑驗過

輸入與工具同 RE-135。對拍 `internal/oracle/battle_test.go` 的
`TestCloudScrollMatchesOriginal`。

野外的天候圖層畫得出來，但動畫的版面一直沒定案。`sub_2A18E` 是 202 道指令的
純位元搬運，全庫只有一個呼叫端 `0x11593`（在 `sub_11390` 裡）。

### 呼叫端：天候決定走哪一條（`已證實`）

```
若 word_2DF5A（天候）== 3 或 4：
    sub_19E9D(word_34A1A + 0x7C × word_2DF5C, 2, 0x4C, 0x0A, 0x8A)
    word_2DF5C = (word_2DF5C + 1) mod 3                ; 三張圖輪播
否則：
    sub_2A18E()                                         ; 捲雲
    sub_19E9D(word_34A1A + 0x117, 2, 0x4C, 0x0A, 0x8A)
```

### 版面（`已證實`）

全部相對於 `word_34A1A` 這個段：

| 位址 | 內容 |
|---|---|
| `base:0x0000` | 地形底圖 |
| `base:0x07C0` | 雲層 |
| `base:0x0F80` | 遮罩，31 列 × 16 byte（1bpp），四個區塊共用 |
| `base:0x1170` | 合成結果（＝ `base + 0x117` 段的 offset 0） |

`sub_2A18E` 依 `word_2DF1E`（視訊模式）分三條，每一條都是「先把雲層與遮罩整列
右旋一格，再 `目的地 & 遮罩 | 雲層` 疊出合成結果」：

| 模式 | 雲層 | 遮罩 |
|---|---|---|
| EGA `0x0D` | 155 列 × 16 byte，右旋 **1 位元**（雲層 124 列與遮罩 31 列連在一起，同一個迴圈掃完）| 同左 |
| Tandy `0x09` | 31 列 × 64 byte（4bpp），右旋 **1 個 nibble ＝ 1 像素** | 31 列 × 16 byte，右旋 1 位元 |
| CGA `其他` | 31 列 × 32 byte（2bpp），右旋 **2 位元 ＝ 1 像素** | 31 列 × 16 byte，右旋 1 位元 |

右旋是**整列環繞**：列首那一格的高位補的是列尾那一格轉出來的位元
（`mov al, [si+0Fh] / rcr al, 1` 先把進位種好，再 `lodsb / rcr al, 1 / stosb`
掃一整列）。所以一次呼叫 ＝ 雲層向右捲一個像素。

### 實跑驗證

在城鎮地圖的狀態下把 `word_2DF1E` 改成 `0x0D` 與 `0x09`，往
`word_34A1A:0x7C0` 與 `:0xF80` 填偽亂數，呼叫 `sub_2A18E`，回讀與
「整列右旋 n 位元」逐格比對：EGA 155 列、Tandy 雲層 31 列 ＋ 遮罩 31 列，
**全部相同**。版面從「反組譯讀出來的」升到 `已證實`。

合成那一段（`目的地 & 遮罩 | 雲層`）的目的地是 4 個區塊 × 31 列 × 8 byte、
區塊間隔 496 byte，remake 還沒接上——那要等野外的天空圖層一起做。
## 2026-09-08：敗北出口舊結論證據審查勘誤

保留上方「逃走之後不會掉東西：機率恆為零」的原始推理與地址。
本輪發現其「已證實」等級不足：直接交叉參照無寫入不能排除間接寫入，
也不能單憑未初始化資料區位置證明所有玩家路徑均為零。
現行工作將恆零結論視為待驗假說，未宣稱存在非零寫入或必然掉落。
輸入雜湊、IDA 9.4 位址基準、原始定位及下一個窄驗證見
[2026-09-08 敗北出口稽核](20260908-battle-exit-audit.md)。
## 2026-09-08：sub_2886C 完整記錄比較勘誤

早期「名字比對」用語及 DS:0xB926 定位過窄／有誤，原段保留回查。
以 IDA 9.4 資料庫查證，`0x2888D..0x288BD` 比完整 16 bytes，包含零 byte，
目標為 DS:0xB956；dosgolem 258 組比較通過，語意等級為已證實。
重製版拾取提示及攜物逃走原只比名稱，現已依 SPEC-014 修正。
輸入雜湊、位址空間、原始定位與完整收據見
[任務物品記錄修正](../verification/quest-item-record-20260908.md)。
### 2026-09-08 正常戰鬥入口記錄補證

dosgolem 正常重播 119.47 秒通過，匯出 Olear／Theodoric 的角色記錄、參戰記錄與耐力／疲勞。
輸入 SHA-256、執行期 DS 與 IDA 地址基準、來源修訂及原始記錄位置見
`docs/verification/battle-party-state-20260908.md`。經既有抽取器與正式適配器，兩名隊員
40 個初始欄位比較通過；沒有新增原版欄位猜測或宣稱完整戰鬥對拍。
本次 DS:D39A=3，否定舊「野外戰鬥恆為 1」概括；只確認此次等級，不推導全部分布。

## 2026-09-11：「三個缺口」那一節的實作狀態勘誤

保留 RE-133 那一節（`ArmourWeight`／盾牌／技能列／耐久）的原始推理、位址與實跑
量測。過期的是它對 remake 的判定——那四項現在都在：

| 那一節寫的 | 現況 |
|---|---|
| 「換武器之後負重沒重算」 | `Actor.ReloadGear()`（`attack.go`），撿起／丟下／換腰帶三處呼叫 |
| 「盾牌不是永遠算數的」 | `Actor.EffectiveShieldGrade()`（`attack.go`），攻防兩處都走它 |
| 「換武器要換技能那一列」 | `Actor.WeaponRows` 整份帶著 ＋ `ReloadSkills()` |
| 「裝備耐久**未實作**」「remake 完全沒有這一格」 | `Item.Condition` ＋ `AbsorbArmour` 的後段：扣耐久、剛好 0 不清、負數清槽，連帶 `ArmourWeight`、徒手那一格與 `ReloadGear()` |

耐久那條的次數取法也對得上：護甲這一側是**差額**（傷害 − 減傷，
`docs/re/20260908-armour-control-flow.md` 的 `0x277A6..0x277D9`），不是固定 1；
固定 1 的是穿戴欄那四個呼叫端。84 組邊界已經對拍過（同一份收據）。

教訓寫成規則：**研究紀錄裡對 remake 的判定會過期，結論本身不會。** 位址、實跑
量測與原版行為寫進去之後就一直成立；「remake 還沒做」是寫下當刻的快照，接上去的
那一刻就變成假斷言，而它待在同一段落裡看起來與結論同等可信。查「某項做了沒」
一律回程式碼，不要引用研究紀錄裡的那一句。

## RE-137：法術一覽與任務一覽底下那一層——`sub_16239` 只是抬頭

輸入同 RE-070（`KOLTOWN-unpacked.EXE`，SHA-256
`01f6f9a95c4adf8e9da59fa83bae57aa282e5576767b41bfc2f23302aeb9d1d2`）。讀的是既有傾印
`workplace/analysis/koltown/quest-list.json`（`sub_16239` 全文）、`sheet-pages.json`
（`sub_166CC`）與 `mark-box.json`（`sub_1BA9D`、`sub_1B7E9`）。原版畫面由 oracle 情境
`town-spell-list` 取得（`docs/verification/character-ui/town-spell-list-run1/`，
DOSBox-X 2026.06.02、cycles fixed 3000，原版 ZIP SHA-256
`2b455e3c13ec7ecb727c918eefbe261fe741a460285bdd0e638a6aeb6ec49f46`）。證據等級 `已證實`。

### `sub_16239` 畫的是抬頭那一層，不是整頁（`已證實`）

```
0x16246  sub_1103F(0)                         ; 整頁底圖
0x16256  sub_13EEE(word_39A52, 0)             ; 頂端那名隊員的格子
0x1625E  [角色 + 0x1B0] != 0 才進坐騎那一塊：
         sub_1B779 清黑、sub_1C53D 貼圖、sub_1B6DC ×2 畫兩框、sub_1B7E9 投影、名字
0x1639C  sub_1BA9D                            ; 抬頭白框
0x163B8  sub_1BAFF                            ; 抬頭那條橫線
0x163FB  word_2DF54 = 1                       ; 大寫旗標
         名字（第 7 列）、性別、種族／職業、位階、身高、體重
0x166CB  retf
```

屬性、武器、金幣、兩條長條那四個框都不在這一支裡——它們是 `sub_15ABF` 在
`0x15ADD` 呼叫完 `sub_16239` 之後自己畫的。所以三個呼叫端（`0x15ADD` 資料頁、
`0x166D5` 法術一覽、`0x1681C` 任務一覽）裡，只有資料頁看得到那四框。

原版畫面一致：`town-spell-list-run1/frames/frame-270.png`（法術一覽）只有頂端隊員格、
抬頭框與一格法術，其餘是木紋底圖；同一條路徑的 `frame-266.png`（資料頁）四框都在。

### 法術一覽每一格自帶投影、名字是大寫（`已證實`）

- `sub_1BA9D` 收尾一定呼叫 `sub_1B7E9`（`0x1BAF1`），與 RE-128 記下的複合行為相同。
  所以法術格右邊 `x2+1…x2+4`、下面 `y2+1…y2+4` 各有一條四像素黑帶。frame-270 量到
  第一格框 (14,58)–(112,66)、黑帶在 x = 113…116（y 從 62 起）與 y = 67…70（x 從 18 起）。
- 大寫旗標在 `0x163FB` 設成 1，要到離開資料頁（`sub_15ABF:0x1616E`）才歸零。法術一覽在
  `sub_16239` 之後畫，名字因此是大寫：frame-270 印的是 `DAYNALON`。資料頁第 119 列的
  教派與頭銜也在旗標底下，frame-266 印的是 `WHITE PEARL` 與大寫的頭銜。

### 同狀態驗證

`docs/verification/remake-parity/receipt-town-spell-list.json`：原版與 remake 走同一條
玩家路徑（名冊第 14 名 ddduhh 到巫師塔、入會、買下 Daynalon，回到招呼語開 MIRROR），
法術一覽與資料頁兩張整頁 320×200 逐點比對，**允許區（原版滑鼠游標）之外零像素差異**。
反面對照：拿 remake 的法術一覽比原版的資料頁，差 25,906 點，第一點在武器框左上角
(126,52)——這個比對分得出兩頁。

### 更正 RE-123

RE-123 把 `sub_16239` 寫成「先重畫整頁（含坐騎那一塊）」，remake 照這句把法術一覽與
任務一覽蓋在完整的資料頁上。正確的讀法是上面那一段：只有抬頭那一層。任務一覽的徽章
本身仍沒有原版畫格（原版名冊沒有人回報過任務），但底下那一層與法術一覽是同一支。

### 還沒對到的：物品頁選中之後

同一個 `sub_1BA9D` 也畫物品頁的明細框（RE-127 的 `0x3E, 0x3A, 0x101, 0x7D`），所以它
同樣有投影。`town-sheet-items-run1/frames/frame-072.png` 看得到那兩條黑帶，而且那一格
畫面上立繪與清單都不見了，只剩木紋底圖與明細框。remake 保留立繪與清單、也沒畫投影
（`internal/ui/itempage.go` 的註解寫「沒有投影」與反組譯不符）。先前的物品頁對拍只比到
選中之前那一格（frame-070），這一格沒比過。未完成項 `item-detail-page-parity`。

## RE-138：物品頁選中後明細層勘誤與同狀態收據

輸入仍為 `KOLTOWN-unpacked.EXE`，SHA-256
`01f6f9a95c4adf8e9da59fa83bae57aa282e5576767b41bfc2f23302aeb9d1d2`；位址空間仍是
IDA Pro 9.4 的 **IDA linear effective address for reconstructed unpacked MZ**。
反組譯回查 `sub_16986:0x16BBF`、`sub_16986:0x16CEC`、`sub_1BA9D:0x1BAF1` 與
`sub_1B7E9:0x1B7E9..0x1B8B8`；原始函式名與 operand 未改寫。證據等級：**已證實**。

### 控制流與像素量測

- `sub_16986:0x16BBF` 先呼叫 `sub_1103F(0)`，再以
  `(0x3E,0x3A,0x101,0x7D,0x0F)` 呼叫 `sub_1BA9D`；因此選中分支從整頁底圖開始，
  不再保留立繪、木屋背板、十七列清單或完整頁外框。
- `sub_1BA9D:0x1BAF1` 無條件呼叫 `sub_1B7E9`。在 `(62,58)`–`(257,125)` 的
  frame-072 對拍中，框四邊與右側 `(258,62) 4×68`、下側 `(66,126) 196×4`
  投影 required 區均為零差。
- 既有英文 `book-small` 是 8×6；原版 frame-072 明細字形列是 7 行，且第一段
  從 `y=66` 起。把明細改用既有 `book-large` 8×8，並將 `goodDetail` 原始列 102
  以模式 8 文字基準 50 換算，畫面內文差異降至只剩原版游標區。

### 收據與限制

`docs/verification/remake-parity/receipt-town-sheet-items.json` 由
`tools/verify_remake_parity.py` 產生，4 個 pair 全部通過；frame-070 的既有完整頁
與十七列比較保留，新增正常按鍵路徑
`L R RET SPACE > RET > RET D RET` 對 `frame-072`。重製使用
`eob-remake-go:1.26.7-ebiten2.9.9-audio`、Go `1.26.7 linux/amd64`，二進位 SHA-256
`d2869ddfc6bad5c0d3e4bf9aa569665648cdcda4c966a7f15ed35a58ff260de3`；選中 PNG SHA-256
`e6ab1a385817827a2a4afb557549f55c04a832fccfafcb35fd5aa3b0827e9b07`，差分 PNG
`020031697da861f1be604ba3e40a09cb430f9b69858f81e19afb46d1a6bdf04a`。原版畫面來源為
DOSBox-X 2026.06.02、fixed 3000、原版 ZIP SHA-256
`2b455e3c13ec7ecb727c918eefbe261fe741a460285bdd0e638a6aeb6ec49f46`；dosgolem 目前
沒有 KOL 適配器，所以本收據是 `dosbox-bootstrap`，不宣稱 strict dosgolem parity。

此勘誤只關閉 `item-detail-page-parity` 的英文選中畫面範圍；CJK 沒有原版畫面，
戰鬥、整個資料頁及其他未列入 pair 的 parity 仍不在本結論內。

## RE-139：城鎮訊息 2–9 的直接消費者與任務物品交付勘誤

2026-09-25 以 `tools/ida_probe_koltown_message_consumers.py` 在一次性 `.i64` 副本
查 `sub_14234` 的全部直接交叉參照。輸入 `KOLTOWN-unpacked.EXE` SHA-256
`01f6f9a95c4adf8e9da59fa83bae57aa282e5576767b41bfc2f23302aeb9d1d2`；
正式 `.i64` SHA-256
`5c32c977bd420c3a51e5c068ece78f830c4f252445cf138623fbaba64fe551c8`。
工具為 IDA Pro 9.4，位址均是 **IDA linear effective address for reconstructed unpacked MZ**。
私有原始收據 `/tmp/kol-msg-ida-20260925/consumers3.json` SHA-256
`baed280ced2eb2099235ca957fe092b44c49c6c5e9b64429e4b19f413365c20f`；
含原版指令 bytes，僅留本機。探針腳本可重生收據，原始函式名、operand 與位址未改寫。

### 直接呼叫的範圍（已證實）

IDA 資料庫列出對 `sub_14234` 的 **25 個直接程式交叉參照，資料交叉參照 0**。
訊息 2–5 的兩組呼叫在 `sub_14564:0x145FD..0x14709`，傳入
`0x100/0x140/0x180/0x1C0`；RE-110 已證實只有建築問話命中第 5 槽且
`icon_flags[1] & 4` 非零才會進 `sub_14564`。訊息 6–7 在
`sub_11A93:0x11C16/0x11C26`，傳入 `0x200/0x240`；上游
`0x11B5A..0x11B68` 同樣以 `byte_2FC01 & 4` 阻擋未啟用任務物品的建築。
25 個直接呼叫中沒有傳入訊息 8–9 的 `0x280/0x2C0`，也沒有能落到這兩個
位移的已知動態引數；其餘動態引數是招呼語、話題或聲望，範圍從訊息 10 起。

固定原版 typed 建築資料 `town-buildings.json` SHA-256
`a9ffa28ae35c31e562df09c22c7d195757b37d3efb233fde6c83f17496c5e754`
與文字 `town-text.json` SHA-256
`4c80bccd71cc479fa0b6a7a5dc84933d8e34b3173f2fc0a6020d9e47036eab75`
逐棟對照：45 筆未譯中，5 間馬廄的 2–7 共 30 筆均被上述任務旗標阻擋；
其餘 15 筆是 8–9（5 間馬廄各 2 筆、兩間任務建築各 2 筆、一間商店 1 筆），
沒有 `sub_14234` 的直接讀取點。**全域不可達仍只算強推論**：本次未排除
經其他解碼器或間接指標的讀取，故嚴格中文覆蓋檢查仍保留 45 筆失敗。

### 任務物品交付的玩家可見差異（已證實）

原版先放進門敘述 0／1，再於 `0x11B52` 等玩家選 SPACEBAR；符合物品記錄時，
逐 byte 換成獎勵後，`0x11C16/0x11C26` 放訊息 6／7 共八行，`0x11C2E`
再等一鍵。之後 `0x11C63..0x11CD0` **遍歷六名角色**，把這個任務旗標為 2
的每一人改為 3 並增加各自已回報數；不要求他本人持有交付物。
`0x11CE4..0x11D0B` 強制退出物品搜尋迴圈，因此一次進門只交換第一件吻合物品。
重製版當時在 `Session.enter()` 立即對每名持物者呼叫 `TurnInQuest`、不顯示訊息
6／7，而且只回報持物者，與上述原版流程不一致。

**勘誤保留：**RE-109 的「原版交付時不印任何訊息」及 `internal/town/session.go`
沿用該句的註記均過窄；它們漏看 `0x11C16/0x11C26`，不能再作為無台詞的依據。
RE-107 關於全六人回報的原始指令分析仍有效，這次只是把它與前面的物品交換、
台詞及按鍵順序接成完整玩家路徑。正式修正須依 SPEC-014 的 READY 補充條款實作，
同狀態與正常 GUI 尚需驗證。

## RE-140：建築訊息槽位與 payload 資料表的重疊，及 45 個未譯槽位的可達性

2026-09-25 以三支 IDAPython 探針在各自的一次性 `.i64` 副本上執行：
`tools/ida_probe_koltown_message_reach.py`（SHA-256 `207a2e3d…9525`）、
`tools/ida_probe_koltown_payload_text_readers.py`（`a134466c…7504`）、
`tools/ida_probe_koltown_payload_text_windows.py`（`b8aee72d…b7b9`）。
輸入、正式 `.i64` 與位址空間同 RE-139；IDA 版本 9.4；正式 `.i64` 雜湊執行前後相同。
私有原始收據 `workplace/ida-reach-20260925/{reach,run2/readers,run3/windows}.json`
SHA-256 依序為 `b4c352e5…b672`、`e7db6144…d765`、`f973c00f…18eb`，含原版指令 bytes，僅留本機。

### 訊息槽位就是建築 payload 本身（已證實）

`sub_14234:0x1425E..0x14264` 以 `mov cx, 1CF4h; add cx, ax` 把
`DGROUP:0x1CF4 + arg_0 + 行×0x10` 交給文字解碼器 `sub_1B94F`，四行後結束。
`0x1CF4` 同時是建築 payload 的緩衝：`sub_11A93:0x1293C／0x12A96` 以 `+0x70`
讀坐騎名稱、`0x12D17..0x12D4D` 從 `+0x100` 讀商品名稱、`sub_17318:0x176A1`
從 `+0x100` 讀法術名稱。因此訊息 n（`0x80 + n×0x40`）與這些資料表共用位移；
抽取器依 `TEXT_BASE = 0x80` 把整段都當文字格，才產生看似亂碼的訊息。

### 45 個未譯槽位的分類

| 類別 | 槽位 | 判定 | 等級 |
|---|---|---|---|
| 5 間馬廄訊息 2–9 | 40 | payload `0x100..0x2FF` 是四筆 0x80 byte 坐騎記錄（RE-119），解碼片段以 0x80 為週期重複 | 已證實（資料版面） |
| Journeys' End Stores 訊息 8 | 1 | 24 筆商品止於 `0x27F`；`0x12D17` 迴圈遇首 byte 0 或 `0x300` 即結束，其後位元組與坐騎記錄同型 | 強推論 |
| River Watchhouse、The Gatehouse 訊息 8–9 | 4 | 可辨識的任務敘述續文，止於 `0x2DF`，`0x2E0` 起是任務物品記錄 | 強推論（無讀取點） |

判定依據：`sub_14234` 的 25 個直接呼叫只傳到 `0x240`，動態引數從 `0x300` 起
（RE-139）；`sub_1B94F` 的 31 個呼叫點中，以 `0x1CF4` 為基底者只有上列坐騎、商品、
法術、訓練（`sub_11A93:0x138BC`，從 `+0x50`）四種表與 `sub_14189`；後者 4 個呼叫者
都傳常數 `0x40／0x48`。`sub_2A46E` 的基底是 `0xBB26` 或 `0x2350`，不是建築 payload。
全程式 108 個落在 `0x1CF4..0x1FF4` 的運算元中，沒有文字解碼指向 `0x280..0x2DF`；
立即值 `0x280` 的 14 處全是螢幕列距乘法，`0x2C0` 為 0 處。任務建築的旗標
`[1,4]` 不含商品位元（`& 0x32`），不走商品迴圈。

**未排除的範圍：**尚未逐一證明 `[bx+1CF4h]` 形式的單 byte 讀取不會把這些位移當
文字送進其他繪製器；目前沒有看到這種用法，故任務續文維持強推論。

### 結論與處置

依使用者 2026-09-25 選定的處置：玩家看不到的槽位不翻譯，標為不可達並附位址。
45 筆寫入 `docs/i18n/town-nontext-slots.json`，每筆帶 payload 範圍、類別、證據等級
與原文快照；`tools/verify_runtime_translation.py` 以此排除，原文變動、清單多列或
少列都會失敗。4 筆任務續文日後若找到讀取點，應移出清單並補譯。

## RE-141：穿戴欄過濾條件與 RE-118 的更正

輸入同 RE-070（`KOLTOWN-unpacked.EXE`，SHA-256
`01f6f9a95c4adf8e9da59fa83bae57aa282e5576767b41bfc2f23302aeb9d1d2`），讀既有整份反組譯
`workplace/analysis/koltown/KOLTOWN-unpacked.EXE.asm` 的 `sub_21E0B`。證據等級 `已證實`。

### `sub_21E0B` 每一格先過濾，不過就整格跳過（`已證實`）

以第一格（部位 3，`0x130`）為例，其餘三格（`0x150`／`0x170`／`0x180`）同樣結構：

```
sub_21E0B:0x21E1A  [記錄 + 0x13D] > 0x7F ?   否 → 跳到下一格（0x21E89），不呼叫 sub_21FCD
         0x21E32   kind = sub_22376([+0x13D], 1, 2)          ; 最低兩個位元
         0x21E5E   sub_22084(0x130, 1)
         0x21E66   [+0x130] != 0 ? 否 → 跳到下一格
         0x21E7A   sub_21FCD(i, kind)
```

所以只有格內 `+0x0D` 大於 0x7F 的東西才會設 `+0x03`～`+0x06`。

### 對 RE-118 的更正

RE-118 一方面寫「種類 byte（格內 `+0x0D`）大於 0x7F 才算有東西」，另一方面又說 Fur Boots、
Fur Cape、Leather Cape 的種類 byte 是 0、因此走 `kind = 0` 設 `+0x04` 與 `+0x03`。前一句
與反組譯相符，後一句不成立：種類 byte 為 0 的東西在 `0x21E1A` 就被跳過，根本不會走到
`sub_21FCD`。原版名冊與 `ITEM.LST` 放得進這四格的東西種類 byte 都是 0，所以在現行資料下
穿戴欄**不會**設 `+0x03`～`+0x06`；RE-118「`+0x05` 恆為 0」的結論不受影響，並擴及
`+0x03`、`+0x04`、`+0x06`。remake 不從穿戴欄設 `Flag03` 與原版一致。

## RE-142：參戰者記錄 `+0x25` 就是指令碼

輸入同 RE-141。證據等級 `已證實`。

RE-124 記下馬（`0x2070F`…`0x20774`）同時把參戰者記錄 `+0x25` 清成 0，並把「它在哪裡被
讀」列為未解。`+0x25` 的讀取點（`[0x6712 + 0x32 × i + 0x25]`）顯示它就是這一手的指令碼，
SPEC-010 欄位表早已如此記載：

- 每個參戰者輪到時（`sub_1E3A8:0x20A8B`）把 `+0x25`、`+0x23`、`+0x24` 讀進
  `word_31122`、`word_30A78`、`word_30916`，之後的分派（`0x2065E`）與疲勞收尾
  （`0x20AF8` 的 `cmp word_31122, 5`）都看 `word_31122` 這一份。
- 時間成本那一段（`sub_1E3A8` 的 `loc_1FDEA` 之前，TimeCost 的來源）讀 `+0x25`，等於 0x29（徒手）時取 8。

所以下馬清掉 `+0x25` 不影響這一手自己的疲勞（已先讀進 `word_31122`），只讓記錄裡的
指令碼到下一次規劃之前是 0。remake 的 `Actor.Command` 就是這一格：下馬時照清，
疲勞改用出手前的指令碼（`Act`）。

## RE-143：「Begin next round?」那一列的逃走格

輸入同 RE-141。讀 `sub_1E3A8` 印記錄 0x108 之後那一段（`0x1FB3x`…`0x1FD1E`）與
`sub_269BA`。證據等級 `已證實`（靜態讀出；原版同狀態畫格未取）。

### 圖示列（`已證實`）

```
印記錄 0x108 ; 圖示 7（YES）、0x0F（U-TURN）
word_345DE == 0xFFFF → 再加圖示 0x30                 ; loc_1FB5F
sub_11722(0) 取選中的圖號：
    0x0F → 跳回 0x1EF3A 重新規劃這一回合
    0x30 → loc_1FBAD：清框、印記錄 0x109，讀 y／Y／n／N（其餘重讀）
    其餘 → 0x1FD21 進執行段
```

`word_345DE` 在戰鬥初始化（`0x1E3D2`）設成 0xFFFF，只有競技場與訓練戰會改
（RE-103、RE-108），所以一般遭遇與任務戰鬥都有這一格。

### 答 y（`loc_1FBF9`…`0x1FCF5`）

```
對 i = 0…5：
    +0x01 == 2（觀眾席）跳過
    sub_22278(i)
    門檻 = ((+0x0C 智力 + +0x08 力量) ÷ 2 × +0x02 等級) ÷ 3
    rand(100) > 門檻 → 
        [word_37D2A]+0x06 != 0 而且 sub_2886C(0x30) == 0 → 跳過
        手上那件的種類 byte（角色記錄 +0x3D）高三位元非零 → sub_269BA(i)
word_34966 = 0xFF ; word_345DA = 0xFF ; 跳到共同出口 0x211AD（逃走那一條，RE-103）
```

`sub_269BA(i)` 把手上那件（隊員 `+0x30`、怪物 `+0x20`）放到戰場物品表第一個空位、
座標取這一名的 `+0x1F`／`+0x20`。`+0x06` 在現行資料下恆為 0（RE-141），那一層條件
不作用。答 n 跳回 `0x1EF3A`，與 U-TURN 相同。

這條路直接跳到 `0x211AD`，不經過邊上逃走那一段的 `0x21176`，所以帶著任務物品從
這一格逃走不會把任務標成完成。

### 對 RE-103／SPEC-014 的更正

RE-103 與 SPEC-014 寫「0x109 不接在 0x108 之後，RE-079 有誤」。實際上兩條路都存在：
戰場邊上那一條在執行段之後（`0x21045`，RE-103），逃走格這一條在 0x108 之後。

### U-TURN 跳回的範圍（`已證實`，補 RE-143）

`0x1EF3A` 是規劃迴圈的開頭：逐名擲 `sub_1B5A8` 當規劃鍵值、把 `+0x22` 清成 0，
排序（`sub_2616C`，`0x1F04C`）之後 `word_30D00`（本回合重排次數，RE-145）加一。回合結束的法術倒數
（`0x20F01`）與 `sub_2193A`／`sub_2211E` 都在 `0x1EF3A` **之前**，U-TURN 與逃走格答 n
不會再跑。remake 原本讓 U-TURN 走完整的 `BeginPlanning`，會多扣一次法術剩餘回合；
已拆出 `Replan`，只做 `0x1EF3A` 起的那一段。

## RE-144：參戰者記錄 `+0x2C` 在原版沒有作用

輸入同 RE-141。證據等級 `已證實`。

- 整份反組譯搜尋 `+2Ch]` 沒有任何指令直接讀寫參戰者記錄 `+0x2C`。
- 唯一的間接途徑是施法效果欄位表 DGROUP `0x12A4`（`SpellEffectField`，第 5、6 項指到
  `+0x2C`）。`sub_2818D` 在查表之前先比效果編號：`0x2844A` 等於 6 走指定部位分支、
  `0x2869D` 等於 5 走疲勞分支，兩條都直接跳 `loc_287E4`；只有其他編號才落到
  `loc_28704` → `loc_28752` 讀 `[bx+12A4h]`。

所以表上那兩格永遠讀不到，`+0x2C` 在原版是沒有作用的欄位。remake 的
`SpellEffectField` 照抄那兩格、分派順序與原版相同，不需要實作這一格。

## RE-145：`word_30D00` 是本回合的重排次數，不是回合數

輸入：`workplace/analysis/koltown/KOLTOWN-unpacked.EXE`
（SHA-256 `01f6f9a95c4adf8e9da59fa83bae57aa282e5576767b41bfc2f23302aeb9d1d2`）的 IDA 9.4
反組譯，位址為 IDA 載入後的線性位址。證據等級 `已證實`。

整份反組譯只有五處存取 `word_30D00`：

| 位址 | 指令 | 位置 |
|---|---|---|
| `0x1EF2A` 後 | `mov word_30D00, 0` | 進戰鬥，`sub_2193A`、`sub_2211E` 之後 |
| `loc_1EFE3` | `cmp word_30D00, 0` | 規劃鍵值：不為 0 才除 |
| `loc_1EFED` | `mov bx, word_30D00`；`shl bx, 1`；`idiv bx` | 隊員基準 ÷ (2 × word_30D00) |
| `loc_1F04C` | `call sub_2616C`；`add word_30D00, 1` | 每次排完序加一 |
| `loc_2119B` | `mov word_30D00, 0`；`jmp loc_1EF3A` | 開新回合 |

`loc_2119B` 的前驅是 `sub_1E3A8+2D81`（`0x21129`，回合結束直接進下一回合）與
`loc_21195`（記錄 0x109 答 n／N）。U-TURN 與逃走格答 n 的兩處 `jmp loc_1EF3A`
（反組譯第 32838、33030 行）不經過 `0x2119B`，所以不歸零。

結論：每個新回合的第一次規劃 `word_30D00` 都是 0，隊員基準不除；同一回合選 U-TURN
或逃走格答 n 重排時才是 1、2…，基準依序除以 2、4…。

### 更正

- RE-080 把這一項寫成「第二回合起」、SPEC-008 §5 寫成「除以 2 × 已開始的回合數」，
  remake 的 `PlanKey` 也照此實作，第二回合起所有隊員的規劃基準都被砍半以上，
  規劃順序因此偏向隊員先決定。起因是只看了 `0x1F04C` 的加一，沒有列出全部寫入點。
- 修正：`Round.Replans` 對應 `word_30D00`（`BeginPlanning` 歸零、`Replan` 排序後加一），
  `PlanKey` 改用它；`Round.Number` 只作 remake 的回合計數。

## RE-146：兩個倒下計數的 0xFF 寫入點與戰鬥出口的分派

輸入同 RE-145。證據等級 `已證實`（靜態控制流）。

`word_345DA`（倒下的隊員）與 `word_34966`（倒下的敵人）在 `sub_1E3A8` 內的寫入點：

| 位址 | 寫入 | 位置 |
|---|---|---|
| `loc_1F3C1`、`loc_1F533` 那兩段 | `word_345DA` 當迴圈計數與暫存（歸零、加一、夾到 7） | 規劃段，之後 `0x20FA9` 會重數 |
| `loc_20FA9` | 兩者歸零，再逐名數：索引 < 6 且 `sub_22866` 為真加到 `word_345DA`，其餘加到 `word_34966` | 每回合執行段走完 |
| `loc_1FCF5` | `word_34966 = 0xFF`；`word_345DA = 0xFF`；`jmp loc_211AD` | 逃走格答 y（RE-143） |
| `loc_2133C` | 兩者被借來當金冠骰的暫存 | 打贏那一條之內，分派之後 |

`word_345DA` 在 `sub_10000`（`loc_10751` 起）與 `sub_1BC9F` 另有用途，不在戰鬥這一支內。

跳到共同出口 `loc_211AD` 的只有三處：`0x1FCF5`（逃走格）、`loc_21042`（`0x21016` 起
倒下的隊員等於隊伍人數，或倒下的敵人等於敵人數）、`0x2117B`（戰場邊上答 y）。
出口先 `word_3AC5A = 0`，再依序分派：

```
word_34966 == word_30C6C                       → 打贏（loc_211CB）
loc_214BD：word_345DA == word_2DF2A 而且 ≠ 0xFF → 打輸（loc_214DE）
loc_214D4：word_345DE != 0xFFFF                 → 打輸（競技場與訓練戰）
loc_21592：word_345DA == 0xFF 而且 word_34966 == 0xFF
                                               → 逃走：sub_288D4(0)、0x17B ＋ 0x17C／0x17D
其餘                                           → 直接到 loc_21607，不印任何一句
```

戰場邊上的逃走只在 `0x21016` 兩個全倒條件都不成立時才問得到，所以帶到出口的兩個
計數都小於各自的總數、也不是 0xFF：一般戰鬥（`word_345DE == 0xFFFF`）落到最後一行，
**不印逃走那一句、也不畫逃走的戰鬥圖**，直接收尾；若在競技場或訓練戰問得到，會走
打輸那一條。

### 對 remake 的影響

- remake 原本兩條逃走都印「You flee for your life!」。改為只有逃走格那一條印
  （`State.FleeLine`）；戰場邊上答 y 直接回野外。`battle-flee` 收據同步改斷言。
- `VerdictFled` 是 remake 自己的去向值，不對應原版的單一變數；它與原版出口的差別只在
  訊息，兩條路之後都到 `0x21607`，與現行 `awardBattle` 的收尾相同。
- `sub_288D4` 的戰鬥結果圖（圖號 0 逃走、2 打輸、3 打贏、4 升級）remake 尚未畫，
  另列工作項。

### 更正

SPEC-014 §5、§6 原本寫「0xFF 寫入點未找到」，並把戰場邊上逃走沒印逃走那一句當成
remake 的缺口補上；依本節，那一句只屬於逃走格，已改回。

## RE-147：戰鬥結果圖 `sub_288D4` 的五個呼叫點

輸入同 RE-145。證據等級 `已證實`（靜態控制流）。素材格式見 RE-006（COMBPICS 七張，
前五張 296×144 由 `sub_288D4` 使用）。

`sub_288D4(n)` 開頭設 `word_3499E = 1`、`word_349A0 = 8`、`word_34A06 = 0x26`、
`word_34A0E = 0x98`，解出第 n 張之後以 `sub_19E9D` 貼到位元組欄 [1,38)、掃描列
[8,152)，也就是像素 (8,8) 起的 296×144；接著 `sub_1B6DC(7, 7, 0x131, 0x98, 0x0F)`
畫白框、`sub_1B7E9(7, 7, 0x131, 0x98)` 畫投影。

| 呼叫點 | 圖號 | 條件（RE-146 的出口分派） | 前後 |
|---|---:|---|---|
| `0x2125C` | 3 | 打贏且 `word_345DE == 0xFFFF` | 印 0x174 之後；接 `sub_1B100(5)` 等鍵，再印獎勵 |
| `0x2157B` | 2 | 打輸且 `word_345DE == 0xFFFF` | 印 0x17A 之後；接等鍵 |
| `0x215AC` | 0 | 兩個倒下計數皆 0xFF（逃走格） | 先畫圖，再印 0x17B ＋ 0x17C／0x17D，等鍵 |
| `0x2161F` | 4 | `word_345DE != 0xFFFF` 且 `word_3AC5A != 0`（打贏那一條加過一） | 接等鍵，再印升級 0x17E |
| `0x216B5` | 1 | `word_345DE != 0xFFFF` 且 `word_3AC5A == 0` | 賭注表 `[0x1B2A]` 取負之後；接等鍵，再結算 |

`word_3AC5A` 在出口開頭歸零，只有打贏那一條在 `loc_21238` 那一段（印完 0x174 之後）加一，所以競技場那兩條以它
分辨輸贏。五處都在第一次等鍵之前畫，後面的訊息只寫卷軸，不重畫戰場。

remake 以 `State.ResultPicture` 依去向、`RankFight` 與 `FleeLine` 回圖號，進戰利品畫面
（`BeginSpoils`）之後不再畫。`battle-spoils`、`battle-bar-flee` 兩份收據加上
`result_picture` 斷言；三條長路徑的戰鬥收尾軌跡多出同一欄。

## RE-148：參戰者 `+0x03` 由種族決定，磚塊 0x0C 擋住移動方式的後三格

輸入同 RE-145。證據等級 `已證實`（靜態控制流＋原版執行時記錄；飛行的語意見 RE-149）。

### 發現經過

#84 在原版逐格走 Theodoric 的主指令列時，移動方式那一列原版 7 格、remake 3 格。
原版進場記錄（`battle-alignment.json`）的 `+0x03`：Theodoric 2、Olear 1、四個空隊員槽 1、
敵人 0。remake 一律當 0。

### `+0x03` 的寫入點

| 位址 | 寫入 | 條件 |
|---|---|---|
| `sub_21D94` | 角色記錄 `+0x24`（種族）等於 3 寫 2、等於 2 寫 0、其餘寫 1 | `sub_2193A`（`loc_1EF2A` 進戰鬥）逐一呼叫六個隊員槽；`sub_2818D` 治好隊員的腿時再呼叫 |
| `sub_277F4` 的 `loc_27A5B` 之後 | 0 | 部位血量 byte 大於 0x7F（廢掉）而且部位 > 3（腿） |
| `sub_21FCD` 的兩條 | 1（原本是 0 才寫）、2 | `sub_21E0B` 依穿戴欄種類位元呼叫；現行資料下走不到（RE-141） |

種族 0…3 是 Human、Elven、Dwarven、Kelden（RE-074 的表），所以 Kelden 2、Dwarven 0、
其餘 1。同一個 `loc_27A5B` 分支在部位 > 1（手臂或腿）時先印 0x152、把 `+0x25`
（指令碼）清成 0，這一回合還沒做的那一手就沒了。

### 移動方式列的條件（更正 RE-085）

```
loc_1F846：+0x03 == 2 或 +0x1E != 0 才往下
loc_1F87E：sub_24E2B(0, 8) → word_3499A（腳下那一塊）
           == 0x0C 而且 +0x1E == 0 → 跳過（loc_1F8D8）
           其餘                    → 推 0x3F、0x40、0x35（loc_1F8B4）
```

RE-085 與 SPEC-010 原本寫成「腳下是 0x0C 才推」，方向相反。Theodoric 站的格不是 0x0C，
所以原版有 7 格。

### Kelden 會飛（`已證實`，見 RE-149）

只有 Kelden 叫得出後三格；選了之後 `+0x1E` 設起來，大部分擋路磚穿得過去、只被同樣
`+0x1E` 非零的人擋（RE-085）；解除的指令 0x28 印記錄 0x11B「lands!」（RE-124）。
說明書的移動一節證實這就是飛行（RE-149）。remake 的識別字沿用 Mounted 系列名稱。

### remake 的修正

- `MoveAbility(種族)`；`battleMember` 帶種族，建場時寫 `Flag03`。
- `Take`：手臂或腿廢掉清 `Command`，腿廢掉清 `Flag03`。
- `castArea`：治好隊員的腿依種族重設 `Flag03`。
- `MoveForms`：腳下不是 `StuckTile`（0x0C）或 `Flag1E` 非零才推後三格。
- 原版逐格收據 `docs/verification/planning-cells-20260927/`：十一組全部一致。

## RE-149：`+0x1E` 是飛行，磚塊 0x0C 是洞穴與迷宮的地面

證據等級 `已證實`。

### 飛行

說明書第五章移動一節（`docs/manual/chapters/05-coming-to-blows.md`，印刷頁 30–31）：
MOVE 叫出 WALK、RUN、SPRINT；「凱爾登族，或持有魔法物品而能飛行的其他種族，還能在
戰場上飛行」，另有 FLY、FLY FASTER、ZOOM 在空中移動一、二、三格，LAND 返回地面。
對到程式：

| 說明書 | 圖號 | 程式證據 |
|---|---|---|
| WALK、RUN、SPRINT | 0x3C、0x3D、0x3E | 0x3E 要 `+0x03 != 0`（Dwarven 為 0，RE-148） |
| FLY、FLY FASTER、ZOOM | 0x3F、0x40、0x35 | 要 `+0x03 == 2`（Kelden）；選了設 `+0x1E`（RE-085） |
| LAND | 0x28 | 清 `+0x1E`、印 0x11B「lands!」（RE-124） |
| 持有魔法物品的其他種族 | — | `sub_21FCD` 依穿戴欄位元把 `+0x03` 設成 2 的那一條（RE-141：現行 ITEM.LST 走不到） |

所以 `+0x1E` 是「飛在空中」。RE-093 讀成騎乘、RE-124 讀成下馬，程式註解與 SPEC-010
改為飛行與降落；識別字（`CmdMountedMove`、`MountedSight`、`MountingForm`）沿用。

### 磚塊 0x0C

一般遭遇的地形生成只用 0x09、0x0A、0x0D（`Generate`／`Scatter`），0x0C 只出現在
任務戰場。統計 `assets/original-derived-png/ega/BATTLE/battle-map-*.png` 的格值，
28 張裡 24 張有 0x0C（12…549 格）。以 `battle-tiles-08.png` 拼出地圖、把 0x0C 標紅後
（`workplace/tile0c/`），標紅的格全部落在牆圍起來的洞穴通道與迷宮內部，外面的地表、
水面與樹叢一格都沒有。圖集上它是黑底夾橘綠斑點的那一塊（第 1 列第 2 塊）。

合起來的規則：站在洞穴地面上叫不出飛行三格（`loc_1F87E`），飛在空中踩到它走不動
（`0x2647D`）——在頂上有遮蔽的地方不能飛。「因為有頂」是依地圖位置的解讀；規則本身
照原版位元組實作，不依賴這個解讀。

## RE-150：`word_2DF2C` 是所在城鎮，資料頁在城鎮戶外與野外都能按 1…6 打開

輸入同 RE-145。證據等級 `已證實`（靜態控制流）。

`word_2DF2C` 是目前所在的城鎮編號（RE-058、RE-066：`sub_15920` 以它組城鎮檔名，
進城時由世界地圖的城鎮記錄設成 1…7）。野外迴圈 `sub_29004` 開頭把它設成 0
（反組譯第 51793 行）。物品頁與隊伍立繪頁的背景依它分兩條：非零畫木屋內裝上下兩半
（KOLPICS 5 ＋ 13），零畫第 4 張整張——也就是**在野外打開這兩頁時**的背景。

角色資料頁 `sub_15ABF` 有三個呼叫者：

| 呼叫點 | 所在迴圈 | 觸發 |
|---|---|---|
| `sub_11A93:loc_13CF6` | 建築內 | MIRROR |
| `sub_10000:loc_10DA4` | 城鎮戶外 | 鍵值 0x31…0x36（`1`…`6`） |
| `sub_29004:loc_29652` | 野外 | 同上 |

後兩處相同：`word_345DA` 落在 0x31…0x36 時減 0x31 得到第 n 名，再掃六個角色槽
（`[0xBB88 + 0x300 × i]` 第一個 byte 非零算一名，`0x10D5B`／`0x29609`）找第 n 個在籍的，
找到就保存 `word_2DF3C` 與 `byte_30C7E`（野外另存 `byte_30C7F`）、呼叫 `sub_15ABF`、
回來再還原。

remake：`Session.OpenSheetOutside`（城鎮戶外的 `Key` 在 `ModeMap` 收 `1`…`6`，野外由
`playToken` 在主迴圈狀態下轉交），暫借 `Inside` 掛資料頁，U-TURN 還原打開前的模式、
畫面與圖示列白框；發言者換成第 n 名、不還原。野外那一份 `Inn.Wild` 讓物品與隊伍立繪
兩頁的背板改畫 KOLPICS 第 4 張（`sub_1103F(0x20)`，RE-127 的表）。收據
`docs/verification/player-path/sheet-outside`。

## RE-151：野外時刻的成本表是用步伐的 Y 位移查的

輸入同 RE-145；執行時觀測用 dosgolem `968ca77`，收據
`docs/verification/world-clock-probe-20260927/`。證據等級 `已證實`（靜態控制流＋
原版記憶體實測）。

### 靜態

`sub_297F2` 開頭：

```
ax = word_2FA2C                  ; 隊伍移動率
bx = word_39A54
al = [bx + 12B8h]                ; 查表
word_2DF40 -= 2 × (al + ax)
```

`word_39A54` 在野外迴圈 `sub_29004` 裡是這一步的 **Y 位移**：`0x2913C` 起依鍵碼
設成 −1／0／+1（`word_39A4E` 是 X 位移），換格時 `loc_292EB` 改成世界座標的 Y 差
（同號），循路踏出道路那一步 `loc_29365` 清成 0。`sub_297F2` 呼叫的 `sub_29987`
把地形碼寫進 `word_3499A`，不動 `word_39A54`。所以索引永遠是 −1、0、+1，查到
DGROUP+0x12B7…0x12B9 的 `00 0A 0A`（EXE 裡逐 byte 讀出，後面接著八種地形的表）。

### 實測

`tools/oracle/book_startup_test.go` 的 `KOL_BOOK_CLOCK_PROBE`：出城後同一份狀態，
四個方向各走八步，每一步記下時刻（`DS:0x70`）、`word_39A54`（`DS:0xBB84`）、
移動率（`DS:0x1B5C`）與地形碼（`DS:0x6ACA`）。DS 位移＝IDA 線性 − 0x2DED0。

| 方向 | `word_39A54` | 每步扣 | 地形碼 | 移動率 |
|---|---:|---:|---:|---:|
| 上 | −1 | 40 | 7（平原） | 20 |
| 下 | +1 | 60 | 7 | 20 |
| 左、右 | 0 | 60 | 7 | 20 |

三十二步全部符合 `2 × ([0x12B8 + dy] + 20)`；平原的表值 8 從未出現。

### 時段在扣之前判

`sub_297F2` 第一件事就是呼叫 `sub_29987`，依**還沒扣**的時刻算時段，與 `word_2DF42`
（上一次的時段）不同才處理：`sub_29B40` 重畫標籤、`sub_2A4E5` 擲遭遇，最後
`0x29A83` 擲天候。換日分支則在 CAMPING! 等完那一鍵（`sub_144C3`）之後才再呼叫一次
`sub_29987`，那時時刻已歸位成 4200，時段由 TWILIGHT 換成 DAWN。

實測（同一份探針，往西十六步並讀 `word_2DF42`）：第 14 步時刻 3360 跨過門檻、時段仍是 0，
第 15 步開頭才換成 1，而且那一下擲出遭遇、原版停在遭遇裡等鍵。

`sub_29B40` 只做標籤：`sub_1BA9D` 畫框、印記錄 `0xD5 + word_2DF42`（時段）與
`0xDA + word_3499A`（地形）。SPEC-011 §1 原本把它當成天候重擲，因而寫成「遭遇接在
天候之後」；實際順序是遭遇在前、天候在後。

### 對舊量測的解釋

原版錄影（DOSBox-X）每一張畫格比按鍵晚一拍：`world-road-run1` 按下 DOOR 那一格的
畫格還停在城門提示，下一次按鍵才出現野外地圖。加上時段本身晚一步才換，兩次量測都
與上面的規則逐步相符：

- `world-clock-run2`：東西每步 60，第 14 步時刻 3360 跨過門檻、第 15 步換 MID MORN，
  錄影在標為「第 16 步」的那一張才看到。
- `world-road-run1`：往北十二步（40）、循路先西北三步（40）再往西（60），第 7 次循路
  跨過、第 8 次換，錄影在第 9 次看到。

### 更正

RE-077 與 SPEC-007 原本寫「每步扣 `2 ×（地形成本＋移動率）`，平原 56」，並另立循路
每步 20 的常數；SPEC-011 §1 寫遭遇在天候之後；remake 也在跨過門檻那一步就換時段。
前兩者是從錄影裡標籤換的時機反推式子，沒有把錄影晚一拍與時段晚一步算進去，兩組數字
各自湊得上但彼此不一致。remake 改為依 dy 查表、先判時段再扣、遭遇在天候之前，
`RoadStepCost` 移除。

## RE-152：`sub_2A39B` 是野外整頁重畫

輸入同 RE-145。證據等級 `已證實`（靜態控制流）。

`sub_2A39B`（反組譯第 54359…54425 行）依序：`sub_1103F(0)` 畫背景、
`sub_1B6DC(0x67, 0x39, 0x128, 0x9A, 0x0F)` 與 `sub_1B7E9` 畫地圖框與投影、`sub_115D1`
隊員格、`sub_17095` 日期框、`word_39A52 = 0xFFFF` 後 `sub_13E82`、`word_2DF3C` 非零時
`sub_11722(1)` 畫圖示列、標籤框投影，最後 `sub_29987` 判時段與 `sub_29B40` 重畫標籤。
呼叫者是 `sub_29004:loc_290FD`（進野外）與 `sub_29987:loc_29A4B`（遭遇打完）。後者接著在
`word_2FA2A`（道路旗標，RE-070）非零時清空圖示列、補回 0x17／0x18（ROAD、SIGNPOST）並
重畫。SPEC-011 §10 原列為未解的兩項因此關閉。

## RE-153：問部位那一頁的人形框

輸入同 RE-145。證據等級 `已證實`（靜態控制流）。

`sub_2818D` 效果 6 的「要選部位」分支（`loc_28484`）：`sub_1BA9D(8, 0x52, 0x8E, 0x9D, 0x0F)`
重畫左下角人形框；保存 `word_37D2A`、改成目標 `word_3237E`；目標索引 < 6 時以
`0x47 + [角色 + 0x1A]`（性別）、否則以 0x49 呼叫 `sub_27E20`；還原 `word_37D2A`，接著印
0x184 起的問句。規劃段的人形框 `sub_2324F`（`loc_23435` 起）用同樣的參數呼叫同一支，
另外在 x 0x84 以 `sub_1B779` 畫兩段疲勞直條；問部位這一條沒有畫直條。

`sub_27E20` 的底圖、矩形表與傷勢遮罩已由 `TestBattleBodyOverlayOriginal`（144 組）與
SPEC-018 的資訊框收據對原版驗過，這一頁沒有新的圖庫或幾何，SPEC-012 原本「圖庫與幾何
只到強推論」的說法關閉。remake：`BodyPanel` 在 `PromptArea` 時取 `Area.Target`，
`FatigueBar` 為假。


## RE-154：穿戴欄的魔法物品、第二輪移動與 Shade Ring

輸入同 RE-141（`KOLTOWN-unpacked.EXE`，SHA-256
`01f6f9a95c4adf8e9da59fa83bae57aa282e5576767b41bfc2f23302aeb9d1d2`），讀既有整份反組譯的
`sub_21E0B`、`sub_21FCD`、`sub_22084`、`sub_24C35`、`sub_2886C` 與 `sub_1E3A8` 的
`0x1F05C`、`0x1FBF9`…`0x1FCF5`、`0x20927`…`0x20A52`；資料對照
`assets/original-derived-data/town-buildings.json`。證據等級 `已證實`（靜態控制流與資料），
另註明者除外。

### 過得了 `sub_21E0B` 過濾的東西（`已證實`，更正 RE-141／RE-118）

RE-141 的過濾條件（格內 `+0x0D` 大於 0x7F）正確，但「放得進那四格的東西種類 byte 都是 0」
只查了 `ITEM.LST` 與原始名冊。任務獎品與商店貨架上有五件過得了：

| 物品 | 來源 | 部位 | `+0x0D` | 最低兩位元 | `sub_21FCD` 設的 | `+0x0F` |
|---|---|---|---|---|---|---|
| Flying Cloak | 任務獎品 | 3 | 0x83 | 3 | `+0x03 = 2` | 0x00 |
| Courage Coat | 任務獎品 | 3 | 0x82 | 2 | `+0x06 = 1` | 0x01 |
| Shade Ring | 任務獎品 | 8 | 0x81 | 1 | `+0x05 = 1` | 0x14 |
| Speed Boots | 任務獎品 | 5 | 0x80 | 0 | `+0x04 = 1`，`+0x03` 為 0 補 1 | 0x00 |
| Shoes | 商店 | 5 | 0xE0 | 0 | 同上 | 0x00 |

`sub_2193A` 逐名先呼叫 `sub_21D94`（種族，RE-148）再呼叫 `sub_21E0B`，所以穿 Flying Cloak
的 Human 也會飛（說明書「持有魔法物品而能飛行的其他種族」，RE-149），穿 Speed Boots 的
Dwarven 叫得出 SPRINT。治好腿時 `sub_2818D` 只重跑 `sub_21D94`，穿戴帶來的 `+0x03` 不會
回來，remake 相同。

### 四個磨損呼叫（`已證實`）

`sub_21E0B` 每一格過了過濾就呼叫 `sub_22084(格位址, 1)`：
`耐久 +0x0B −= ([+0x0F] & 0x20) × 1`，減成負的就把整格 16 byte 清零、回 1。之後再看
`+0x00` 還是不是非零才呼叫 `sub_21FCD`。上表五件的 `+0x0F` 都沒有 0x20，所以這四個呼叫在
現行資料下不改任何東西；remake 不做這一步，與原版一致。

### 第二輪移動（`已證實`）

主迴圈跑完（`0x2091D` 的 `word_2F972 < 0`）之後，`0x20927` 依同一個出手順序再走一輪：
沒退出、不是空位、指令是 0x27 或 0x3F 的人，依方式圖號再呼叫移動 `sub_26384`：

| 圖號 | 說明書 | 多走 |
|---|---|---|
| 0x3C、0x3F | WALK、FLY | 0 |
| 0x3D | RUN | `+0x04` 非零才 1 |
| 0x3E | SPRINT | 1；`+0x04` 非零再 2 |
| 0x40 | FLY FASTER | 1 |
| 0x35 | ZOOM | 2 |

加上主迴圈那一步，WALK／RUN／SPRINT 是 1／1／2 格、FLY／FLY FASTER／ZOOM 是 1／2／3 格
（說明書印刷頁 30–31 的飛行三式相符）；Speed Boots 與 Shoes 讓 RUN 變 2、SPRINT 變 4。
這一輪結束時 `0x20A52` 把 `word_37D2A` 設 0，接著是回合收尾的那個迴圈。

### Shade Ring：找目標的篩選遮罩 0x10（`已證實`，更正 RE-118）

`sub_24C35` 的遮罩 0x10（`0x24D76`…`0x24DC8`）：`sub_252CB(找人那一名的智力,
word_3AC5E)` 過關，而目標的 `+0x05` 非零，那一格就當沒有人。`word_3AC5E` 是 AI 開頭擲的
那一次智力骰，整支決策共用。RE-118「`+0x05` 恆為 0、條件恆真」只在沒有人戴 Shade Ring
時成立。remake 現在照原版在 AI 開頭擲這一次（RE-159 推翻「延到用到才擲」的近似）。

### 酒館逃走的任務物品分支（`已證實`，更正 RE-143）

`0x1FC93` 的 `jg` 沒跳（骰**不大於**門檻）時走的是 `loc_1FCB4`，不是跳過：

```
rand(100) > 門檻 而且 [word_37D2A]+0x06 == 0 → 丟（手上那件是武器時）
其餘 → sub_2886C(0x30) 非零（任務戰鬥而且手上那件與任務要的 16 byte 相同）→ 丟
```

所以手上拿著任務要的那件武器，骰多少都會丟下。RE-143 的虛擬碼漏了骰過關那一條。

`word_37D2A` 在這裡沒有指向逐名的 `var_2`：規劃段 `0x1F05C` 每個位置把它設成那一個的
索引，逃走格在規劃段之後，所以讀到的是規劃段留下的值（`強推論`：規劃段中途呼叫的
`sub_24131` 等函式也寫它，最後的值未逐一核對）。remake 以逐名自己的 `Flag06` 代入，
只有隊上有人穿 Courage Coat 時才可能與原版不同。

### remake

- `Member.Charms`（部位 3／5／7／8 的種類 byte）→ `Actor.ApplyCharms`，接在 `MoveAbility` 之後；
  `Flag04`、`Flag05` 新增，`Flag03`／`Flag06` 由它設。
- `Act` 的主迴圈之後跑第二輪（`ExtraSteps`）。
- AI 的 `enemySmart`／`hiddenFrom` 接進反制掃描、找目標、撤退時的相鄰檢查。
- `BarFlee` 補上任務物品分支。
- 單元測試：`charms_test.go`（五件的旗標、多走表、第二輪順序、Shade Ring）、
  `TestBarFleeDropsQuestWeapon`。

## RE-155：傷害超過上限時的上限加倍與耐久

輸入同 RE-154。讀 `sub_26D76` 的 `loc_274D6`…`loc_2762E`、`sub_22229`、`sub_22296` 與
`sub_22084`。證據等級 `已證實`（靜態控制流與資料）。

### 上限加倍（`已證實`）

RE-133 的虛擬碼已列出「指令碼 != 0x29 且 (word_34A16 & [0x109C + 攻擊選項 − 2]) == 0 →
上限 × 2」（`loc_27525`／`loc_27546`），remake 的 `DamageRoll` 沒有這一步。`word_34A16`
是這一擊所用那件東西的種類 byte，遮罩與攻擊分數減半那一張（`0x109C`）相同；攻擊選項
0、1 讀到表前的 `0x109A`／`0x109B`，也就是攻擊式基礎權重表（`0x1092`）的最後兩筆 6、5。
與攻擊分數減半不同，這一條不看「攻擊選項 > 1」。

### 超過上限扣的是哪一件（`已證實`）

```
loc_275C2：格 = 0x30
           指令碼 == 0x29（徒手）→ 格 = 0x100 + [0x0FD2 + 攻擊選項]
           sub_22229(word_37D2A)                    ; 指向攻擊者的記錄
           sub_22084(格, 傷害 − 上限) 回 1 → [攻擊者 + 0x25] = 0   ; loc_27608
           傷害 = 上限
```

`sub_22229` 看參戰者記錄 `+0x01`：隊員走 `sub_22278`（角色記錄），怪物走 `sub_22296`
（`0xCD92 + (索引 − 6) × 0x80`，怪物記錄）。所以：

| 攻擊者 | 指令 | 扣的那一格 |
|---|---|---|
| 隊員 | 武器、射擊 | `+0x30` 手上那件 |
| 隊員 | 徒手 | 那一式用的穿戴品（`UnarmedSlots`，頭槌是 HEAD） |
| 怪物 | 武器、射擊 | 怪物記錄 `+0x30`：**穿戴欄第一格**，不是手上的武器（`+0x20`） |

`sub_22084` 只扣 `+0x0F` 有 0x20 的東西（RE-154）。全部資料裡有這一位的：Cloth Pants、
Leather Hood、Skin、Magic Ingot、Black Ingot 與法術記錄（法術不在這些格裡）。會碰到的是：

- BRIGAND（28）、BANDIT（29）穿戴欄第一格是 Leather Hood，CYCLOPS（2）是 Skin：它們用武器
  或射擊打出超過上限的傷害，就磨損自己的頭部護甲，磨光了連護甲帶這一手的指令一起清掉。
- 隊員戴 Leather Hood 頭槌、或手上拿著兩塊 Ingot 攻擊時。

踢、盾擊、拳用的 FEET／SHIELD／HANDS 三格在資料裡沒有帶 0x20 的東西。

怪物徒手（0x29）會算出 `0x100` 以後的位移，超出 0x80 的怪物記錄；AI 不出 0x29
（RE-116：沒有武器時出 0x26 去撿），這一條走不到，remake 不做。

### 原版對拍（`已證實`）

`TestDamageCapMatchesOriginal`（`-tags oracle`，dosgolem 呼叫 `sub_26D76`）：力量 250、
1 骰 2 面、攻擊選項 0。指令 0x21、`word_34A16` 為 0 時原版夾到 6（上限 3 加倍），種類 6
（含遮罩 6 的位元）與指令 0x29 都夾到 3，remake 三組相同。修改前 remake 第一組是 3。

### remake

- `damageRoll` 依 `capMask` 加倍上限並回傳超出量；`Outcome.OverCap`。
- `State.WearOverCap`：近戰與射擊結算之後依上表扣耐久（`wearItem`），扣光清掉那一格
  （護甲 `breakArmour`、手上那件 `breakHandItem`）並把指令碼清成 0。
- 單元測試 `overcap_test.go`；`TestArmourBothAttackPaths` 的武器改帶種類 6，維持原本
  「上限 8 被護甲擋完」的情境。

## RE-156：競技場與賭場的肖像

輸入同 RE-141。讀 `sub_2B454` 與它的兩個呼叫點。證據等級 `已證實`（靜態控制流與資料）。

```
sub_2B454(n)：矩形 = 欄 1…0x0C、掃描列 0x40…0x80   ; word_3499E／349A0／34A06／34A0E
              sprintf(0x2D50, [DS:0x18A8] "comb%s", [DS:0x670 + 5 × word_2DF64])
              sub_10F9C(n, 0x2D50)                  ; 載入並貼上第 n 張
```

`DS:0x670` 起每 5 byte 一個模式後綴，EGA（`word_2DF64 = 0`）是 `pics`，所以檔名是
COMBPICS。字串由 unpacked EXE 以骰面表（`DS:0x00D4`，檔案 `0x203A4`）定出 DS 基底後讀出。
兩個呼叫點：

| 位址 | 圖號 | 前後文 |
|---|---:|---|
| `0x2ABD2` | 6 | 進競技場，畫完外框之後；接著 `sub_1B7E9(8, 0x40, 0x5F, 0x7F)` 投影、印記錄 0xEB |
| `0x2ADCB` | 5 | 換到賭場：記錄 0xEC、`sub_1452D` 清文字區（不等鍵）、記錄 0xF0 之後 |

RE-014 已確認這兩張各為 88×64，矩形與建築肖像 `town.Portrait` (8, 64) 同一格。
remake：`EnterArena` 設 COMBPICS 第 6 張，`openBooth` 印完 0xF0 後換第 5 張；兩種介面
沿用建築肖像的繪製與投影。單元測試 `TestArenaChoose` 檢查兩個時點。

## RE-157：KOLBOOK 的圖像與盾牌編輯器

輸入 `KOLBOOK.EXE`（SHA-256 `2cada028…e5832`），IDA Pro 9.4 產生整份反組譯
（`tools/ida_probe_kolbook_asm_dump.py`，只留本機）。完整行為契約見 SPEC-036，
這裡只記結論與推翻紀錄。證據等級 `已證實`（靜態控制流），另註明者除外。

- 主體 `sub_1293E(n)`：`n = 0` 編 CHARPICS、`n = 1` 編 SHLDPICS；一筆 760 bytes，40 × 38 個
  4 位元像素。放大圖每格 4 × 4 像素，色盤 4 × 4，工具列 8 格。
- 兩種模式（`word_1A36C`）：工具列與色盤、畫布。滑鼠命中三個區域之一或按 ESC 就翻到
  另一種模式。
- 工具 0、2 離開，1 放棄修改重載，3 填滿，4 右移、5 上移（皆繞回），6 水平鏡射、7 垂直鏡射。
- 有修改才問 BOOKDATA 0x3A「SAVE CHANGES」，答 y 寫回整個 0x2F80 bytes 的檔案；沒修改或答 n
  不寫檔。

### 推翻紀錄

RE-052 記「原版是滑鼠驅動的，現有的鍵盤 oracle 走不完」以及「ESC 沒有作用」。編輯器實際上
鍵盤與滑鼠都能操作全部功能，ESC 在編輯器裡是切換模式；RE-052 那三次 ESC 畫面沒變的原因
仍 `未知`（見 SPEC-036 第 4 節）。所以鍵盤 oracle 走得完這個編輯器，不需要送滑鼠事件。

## RE-158：正常戰鬥六個回合的執行段同狀態比較

輸入：dosgolem（`~/cht/dosgolem-kolrand` `968ca77`）正常路徑 seed 1 那一場 Olear、Theodoric
對一隻 SLEDGE（與 RE-145／planning-parity-20260911 同一場）。`tools/oracle/book_startup_test.go`
的 `KOL_BOOK_EXECUTE` 模式在 `sub_1B5A8`（rand）、`sub_1A8FD`（印記錄）、執行段入口
`0x1FD21`、下一回合 `0x1EF3A`、戰鬥出口 `0x211AD` 掛 `OnCall`，記下每回合入口與結束的
參戰者記錄、耐力疲勞、32 位元亂數狀態，以及每一次擲骰的 n 與呼叫點；等鍵 `sub_1B100`
只在執行段 stub。收據 `workplace/battle-first-round-20260928/battle-rounds.json`（只留本機，
SHA-256 見 `docs/verification/battle-rounds-parity-20260928.md`）。六個回合，第 5 回合起
SLEDGE 打中 Olear。靜態讀碼同 RE-141。證據等級 `已證實`。

`TestOriginalNormalRoundsExecution` 以每回合執行段入口的狀態與亂數接手，比擲骰序列、
亂數終態與回合末欄位。先抓到三處不同，修正後六回合全部一致：

### 近戰防禦選項為 0 不擲防禦骰

`sub_26D76:0x27204` 讀對手 `+0x24`，為 0 就把防禦分數設 0 直接跳命中（`0x27220`→`0x2745A`），
不擲骰、不加招架次數。remake 原本分數雖為 0 卻照擲一次，後面傷害、部位、護甲整串骰序錯開。
射擊（`0x271E3`）不經這一關，照擲。

### 擊退只在傷得夠重時判

判定在受傷那一支 `sub_277F4` 的 `loc_27B56`，只從「causing … wound」那一條進來
（`0x27AE0`）：傷害 < 0x10 印 0x155 後把傷害值歸 0、< 8 印 0x154 就離開；0x10…0x17 印 0x156、
0x18 以上印 0x157，才進擊退。傷害為 0、倒下、部位廢掉的分支都不經過這裡。進來之後
`rand(100)` 一定擲，體型差不是正的也擲（`0x27BC4`）。`0x27BB8` 把體型差的一半加進
`var_4`，但 `var_4` 在使用前被方向骰覆寫，那一步沒有作用。

### 疲勞、挨傷與招架次數在回合收尾才結算

`0x20A52` 把 `word_37D2A` 設 0，接著 `0x20A5B`…`0x20F9D` 依參戰者索引逐名：空位跳過、
退出戰鬥的跳到 `0x20E64`；其餘在 `0x20A8B` 讀 `+0x25` 進 `word_31122`，做疲勞收尾
（`0x20AF8` 起）與力竭；`0x20E64` 把 `+0x2D` 搬進 `+0x2A`、`+0x2D` 與 `+0x0F` 歸零；再做法術倒數
（`0x20F01`）。這個迴圈在主迴圈與第二輪移動（RE-154）之後。敵人的 `+0x25` 在這裡清 0，
隊員的留著（收據：SLEDGE 每回合結束 0x27→0、Theodoric 的 0x29 保留）。

### 規劃段按 YES 才換人

選指令寫回（`0x1FA6D`）之後跳 `loc_1F16A` 重畫同一名的指令列與摘要；`sub_228B7` 回 7（YES）
才跳 `loc_1FAC4` 設 `+0x22`、換下一名（`0x1F38D`）。收據裡 Theodoric 寫回徒手之後畫面仍是他，
按 YES 才輪到 Olear。remake 依 RE-160 照做。

### 推翻紀錄

- RE-142 把 `0x20A8B` 說成「每個參戰者輪到時」讀指令碼、疲勞看出手前那一份；它其實是回合
  收尾迴圈，疲勞讀的是出手之後的 `+0x25`。
- RE-131 與 SPEC-009「疲勞每一手更新一次」、remake 在各人出手後做疲勞與挨傷搬移，更正為
  回合收尾。
- RE-095 與 remake「命中就判擊退」，更正為上述條件。

### remake

- `Resolve`：對手防禦選項為 0 不擲防禦骰。
- `KnocksBack`：擊退條件；`Knockback` 一定擲 rand(100)。
- `Act`：出手與第二輪之後加回合收尾（`Exec.settle`），力竭獨立成一步；怯戰還原指令碼。
- 測試：`TestOriginalNormalRoundsExecution`（`tools/run_original_parity_tests.sh`）、
  `TestSettleAfterEveryoneActed`、`TestFlinchKeepsCommand`。

## RE-159：敵人規劃的同狀態比較與 AI 權重的真正來源

輸入與工具同 RE-158，探針 `tools/oracle/book_startup_test.go` 的 `KOL_BOOK_EXECUTE` 模式
另掛三處：AI 入口 `sub_2374C`（參戰者記錄、`+0x22`、亂數狀態，存 `enemy_plans`）、
加權輪盤入口 `sub_25A3A`（共用緩衝 `byte_37CF8` 前 0x30 byte、`word_30916`、
`word_30D06`／`word_2F940`、`[word_39A48]+0x2D`，存 `ai_picks`），以及共用緩衝
DGROUP `0x9E48`…`0x9E52` 的寫入監看（`scratch_writes`、`scratch-writes.json`）。收據只留
本機，SHA-256 見 `docs/verification/battle-rounds-parity-20260928.md`。靜態讀碼用
`KOLTOWN-unpacked.EXE.asm`（IDA Pro 9.4）。

`TestOriginalNormalEnemyPlanning` 從原版每一回合 AI 進場那一刻的狀態與亂數接手跑
`PlanEnemy`，比擲骰序列、之後的亂數狀態，以及寫回的 `+0x25`／`+0x23`／`+0x24`／`+0x28`
（取同一回合執行段入口的記錄）。第 2…6 回合（第 1 回合 AI 在探針開始記錄之前）全部一致。

### 開頭兩次智力骰（`已證實`）

`0x237A6` 擲 `rand(100)` 存 `word_3AC5E`，找目標遮罩 0x10 整支決策共用；反制掃描前
`0x23C1A` 再擲一次 `rand(100)` 給 `sub_252CB(+0x0C, 骰)` 做檢定。收據每一回合 AI 段開頭
都是 `100 100`。

### 1/3 改移動只對 `+0x00` 非零的怪物擲（`已證實`）

`0x23CA7` 先看記錄 `+0x00`（怪物是 SPEC-029 的遠程能力值），為 0 直接跳 `0x23CD6`
攻擊，不擲 `rand(3)`。SLEDGE 的 `+0x00` 是 0，收據裡貼身時沒有這一骰。

### 三張基礎權重由怪物記錄決定（`已證實`）

`byte_399D6` 是 DGROUP `0xBB06` ＝ 載入緩衝 `0xB966 + 0x1A0`。`sub_1A4FE` 把怪物記錄讀進
`0xB966`，所以它由檔案載入寫入，靜態 operand 掃描看不到。它同時是攻擊式權重的第 0 筆：
非零就抄記錄 `+0x1A0`／`+0x1AA`／`+0x1B1` 三張表。`TOWN0` payload 5…36 的 32 隻裡 30 隻
非零，只有 MUCK THING 與 LIZARION 走預設表。收據 `ai_picks` 的基礎權重是 SLEDGE 的
`7 2 2 2 2 2 7 7 2 1` 與 `1 6 7 1 7 1 5`，與抽取結果一致。

### 移動三式（`已證實`）

`0x239D7`…`0x23BB9`：兩腿 `+0x19`／`+0x1B` 都 < 0x80 且 `word_349B2` < 7 就把衝刺歸零；
否則環號 < 2 減半、`word_2FB4A` > 0x31 減半，再以 `sub_251B0(6, 0)`、`sub_2526C` 的比值
乘兩次（16 位元乘除）。正規化迴圈從索引 2 往下、`var_2` 到 0 就停，索引 0 不正規化。
`r = rand(256) − 1` 從索引 0 起逐項扣，扣成負的就選中，兩項都沒扣完就落在 2。
攻擊選項 `0x3C + 選中`，選中 0 防禦選項 2，否則 0；沒有等級加權。

### 攻擊式的情境列號與遮罩（`已證實`）

`sub_2578F` 的情境列號是 `word_30916`，不是對手的防禦選項。環 0 那條在 `0x23CA1` 設 7；
反制掃描那條由 `sub_253E7` 的 `var_8` 帶出：對方還沒規劃是 7（`0x255AF`），其餘各條是
對方的 `+0x24`。收據兩次攻擊式抽樣 `word_30916` 都是 7。

遮罩迴圈 `0x25802` 只寫 8 筆（`< 8`），`0x2585B` 卻乘 10 筆。第 8、9 筆讀共用緩衝
`byte_37CF8` +0x28／+0x29。收據裡這兩格是 9、10，整場沒有被寫過；寫入監看從戰鬥路徑
起點記到規劃，唯一的寫入者是 `sub_147DD:0x149DD`：旅店名冊加入清單把每一名可加入角色的
名冊索引依序寫在 `+0x20` 起。所以這兩筆取決於上一次打開名冊清單時的內容，名冊不到九名
可加入時是更早的殘值。這一場的名冊清單是 `1 3 4 5 6 7 8 9 10 11`。

靜態盤點（子代理初讀，主工作階段抽驗 `loc_131CF` 與 `sub_147DD` 的上界）：直接寫入這塊緩衝的
約 30 處，除了 `sub_147DD:0x149C4` 之外，上界都是常數，最遠到 +0x27（例如 `loc_131CF`
從 +0x20 寫三格、`sub_1716A` 寫 +0x20…+0x25、`sub_2578F` 寫 +0x20…+0x27）；`sub_1B94F`
只讀；`sub_1C0F6` 寫進這塊的那一處最多 8 byte。立即數 `9E29h`…`9E57h` 零命中。所以一般
遊玩中 +0x28／+0x29 只由名冊清單改寫（直接寫入 `已證實`；以執行期指標做的間接寫入靜態
掃不到，上述動態監看期間沒有出現）。BSS 在程式啟動時清零，從未打開名冊清單時兩格是 0，
那兩式永遠抽不到。

`sub_147DD` 有兩個入口：建築動作 6（COMPANION，`0x13D2E`→`0x12903`），以及住宿後隊伍
空了、`Do you wish to quit?` 答 NO（`0x128A5`）。

### 推翻紀錄

- RE-092「`byte_399D6` 恆為零、永遠走預設表」：它在載入緩衝裡，由怪物記錄決定。
- RE-154「智力骰延到用到才擲」的近似：原版 AI 開頭擲一次，反制掃描前再擲一次。
- SPEC-008「抽攻擊式的列號是對手的防禦選項」：是 `word_30916`。
- remake 的移動三式（等級加權、全部正規化）與「1/3 改移動一律擲」。

### remake

- `Monster.AIWeights`（`monsters.json` 新增 `style_weights`／`location_weights`／
  `move_weights`），`State.AIWeights`；`EnemyStyle`／`EnemyLocation`／`EnemyMoveForm`
  改吃這一份。
- `EnemyMoveForm` 照上面重寫；`counterScan` 帶回列號，`enemyStrike` 以列號抽攻擊式。
- 使用者 2026-09-29 決定照原版模擬名冊清單殘值：`town.Session.RosterListTail` 在開名冊清單時
  記下第 8、9 名的槽號（`Candidate.Slot`），三種戰鬥建立時帶進 `State.StyleMaskTail`；
  只存在記憶體，不進存檔，程式啟動是 0。`StyleMask` 只留前 8 筆。
- 住宿後隊伍空了答 NO 改為進名冊流程（原版 `0x128A5`），原本只回建築畫面。
- 測試：`TestOriginalNormalEnemyPlanning`、`TestMonsterAIWeights`、`TestRosterListTail`、
  `TestFaithfulInnStayQuitNoOpensRoster`、
  `TestEnemyMoveFormZeroesSprintWhenLegsAreFine`、`TestEnemyPlanRollsIntellectTwice`。

## RE-160：規劃段按 YES 才換人與指令列的目標標記

輸入與工具同 RE-158（`KOLTOWN-unpacked.EXE` SHA-256 `01f6f9a9…d1d2`，IDA Pro 9.4，
IDA linear）。使用者 2026-09-29 決定規劃段照原版流程（worklist `planning-yes-confirm`，#102）。
證據等級除另註明外 `已證實`（靜態控制流逐條讀過）。

### 流程

隊員輪到時 `0x1F155`：`sub_223C0` 以那一名為中心重畫地圖，接著落到 `loc_1F16A`。
`loc_1F16A`…`loc_1F38D` 畫目標標記（下一節），`0x1F38D` 呼叫 `sub_228B7` 等輸入：
回 7（YES）跳 `0x1FAC4` 設 `+0x22 = 1`、`word_2F972++`，換下一名；其他圖號進分派表
`0x1FA02`，各條收尾都到 `0x1FA6D` 寫回 `+0x25`／`+0x23`／`+0x24`，再 `jmp loc_1F16A`
回到同一名。`sub_11722` 的鍵值分派讀到 Return（0x0D）時把白框 `word_2DF3A` 歸零，
所以每次回到指令列白框都在 YES。

隊員的 `+0x25` 在回合收尾不清（RE-158），收據裡 Theodoric 六回合都是 0x29、Olear 都是 0：
新回合直接按 YES 就是沿用。

### 目標標記（`0x1F16A`…`0x1F38D`）

**2026-10-01 RE-171-source 勘誤：主列重建重載目前人物指令。** 下列「新回合第一名
看到上一個寫入者」是原研究漏追前置呼叫的舊結論，保留作追溯，不再適用。
輸入 `KOLTOWN-unpacked.EXE` SHA-256
`01f6f9a95c4adf8e9da59fa83bae57aa282e5576767b41bfc2f23302aeb9d1d2`，IDA Pro 9.4、
IDA linear：`0x1F16A` 先呼叫 `sub_249AE`，`0x249C5` 讀目前人物 `[bx+25h]`，
`0x249CB` 寫 `word_31122`，之後才進摘要判斷。原版正常 gui7 plan-09→10 換人，
此值從前人的0x27回到目前人物的0；靜態讀寫鏈與畫格共同否定跨人物沿用。
等級為**已證實**，原名、位址及運算元均保留，完整出處見
[RE-171-source](20261001-target-cursor.md)。
另 RE-171 已證實有人條件只控制人物暫存重建，空格仍畫圓環；真正圓環由
`sub_11390` 疊 KOLPICS 單元5–9，`sub_1C683` 只重畫人物。以下白框實作為當時歷史，
目前契約及限域驗收見 [SPEC-010](../spec/010-combat-commands.md)。

指令碼取全域 `word_31122`，不是這一名的 `+0x25`。`word_31122` 由 `0x1FA6D`（隊員寫回）、
`sub_2374C`（敵人 AI）與回合收尾 `0x20A8B`（逐名讀 `+0x25`）寫入，所以新回合第一名看到的
是上一個寫入者的指令碼。

```
指令碼 ∈ {0x21, 0x29, 0x0D, 0x27, 0x3F}，或 0x23 且 +0x1D ≠ 0 → 要標（word_39A54 = 1）
0x0D 而且法術 +0x0E < 0x80                       → 當成 0，走面向那一格
0x23、0x0D → 記住的目標格 [0x1A74]／[0x1B36] 換成視窗座標（+4 − 自己），出了 0…8 不標
其餘       → 面向那一格：[0x0B76 + +0x28] 的 3×3 編號，列 n/3+3、欄 n%3+3
[0x6AE4 + 9×列 + 欄] 非零（那一格有人）才以 sub_1C683 重畫
```

`word_39A54` 經 `word_2EA1A` 傳進 `sub_228B7`：輸入模式變成 5，讀完鍵之後 `sub_223C0`
重畫地圖把標記擦掉。視覺效果與選目標格那一圈同為 `sub_1C683`，尚未對拍原版畫格。

### remake

- `commit` 寫回後重畫同一名的指令列（白框在 YES）；`CmdYes` 走 `confirm` 換人。
- `State.LastCommand` 對應 `word_31122`，在隊員寫回、`applyEnemy` 與回合收尾更新；
  `planSummary` 算出標記格，`ui/battle.go` 以白框畫出。
- `tools/drive_battle_script.py`：同一名同一回合第二次回到主指令列時按 RET 確認。
- 測試：`TestPlanningYesRepeatsLastCommand`、`TestPlanningSummaryMarksTarget`，
  既有規劃測試改經 `commitThenYes`。

## RE-161：點陣圖編輯器的畫面、滑鼠與圖像顯示位置

輸入：`KOLBOOK.EXE`（SHA-256 `2cada028…5832`）、`KOLTOWN-unpacked.EXE`（`01f6f9a9…d1d2`），
IDA Pro 9.4，位址為 IDA linear；KOLBOOK DGROUP 基底 0x19240。畫面組成與顯示位置由子代理
靜態讀出，主工作階段抽驗 `sub_18F3A:0x192D6` 與 `sub_1293E` 主迴圈、`sub_146CE` 的滑鼠段，
並以原版進場畫格逐像素核對畫面幾何。實作與對拍見 SPEC-036 與
`docs/verification/bitmap-editor-20260929.md`。

### 畫面（`已證實`）

背景是 BOOKPICS 第 3 張、工具列是第 13 張一條長圖；放大圖、預覽、目前顏色、色盤與存檔
問句的矩形見 SPEC-036 第 3 節。存檔問句與刪除角色的確認視窗同一個位置與樣式。

### 主迴圈與滑鼠（`已證實`）

- 進場：工具列模式、顏色 3、工具 0、游標 (20,20)、未修改、未落筆（`sub_1293E` 開頭）。
- 工具列模式：`End`／`,`／`<` 左移、`PgDn`／`.`／`>` 右移並繞回；Enter 執行；讀到模式旗標就
  切畫布；否則方向鍵改顏色（上下 ±4，mod 16）。
- 畫布模式：旗標先翻回工具列，已落筆就先畫目前那一格，再處理 `X`／`KP5`（畫點並抬筆）、
  `U`、`D`、`C` 與八向移動（兩軸繞回）。
- `sub_146CE(0x0E)`：工具列、色盤、畫布三塊命中規則與「屬於另一種模式時先補送」見 SPEC-036
  第 4 節。

### 圖像與盾牌的顯示位置（`已證實`）

KOLTOWN `sub_13D9A` 把名冊那一槽的 CHARPICS、SHLDPICS 複製到隊伍副本（DS 0x3254、0x54BA，
每格 0x2F8）。CHARPICS 副本畫在城鎮隊伍格、資料頁抬頭與戰鬥資訊框；SHLDPICS 副本只有
`sub_18F3A` 讀：畫完模板盾牌之後，型別等於 3 才以 `sub_1C70E(槽, word_3499E, word_349A0 + 1)`
1:1 不透明貼上。新角色的盾牌初值是 BOOKDATA 第 4 項（`sub_11820:0x1263D`）。

### 推翻紀錄

- RE-052「ESC 沒有作用」：ESC 切換模式，有滑鼠驅動時畫面不變（RE-157 已更正作用，
  畫面不變的原因在此補上，`強推論`）。
- SPEC-036 早先寫的色盤 y 61…148 是滑鼠命中範圍；實際繪製是 62…149。


## RE-162：任務鏈四個關鍵點的原版接手對拍

輸入：`KOLTOWN-unpacked.EXE`（SHA-256 `01f6f9a9…d1d2`），IDA Pro 9.4，位址為 IDA linear；
DGROUP 基底 0x2DED0。執行：dosgolem `~/cht/dosgolem-kolrand` `968ca77`，探針
`internal/oracle/quest_chain_test.go`（`KOL_CHECK=quest` 跑 `tools/oracle/check_updated_dosgolem.sh`）。
做法是「關鍵點接手」：把狀態直接寫進原版記憶體，從常式或函式中段呼叫，比它寫回的欄位與
remake 同一條規則的結果；不跑整條原版路徑、不比畫面。函式中段用一段入口橋建好
`sub_1E3A8`／`sub_11A93` 的堆疊框再遠跳進去，出口那一格暫時改成帶回傳碼的 `retf`。
訊息輸出（`sub_1A8FD`、`sub_14234`）、捲軸開關（`sub_1C1A4`／`sub_1C1BF`）與等鍵
（`sub_1B100`、`sub_144C3`）以替身記錄引數或回傳指定鍵；其餘都是原版指令。

### 四個關鍵點（`已證實`）

| 關鍵點 | 原版位址 | 組數 | 結果 |
|---|---|---|---|
| 標成完成 | `sub_28F5D` 整支 | 24 地點 × 旗標 byte 0…255 × 目標 6 名 = 36864 | 六名旗標逐 byte、`word_34968` 設 0xFFFF 與否全同 |
| 撿起 | `sub_1E3A8:0x202D6`…`0x2050E` | 9 | 訊息順序、手上 16 byte、地上那一格、`+0x25`、`+0x2B`、`word_32382` 全同 |
| 回合末戰場邊與帶物逃走 | `sub_1E3A8:0x21045`…`0x211AD`／`0x2119B` | 6 | 問不問 0x109、逃掉沒有、六名旗標（真的呼叫 `sub_28F5D`）全同 |
| 建築內交付 | `sub_11A93:0x11B5A`…`0x11D0B` | 8 | 交換落點、訊息 6／7、六名旗標與已回報數全同 |

### 撿起之後的兩個差異（`已證實`，已修正）

- 撿成功之後原版把行動者的 `+0x25` 寫成 **0x15**（`0x204E4`），隊員與敵人都一樣；手上
  已經有東西（0x112）與答否不改。remake 原本留著 0x26。0x15 與 0x26 在回合收尾的時間表
  與 `planSummary` 都落在預設分支，所以玩家看得到的結果不變。
- 敵人撿起：原版不問、撿成功也不印任何一句；撿到的正是任務物品而且這一場還沒喊過，照樣印
  **0x113**（`|G` 是那隻怪物）並把 `word_32382` 加一——`sub_22229` 對敵人呼叫 `sub_22296`
  換成怪物記錄，`sub_2886C(0x20)` 比的是剛搬進怪物記錄 +0x20 的那十六 byte。remake 原本把
  問句 0x111 當成敵人那一手的訊息印出，也不喊 0x113。現在由 `State.EnemyPickUp` 承接。

### 推翻紀錄

- RE-094「撿」一節寫「0x112／0x113 兩條分支的條件、撿起來之後物品放進哪一格還沒讀」：
  條件與落點見本節；隊員放 `+0x30`、敵人放怪物記錄 `+0x20`。

## RE-163：腰帶切換、法術 Ward、修道院治療的原版接手對拍

輸入與做法同 RE-162（`KOLTOWN-unpacked.EXE` `01f6f9a9…d1d2`、IDA Pro 9.4、dosgolem
`968ca77`）。探針 `internal/oracle/belt_ward_abbey_test.go`（`KOL_CHECK=gear`）。

| 關鍵點 | 原版位址 | 組數 | 結果 |
|---|---|---|---|
| 切換 | `sub_1E3A8:0x2052C`…`0x20621` | 4（兩格有無的四種組合） | 訊息與等鍵順序、兩格 16 byte 全同（修正後） |
| 法術擋不擋得住 | `sub_2818D:0x28284`…`0x2835F` | 14336（隊員／敵人 × 倒下與否 × 14 組護符 × Ward 0…255） | 全同（修正後） |
| 修道院治療 | `sub_11A93:0x1264E`…`0x13D61` | 144 | 訊息、價錢數字、問答、金幣、傷勢與 Nutrition 全同 |

### 切換那一句（`已證實`，已修正）

交換完先看腰帶那一格（原本手上那件）：非空印 0x114（`puts|B|I in|B belt`），接著手上那一格
（原本腰帶那件）是空的就只補一個 `!`（`sub_1C2DA(0x21)`），否則接 0x115（`, and]`）再接
0x116（`wields|B|E.`）；腰帶那一格是空的就只印 0x116。最後等一鍵。remake 原本不論情況只印
0x114，現在由 `State.SwitchLine` 給記錄串、`ActResult.Bang` 補 `!`。

### 倒下的目標（`已證實`，已修正）

`0x28284` 先呼叫 `sub_22866(目標)`：參戰者記錄 `+0x11` 或 `+0x13` 是 0xFF 就回 1，直接跳到
`0x28343`，`var_E` 仍是 0，印 0x16A（沒有效果）。**倒下的目標法術一律無效**。remake 原本
反過來讓它生效（`SpellBlocked` 對倒下回 false），會讓治療類法術救得回倒下的人。
目標那一格：`sub_22229` 對敵人換成怪物記錄（`sub_22296`：`0xCD92 + (i − 6) × 0x80`）的
`+0x1D`，隊員是角色記錄 `+0x28`。

### 修道院（`已證實`）

價錢是 16-bit `imul`（`0x126A3`），`價錢 > 金幣` 才算不夠，相等可以付；金幣經原版
`sub_14CCF`／`sub_14D3A` 讀寫 24-bit 大端欄位。答 NO 直接離開，不等鍵。remake 抽出
`HealPrice` 與 `Member.ApplyHeal` 供對拍。

### 推翻紀錄

- SPEC-012 §4「目標倒下（`sub_22866`）就一定擋不住」：方向寫反了，倒下是一律沒有效果。
- `SpellBlocked` 舊註解把隊員與敵人的欄位寫顛倒（隊員 `+0x1D`、敵人 `+0x28`），實際相反；
  程式讀的 `Actor.Ward` 原本就依正確來源填入（A06）。

## RE-164：天候動畫的節拍、相位與推進時機

輸入與工具同 RE-162。靜態讀 `sub_11390`、`sub_115D1`、`sub_29004`、`sub_2A0C6`、`sub_1B100`；
動態以 dosgolem 在原版正常野外步行觀察（`tools/oracle/book_startup_test.go`，
`KOL_BOOK_WEATHER=1`，收據 `workplace/weather-phase-20260930/weather-phase.json`，只留本機），
逐次對拍 `internal/oracle/weather_phase_test.go`（`KOL_CHECK=gaps`）。

### 節拍（`已證實`）

`sub_11390` 野外那一半（`word_2DF2C`、`word_2DF48` 都為零）：計數 `word_2DF28` 非零就
`sub_1A8DF(1)` 等一個 BIOS tick 並減一；為零就立刻畫一格並把計數設 2。雨雪（組 3／4）畫
`word_34A1A + 0x7C × word_2DF5C` 那一張再把索引加一、到 3 歸零；其餘組先 `sub_2A18E`
旋轉雲層一格再合成。所以每兩個 tick 換一格，而且雲層第一次畫出來就已經轉了一格。

### 相位不歸零的地方（`已證實`）

- `sub_2A0C6`（換組）只寫 `word_2DF5A` 並重新載入三層圖；**雨雪畫格索引 `word_2DF5C`
  全局沒有其他寫入端**，換組不歸零。雲層因重新載入，旋轉從 0 起算。
- `sub_115D1`（地圖重畫）結尾把計數清零並立刻呼叫 `sub_11390`；`sub_2A39B` 的野外重畫
  經過它。實跑 20 步裡只有 1 步重畫，那一步多畫一格。

### 推進時機（`已證實`）

`sub_11390` 由等鍵函式 `sub_1B100` 在模式 2／3／6 的等鍵迴圈裡呼叫。野外主迴圈等方向鍵是
`sub_29004:0x29105` 的 `sub_1B100(3)`；CAMPING!、提示頁等其他等鍵不是這幾個模式，天候停住
（實跑進入訊息畫面後空等 120 tick 沒有任何更新）。另一個模式 3 的呼叫在城鎮主迴圈，走的是
`sub_11390` 前半段的城鎮頭盔動畫，與天候共用同一個計數。

### 進野外那一刻（`已證實`）

`sub_29004` 入口在 `0x290F5` 呼叫 `sub_2A0C6(0)`：畫面天候組先設成 0（晴空），再由
`sub_2A39B` 重畫。隨機漫步的天候狀態不在這裡改，下一次時段變換才換上。

### remake 修正

`Screen.WeatherCall`／`WeatherRedraw` 照上面的狀態機實作，`AdvanceWeather` 以 tick 驅動；
主迴圈只在野外地圖（沒有 CAMPING! 與提示頁）時推進；離城呼叫 `Session.EnterFromTown`。
逐次對拍 53 次呼叫（含換組與重畫）一致。

### 推翻紀錄

- SPEC-026 契約第 4 條「更換組別歸零相位」：雨雪畫格索引不歸零，只有雲層因重新載入而歸零。
- remake 舊版把雲與雨雪共用一個從 0 起算的相位，第一格顯示未旋轉的雲。

## RE-165：TOWN7 門 21 的建築資料在續卷 TOWN7.1

輸入與工具同 RE-162。原版正常路徑的觀察由 `tools/oracle/book_startup_test.go`
（`KOL_BOOK_DOOR21=1`）取得，收據 `workplace/door21-20260930/`（只留本機）。

### 過程

RE-061 把門 21（20, 36）記成資料缺口：門面圖 45 與肖像 44 存在，文字 payload 26 卻不在
`TOWN7.0`（只有 0–25）。抽取器因此把它標成 `text_missing`，remake 進門只看到空框。

在旅店走出來之後，把城鎮鏡頭與夾限換成入城點 9 的那一組（世界地圖記錄，鏡頭 24,33、夾限
16…31 × 32…47），用方向鍵走到那一格再按 DOOR。這是關鍵點接手，不是從世界地圖一路走來。
原版正常畫出「Krag Keep／Ballastar of Simmer」與八行進門敘述，沒有當機；進門時開了
`TOWN7.1`（`Opened()` 的尾段是 `TWN7PICS.0 TWN7PICS.2 TOWN7.0 TOWN7.1`）。

### 容器事實（`已證實`）

- `TOWN7.0` 表頭第 12…13 byte 是 2195，正是 `TOWN7.1` 的檔案長度。這一卷不在 26 筆索引裡，
  整檔就是全域索引 26 的 payload。抽取器原本只讀 `TOWN7.0` 的索引，所以漏掉它。
- 其他七個 `TOWNn.0` 沒有續卷；`TWNnPICS.1／.2` 是圖片檔的續卷，走另一套契約（RE-008）。
- `TOWN7.1` 用同一個 LZW 解成 2049 byte，版面與其他建築 payload 相同：建築名 `Krag Keep`、
  人物 `Ballastar of Simmer`、圖示旗標 `[1, 4]`、記錄編號 102、任務地點 10、要 `Stone Mallet`、
  給 `Death Blade`、27 則訊息（0–1 是進門敘述，其餘 25 則是後續訊息）、六個話題槽
  （`wood`、`keep`、`krag`、`home`、`expa`、`scal`）。

### 修正

`tools/probe_town_data.py` 的 `payloads()` 在 `.0` 用到檔尾時，把後面的續卷各算成再下一個全域
索引；三支城鎮抽取器改用 `len(parts)` 判斷索引是否存在。重生 `town-buildings.json`、
`town-text.json`、`town-keywords.json` 之後，門 21 有完整資料，`text_missing` 不再出現。

### 影響

- 24 個任務地點各有一棟交付建築（RE-109 當時的 23 棟少了地點 10）。最終任務要已回報 23 個
  （`FinalQuestReports`），舊資料只有 22 個一般任務建築，正常遊玩永遠湊不滿；這個缺口隨之補上。
- 顯示名新增 `Stone Mallet`（石槌）、`Death Blade`（死亡之刃）、`KRAG KEEP`（克拉格要塞）；門 21 的
  名稱、人物、進門敘述與 25 則後續訊息有繁中譯文，字模表補 14 個字。
- 進門敘述與告別（訊息 17）的畫格與原版比對：對話區從 y=53 起逐像素相同，只差 y=52 那一列
  （原版兩人隊伍與 remake 六人隊伍的隊伍列不同）。

### 推翻紀錄

- RE-061「文字 payload 會是 26，而 `TOWN7.0` 只有 0–25」：payload 26 在續卷 `TOWN7.1`。
- RE-109「任務地點缺 10，那一個在 TOWN0」：地點 10 在 TOWN7 門 21。
- `docs/verification/building-goodbye-review-20260928.md` 的「原版缺文字、行為未知」。

### 順帶發現

原版多人隊伍進門時會先停下來讓玩家選發言者，remake 當時沒有這一步，見 RE-166。

## RE-166：進門後的發言者選擇、建築好惡與教派

輸入同 RE-162（`KOLTOWN-unpacked.EXE` SHA-256 `01f6f9a95c4adf8e9da59fa83bae57aa282e5576767b41bfc2f23302aeb9d1d2`，
反組譯 `workplace/analysis/koltown/KOLTOWN-unpacked.EXE.asm`）。原版關鍵點接手在
`internal/oracle/greet_test.go`，dosgolem `~/cht/dosgolem-kolrand` `968ca77`；畫格取自 RE-165 的門 21 探針。

### 建築的好惡欄（`已證實`）

建築 payload 位移 0x40 與 0x48 各有 8 個 byte 的 5-bit 名稱，一欄討厭、一欄欣賞。
`sub_14189(位移)` 用 `sub_1B94F` 解開名稱，再在 KOLDATA 記錄 0…38（`DS:0x9E5C`，以 0x0D 隔開）
逐字找同名的一筆，回傳記錄號；找不到回 0x7F。

102 棟建築的討厭欄：36 棟有名稱、65 棟寫 `None`、1 棟是空字串（TOWN7 門 20，長度 0，同樣找不到）；
欣賞欄 72 棟有名稱、30 棟 `None`。有名稱的全部都能在記錄 0…38 裡找到同名的一筆。
抽取器 `tools/extract_town_buildings.py` 新增 `dislikes`、`likes` 兩欄。

### 名稱與隊員相符（`已證實`）

`sub_14307(記錄號, 角色位移)`：

```
if 記錄號 == 0x7F or 記錄號 <= 0x0B: 回傳記錄號
種族 = 角色[+0x24]
if 種族 > 1: 回傳 記錄號 - 6
if 種族 == 1 and 角色[+0x1A] != 0: 回傳 記錄號 - 6     ; 女性精靈
回傳 記錄號
```

`sub_11A93:0x11D2F`、`0x11E8E`、`0x11FA4` 三處都用同一個判斷：換算後的號碼等於角色 `+0x24`
（種族），或等於角色 `+0x1C`（職業）加 6，就算相符。職業名稱的顯示（RE-074）走的是同一支
`sub_14307`，remake 原本各寫一份，現在合併成 `town.CanonicalRecord`。

### 進門後的流程（`已證實`）

讀完進門敘述、交換任務物品之後：

1. **全隊被趕**（`0x11D0B`…`0x11DF2`）：隊伍不只一人，掃六格在籍隊員，被討厭的人數不為零、
   其他人數為零，才印記錄 0x5A（`"Get out, scum!"`），等一鍵，不說告別直接離開（`0x13D8E`）。
   這一步只看名稱，不看教派。
2. **問誰開口**（`0x11E25`…`0x11E8E`）：隊伍不只一人，清掉對話區，印訊息 16（位移 0x480）與記錄 0x55
   （`"Which one needs help?"`），圖示列只有 DOOR，`word_39A52` 設成 0xFFFF，所以隊伍列沒有白框。
   `sub_11722(2)` 的輸入迴圈：鍵值 0x31…0x36 取第 n 位在籍隊員，若不是目前的發言者就把
   `word_39A52` 指過去並回 0xFFFF；Return 落在 DOOR 上回 2，走 `0x13D64`（多人隊伍印訊息 17 再離開）。
3. **發言者被拒**（`0x11E8E`…`0x11EF3`）：名稱相符，或建築圖示旗標 byte 1 的 bit 0（SCROLL）開著而
   `sub_1429C` 回負值，都印訊息 14（位移 0x400）並等一鍵。一人隊伍離開；多人隊伍回到第 2 步。
   `sub_1429C`：發言者 `+0x1A0` 為 0 回 0（不算不同）；否則逐 byte 比 `+0x1A0…+0x1A7` 與建築
   payload `+0x50…+0x57`，任一 byte 不同回 −1，全相同回 1。教派記錄後八個 byte（頭銜）不參與。
4. **招呼語**（`0x11F42`…`0x1209B`）：有傷沿用 RE-072；沒有傷而欣賞欄相符，印訊息 15（位移 0x440，
   接在已清空的對話區後面）；否則沿用 RE-067 的聲望與性別選法。
5. 一般圖示列的輸入迴圈（`0x121F5`…）用同一支 `sub_11722(2)`，回 0xFFFF 時跳回第 3 步
   （`已證實`），所以建築內按 1…6 換發言者，並且重新判斷好惡。各功能做完之後，`sub_11A93` 裡有
   29 處直接跳到 `0x11E8E` 或經 `0x13D61` 跳到 `0x11E8E`；哪一處對應哪個功能沒有逐一核對
   （`強推論`：買賣、訓練、招募、住宿做完都回到第 3 步）。remake 只在發言者可能換人的招募與住宿
   兩處重新判斷，其他功能發言者不變，不會新出現被拒。

### 動態觀察與原版關鍵點接手

門 21（Krag Keep）隊伍 Olear 與 Theodoric 進門，讀完敘述後畫面是訊息 16 三行加
`"Which one needs help?"`，圖示列只有 DOOR，兩人的框都是藍色。這一格 remake 原本接的是
`"What can I do for you?"`（RE-165 記為差異）。

| 關鍵點 | 原版位址 | 組數 | 結果 |
|---|---|---|---|
| 名稱換算 | `sub_14307` | 1,280（記錄 0…0x7F × 種族 0…4 × 性別 2） | 與 `town.CanonicalRecord` 一致 |
| 全隊被趕 | `0x11D0B`…`0x11DF2／0x11E25` | 24,000（41 個名稱 × 單人與雙人隊伍，411 組被趕） | 出口一致 |
| 發言者好惡 | `0x11E8E`…`0x11EF3／0x11F5D／0x12004／0x12017` | 10,896（被拒 2,002、有傷 1,857、被欣賞 623、一般 6,414） | 出口一致 |

關鍵點接手把 `sub_14189` 換成直接回記錄號，名稱本身的 5-bit 解碼沒有在原版裡再驗一次；
`sub_11722` 的數字鍵選人也沒有直接接手，靠反組譯讀出。負對照：把換算門檻 `race >= 2` 暫時
改成 `race >= 3`，三支測試都在第一個矛盾處失敗，還原後通過。

### 推翻紀錄

- RE-067「隊伍不只一人時另有訊息 16」：訊息 16 不是招呼語的替代，它是「誰要開口」那一問的建築部分，
  記錄 0x55 接在它後面；選定發言者之後才是他的招呼語。
- RE-165「招呼語（訊息 16）之後印記錄 0x55」：兩者是同一個畫面，順序是訊息 16 再記錄 0x55。
- 舊 remake 對多人隊伍一律用訊息 16 取代招呼語，並且不讀好惡欄與教派。

### 不宣稱

- 滑鼠點隊伍肖像換發言者：說明書寫了，`sub_1B100` 的滑鼠座標分支沒有讀完，不知道點擊是不是
  轉成 0x31…0x36。另列工作項目。
- 訊息 14、15 的文字內容與各建築的實際好惡（102 棟）沒有逐棟對拍，只有規則本身有。

## RE-167：`sub_1B100` 的滑鼠分支

輸入同 RE-162（`KOLTOWN-unpacked.EXE` SHA-256 `01f6f9a95c4adf8e9da59fa83bae57aa282e5576767b41bfc2f23302aeb9d1d2`），
靜態讀反組譯；沒有動態接手，滑鼠事件目前無法在 dosgolem 裡注入，所以全部標為靜態證據。

### 取鍵迴圈（`已證實`）

`sub_1B100(mode)` 是各處主迴圈取一個鍵的常式，回傳鍵值。滑鼠用 INT 33h 功能 3：欄 CX 夾到 ≤ 0x26F、
列 DX 夾到 ≤ 0xB7，欄以 640 寬計（除以 2 才是 320 寬畫布的像素）。左鍵（狀態 bit 0）按下之後，
**依序**判斷，第一個成立的就回傳：

| 順序 | 條件 | 回傳 |
|---|---|---|
| 1 | `word_2DF4A` 非零：`mode == 3`、且落在地圖窗（x 0xCF…0x251、y 0x39…0x9B，開區間）的八方位扇區 | `[DS:0x12E2 + 2 × (值 − 1)]`：八個方向鍵碼 0x4800、0x4900、0x4D00、0x5100、0x5000、0x4F00、0x4B00、0x4700 |
| 2 | 圖示列有圖示（`word_2DF3C` 非零）、y 在 0xA9…0xC0 之間、x > 0x40，圖示位置 `(x ÷ 2 − 0x20) ÷ 0x20` 小於圖示數 | 點的就是白框所在那一格回 0x0D（確認）；否則把白框搬過去，回 0x1C（呼叫端不處理） |
| 3 | 圖示列有圖示、且游標模式位元組 `byte_30C7E == 1`（只剩 SPACEBAR 的等鍵狀態） | 0x0D |
| 4 | `mode` 是 4 或 6 | 0xFF（呼叫端用 `word_39A50`、`word_3AC5C` 自己換算成格，SPEC-010 §3） |
| 5 | `word_2DF3E == 1`、y < 0x32、x > 0x20，位置 `(x − 0x20) ÷ 0x60` 小於隊員數 `word_2DF2A` | `0x31 + 位置`，也就是鍵盤的 1…6 |
| 6 | `word_2DF3E == 2` | 上一次的方向鍵碼 `word_2E57E` |
| 7 | `mode == 5` | 0x0D |

右鍵（狀態 bit 1）在以上都不成立時回 **0x20（空白鍵）**，任何模式都一樣。

`word_2DF3E == 1` 的輸入迴圈：城鎮戶外走路（`sub_10000:0x10751`）、問誰開口與建築內一般圖示列
（`sub_11A93` 裡問誰開口與一般圖示列兩處）、野外走路（`sub_29004:0x29105`）、`sub_18857` 與
`sub_2AAA8` 兩處等待（後兩處的畫面未逐一辨認）。`sub_1198E`（門口與城門的圖示列）與 `sub_29BBB`
是 `word_2DF3E == 2`，不收點肖像。

八方位地圖點擊（順序 1）：以隊伍標記為中心，用兩軸偏移互相比較把點擊分成八個扇區，查 3×3 表
`DS:0x6B0`（`8 1 2 / 7 0 3 / 6 5 4`，0 是標記本身不動）得到方向 1…8。扇區邊界的計算（`0x1B195`…
`0x1B2A0`）沒有逐項驗算。

**2026-12-06 補核 #106（靜態證據，已證實）。** 以原版 `KOLTOWN.EXE`（SHA-256
`c2442c8438ce8812926d61555626f67f918a5c9ed9c42939d98938535fddb221`）沿 RE-003 的
EXEPACK 規則解包。以 Wasteland 專案既有的 `tools/unpack_exepack.py`（SHA-256
`c2eaabae110f02ad60850a24fcb079d87b86d5e7c672e7b81253714e99535dac`）產生研究映像
（SHA-256 `3d4c0b752bfc9dc96ca1ce285a2664d3031e08c84c06e63d6c4b999b51206f81`），
再用 GNU objdump 2.40 交叉核對既有 IDA 位址與兩份方向表。解包映像只在容器暫存。

- `0x1B16A` 至 `0x1B190` 檢查開區間 `0xCF < X < 0x251`、`0x39 < Y < 0x9B`。橫軸仍以 640 寬計。
- `0x1B1A0` 至 `0x1B1F8` 以城鎮格距 16 或野外次格距 2 算標記偏移，再用
  `IDIV` 的逐段截斷算上下門檻。左右門檻在 `0x1B27A`、`0x1B290` 對固定的 `0x190`
  加減偏移。`0x1B211`、`0x1B224`、`0x1B284`、`0x1B297` 都是嚴格大於才進下一區。
- `0x1B2B5` 至 `0x1B2C7` 的零方向保留上次有效方向，游標出了地圖窗才清零。
  因此中心區的精確行為以上次方向及這四個比較為準。

### 對 remake 的意義

- 肖像點擊（#105）：原版的區域是畫面上緣 y < 50、x 從 16 起每 48 像素一位（320 寬畫布），回傳 1…6，
  只在上面列的輸入迴圈生效。remake 依此新增 `portraitTargets` 與 `Session.PortraitClicks`。
- 選目標格那一層的圖示列（#94）：`sub_24131` 用 `sub_1B100(6)`，圖示 7（YES）與 0xF（U-TURN）是
  `word_2DF3C == 2` 的圖示列，順序 2 的分支照常收滑鼠。原版**收**滑鼠，先前 input.go 的
  「還沒證據」註解已查清。remake 新增這兩格的可點區域，排在戰場格之前。
- 已知差異，不在這一版動（見 worklist `mouse-original-semantics`）：
  1. 圖示列在原版是**兩次點擊**：第一次只搬白框，再點同一格才確認；remake 各層都是一次點擊
     （搬白框並確認）。
  2. 右鍵在原版是空白鍵；remake 的右鍵送 ESC。
  3. 地圖窗點擊在原版會往點的方位走一步；remake 沒有這個操作（`worldTargets` 註解原本寫
     「沒有原版依據之前不補」，現在有依據，但扇區邊界還沒驗算）。

### 不宣稱

沒有動態驗證：滑鼠事件沒有在原版裡注入過，回傳值與區域全部來自反組譯。x 軸邊界的半個像素（x = 0x20
整）、圖示列 x = 0x40 整不算，remake 的區域以整數像素取近似。

## RE-168：接手敵人 AI 擾動對拍與成本勘誤

2026-09-30 接手時保留前一階段所有未提交異動。原版輸入為
`KOLTOWN-unpacked.EXE`，SHA-256
`01f6f9a95c4adf8e9da59fa83bae57aa282e5576767b41bfc2f23302aeb9d1d2`。
IDA Pro 9.4 使用 `ida-pro-9.4-idapython:locked-v1`，唯讀掛載正式 `.i64`，
複製至容器 `/tmp` 查詢函式邊界、直接呼叫及原始資料；未改名或寫回正式資料庫。
本文的 `0x23...` 為 IDA 線性有效位址，`DGROUP:...` 為資料段相對位移，兩者不可混用。
局部匯出在本機 `workplace/ai-fuzz-20260930/dump/ida-ai.json` 與
`ida-ai-tables.json`；表格探針 `ida-ai-tables.py` 由既有
`tools/ida_probe_koltown_enemy_ai.py` 只替換 `DUMP_BLOCKS` 重生。

接手基準：原版擾動收據 `workplace/ai-fuzz-20260930/ai-fuzz.json` 共 300 組、
原版呼叫失敗 0 組。remake 重跑有 4 組不同（41、59、98、166）；既有正常六回合
執行與五回合 AI 規劃全部一致。不能用單元測試全綠代替這四組的差異。

| 原始定位 | 附加語意 | 等級 | 證據 |
|---|---|---|---|
| IDA `sub_2374C:0x23A81..0x23A91`、`sub_251B0:0x2524E..0x25263` | 移動權重花費為負重乘 6；原始 push 順序不能直接當 Go 引數順序 | 已證實 | `.i64` 呼叫與被呼叫端資料流；第 98 組原版成本記錄 `a=0,b=6,cost=522` |
| IDA `sub_2590F:0x25943..0x2595B` | 傳入的舊攻擊選項決定部位情境矩陣列 | 已證實 | 原版以引數乘 10，加 `DGROUP:0x0FF4` 讀七格 |
| IDA `sub_2590F:0x25984..0x25994` | 部位花費查行動者原有 `+0x23`，不是矩陣列引數 | 已證實 | 原版查 `[bx+23h]` 再讀 `[bx+10B2h]`；第 41、59、166 組均讀出 250 |
| `DGROUP:0x10B2+60..62` | 三種移動選項留下的成本索引依序讀出 0、0、250 | 已證實 | IDA Pro 9.4 原始資料匯出 `ida-ai-tables.json` |
| 第 41、59、166 組，舊全域選項 35、46、24 | 探針任意生成的選項使原版讀出 16 列矩陣以外的資料；正常指令是否能留下這三個值尚未證實 | **未知／不得作正常路徑證據** | 固定原版收據及 `sub_2590F` 無界的矩陣讀取 |

先把兩處成本契約補入 SPEC-008 READY，再修正式程式。所有 300 組仍保留，
不刪除不一致案例、不改種子，也不把受控記憶體擾動宣稱成自然 GUI 驗收。
前一階段 AI 主幹與撤退修正仍須逐條補證及回填規格；RE-168 引用本身不代表已完成。

接手驗證結果：兩處正式成本修正後，第 98 組原始移動差異消失；第 119 組曾新增的
差異是擾動夾具未同步清空武器造成，修夾具後消失。原來 300 組剩 41、59、166
三組表外矩陣差異，完整保留。另在執行前限定舊全域 0…10 的 300 組，全部一致，
原版呼叫失敗 0；樣本生成種子與各組遊戲 seed 沒有改擲。來源版本、雜湊、已驗欄位
與範圍限制見 [AI 接手收據](../verification/enemy-ai-fuzz-20260930.md)。

## RE-169：2026-10-01 名冊邊界正常 UI

已證實：固定 seed 1 正常入口重生三情境，滿槽接受肖像才拒絕且不寫檔；完全同名覆寫既有槽；ASCII 只接受字母與空白，混合大小寫保存不變。完整輸入雜湊、工具版本、位址空間及限制見 [角色建立證據](character-creation.md#2026-10-01-名冊邊界正常-ui-訂正re-169)。舊靜態定位與失敗收據保留，不宣稱重製版對拍；現行 dosgolem 回歸另屬 #11。

## RE-170：2026-10-01 初始物品空格判準

RE-075／RE-127 的第一個 byte 判準正確，抽取器 `worn_slot` 卻使用整格 `any(block)`。
固定名冊的 14 名角色共 238 格中，22 格第一個 byte 為零而尾端仍有殘留：21 格背包、
Mula 的一格手持。它們被誤抽成名稱為空的物品；Theodoric 因而多出五件背包物品。
此為已證實的初始資料缺陷，並非新增玩法或可選美化。

本輪使用 IDA Pro 9.4、`ida-pro-9.4-idapython:locked-v1`，正式 `.i64` 唯讀掛載，
只查一次性副本；輸入 `KOLTOWN-unpacked.EXE` SHA-256
`01f6f9a95c4adf8e9da59fa83bae57aa282e5576767b41bfc2f23302aeb9d1d2`。
下列位址均為 IDA 重建 unpacked MZ 線性有效位址。原名、operand、bytes、xref 的本機匯出
與雜湊由[驗證紀錄](../verification/inventory-empty-slots-20261001.md)索引；未改正式資料庫名稱。

| 原始定位／operand | 附加語意 | 等級 | 證據 |
|---|---|---|---|
| `sub_11A93:0x12F64..0x12F93`；`[bp+var_2]`、`[bx-4478h]` | 從角色 +0xA0 逐次加 0x10、到 +0x100 前，只讀每格第一個 byte；值零即停止找空格 | 已證實 | `.i64` 0x12F73 byte load、0x12F7A compare、0x12F7D 分支與原始 bytes／xref |
| `sub_16986:0x16BF8..0x16C11`；`[si+618h]`、`[bx-4478h]` | 十七格共用位移表，第一個 byte 為零跳至空格訊息 0x16C66 | 已證實 | `.i64` 0x16C05 byte load、0x16C0C compare、0x16C11 跳躍；RE-127 位移表 |
| CHARDATA 角色位移 +0x30、+0xA0…+0x190 | 22 格空物品尾端殘留，不應進 typed 手持／背包 | 已證實 | ZIP SHA-256 `2b455e3c13ec7ecb727c918eefbe261fe741a460285bdd0e638a6aeb6ec49f46`；CHARDATA SHA-256 `307ae9e2735b9f1d3d8008bcf018ed9125820af4e1ffadf078bc918be16f394e`；固定資料逐格檢查 |

舊最長商品收據依原輸入顯示購物後第六格，仍保留其歷史範圍；不能把它宣稱成修正後
的初始物品驗收。SPEC-023 已先審查 READY 的窄子契約；不改法術、舊存檔清洗、
背包排列或其他交易規則。原版動態同狀態尚未重跑，不宣稱 strict parity。

### RE-170 續核：初始資料與玩家路徑（2026-10-01）

七條持物摘要差異經原空物品數與完整保存逐欄審查；更新後以原程式 f969a63f 與
新名冊 d2b3666b 獨立全量 29 條／14,875 筆通過。舊來源、位址與首輪失敗保留，
本輪沒有新增 IDA 語意或原版動態證據。
另依既有 RE-164／SPEC-026 訂正五條整圖引用，舊圖未改；
新圖在原比較條件重驗 22 組區域全部通過。
[審查與收據](../verification/inventory-empty-slots-20261001.md#全量續核與結案最新結果)。

## RE-171：2026-10-01 戰鬥目標圓環

原版圓環由 sub_11390 等鍵迴圈疊 KOLPICS payload0 單元5–9；sub_1C683只重畫人物。
固定種子1正常兩人自然遭遇，以及正常一回合移動後檢視鄰格，12目標框與4子選單框
均零像素差。舊RE-060、SPEC-010及程式註解同次訂正，分級索引與自動合併匯出入口
見 [研究紀錄](20261001-target-cursor.md)及[原版收據](../verification/battle-target-cursor-20261001.md)。
重製版圓環未接線；取消／摘要／遠程／邊界完整生命週期仍待驗，#33／#64不結案。

### RE-171後續回填（2026-10-01）

上述未接線是首批歷史；正常圓環／摘要來源、104倍率框與完整攻擊／防禦列已完成，
本地#33依原始兩塊畫面收據條件結案。正式入口仍為
[研究紀錄](20261001-target-cursor.md)及[驗證紀錄](../verification/battle-target-cursor-20261001.md)。
其他等待層與完整戰鬥仍由#64／V01追蹤，沒有擴大成整場對拍。

## RE-172：2026-10-01 物品模式8與空格確認頁

固定dosgolem正常標題／選角／旅店／MIRROR入口重生模式8胸甲與腿甲，並暴露空格
訊息起點、字串接續、SPACEBAR列與確認返回差異。IDA暫存資料庫證實原始
`sub_16986:0x16C66..0x16CE7`、`sub_144C3`及`sub_11722(0)`控制流，保留原名與bytes。
輸入雜湊、工具／位址基準及分級六筆索引見[研究紀錄](20261001-item-detail.md)。
先READY再窄修正，六個英文320×200頁除實際原版滑鼠外零差，四個繁中字模框零差。
全部內部分層及UI測試、104圓環框回歸與四份正常住宿保存對照通過。
[正式收據](../verification/item-detail-20261001/receipt.json)同次接入SPEC-031及#64。
完整清單續畫11張仍有1／8像素差異；原版空口袋、其他物品與動作仍待驗，父規格READY。
不把舊DOSBox-X改列dosgolem，也不以中文畫格宣稱原版parity。

## RE-173：2026-10-01 十七物品欄與名稱置中

固定dosgolem正常原版61鍵核對17欄、確認返回、上下繞回與U-TURN。13個空欄包括
空武器與六口袋，補足RE-172首批未驗範圍；巨劍名稱置中暴露220文字像素差異。
IDA sub_153FF先計入NUL再以有號除法置中，已審查SPEC-031第8節READY，
只補回計數，不改物品名稱或身分。四筆已證實附加語意與原始定位入口為
[名稱索引](item-name-address-index.json)與[研究追加](20261001-item-detail.md#十七欄位續核與名稱置中re-173)。
清單續畫8／9像素差異仍保留，EGA平面迴圈曝光原因只列強推論；#64不結案。

窄修正351464d1完成；十八選中與兩返回頁除實際滑鼠外全零差、十四繁中字模框全零差。
四組正常67筆欄位及四份正常住宿保存對照通過，全部內部測試與104圓環框回歸通過。
[新正式收據](../verification/item-detail-20261001/all-slots-receipt.json)保存72附件，舊收據
與附件不改；SPEC-031第8節CONFORMED，父規格及#64仍開放。

## RE-174：2026-10-01 正常搬移與丟棄確認

固定dosgolem正常104鍵、唯讀512-byte角色片段核實四次16-byte搬移、丟棄NO不變、
YES才清空並等待、動作後重設首欄；IDA暫存.i64資料流及八筆分級索引見
[研究追加](20261001-item-detail.md#正常搬移與丟棄確認re-174)與
[地址索引](item-action-address-index.json)。先SPEC-031第9節READY再補確認暫態，
食用依原版另支保留原選取，不外推所有動作。

最終c1e3b410：23英文完整明細／等待與返回頁除滑鼠外零差、四繁中字模框零差，
雙語各110筆狀態一致。六階段12次正常住宿及12次重載再住宿，十七物品欄與原版
同期動作後記錄一致；十二重載選中頁相同，英中完整存檔僅排除saved_at即相同。
[正式收據](../verification/item-detail-20261001/actions-receipt.json)同次接入規格與待辦，
包含前版提問、框線缺像素與缺墨點拒絕反例；全部內部測試及104圓環框回歸通過。
76完整清單畫格仍未通過，搬移後另有692像素框形殘留；原因未知，不加入允許區。
父規格及#64不結案；原版完整角色／時間／金幣、其他物品／動作與繁中原版像素未驗。

## RE-175：2026-10-01 動作後物品鏡像與立繪

同一固定原版104鍵與唯讀角色片段，配合IDA暫存副本sub_18CD5／sub_18F3A，
證實原版交換後立繪讀同一記錄，首byte零即跳過；七筆非破壞性語意見
[地址索引](item-figure-address-index.json)及[研究追加](20261001-item-detail.md#動作後物品鏡像與立繪re-175)。
重製c1e3b410的typed腰帶已空、Carried仍存初始巨劍，Figure回退過期資料。
先SPEC-031第10節READY再同步發言者／YES清除／接收者鏡像、修首byte判空。

最終4c2a5eb0正常重播：29完整明細／等待／重建及返回頁除滑鼠外零差，692像素殘留
消除；24正常住宿／重載再保存的typed及raw十七欄均與原版同期動作記錄一致。
二十份舊raw鏡像與三個舊行為測試反例拒絕，全部內部測試及104圓環框通過。
[收據](../verification/item-detail-20261001/mirror-receipt.json)及重驗入口同次掛回規格。
舊692像素原因未知由資料流與正常差分閉合，原歷史保留；70清單畫格、手持小框文字
與繁中立繪缺口仍由#64追蹤，父規格READY。未改schema、背包洞位政策或全部動作規則。

## RE-176：2026-10-01 繁中物品頁立繪補圖

沿用RE-175原版雜湊、固定dosgolem正常104鍵與唯讀記錄，未新增IDA切片。
已證實繁中drawItemPageCJK漏貼Figure；先SPEC-031第11節READY，再按共用pieceImage
及SPEC-030三倍座標貼圖，順序為背板→立繪→清單框與小框，互動底層不貼人物。
詳見[研究追加](20261001-item-detail.md#繁中物品立繪補圖re-176)。

325ba73b的78繁中完整清單與原版同期記錄／固定版面／已驗PNG獨立合成零差；
32其他繁中頁、110英文頁及24份六階段正常住宿／重載持久資料不變，英中110筆狀態一致。
十二重載明細頁、漏圖／位移／誤貼反例及全部內部／104圓環框通過。
[正式收據](../verification/item-detail-20261001/cjk-figure-receipt.json)與重驗入口同次接入規格。
前批繁中漏圖已閉合，歷史保留。只涵蓋Theodoric正常動作造型；英文70清單差異、
手持小框文字、其他角色／盾牌／物品動作未全驗，#64與父規格仍開放。

## RE-177：2026-10-01 手持小框技能列號座標

固定KOLTOWN-unpacked.EXE及IDA9.4／IDA linear的sub_16D0B，保留231指令與原始定位；
[七筆分級索引](item-mark-address-index.json)自動合併至暫存DB匯出，正式.i64不改。
技能匹配值與第一列號1原本正確；原版重新算floor(框X/8)+8，舊重製從骰式起點多加1，
英文多右8像素，繁中以字模Advance取x464也沒有沿用三倍x504。
詳見[研究追加](20261001-item-detail.md#手持小框技能列號位置re-177)。

先SPEC-031第12節READY再修共用位置。821ee273正常三個英文小框全零差、各22文字像素
偏移消除，三繁中完整畫面與獨立字模重建一致。其餘107畫格、110筆雙語狀態及24份
完整持久資料不變，十二重載明細頁不變；反例及全部內部／104圓環框通過。
[收據](../verification/item-detail-20261001/mark-receipt.json)與重驗入口同次接入規格。
104原版畫格中34零差、70清單僅剩x15的1／8像素，不豁免；其他人物技能列、造型及
全部物品動作未全驗，父規格READY、#64保持開放。

## RE-178：2026-10-01 清單左緣快取與曝光

固定IDA 9.4／IDA linear及正式.i64暫存副本，九筆[分級索引](item-edge-address-index.json)
自動合併並保留原始定位；來源、雜湊及完整資料流見
[研究追加](20261001-item-detail.md#清單左緣快取與曝光re-178)。
固定dosgolem正常104鍵、327次唯讀呼叫與四平面x15欄快照，原版104張PNG及
角色／UI狀態不變。七次重建的修改步長為8160，8000步長反例拒絕；快取四平面
依序多偏0／4／8／12列，換列與完整返回再露出錯位像素，底部圖示列覆蓋末四列。
78完整清單依實際呼叫與唯一槽位表重建曝光，整頁除既有滑鼠外零差。
[來源收據](../verification/item-detail-20261001/edge-source-receipt.json)與
[重驗工具](../verification/item-detail-20261001/verify_edge_source.py)同次接入規格，八張PNG經驗證。
RE-173強推論及後續未知說法由實際差分提升為已證實，歷史收據與形成原因保留。
產品仍821ee273，70張清單差異尚未修正；SPEC-031第13節READY，不升CONFORMED或結案#64。

## RE-179：2026-10-01 英文清單快取還原正常驗收

來源雜湊、IDA 9.4／IDA linear定位與九筆索引沿用RE-178，正式.i64與原版輸入不改。
先SPEC-031第13節READY，再實作暫態還原及GPU欄位位元修改；首版漏圖示底板兩像素
依已登記矩形修正，同一工具鏈乾淨重跑。詳見
[研究追加](20261001-item-detail.md#英文快取還原正常驗收re-179)。

fb185a0a的兩條正常序列共165張英文320×200整頁除既定滑鼠外全零差，前版70張x15
差異消除；110繁中圖、24份持久資料及十二重載明細頁不變，雙語110／67筆狀態一致。
真實舊70頁、首版底板遺漏及框線損壞反例拒絕，全部內部／cmd與104圓環框通過。
[新收據](../verification/item-detail-20261001/edge-receipt.json)及
[唯讀重驗入口](../verification/item-detail-20261001/verify_edge.py)同次接回規格，15張新PNG另存。
531個目前輸入與536個來源／操作輸出鎖定；完整存檔與原版payload僅本機。
第13節窄切片CONFORMED；其他人物／全部物品動作與原版完整保存、法術／戰利品及
整場戰鬥未全驗，父規格READY、#64不結案。歷史形成過程與收據身分保留。

## RE-180：2026-10-01 完整自然戰鬥的執行段續核

固定原版、IDA 9.4／IDA linear與正式.i64雜湊見
[研究記錄](20261001-complete-battle.md)。dosgolem固定seed1正常351鍵、不替換等待，
到61回合戰鬥出口；兩次來源122邊界／1458亂數／1318訊息保持相同。
已證實近戰選項1骰序顛倒及怪物負重誤用遭遇等級，先SPEC-009續核READY後修正，
兩個新增回歸先拒絕舊行為。183次唯讀負重觀察證實SLEDGE等級1、負重87、速度35。
[七筆分級索引](battle-order-address-index.json)自動合併至一次性IDA匯出，正式.i64不改。
另只在夾具轉換六部位0xFF，原始byte保留，正式健康與保存格式不改。

b1264c4e的61個同狀態執行段全部通過，完整內部／cmd及104圓環框、舊正常AI／執行段抽樣
通過；[正式收據](../verification/battle-complete-20261001/receipt.json)及
[重驗入口](../verification/battle-complete-20261001/verify_rounds.py)同次接入。
原版正常整場來源不等於重製正常整場：逐回合接手、未驗連續GUI／戰後回寫／保存，
V01與#6保持開放；沒有正式打包、推送或發布，完整payload僅本機。

## RE-181：2026-10-02 正常連續戰鬥與出口來源

[研究記錄](20261002-battle-settlement.md)及
[正式收據／重驗入口](../verification/battle-settlement-20261002/verify_readonly.py)記錄固定原版正常
61回合後返回世界、傷勢24／19及32次搜刮來源；六個完整角色記錄由獨立來源模型重建。
同一播種時點的研究副本從標題連續操作，英中61執行入口、60次新規劃及1458骰序通過；
沒有每回合狀態注入，正式程式不改。原版世界49,23、重製51,23，訊息動畫分段不同，
不外推世界或逐畫格完全一致。現行產品缺少搜刮及完整住宿保存鏈，SPEC-027新增DRAFT
切片，第6／44／64項與完整remake仍開放；原始payload及畫格僅本機。
# RE-182：戰後搜刮控制與邊界（2026-10-02）

[研究入口](20261002-battle-loot.md)：正常61回合前綴保持相同，原始出口暫存於閘門
確為0；144組真實原版出口案例無常式替代，六人完整記錄、骰數與種子全過。
SPEC-027搜刮切片完成READY審查，正式實作與保存鏈另驗。

RE-182 續核後正式候選 7bc7d34a 通過 288 組搜刮、12 組掉落及雙語正常 61 回合
完整 34 槽物品比較；首版五處差異保留。雙語正常回城住宿保存後另起行程重載，
再正常招募離隊角色，完整物品／型別化裝備、傷勢與金錢還原；正式收據入口為
[receipt.json](../verification/battle-loot-20261002/receipt.json)，唯讀重驗同目錄
`verify_loot.py`。SPEC-027 搜刮與倒地掉落子切片有限 CONFORMED，父規格仍 READY。

## RE-183：2026-10-02 世界進場座標差異定位

[研究記錄](20261002-battle-world.md)及
[唯讀重驗入口](../verification/battle-world-20261002/verify_world.py)保存正常原版入口觀察。
原版進場前已49,23；71向右步與16方向步完成量對齊後，雙語正常488鍵、489狀態／畫格
均在49,23進場及返回。61回合、1458骰序、34物品槽、傷勢與金額保持RE-182結果。
前兩版重播漏播種環境及清冊切片錯誤保留勘誤，原版初始化四JSON保持原雜湊。
產品沒有修改；進場時刻3360／3320及次格返回仍待證實，父規格與#6／#44仍開放。
1299共享輸入封存，新重驗器映射舊5258附件及65補充輸入，不覆寫歷史收據。

## RE-184：2026-10-02 戰鬥返回的世界時刻與次格

[研究記錄](20261002-battle-return.md)、[分級位址索引](world-return-address-index.json)及
[唯讀重驗](../verification/battle-return-20261002/verify_return.py)保存正常原版61回合返回。
次格寫為4,4後才扣步行時刻；本例BB84被搜刮清槽迴圈留為16，表byte30及移動率20
產生100耗時，3360降為3260。完整來源前綴／戰鬥結果不變；432組固定種子常式案例
證實清槽留16、未清保留輸入，但整場其他寫入尚未映射。正式產品未改，返回子切片
DRAFT、父規格與第6／44項開放；下一步限定正常勝利／逃走的返回來源。
共享輸入1303份封存，保留舊6130附件與RE-182歷史身分，不宣稱新產品世界同狀態。

## RE-185：2026-10-02 正常逃走來源與返回次格修正

[研究記錄](20261002-battle-exits.md)及
[唯讀重驗](../verification/battle-exits-20261002/verify_exits.py)保存正常原版10鍵回合確認
逃走及193鍵第五回合疲勞敗北，次格都4,4；逃走BB84=0耗時60，敗北16耗時100。
不固定所有出口時間；兩條新來源初態相同，與RE-184的先行規劃欄差異明列。
先SPEC-011獨立READY，再正式來源標記及共同出口置中。9c64e343雙語正常61回合
各492鍵／493狀態，返回前480狀態／圖不變；九張返回圖只改英文8／繁中72標記像素。
完整34槽及原戰鬥結果不變，新正式程式重載既有正常住宿存檔各16狀態／圖完全相同。
次格獨立切片有限CONFORMED，時間3320／3260差異、勝利暫存與亂數接續仍由父閘門追蹤。
1309共享輸入封存，舊1516附件及下層結果重新計算保持；原payload與新PNG僅本機。

## RE-186：2026-10-02 正常勝利的世界返回來源

[研究記錄](20261002-battle-victory.md)及
[唯讀重驗](../verification/battle-victory-20261002/verify_victory.py)保存正常147鍵第四回合
勝利。Theo先正常換副手武器，兩人按實際先攻順序步行／出招，seed1及原生等待不變。
出口敵方倒地1、隊伍0，返回BB84=1、表byte10、移動率20，耗時60；次格4,4，
3360降3300。86戰中及14戰後亂數呼叫保留，天候骰在返回後、扣時刻前。
前三版未退出或腳本錯誤作為反例；第四版與前三版及RE-185逃走完整初態相同，
不換種子挑結果。1316共享輸入先封存，舊4284附件及下層結果重算相同。
正式程式不改，時間／亂數部分DRAFT；下一步審查有限出口成本及延後世界更新契約。

## RE-187：2026-10-02 世界時間的戰後接續

[研究與READY審查](20261002-world-clock.md)保存三條原生出口的完整變值寫入。
勝利返回1來自0x20BAA的sub_268D4回傳，敗北16來自清槽迴圈，逃走期間沒有變值
寫入。不能按勝負固定成本。獨立世界更新順序證據已足夠，先走SPEC-011的
等待提示／戰鬥後才擲天候與扣時刻契約；返回成本與完整進場亂數保持DRAFT。

先READY審查再修正式異步接續，dea837bc通過全部內部／cmd及出口來源隔離。
雙語各492正常鍵／493狀態，362個戰鬥狀態維持3360；完整34槽、61回合結果不變。
1458戰中骰及32搜刮骰後才擲天候，seed4284445587變3077853194符合原版。
前480張PNG相同，後13張只改天候圖；繁中獨立布局逐像素對應英文三倍。
正式候選重載既有正常住宿存檔各16狀態／PNG相同。首次圖差範圍斷言誤用英文
三倍座標，核對既有布局後修正驗證腳本；產品畫面不改，完整唯讀重跑通過。
更新順序與本場戰後天候亂數有限CONFORMED，3320／3260成本差異及完整進場
亂數、正常勝利GUI仍待驗，父閘門及第6／44項不結案。完整來源未變，1319共享
輸入、舊2109附件及下層結果重算相同。入口
[收據／唯讀重驗](../verification/world-clock-20261002/verify_time.py)及
[批末稽核](../verification/world-clock-20261002/audit_time.py)；新payload與PNG僅本機。

## RE-188：2026-10-02 返回成本的最後寫入

[研究入口](20261002-return-cost.md)及
[唯讀重驗](../verification/return-cost-20261002/verify_cost.py)保存正常147鍵勝利的39個
成本觀察點，完整來源保持RE-187結果。11次負重乘數與既有正式規則全部相符。
最後Olear與Theodoric都寫1，變值監看只看得到前者；真正最後寫入由新增觀察補足。
執行準備7及掉落0先後被覆寫，不能從最後角色靜態狀態推定暫存。
DGROUP 0x12B7..12C8的18個byte由唯一錨及144站位byte正對照確認；索引8..16
讀到表後資料，不能一律夾為方向成本。正式程式未改，成本仍DRAFT，下一步追蹤
實際寫入順序並驗正常出口。先封存1326共享輸入，RE-187舊收據保持原身分。

## RE-189：2026-10-02 施法暫存與返回成本

[研究入口](20261002-return-cost-spells.md)及
[唯讀重驗](../verification/return-cost-gate-20261002/verify_gate.py)保存八個原版施法／
扣時刻串接切片及十個獨立成本案例。沿用RE-188的IDA9.4固定DB匯出；0x20CB8及
0x20D17證實在負重乘數後，BB84覆寫為施法總成本。總成本840使步行讀到DS:1600
亂數狀態低byte；固定seed1／2成本42／44，兩段都沒有新增亂數呼叫。
150、1400、586的實際表外讀值另驗；只記位移與bytes，不推定相鄰資料語意。
第一次直接呼叫整支步行常式未正常返回，來源與失敗log保留；後續明示只驗指令
切片，不宣稱正常施法後返回。18bytes只覆蓋舊範圍，正式追蹤及正常玩家返回仍待驗。
先封存1332共享輸入；原版輸入、實驗資料及研究副本僅本機，程式仍dea837bc。
成本DRAFT、父規格及第6／44項保持開放，既有忠實度決策維持原版。

## RE-190：2026-10-02 正常施法後敗北返回

[研究入口](20261002-normal-spell-return.md)及
[唯讀重驗](../verification/spell-return-20261002/verify_spell_return.py)保存正常Olear啟動、
COMPANION招募原始Warder、丟弓與兩次Vartwelyrmi施法。兩次目標格沒有人，BB84均
覆寫720，與既有CastTime一致；42回合921鍵自然敗北後清槽留16，返回成本100，
世界3360降3260。475個成本觀察、561筆變值及八次原生等待保留，seed1不換。
首兩版招募驅動器錯誤與畫格保留，不記產品缺陷。這只閉合正常施法後敗北返回的
來源，未證實施法生效或成本720留到世界。1336共享輸入及RE-189歷史封存保持。
正式程式仍dea837bc，成本DRAFT與第6／44項開放，下一步依實際寫入審查有限追蹤。

## RE-191：2026-10-02 返回暫存追蹤與選單殘值

[研究入口](20261002-return-scratch-tracker.md)及
[唯讀重驗](../verification/return-tracker-20261002/verify_tracker.py)保存120個IDA直接參照與
1197條窄指令、107個正常原版寫入對隔離Go副本的比較。105乘數與兩個720全過；
副本仍未接正式路徑。初版案例數與隊員映射夾具錯誤保留，不記產品缺陷。
另固定seed1正常Warder領隊、招募Olear、兩人丟弓，第二回合規劃Negative後逃走。
43鍵與八次原生等待返回，原版只執行一回合；選單曾留0x0701，主列重畫覆寫為0，
最終成本60、3360降3300。首版Return未回答原生字元問句的失敗保留，第二版改y。
本路徑已排除直接沿用選單值；不外推全部選單或所有成本。1340共同輸入及RE-190
3094附件保持，正式程式dea837bc與成本DRAFT不變，下一步串起完整寫入階段。

## RE-192：2026-10-02 返回暫存階段與人物索引

[研究入口](20261002-return-tracker-phases.md)及
[唯讀重驗](../verification/return-tracker-phases-20261002/verify_phases.py)補944個正常原版
觀察；原921鍵、475舊觀察、亂數、等待及完整狀態保持。新增讀取SS:BP-2及SS:BP+6，
沒有狀態注入。903個隔離Go階段比較及戰鬥全量測試通過；錯用全域人物索引有94個
算值反例。一般丟棄留下手持欄位移816，強制掉落留下地面格1；清零前後點分開。
五次搜刮清槽留下16，世界仍耗時100、3360降3260，世界主列後清零另分類。
先保存1344共同輸入，RE-191原3226附件及下層歷史保持。夾具型別與缺assets失敗
原樣保留並乾淨重跑；正式314輸入、程式dea837bc及成本DRAFT不變。
局部輸入不是正常重製GUI，表外讀值及正式返回保存仍待驗，#6／#44保持開放。

## RE-193：2026-10-02 返回索引窗與正常三人施法

[研究入口](20261002-indexed-return-window.md)及
[唯讀重驗](../verification/return-indexed-read-20261002/verify_window.py)保存兩條seed1
正常65回合敗北。原位置兩次施法均被Flinch中斷；退離策略14次成本720、7次實際
執行Nothing There，沒有命中角色。兩場最終16、成本100、3360降3260。
138,962筆變值逐byte重播，兩個4100-byte返回窗完全相符；DS:1600等於完整seed。
IDA只查搬移窗及五個位移，確認較大窗混有EGA畫面搬移，不把初態當固定成本表。
第一次招募前綴出門過早的失敗完整保留，未記產品缺陷。沒有選種子或尋找勝利。
1348共享輸入及RE-192的2925附件保持；314正式輸入與程式dea837bc不改。
正式成本DRAFT，正常表外返回仍未知；停止換策略尋找特定結果，下一步回引擎及
正常返回保存鏈，#6／#44保持開放。

## RE-194：2026-10-02 正式返回暫存寫入

[研究入口](20261002-production-return-scratch.md)及
[唯讀重驗](../verification/world-return-cost-20261002/verify_scratch.py)保存先READY審查
再接正式State的寫入；新候選8ce2afbe，七份既有戰鬥檔與兩份新增追蹤／測試。
903筆原版階段觀察全部相符，全部internal／cmd測試通過；正式碼不保存寫入歷史。
英／繁中各492正常鍵、493狀態／PNG保持；61回合正常敗北搜刮後留下16，天候及
1491次既有亂數呼叫不變。新正式候選重載既有正常住宿保存各16狀態／PNG相同。
本批沒有新住宿保存；世界端仍扣40、返回3320，成本100／3260的產品缺陷保持開放。
暫存不是完整DOS記憶體模擬，不能宣稱成本或完整父閘門完成。1352共享輸入與RE-193
原3323附件保持，下一步接實際返回值與動態讀取，再驗新保存鏈。

## RE-195：2026-10-03 世界返回成本與新保存鏈

[研究入口](20261003-world-cost-resume.md)與
[唯讀重驗](../verification/world-cost-resume-20261003/verify_cost.py)記錄先READY審查再將
成本讀取延後至天候更新後。f4c4f70b通過原版十筆讀取切片、全部internal／cmd及
出口隔離；正常敗北末值16讀byte30，世界3360降3260，四步後3040。
雙語各493正常狀態／PNG，其他全部狀態及PNG與RE-194相同，1491骰及最後seed保持。
雙語新回城住宿各706鍵／707狀態，生成v3保存，正式程式另起行程招募Olear，
各16狀態／PNG、兩人34槽、傷勢24／19及金額1721／0還原。
新住宿驅動器的重播逾時及漏治療提示失敗保留，修正驗證工具後同路徑通過；沒有
角色／座標／規則注入。1358共同輸入與RE-194的3779附件由封存副本重算。
本場正常敗北成本及新保存有限CONFORMED；未知別名、正常表外返回、完整進場
亂數及正常勝利GUI保持開放，沒有升格完整remake、提交、封包或發布。

RE-195文件勘誤：903筆舊驗收段落移回RE-194節，七份初封文件已保存。
初封receipt.json及程式結果保持，最終重驗入口為
[verify_final.py](../verification/world-cost-resume-20261003/verify_final.py)，最終收據為同目錄receipt2.json。

## RE-196：2026-10-03 正常勝利、戰利品與新保存

[研究入口](20261003-normal-victory.md)與
[唯讀重驗](../verification/normal-victory-20261003/verify_final.py)接既有RE-186正常原版來源，
英文／繁中各269正常鍵、270狀態／PNG、4回合勝利。四個執行入口抽樣、100個seed_before、
返回暫存1、成本60與時刻3300相符；正常領取戰鎚後兩人34個16-byte物品槽、金額及
冒險點數符合原版。第4回合兩筆n／順序差異及倒地敵人LastHurt25／23明列，完整骰序與角色記錄不宣稱對拍。
正常回城另一次逃走掉落Theodoric手持大劍，住宿驗收以當時實際物品為準，回城只驗
重製可玩性。私人驅動器的選單、語言字串、舊畫面與圖號錯誤及未執行建置副本保留。
正常保存另暴露3360／0被即時相等檢查拒絕，RE-151原版收據已有合法延後證據；
SPEC-023先READY勘誤再修保存驗證，v3格式及時段／亂數順序保持。
1367共享輸入、RE-195的3961附件與下層歷史保持，318碼輸入只改保存檢查與兩份測試。
父閘門及22未完成／84完成保持；本場有限範圍與保存結果由同批收據核實。

RE-196驗證器勘誤：初封結果的Python元組與JSON陣列需轉成同一標準形；
原receipt.json及verify.py保留，九份初封文件保存後更新入口。現行verify_final.py
重算同一產品及玩家結果，最終收據另存receipt2.json，不改數值或已知差異。

## RE-199：正常卷軸購買與選部位提示

入口：[正常卷軸購買與選部位提示](20261003-spell-area.md)。原版購買未完成，重製正常流程揭露提示佇列缺陷，依 SPEC-012 審查接線。


## RE-200：正常卷軸購買與信物槽修正

正常入城、教派和法術記錄已證實；信物頸部槽缺口與驗收範圍見 [RE-200](20261003-native-scroll-token.md)。

## RE-201：正常購買後出城與施法

入口：[正常購買後出城與施法](20261003-purchased-spell-effect.md)。接續同一原版購買流程，
正常離店出城的八個狀態、34持物槽及世界位置／時間／種子已驗；施法結果由本輪收據另列。

## RE-202：正常伏擊的進場位置校正

入口：[正常伏擊的進場位置校正](20261003-ambush-placement.md)。
接同一正常購買、出城路徑，追 `sub_1E3A8` 的間接位置寫入與地形亂數交接。

## RE-203：怪物四套裝備與首次規劃

入口：[怪物四套裝備與首次規劃](20261003-monster-equipment.md)。
正常原版與隔離原型已核對，本場首次提示比較相符；正式資料格式待使用者決定。

## RE-204：正常原版負面AREA與清單方向鍵

入口：[正常原版負面AREA與清單方向鍵](20261003-negative-area.md)。
原版胸部16→5與局部正式傷害規則相符；雙語正常鍵序揭露清單忽略方向鍵，未升格完整施法。

## RE-205：法術清單輸入與取消

入口：[法術清單輸入與取消](20261003-spell-list-input.md)。
正常原版證實兩層取消、效果列起點及選色；審查READY後正式輸入與雙語正常施法／新保存重載通過。
繁中注解蓋圖示與傷害結果訊息仍開放；A／B原型待選。
[收據與唯讀重驗](../verification/spell-list-input-20261003/verify.py)。

## RE-206：負面部位法術的傷害結果句

入口：[負面部位法術的傷害結果句](20261003-spell-area-messages.md)。
IDA 9.4的1148道指令與原始bytes、RE-205正常原版訊息串及6803父附件審查通過。
本輪spec-ready.md僅授權結果句資料流修正；重傷擊退、完整戰鬥及遠距骰序另驗。

RE-206驗收：結果句有限CONFORMED，雙語各632正常狀態／圖，只改結果頁；
新保存／重載及34槽保持。原版11點在隔離原型相符，正式傷害8未宣稱整場同狀態。
[正式收據與唯讀重驗](../verification/spell-area-messages-20261003/verify.py)。

RE-207驗收：局部反應有限CONFORMED，八個原版固定seed同狀態與雙語適配器通過，正常632狀態／圖及新保存／重載保持。入口[研究](20261003-spell-reactions.md)及[唯讀重驗](../verification/spell-reactions-20261003/verify.py)。


## RE-214：任務返回卡住

[控制流、正常重現與勘誤](20261003-quest-return-time.md)。

修正後雙語各189正常鍵、190狀態，四方向恢復，時刻760→540。
原327份Go快照與18張PNG保存在
[有限收據](../verification/quest-return-20261003/receipt.json)及
[唯讀重驗](../verification/quest-return-20261003/verify.py)。原版正常動態對拍未驗。
七處 IDA 9.4 bytes 與函式邊界／呼叫端核對通過，SPEC-011 第12節 READY。
修正前205鍵正常路線的四方向皆被待續時間阻擋；原版任務亦設次格4、4。
完整正常任務動態成本仍待獨立 dosgolem 收據。

## RE-215：正常拾取後的物品傷害碼遺失

本項是重製版轉換缺陷，原版契約沿用 RE-082／094／113 及
[SPEC-010](../spec/010-combat-commands.md) 的 READY 主列與完整物品搬移。
原版輸入為 RE-214 同一固定 `KOLTOWN-unpacked.EXE`，SHA-256
`01f6f9a95c4adf8e9da59fa83bae57aa282e5576767b41bfc2f23302aeb9d1d2`；
原始定位為 IDA Pro9.4 線性 `sub_228B7:0x2292D` 及 `0x22AF6` 的傷害碼 bit0 閘門，
以及 `sub_1E3A8:0x203CC..0x204E4` 的完整物品搬移。未新增原版動態收據。

重製版根因已證實：`Item.CombatWeapon` 用 `+0x0C` 計算骰數／骰面，卻漏填 `Weapon.Code`。
正常拾取棘刺釘頭鎚後變成碼0，主列 `[7,41,21,38,39,5]` 缺武器攻擊及切換。
修正只保留原碼，不改既有主列條件、戰鬥骰面、怪物v1或人物保存v3。
怪物強制丟棄→隊員拾取→主列→空腰帶切換的奇／偶碼回歸，修正前失敗、修正後通過。
全部internal／cmd測試通過；Linux候選 SHA-256
`e0afbdbcfff1fadeec6cd8b3da49f3ca810aa9e079cacae97b8cdd0033ca805f`。
327份Go精確測試輸入及正常策略保存在 `workplace/cjk-loot-belt-fixed-20261003/`。
正常正式雙語、保存及重載的有限收據入口為
[收據](../verification/loot-belt-20261003/receipt.json)及
[唯讀重驗](../verification/loot-belt-20261003/verify.py)。完整戰鬥與勝利結算另驗。

有限驗收：同一預先固定seed1，正常第3,677鍵拾取，第3,708鍵切入空腰帶。
正式雙語各4,076鍵回旅館保存；4,077記錄狀態只排除三個顯示欄位，其他一致。
唯讀觀察版排除probe欄位後亦與正式版一致；完整v3保存只差saved_at。
各26鍵正常重載、由腰帶拿到手上，原保存SHA不變；三處80像素完整字模及缺墨點、
窄一像素反例通過。現行e0afbdbc另重跑雙語189鍵，任務返回四方向保持。
這是重製版正常拾取／腰帶／保存GUI的有限驗收；沒有新原版動態收據，不升格整場parity。

## 2026-10-04：原版正常送禮與逐人保存續核

六條原版正常鏈、201旅店延伸鍵、207狀態，證實確認時點、逐人保存及真正CHARDATA重載。
來源、位址基準、證據與限制集中於[研究追加](20261001-item-detail.md#2026-10-04原版正常送禮與逐人保存續核)。
正式329輸入保持；SPEC-031第17節DRAFT，隔離原型及核准提案由CONTEXT索引。

## 2026-10-04：滿背包送禮、取消與六口袋保存續核

原版三鏈232狀態，六次轉交與實際六口袋保存重載通過；失敗確認返回與內層取消存在差異。
披風多印防護值另列待審，詳見[研究追加](20261001-item-detail.md#2026-10-04滿背包送禮取消與六口袋保存續核)。
正式329輸入保持，SPEC-031第17.1節DRAFT。證據及重驗入口由CONTEXT索引。

## 2026-10-04：類型0明細欄位與列距

[研究](20261001-item-detail.md#2026-10-04類型0明細閘門與列距續核)追加原版顯示條件、283指令核對、雙語266狀態與隔離單檔提案。SPEC-031第18節DRAFT；正式來源保持，其他類型0及送禮仍待驗。

## 2026-10-04：現行四回合與四套裝備續核

[RE-203追加](20261003-monster-equipment.md#2026-10-04現行四回合續核)證實現行首次順序差異與缺少RND(4)選裝備有關。
當前來源隔離原型雙語540狀態、九點各1026角色欄與54計數器、報酬及34槽相符。
原版沿既有固定dosgolem收據；格式仍DRAFT，正式329輸入保持，#6／#44仍開放。

## RE-203 續核：怪物資料v2正式接線（2026-10-04）

[RE-203追加](20261003-monster-equipment.md)記錄使用者明確採v2、READY審查及14檔正式接線。
原始輸入、IDA9.4位址基準與dosgolem968ca774保持。sub_24FD3的0x250D3至0x250FC
只查盾格第一byte，625有效格及七格填充的訂正保留原證據。
雙語四回合、新住宿509鍵與正式重載24狀態通過；正式未重設亂數的349鍵保存及Windows對照相同。
本輪有限CONFORMED不擴大到完整戰鬥、射擊、其他入口或平台真機；收據與重驗入口同篇。

## RE-216：怪物實際射擊與負重取槽

[研究入口](20261004-monster-ranged-use.md)。正常原版195狀態與449條新IDA原始bytes
證實Boulder傷害取+0x70，負重取槽依首byte。正式三檔修正，332份Go／334程式輸入。
舊負對照兩項失敗，候選與正式全部internal／cmd及正常來源負重對照通過。
雙語各203正常鍵與204狀態，投石訊息可見；四回合各270狀態與14PNG逐byte保持。
原版兩發未命中，不宣稱正常傷害或整場射擊CONFORMED。射後減值已證實，
裝填種類的角色區域外別名來源仍未知，SPEC-022怪物增補DRAFT；後續耗盡未實作。
本機收據及唯讀重驗為workplace/monster-ranged-use-20261004/receipt.json與verify.py。

## RE-217：怪物射後計數與裝填別名（2026-10-04）

[研究入口](20261004-monster-ranged-consume.md)。正常原版195狀態及202PNG保持RE-216，
實際別名CDC5／D0C5的值33／0；前者由0x1EC29裝備複製寫入，後者本次未使用。
173條IDA9.4指令原始bytes與15,360有界組驗證減值不受陣營或裝填種類影響。
正式三檔修正計數，雙語正常13／7相符、四回合保持；完整裝填別名與命中仍未知。
SPEC-022有限減值CONFORMED，不推廣為整場parity；詳細限制及收據由研究入口索引。

## RE-218：正常投石命中的力量加成

入口：[RE-218](20261004-missile-damage.md)。固定正常 seed 1 的第二回合首發，
原版傷害 4，舊重製 16，七次骰相同。IDA 9.4 的 301 道原始指令核對證實
0x27487 清零加成，0x2748C..0x27493 射擊跳過力量。READY 審查後只改該公式。
原版三發反例、全量 internal／cmd 與雙語正常四回合通過，每語言 760 欄、40 計數器、
4564 進場骰及 209 戰鬥骰相符。傷害 0／8／13／34，最後 seed 2839412825。
334 Go／336 輸入；雙語既有 SLEDGE 勝利保持，三平台只重建候選與結構驗證。
SPEC-009／013 已補回鏈；射後計數由 RE-217 接線，RE-216 未接說法為當時紀錄。
正常耗盡、完整射後別名與終態、戰場像素、平台實機仍開放，不擴張整款完成聲明。

## RE-219：正常第五回合擊退方向

見 [RE-219](20261004-knockback-direction.md)。IDA 245 指令與正常座標證實主索引用X、次索引用Y；RE-095軸交換解釋有誤。READY後三檔修正，反例與全部internal／cmd、雙語SLEDGE通過。八回合後續投石仍不同，gate未通過；不延長回合或升格整場。

## RE-220：已核准送禮確認正式接線

見 [RE-220](20261004-gift-confirmation.md)。使用者明確採原版流程後先審查READY，核對五檔基底後正式接線。完整16-byte物品確認前不變，ENTER／SPACE後轉交；雙語300狀態／300圖、216真實鍵／26完整畫格、v3保存與重載通過。五正式檔加一回歸，336輸入；新來源戰鬥雙語325狀態／16圖保持。第17節兩人巨劍有限CONFORMED，滿背包、披風及RE-219投石差異仍開放。


## RE-221：投石穿過半途人物（2026-10-04）

見 [證據入口](20261004-missile-pass-through.md)。648條IDA指令bytes及24組原版彈道否定RE-102「扣一次停下來結果相同」；16位元回繞後繼續，原因2保持，不擲骰。兩檔正式修正及全量測試通過。正常同一八回合的前七入口相符，第五回合0x124已修正。完整八回合仍失敗，第七回合擊退29／29與30／28不同。零成本負值、正常耗盡、射後別名與完整50-byte仍有限制。原始bytes及payload僅本機。


## RE-222：擊退檢查格與成功位移（2026-10-04）

見[證據入口](20261004-knockback-vector.md)。269條IDA指令與129表bytes、八方向原版證實成功位移讀0C1C／0C2C，碰撞檢查保持0C4E／0C3C。第七回合方向6因此由30／29到29／29，兩次判定骰不變。舊正式負對照失敗，新碼30狀態及全部internal／cmd通過。同一正常八回合的八入口及4564＋400骰序通過，終態34／42、seed3351160206。本切片有限CONFORMED；正常耗盡、完整射後別名、全50-byte與其他戰鬥仍待驗。原始payload僅本機。


## RE-223：固定休息路徑正常戰敗（2026-10-04）

見[證據入口](20261004-normal-rest-defeat.md)。原版固定seed1的正常最多16回合在第九回合先走正常戰敗出口；328狀態／335PNG與八回合前綴保持。雙語九入口各1710欄／90計數器及4564＋450骰序相符，終seed3250832936、投石7／2。正常耗盡未發生，完整射後別名、終態與保存限制保持。正式來源不變；下一步查正常防守／移動操作再預登記有界路徑，不選新seed。


## RE-224：正常防守與投射防禦姿態（2026-10-04）

見[證據入口](20261004-missile-defensive-posture.md)。402條固定EXE指令、40原版姿態分類與完整局部投射見證支持窄READY契約；第五回合防禦舊16、原版及正式修正56。正式只改兩檔。正常雙語前七入口相符，首次耗盡在第十回合發生後戰敗，沒有下一規劃。第七回合Style8近戰仍有差異，骰361為n100／n9。保留兩批失敗，不稱整場CONFORMED；下一窄窗口為0x110A表與0x26FDD高攻擊式索引。


## RE-225：高攻擊式修正表缺列（2026-10-04）

見[證據入口](20261004-attack-modifier-rows.md)。原版12×7有號word表，現行少末三列；89指令與184表bytes核對。明示局部等級1的完整近戰為64／71、兩次RND，舊正式72誤中。補三列後同正常防守雙語十入口1900欄／100計數器、4564＋534骰零差，第十回合Kind1→0後戰敗。表值與姿態切片有限CONFORMED，正常戰後回城保存重載及射後完整終態仍待驗。


## RE-226：2026-10-04 正常防守戰敗後返回

[研究入口](20261004-defensive-battle-return.md)。固定dosgolem968ca774705853276ae55c8d1163c369481ac71f、
KOLTOWN-unpacked.EXE SHA-25601f6f9a95c4adf8e9da59fa83bae57aa282e5576767b41bfc2f23302aeb9d1d2，
原版DS相對位移及IDA9.4 linear唯讀斷點2186E／2A952／2981F。原版重生正常十入口
前綴369狀態、375圖及5117呼叫保持，一鍵返回後370狀態。雙語正式／觀察379狀態相符。
34完整物品槽、傷勢29／20、金冠987／1009、33戰後骰及終seed4151719855相符；
暫存16、世界42／9與次格4／4、3340扣100為3240。本輪不改正式規則，未驗住宿保存。
book-final為defer末圖，初登記誤算前綴已按來源修正，不能以其正常改變否定逐鍵前綴。


## RE-227：2026-10-04 正常防守戰敗後全隊住宿保存

[研究入口](20261004-defensive-battle-save.md)。RE-227沿RE-225／226正式334 Go／336輸入及候選，規則不改。固定正常seed1且不在規劃重播種；原版702狀態至全隊住宿、7狀態正常重載，370返回前綴與5150呼叫保持。正常旅途兩次遇敵逃離，兩次實際寫出12288-byte CHARDATA，只有槽0／2改變。雙語正式／觀察各579保存狀態、19重載狀態及31正常離城狀態相符，60抽樣PNG成對一致。兩人34完整物品槽及14組持久欄位正常重載相符；原版與重製的角色資料、金冠931／953、傷勢29／20、營養10／8相符，旅途終seed3621805773、時刻3660與時段0相符。空隊伍及非施法者空法術的null／[]契約差異明記。保存世界40／23、次格0／0；正常重載離城落在40／23與城鎮出口次格3／3，可見日期時刻還原。保存不含亂數執行序列。完整旅途骰序、射後Command34／35別名、全50-byte終態、其他戰鬥及實機仍待驗；本場有限保存鏈通過，父規格及#6／#44保持開放。入口docs/re/20261004-defensive-battle-save.md及本機review_source.py、review_remake.py、seal.py／verify.py。

## RE-228：2026-10-04 已驗收標題雷聲正式播放

[研究入口](20261004-title-audio-runtime.md)。TITLE.EXE及RE-047來源保持；閃電八聲、SET十二聲、FACE三聲，共23聲。
雙語正常啟動各23次cue，首格雙聲；第23聲播放中SPACE離開，輸出尾端一秒為零。
實際非靜音時長另驗，全部internal／cmd通過，RE-227真實v3重招離城31狀態及6圖保持。
兩次固定參數新OGG雜湊相同，與原已驗收OGG解碼相同；候選原檔雜湊保持。
硬體時序為規格近似，不宣稱逐波形、全遊戲parity、三平台實機或已發布封包更新。

## RE-229：2026-10-04至05 HD清冊、手繪方向與版面原型

[研究入口](20261004-hd-art-ui-prototype.md)。現行336份Go／338輸入保持RE-228，
五份manifest的804張PNG逐檔核對雜湊、尺寸、CRC及解壓。36張資料PNG及6張遮罩
保留用途，不當作一般重繪圖片。固定正常seed1，雙語各184狀態與RE-225前綴相同，
戰鬥抽樣PNG相同。三張內建image_gen原始方向板1122×1402，未達請求解析度；
初版手繪媒材不足及清冊分類修正保留。使用者選定手繪媒材，人物、構圖、數值與編號
尚未定版。下一前沿為16:10保留骨架或16:9分場景重排；SVG原型的資源、同比例縮放、
區域界限與不重疊已核對，瀏覽器及正式命中區未驗。沒有新原版parity或HD完成聲明。

## RE-230：2026-10-05 雷聲接線後跨平台候選

[研究入口](20261005-title-audio-platform.md)。336份Go／338輸入保持；同來源離線建出五個候選，Linux逐位元組相同，macOS雙架構／universal、最低11.0及系統相依庫通過。Wine9預設DirectX雙語各184正常狀態與31真實v3重載狀態、10張PNG相同。正常啟動各23聲、首格雙聲完整、SPACE中斷與Ctrl-Q退出0；有效聲長21.35415／21.35701秒，尾端一秒為零。單次視窗查找與錄音尚未就緒造成的失敗保留；靜音PCM寫出閘門及舊截斷錄音負對照定位錄音啟動延遲，未改產品。macOS只驗結構，未更新正式封包，完整remake仍未完成。

## RE-231：2026-10-05 現行任務、保存與重載回歸

[研究入口](20261005-quest-chain-current.md)。正式336份Go／338輸入及Linux0aca3427保持，
固定啟動seed1，沿用200個遭遇控制骰100。雙語各7477任務狀態及13新程序重載狀態相符，
完整v3只排除saved_at後相同。Moraine正常DROP後於第80回合取物、第114回合逃離，六人回報一次。
旅店五人缺錢略過、Moraine付56金冠；真正v3保存六人、Treasure Map完整記錄與2093金冠。
舊鍵路線、步行戰敗、遠程空手條件缺失及600秒繪圖逾時均保留，不改規則或骰序。
原版RE-162局部證據保持，本輪只證明明示遭遇控制的現行回歸；原版整條任務、自然旅程、
正常結局、完整戰鬥別名及平台真機未驗。HD手繪媒材已定，比例仍待確認。

## RE-232：2026-10-05 六人送禮確認肖像

[研究入口](20261005-gift-six-party.md)。正常原版六人招募、ENTER／SPACE送Kenneth、全隊實際保存與新程序重載215狀態；固定dosgolem968ca774、seed1首次新送鍵前設定。六次CHARDATA寫出、10812組完整物品槽與六人持久資料相符。原版確認等待保留六名肖像，舊正式底圖覆蓋造成11916像素漏圖；按已核准流程先原型、READY審查後只改兩份物品繪圖，SPEC-031第17.2節有限CONFORMED。正式b810e7fc等於已驗760狀態候選，446正式回歸與全量Go測試通過，41張六人整頁加兩張兩人確認頁僅排既定滑鼠區零差。MIRROR殘留與Giving清單版面保持FAIL；跨平台只建置結構，真機、新封包、HD與完整remake未驗。

## RE-233：2026-10-05 六名資料頁肖像

[研究入口](20261005-sheet-party-header.md)。固定正常dosgolem968ca774／7cdb3533、seed1送新鍵前設定一次，六人逐一選發言者開MIRROR與返回71狀態。原版把目前角色搬到第一格，現行全隊先畫造成第六人與隊長殘留；首只取隊長的隔離解釋被推翻。31張完整英文頁僅排既定滑鼠區零差、六張舊錯圖拒絕，雙語304候選狀態及6324物品槽保持，繁中肖像名牌獨立搬移相符且數值字模不變。SPEC-030肖像層審查READY後只改town.go，正式dbc465a3、全量Go與684正常回歸／保存重載通過。跨平台只建置結構，Giving清單、其他子頁、HD、真機及交付仍未完成。

## RE-234：2026-10-05 送禮選人版面原型

[研究入口](20261005-gift-recipient-layout.md)。現行338來源與正式dbc465a3保持，原版沿RE-232封存正常六人215狀態；沒有新oracle實驗。兩UI覆蓋使Giving保留明細、肖像與下方給誰提示。雙語新舊／唯讀觀察1520狀態與完整保存重載相同，53英文整頁僅排既定滑鼠零差、八張舊錯圖拒絕，10812組完整槽bytes含空槽與重載全部一致。初摘要計數誤判保留為非驗收且已撤回，未改規則。比較頁可切四步與兩語言，已提共同決策一題，SPEC-031第17.3節DRAFT。未選版面、未接正式；滿背包、其他物品／野外、滑鼠、HD與完整remake仍待原閘門。

## RE-235：2026-10-05 最新正式程式的完整任務鏈

[研究入口](20261005-quest-chain-formal.md)。正式338來源與Linux dbc465a3保持，雙語各7477任務與13新程序真實v3重載狀態通過。各自整份trace及完整保存只排saved_at後與RE-231相同；32圖只兩張重載角色肖像區改動，符合RE-233，正文與數值相同。固定seed1及200明示遭遇控制骰100，正常DROP／撿物／114回合逃離／六人回報／Moraine住宿56保存六人；沒有新原版oracle或全任務parity。遠端106Issue／24開放唯讀核實，8張本機已完成仍遠端開放，#6／#44維持；未寫入遠端。HD比例與送禮選人版面及原完成閘門保持。

## 2026-10-05 RE-236 正常AI觀察

已證實重製正常前綴可觸發反制掃描與側翼轉向；4363狀態與正式相同，213事件可重播。原版同狀態及撤退／成功撿武器仍未知，固定敵人圖示不讀朝向。證據、來源SHA與重生入口見[RE-236](20261005-ai-normal-observer.md)。

## RE-237：2026-10-05 AI高移動選項與32位元權重

[證據入口](20261005-ai-move-globals.md)。原版兩次各1200受控呼叫、高列12次讀取及IDA原始bytes確認高列／byte截斷／有號32位元。撤回僅遠程槽假因；同步LoadLevel恢復正對照，原型及正式900＋300一致。舊壓力41／59／166保持；原版正常GUI未驗。SPEC-008先READY再實作兩既有檔，全量Go及雙語14980正常狀態／完整v3／32圖保持。工具定位與初始腳本錯誤另記WORKLOG，不列遊戲缺陷。

## RE-246：2026-10-05 新版任務與住宿佇列續核

[研究入口](20261005-quest-script-refresh.md)。正式338輸入與27212080保持。舊按鍵888步比新版早入第五回合，後續選單失配。兩個策略分別80回合戰敗、69回合取物後96回合戰敗，固定前綴及seed保持。重建5971正常鍵，Fighting Bull取物並邊緣逃離，六人回報、兩人各住宿56、四人缺錢提示收完，真正v3保存及新程序重載11944／26狀態相符。完整保存只差saved_at，不稱新增原版整條任務parity。

## 2026-10-05 RE-247 正常六人首場戰後返回與保存

原版674狀態及41重載狀態，六人各住宿56、六次實際CHARDATA寫檔，34物品槽及持久欄還原。
383狀態／5337亂數／78事件／262PNG首戰前綴保持。正式567等效鍵，雙語1136正常／26重載與保存持久欄相符。
一處原版Down確認改為重製RET，明示操作未過；末端空隊伍／重製保留六人、離店亦未過。
19套件與同338來源平台沿先前收據，沒有無變更重跑全量測試。來源338及原版75保持。
首次前綴告警範圍錯誤、xdpyinfo缺件及兩條拒絕腳本均保留；唯讀診斷定位確認鍵差異後才做等效轉換。
原版632.49秒、重載72.65秒；正式英文10.61秒、繁中48.33秒。所有工作於固定Docker、無網路、UID/GID1000:1000、有界執行。
已完成容器均自動移除，封存前後另核對清理與擁有權。沒有提交／推送、Issue寫入、版號、交付或公開變更。
結果與再現入口見docs/re/20261005-normal-six-return-save.md；完整收據在workplace/normal-six-return-save-20261005/。

## 2026-10-05 RE-248 規劃末端索引與戰場中心

原版IDA9.4 linear 0x1F070先保存槽位，0x1F15F只為可行動隊員重畫，末端兩者獨立保持。
333道指令bytes核對；四個舊正式反例實際失敗，新原型通過，初次測試型別編譯失敗另存。
385正常鍵、雙語候選及唯讀1544狀態，39AI／13執行／13規劃、seed及已解40欄保持。
八頁索引相符，213戰場英文與繁中游標框外全部相同；只有兩張PNG改變，完整UI仍有差異。
中途進度曾提前宣稱像素結果，隨即撤回；以最終comparison-summary及READY審查收據為準。
先READY再改round.go及既有round_test.go，336 Go／338輸入保持，Linux87698438與原型逐byte相同。
十九套件及雙語1136正常回城保存／26新程序重載通過；完整v3只差saved_at，重載trace完全相同。
沒有新原版抽樣、長任務、Win／Mac、真機或封包驗收。V01、完整UI、方向確認、末端隊伍及射後別名未結案。
所有工作在固定Docker、無網路、UID/GID1000:1000、有界執行，容器自動移除；封存另核清理與擁有權。
誤掛不存在IDA路徑產生空root目錄，確認後只rmdir該一路徑；改用既有ida_94_official及fail-on-missing bind mount。
沒有提交／推送、Issue寫入、版號、交付或公開變更。入口docs/re/20261005-planning-view-cursor.md。
封存首版在1116PNG解碼後遇/out與/src相對路徑格式錯誤；保存首版、修正路徑後只重核封存。
完整PNG雜湊、CRC及解碼另行重驗，未修改或重跑產品。

## 2026-10-05 RE-249 下一回合問句繪圖

沿原版0x1FAEA大字旗標、0x1FB30讀記錄0x108及RE-086／087字型契約，沒有新原版抽樣。
V1十三頁各293像素差，缺記錄反例重複印錯誤至120秒逾時；完整保存首版。首個邊界腳本缺shot-dir退出2另存。
V2用既有book-large並在下一Update回傳Draw錯誤；十三頁英文左上框逐像素相同，其他七張每語言抽樣保持。
雙語候選／唯讀1544狀態及完整觀察事件與RE-248相同；三個壞資料邊界5至6秒回報退出1。
READY後才改battle_render.go與main.go；336 Go／338來源保持，Linux599620c7與原型逐byte相同。
十九套件、雙語1136正常保存／26新程序重載通過，trace完全相同，完整v3只差saved_at。
完整UI、確認操作、末端隊伍、射後別名、真機及封包未結案。未重跑長任務或Win／Mac，不沿用舊來源宣稱新版通過。
全部在固定Docker、無網路、UID/GID1000:1000、有界執行；容器自動移除，封存另核清理、擁有權與PNG。
沒有提交／推送、Issue寫入、版號、交付或公開變更。入口docs/re/20261005-next-round-question.md。

## 2026-10-05 RE-250 戰鬥姓名字型

283道既有IDA指令bytes與固定EXE相符；0x23098大字、0x230C0姓名、0x23107小字裝備。
初次目視誤認疲勞條缺畫，量測511藍色像素兩側相同，沒有當成產品缺陷。
五組正常1930狀態、213左上框及六人首頁像素相同；四組正常裝備切換700狀態、12圖復原。
首次比較腳本要求跨語言譯文相同而錯報，保留首稿，改用各語言自己的基線重核同一批收據。
READY後才修改三個既有來源，Linuxd7faa6c9與原型逐byte相同，十九套件及1136保存／26重載通過。
完整v3只差saved_at，圖像新差異只在姓名區。213全頁未套遮罩仍0頁完全相同，完整UI未結案。
未重跑長任務、Win／Mac、真機或封包。HD手繪媒材已核，比例及版面仍待選。
固定Docker、無網路、UID/GID1000:1000及有界執行；收尾另核容器、擁有權、PNG與封存雜湊。
沒有提交／推送、Issue寫入、版號或公開變更。入口docs/re/20261005-battle-name-font.md。

## RE-251：2026-10-05 主列指令區

原版sub_249AE的0x249CB／0x249E2／0x249F9與sub_23638原始名稱、位址、bytes保留。來源讀寫及213正常指令區已證實；有限正式接線與保存保持。輸入SHA、工具、位址基準、來源訂正與完整限制見[RE-251](20261005-command-panel-lifecycle.md)。不外推完整UI、其他編輯分支或整場戰鬥parity。

## RE-252：2026-10-05 訊息底色與成功掉落名稱

RE-252勘誤：RE-087、RE-114／115與早期地圖的sub_1C40D清底註記不成立。歷史保留；該矩形只作交疊檢查，不能當背景寫入。模式0D實際出口sub_1CE04，小字0x1CE55六列，0x1CE93／0x1CEA1寫白底與字模，空白也覆寫。0x27D9E與0x26A65／0x26A6B、0x26769／0x26774證實成功掉落名稱來源。1256道原始指令核對、V1反例與213正常訊息區零差支持有限接線；阻擋打暈與全滿舊H索引維持開放。輸入雜湊、IDA linear基底、垂直鏈與完整限制見[RE-252](20261005-battle-message-background.md)。

## RE-253：2026-10-05 受阻打暈

867道重定位指令再核。已證實0x27DB9受阻持物分支印158／15B後0x27E16清指令，
沒有sub_269BA；正常seed2的Olear完整手持保持。初次未答治療問句的467狀態及兩次
SIGKILL保留；修正正常輸入與記憶體後兩組1011狀態，其中一次該分支。
隔離2576正常狀態及既有1162保存重載保持；新揭返回暫存6／0差異，原版值未讀。
舊H仍0且落地文字與物品狀態不符，不猜名稱。切片DRAFT，來源與位址索引見
[RE-253](20261005-blocked-knockback.md)，正式c8764592保持。

## RE-254：2026-10-05 受阻分支暫存與正常保存

固定原版與同一正常seed2重跑760狀態；新增只讀IDA linear word_39A54 0x39A54／DS:BB84。
首433狀態及289前綴PNG相同，第317格暫存6、H0、精靈弓完整保留已證實。
十四回合戰敗後正常返回、途中遭遇逃離、進城住宿，實際六次CHARDATA寫檔；
新程序41狀態招募重載無寫檔、無重播種或狀態注入，持久欄保持。
隔離候選雙語首場2616狀態及正常鏈2548狀態／26實際重載通過。
268點戰鬥seed／暫存、168點世界位置／時刻、六人各17原始carried槽相符。
額外SPACE共用暫存差分及一處Right改RET明示等效操作，不當完整原版操作parity。
SPEC-008與RE-253有限勘誤解除本分支原版暫存與戰後保存未知；
舊H、CYCLOPS複數、末端隊伍、42別名及完整記錄保持限制。
正式338來源與Linuxc8764592未改，規則DRAFT待確認。
輸入雜湊、工具、正常鏈、失敗分類與收據見[RE-254](20261005-blocked-knockback-return.md)。

## RE-255：2026-10-05 現行正式長任務與平台回歸

338來源與Linuxc8764592保持。固定seed1、5971鍵與200明示遭遇骰100，
雙語11944正常狀態、六人回報與實際v3保存、新程序26狀態重載通過。
每語言82步只差已修正的下一回合索引；其他完整狀態及完整保存保持。
40PNG中28保持、12呈現差分保留，不當自然完整旅程、全24任務或原版整條任務對拍。
同來源Windows與macOS雙架構／universal建置及結構通過，
Wine9雙語772正常／26實際重載狀態、22組完整PNG與Linux相同。
收據路徑與缺四張繁中控制圖的失敗分類保留，修正驗證器後同條件重跑。
遠端private及Issue全文唯讀核對，本機完成證據不由舊Issue狀態反向重開。
平台真機、封包、原版其他分支及受阻規則DRAFT保持既有閘門。
固定工具、輸入SHA、限制、完整收據與重驗入口見[RE-255](20261005-current-quest-regression.md)。

## RE-256：2026-10-06 怪物複數末字

已證實0x2120C／0x21524退word_345E0後覆寫E，0x2A8FD退word_2DF14後覆寫ES，199條bytes逐條核原EXE。原版正常戰敗CYCLOPES與候選完整訊息區零差，前版262差。1744正常狀態僅英文兩個名稱欄改，繁中保持；READY後三檔接線、十九套件、正常保存重載通過。原版其他名稱GUI仍未驗，受阻規則DRAFT及所有父閘門保持。完整定位、來源SHA、工具限制與封存入口見[RE-256](20261005-monster-plural-ending.md)。

## 2026-10-06 RE-257 現行來源有限回歸

沿RE-256正式420e0e47／338來源，雙語11944長任務與26真實v3重載、40PNG與RE-255相同。Windows／macOS雙架構建置與Wine9雙語872正常／26重載、22PNG通過。沒有新增原版oracle或完整parity結論；控制遭遇骰、真機、未驗玩家分支與HD後續閘門保持。輸入與輸出SHA、固定映像、方法、清理與收據入口見[RE-257](20261006-plural-current-regression.md)。

## 2026-10-06 RE-258 正常遭遇整頁與名稱列

原版正常198狀態與既有前綴相同，第197格補原圖；CYCLOPES確認且名稱另起第三列。IDA linear0x2A8BE加7與0x2A8C3回欄8、固定199道bytes及E7／E8來源記錄核實。READY後兩檔有限修正，英文訊息328差異降0；整頁右下滑鼠67差異仍在，繁中與保存v3保持。原版遭遇畫格缺項解除，勝利S結尾與其他分支仍開放。來源、工具、hash、失敗稿與收據見[RE-258](20261006-ambush-name-frame.md)。

## 2026-10-06 RE-259 現行來源回歸

正式1f31007c／338來源保持，11944長任務及26真實保存重載通過；雙語完整trace與RE-257相同，40／40張PNG與RE-257逐byte相同，完整保存只排saved_at。Windows／macOS建置及Wine9雙語872正常／26重載、22PNG通過，沒有新原版oracle或完整parity聲明。方法、控制遭遇、hash、平台限制與清理入口見[RE-259](20261006-ambush-current-regression.md)。

## 2026-10-06 RE-260 主動近戰與受阻戰斧

固定原版、seed2與正常六人首場，198狀態／138事件／23亂數前綴保持；807狀態、十四回合仍戰敗。
控制器列欄首稿拒絕，十一條既有IDA指令直接核原EXE後修正，沒有修改原版或挑選seed。
原版730格Kenneth受阻打暈保留完整戰斧、暫存6及H2；正式733格誤掉落，先有選單分歧再有血量差異。
隔離DRAFT候選雙語1618狀態、605人物位置及頭胸、496規劃列相符；結果訊息零差但完整頁1083差異保持。
正式338來源未改，舊H與完整欄位、勝利頁、新場保存及其餘閘門保持。
來源SHA、工具位址、反例、正常重播與封存入口見[RE-260](20261006-cyclopes-victory-path.md)。

## 2026-10-06 RE-261 怪物v2名稱母體

現行32種／128套裝備、768槽／625非空槽，候選由舊316定位變成475定位。
53舊worn來源移到新版欄位且完整bytes保留；四組候選共212定位，不能稱212件不同新物品。
1132筆／129個顯示名稱的正式Go字寬相符，最長仍80；兩張既有正常畫格與現行字模相容。
本輪無新原版oracle、現行GUI或保存重播；338正式來源保持。
首byte空槽與法術排除順序的兩個工具拒絕稿保存，未改資料或翻譯法術名。
輸入SHA、定位、量測器與限制見[RE-261](20261006-cjk-v2-name-population.md)。

## 2026-10-06 RE-262：受阻訊息的舊地面名稱

[來源與畫格核對](20261006-stale-ground-name.md)證實H由DS:2E32索引DS:9D20的16-byte地面槽。142道IDA9.4指令與原始bytes相符；零長度全零槽輸出24空白，舊第317格並未顯示Short Sword，RE-253追加勘誤。第730格顯示舊Broadsword，Kenneth手持戰斧保持。兩行六列字模零差，錯填Short Sword／Battle Axe反例拒絕。正式338輸入及Linux1f31007c保持，非空舊H呈現與受阻DRAFT仍開放；沒有新增原版執行、GUI、保存或正式接線。

## 2026-10-06 RE-263：舊地面名稱的正常原型與保存

[RE-263](20261006-stale-ground-prototype.md)重核sub_269BA的95道bytes，三檔私有overlay跟隨成功強制掉落的槽號。原型6b5c866e雙語4218狀態，主動戰鬥只有第733步名稱改變；英文原版訊息區597差異降0。605人物位置／頭胸與496選單相符，50PNG完整核對。兩版雙語正常回城保存trace相同，完整v3只排saved_at，四次新程序重載保持。正式338輸入與Linux1f31007c保持；受阻規則DRAFT待既有確認，未外推跨場H、完整記錄或完整UI。

## 2026-10-06 RE-264：正常怪物裝填別名的寫入來源

[RE-264](20261006-monster-reload-alias.md)新增唯讀讀寫觀察，1190狀態、304事件、10544骰序及919張PNG與各自RE-260／RE-244父收據完整相同。各自固定seed2／seed1、正常招募旅行與既有戰鬥控制器保持，沒有重播種、注入、stub或改操作。記錄131個階段點與16193筆寫入，173道IDA載入指令及來源雜湊相符。初次byte核對漏套MZ重定位造成五處遠端呼叫差異，修正驗證器後通過，遊戲輸入保持。42欄位簡稱追加澄清，正式Command／Flag1D與完整別名仍待閉合，沒有正式程式或保存變更。

## 2026-10-06 RE-265：40欄、42筆Command差異與48偏移有限比較

[RE-265](20261006-actor-record-coverage.md)重讀原比較器，RE-264的42欄解釋有誤，追加勘誤且保留原始收據。原37記錄欄加有效倒數、耐力／疲勞為40欄，42筆差異全部Command，Flag1D相符。現行338來源及Linux1f31007c保持；六個正常程序2316狀態，兩版只讀觀察各12組PNG相同。50語意欄位、48記錄偏移與兩個記錄外計數；每語言213seed／1917記錄相符，仍42筆Command差異。+0x2C／+0x31與完整50-byte仍未完成，沒有新原版、保存或正式規則。

## 2026-10-06 RE-266：戰鬥記錄兩格的指令寬度與取址

[RE-266](20261006-actor-record-gaps.md)核對275道來源指令。+0x30三個已查讀寫都是單byte，+0x31不能據此建模成倒數高位元組。23個直接或立即數位移候選沒有證明兩格的Actor讀寫；兩場封存正常首場7389筆記錄均零，不證明保留欄位或跨場清除。正式338來源與Linux1f31007c保持，本輪只作靜態及封存資料核對。射後Command及完整50-byte閘門保持，未改父規格狀態。

## 2026-10-06 RE-267：首名怪物裝填來源正式切片

RE-267：首名怪物來源DS:CDC5已由選定v2的頭部原始記錄+3重生，173道指令、128套資料及三場八筆完整複製核實。先DRAFT原型與保存鏈、READY審查，再更新execution.go及單一回歸檢查；337Go／339輸入，正式Linuxdba813be與原型逐byte相同。十九套件與正式1934正常／保存／重載狀態通過，完整v3只差saved_at，28PNG保持。每語言213seed及1917角色記錄，50語意欄位只餘第二名16筆Command差異，首名26筆歸零。其他別名仍DRAFT，完整50-byte／UI與原完成條件保持；新來源長任務及平台待回歸。入口[RE-267](20261006-monster-first-reload.md)。

## 2026-10-06 RE-268 現行來源有限回歸

339正式來源與Linuxdba813be保持，11944長任務及26真實保存重載通過；完整trace與40PNG與RE-259相同，完整保存只排saved_at。Windows／macOS建置及Wine9雙語772正常／26重載、18PNG通過。沒有新增原版oracle或整體parity聲明，控制遭遇與真機限制保持。入口見[RE-268](20261006-monster-reload-current-regression.md)。

## 2026-10-06 RE-269：裝備池頭部來源生命週期

[RE-269](20261006-monster-second-reload.md)核實DS:D0C5為row6頭部＋3，啟動由0x2B980清零；
actor12選定裝備覆寫，少量後場保留，0x220E9清整筆頭部後成零。
3020道IDA載入bytes、固定dosgolem的32原版複製／跨場與18耐久邊界通過；有界補丁與受控標頭明示。
每語言213seed／1917記錄的50語意欄位零差，第二名16筆Command歸零。
DRAFT原型及保存、READY後正式接線，339Go／341來源、Linux340c8492與原型逐byte相同。
十九套件與1934正式正常／保存／重載、28PNG通過；本節有限CONFORMED，完整v3只差saved_at。
其他別名、原始＋0x2C／＋0x31、完整UI與整場仍未知；新來源長任務／平台待回歸，HD及既有決策保持。

## 2026-10-06 RE-270：現行來源有限回歸

[RE-270](20261006-second-reload-current-regression.md)核現行341來源及Linux340c8492。11944長任務與26真實重載，完整trace、40PNG及完整v3只排saved_at符合RE-268。Windows／macOS雙架構／universal建置及Wine9正常772／重載26、18PNG通過。沒有新增原版整條任務、全24任務或整體parity聲明。明示控制遭遇、真機與既有決策限制保持。

## 2026-10-06 RE-271：住宅門面告示中文原型

前輪RE-270已完成現行來源回歸，本輪改查剩餘圖片英文。路由命中remake收尾及文件職責，沿既有原版修復與全玩家文字繁中的範圍。沒有重問HD解析度、送禮版面或其他既有待選問題。
從TWN5PICS[19]及歷史正常住宅畫格讀出中央KEEP OFF THE GRASS，量測中央及兩側白底；隱藏寬度與重複同句維持強推論。可撤回canvas原型A兩行「請勿／踐踏草坪」、B單行「勿踏草坪」已提出單題待選，DRAFT不進正式路徑。
prepare.py核對165888來源視窗像素、六字1728字模像素；render.cjs在既有Puppeteer映像實際繪製及點擊範圍切換。首輪Chrome查找落在非預設UID的錯誤快取，核實映像內實際路徑後以PUPPETEER_CACHE_DIR修正，同映像乾淨重跑通過。Go映像沒有Pillow，原型以既有PNG讀取工具與原生canvas產生，不安裝套件或另建映像。這些是工具環境問題。
獨立verify.py核對三圖PNG CRC及完整解碼；來源canvas零差，A／B各1986／2036變動像素，全部在三個白底矩形。341份正式來源未改，Linux340c8492、字模、來源PNG、人物保存v3及HD正式素材保持。主代理目視A／B，中央可讀、左右維持裁切；不宣稱新正常玩家路徑、全中文、原版動態對拍或HD完成。
所有執行在Docker、network none、UID/GID1000、有界資源與逾時；瀏覽器finally關閉，--rm移除容器。清單仍18未完成／89完成、14人工；未提交、推送、發布或改Issue。研究入口docs/re/20261006-residence-sign-prototype.md；原型及稽核工作區workplace/cjk-residence-sign-prototype-20261006/，僅本機審閱。收尾核對檔案擁有權、容器與git diff --check。

## 2026-10-06 RE-272：成功反制掃描正常抽樣

[RE-272](20261006-ai-counter-normal.md)以IDA9.4三函式1150道來源指令及新dosgolem正常重播，固定seed1及385鍵。383狀態、5337骰與269PNG符合RE-244全部父欄；新增只讀counter事件。現行341來源雙語39次規劃與11次掃描的40語意欄位零差，掃描入口／出口及規劃入口種子相符；第9、11回合成功選中Moraine、招式／列／目標相符。九組英文掃描與後續攻擊頁只差既有滑鼠67像素，戰場零差。原服務缺檔及AH0E未實作紀錄與父收據相同。沒有撤退／側翼事件，成功撿武器未驗；不結整體AI、原始50-byte、完整UI或整場。正式來源、人物v3、怪物v2與Linux340c8492保持。

## 2026-10-06 RE-273：同格射擊查找與正常側翼入口

[RE-273](20261006-ai-flank-normal.md)固定正常MOVE策略、seed1及原版632狀態／5223骰，首170狀態符合RE-272。第444原版／447重製步的空目標分歧是actorAt被倒地Olear遮住同格Moraine；原版防禦rand100後seed1623322117，舊碼停在3940741866。依SPEC-013已有skip-down契約作DRAFT候選、READY審查後正式單一查找修復並新增回歸，340Go／342來源，Linux03509ac1與候選相同。十九套件及4474正式狀態／180PNG、完整v3只排saved_at通過。每語言461戰鬥狀態與4149記錄的40語意欄／seed零差，33規劃、15掃描、4側翼入口返回相符；四次沒有轉向，側翼GUI不結案。35英文頁9頁其他差異保留，成功撤退／撿武器與整場原始記錄仍未驗。新版長任務／平台需另回歸，未用RE-270舊來源替代。

## 2026-10-06 RE-274：現行來源有限回歸

[RE-274](20261006-missile-current-regression.md)核現行342來源及Linux03509ac1。11944長任務／26真實重載，完整trace、40PNG及完整v3只排saved_at符合RE-270。Windows／macOS雙架構／universal建置及Wine9正常772／重載26狀態、18PNG通過。沒有新增原版整條任務、全24任務或整體parity聲明。明示遭遇控制、真機、成功側翼與既有決策限制保持。

## 2026-10-06 RE-275：可見精靈與目標資訊框

[RE-275](20261006-target-inspection.md)原版339初始倒地格兩框空白，由164道IDA原始指令重核。空格清框、倒地／物品保留前框的差別已證實；按可見精靈選取站立角色。DRAFT、READY、正式驗證後，兩框20495像素零差。342來源／Linuxe7e2ccc0、十九套件及正式3204正常／保存重載、104PNG通過。非滑鼠差異3579降1304，不宣稱完整UI、其他分支GUI或全50-byte通過。

## 2026-10-06 RE-276：共同結算底圖恢復

[RE-276](20261006-result-background.md)由479道IDA載入bytes與MZ relocation核實sub_1103F(0)完整底圖恢復。DRAFT、READY與正式驗證後，原版631一般戰敗結果頁僅差滑鼠67像素，35組英文非滑鼠1304降288。單一共用繪製來源、342輸入／Linux97201bdb、十九套件及正式3204正常保存重載通過；其他結果圖、八頁圓環與完整UI仍未驗。

## 2026-10-06 RE-277：原版最後繪製相位

[RE-277](20261006-marker-phase.md)正常固定seed1、632狀態及所有原版PNG符合RE-273。sub_1CB28最後呼叫引數證實八頁288像素為跨相位比較；不從圖片擬合相位。兩方模型與各自原始框全符，現行共用renderer同相位16倍率框零差。正式342來源／Linux97201bdb保持，沿SPEC-010現代等待近似，不改原始圖片或擴大完整UI聲明。

## 2026-10-06 RE-278：字型保留與繪製完成捕捉

[RE-278](20261006-full-move-ui.md)548道IDA載入bytes、正常唯讀144次標籤helper核實十張字型反例。
原版全632狀態／518PNG保持，另462狀態正常前綴補抓第460張完成畫面，人物狀態與舊圖相同只差捕捉位置與步數。
本場全部464對齊畫格具穩定同相位英文呈現證據，只差既有滑鼠；正式固定相位9993原始差異保留。
READY後修兩份共用UI，SPEC-021有限CONFORMED；原始名稱、位址、bytes與資料庫保持。

## 2026-10-06 RE-279：最新 UI 來源的任務與平台回歸

- 前輪為實際進展：RE-278修正字型，完成464張有限同相位呈現證據與正式保存回歸。
- 載入正常玩家路徑／跨平台試玩路由、文件職責與逆向重製驗證技能；沿現行342來源／340Go與Linuxd43a6385。
- Docker --rm／--init、無網路、UID/GID1000；Go與Wine4GiB、macOS6GiB，2CPU、192程序及外層有界逾時。未改正式來源。
- 沿既定5971鍵、seed1與200明示遭遇骰100，雙語11944長任務及26新程序重載、完整trace與40PNG符合RE-274，完整v3只差saved_at。
- 第69回合取得Ship Wheel，第109回合逃離，六人回報、Treasure Map與保存重載通過。
- Windows AMD64、macOS AMD64／ARM64／universal建置及系統相依／音訊依賴通過；Wine9正常772／重載26狀態與18PNG符合現行Linux，保存未改。
- 全輪八個玩家程序、12768狀態、58PNG。十九套件沿RE-278相同正式來源收據，不重跑；未宣稱自然旅程、全24任務、原版整條任務或真機。
- 入口[RE-279](20261006-move-current-regression.md)。工作區workplace/move-current-regression-20261006/；seal.py與verify.py核對來源、附件、保存、PNG、路由及擁有權。
- 本輪wineprefix-current已核對擁有權後移除。清單render／verify／scan、git diff --check、封存稽核及專案容器終檢見同工作區；不清理其他專案資源。
- HEAD 1384e508f70e8a5d81bc050ea79f66d3f0d38fe6；沒有提交、推送、Issue寫入、版號或公開發行。HD與既有待確認分支保持。

## 2026-10-06 RE-280：正常奔跑與側翼停止條件

- 前輪為進展：RE-279完成現行來源的正常長任務／保存重載、跨平台建置與Wine有限回歸。
- 命中同狀態戰術路由，載入retro-remake-tactical-parity及文件職責；保留342來源／Linuxd43a6385。
- 執行前固定seed1、16回合／1200戰鬥鍵與鄰接奔跑、逆時針偏一格策略，只送正常鍵。原版799狀態、5234骰、十二回合，715.56秒正常返回，未重擲或換seed。
- 正式／唯讀雙語四程序3208狀態、112PNG中立；每語言629點、5661記錄、50語意欄位與seed零差，36規劃／12掃描／3側翼相符。
- 三次沒有轉向。兩次同類阻擋、一次四格正對停止為強推論，沒有guard-return動態鉤子。先前進度訊息把WALK當零的判讀有誤，實際60、RUN61；勘誤保留原始記錄，不重寫舊收據。
- compare-views.py保留exit1：25頁中九頁454非滑鼠差異，最大14×10且全部在戰場，其他區域相同。圓環相位僅是假說，不放寬矩形、不修改PNG、不宣稱成功側翼或完整GUI。
- 全輪五玩家程序4007狀態／797PNG。來源、規則、v2／v3、正式資產與平台不變；十九套件及RE-279回歸沿相同來源，不重跑。
- 下一假說為鄰接時順時針偏一格，預測方向6／35,31空地；須另預登記與原版正常重跑，尚未接受。
- 入口[RE-280](20261006-flank-blocked-normal.md)；工作區workplace/flank-success-normal-20261006/，完整策略、鍵序、原始資料及未通過的畫面比較均保留。
- Docker --rm／--init、無網路、UID/GID1000、4GiB／2CPU／192程序及外層逾時；Xvfb trap清理。封存稽核、render／verify／scan、git差異與容器終檢在同工作區。
- HEAD1384e508f70e8a5d81bc050ea79f66d3f0d38fe6；無提交、推送、Issue寫入、公開發行或新產品決策，成功側翼與其他原完成閘門保持。

## 2026-10-06 RE-281：成功側翼的有限正常案例

- 前輪為進展：RE-280完成三次正常停止案例、50語意欄一致證據與步行60勘誤。
- 路由命中戰術對拍與文件職責；原版控制器預先固定seed1、16回合／1200戰鬥鍵及順時針策略，只送正常鍵，不注入狀態或重擲。
- 原版644狀態／9回合；雙語每語言474點／4266記錄的50語意欄位及seed零差，27規劃／9掃描／1側翼相符，其中1次轉向。9英文頁有1頁／69非滑鼠差異，戰場外0像素。342來源／Linuxd43a6385保持。
- 雙語正式／唯讀四程序完整trace及PNG相同；另兩正式程序同646鍵，側翼後槽6實際出手及下回合四英文頁只差滑鼠，完整trace保持。七完整執行4526狀態／586PNG，另保留一次OOM部分523PNG，合計1109PNG。規則入口／返回與GUI分開判定，未擴大原完成條件。
- 第三回合第369步槽6有一次flee-enter正常候選；沒有原版撤退入口／返回鉤子，不當撤退通過，下一步可用同一策略／seed窄觀察。
- 初次原版Docker事件確認OOM、515秒／第九回合／exit137，保留523部分PNG及原日誌。相同binary／控制器／seed／策略乾淨重跑，只改6GiB及GOMEMLIMIT=4GiB；部分PNG與完整重跑前綴逐byte相同，屬環境失敗。
- 工具初建兩份Python腳本有換行誤植，語法檢查發現後在同映像修正乾淨重跑；屬驗證腳本，不是產品缺陷。
- 正式來源、v2／v3、規則、資產與產品決定保持；十九套件及RE-279長任務／平台沿同來源，不重跑。
- 入口[RE-281](20261006-clockwise-flank-normal.md)；工作區workplace/clockwise-flank-normal-20261006/保存預登記、原始鍵序、方向轉移與未放寬的畫面差分。
- Docker --rm／--init、network none、UID/GID1000、有界記憶體／CPU／程序及外層逾時；Xvfb trap清理，封存／稽核與worklist render／verify／scan、git差異及容器終檢見同工作區。沒有新映像或背景服務。
- HEAD1384e508f70e8a5d81bc050ea79f66d3f0d38fe6；無提交、推送、Issue寫入、發行或新決策，目標進行中。

## 2026-10-06 RE-282：敵人撤退分支的有限正常對拍

- 命中戰術對拍、IDA工具與文件職責路由；沿RE-281固定seed1順時針策略，預先登記420觀察前綴，不另搜尋或重擲。
- 原版正常420狀態前綴／第四回合，4738次自然亂數；雙語每語言251戰鬥點／2259記錄的50語意欄位及seed零差。第三回合槽6撤退分支選方向3、指令39、RUN61、Guard0，實際由35,32移至36,33。七英文整頁五頁除滑鼠零差，另兩頁共75像素差異，戰場外零差。
- 原版新增撤退分支／檢查／共用返回只讀鉤子，正常TestNormalBookEntry 384.58秒PASS。原420列、既有events／counter_events／rolls及全部編號PNG符合父收據；book-final.png停止點不同，不互比。
- 雙語正式版各647狀態、七PNG，完整軌跡與父收據相同；Go唯讀觀察欄只在來源／素材／父收據／trace與events雜湊重新核對後沿用，沒有新觀察器程序。
- 新原版加雙語正式三程序1714狀態／320PNG；七英文頁五頁除滑鼠零差，另22及53像素均在戰場內，原圖與比較exit1保留，相位原因未知，不放寬允許區。
- 原版共用返回的Command／Style／Guard仍0／1／2，決策全域為39／61／0；保留呼叫者寫回時點差異，同輸入完成角色與完整前綴另驗，沒有程式修改。
- 原source340Go／342輸入及Linuxd43a6385、怪物v2／人物v3、資產與產品決定保持；十九套件與RE-279長任務／平台沿同來源，不重建或重測。
- 入口[RE-282](20261006-flee-normal.md)；工作區workplace/flee-normal-20261006/，compare-flee／states／views分開核對，seal.py封存、verify.py獨立唯讀稽核。
- 首次唯讀Docker呼叫因sandbox socket權限失敗，以既有授權Docker主機控制面重跑成功；屬環境，不是產品失敗。原版6GiB、GOMEMLIMIT4GiB、--rm／--init、networknone、UID/GID1000，有界CPU／程序／逾時；Xvfb trap與容器／擁有權終檢見工作區。無新映像或背景服務。
- 工作清單render／verify／scan、git差異及封存／獨立稽核見本輪日誌；沒有關閉其他原完成條件。
- HEAD1384e508f70e8a5d81bc050ea79f66d3f0d38fe6；無提交、推送、Issue寫入、發行或新產品決定，目標進行中。

## 2026-10-06 RE-283：正常RUN的標記捕捉相位

- 上輪RE-282新增正常撤退決策與移動證據，屬進展。本輪命中戰術對拍與文件職責路由，先讀現況及唯一清單。
- 沿同一seed1順時針RUN及420觀察停止線，新增sub_1CB28／caller-return0x114AB只讀引數，沒有寫入、等待替換、途中重設或新策略搜尋。
- 同seed1順時針RUN的420狀態、原有全部欄位與306原版PNG符合RE-282。新增唯讀標記呼叫證實原版315／366／416三頁共144非滑鼠差異全由捕捉相位造成；實際引數決定原版單元，兩側模型及差分位置全符。現行共用呈現器按原版相位的六個英文／繁中倍率框零差。正式342來源／Linuxd43a6385保持，原始跨相位差異及完整UI閘門保留。
- 本輪一個正常原版程序420狀態／306PNG，另一個現行共用呈現fixture產生六PNG，共312PNG。正式雙語畫格與trace只沿來源及完整附件雜湊核對後的父收據，沒有新正式玩家、保存或Go規則觀察程序。
- analyze.py以實際原版引數決定單元，不從像素擬合；原版模型、正式單元5模型及三整頁差分位置全符。錯誤圖集尺寸反例仍拒絕。原始144差異與既有滑鼠允許區保持。
- 342正式來源／340Go、Linuxd43a6385、v2／v3、規則、資產及其他產品決定保持；十九套件及長任務／平台沿同來源RE-278／RE-279，不重建或重測。
- 入口[RE-283](20261006-run-marker-phase.md)，工作區workplace/run-marker-phase-20261006/，外層prepare入口workplace/run-marker-phase-20261006-prepare.py。update-docs、worklist render／verify／scan、封存與獨立唯讀稽核同工作區保存。
- Docker --rm／--init、networknone、UID/GID1000、有界記憶體／CPU／程序／逾時；原版6GiB及GOMEMLIMIT4GiB，Xvfb trap及容器／擁有權終檢見工作區。沒有新映像或背景服務。
- 無提交、推送、Issue寫入、版號、發行或新產品決定；其他戰局與原完成條件保持，目標進行中。

## 2026-10-06 RE-284：主動近戰的有限正常路徑

- 命中remake技能、玩家機制稽核與文件職責路由，先核目前狀態及唯一清單，保留既有工作樹。
- 使用者手繪方向回覆與已有效decision.json一致；HD封存唯讀驗41附件／7PNG／1154外部輸入通過，未重問既有解析度問題。
- 固定seed1由正常六人招募、世界旅行進場，主動近戰602狀態／9回合／5144自然亂數，戰敗，保留結果。前170原有欄位符合RE-283。物品分支：0x269ba：7；完整16-byte怪物撿入記錄核實0筆。現行雙語各431戰鬥點／3879記錄，比對50語意欄位各保留878差異。首個物品分歧在554步，Kenneth受阻後正式版掉下戰斧、原版保留，重現RE-254／RE-260既有閘門。英文23頁中14頁除滑鼠相同，其他原始差分保留。正式342來源／Linuxd43a6385、v2／v3保持；未新增保存或正式修正。
- 新程序為原版一次、正式及唯讀觀察英中各一次，共3018狀態／587PNG；完整中立性通過，原始差異保留。沒有新保存流程或產品測試重跑。
- 入口[RE-284](20261006-active-ai-normal.md)；工作區workplace/active-ai-normal-20261006/。腳本與固定來源、按鍵映射、raw記錄、比對、封存及稽核同工作區保存。
- Docker --rm／--init、network none、UID/GID1000，記憶體／CPU／程序及外層逾時有界；原版6GiB／GOMEMLIMIT4GiB。Xvfb trap、容器與擁有權終檢由本輪收據記錄。
- 正式342來源／340Go、Linuxd43a6385、v2／v3保持。工作清單render／verify／scan及封存／獨立唯讀稽核見本輪日誌。
- 無提交、推送、Issue寫入、版號或發行；目標仍進行中，既有產品決策與完成條件保持。


## 2026-10-06 RE-285 正常重載子頁

RE-285正常重載法術與任務子頁：有效原版19狀態、雙語正式／唯讀觀察296狀態。Olear法術N兩次英文整頁除滑鼠零差；雙語兩次法術與六人任務共16次開頁，52行抬頭及肖像名牌保持，完整隊員資料除Speaker不變。任務頁六人均顯示已回報第6號徽章，但沒有本輪原版任務oracle。正式342來源／Linuxd43a6385、怪物v2／保存v3保持。

入口：[RE-285](20261006-sheet-subpages.md)。首次原版控制器及wrapper失敗保留，修正後同輸入重跑。未改正式程式、存檔、素材、版號或遠端。Docker有界、network none、UID1000，原版研究輸入唯讀；清理與擁有權由封存稽核。


## 2026-10-06 RE-286 最長世界提示

RE-286從RE-279實際v3保存正常重載、旅行至Htown、向Tulliana問map接第18號任務，再走到37,55。現行雙語正式／唯讀觀察各745狀態，共2980狀態；完整trace、抽樣PNG及文字log中立，來源保存未改。67段世界提示全母體最長quest.18為848像素，繁中換成544／304兩行與80像素問句；603×294完整提示框字模零差，缺墨點與543像素窄框反例拒絕。沿既定200個明示遭遇控制骰100，途中沒有戰鬥；不是原版任務oracle、自然完整旅程或任務完成驗收。正式342來源／Linuxd43a6385、怪物v2／保存v3保持。

入口：[RE-286](20261006-world-prompt-longest.md)。控制器錯用flow重載、圖號語意及鏡頭邊界錯誤保留，修正後四程序乾淨重播。未改正式程式、保存、版號或遠端；Docker與擁有權由封存及唯讀稽核核實。

RE-286追加勘誤：首次封存實際只有12張PNG，抓圖腳本誤用稀疏導航紀錄的列表索引。
原收據與2312份附件已核對並保留於同工作區attempt-v1/，不作現行驗收。
重播保持744鍵、初始保存、種子及終點，新增299步未接／300步接第18號任務的核對，抓圖改為0、300、303、744。研究正文記錄原因與新收據入口。

## 2026-10-06 RE-287 有限任務前綴結果

RE-287正常六人與原始任務旗標進入第5號任務：原版883狀態／10回合／2270自然亂數，750戰鬥鍵有界停止，仍在戰鬥。第441／825格的怪物11／8完整16-byte手持搬至地面1／2槽並清空，拾取轉移0筆。雙語正式／唯讀觀測各885狀態，共3540狀態／20PNG，完整中立。兩側首次規劃seed已不同；每語言753戰鬥點／13554記錄的50語意欄保留69991差異，另5018物品差異，不當作獨立AI缺陷。原版任務入口100個六面骰及367位置骰已記錄，正式入口地形與戰鬥分別播種，完整接續仍未驗。正式342來源／Linuxd43a6385、怪物v2／人物v3保持。

入口：[RE-287](20261006-monster-pickup-normal.md)。首跑逾時及兩份錯誤分析／準備稿保留，重播882列及797PNG與首次戰場資料相同；原完成條件保持。容器、擁有權、輸入雜湊與清理由工作區收據及獨立稽核核實。未改正式程式、存檔、素材、版號或遠端。

正式第462步起停在逃離問句，原版按鍵前綴沒有對應回答，其後423個狀態沒有推進。753個戰鬥觀察點不是753個可比同狀態點；差異只保留診斷。跨語軌跡僅423筆exec_text不同，為英文與繁中逃離問句，其他欄位保持。

封存首稿誤要求英中exec_text逐字相同，保留seal-v1-rejected.py及seal-failure.json；修正僅區分已確認的翻譯問句，不改遊戲與原版比較。

## 2026-10-06 RE-288 任務亂數接續原型

RE-288隔離任務亂數候選：首次4096格地形、seed162767633、十八角色900項語意及十二完整手持零差。雙語候選／唯讀副本3540狀態與44PNG中立。每語言753戰鬥擷取點、13554角色記錄，751seed相同，九列保留134項語意差異；完整怪物手持與地面占用座標零差。英文10次畫格比較對應8步，保留175非滑鼠像素，成因未證實。RE-287兩名掉物怪物其後442／58點均倒地，拾取資格案例未取得。正式342來源／Linuxd43a6385、怪物v2／人物v3保持；候選DRAFT待契約確認及READY，不宣稱整場、保存、完整UI或目標完成。

沿RE-287固定原版收據，未新增原版程序或重設種子。四個新正常回放各885狀態／11PNG，884鍵相同。單檔overlay候選、首次地形欄列轉換沿既有證據，沒有正式接線。全部來源與父收據雜湊、文件／worklist完成條件、UID/GID及容器清理由工作區seal.py／verify.py核對；離線比較頁直接引用原有擷取。未提交、推送、寫Issue、改版號或發行。

離線頁首稿的/out父路徑錯誤保留，修正只改驗證來源路徑。不是產品缺陷。
worklist render／verify／scan通過，18未完成／89完成保持。

## 2026-10-06 RE-289 任務圓環相位補證

RE-289沿同場RE-287封存圓環引數，10次英文比較的175個非滑鼠差異逐點等於相位模型差分。六個獨立案例的現行英文／繁中共十二倍率框零差，原始跨相位差異保持。沒有新原版或正常玩家程序、保存、正式來源或版號變動；九個語意差分列、共用亂數DRAFT及原完成條件保持。

準備腳本先核RE-288父收據103附件與3103外部輸入，預先登記六獨立呈現案例及七次非零比較。沿用測試首稿漏移動子列4，來源TargetMarker已明列該層；保留拒絕稿與分析原因，修正只記真實操作層。原版框、候選框、兩模型及全頁差分位置相符，未改圖片或滑鼠區。共用renderer測試及相位等待／反向、壞圖集反例通過。資料僅本機，原始差分與未完成閘門保持。全部容器--rm／--init、network none、UID/GID1000；Xvfb有trap，清理與獨立稽核見同工作區。沒有提交、推送、Issue寫入或發行。

## 2026-10-06 RE-290 移動可見性與確認前戰場

RE-290依固定原版702道指令及正常第六回合入視野反例，修正成功移動以目的地判斷訊息，
並按起點可見性保存確認前戰場。組合隔離候選的雙語753點／13554角色記錄，
五十語意欄與seed零差；原九列134項差異解除，十二張移動等待整頁除滑鼠零差。
二十六次整頁比較保留262個圓環相位像素，實際原版引數與模型逐點相符。
正式只接三份既有來源，任務亂數仍DRAFT，怪物v2／人物v3保持。
Linux991046ab與只含移動修正的候選逐byte相同；十九套件及正式雙語3204正常／保存／新程序重載
狀態、56PNG通過，完整trace與抽樣整圖保持，完整v3只差saved_at。
新版長任務／平台未重跑；成功怪物拾取、完整原始記錄、整場、完整UI、HD及發行仍開放。

[來源與重生](20261006-move-message-visibility.md)。固定解包EXE SHA-256 01f6f9a95c4adf8e9da59fa83bae57aa282e5576767b41bfc2f23302aeb9d1d2，IDA Pro9.4線性載入基底0x10000、DGROUP0x2DED0；702道原始位元組相符。原始名稱與運算元保持，九個語意以已證實等級附加至位址索引。兩版畫面反例及工具失敗保留，未用相位解釋語意差分。

## 2026-10-06 RE-291：移動可見性修正後的長任務與平台回歸

- 接手查AGENTS、WORKLIST、CONTEXT、dirty tree與唯一狀態表。路由命中正常試玩、文件職責與remake驗證，讀試玩入口及verification-and-handoff。兩語言同類失敗後回查路由，沒有改產品。
- 沿現行342來源／340Go及Linux991046ab。RE-279的164及RE-290的838封存附件全部雜湊相符；不把歷史外部現行文件當未變來源。
- 原5971鍵雙語退出2。正常4781鍵前綴定位第864步恢復怪物移動訊息，等待鍵不足造成後續規劃錯位。原失敗完整輸出保存，不當產品新缺陷。
- 隔離副本僅改cmd/kol/main.go普通鍵產生器：110段Prompt10確認，32段長度改變、淨加16鍵為5987。所有其他正常動作、seed1及200明示遭遇骰100保持；110段末完整戰鬥欄除exec_text／一次性walls相符，完整v3只差saved_at。生成器不是正式GUI證據。
- 未修改正式版重跑雙語11976任務與26新程序重載。第4789步／69回合取得Ship Wheel，第109回合逃離，5599步回世界，六人回報與Treasure Map完整保存通過。每語言5001映射非訊息狀態零差，步號及name截圖metadata改按已登記映射比較；正式跨語言非顯示欄全部相符。
- 40PNG中38相同。兩張逃離頁有英文13066／繁中117814像素差，全在戰場視圖；問句及其他面板零差。目視可讀無裁切。與RE-290鏡頭保存修正的關係標強推論，未取得本頁原版oracle，不關閉完整UI gate。
- 同來源Windows AMD64、macOS AMD64／ARM64／universal與最低11.0相依檢查通過。Wine9正常772／重載26狀態、18PNG完整符合現行Linux，保存未改。十九套件沿RE-290相同來源收據，不重跑。
- 全輪八驗收程序12800狀態、58PNG；另保存兩失敗程序、正常診斷4782狀態與生成器最末1狀態，總82PNG。失敗程序無完整trace，不推測其狀態數。
- Docker --rm、無網路、UID/GID1000、有界逾時；正式重跑3GiB／3CPU、建置3GiB／2CPU、Wine2GiB／2CPU，256程序上限；Xvfb／Wine有trap。沿既有三個鎖版映像，沒有重建或清理其他專案資源。
- 本輪專用Wine前綴核對擁有權後移除，封存與唯讀重驗、工作清單render／verify／scan、git diff --check與容器終檢見工作區。來源保持、怪物v2／人物v3保持，RE-288任務亂數仍DRAFT。
- 入口[RE-291](20261006-visibility-current-regression.md)及workplace/visibility-current-regression-20261006/prepare.py。同輪掛入逆向索引；CONTEXT只更新唯一目前狀態表，工作清單只補三既有項目內文，狀態／驗證條件未變。
- HEAD1384e508f70e8a5d81bc050ea79f66d3f0d38fe6；沒有提交、推送、Issue寫入、版號、封包或發行。HD手繪媒材已選，解析度與介面及其他既有問題仍待回覆，目標未完成。

## 2026-10-06 RE-292：正常低位攻擊與怪物拾取資格

- 開工沿唯一狀態表與未完成清單，命中 remake 驗證與文件職責路由，使用 reverse-engineer-retro-game-remake；收尾回查 knowledge-router，載入 references/verification-and-handoff.md。原始資料與專案來源唯讀，保留既有 dirty tree。
- 前案 RE-287 兩名掉物怪物均倒地。核對 SPEC-010 選項表與部位表後，登記同任務5、六人正常招募、seed1，僅武器圖示44與體型圖示66優先，得到選項4。上限仍750正常戰鬥鍵／40回合。未換種子、注入狀態或修改正式程式。
- parent 1771 封存附件、75 原始輸入與現行342份來源於準備時逐檔核對。所有工作在既有 Go1.26.7／Ebitengine2.9.9 映像，Docker --rm、無網路、UID/GID1000、明確輸出與逾時。
- 首次合併建置／執行容器3GiB／2CPU／256程序，外層1260秒，Go測試1200秒。tool session45014返回137；無完整終態，保留850 checkpoint、最後log850及772 PNG，退出原因未知。Docker歷史event查詢無可確認原因，不稱為產品問題。
- predeclared-v2.json 保留首次附件與執行檔雜湊。第二容器4GiB／2CPU／256程序，GOMEMLIMIT=1GiB，只執行原 run-original.sh；外層1260秒／Go1200秒不變。退出0，cgroup oom／oom_kill為0；完整前850狀態、既有事件與772 PNG逐byte核對。
- 原版883狀態／10回合／2264自然亂數，750戰鬥鍵有界停止。完整16-byte掉物1筆，站立怪物掉物0筆、怪物成功拾取0筆。站立空手怪物0點；正常選項4已證實，部位變化0筆。母體地形及首次戰鬥符合RE-287，前375正常狀態相同。原始結果保留，不延長同場補證據。
- 原版未取得完整怪物拾取案例時，不能升為整場AI或保存對拍。共用任務亂數、受阻擊退與體型子選單各自閘門保持，沒有正式 remake 重播或新保存程序。
- 監看腳本的 null 列表與舊收據欄位名稱讀取曾失敗，已依實際 schema 修正。這些是腳本問題，與原版程序退出137分開記錄。
- combat.md 及 docs/re/README.md 改正過期「AI／法術／戰利品未接、標題音訊待人耳、編輯器待實作、RE-227保存待重生」現況。歷史RE不重寫，索引與現行來源／既有收據互相連結。新增RE-292同輪掛入索引，CONTEXT只更新唯一狀態表，兩個既有工作項只追加內文。
- 正式342來源／340Go與Linux991046ab保持，人物v3／怪物v2保持。文件／原版觀察不重跑未變十九套件、平台與長任務；RE-291為最新來源回歸。工作清單render／verify／scan、git diff --check、獨立audit與Docker／擁有權清理結果隨工作區保存。
- 入口[RE-292](20261006-monster-pickup-low-strike.md)及workplace/monster-pickup-low-strike-20261006-prepare.py。HEAD1384e508f70e8a5d81bc050ea79f66d3f0d38fe6，沒有提交／推送／Issue寫入／版號／封包／發行；HD手繪方向已確認，解析度與介面及原未決問題保持，目標未完成。

- RE-292收尾補充：worklist render 首次只開放 WORKLIST.md 寫入，CONTEXT.md 統計區塊因唯讀掛載退出1；保留 worklist-render-failed.log。確認 render 會同步兩檔後，明確開放這兩個既有檔案，沿同映像／同命令乾淨重跑退出0。verify 維持18未完成／89完成／14人工，scan 1949行全部認領；不當作產品缺陷。
- 已目視原版384／846／882三頁；只記錄原版讀取與有界結果，不宣稱 remake 整頁對拍。正式342來源、Linux SHA、原750鍵與seed1保持。新案未讓怪物空手，不延長同場；下一閘門回到已待確認的共用任務亂數與既有決策，HD解析度／介面沿原問題。


## RE-134金屬錠來源範圍勘誤

2026-10-28。舊紀錄的「唯一Ingot是Copper」及「任務物品沒有bit5」不能沿用為全域結論。
已從Knights-of-legend.zip重新抽取七城102門，ZIP SHA-256為2b455e3c13ec7ecb727c918eefbe261fe741a460285bdd0e638a6aeb6ec49f46。
現有town-buildings.json SHA-256為d6d86b36008224435e31de93404269232a01416211c6e29e1295880c4c92008f，重抽的towns內容完全相同。
工具為tools/extract_town_buildings.py，SHA-256為4ed63fd3d81b32319b779ad140b9e705b8a6fa6ef92f7cbb85174cb610a85ca1；Python 3.11.2、kol-package:1.26.7-ebiten2.9.9-20261011-r1，UID/GID1000、無網路。

已證實：城5門9商品Copper Ingot的16-byte記錄+0x0F為0；城6門5的Magic Ingot與城7門14的Black Ingot任務獎勵均為0x20。後兩件位於解壓建築payload+0x2F0，這是資料內位移，非IDA位址。
新證據足以否定舊「三母體沒有任何可符合bit5的錠」資料盤點；耐久子常式的局部實驗保持，不把它外推為所有物品來源已窮盡。

原版正常取得這兩件、通過鍛造入口及完整成品流程仍為未知。本輪沒有原版執行、IDA新交叉參照或同狀態oracle；不據此改原版規則。保留RE-134原始sub_11A93與IDA linear 0x133CA的定位，未重新證實該控制流。
現行StartTrain未接武器鍛造為程式事實，只修過度推論的註解。後續擴充由[工作計畫](../../WORKLIST.md#競技場材料與鐵匠的第一步選擇)先確認。
完整記錄、來源雜湊、重抽命令與限制見[資料核對](../verification/english-support-20261027/arena-smith-inventory.json)，本機重抽資料沿[保存入口](../verification/retained-evidence.md)還原english-closeout-20261028。

## 2026-12-06 RE-096 戰利品交換等待

已證實。IDA Pro 9.4 使用 `KOLTOWN-unpacked.EXE`，SHA-256 為
`01f6f9a95c4adf8e9da59fa83bae57aa282e5576767b41bfc2f23302aeb9d1d2`。
下列位址均為 IDA linear。手持格首位元組為零時，`0x28EB4` 跳到 `0x28EDD`。
非零則由 `0x28EC4` 呼叫 `sub_1A8FD` 讀記錄 `0x183`，`0x28ECC` 送出文字，
`0x28ED5` 呼叫 `sub_1B100(5)` 等鍵。返回後才在 `0x28EEB..0x28F4C` 交換
十六個位元組，由 `0x28F4F` 跳回清單開頭。重製版修正以這段控制流為依據。
[本機證據](../verification/local/issue-6-44-spoils-swap-20261206/receipt.json)
