#!/usr/bin/env python3
"""SPEC-047 第 3 期：把 tools/verify_touch.py 各情境的收據彙整成一份總收據。

只在 Docker 內執行。每一趟（一種螢幕）是一個目錄，底下每個情境一個子目錄，各有 receipt.json
與逐步截圖。總收據列出第 3 節每一列由哪幾步驗到、每一趟每一步的結果與截圖 SHA-256，
並把指定的幾張截圖複製到輸出目錄當示意。

  python3 -I tools/touch_verify_receipt.py --apk-dir build/android/<名> \\
      --run zh-20x9=<趟目錄> --log zh-20x9=<主機紀錄> ... \\
      --shot zh-20x9:arena:bet-0 ... --out docs/verification/android-touch-<日期>
"""
import argparse
import hashlib
import json
import re
import shutil
from pathlib import Path

sha = lambda path: hashlib.sha256(Path(path).read_bytes()).hexdigest()

# 第 3 節的每一列（以及第 2 節的手勢與系統鍵）由哪幾個情境步驟驗到。步驟名稱見 verify_touch.py。
ROWS = [
    ('目錄頁 5、6', [('book', 'contents-6'), ('book', 'contents-5')]),
    ('角色選項、選隊長的 ESC（返回鍵）', [('book', 'select-back'), ('book', 'menu-back')]),
    ('選要編輯的角色：列可點、返回鍵', [('book', 'editpick-row2-preview'), ('book', 'editpick-back'),
                          ('book', 'editpick-open')]),
    ('建角的種族、副選項、職業、屬性、圖像', [('book', 'race-elf-preview'), ('book', 'race-elf'),
                             ('book', 'secondary-first'), ('book', 'profession-first'),
                             ('book', 'stats-accept-preview'), ('book', 'stats-accept'),
                             ('book', 'picture-down'), ('book', 'picture-up'), ('book', 'picture-accept')]),
    ('建角名字（遊戲內鍵盤）', [('book', 'name-A'), ('book', 'name-bs'), ('book', 'name-space'), ('book', 'name-ok')]),
    ('法術名稱（遊戲內鍵盤）', [('spell', 'name-field'), ('spell', 'name-N'), ('spell', 'name-ok')]),
    ('MOUTH 問話（遊戲內鍵盤）', [('book', 'inn-mouth'), ('book', 'mouth-E'), ('book', 'mouth-bs'), ('book', 'mouth-ok')]),
    ('刪除角色：列可點、確認窗是／否', [('book', 'delete-pick'), ('book', 'delete-no'), ('book', 'delete-yes')]),
    ('圖像編輯器 y、n、d、u、c、ESC', [('book', 'editor-canvas-mode'), ('book', 'editor-pen-down'),
                             ('book', 'editor-pen-up'), ('book', 'editor-tools-mode'),
                             ('book', 'editor-exit'), ('book', 'editor-save-no')]),
    ('訓練要練幾點 1–5', [('town', 'train-1'), ('town', 'train-ok')]),
    ('資料頁與物品頁換人、物品頁「給誰」', [('town', 'portrait-1'), ('town', 'sheet-switch-2'), ('town', 'give-to-1')]),
    ('賭場金額 0–9、退格', [('arena', 'bet-5'), ('arena', 'bet-0'), ('arena', 'bet-9-ignored'),
                    ('arena', 'bet-bs'), ('arena', 'bet-ok')]),
    ('戰鬥「要逃跑嗎」「要撿嗎」', [('battle', 'r1-flee-no'), ('battle', 'r3-answer-11-N'), ('battle', 'r4-flee-yes')]),
    ('戰鬥法術選部位 1–6', [('battle', 'r2-answer-12-1')]),
    ('☰ 選單與返回鍵（D7）', [('book', 'menu-open'), ('book', 'menu-close-by-back'),
                       ('book', 'inn-back-opens-menu'), ('book', 'inn-back-closes-menu')]),
    ('長按等於空白鍵（D6）', [('book', 'inn-long-press')]),
    ('上下滑等於滾輪', [('book', 'select-swipe-up'), ('book', 'select-swipe-down')]),
    ('地圖點一下走一步、按住連走（D3）', [('book', 'walk-hold-L'), ('town', 'walk-to-door'),
                            ('spell', 'walk-left'), ('battle', 'walk-east')]),
]


def load_run(path, log):
    out = {}
    retries = {}
    if log:
        for line in Path(log).read_text(errors='replace').splitlines():
            m = re.match(r'RETRY (\S+)', line)
            if m:
                retries[m.group(1)] = retries.get(m.group(1), 0) + 1
    for receipt in sorted(Path(path).glob('*/receipt.json')):
        d = json.loads(receipt.read_text())
        steps = [dict(step=s['step'], name=s['name'], check=s['check'], scene=s.get('scene'),
                      seconds=s.get('seconds'), fps=(s.get('touch') or {}).get('fps'),
                      screenshot=s.get('screenshot', {}).get('sha256'))
                 for s in d['steps']]
        out[d['scenario']] = dict(
            status=d['status'], tool_sha256=d['tool_sha256'], started=d['started'], finished=d.get('finished'),
            device=d.get('device'), fixture=d.get('fixture'), ready_seconds=d.get('ready_seconds'),
            result=d.get('result'), error=d.get('error'), steps=steps,
            retried_steps={s['name']: retries[s['name']] for s in steps if s['name'] in retries},
            dir=receipt.parent)
    return out


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument('--apk-dir', type=Path, required=True)
    p.add_argument('--run', action='append', required=True, help='標籤=趟目錄')
    p.add_argument('--log', action='append', default=[], help='標籤=主機紀錄（讀 RETRY 行）')
    p.add_argument('--shot', action='append', default=[], help='標籤:情境:步驟名')
    p.add_argument('--date', required=True)
    p.add_argument('--out', type=Path, required=True)
    a = p.parse_args()
    assert Path('/.dockerenv').exists(), '只在 Docker 內執行'
    logs = dict(x.split('=', 1) for x in a.log)
    runs = {}
    for spec in a.run:
        label, path = spec.split('=', 1)
        runs[label] = load_run(path, logs.get(label))
    build = json.loads((a.apk_dir / 'build.json').read_text())
    apk_sha = sha(a.apk_dir / 'kol-ega.apk')
    assert apk_sha == build['apk_sha256']

    tools = {d['tool_sha256'] for r in runs.values() for d in r.values()}
    assert len(tools) == 1, '各情境的 verify_touch.py 版本不同：%r' % tools
    rows, passed = [], True
    for label, refs in ROWS:
        per = {}
        for run, scenarios in runs.items():
            got = []
            for scenario, step in refs:
                s = scenarios.get(scenario)
                hit = [x for x in (s or {}).get('steps', []) if x['name'] == step]
                got.append(dict(scenario=scenario, step=step,
                                check=hit[0]['check'] if hit else 'MISSING',
                                number=hit[0]['step'] if hit else None))
            per[run] = dict(status='PASS' if all(g['check'] == 'PASS' for g in got) else 'FAIL', steps=got)
            passed &= per[run]['status'] == 'PASS'
        rows.append(dict(row=label, runs=per))

    a.out.mkdir(parents=True, exist_ok=True)
    shots = []
    for spec in a.shot:
        label, scenario, step = spec.split(':', 2)
        s = runs[label][scenario]
        hit = [x for x in s['steps'] if x['name'] == step]
        assert hit, spec
        src = s['dir'] / ('%03d-%s.png' % (hit[0]['step'], step))
        assert sha(src) == hit[0]['screenshot'], src
        dst = a.out / label / ('%s-%03d-%s.png' % (scenario, hit[0]['step'], step))
        dst.parent.mkdir(exist_ok=True)
        shutil.copyfile(src, dst)
        apk = (s.get('device') or {}).get('apk_sha256')
        shots.append(dict(file=str(dst.relative_to(a.out)), run=label, scenario=scenario, step=hit[0]['step'],
                          name=step, sha256=sha(dst),
                          source=('APK（模擬器 screencap）' if apk else 'Linux 執行檔（Xvfb）'), source_sha256=apk,
                          capture_tool=dict(path='tools/verify_touch.py', sha256=s['tool_sha256']),
                          evidence_status='示意；該步以同一步的遊戲狀態快照核對',
                          rights_class='public-repository：執行畫面 PNG，含原作衍生畫面（2026-10-17 公開化決定）'))

    status = {run: {n: s['status'] for n, s in scenarios.items()} for run, scenarios in runs.items()}
    passed &= all(v == 'PASS' for st in status.values() for v in st.values())
    receipt = dict(
        schema='kol-touch-verify-summary/1', spec='docs/spec/047-android-touch.md', phase=3,
        gate='第 3 節每一列都有觸控路徑，模擬器自動點按逐項通過', date=a.date,
        result='PASS' if passed else 'FAIL',
        apk={k: build[k] for k in ('version', 'theme', 'image', 'source_commit', 'apk_sha256', 'apk_bytes',
                                   'aar_sha256', 'abis', 'min_sdk', 'target_sdk', 'sdk_installed_sha256')},
        tools={'tools/verify_touch.py': tools.pop()},
        seed='遊戲以 -seed 1 啟動（Android 預設亦為 1），執行前固定，不重擲',
        rows=rows,
        runs={run: {n: {k: v for k, v in s.items() if k != 'dir'} for n, s in scenarios.items()}
              for run, scenarios in runs.items()},
        shots=shots,
        evidence='SPEC-040 受控場景：夾具由基底存檔改出，改動逐項記在各情境的 fixture.changes；不是正常玩家路徑',
        rights='模擬器擷取的執行畫面 PNG，含原作衍生畫面，依 2026-10-17 公開化決定保存；原作權利未改變。'
               'APK、logcat、完整截圖與各趟紀錄只留本機。',
    )
    (a.out / 'receipt.json').write_text(json.dumps(receipt, ensure_ascii=False, indent=1) + '\n')
    print(receipt['result'], a.out / 'receipt.json')
    for row in rows:
        print(' ', row['row'], {r: v['status'] for r, v in row['runs'].items()})
    return 0 if passed else 1


if __name__ == '__main__':
    raise SystemExit(main())
