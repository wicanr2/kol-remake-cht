#!/usr/bin/env bash
# 在 Docker 內以 KVM 跑 Android 模擬器，安裝原貌版 APK 並定時擷取畫面（SPEC-047 第 9 節）。
# 無網路；只用自己的 --rm 容器。產物寫到 build/android/<APK 目錄>/<執行名>/。
#   tools/android_emulator_smoke.sh <APK 目錄名> <執行名> [語言 zh-TW] [寬 1080] [高 2400] [dpi 420]
set -euo pipefail
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
IMAGE=${KOL_ANDROID_IMAGE:-kol-android:1.26.7-ebiten2.9.9-sdk35-20261211-r1}
BUILD=${1:?APK 目錄名}
RUN=${2:?執行名}
shift 2
for n in "$BUILD" "$RUN"; do case "$n" in */*|.*|'') echo "名稱不可含路徑" >&2; exit 2 ;; esac; done
DIR="$REPO_ROOT/build/android/$BUILD"
test -f "$DIR/kol-ega.apk" && test ! -e "$DIR/$RUN"
test -c /dev/kvm
exec timeout "${T:-1800}" docker run --rm --network none \
  --device /dev/kvm --group-add "$(stat -c %g /dev/kvm)" \
  --memory 6g --cpus 3 --pids-limit 2048 --log-opt max-size=10m --log-opt max-file=3 \
  -u "$(id -u):$(id -g)" -e HOME=/tmp \
  -v "$REPO_ROOT/tools:/tools:ro" -v "$DIR:/work" \
  --tmpfs "/tmp:exec,uid=$(id -u),gid=$(id -g),size=512m" \
  "$IMAGE" bash /tools/android_emulator_smoke_in_container.sh /work/kol-ega.apk "/work/$RUN" "$@"
