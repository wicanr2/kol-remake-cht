# 《武士傳說》重製目前狀態

更新日期：2026-12-15。

| 項目 | 目前狀態與入口 |
|---|---|
| 目前工作 | #34、#40 的 320×200 英文戰鬥長姓名採 B。長名依原字距分兩行，正式版與核准圖相符，兩組滿 16 字姓名走到第四回合。其他欄位續驗。[長姓名定版](docs/verification/local/issue-34-40-20261202/legacy-battle-name-final-20261203/receipt.json) [長姓名比較](docs/verification/local/issue-34-40-20261202/legacy-battle-name-review-20261203/review.png) [戰報與長姓名](docs/verification/local/issue-34-40-20261202/battle-reading-20261203/receipt.json) [清單箭頭](docs/verification/local/issue-34-40-20261202/list-arrows-20261203/receipt.json) [坐騎名牌](docs/verification/local/issue-34-40-20261202/steed-nameplate/receipt.json) [法術編輯器](docs/verification/local/issue-34-40-20261202/spell-editor-columns/receipt.json) [物品小圖](docs/verification/local/issue-34-40-20261202/item-detail-layout/final-a/receipt.json) [鐵匠](docs/verification/local/issue-34-40-20261202/forge-localization/receipt.json) [跨年日期](docs/verification/local/issue-34-40-20261202/calendar/receipt.json) [法術清單](docs/verification/local/issue-34-40-20261202/spell-list/receipt.json) [名牌與版面](docs/verification/local/issue-34-40-20261202/layout-and-nameplate-receipt.json) |
| 首頁截圖 | 以目前 Linux 開發版重拍。繁中首頁展示 35 張圖，含雙語 HD 總覽、英文原貌旅店對話及英文 HD 戰鬥輔助選單。英文首頁同步更新。清冊保存 42 張 PNG 與擷取紀錄。[現行清冊](docs/screenshots/current-manifest.json) [歷史圖索引](docs/screenshots/README.md#歷史比較與驗收) |
| 角色資料頁 | #34、#40 修正 HD 在 80% 與 90% 字級時的姓名置中和右欄對齊。原貌及 HD 的繁中、英文各驗四種字級，確認長姓名、金冠和冒險點數顯示完整，切換時保留角色資料。[真窗收據](docs/verification/local/issue-34-40-sheet-alignment-20261207/receipt.json) |
| 移動率語系 | #34、#40 的英文角色資料頁顯示 `U (20)` 和 `G (6)`。Linux 原貌及 HD 的步行、騎乘和 F2 往返通過。繁中與 320×200 英文參考畫面逐像素相同。[真窗收據](docs/verification/local/issue-34-40-movement-locale-20261208/receipt.json) |
| 戰鬥裝備窗 | #34、#40 的姓名、欄名、物品與彈藥已有安全矩形，八種中英字型量測通過。Linux 原貌和 HD 驗證 16 字姓名、弓手彈藥及 F2 即時往返。[真窗收據](docs/verification/local/issue-34-40-equipment-20261208/receipt.json) |
| 物品小框 | #34、#40 修正 HD 小框縮字後的重量靠右。F2 會同步更新選中物品的欄名。原貌與 HD 的中英文清單、明細及四種字級完成真窗抽驗。[真窗收據](docs/verification/local/issue-34-40-item-mark-20261207/receipt.json) |
| 100% 字級標點換行 | #34、#40 修正戰報與野外提示的共用換行。第 7、8、16 號任務不再以標點起行。第 8 號任務原貌及 HD 真窗、即時改英文與原狀態相符，9,748 項靜態檢查通過。[本機收據](docs/verification/local/issue-34-40-20261205/receipt.json) |
| 野外時段與地形 | #34、#40 修正 HD 縮字時的置中偏差。KOLDATA 14 筆野外標籤均納入量測，八款字型及雙語原貌、HD 真窗通過。[收據](docs/verification/local/issue-34-40-world-labels-20261208/receipt.json) |
| 野外提示續驗 | 英文重排保留原文標點，繁中縮放避免字尾標點落在行首。Linux 原貌及 HD 抽驗第 8、18 號任務。[本機收據](docs/verification/local/issue-34-40-20261202/world-prompt-20261203/receipt.json) |
| 城鎮進門敘述 | 修正三段繁中換行。102 個入口的 9,792 組現代版面量測通過；兩個最長入口在 Linux 原貌、HD 真窗及即時切語言通過。依原版解碼器 24 字元上限修正英文；320×200 的五處越框均已消除，原版同狀態畫格待驗。[解碼與回歸收據](docs/verification/local/issue-34-40-20261202/town-original-limit-20261203/receipt.json)[本機收據](docs/verification/local/issue-34-40-20261202/town-entry-wrap-20261203/receipt.json) |
| 戰利品收件姓名 | 320×200 英文收件頁採 A。16 字姓名完整顯示，右框加寬 11 像素，滑鼠命中範圍同步延伸。兩張正式畫面與核准圖逐像素一致，短姓名及其餘中英文場景通過回歸。[定版收據](docs/verification/local/issue-34-40-20261202/spoils-recipient-final-20261203/receipt.json) |
| 結局字幕 | 使用受控存檔從戰鬥進入七段結局。Linux 原貌與 HD 逐段以工具列切換雙語，字幕與狀態通過。八種語言字型組合共量測 1,038 行，真窗 52 張。[本機驗收收據](docs/verification/local/issue-34-40-20261202/ending-text-20261203/receipt.json) |
| macOS 離線建置路徑 | #7、#37 的建置與驗證支援專案外絕對路徑。新版映像以既有 Go 模組補齊音訊依賴。兩種路徑的通用執行檔逐位元組一致，Linux／Wine 雙語目錄通過。Windows／macOS 原生待驗。[本機收據](docs/verification/local/issue-7-37-macos-output-20261208/receipt.json) |
| 跨平台建置重生 | #37 兩輪獨立來源及快取重建，Linux、Windows、macOS 兩架構及通用檔逐位元組一致。發行指令固定模組模式並停用自動 Git 中繼資料。Linux 或 Wine 的雙語真窗可開啟目錄並正常退出。Windows／macOS 原生待驗。[本機收據](docs/verification/local/issue-37-20261205/receipt.json) |
| 三平台封包清冊 | #7、#37 補齊每種畫風的三平台封包檢查，拒絕漏包、重複包、未登記檔案及過期驗收。現行執行檔與精簡資源組裝六包，十個反例通過。Linux 免 FUSE 啟動與 Wine 英文目錄通過，macOS 雙架構結構通過。[本機收據](docs/verification/local/issue-7-37-package-matrix-20261207/receipt.json) |
| macOS 封包圖示 | #37 修正四個打包入口將 PNG 寫成 `.icns` 的問題。兩種主題的隔離驗證均可解碼為 ICNS，圖示像素相符。結構驗證會拒絕偽裝及截斷檔案。Finder 顯示與原生啟動待驗。[本機收據](docs/verification/local/issue-37-macos-icon-20261206/receipt.json) |
| macOS 封包啟動資料 | #7、#37 的完整版與引擎包共用應用程式路徑、執行權限、套件類型、最低版本及圖示檢查。用既有通用執行檔驗證兩種畫風共四個精簡包，拒絕四種重新計算清冊的錯誤封包。V2.0 兩個 macOS 包的 `kol.icns` 為 ICNS 格式；已刪除的 v1.0.7 曾以 PNG 填入。原生啟動待驗。[本機收據](docs/verification/local/issue-37-macos-launch-20261207/receipt.json) |
| macOS 執行檔部署目標 | #37 的獨立結構檢查與完整版收尾都要求 Intel、Apple Silicon 切片的部署目標為 macOS 11.0。當時 v1.0.7 ZIP 內的執行檔與候選的兩份載入指令紀錄通過，V2.0 六包收尾兩架構亦為 11.0。兩個架構各自拒絕 12.0 測試切片。[本機收據](docs/verification/local/issue-37-macos-minimum-20261208/receipt.json) |
| 封包存讀檔 | #37、#42 修正從外部目錄啟動時的相對存讀檔路徑。Wine 的 Windows 候選可用含中文與空格的路徑存讀檔，預設存檔及英文工具列偏好可在新程序載入。Linux AppImage 的兩種路徑畫面相同，macOS 雙架構交叉建置通過。Windows 與 macOS 原生執行待驗。[本機收據](docs/verification/local/issue-42-wine-paths-20261205/receipt.json) |
| 封包診斷輸出 | #37、#42 修正外部工作目錄啟動時的相對截圖、文字紀錄、軌跡與版面輸出。Wine、Linux 直接啟動及唯讀 AppRun 均把輸出留在呼叫端。畫格與絕對路徑對照相同。[本機收據](docs/verification/local/issue-42-relative-output-20261206/receipt.json) |
| 平台與戰後保存 | #37 三平台候選重建，Linux 與 Wine 雙語啟動畫面一致，Windows／macOS 原生啟動待驗。#44、#47 的受控勝利經 219 次實際按鍵，完成戰利品、返城住宿及新程序重載。已核對物品記錄、任務與世界時間。戰鬥中途續玩另見下列 #47。[本機驗收收據](docs/verification/local/issue-37-44-47-20261203/receipt.json) |
| 原版戰敗與撤退對拍 | #6、#44 重播 dosgolem 封存的原版正常路徑，種子 2，經六人招募、CYCLOPS 戰敗、返城途中撤退到回城住宿。英文與繁中各走 636 個等效按鍵，野外 400 列、戰鬥站位 2152 筆、100 次戰鬥訊息與提示及住宿存檔 186 欄都與原版相同。頭胸值的 332 筆差異是已登記的廢肢表示法。城鎮階段只核對存檔終態。[本機收據](docs/verification/local/issue-44-natural-save-20261209/receipt.json) |
| 戰鬥中途續玩 | #47 F5 或 F8 在每輪第一位可規劃隊員的主指令列保存。獨立續玩檔保留世界時間、亂數、任務／伏擊返回資料及競技場賭注。[Linux 雙語真窗收據](docs/verification/local/issue-47-round-save-20261206/receipt.json) [分層與冷重載回歸](docs/verification/local/issue-47-round-save-20261206/layers-20261207.json) 本輪覆驗及 GitHub 結案完成。[覆驗收據](docs/verification/local/issue-47-106-closeout-20261208/receipt.json) |
| 戰鬥加速 | #5 的重複射擊、未接敵快轉及選敵圓環速度均已本機驗收。F8 選敵圓環可選 1×、1.5×、2×，預設 1×，跨重啟保留。Linux 英文原貌及繁中 HD 真窗驗證鍵鼠、畫格與亂數等價。遠端 Issue 仍開放。[本機收據](docs/verification/local/issue-5-battle-marker-speed-20261208/receipt.json) |
| 快轉與 F5 續玩 | #5、#47 在 Linux 原貌英文與繁中 HD 驗證第一、二輪續玩停在規劃。執行中按 F5 會停止快轉並保留原存檔。手動繼續後的下一輪存檔與不中斷遊玩一致，僅時間戳有差異。[本機收據](docs/verification/local/issue-5-47-fast-resume-20261207/receipt.json) |
| 原版滑鼠操作 | #106 三項照原版。Linux 原貌及 HD 的中英文四組真窗均驗到點地圖走一步、右鍵送空白鍵、圖示先移白框再確認。[本機收據](docs/verification/local/battle-decisions-20261206/mouse-receipt.json) 現行版本覆驗四組真窗，GitHub 已結案。[覆驗收據](docs/verification/local/issue-47-106-closeout-20261208/mouse/receipt.json) |
| 放大字級斷行 | #34、#40 修正繁中對話在調整字級後拆開夾用的英數單字。以受控旅店文字核對原貌與 HD 的 150% 斷行、F2 英文原文及 F3 字型切換。9,748 項靜態安全區檢查通過。[本機收據](docs/verification/local/issue-34-40-reading-20261205/receipt.json) |
| 戰鬥遭遇字級 | #34、#40 的戰鬥遭遇改用 F4 依字寬重排。Linux 原貌與 HD 的雙語真窗均驗 80%、100%、150% 及 F2 往返。100% 遊戲畫面逐像素相同，其他字級的改動限於遭遇文字框。[本機收據](docs/verification/local/issue-34-40-encounter-reading-20261207/receipt.json) |
| 全畫面通知 | #34、#40 依實際字寬與 F4 字級重排，原貌與 HD 真窗驗證 80%、100%、150% 及中英文切換。[本機收據](docs/verification/local/issue-34-40-notice-20261207/receipt.json) |
| 商店清單及確認框 | #34、#40 的 503 筆商品名稱在八種中英字型組合均未越框。商品小圖已移入確認框，Linux 原貌及 HD 雙語畫面通過。[本機收據](docs/verification/local/issue-34-40-stock-20261207/receipt.json) |
| 工具列快捷鍵說明 | #5、#34、#40 修正 F1 雙語說明，寫明重啟會重設臨時戰鬥輔助，並保留重複射擊設定。說明與提示用實際繪製字型量寬。[本機收據](docs/verification/local/issue-5-toolbar-help-20261206/receipt.json) |
| Linux AppImage 重建 | #7 的本機入口改用與三平台完整版相同的素材清單、啟動器和雙語說明。同來源建置的 AppImage 逐位元組一致。從含中文與空白的外部目錄啟動，繁中及英文均進入目錄並正常退出。主機 FUSE 待驗。[本機收據](docs/verification/local/issue-7-linux-appimage-20261208/receipt.json) |
| Linux 封包與資產清冊 | #7 的 v.1.0.7 兩個 AppImage 雜湊通過，原貌中英文及 HD 繁中解包啟動通過。Docker 拒絕 FUSE 掛載。#22 的原版 ZIP 75 個檔案與 30 組 EGA 邏輯 archive 均重驗；CGA／Hercules 為已定案的後續選項。[本機收據](docs/verification/local/issue-7-22-20261204/receipt.json) |
| 英文工具列與 HD 通知 | #7 的 F11 區分版本缺少 HD 素材與素材載入失敗。F2 即時換語言會保留提示和當前進度。完整 HD 往返原貌、正常建角與住宿重載通過。[本機收據](docs/verification/local/issue-7-f11-notices-20261205/receipt.json) |
| 新版完整版製包 | #7 的三平台完整版組裝器納入校正後的城鎮資料、兩套物品小圖與英文字型授權。兩個 Linux 開發候選從外部目錄開啟英文物品頁，HD 候選也核對語系切換。主機 FUSE 與其他平台原生執行仍待驗。[本機收據](docs/verification/local/issue-7-package-content-20261205/receipt.json) |
| 完整版雙語啟動說明 | #7 的原貌與 HD 各三平台封包會生成 `README.txt` 與 `README.en.txt`。兩份涵蓋該平台的啟動方式、存檔位置、F2 切語言、F11 美術切換及輔助偏好。macOS 的兩份說明均放在 ZIP 外層與 `.app` 內。[本機收據](docs/verification/local/issue-7-bilingual-readmes-20261206/receipt.json) |
| 舊存檔物品匯入 | #47 修正 v1 匯入把物品換回初始名冊。手持、背包、穿戴、耐久和空格依舊檔還原，未保存欄位沿用名冊。原始檔保留，v3 重載的原貌與 HD 中英文物品頁通過。[本機收據](docs/verification/local/issue-47-v1-import-20261205/receipt.json) |
| 舊存檔續玩 | #47 重開 v1 時會續讀同來源的 v3，保留住宿後的金冠及位置。早期匯入檔的日期也能保留。有其他檔案占用目的地時停止匯入。[本機收據](docs/verification/local/issue-47-repeat-import-20261206/receipt.json) |
| 跨年與存檔失敗重試 | #47 受控年末戰鬥後紮營跨年，返城途中正常再推進一天。住宿寫檔失敗兩人均未扣款，重試後各扣 60 金一次。重開保留西元 1101 年 1 月 2 日、任務物品與隊伍。縮短英文錯誤訊息，原貌及 HD 的中英提示通過。[本機收據](docs/verification/local/issue-47-20261205/receipt.json) |
| 連續勝利結算 | #6、#44 的 Linux 真窗在同一程序完成兩場受控戰鬥。每人分別收到 107、112 金冠及各 2 點冒險點數。第二場以 F5 冷重載後，住宿存檔除時間戳外一致，兩件任務物品均保留。[雙場真窗收據](docs/verification/local/issue-6-44-47-two-victories-20261207/receipt.json) [隨機掉落與索引](docs/verification/local/issue-6-44-consecutive-victories-20261207/live-receipt.json) |
| 戰敗與裝備保存 | #6、#44、#47 在 Linux 原貌第二輪按 F5。連續遊玩與冷重載均於第十輪敗北，兩人的金冠均歸零，共清除八件物品及一筆空槽殘留。兩人保留 5／13 點傷勢，在破桶旅店免費住宿的 v3 存檔僅時間戳不同。原版整場同狀態對拍仍待驗。[搜刮與續玩](docs/verification/local/issue-6-44-47-defeat-resume-20261207/receipt.json) [既有裝備受損收據](docs/verification/local/issue-6-44-47-20261204/receipt.json) |
| 撤退與物品索引 | #6、#44 修正戰鬥回寫把商店物品索引清成 0。Linux 真窗驗證取消及確認撤退、雙語結算、武器掉落、返城存檔與重載。腰帶長矛、皮頭罩及背包釘頭鎚的索引保留，任務維持進行中。[本機收據](docs/verification/local/issue-6-44-retreat-20261205/receipt.json) |
| 滿背包領取戰利品 | #6、#44 依原版控制流先顯示中英文提示，確認後才交換手持物。原貌及 HD 四組畫格、Linux 真窗 F2 換語言與滑鼠確認已驗。[本機收據](docs/verification/local/issue-6-44-spoils-swap-20261206/receipt.json) |
| 敵人戰鬥行為 | #11 固定種子 1，Linux 原貌及 HD 的中英文受控真窗均確認暴徒撿起釘頭鎚、顯示提示並於下一輪持械攻擊。既有反制、側翼與撤退同狀態收據沿用。原版自然失武後成功撿回仍待對拍。[本機收據](docs/verification/local/issue-11-20261204/receipt.json) |
| 敵人拾取原版對拍 | #11 的接手對拍擴至 16 組，含八組怪物槽 7。敵人只撿腳下那格，會略過前位槽的鄰格物品。核對完整手持記錄、地面物品、指令、提示與亂數狀態。原版自然失武後的成功拾取仍待驗。[本機收據](docs/verification/local/issue-11-pickup-grid-20261208/receipt.json) |
| 敵人遠程彈藥 | #11 以 dosgolem 重播原版六人自然遭遇。懸崖巨魔槽 7 在第十回合射完最後一發，第十一回合仍存活並選移動。原版與重製版的四組受控決策相符。整場同狀態對拍仍待驗。[原版與受控收據](docs/verification/local/issue-11-last-shot-original-20261207/receipt.json) [重製版真窗](docs/verification/local/issue-11-ranged-20261205/receipt.json) |
| 敵人狀態續玩 | #11 的兩個受控 Linux 真窗案例重載後保有拾取結果與彈藥。繁中 HD 的暴徒持釘頭鎚攻擊，英文原貌的懸崖巨魔打完最後一發再靠近。修正繁中武器動作詞，F2 核對英文原句。[續玩收據](docs/verification/local/issue-11-enemy-resume-20261207/receipt.json) [雙語戰報收據](docs/verification/local/issue-11-enemy-resume-20261207/weapon-text/receipt.json) |
| CGA／Hercules 格式 | #22 已確認兩種格式。原版工具各生成 28 組 archive、29 卷及 918 筆索引，配對卷逐位元組一致。兩份編輯器工作區各驗 24 筆，原版標題讀圖完成。[格式規格](docs/re/image-formats.md#三種圖片格式的全量驗證) [收據](docs/verification/issue-22-three-display-formats-20261208.json) |
| EGA 專用圖片清冊 | #22 補列馬廄的 `STEEDS.0` 四張圖片。現行清冊與正式抽取計畫均為 31 組來源、1,026 筆索引。原版 ZIP 重生的 773 張 PNG 和正式 manifest 逐位元組相同，分卷界線錯誤會停止抽取。[本機收據](docs/verification/local/issue-22-steeds-inventory-20261207/receipt.json) |
| EGA 抽取計畫 | #22 的抽取器會拒絕索引漏列、重複、越界、彩圖遮罩錯置及錯誤排除。八城地圖也會檢查索引。固定原版 ZIP 重生的 773 張 PNG 及 manifest 逐位元組一致。[本機收據](docs/verification/local/issue-22-plan-coverage-20261208/receipt.json) |
| 多語系驗證 | 140 條介面文案、2,305 則城鎮文字及 486 筆原版文字庫記錄通過。七城 102 棟、20 條英文路徑、受控戰鬥及七段結局通過。Linux 真窗工具列與存讀檔，以及任務、撤退和競技場結算的 44 個中英往返點已驗。[動態對話續驗](WORKLOG.md#2026-12-01-動態對話與競技場續驗) |
| 競技場與鐵匠 | 競技場材料、鐵匠六配方及雙主題物品小圖已接開發版。[收據](docs/verification/arena-smith-runtime-20261029.json)、[SPEC-045](docs/spec/045-arena-smith.md)、[SPEC-046](docs/spec/046-item-icons.md)限定CONFORMED |
| 最新決定 | 完成此階段後本週先到這裡。保留資格與升階、不補發歷史材料、維持v3。人物身上裝備留後續；訓練上限、敵人線索與編輯工具本週不展開 |
| 正式程式 | 戰後回寫後領材料，滿背包可整理／改選／確認放棄；鐵砧選角色、配方及確認，同角色原格換成品。小圖只屬呈現，不進保存 |
| 驗證 | 八相關套件通過，素材套件限新增載入器測試；正式鍵鼠打造、裝備、住宿與冷重載通過。勝利／戰利品／滿背包整理／一次領料採SPEC-040鎖血及傷害20倍、seed1；中英與兩主題抽驗通過 |
| 資源與存檔 | 197款／394小圖／26圖集、370原名映射；缺名稱有布袋與一次記錄，損壞圖集拒絕載入。v3格式未改，舊v3與新成品保存重載通過；v1／v2沿既有測試 |
| 限制 | 固定seed正式GUI自然戰鬥有落敗；未驗自然勝利領料再回城住宿的連續旅程、全部配方GUI、全量物品外觀、整段經濟、Windows／macOS真機或原版parity |
| 本機交付 | `v.2.1.0-20261215` 六包及繁中、英文推廣片已在本機完成，見 [V2.1 交付](docs/verification/repack-v2.1.0-20261215.md)。依使用者「只留最新版」的決定，`v.2.0.0-20261209` 本機交付已於 2026-12-15 刪除，[刪除清冊](docs/verification/repack-v2.1.0-20261215/prior-local-prune.json)保留 151 個檔案的雜湊。公開引擎仍 v.1.0.5；完整版與影片沒有上傳、分享或發布，Logan 版本與範圍未約定 |
| V2.1 交付 | 使用者 2026-12-15 指示正式打包新版，來源 `5a509127`；APK 不放，推廣片重錄。即時控制驗收重跑通過，六包重編執行檔與驗收版逐位元組相同；Linux 與 Wine 實際封包在 4 GiB 上限通過，OOM kill 0。桌面版相對 V2.0 只多競技場與領料頁滑鼠修正。Windows／macOS 真機仍待驗。[交付文件](docs/verification/repack-v2.1.0-20261215.md) |
| V2.0 交付 | 依使用者 2026-12-09 指示打包，來源 `4c10480e`。打包前修正每幀暫時紋理未釋放造成的 HD 往返記憶體上漲，Wine 五次往返由 4.22 GB 降為 2.46 GB（v1.0.7 為 2.59 GB）。Linux 與 Wine 實際封包在 4 GiB 上限內通過，`/tmp` 改綁磁碟，原因與量測見交付文件。開放 issue 未在本輪重新盤點；Windows／macOS 真機仍待驗。[交付文件](docs/verification/repack-v2.0.0-20261209.md) |
| 建置映像 | 舊的 `eob-remake-go`、`eob-ui-review`、打包、Wine 與 macOS 映像及其上游於 2026-12-09 已不在，改由 `docker/` 的本專案 Dockerfile 重建，工具預設值已指向新標籤。驗證 `kol-platform-verify:1.26.7-ebiten2.9.9-20261209-r2`（Go 1.26.7、Xvfb、xdotool、ImageMagick、numpy、Pillow）；打包 `kol-package:1.26.7-ebiten2.9.9-20261209-r1`（以驗證映像為底，加 mksquashfs 4.5.1、FFmpeg 5.1.9 與原雜湊的 AppImage runtime）；Wine `kol-wine-verify:ubuntu-noble-20261209-r2`（Wine 9.0，加 xdotool、x11-utils 供真窗驗證）；錄影與音訊 `kol-media:1.26.7-ebiten2.9.9-20261209-r1`（以打包映像為底，加 PulseAudio）；macOS `kol-osxcross-go:1.26.7-sdk15.5-r3`（trixie、預編 osxcross SDK 15.5，只留本機）。三平台冒煙通過：AppImage 連建兩次雜湊相同，Wine 與 AppImage 截圖相同，macOS 靜態四道全過 |
| 工作區 | 完整工作區、失敗、候選執行檔及來源由[本機保存入口](docs/verification/retained-evidence.md)保存；清理與雜湊見收據及WORKLOG。使用者未提交內容保持 |

V2.1 推廣片沿用 V2.0 的章節與夾具重錄，為受控夾具上的實際鍵鼠錄影，畫面標示錄製條件與快轉倍率。原始素材、原始輸入及歷史收據保持。
新版交付根目錄為`dist-all/v.2.1.0-20261215/`；歷程只寫[WORKLOG](WORKLOG.md)。
使用者於2026-10-24明確要求只留最新版，2026-12-10 再次確認；v1.0.6、v1.0.7 本機交付已刪除，歷史清冊及遠端Release／tag保留。

## 目前作業方向

英文可試玩範圍已按代表性抽驗收尾，後續依序規劃競技場材料與鐵匠打造、放寬低訓練上限、
道具或法術的位置線索、長期怪物／任務工具。數值與未定玩法需先提案，不因Logan的
回饋就當作原版事實。已有競技場、護甲調整、疲勞／免怯戰及永久角色輔助，避免重做。
Hall已查實際`~/cht/eob_123_remake`的收藏與共用寶箱實作；是否移植另行決定。
約一個月是估計，沒有對外發布日期。Logan測試範圍與版本未約定，沒有聯絡、分享、
推送或發布授權。V2.1 六包與雙語推廣片已在本機完成。
Android 版觸控操作 [SPEC-047](docs/spec/047-android-touch.md) 已轉 READY：D1–D9 於 2026-12-10 全數採用建議，驗收只用模擬器，不做實機。第 0 期競技場滑鼠可點區已於 2026-12-10 修正，Linux 真窗原貌與 HD 驗證通過（[紀錄](docs/verification/arena-mouse-20261210.md)）；V2.1 六包已包含此修正。第 2 期於 2026-12-11 完成：遊戲本體移到 `internal/game`，`cmd/kol` 只剩桌面啟動，`mobile` 給 ebitenmobile 綁定；原貌版 APK 在 API 35 模擬器 20:9 與 16:9 顯示標題頁，中文正常（[紀錄](docs/verification/android-skeleton-20261211.md)）。第 3 期於 2026-12-11 完成：第 3 節每一列都有觸控路徑（可點區、情境鍵、遊戲內英文鍵盤、☰ 選單與返回鍵、長按、上下滑、地圖點按），模擬器 20:9、16:9 與桌面 Xvfb 各 201 步逐項通過（[收據](docs/verification/android-touch-20261211.md)）。截圖可見鍵盤與 16:9 下緣列蓋住遊戲文字，等使用者選處理方式（`android-touch-overlay-layout`）。APK 含原作素材，只在本機側載。下一步是第 4 期正常路徑、存讀檔與生命週期；Activity 重建時程序會結束，列在 SPEC-047 第 10 節。

新增字型設定需求：使用者要求參考`~/cht/zeliard`的圓潤字型。
已查證工具列本來使用粉圓2.1，遊戲中文使用現有Noto字模；Zeliard字級僅控制工具列及設定頁。
使用者已核准[字型比較與F10設定原型](docs/verification/rounded-font-20261024/review/index.html)，
現有字型／粉圓柔邊切換、保留字距與英數字、偏好獨立保存，依[SPEC-043](docs/spec/043-rounded-game-font.md)接入。
正式程式、完整Go回歸、EGA／HD人物頁與旅店、住宿及新程序偏好重載均已[驗收](docs/verification/rounded-font-20261024.md)。
字型往返、英文畫面及人物姓名／數字抽樣均為像素差0；既有六包與影片保持。
重生入口為[原型工具](tools/prototype_rounded_font.py)與[正式字模工具](tools/bake_rounded_game_font.py)。

前一版 `v.1.0.7-20261024` 六包及124秒影片的建置、錄影與實際封包驗收見[v1.0.7 入口](docs/verification/repack-v1.0.7-20261024.md)。
目前交付為 `v.2.1.0-20261215`，見[V2.1 交付](docs/verification/repack-v2.1.0-20261215.md)；前一版 V2.0 見[V2.0 交付](docs/verification/repack-v2.0.0-20261209.md)。完整版與影片只留本機，沒有新增Release或移動tag。

已將使用者確認的工具列與永久強化原型接入正式遊戲，依[SPEC-042](docs/spec/042-assist-toolbar.md)實作並驗收。
網友倉庫為空，使用者已同意依文字說明處理，沒有合併對方程式碼。
工具列、戰鬥規則測試、正常角色修改與住宿重載、README正式截圖已通過；v.1.0.7 起的完整版均含本次功能。
先前要求的修正、commit／push、操作影片及三平台雙版本完整版已完成。
現行交付見本頁狀態表。公開引擎Release仍為v.1.0.5，沒有把本機完整版或影片上傳。
目前不重開matching、原版未知分支或真機驗收。清理後需要舊研究時，依保存入口還原指定目錄。

## 沿用證據與限制

下列研究收據沿用，日期與範圍以原入口為準。現行程式與交付見上方狀態表。

| 項目 | 現況與證據 | 限制 |
|---|---|---|
| 匹配原版來源 | [持續來源還原](docs/re/matching-decompilation.md#持續c來源還原)：228純C74428、378 LIB44396、182混合75345 bytes。圖像／人物選擇／事件／分頁新增四函式4203，分列3701 C／502 ASM；十一個真實CODE物件、36項乾淨產物、116反例及原生packed雜湊通過 | 尚10函式、4999 CODE bytes，含41函式外bytes；DATA來源完整，12個未匹配試驗另列。原始C宣告／語意不唯一，四支完整來源保持 |
| 長任務與保存 | 前版 [RE-291](docs/re/20261006-visibility-current-regression.md) 雙語11976長任務狀態及26新程序重載；完整v3只差saved_at | 屬前版來源，本輪未重跑；固定seed1、明示遭遇骰100，不是自然全旅程 |
| 長任務畫面 | 40 張中 38 張保持；兩張逃離頁的差異只在戰場視圖，原圖保留 | 與移動快取修正的關係為強推論；沒有本頁原版 oracle |
| 正常 AI 抽樣 | [反制掃描](docs/re/20261006-ai-counter-normal.md)、[成功側翼](docs/re/20261006-clockwise-flank-normal.md)、[成功撤退](docs/re/20261006-flee-normal.md) 已有有限正常案例 | 其他戰局、困住撤退及成功怪物拾取仍開放 |
| 最新原版試驗 | RE-295 真保存角色正常出城，seed1、169延伸鍵、170狀態；與現行首次紮營及111個同期世界標籤／日期框相符 | 本上限內沒有自然騎走問答；紮營後26個方向鍵原版忽略、現行換日，完整野外對拍未通過 |
| 怪物拾取證據 | [RE-292](docs/re/20261006-monster-pickup-low-strike.md)：883狀態、10回合、2264次自然亂數；完整16-byte掉物1筆 | 未取得站立空手怪物或成功拾取，不延長同場挑結果 |
| 資料格式 | 怪物 v2 已正式接線，四套必填、缺組拒絕載入；人物保存保持 kol-save-v3 | 住宿保持 kol-save-v3。回合開頭續玩使用獨立檔案，見 SPEC-023 |
| 送禮 | [SPEC-031 第17節](docs/spec/031-item-detail-page.md) ENTER／SPACE 確認與完整物品搬移已正式驗收；六人確認畫面漏繪已修 | 選收件人版面、滿背包、內層取消及類型 0 明細仍有 DRAFT 分支 |
| 標題音訊 | 使用者已聆聽接受；[SPEC-004](docs/spec/004-ogg-audio-catalog.md) 與 [RE-228](docs/re/20261004-title-audio-runtime.md) 已完成有限正式 OGG 播放驗收 | 硬體時序為規格近似，不宣稱逐波形或實機時鐘一致 |
| 首版資產 | [EGA 重建收據](docs/verification/finish-audit-20261003/receipt.json)：30 組邏輯 archive、1022 payload 已分類；40 組 manifest、773 PNG 雜湊符合現行 | CGA／Hercules 是已決定的後續選項，不重新開啟 EGA 完成項 |
| 中文與版面 | [受控場景驗收](docs/verification/controlled-scenes-20261011.md)通過目前登記畫面，含商店、訓練、馬廄、法術、任務與七段結局；翻譯缺項0，6115字串缺字0 | 姓名、玩家輸入與精靈語法術名依現行契約保留；未聲明所有動態分支已驗 |
| 正常購馬 | [RE-293](docs/re/20261006-steed-trade-normal.md)：合法名冊單人、輕型戰馬400換馱馬50、住宿60與真正保存重載，兩版終值2490；坐騎16-byte、移動率10及中文名牌已核對 | 正式版仍合併韁繩訊息、先換馬並回清單；原版分段確認與回招呼頁的原型待選，DRAFT未接正式 |
| HD | 目前玩家路徑13類圖形及操作介面已接入並限定CONFORMED，含地圖、天候、戰場、傷勢、標記、片頭、翻書、事件及所有共用操作頁；[13類覆蓋](docs/verification/hd-completion-20261014.md#目前覆蓋)、[完整驗收](docs/verification/hd-full-runtime-20261017.md) | 本版六包通過；原版oracle未知及未抽測玩法邊界另列，不阻塞已驗HD圖形；自訂點陣與資料PNG保持 |
| GitHub Issue | 2026-10-14關閉十一個已有完成證據的Issue，回讀皆completed；[收尾收據](docs/verification/release-v1.0.2-20261013/issue-closeout-20261014.json) | 遠端十三項保持開放；本機另含未建Issue項，本輪HD本機項結案；遠端Issue不變 |

上一輪開發候選 Linux 執行檔 SHA-256：
`2a885b9a37e884d1830010f7ccb1051b030fe4b14c678fbb71a25955a745fd66`。
這是驗收時建置的開發候選雜湊。執行檔屬可重建產物，清理後不保留位元組；
Windows／macOS最新來源已重建；完整雜湊及限制見[平台回歸](docs/verification/platform-quest-rng-20261007.md)。
重建入口與原命令保留在壓縮證據中。

## 完成標準與證據限制

目前收尾以使用者 2026-10-11 指定的 [SPEC-040](docs/spec/040-controlled-scene-acceptance.md)為準。
已登記場景的中文與畫面驗收通過，即可進 HD。舊正常長流程與嚴格原版對拍不再阻擋。
本結論只涵蓋收據中的場景；不宣稱所有亂數分支、正常全旅程或嚴格原版一致。

2026-09-26 已決定驗收機制一致：場景、座標、遭遇、訊息記錄、勝負及保存欄位。
截圖作視覺核對，不要求整張畫面逐位元相同。不同旅程或亂數條件不能冒充同狀態。
這是歷史原版研究的判準。研究收據保留原等級，與目前受控場景完成條件分開。

| 分類 | 判定 |
|---|---|
| remake 已完成的有限功能 | 各CONFORMED子切片、任務入口亂數接續、受阻打暈持物與戰後保存、正常保存重載、標題音訊、送禮確認與首版EGA轉換；以各規格／收據範圍為限 |
| 原版仍未知或未完整對拍 | 整場戰鬥終態與保存鏈、成功怪物拾取、部分 UI／操作、原始角色記錄 +0x2C／+0x31 及其他未證實別名 |
| 已排後續或待取捨 | CGA／Hercules、三項加速細則、戰鬥中途保存及各 DRAFT 原型 |

2026-10-07使用者已確認受阻打暈保留持物；SPEC-008本子切片正式實作及有限驗收通過。
舊H名稱與跨場H仍開放，隔離候選保持原有閘門。
[RE-288 共用任務亂數原型](docs/re/20261006-quest-entry-rng-prototype.md)已依展示分支接正式路徑，
[正式驗收](docs/verification/quest-rng-20261007.md)限任務5前綴及remake回城保存，不擴大整場parity。
RE-290 組合候選的雙語 753 點、13554 角色記錄、50 語意欄及 seed 零差，
解除該有限樣本的九列 134 項差異；正式來源現已包含移動修正與共用亂數接續。
原始記錄未知欄位、完整終態、方向確認、末端隊伍與完整 UI 仍開放。

## 剩餘工作與下一閘門

<!-- worklist:stats:begin 由 tools/worklist.py render 產生，不要手改 -->
- **未完成項的權威是 `docs/worklist.json`**，不是 `WORKLIST.md` 的 checkbox。
  核實用 `tools/run_python_tool.sh tools/worklist.py verify`；`WORKLIST.md` 的
  那一節與這幾行數字都由 `render` 產生。
- 目前 **17 條未完成**（14 條沒有機器訊號、標 `manual`），
  另有 103 條已核實完成——後者跑的是回歸檢查，訊號不見了就開口。
  未完成項的 verify 種類：`manual` 14、`present` 3。
<!-- worklist:stats:end -->

下表列出仍開放的工作。本機封包、登記中文場景及GitHub Release已依各自收據結案。
前版逐項契約見 [逐項稽核](docs/verification/local/workspace-cleanup-20261024/browse/workplace/current-handoff-audit-20261006/gate-audit.json)，
本機最新交付見[本輪收據](docs/verification/repack-v1.0.6-20261024.md)，公開引擎版見[v1.0.5發布收據](docs/verification/release-v1.0.5-20261018.md)。

| 工作識別碼 | 下一閘門 |
|---|---|
| matching-koltown-binary | 接續Town5與Book五個CODE函式；依seed-compiler-units.json保留全部真實CODE物件與CODE／DATA獨立核對器，遊戲對拍暫停 |
| v01-full-battle-parity | 受阻持物與任務亂數前綴已閉合；補正常整場結算與保存同狀態、舊H名稱及跨場H |
| v02-appimage-platform-acceptance | 主機 FUSE、Windows／macOS 真機及 V2.1 的六包與雙語推廣片待驗 |
| dosgolem-gui-ai-acceptance | 取得成功怪物拾取的正常原版 GUI；有限反制／側翼／撤退不結案整項 |
| asset-inventory-format-spec | #22 三種圖片格式的規格與驗收齊備。EGA 是現行顯示方式，CGA／Hercules 列為後續選項。 |
| text-layout-remaining-screens | 遭遇框、戰報卷軸、最長建角名牌及 14 筆野外標籤已量測，靜態檢查共 9,760 項通過。接續其他城鎮、世界、戰鬥欄位。[版面收據](docs/verification/local/issue-34-40-20261202/layout-and-nameplate-receipt.json) |
| cross-platform-build-smoke | 前批 Linux／Wine 雙語名冊畫格一致，macOS 雙架構通過靜態驗證。GitHub 無專案工作流程或自管執行器，Windows 與 macOS 真機啟動待驗。[本機平台收據](docs/verification/local/issue-64-native-20261202/platform-smoke-receipt.json) |
| longest-cjk-visual-regression | 原貌建角名牌方案 A 已經正常建角、保存、重載及英文原貌實際鍵盤驗收。接續其他最長字串的正常路徑。[最長姓名畫格](docs/verification/local/issue-34-40-20261202/nameplate-letters-accepted.png) |
| windows-macos-real-machine | Windows／macOS 真機啟動並走正常玩家路徑 |
| v01-remaining-battle-chain | 保持 v01-full-battle-parity 的完整裝備、指令、結算及戰後保存條件 |
| save-across-battle-and-clock | 決定戰鬥中途保存是否新增；世界時間 v3 保存已完成 |
| mouse-original-semantics | 回答兩次點擊、右鍵、世界點擊三處原有取捨，依選擇實作與驗收 |
| character-creation-boundary-parity | 重名政策及滿槽／名稱邊界確認，SPEC-005／023 審查後正式修正 |
| hd-art-ui | 已完成13類HD、中文、F10、保存回歸及本版六包驗收；真機仍依獨立項目 |
| android-touch-port | SPEC-047 第 4 期：模擬器正常路徑、存讀檔、生命週期收據與桌面回歸 |
| android-touch-overlay-layout | 鍵盤與 16:9 下緣列蓋住遊戲文字；先做截圖原型，由使用者選處理方式 |
| android-activity-recreate | Activity 重建時程序結束；第 4 期處理並補收據 |

HD採已核准的1920×1200原比例，各批完成範圍以目前狀態表及正式收據為準。
全量圖形與新版封包已依[SPEC-039](docs/spec/039-hd-art-ui.md)交付閘門通過，不重新開啟已確認選項。
[送禮選人](docs/verification/local/workspace-cleanup-20261024/browse/workplace/gift-recipient-layout-20261005/review.html)仍依原DRAFT閘門處理；
[住宅告示](docs/re/20261006-residence-sign-prototype.md)的兩行「請勿／踐踏草坪」已核准並接入本版。

## 有效共同決策

| 日期 | 議題 | 已確認決定 |
|---|---|---|
| 2026-10-17 | 儲存庫公開與HD全量收錄 | 使用者明確要求現有repo轉public；838份正式HD圖像／配套／配樂已全在Git，既有歷史一併公開。原作散布授權未確認，RRSAL與第三方權利保持；舊tag、Release及素材雜湊不改 |
| 2026-10-16至17 | 全量HD及縮圖 | 核准同一手繪風格，連續完成並commit＋push至private repo；遊戲素材也縮小，後續新圖最長邊768；畫布1920×1200及F10保持 |
| 2026-10-13 | HD配樂及控制 | 接受標題／旅店與探索／戰鬥四首室內樂；採A獨立開關、預設開啟，F9與下緣按鈕，EGA／HD切換持續播放；已接開發版並有限驗收 |
| 2026-10-12 | 新版交付及發布 | 三平台完整版、Release與推廣影片；v.1.0.1-20261012包含首批HD及切換，舊版保持；使用者明確核准wicanr2/kol-remake-cht的private Release，只上傳三個引擎包與SHA256SUMS.txt，完整版與影片留本機 |
| 2026-10-11 | 本機收尾交付 | 使用者授權判斷目前狀況、最多一次抽樣後打包v1.0.0；依規則採v.1.0.0-20261011，保留既有未驗項，不外部發布 |
| 2026-10-07 | 任務亂數 | 採比較頁已展示的原版共用世界來源；SPEC-008窄切片正式有限CONFORMED |
| 2026-10-07 | 受阻打暈 | 採原版保留完整持物；成功擊退仍掉物。SPEC-008窄契約已正式有限CONFORMED |
| 2026-10-05 | HD 美術 | 採用手繪重繪媒材；構圖、造型、解析度與介面另行確認 |
| 2026-10-04 | 怪物資料 | v2，四套必填、缺組拒絕載入；人物存檔 v3 保持 |
| 2026-10-04 | 送禮 | 採原版確認：選收件人後保留明細與訊息，ENTER／SPACE 才搬移完整物品記錄並回清單；未驗分支另核 |
| 2026-10-04 | 雷聲 | 已實際聆聽，可接受並接正式播放；候選 OGG 與已接受音量保持 |
| 2026-09-26 | 對拍判準 | 驗機制一致；不要求畫面逐位元相同 |
| 2026-09-25 | 收尾範圍 | 全部玩家文字繁中、手冊功能與機制逐項核對；README 新截圖待整體驗收 |
| 2026-09-07 | 輸入方式 | 可用滑鼠取代鍵盤，以操作結果等價為準；保留功能與保存要求 |
| 2026-09-04 | 授權 | RRSAL-1.0；原版素材不在程式授權範圍，見 [LICENSE](LICENSE) |
| 2026-09-03 | 戰鬥忠實度 | 忠實規則加三個可關閉加速選項，預設全開、原版對拍全關；細則待 SPEC-028 |
| 2026-09-03 | 保存 | remake 自有 JSON 加原版角色匯入；原版檔案唯讀、不寫回 |
| 2026-09-03 | 住宿 | 預設保留隊伍；faithful_inn_stay 切回原版，住宿對拍時開啟 |
| 2026-09-01 | 圖像 | 首版 EGA；CGA／Hercules 為後續選項 |
| 2026-09-01 | PNG 權利例外 | 已驗證、可重生且有來源 manifest 的 PNG 可進 private repo；不授權公開散布 |
| 2026-09-01 | 音訊來源 | 依已證實 PIT 序列與公開規格近似合成 OGG，不散布原版錄音；人耳閘門已由 2026-10-04 決定通過 |

法術名保留原文加繁中注解，依 [SPEC-034](docs/spec/034-cjk-spell-name-gloss.md)；
名牌與注解版面仍依未決原型核對。有效行為及證據等級以
[規格索引](docs/spec/README.md) 和各項收據為準，DRAFT 不進正式路徑。
原版 ZIP、EXE、archive、PDF、音訊及未授權衍生資料僅本機；
公開包與本機含素材包依 [權利審查](docs/RELEASE-RIGHTS-REVIEW.md) 分開。

## 工具、交接與歷史入口

- 最新平台回歸與工具恢復：[驗證入口](docs/verification/platform-quest-rng-20261007.md)。
- 程式與說明書：[README.md](README.md)、[繁中說明書](docs/manual/README.md)。
- 工作：[WORKLIST.md](WORKLIST.md)、[唯一工作資料](docs/worklist.json)。
- 規格與證據：[規格索引](docs/spec/README.md)、[逆向索引](docs/re/README.md)、[研究歷程](docs/re/RESEARCH-LOG.md)。
- 玩家驗收：[正常玩家路徑](docs/verification/player-path/README.md)、[手冊與繁中稽核](docs/verification/manual-fidelity-audit-20260923.md)。
- 最新任務規則：[任務亂數接續](docs/verification/quest-rng-20261007.md)；[受阻持物驗收](docs/verification/blocked-stun-20261007.md)，來源、正常控制器、收據及唯讀核對均由該入口索引。
- 前版平台：[驗證工具](tools/verify_current_platform.py)、[預登記](docs/verification/local/finish-platform-20261007/plan.json)及[收據](docs/verification/local/finish-platform-20261007/receipt.json)；同Go映像掛專案`/src:ro`、工作區`/out:ro`，執行`python3 -B /src/tools/verify_current_platform.py verify`，UID/GID1000:1000、無網路、60秒、1GiB、1CPU、96程序。Windows操作沿既有`coab-wine-smoke:ubuntu-noble-20260826`；macOS建置沿`kol-osxcross-go:20260907`，支援範圍見收據限制。
- 原版執行器：`/home/anr2/cht/dosgolem`；先讀該專案 README.md、CLAUDE.md 與能力矩陣，支援範圍以該矩陣為準。
- Docker 工具鏈：目前Go／Wine／macOS使用[恢復revision與命令](docs/verification/platform-quest-rng-20261007.md)；Go固定1.26.7、Ebitengine2.9.9。前版工具標籤已不可啟動，僅作歷史定位。所有分析、測試、建置與抓圖在有界容器內，原始研究輸入唯讀。
- 本輪文件稽核：[準備腳本](docs/verification/local/workspace-cleanup-20261024/browse/workplace/current-handoff-audit-20261006-prepare.py)、[唯讀核對](docs/verification/local/workspace-cleanup-20261024/browse/workplace/current-handoff-audit-20261006/verify.py)、[收據](docs/verification/local/workspace-cleanup-20261024/browse/workplace/current-handoff-audit-20261006/receipt.json)。核對用固定 Go 映像，專案掛 `/src:ro`、稽核目錄掛 `/out:ro`，執行 `python3 -B /out/verify.py`；UID/GID 1000:1000、無網路、180 秒外層逾時、1 GiB、1 CPU、96 程序。
- 整理前完整歷史：[不可變 RE-292 快照](docs/verification/local/workspace-cleanup-20261024/browse/workplace/monster-pickup-low-strike-20261006/documents/CONTEXT.md)，SHA-256 `aecb7fc8674592a2449a00d0522722089b5bd51eaf4f365f9b005b71d36364e4`。本輪保留同版原文，逐輪歷程歸 WORKLOG，不再把舊候選表當目前狀態。

GitHub現況沿本頁目前狀態表與最新主機gh核對；本機計數不代替遠端Issue。matching第六至三十四批與C35屬歷史交接，本輪續作全畫面HD。原始輸入、完整模型、存檔與封存證據僅本機。
Docker、擁有權與暫存終檢見本輪收據及 WORKLOG 末次紀錄。

最新第三十四批來源證據與核對方法見[保存入口](docs/verification/retained-evidence.md)，
來源、原始位址、乾淨重編與反例均由本機收據索引。

## 比較與工作區清理

使用者要求比較完成後刪除該次 `workplace/` 工作目錄。
[任務亂數比較](docs/verification/local/quest-entry-rng-prototype-20261006/review.html)已重查RE-288／289／290封存結果；
RE-290組合候選的753點戰鬥語意及seed零差，262個圓環像素符合實際相位模型。
任務亂數接續已依該展示分支正式有限驗收；比較頁與歷史收據保持。
五個工作區已保存壓縮證據並刪除，約釋放738 MiB；核對方法見
[保存入口](docs/verification/retained-evidence.md)。歷史收據保持原SHA-256。
任務亂數正式驗收工作區也已封存並刪除，另釋放約221 MiB；正式來源與原收據保持。
現行平台回歸亦已封存並清理：1158份證據約6.1 MiB，七份執行檔保留雜湊；
兩個Wine前綴及本次工作區共釋放約1.46 GiB。三個恢復工具revision保留供後續建置。
