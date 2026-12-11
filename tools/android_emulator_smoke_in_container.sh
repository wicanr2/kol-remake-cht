#!/usr/bin/env bash
# Docker 限定（kol-android 映像，--device /dev/kvm）：在模擬器安裝 APK、啟動並定時擷取畫面
# （SPEC-047 第 9 節）。由 tools/android_emulator_smoke.sh 呼叫，模擬器與 adb 都在本容器內。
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
AVD="$OUT.avd"
export HOME=/tmp ANDROID_USER_HOME="$AVD/home" ANDROID_AVD_HOME="$AVD/avd" ANDROID_EMULATOR_HOME="$AVD/home"
mkdir -p "$ANDROID_AVD_HOME"

echo no | avdmanager create avd -n kol -k "system-images;android-35;google_apis;x86_64" -d pixel_6 --force \
  > "$OUT/avdmanager.txt" 2>&1
cfg=$ANDROID_AVD_HOME/kol.avd/config.ini
sed -i -E '/^hw\.(lcd\.width|lcd\.height|lcd\.density|keyboard|ramSize|gpu\.enabled|gpu\.mode)=/d' "$cfg"
printf '%s\n' "hw.lcd.width=$WIDTH" "hw.lcd.height=$HEIGHT" "hw.lcd.density=$DENSITY" \
  "hw.keyboard=yes" "hw.ramSize=3072" "hw.gpu.enabled=yes" "hw.gpu.mode=swiftshader_indirect" >> "$cfg"
cp "$cfg" "$OUT/avd-config.ini"

emulator -avd kol -no-window -no-audio -no-boot-anim -no-snapshot -no-metrics \
  -gpu swiftshader_indirect -accel on -cores 2 -memory 3072 > "$OUT/emulator.log" 2>&1 &
EMU=$!
cleanup() {
  adb emu kill > /dev/null 2>&1 || true
  sleep 3
  kill "$EMU" 2> /dev/null || true
  wait "$EMU" 2> /dev/null || true
  adb kill-server > /dev/null 2>&1 || true
  rm -rf "$AVD"
}
trap cleanup EXIT

booted() { [ "$(adb shell getprop sys.boot_completed 2> /dev/null | tr -d '\r')" = 1 ] && adb shell pm path android > /dev/null 2>&1; }
wait_boot() {
  for _ in $(seq 1 300); do
    if booted; then return 0; fi
    kill -0 "$EMU" 2> /dev/null || { echo "模擬器已結束" >&2; return 1; }
    sleep 2
  done
  echo "等開機逾時" >&2
  return 1
}
adb start-server > /dev/null
timeout 300 adb wait-for-device
wait_boot

# 系統語言：以 root 設定後整機重開，App 讀到的 Locale 就是這個值。
# 只重啟框架時，系統 overlay 會在 App 啟動後才套上，Activity 因此重建，GL context 遺失使 App 結束。
adb root > /dev/null; sleep 3; timeout 120 adb wait-for-device
adb shell setprop persist.sys.locale "$LOCALE"
# 主機負載高時系統 UI 會出現「沒有回應」對話框蓋住畫面；測試機關閉錯誤對話框（重開後仍有效）。
adb shell settings put global hide_error_dialogs 1
adb reboot
sleep 10
timeout 300 adb wait-for-device
wait_boot
# 開機完成後系統還會套 overlay（手勢導覽列），套上時已開的 Activity 會重建，
# Ebitengine 遇到 GL context 遺失就結束程序。等 overlay 啟用後再穩定一段時間才裝 App。
for _ in $(seq 1 150); do
  adb shell cmd overlay list 2> /dev/null | tr -d '\r' | grep -q '^\[x\] com.android.internal.systemui.navbar.gestural$' && break
  sleep 2
done
sleep 60
adb shell cmd overlay list > "$OUT/overlays.txt" 2>&1 || true
{
  echo "persist.sys.locale=$(adb shell getprop persist.sys.locale | tr -d '\r')"
  echo "ro.build.version.sdk=$(adb shell getprop ro.build.version.sdk | tr -d '\r')"
  adb shell wm size | tr -d '\r'
  adb shell wm density | tr -d '\r'
  echo "hide_error_dialogs=$(adb shell settings get global hide_error_dialogs | tr -d '\r')"
} > "$OUT/device.txt"

# 主機負載高時系統 UI 偶爾 ANR，hide_error_dialogs 擋不住它的對話框；焦點在 ANR 視窗時按返回（等候）關掉。
dismiss_anr() {
  if adb shell dumpsys window 2> /dev/null | grep -E 'mCurrentFocus' | grep -q 'Application Not Responding'; then
    echo "$1 關閉 ANR 對話框" >> "$OUT/anr.txt"
    adb shell input keyevent KEYCODE_BACK
    sleep 3
  fi
}

adb logcat -c
adb install -r "$APK" > "$OUT/install.txt" 2>&1
# 新裝的 App 會由系統補套主題與導覽列 overlay；程序已在跑就會收到 ApplicationInfo 更新而重建 Activity，
# GL context 隨之遺失（SPEC-047 第 10 節）。這裡只驗畫面，等 overlay 套完再啟動。
sleep 30
dismiss_anr before-start
adb shell am start -W -n "$APP/.MainActivity" > "$OUT/am-start.txt" 2>&1
elapsed=0
for t in 10 20 30 45 60 90 120; do
  sleep $((t - elapsed)); elapsed=$t
  name=$(printf '%03d' "$t")s
  dismiss_anr "$name"
  adb exec-out screencap -p > "$OUT/shot-$name.png"
done
adb shell pidof "$APP" > "$OUT/pid.txt" 2>&1 || echo "沒有程序" >> "$OUT/pid.txt"
adb shell dumpsys window | grep -E 'mCurrentFocus|mFocusedApp' > "$OUT/focus.txt" 2>&1 || true
adb shell dumpsys meminfo "$APP" > "$OUT/meminfo.txt" 2>&1 || true
adb logcat -d > "$OUT/logcat.txt" 2>&1
echo "DONE $OUT"
