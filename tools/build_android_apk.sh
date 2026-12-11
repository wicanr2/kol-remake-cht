#!/usr/bin/env bash
# Docker 限定（kol-android 映像）：建原貌版 APK（SPEC-047 第 2 期）。
#   ebitenmobile bind → javac → d8 → aapt2 → zipalign → apksigner，不用 Gradle（2026-12-11 選定）。
# 由 tools/build_android.sh 呼叫；/src 唯讀，產物寫到 $1，簽章金鑰放 $3（只留本機）。
set -euo pipefail
[ -f /.dockerenv ] || { echo "只在 Docker 內執行" >&2; exit 2; }
OUT=${1:?輸出目錄}
VERSION=${2:?版本名}
SIGN=${3:?簽章目錄}
JAR=$ANDROID_HOME/platforms/android-35/android.jar
JAVAPKG=io.github.wicanr2.kolremake
test ! -e "$OUT" || { echo "拒絕覆寫 $OUT" >&2; exit 2; }
W="$OUT.work"
chmod -R u+w "$W" 2> /dev/null || true; rm -rf "$W"
mkdir -p "$W" "$OUT" "$SIGN"
# Go 模組快取的檔案是唯讀權限，刪除前先加回寫入權。
trap 'chmod -R u+w "$W" 2> /dev/null; rm -rf "$W"' EXIT
# gomobile 把 Go 註解抄進產生的 Java；容器預設 POSIX 語系，javac 會用 US-ASCII 讀而失敗。
export LC_ALL=C.UTF-8 JAVA_TOOL_OPTIONS=-Dfile.encoding=UTF-8

# 1. 原始碼副本：ebitenmobile 以 -mod=mod 解析模組，不寫回唯讀的 /src。
mkdir -p "$W/src"
cp -a /src/go.mod /src/go.sum /src/cmd /src/internal /src/mobile "$W/src/"
cp -a /go/pkg/mod "$W/mod"
export GOMODCACHE="$W/mod" GOCACHE="$W/gocache" GOPATH="$W/gopath" GOPROXY=off GOSUMDB=off \
       GOFLAGS='-mod=mod -p=2' GOTOOLCHAIN=local GOWORK=off
cd "$W/src"
ebitenmobile bind -target android/arm64,android/amd64 -androidapi 21 -javapkg "$JAVAPKG" \
  -ldflags "-X github.com/wicanr2/kol-remake-cht/internal/game.buildVersion=$VERSION" \
  -o "$W/kol.aar" ./mobile
diff -u /src/go.mod go.mod > "$OUT/go.mod.diff" || true
diff -u /src/go.sum go.sum > "$OUT/go.sum.diff" || true

# 2. 素材：與純 EGA 完整版同一份清單，逐檔雜湊核對。
python3 -B /src/tools/stage_android_assets.py --out "$W/assets" > "$OUT/assets.json"

# 3. Java 外殼與 AAR 的類別轉成 dex。
mkdir -p "$W/aar" "$W/classes" "$W/dex" "$W/pkg/lib"
unzip -q "$W/kol.aar" -d "$W/aar"
mapfile -t sources < <(find /src/android/java -name '*.java' | sort)
javac -source 8 -target 8 -Xlint:-options -encoding UTF-8 -bootclasspath "$JAR" \
  -classpath "$W/aar/classes.jar" -d "$W/classes" "${sources[@]}"
mapfile -t classes < <(find "$W/classes" -name '*.class' | sort)
d8 --release --min-api 21 --lib "$JAR" --output "$W/dex" "${classes[@]}" "$W/aar/classes.jar"

# 4. 組 APK：manifest 與素材交給 aapt2，再放進 dex 與兩種架構的 .so。
aapt2 link -o "$W/base.apk" -I "$JAR" --manifest /src/android/AndroidManifest.xml \
  --min-sdk-version 21 --target-sdk-version 35 \
  --version-code "${KOL_ANDROID_VERSION_CODE:-1}" --version-name "$VERSION" -A "$W/assets"
cp "$W/dex/classes.dex" "$W/pkg/"
cp -a "$W/aar/jni/." "$W/pkg/lib/"
(cd "$W/pkg" && zip -qr -X "$W/base.apk" classes.dex lib)
zipalign -p -f 4 "$W/base.apk" "$W/aligned.apk"

# 5. 本機側載簽章。金鑰第一次在容器內產生，之後沿用，才能覆蓋安裝。
if [ ! -f "$SIGN/kol-local.keystore" ]; then
  (umask 077 && head -c 24 /dev/urandom | base64 > "$SIGN/password.txt")
  keytool -genkeypair -keystore "$SIGN/kol-local.keystore" -storetype PKCS12 \
    -storepass:file "$SIGN/password.txt" -keypass:file "$SIGN/password.txt" \
    -alias kol -keyalg RSA -keysize 3072 -validity 10000 \
    -dname "CN=kol-remake-cht local sideload" > /dev/null
fi
apksigner sign --ks "$SIGN/kol-local.keystore" --ks-pass "file:$SIGN/password.txt" \
  --ks-key-alias kol --out "$OUT/kol-ega.apk" "$W/aligned.apk"
apksigner verify --verbose --print-certs "$OUT/kol-ega.apk" > "$OUT/apksigner-verify.txt"
zipalign -c -p 4 "$OUT/kol-ega.apk"
unzip -l "$OUT/kol-ega.apk" > "$OUT/apk-contents.txt"
aapt2 dump badging "$OUT/kol-ega.apk" > "$OUT/badging.txt"

sha() { sha256sum "$1" | cut -d' ' -f1; }
cat > "$OUT/build.json" <<EOF
{
  "schema": "kol-android-build/1",
  "spec": "docs/spec/047-android-touch.md",
  "version": "$VERSION",
  "theme": "ega",
  "image": "${KOL_ANDROID_IMAGE:-unknown}",
  "source_commit": "${KOL_SOURCE_COMMIT:-unknown}",
  "apk_sha256": "$(sha "$OUT/kol-ega.apk")",
  "apk_bytes": $(stat -c %s "$OUT/kol-ega.apk"),
  "aar_sha256": "$(sha "$W/kol.aar")",
  "abis": ["arm64-v8a", "x86_64"],
  "min_sdk": 21,
  "target_sdk": 35,
  "javapkg": "$JAVAPKG",
  "sdk_installed_sha256": "$(sha /opt/kol-android-sdk-installed.txt)",
  "go_mod_changed": $([ -s "$OUT/go.mod.diff" ] && echo true || echo false),
  "go_sum_changed": $([ -s "$OUT/go.sum.diff" ] && echo true || echo false),
  "rights": "含原作衍生素材，只留本機側載；不上傳、不建 Release"
}
EOF
echo "APK $OUT/kol-ega.apk"
