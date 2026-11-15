#!/usr/bin/env python3
"""在 Docker/Xvfb 內抽樣英文 HD 與繁中畫面，保留命令、文字與雜湊。"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess

from PIL import Image

p = argparse.ArgumentParser(description=__doc__)
p.add_argument('--root', type=Path, required=True)
p.add_argument('--bin', type=Path, required=True)
p.add_argument('--out', type=Path, required=True)
a = p.parse_args()
assert Path('/.dockerenv').exists(), '必須在 Docker 內執行'
root, binary, out = a.root.resolve(), a.bin.resolve(), a.out.resolve()
assert not out.exists(), '輸出必須為新目錄'
out.mkdir()
assert out.stat().st_uid == os.getuid()
sha = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
scenes = {
    'contents': ['-scene', 'contents'],
    'menu': ['-scene', 'menu'],
    'roster': ['-scene', 'roster'],
    'creation': ['-scene', 'script', '-script', 't e s t RET RET RET RET'],
    'portrait': ['-scene', 'script', '-script', 'z e d RET RET RET RET DOWN RET'],
    'inn': ['-scene', 'inn'],
    'town': ['-scene', 'outdoor'],
    'smith': ['-scene', 'building', '-building-town', '7', '-building-door', '12'],
    'shop': ['-scene', 'building', '-building-town', '7', '-building-door', '5'],
    'sheet': ['-scene', 'play', '-play-script', 'L R RET SPACE > RET'],
    'items': ['-scene', 'play', '-play-script', 'L R RET SPACE > RET > RET'],
    'world': ['-scene', 'world'],
}
checks = []
for language in ('en', 'zh-Hant'):
    for name, args in scenes.items():
        stem = language + '-' + name
        shot, texts = out / (stem + '.png'), out / (stem + '-text.jsonl')
        cmd = [str(binary), '-lang', language, '-graphics', 'hd', '-scale', '1',
               '-seed', '1', '-music', 'off', '-text-log', str(texts),
               *args, '-shot', str(shot)]
        result = subprocess.run(cmd, cwd=root, capture_output=True, text=True, timeout=50)
        (out / (stem + '.log')).write_text(result.stdout + result.stderr)
        rows = [json.loads(x) for x in texts.read_text().splitlines()] if texts.exists() else []
        chinese = [row for row in rows if re.search(r'[\u3400-\u9fff]', str(row))]
        check = dict(scene=name, language=language, command=cmd,
                     exit_code=result.returncode, picture=shot.name,
                     chinese_text_count=len(chinese), chinese_text=chinese[:10],
                     passed=result.returncode == 0 and shot.exists())
        if shot.exists():
            check.update(size=list(Image.open(shot).size), sha256=sha(shot))
            check['passed'] &= check['size'] == [1920, 1200]
        if language == 'en':
            check['passed'] &= not chinese
        check['passed'] &= 'i18n missing key=' not in result.stderr
        checks.append(check)
        print(stem, 'PASS' if check['passed'] else 'FAIL', flush=True)

# 英文 EGA 的既有批次入口仍須保持原解析度。
shot = out / 'legacy-english-menu.png'
cmd = [str(binary), '-lang', 'en', '-scene', 'menu', '-shot', str(shot)]
result = subprocess.run(cmd, cwd=root, capture_output=True, text=True, timeout=40)
checks.append(dict(scene='legacy-english-menu', command=cmd, exit_code=result.returncode,
                   passed=result.returncode == 0 and shot.exists() and Image.open(shot).size == (320, 200)))
report = dict(scope='batch-display-sampling; not live-switch or normal-player acceptance',
              binary_sha256=sha(binary), checks=checks,
              passed=all(c['passed'] for c in checks),
              limitations=['尚未驗收即時語言切換、字級、工具列原型、全動態分支與跨平台真機'])
(out / 'receipt.json').write_text(json.dumps(report, ensure_ascii=False, indent=2) + '\n')
raise SystemExit(0 if report['passed'] else 1)
