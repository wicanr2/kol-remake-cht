# V2.0 兩類完整版與雙語推廣片

狀態：PASS。版本 `v.2.0.0-20261209`，遊戲來源 `4c10480e`。
交付根目錄為 `dist-all/v.2.0.0-20261209/`，完整版及影片只留本機。

本輪使用[三平台建置](../../tools/repack_full_build.sh)、[雙版本分裝與內容核對](../../tools/repack_full_variants.py)、
[實際封包操作](../../tools/verify_full_variants_runtime.py)、[雙語錄影](../../tools/record_v2_promo.py)與
[推廣片合成](../../tools/compose_v2_promo.py)。建置映像見 `docker/` 與[目前狀態](../../CONTEXT.md)的建置映像列。

## 打包前修正的記憶體上漲

第一次打包的 Windows EGA＋HD 執行驗證在 4 GiB 上限內被 OOM kill，cgroup 紀錄為
`oom 2`、`oom_kill 1`，見[失敗紀錄](repack-v2.0.0-20261209/memory/windows-runtime-oom-e3378fa2.txt)。
同一封包在 Wine 下反覆切換 HD 與 EGA，匿名記憶體逐次上漲，v1.0.7 則持平：

| Wine，目錄頁 F10 往返五次 | 第一次 HD | 第五次 EGA |
|---|---|---|
| v1.0.7 | 1.73 GB | 2.59 GB |
| V2.0 修正前（`e3378fa2`） | 2.39 GB | 4.22 GB |
| V2.0 修正後（`4c10480e`） | 1.64 GB | 2.46 GB |

Go 存活堆積兩版都在 350 至 390 MB（[gctrace](repack-v2.0.0-20261209/memory/wine-gctrace/)），多出來的記憶體在 Go 堆積之外。
Ebiten 2.9.9 的圖片由 `runtime.AddCleanup` 在 GC 時釋放，GC 只依 Go 堆積成長觸發；每幀新建、不手動釋放的
`ebiten.Image` 因此在 GPU 記憶體累積。Linux 上逐 commit 量測，上漲始於 `b788ed82`；英文介面的工具列
標籤需要縮放，漲得最明顯（[逐版量測](repack-v2.0.0-20261209/memory/linux-cycles/)）。

`4c10480e` 讓五處每幀暫時紋理畫完即 `Deallocate`：

- 工具列縮放標籤與 F10 設定頁標題，自 `b788ed82` 起。
- F4 字級縮放的閱讀行，自 `4f47c549` 起。
- 不透明字底與片頭字幕，較早即存在，同一機制一併修正。

Linux 英文介面三次往返後由 2.33 GB 降為 1.53 GB。修正後的驗收畫格與修正前相比，43 張有 41 張只差 1 個色階，
另兩張在 150% 英文縮放行的字形邊緣差到 43，目視相同，屬線性濾波取樣差。存檔只差新建角色的隨機 ID 與
`saved_at`。比對工具與全部取樣腳本在 [recipe](repack-v2.0.0-20261209/memory/recipe/)。

## 六個完整版

兩類實體目錄為 `full/ega/` 與 `full/ega-hd/`，各有 Linux x86_64 AppImage、Windows AMD64 ZIP、
macOS ARM64／Intel 通用 ZIP。

| 封包 | 純 EGA | EGA＋HD |
|---|---|---|
| Linux AppImage | 27,752,952 bytes | 1,278,429,688 bytes |
| Windows ZIP | 26,927,346 bytes | 1,301,032,789 bytes |
| macOS ZIP | 38,354,783 bytes | 1,312,523,608 bytes |

程式由 511 份 Go／module／內嵌字模輸入乾淨重編，素材 1773 份逐檔對應固定清冊。
重編的 Linux 與 Windows 執行檔和[即時控制驗收](repack-v2.0.0-20261209/acceptance/receipt.json)所用的逐位元組相同。
[正式收據](repack-v2.0.0-20261209/receipt.json)、[六包 SHA-256](repack-v2.0.0-20261209/SHA256SUMS.json)、
[建置輸入](repack-v2.0.0-20261209/build-inputs.json)及[包內逐檔核對](repack-v2.0.0-20261209/package-content.json)全部通過。

## 實際封包與保存

[Linux](repack-v2.0.0-20261209/linux-runtime.json) 實際 AppImage 經 AppRun、
[Windows](repack-v2.0.0-20261209/windows-runtime.json) 實際 ZIP 經 Wine 9.0，兩類都通過：

- 開場、建角選單、選角與旅店、F9 配樂及 F10 切換；純 EGA 正確拒絕缺少的 HD。
- F8 工具列預設關閉輔助，玩家不疲勞、敵疲勞 6 倍、免怯戰及歸零。
- 從即時控制驗收的保存不帶 `-load` 續玩，兩人及各 1440 金冠保持；檢視不改寫保存。

兩平台各在 4 GiB 記憶體上限且無交換空間下執行，OOM 與 OOM kill 皆 0。
本輪把容器的 `/tmp` 綁到磁碟上的工作目錄，解壓後的封包不再算進 cgroup 的 shmem。
以 8 GiB 上限、相同腳本取樣同一流程，V2.0 的 kol.exe 峰值 3.20 GiB，v1.0.7 為 3.14 GiB；
放在 tmpfs 的解壓封包與 Wine prefix 另占約 1.96 GiB，兩者相加超過 4 GiB
（[取樣](repack-v2.0.0-20261209/memory/runtime-flow-8g/)）。v1.0.7 在 2026-10 用 tmpfs 通過，今天的重建 Wine 映像下同一封包也超過；
兩個時期的差異沒有查明。

固定 seed 1 共 24 張抽樣，EGA 最大像素差 0、HD 最大差 1，文字與模型相同，見
[比較收據](repack-v2.0.0-20261209/comparisons.json)。
[實際音訊](repack-v2.0.0-20261209/audio-check.json)由隔離 PulseAudio 錄製 307 秒，非靜音、峰值 14326、未裁切，
退出末秒靜音。本輪沒有重新人耳聆聽。
[macOS 結構](repack-v2.0.0-20261209/macos-structure.json)通過雙架構、最低 11.0、ARM64 簽章結構與系統動態庫核對。

負載高時驗證曾兩度失敗，原因都在驗證腳本的時序：

- Linux：連按兩次 `Right` 只收到一次，觸發了角色強化而非歸零。驗證因此失敗，不會誤判通過。
- Windows：關閉 F10 後遊戲要等按鍵全部放開才收輸入，腳本沒等 `toolbar-input-ready` 就按住 `Down`，閘門一直不開。
  腳本已補上這個等待。

當時主機負載約 40（14 核），重跑時約 7 至 15。

## 雙語推廣片

繁中與英文各一支，1920×1080、25 fps，首尾字卡加十段實錄：城鎮與旅店、F2 語言、F3 字型與 F4 字級、
F11 美術切換、鐵匠打造、任務遭遇、F8 戰鬥輔助、戰鬥回合、F5 回合存檔、重新啟動續玩。
戰鬥回合段以 2.5 倍播放並在畫面標示，其餘為原速。

錄影來自包內同一 Linux 執行檔，以 X11 真窗鍵鼠操作受控夾具，固定 seed 1。戰鬥先不錄影試走一趟記下按鍵，
再重播並錄影，兩趟狀態相同；F5 保存後新程序不帶 `-load` 回到同一回合開頭。
配樂使用正式遊戲中已核准的 HD 標題室內樂，權利見 `assets/audio/hd/manifest.json`，沒有聲稱錄影原音。

| 影片 | 長度 | SHA-256 |
|---|---|---|
| [繁中](../../dist-all/v.2.0.0-20261209/promo/kol-v.2.0.0-20261209-promo-zh-Hant-1080p.mp4) | 130.72 秒 | `9ef04169e812e95c8827b9e42d8b55aa1a2dff44463c22a66686d1ce79de7ab8` |
| [英文](../../dist-all/v.2.0.0-20261209/promo/kol-v.2.0.0-20261209-promo-en-1080p.mp4) | 133.40 秒 | `20142865f16dcb3aaae905242f4099e99c7a1d5cd172318943c82cf5d5d0c94c` |

兩支音軌都非靜音、峰值 12585、無裁切。遊戲區黑幀檢查通過：F5 存檔提示是黑底文字頁，只在該章節內允許。
每章抽五張畫格，九段操作章節都有畫面變化；續玩章節本來就靜止。字幕邊界與 contact sheet 目視通過，
字幕用語與遊戲工具列一致。字卡、閱讀停頓造成的凍結偵測依章節區分。

章節、影音檢查、抽樣畫格與 contact sheet 保存於本版 `promo/`。收據副本：
繁中[章節](repack-v2.0.0-20261209/promo-zh-Hant-chapters.json)／[影音](repack-v2.0.0-20261209/promo-zh-Hant-metadata.json)／[錄影](repack-v2.0.0-20261209/recording-zh-Hant.json)，
英文[章節](repack-v2.0.0-20261209/promo-en-chapters.json)／[影音](repack-v2.0.0-20261209/promo-en-metadata.json)／[錄影](repack-v2.0.0-20261209/recording-en.json)，
以及[兩支總表](repack-v2.0.0-20261209/promo-metadata.json)。

## 限制

Windows／macOS 沒有本輪真機驗收，Linux 沒有主機 FUSE 驗收。
上述抽樣與受控錄影不代表原版 parity 或自然全任務通關。

## 保留與清理

完整版與影片不加入 Git 或 GitHub Release，已發布 tag／Release 保持。
使用者 2026-12-10 確認只留最新版。刪除前重核 V2.0 六包雜湊、兩支推廣片雜湊與完整解碼，
再刪除 `dist-all/v.1.0.7-20261024/`。[刪除清冊](repack-v2.0.0-20261209/prior-local-prune.json)記錄 123 個檔案、4,035,123,594 bytes 的路徑與 SHA-256，
`dist-all/` 只剩本版。
本輪 497 項工作資料完整封存並逐檔驗證後清除，
[本機保存清冊](local/release-v2.0.0-20261209/retention.json)記錄原始 409933901 bytes、封存 114761600 bytes，
SHA-256 為 `e098e9227d4c7731001eccf9aed978a5a532c51e2339c06cf165a7d1343e9087`，沒有省略檔案。
封存含驗收與封包執行檔、三趟執行驗證輸出、記憶體診斷、兩份錄影原檔及合成中間檔。
核對及還原沿用[保存入口](retained-evidence.md)的工具，還原名稱為 `v2.0.0-20261209`。workspace 已空。
