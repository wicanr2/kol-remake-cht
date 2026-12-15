#!/usr/bin/env bash
# 在 Docker 內以 KVM 跑 Android 模擬器，逐項點按 SPEC-047 第 3 節的觸控路徑（第 3 期閘門）。
# 無網路；只用自己的 --rm 容器。產物寫到 build/android/<APK 目錄>/<執行名>/（含原作衍生畫面，只留本機）。
#   tools/android_touch_verify.sh <APK 目錄名> <執行名> <夾具目錄> <語言> <寬> <高> <dpi> <情境規格...>
# 情境規格見 tools/android_touch_verify_in_container.sh；夾具目錄唯讀掛載，存檔路徑相對於它。
set -euo pipefail
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
IMAGE=${KOL_ANDROID_IMAGE:-kol-android:1.26.7-ebiten2.9.9-sdk35-20261211-r1}
BUILD=${1:?APK 目錄名}
RUN=${2:?執行名}
FIXTURES=${3:?夾具目錄}
shift 3
for n in "$BUILD" "$RUN"; do case "$n" in */*|.*|'') echo "名稱不可含路徑" >&2; exit 2 ;; esac; done
DIR="$REPO_ROOT/build/android/$BUILD"
FIXTURES=$(cd "$FIXTURES" && pwd)
test -f "$DIR/kol-ega.apk" && test ! -e "$DIR/$RUN" && test -d "$FIXTURES"
test -c /dev/kvm
exec timeout "${T:-7200}" docker run --rm --network none \
  --device /dev/kvm --group-add "$(stat -c %g /dev/kvm)" \
  --memory 6g --cpus 3 --pids-limit 2048 --log-opt max-size=10m --log-opt max-file=3 \
  -u "$(id -u):$(id -g)" -e HOME=/tmp \
  -v "$REPO_ROOT/tools:/tools:ro" -v "$DIR:/work" -v "$FIXTURES:/fixtures:ro" \
  --tmpfs "/tmp:exec,uid=$(id -u),gid=$(id -g),size=512m" \
  "$IMAGE" bash /tools/android_touch_verify_in_container.sh /work "/work/$RUN" "$@"
