# V2.1 兩類完整版與雙語推廣片

狀態：PASS。版本 `v.2.1.0-20261215`，遊戲來源 `5a509127`。
交付根目錄為 `dist-all/v.2.1.0-20261215/`，完整版及影片只留本機。

本輪沿用 V2.0 的[三平台建置](../../tools/repack_full_build.sh)、[雙版本分裝與內容核對](../../tools/repack_full_variants.py)、
[實際封包操作](../../tools/verify_full_variants_runtime.py)、[雙語錄影](../../tools/record_v2_promo.py)與
[推廣片合成](../../tools/compose_v2_promo.py)，建置映像與 V2.0 相同（見[目前狀態](../../CONTEXT.md)的建置映像列）。

## 與 V2.0 的差異

桌面版玩家可見的改變只有競技場與領料頁的滑鼠可點區：出城後點得到 NO 與 U-TURN，領料頁可點列領取
（[驗收](arena-mouse-20261210.md)）。其餘為 Android 版的準備：遊戲本體從 `cmd/kol` 移到 `internal/game`，
加入觸控路徑（[SPEC-047](../spec/047-android-touch.md) 第 2、3 期）。桌面版不開觸控模式，滑鼠、鍵盤與保存格式不變。
Android APK 未隨本版交付，等第 4 期正常路徑與生命週期驗收後再定。

## 即時控制驗收

[即時控制驗收](repack-v2.1.0-20261215/acceptance/receipt.json)以 Linux Xvfb 真窗的正常鍵鼠操作，固定 seed 1，
驗證工具與 V2.0 相同（SHA-256 `5c3a4223…`）。209 筆操作、43 張畫格全部通過，核對 524 份程式來源
（V2.0 為 511 份；多出 13 份：桌面啟動入口 `cmd/kol/main.go` 與 `internal/game/entry.go`、觸控與可點區程式 6 份、競技場與書本滑鼠及觸控的測試 5 份）。
與 V2.0 的驗收畫格相比，43 張中 26 張逐像素相同，17 張最大差 1。

## 六個完整版

兩類實體目錄為 `full/ega/` 與 `full/ega-hd/`，各有 Linux x86_64 AppImage、Windows AMD64 ZIP、
macOS ARM64／Intel 通用 ZIP。

| 封包 | 純 EGA | EGA＋HD |
|---|---|---|
| Linux AppImage | 27,838,968 bytes | 1,278,515,704 bytes |
| Windows ZIP | 27,017,611 bytes | 1,301,123,054 bytes |
| macOS ZIP | 38,534,548 bytes | 1,312,703,368 bytes |

程式由 524 份 Go／module／內嵌字模輸入乾淨重編，素材 1773 份逐檔對應固定清冊，自 V2.0 以來沒有變動。
重編的 Linux 與 Windows 執行檔和即時控制驗收所用的逐位元組相同。
[正式收據](repack-v2.1.0-20261215/receipt.json)、[六包 SHA-256](repack-v2.1.0-20261215/SHA256SUMS.json)、
[建置輸入](repack-v2.1.0-20261215/build-inputs.json)及[包內逐檔核對](repack-v2.1.0-20261215/package-content.json)全部通過。

## 實際封包

[Linux](repack-v2.1.0-20261215/linux-runtime.json) 實際 AppImage 經 AppRun、
[Windows](repack-v2.1.0-20261215/windows-runtime.json) 實際 ZIP 經 Wine 9.0，兩類都通過：

- 開場、建角選單、選角與旅店、F9 配樂及 F10 切換；純 EGA 正確拒絕缺少的 HD。
- F8 工具列預設關閉輔助，玩家不疲勞、敵疲勞 6 倍、免怯戰及歸零。
- 從即時控制驗收的保存不帶 `-load` 續玩，兩人及各 1440 金冠保持；檢視不改寫保存。

兩平台各在 4 GiB 記憶體上限、無交換空間下執行，`/tmp` 綁在磁碟上的工作目錄，OOM 與 OOM kill 皆 0。
cgroup 記憶體峰值 Linux 3.37 GiB；Windows 到達 4 GiB 上限，`max` 事件 5230 次為頁快取回收，與 V2.0 相同。

固定 seed 1 共 24 張抽樣，EGA 最大像素差 0、HD 最大差 1，文字與模型相同，見
[比較收據](repack-v2.1.0-20261215/comparisons.json)。
[實際音訊](repack-v2.1.0-20261215/audio-check.json)由隔離 PulseAudio 錄製 284 秒，非靜音、峰值 16936、未裁切，
退出末秒靜音。本輪沒有重新人耳聆聽。
[macOS 結構](repack-v2.1.0-20261215/macos-structure.json)通過雙架構、最低 11.0、ARM64 簽章結構與系統動態庫核對。

## 雙語推廣片

以本版包內同一 Linux 執行檔重新錄製，章節與 V2.0 相同：繁中與英文各一支，1920×1080、25 fps，首尾字卡加十段實錄
（城鎮與旅店、F2 語言、F3 字型與 F4 字級、F11 美術切換、鐵匠打造、任務遭遇、F8 戰鬥輔助、戰鬥回合、F5 回合存檔、
重新啟動續玩）。片頭字卡改為「V2.1 功能實錄」，由版號取主次版本；V2.0 寫「新功能實錄」，本版展示的功能與 V2.0 相同。
戰鬥回合段以 2.5 倍播放並在畫面標示，其餘為原速。

錄影以 X11 真窗鍵鼠操作受控夾具，固定 seed 1，夾具與 V2.0 相同。戰鬥先不錄影試走一趟記下按鍵，再重播並錄影，
兩趟狀態相同；F5 保存後新程序不帶 `-load` 回到同一回合開頭。配樂使用正式遊戲中已核准的 HD 標題室內樂，
權利見 `assets/audio/hd/manifest.json`。

| 影片 | 長度 | SHA-256 |
|---|---|---|
| [繁中](../../dist-all/v.2.1.0-20261215/promo/kol-v.2.1.0-20261215-promo-zh-Hant-1080p.mp4) | 119.52 秒 | `c59aad600a000578ce7ebe561b1315ed603ec1c3ba4e825ebbedd22810c2aee5` |
| [英文](../../dist-all/v.2.1.0-20261215/promo/kol-v.2.1.0-20261215-promo-en-1080p.mp4) | 120.20 秒 | `d936ceab52c37fda46a2a6772398022c081a591ad50ddddde0424765a57f60dc` |

兩支比 V2.0 短約 11 至 13 秒，差在實際時間錄製的章節，主要是戰鬥回合：按鍵相同、結束狀態相同，
原始錄影由 42.8 秒變為 23.7 秒。推論是主機負載不同，遊戲每秒更新次數不同：本輪開工時負載約 4，V2.0 當輪曾到約 40。
兩支音軌都非靜音、峰值 12585。黑幀只在 F5 存檔提示章節內，靜止只在續玩章節；字幕邊界檢查通過，
contact sheet 目視通過，兩支都完整解碼。本輪沒有重新人耳聆聽。

章節、影音檢查、抽樣畫格與 contact sheet 保存於本版 `promo/`。收據副本：
繁中[章節](repack-v2.1.0-20261215/promo-zh-Hant-chapters.json)／[影音](repack-v2.1.0-20261215/promo-zh-Hant-metadata.json)／[錄影](repack-v2.1.0-20261215/recording-zh-Hant.json)，
英文[章節](repack-v2.1.0-20261215/promo-en-chapters.json)／[影音](repack-v2.1.0-20261215/promo-en-metadata.json)／[錄影](repack-v2.1.0-20261215/recording-en.json)，
以及[兩支總表](repack-v2.1.0-20261215/promo-metadata.json)。

## 限制

Windows／macOS 沒有本輪真機驗收，Linux 沒有主機 FUSE 驗收。
上述抽樣與受控錄影不代表原版 parity 或自然全任務通關。

## 保留與清理

完整版與影片不加入 Git 或 GitHub Release，已發布 tag／Release 保持。
依只留最新版，刪除前重核本版六包雜湊、兩支推廣片雜湊與完整解碼，再刪除 `dist-all/v.2.0.0-20261209/`。
[刪除清冊](repack-v2.1.0-20261215/prior-local-prune.json)記錄 151 個檔案、4,101,727,956 bytes 的路徑與 SHA-256，
`dist-all/` 只剩本版。V2.0 交付文件中指向 `dist-all/v.2.0.0-20261209/` 的連結因此失效，雜湊仍可核對。
封存前先刪除實際封包驗證時解開的四份封包副本與 Wine prefix（共 3,474,463,380 bytes），兩者可由保留的封包與映像重建。
其餘 480 項工作資料完整封存並逐檔驗證後清除，
[本機保存清冊](local/release-v2.1.0-20261215/retention.json)記錄原始 286143180 bytes、封存 133818548 bytes，
SHA-256 為 `d04c8fa173300099dac263958a6c6edd3797a194dd956f1a09a7ac9bac7b55ea`。
封存含兩次驗收建置（第一次缺 ffmpeg 失敗）、驗收與封包執行檔、建置與組裝中間檔、Linux／Windows 執行驗證輸出與保存、
隔離音訊錄音、兩份錄影原檔及合成中間檔。核對及還原沿用[保存入口](retained-evidence.md)的工具，還原名稱為 `pack-check-20261215`。workplace 已空。
