#!/usr/bin/env bash
# 在 kol-android 映像內建原貌版 APK（SPEC-047 第 2 期）。全程無網路。
# 產物與簽章金鑰都在 build/android/（不進 Git）；含原作衍生素材，只留本機側載。
#   tools/build_android.sh <輸出目錄名> [版本名]
set -euo pipefail
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
IMAGE=${KOL_ANDROID_IMAGE:-kol-android:1.26.7-ebiten2.9.9-sdk35-20261211-r1}
NAME=${1:?輸出目錄名，例如 dev-20261211}
VERSION=${2:-development}
case "$NAME" in */*|.*|'') echo "輸出目錄名不可含路徑" >&2; exit 2 ;; esac
mkdir -p "$REPO_ROOT/build/android"
test -d "$REPO_ROOT/build/android" && test ! -e "$REPO_ROOT/build/android/$NAME"
test -d "$REPO_ROOT/assets/original-derived-data" || { echo "缺 assets/original-derived-data（本機抽取）" >&2; exit 2; }
COMMIT=$(git -C "$REPO_ROOT" rev-parse HEAD)
[ -z "$(git -C "$REPO_ROOT" status --porcelain -- cmd internal mobile android go.mod go.sum)" ] || COMMIT="$COMMIT+dirty"
exec timeout "${T:-3600}" docker run --rm --network none --memory 6g --cpus 2 --pids-limit 1024 \
  --log-opt max-size=10m --log-opt max-file=3 -u "$(id -u):$(id -g)" -e HOME=/tmp \
  -e KOL_ANDROID_IMAGE="$IMAGE" -e KOL_SOURCE_COMMIT="$COMMIT" \
  -v "$REPO_ROOT:/src:ro" -v "$REPO_ROOT/build/android:/out" \
  --tmpfs "/tmp:exec,uid=$(id -u),gid=$(id -g),size=512m" \
  "$IMAGE" bash /src/tools/build_android_apk.sh "/out/$NAME" "$VERSION" /out/signing
