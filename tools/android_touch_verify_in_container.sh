#!/usr/bin/env bash
# Docker 限定（kol-android 映像，--device /dev/kvm）：開模擬器、安裝 APK，依序跑觸控情境
# （SPEC-047 第 3 期，tools/verify_touch.py）。由 tools/android_touch_verify.sh 呼叫。
#   $1 APK 目錄（含 kol-ega.apk）  $2 輸出目錄  $3 語言  $4 寬  $5 高  $6 dpi  其後：情境規格
# 情境規格寫成「名稱」或「名稱:基底存檔」，路徑相對於 /fixtures。verify_touch.py 依情境把基底存檔
# 改成受控場景夾具（SPEC-040），收據記基底與每項改動；每個情境前先強制停止 App、換上夾具，
# 再以 log_input 啟動。
set -euo pipefail
[ -f /.dockerenv ] || { echo "只在 Docker 內執行" >&2; exit 2; }
APK_DIR=${1:?APK 目錄}
OUT=${2:?輸出目錄}
LOCALE=${3:?語言}
WIDTH=${4:?寬}
HEIGHT=${5:?高}
DENSITY=${6:?dpi}
shift 6
APP=io.github.wicanr2.kolremake.app
test -f "$APK_DIR/kol-ega.apk"
test ! -e "$OUT" || { echo "拒絕覆寫 $OUT" >&2; exit 2; }
mkdir -p "$OUT"
. "$(dirname "$0")/android_emulator_lib.sh"
emu_boot

adb install -r "$APK_DIR/kol-ega.apk" > "$OUT/install.txt" 2>&1
# 換存檔要寫 App 的資料目錄；emu_boot 重開機後 adbd 不再是 root。
adb root > /dev/null; sleep 3; timeout 120 adb wait-for-device
# 新裝的 App 會由系統補套 overlay；等套完再啟動，避免 Activity 重建（SPEC-047 第 10 節）。
sleep 30
# 第一次啟動解素材；等素材解完、遊戲畫出首幀再收掉，之後各情境都沿用已解的素材。
adb logcat -c
adb shell am start -W -n "$APP/.MainActivity" > "$OUT/first-start.txt" 2>&1
for _ in $(seq 1 180); do
  adb logcat -d -s kol:I | grep -q '素材已解到\|沿用已解的素材' && break
  sleep 2
done
sleep 20
adb logcat -d > "$OUT/first-start-logcat.txt" 2>&1
adb shell am force-stop "$APP"

status=0
for spec in "$@"; do
  IFS=: read -r name base <<< "$spec"
  args=(android --apk-dir "$APK_DIR" --out "$OUT/$name" --scenario "${name%%-*}")
  [ -n "${base:-}" ] && args+=(--base "/fixtures/$base")
  emu_dismiss_anr "before-$name"
  python3 -I "$(dirname "$0")/verify_touch.py" "${args[@]}" || status=1
  adb shell am force-stop "$APP"
done
adb logcat -d > "$OUT/logcat-final.txt" 2>&1
echo "DONE $OUT status=$status"
exit $status
