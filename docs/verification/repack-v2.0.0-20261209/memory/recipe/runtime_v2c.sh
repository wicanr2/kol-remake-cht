#!/usr/bin/env bash
# V2.0 正式執行驗證：/tmp 綁磁碟目錄（解壓封包不計入 cgroup 的 shmem），4 GiB 無交換，Linux 與 Windows 依序執行。
set -uo pipefail
K=/home/anr2/cht/kol; W=$K/workplace/v2.0.0-20261209; P=$W/pkg; D=$K/dist-all/v.2.0.0-20261209
U="$(id -u):$(id -g)"
COMMON=(--rm --pull never --network none --log-opt max-size=10m --log-opt max-file=3 -u "$U" -e HOME=/tmp)
ls $P | grep -E '^(linux|windows)-(runtime|ega|asound)' && { echo "pkg 已有執行輸出"; exit 2; }
for t in linux windows; do test ! -e $W/rt-tmp-$t || { echo "rt-tmp-$t 已存在"; exit 2; }; mkdir $W/rt-tmp-$t; done
mkdir -p $P/smoke
docker run -d "${COMMON[@]}" --name kol-v2-audio --init --memory 512m --cpus 1 --pids-limit 64 \
  -v "$K:/src:ro" -v "$P:/out" --tmpfs "/tmp:exec,uid=$(id -u),gid=$(id -g),size=64m" \
  kol-media:1.26.7-ebiten2.9.9-20261209-r1 bash /src/tools/capture_wine_audio.sh
for i in $(seq 1 100); do test -f $P/smoke/wine-audio-ready && break; sleep .2; done
test -S $P/smoke/wine-pulse/native || { echo "音訊未就緒"; docker logs kol-v2-audio; exit 3; }
echo "audio ready $(date +%T) load $(cut -d' ' -f1-3 /proc/loadavg)"
timeout 3000 docker run "${COMMON[@]}" --name kol-v2-linux --init --memory 4g --memory-swap 4g --cpus 3 --pids-limit 512 \
  -v "$K:/src:ro" -v "$D:/out:ro" -v "$P:/work" -v "$W:/w:ro" -v "$W/rt-tmp-linux:/tmp" \
  kol-media:1.26.7-ebiten2.9.9-20261209-r1 python3 -B /src/tools/verify_full_variants_runtime.py --platform linux --resume-save /w/resume-save.json \
  > $W/runtime-linux.log 2>&1
echo "linux exit=$? $(date +%T) load $(cut -d' ' -f1-3 /proc/loadavg)"
timeout 3000 docker run "${COMMON[@]}" --name kol-v2-windows --init --memory 4g --memory-swap 4g --cpus 3 --pids-limit 512 \
  -v "$K:/src:ro" -v "$D:/out:ro" -v "$P:/work" -v "$W:/w:ro" -v "$W/rt-tmp-windows:/tmp" \
  kol-wine-verify:ubuntu-noble-20261209-r2 python3 -B /src/tools/verify_full_variants_runtime.py --platform windows --resume-save /w/resume-save.json \
  > $W/runtime-windows.log 2>&1
echo "windows exit=$? $(date +%T)"
touch $P/smoke/wine-audio-done
timeout 60 docker wait kol-v2-audio; echo "audio done $(date +%T)"
ls -la $P/smoke/windows-audio.wav
grep -E 'RUNTIME|Error' $W/runtime-linux.log $W/runtime-windows.log | cut -c1-200
for t in linux windows; do jq -c '{memory_limit, memory_peak, memory_events}' $P/$t-runtime.json 2>/dev/null; done
