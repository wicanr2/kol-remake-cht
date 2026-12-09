#!/usr/bin/env python3
"""在 Docker/Xvfb 內核對雙語畫面；可擴及七城與既有服務路徑。"""
import argparse
from concurrent.futures import ThreadPoolExecutor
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
p.add_argument('--inputs', type=Path, help='SPEC-040 prepare 產生的 inputs 目錄；加入七城與服務檢查')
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
jobs = [(name, language, args, 0) for language in ('en', 'zh-Hant') for name, args in scenes.items()]
if a.inputs:
    buildings = json.loads((root / 'assets/original-derived-data/town-buildings.json').read_text())
    for town in buildings['towns']:
        for door in town['doors']:
            if door.get('name'):
                number, index = str(town['town']), str(door['index'])
                jobs.append((f'building-{number}-{index}', 'en', [
                    '-scene', 'building', '-building-town', number, '-building-door', index], 0))
    fixtures = {'town-shop': 'shop', 'town-train': 'train', 'town-stable': 'stable',
                'town-scroll': 'hostel', 'quest-take': 'quest-take', 'quest-list': 'quest-list',
                'world-healer': 'party6', 'sheet-outside': 'party6'}
    paths = ['full', 'town', 'town-edge', 'town-leave', 'town-mirror', 'town-recruit', 'town-rest',
             'town-round-trip', 'town-talk', 'world-clock', 'world-road', 'gear-abbey', *fixtures]
    for name in paths:
        plan = json.loads((root / 'docs/verification/player-path' / (name + '.json')).read_text())
        scene, script = plan.get('scene', 'play'), plan['script']
        argv = ['-scene', scene, '-flow-script' if scene == 'flow' else '-play-script', script]
        if name in fixtures:
            source = a.inputs.resolve() / (fixtures[name] + '.json')
            if not source.is_file():
                p.error(f'缺少場景輸入 {source}')
            argv += ['-load', str(source)]
        if plan.get('seed') is not None:
            argv += ['-seed', str(plan['seed'])]
        jobs.append(('path-' + name, 'en', argv, len(script.split())))


def capture(job):
    name, language, args, steps = job
    stem = language + '-' + name
    texts = out / (stem + '-text.jsonl')
    cmd = [str(binary), '-lang', language, '-graphics', 'hd', '-scale', '1',
           '-seed', '1', '-music', 'off', '-text-log', str(texts), *args]
    if steps:
        dest = out / stem
        dest.mkdir()
        shot, trace = dest / f'step-{steps:03d}.png', dest / 'trace.json'
        cmd += ['-shot-dir', str(dest), '-shot-steps', str(steps), '-trace', str(trace)]
        if '-load' in args or name == 'path-town-rest':
            cmd += ['-save', str(dest / 'save.json')]
    else:
        shot = out / (stem + '.png')
        cmd += ['-shot', str(shot)]
    result = subprocess.run(cmd, cwd=root, capture_output=True, text=True, timeout=120)
    (out / (stem + '.log')).write_text(result.stdout + result.stderr)
    rows = [json.loads(line) for line in texts.read_text().splitlines()] if texts.exists() else []
    chinese = [row for row in rows if re.search(r'[\u3400-\u9fff]', row['text'])]
    unresolved = [row for row in rows if re.search(r'\[remake\.|%!|\ufffd', row['text'])]
    check = dict(scene=name, language=language, command=cmd, text_count=len(rows),
                 exit_code=result.returncode, picture=str(shot.relative_to(out)),
                 chinese_text_count=len(chinese), chinese_text=chinese[:10], unresolved=unresolved[:10],
                 passed=result.returncode == 0 and shot.exists() and bool(rows))
    if shot.exists():
        with Image.open(shot) as img:
            check.update(size=list(img.size), sha256=sha(shot))
        check['passed'] &= check['size'] == [1920, 1200]
    if steps:
        states = json.loads(trace.read_text())['steps'] if trace.exists() else []
        check['states'] = len(states)
        check['passed'] &= len(states) == steps + 1
    if language == 'en':
        check['passed'] &= not chinese
    check['passed'] &= not unresolved and 'i18n missing key=' not in result.stderr
    print(stem, 'PASS' if check['passed'] else 'FAIL', flush=True)
    return check


with ThreadPoolExecutor(max_workers=3 if a.inputs else 1) as pool:
    checks = list(pool.map(capture, jobs))

# 英文 EGA 的既有批次入口仍須保持原解析度。
shot = out / 'legacy-english-menu.png'
cmd = [str(binary), '-lang', 'en', '-scene', 'menu', '-shot', str(shot)]
result = subprocess.run(cmd, cwd=root, capture_output=True, text=True, timeout=40)
checks.append(dict(scene='legacy-english-menu', command=cmd, exit_code=result.returncode,
                   passed=result.returncode == 0 and shot.exists() and Image.open(shot).size == (320, 200)))
report = dict(scope='batch-display-sampling; not live-switch or normal-player acceptance',
              binary_sha256=sha(binary), checks=checks,
              passed=all(c['passed'] for c in checks),
              limitations=['本工具檢查畫面文字及腳本重播；即時切換另由真窗工具驗收。'])
(out / 'receipt.json').write_text(json.dumps(report, ensure_ascii=False, indent=2) + '\n')
raise SystemExit(0 if report['passed'] else 1)
