#!/usr/bin/env python3
"""SPEC-044：隔離準備場景，實際鍵鼠驗勝利、獎勵、戰利品、任務交付與重載。"""
import argparse
import ctypes
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import time

import numpy as np
from PIL import Image

p = argparse.ArgumentParser(description=__doc__)
p.add_argument('--root', type=Path, required=True)
p.add_argument('--bin', type=Path, required=True)
p.add_argument('--out', type=Path, required=True)
p.add_argument('--inputs',type=Path,required=True)
a = p.parse_args()
assert Path('/.dockerenv').exists() and not a.out.exists()
a.out.mkdir()
assert a.out.stat().st_uid == os.getuid()
root, out, binary = a.root.resolve(), a.out.resolve(), a.bin.resolve()
(out / 'asound.conf').write_text('pcm.!default { type null }\n')
env = dict(os.environ, DISPLAY=':95', HOME='/tmp', XDG_CONFIG_HOME=str(out / 'config'),
           ALSA_CONFIG_PATH=str(out / 'asound.conf'), LIBGL_ALWAYS_SOFTWARE='1')
sha = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
proc = stream = logfile = window = None
actions, checks = [], []
save = out / 'config/kol-remake-cht/save.dat'
prefs = out / 'config/kol-remake-cht/toolbar.json'


def xdo(*args):
    return subprocess.check_output(['xdotool', *map(str, args)], env=env, stderr=subprocess.DEVNULL).decode().strip()


def wait(fn, seconds=45):
    end = time.monotonic() + seconds
    while time.monotonic() < end:
        if fn(): return
        if proc is not None and proc.poll() is not None: raise RuntimeError(logfile.read_text())
        time.sleep(.05)
    raise TimeoutError(str(logfile))


def start(name, language='en',load=None,sites=None,save_to=None):
    global proc, stream, logfile, window
    logfile = out / (name + '.log'); stream = logfile.open('w')
    cmd = [str(binary), '-scale', '1', '-seed', '1', '-music', 'off', '-log-input']
    if language is not None: cmd += ['-lang', language]
    cmd += ['-save', str(save_to or save), '-ambush-rolls', ','.join(['100']*128)]
    if load is not None: cmd += ['-graphics','hd','-load',str(load)]
    if sites is not None:cmd += ['-quest-sites',str(sites)]
    proc = subprocess.Popen(cmd, cwd=root, env=env, stdout=stream, stderr=stream)
    def visible():
        global window
        try: window = xdo('search', '--onlyvisible', '--name', '武士傳說').splitlines()[0]; return True
        except (subprocess.CalledProcessError, IndexError): return False
    wait(visible)
    xdo('windowmove', window, 0, 0); xdo('windowfocus', window); time.sleep(1)
    # 視窗可見時Ebitengine未必已完成首幀。先取正式工具列繪製回條，再調整真窗。
    key('F10'); key('Escape')
    xdo('windowsize', window, 960, 648)
    wait(lambda: geometry() == (960,648))
    key('F10'); key('Escape');time.sleep(.4)
    actions.append(dict(start=name, command=cmd))


def key(*keys, game=False, event=False):
    for k in keys:
        before = logfile.read_text().count('input scene=')
        offset = len(logfile.read_text())
        xdo('keydown', '--window', window, k)
        try:
            if game: wait(lambda: logfile.read_text().count('input scene=') > before)
            elif event or k.startswith('F') or k == 'Escape':
                # 必須是本次輸入的事件及其後的繪製，不接受前一事件尚未完成的回條。
                wait(lambda: re.search(r'display action=[^\n]*\n[\s\S]*?toolbar-frame ', logfile.read_text()[offset:]))
            else: time.sleep(.18)
        finally: xdo('keyup', '--window', window, k)
        time.sleep(.2)
        actions.append(dict(key=k, game=game, log=logfile.name))


def geometry():
    raw = dict(line.split('=', 1) for line in xdo('getwindowgeometry', '--shell', window).splitlines())
    return int(raw['WIDTH']), int(raw['HEIGHT'])


def click(x, y):
    width, _ = geometry()
    offset = len(logfile.read_text())
    xdo('mousemove', '--window', window, round(x * width / 960), round(y * width / 960))
    xdo('mousedown', '--window', window, 1)
    try: wait(lambda: re.search(r'display action=[^\n]*\n[\s\S]*?toolbar-frame ', logfile.read_text()[offset:]))
    finally: xdo('mouseup', '--window', window, 1)
    time.sleep(.3)
    actions.append(dict(click=[x, y], width=width, log=logfile.name))


def shot(name):
    width, height = geometry()
    # 游標固定到工具列上緣，避免字型前後比較包含不同的遊戲游標位置。
    xdo('mousemove', '--window', window, width - 1, 0)
    time.sleep(.2)
    path = out / (name + '.png')
    # 繪製回條早於OpenGL交換至X11。連續取三幀，保留最後一幀，避開上一張緩衝畫面。
    subprocess.run(['ffmpeg', '-y', '-nostdin', '-v', 'error', '-f', 'x11grab', '-draw_mouse', '0',
                    '-framerate', '10', '-video_size', f'{width}x{height}', '-i', ':95', '-frames:v', '3', '-update', '1', str(path)],
                   env=env, check=True, timeout=15)
    actions.append(dict(screenshot=path.name, log=logfile.name))
    return np.asarray(Image.open(path).convert('RGB')).astype(np.int16)


def stop():
    global proc, stream
    xdo('keydown', '--window', window, 'ctrl+q'); proc.wait(timeout=15)
    xdo('keyup', 'ctrl+q')
    assert proc.returncode == 0, logfile.read_text()
    stream.close(); proc = None


def states():
    return re.findall(r'display action=(\S+) hd=(\w+) state=(\w+)', logfile.read_text())


def state():
    return states()[-1][2]

def choices(menu, option, by_key=False):
    if by_key:
        key('F'+str(menu+1))
    else:
        click([60,165,260][menu-1],24)
    shot('menu-'+str(menu)+'-'+str(len(actions)))
    if by_key:
        pref=json.loads(prefs.read_text()) if prefs.exists() else {}
        current=({'zh-Hant':0,'en':1}[pref.get('language','en')] if menu==1 else
                 {'current':0,'rounded':1}[pref.get('game_font','current')] if menu==2 else
                 [80,90,100,110,125,150].index(pref.get('text_percent',100)))
        direction='Down' if option>current else 'Up'
        key(*([direction]*abs(option-current)))
        key('Return', event=True)
    else:
        click([6,128,216][menu-1]+90,67+42*option)
    assert json.loads(prefs.read_text())[['language','game_font','text_percent'][menu-1]] == [
        ['zh-Hant','en'],['current','rounded'],[80,90,100,110,125,150]][menu-1][option]

inputs=a.inputs.resolve()
fixture_hashes={p.name:sha(p) for p in inputs.glob('*.json') if p.name in ['rewards-party.json','rewards-sites.json']}
def observe():
    key('F1');key('Escape')
    text=logfile.read_text()
    rows=re.findall(r'^display-snapshot (.*)$',text,re.M)
    model=re.findall(r'^display-model ([0-9a-f]+)$',text,re.M)
    assert rows and model and 'display-model-error' not in text
    return json.loads(rows[-1]),model[-1]
def roundtrip(name,region=None):
    before,model=observe()
    en=shot(name+'-en')
    choices(1,0,True)
    zhrow,zhmodel=observe();zh=shot(name+'-zh')
    assert zhmodel==model, name+'：切中文改變規則或亂數'
    if name=='import-notice':
        assert np.count_nonzero(np.abs(en[70:300,20:930]-zh[70:300,20:930])>1)>100,'通知本文仍停留在英文'
    if name=='stay-save-failure':
        assert np.count_nonzero(np.abs(en[300:500,308:888]-zh[300:500,308:888])>1)>100,'保存失敗本文沒有切換語言'
    choices(1,1)
    after,againmodel=observe();again=shot(name+'-en-restored')
    assert after==before and againmodel==model,name+'：英文往返沒有恢復同一狀態／訊息'
    if region:
        x0,y0,x1,y1=region
        assert np.max(np.abs(en[y0:y1,x0:x1]-again[y0:y1,x0:x1]))<=1,name+'：文字區沒有還原'
    checks.append(dict(name=name,model=model,before=before,chinese=zhrow,after=after))
    print('PASS',name,flush=True)
def pick_icon(icon):
    row,_=observe();b=row['battle'];bar=b['bar'];index=bar.index(icon)
    delta=(index-b['selected'])%len(bar)
    key(*(['greater']*delta),game=True);key('Return',game=True)
def sized(name):
    row,model=observe()
    for index in [5,0,2]:
        choices(3,index)
        _,actual=observe();assert actual==model,name+'：字級改變遊戲狀態'
        shot(name+'-'+str([80,90,100,110,125,150][index]))
def battle_row():return observe()[0].get('battle')
def gold(row):
    return int(re.search(r'gold=(\d+)', row['town']['party'][0]).group(1))


def route_to(x, y, name):
    row, _ = observe()
    town = row['town']
    routing = json.loads((inputs/'rewards-party.json').read_text())
    routing['location'] = dict(kind='town', town=town['town'], entry_point=0,
                               x=town['x'], y=town['y'])
    path = out/(name+'-routing-only.json')
    path.write_text(json.dumps(routing, ensure_ascii=False, indent=2)+'\n')
    cmd = [str(binary), '-scene', 'play', '-lang', 'en', '-load', str(path),
           '-route-to', f'{x},{y}']
    result = subprocess.run(cmd, cwd=root, env=env, text=True, capture_output=True,
                            timeout=30, check=True)
    (out/(name+'-route.txt')).write_text(result.stdout)
    (out/(name+'-route.log')).write_text(result.stderr)
    actions.append(dict(route=cmd, routing_sha256=sha(path), tokens=result.stdout.split()))
    tokens = {'R': 'Right', 'L': 'Left', 'U': 'Up', 'D': 'Down'}
    key(*(tokens[k] for k in result.stdout.split()), game=True)
    current, _ = observe()
    assert (current['town']['x'], current['town']['y']) == (x, y), current


xlog = (out/'xvfb.log').open('w')
xvfb = subprocess.Popen(['Xvfb', ':95', '-screen', '0', '2560x1600x24', '-nolisten', 'tcp'],
                        stdout=xlog, stderr=xlog)
try:
    time.sleep(.4)
    x11 = ctypes.CDLL('libX11.so.6'); x11.XOpenDisplay.restype = ctypes.c_void_p
    for fn in ('XAutoRepeatOff', 'XFlush', 'XCloseDisplay'):
        getattr(x11, fn).argtypes = [ctypes.c_void_p]
    display = x11.XOpenDisplay(b':95'); assert display
    x11.XAutoRepeatOff(display); x11.XFlush(display)
    start('rewards', load=inputs/'rewards-party.json', sites=inputs/'rewards-sites.json')
    row, _ = observe(); initial_gold = gold(row)
    key('Right', 'Return', 'space', game=True)
    planned = False
    victory_seen = False
    reward = None
    for step in range(120):
        b = battle_row(); assert b is not None, '未經戰利品就退出戰鬥'
        if b['stage'] == 4:
            break
        if b['stage'] == 5:
            assert b['verdict'] == 2, ('本場沒有獲勝，保留結果', b)
            numbers = [int(n) for n in re.findall(r'\d+', ' '.join(b.get('exec_text', [])))]
            if numbers:
                assert len(numbers) == 2, b
                reward = dict(adventure=numbers[0], gold=numbers[1])
                roundtrip('battle-rewards')
                sized('battle-rewards-size')
            else:
                victory_seen = True
                roundtrip('battle-victory')
            key('Return', game=True)
            continue
        prompt = b['prompt']
        if prompt in (10, 9, 11): key('Return' if prompt == 10 else 'n', game=True)
        elif prompt == 8: key('Return', game=True)
        elif prompt == 0:
            if planned:
                pick_icon(7); planned = False
            else:
                pick_icon(0x21 if 0x21 in b['bar'] else 5)
                if 0x21 not in b['bar']: planned = True
        elif prompt == 1: key('Return', game=True)
        elif prompt == 2: key('greater', 'greater', 'greater', 'Return', game=True)
        elif prompt == 13: pick_icon(0x41)
        elif prompt == 5: key('Down', 'Return', game=True); planned = True
        else: raise AssertionError(('未處理的實際提示', b))
    else:
        raise AssertionError('120次操作內未抵達戰利品，不重擲種子')
    assert victory_seen and reward is not None
    row, _ = observe()
    assert gold(row) == initial_gold + reward['gold'], row
    roundtrip('battle-spoils')
    sized('battle-spoils-size')
    lines = row['battle']['spoil_lines']
    index = next(i for i, name in enumerate(lines) if name.lower() == 'gavel of oak')
    key(*(['Down']*index), 'Return', game=True)
    row, _ = observe()
    if 'battle' in row and row['battle']['stage'] == 4:
        assert all(x.lower() != 'gavel of oak' for x in row['battle']['spoil_lines'])
        roundtrip('battle-spoils-after-take')
        key('Escape', game=True)
    row, _ = observe()
    if 'battle' in row and row['battle']['stage'] == 5:
        roundtrip('battle-after-spoils')
        key('Return', game=True)
    row, _ = observe(); assert 'battle' not in row and row['world']['x'] == 58, row
    assert gold(row) == initial_gold + reward['gold'], row
    roundtrip('battle-returned-world')
    for _ in range(10):
        row, _ = observe()
        if row['world']['x'] == 59: break
        key('Right', game=True)
    else: raise AssertionError('未抵達原城門')
    key('Return', game=True)
    row, _ = observe(); assert not row['town']['left_town'] and row['town']['town'] == 1, row
    route_to(47, 25, 'residence')
    key('Return', game=True)
    roundtrip('delivery-entry', (308, 300, 888, 500))
    key('space', game=True)
    row, _ = observe(); assert row['town'].get('turned_in') == 1, row
    assert 'reported=0' in row['town']['party'][0], row
    roundtrip('delivery-awaiting-report', (308, 300, 888, 500))
    sized('delivery-size')
    key('space', game=True)
    row, _ = observe(); assert 'reported=1' in row['town']['party'][0], row
    roundtrip('delivery-reported')
    key('Return', game=True) # 原建築的Back／DOOR選項；Escape未定義為離開建築。
    row, _ = observe()
    if row['town']['mode'] == 2: key('space', game=True)
    row, _ = observe(); assert row['town']['mode'] == 0, row
    route_to(50, 42, 'inn')
    key('Return', 'space', game=True)
    key('greater', 'greater', 'greater', 'greater', 'Return', game=True)
    roundtrip('stay-price', (308, 300, 888, 500))
    key('Return', game=True)
    wait(lambda: save.exists())
    saved = json.loads(save.read_text()); hero = saved['characters'][14]
    building = json.loads((root/'assets/original-derived-data/town-buildings.json').read_text())['towns'][0]['doors'][15]
    assert hero['gold'] == initial_gold + reward['gold'] - 60, hero
    assert hero['sheet']['adventure_points'] == reward['adventure'], hero
    assert hero['quests'][0] & 3 == 3 and hero['progress'][0] == 1, hero
    assert building['quest_wants_bytes'] not in hero['carried'], hero
    give = building.get('quest_gives_bytes')
    if give and any(bytes.fromhex(give)):
        assert hero['carried'].count(give) == 1, hero
    else:
        original = json.loads((inputs/'rewards-party.json').read_text())['characters'][14]
        assert sum(any(bytes.fromhex(x)) for x in hero['carried']) == sum(any(bytes.fromhex(x)) for x in original['carried']), hero
    saved_sha = sha(save)
    shot('after-stay')
    stop()
    start('reloaded', language=None)
    row, _ = observe()
    assert gold(row) == hero['gold'] and 'reported=1' in row['town']['party'][0], row
    key('1', game=True)
    row, _ = observe(); assert row['town'].get('outside_sheet'), row
    roundtrip('reloaded-character-sheet')
    assert sha(save) == saved_sha, '顯示或重開改寫遊戲存檔'
    stop()
    # 實際檔案權限拒絕寫入，驗正式失敗流程；不改玩家保存或正式程式權限。
    blocked = out/'blocked-save-directory'
    blocked.mkdir(mode=0o555)
    failure_target = blocked/'save.dat'
    start('save-failure', load=save, save_to=failure_target)
    route_to(50, 42, 'failure-inn')
    key('Return', 'space', 'greater', 'greater', 'greater', 'greater', 'Return', game=True)
    before_failure, before_model = observe()
    key('Return', game=True)
    after_failure, after_model = observe()
    assert gold(before_failure) == gold(after_failure) and before_model == after_model, '保存失敗沒有完整回復隊伍'
    roundtrip('stay-save-failure', (308, 300, 888, 500))
    sized('stay-save-failure-size')
    assert not failure_target.exists() and not list(blocked.iterdir())
    assert sha(save) == saved_sha, '失敗路徑改寫原存檔'
    key('space', game=True)
    assert gold(observe()[0]) == gold(after_failure)
    stop()
    assert all(sha(inputs/name) == value for name, value in fixture_hashes.items())
    for log in out.glob('*.log'):
        assert 'i18n missing key=' not in log.read_text(errors='replace'), log
    report = dict(status='PASS', spec='docs/spec/044-english-support.md',
                  binary_sha256=sha(binary), verifier_sha256=sha(Path(__file__)),
                  inputs=fixture_hashes, plan=json.loads((inputs/'rewards-plan.json').read_text()),
                  seed=1, reward=reward, initial_gold=initial_gold,
                  saved_character=hero, save_sha256=saved_sha, checks=checks, actions=actions,
                  screenshots={p.name:sha(p) for p in out.glob('*.png')},
                  original_parity_claimed=False, platform='Linux Docker/Xvfb',
                  scope='受控隊伍與地點，正式規則從戰鬥到交付、住宿及新程序人物頁，另驗實際寫入失敗回復',
                  limitations=['單人與單敵','未驗多人收件人、滿背包、全部法術／競技場與平台真機'])
    (out/'receipt.json').write_text(json.dumps(report, ensure_ascii=False, indent=2)+'\n')
    print('PASS rewards, delivery, stay and cold reload', flush=True)
finally:
    if proc is not None and proc.poll() is None: proc.terminate(); proc.wait(timeout=10)
    if stream is not None and not stream.closed: stream.close()
    xvfb.terminate(); xvfb.wait(timeout=10); xlog.close()
