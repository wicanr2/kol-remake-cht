#!/usr/bin/env bash
# Docker 限定（kol-android 映像，--device /dev/kvm）：在模擬器安裝 APK、啟動並定時擷取畫面
# （SPEC-047 第 9 節）。由 tools/android_emulator_smoke.sh 呼叫，模擬器與 adb 都在本容器內。
# 開機、語言與 overlay 的等待寫在 tools/android_emulator_lib.sh。
set -euo pipefail
[ -f /.dockerenv ] || { echo "只在 Docker 內執行" >&2; exit 2; }
APK=${1:?APK}
OUT=${2:?輸出目錄}
LOCALE=${3:-zh-TW}
WIDTH=${4:-1080}
HEIGHT=${5:-2400}
DENSITY=${6:-420}
APP=io.github.wicanr2.kolremake.app
test -f "$APK"
test ! -e "$OUT" || { echo "拒絕覆寫 $OUT" >&2; exit 2; }
mkdir -p "$OUT"
. "$(dirname "$0")/android_emulator_lib.sh"
emu_boot

adb logcat -c
adb install -r "$APK" > "$OUT/install.txt" 2>&1
# 新裝的 App 會由系統補套主題與導覽列 overlay；程序已在跑就會收到 ApplicationInfo 更新而重建 Activity，
# GL context 隨之遺失（SPEC-047 第 10 節）。這裡只驗畫面，等 overlay 套完再啟動。
sleep 30
emu_dismiss_anr before-start
adb shell am start -W -n "$APP/.MainActivity" > "$OUT/am-start.txt" 2>&1
elapsed=0
for t in 10 20 30 45 60 90 120; do
  sleep $((t - elapsed)); elapsed=$t
  name=$(printf '%03d' "$t")s
  emu_dismiss_anr "$name"
  adb exec-out screencap -p > "$OUT/shot-$name.png"
done
adb shell pidof "$APP" > "$OUT/pid.txt" 2>&1 || echo "沒有程序" >> "$OUT/pid.txt"
adb shell dumpsys window | grep -E 'mCurrentFocus|mFocusedApp' > "$OUT/focus.txt" 2>&1 || true
adb shell dumpsys meminfo "$APP" > "$OUT/meminfo.txt" 2>&1 || true
adb logcat -d > "$OUT/logcat.txt" 2>&1
echo "DONE $OUT"
