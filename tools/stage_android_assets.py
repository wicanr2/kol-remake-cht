#!/usr/bin/env python3
"""Docker 限定：備妥 APK 的 assets/kol/，素材與純 EGA 完整版同一份清單（SPEC-047 第 2 期）。

沿用 repack_full_variants 的選取與逐檔雜湊核對，HD 素材不放（D9）。另寫素材清單
kol-android-assets.tsv，每行「SHA-256<TAB>位元組<TAB>相對路徑」，App 啟動時由 Go 端逐檔核對。
"""
import argparse
import hashlib
import json
from pathlib import Path
import sys

sys.path.insert(0, str(Path(__file__).resolve().parent))
import repack_full_variants as full  # noqa: E402

LIST = 'kol-android-assets.tsv'


def sha(path):
    with path.open('rb') as stream:
        return hashlib.file_digest(stream, 'sha256').hexdigest()


def main():
    assert Path('/.dockerenv').exists(), '只在 Docker 內執行'
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--out', type=Path, required=True, help='新的輸出目錄；底下建立 kol/')
    a = p.parse_args()
    assert not a.out.exists(), '拒絕覆寫'
    rows = full.resource_inputs(full.RESOURCE_BASELINE, 'ega')
    assert rows and not any(r['path'].startswith('assets/hd/') for r in rows)
    base = a.out / 'kol'
    base.mkdir(parents=True)
    full.stage_resources(base, rows)
    files = sorted(p for p in base.rglob('*') if p.is_file())
    assert all(p.name != LIST for p in files)
    lines = [f'{sha(p)}\t{p.stat().st_size}\t{p.relative_to(base).as_posix()}' for p in files]
    (base / LIST).write_text('\n'.join(lines) + '\n', encoding='utf-8')
    summary = dict(schema='kol-android-assets/1', theme='ega', files=len(files),
                   bytes=sum(p.stat().st_size for p in files), list_sha256=sha(base / LIST),
                   baseline=str(full.RESOURCE_BASELINE.relative_to(full.ROOT)))
    print(json.dumps(summary, ensure_ascii=False))


if __name__ == '__main__':
    main()
