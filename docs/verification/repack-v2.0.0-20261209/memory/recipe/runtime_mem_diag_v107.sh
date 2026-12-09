#!/usr/bin/env bash
set -uo pipefail
K=/home/anr2/cht/kol; W=$K/workplace/v2.0.0-20261209; P=$W/diag-rt-v107; D=$K/dist-all/v.1.0.7-20261024
U="$(id -u):$(id -g)"
COMMON=(--rm --pull never --network none --log-opt max-size=10m --log-opt max-file=3 -u "$U" -e HOME=/tmp)
test ! -e $P || { echo "diag-rt 已存在"; exit 2; }
mkdir -p $P/smoke
docker run -d "${COMMON[@]}" --name kol-v107-diag-audio --init --memory 512m --cpus 1 --pids-limit 64 \
  -v "$K:/src:ro" -v "$P:/out" --tmpfs "/tmp:exec,uid=$(id -u),gid=$(id -g),size=64m" \
  kol-media:1.26.7-ebiten2.9.9-20261209-r1 bash /src/tools/capture_wine_audio.sh
for i in $(seq 1 100); do test -f $P/smoke/wine-audio-ready && break; sleep .2; done
test -S $P/smoke/wine-pulse/native || { echo "音訊未就緒"; exit 3; }
timeout 3000 docker run "${COMMON[@]}" --name kol-v107-diag-windows --init --memory 8g --memory-swap 8g --cpus 3 --pids-limit 512 \
  -v "$K:/src:ro" -v "/tmp/claude-1000/s/107979022682/scratchpad/verifier-head:/vh:ro" -v "$D:/out:ro" -v "$P:/work" -v "$W:/w:ro" --tmpfs "/tmp:exec,uid=$(id -u),gid=$(id -g),size=3g" \
  kol-wine-verify:ubuntu-noble-20261209-r2 bash -c '
    ( while true; do
        kol=0; for p in /proc/[0-9]*; do [ "$(cat $p/comm 2>/dev/null)" = kol.exe ] && kol=$(awk "/^VmRSS:/{print \$2*1024}" $p/status 2>/dev/null); done
        echo "$(date +%s.%N) $(awk "/^(anon|shmem|file) /{printf \"%s=%s \", \$1, \$2}" /sys/fs/cgroup/memory.stat) kol=$kol"
        sleep .5
      done ) > /work/mem-samples.txt &
    s=$!
    python3 -B /vh/verify_full_variants_runtime.py --platform windows --resume-save /w/resume-save.json; rc=$?
    kill $s; { echo "exit=$rc"; cat /sys/fs/cgroup/memory.events; echo "peak=$(cat /sys/fs/cgroup/memory.peak)"; } > /work/memory.txt; exit $rc' \
  > $P/runtime-windows.log 2>&1
echo "windows exit=$? $(date +%T)"
touch $P/smoke/wine-audio-done; timeout 60 docker wait kol-v107-diag-audio >/dev/null
cat $P/memory.txt
awk '{for(i=2;i<=NF;i++){split($i,kv,"="); if(kv[2]+0>m[kv[1]]) m[kv[1]]=kv[2]+0}} END {for(k in m) printf "%s 峰值 %.2f GiB\n", k, m[k]/2^30}' $P/mem-samples.txt
awk '{split($2,a,"=");split($3,b,"=");split($4,c,"=");split($5,d,"="); t=a[2]+b[2]; if(t>m){m=t; line=$0}} END {print "anon+shmem 最高時:", line}' $P/mem-samples.txt
