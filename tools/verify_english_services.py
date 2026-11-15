#!/usr/bin/env python3
"""SPEC-044：隔離準備場景，實際鍵鼠驗既有訓練、法術服務與保存重載。"""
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
env = dict(os.environ, DISPLAY=':97', HOME='/tmp', XDG_CONFIG_HOME=str(out / 'config'),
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
    global proc, stream, logfile, window, active_fixture
    active_fixture = load or save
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
                    '-framerate', '10', '-video_size', f'{width}x{height}', '-i', ':97', '-frames:v', '3', '-update', '1', str(path)],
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
fixture_hashes={p.name:sha(p) for p in inputs.glob('*.json') if p.name in ['trainer.json','spell.json']}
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
    routing = json.loads(Path(active_fixture).read_text())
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


def leave_door():
    key('Return', game=True)
    if observe()[0]['town']['mode'] == 2:
        key('space', game=True)
    assert observe()[0]['town']['mode'] == 0


def stay(name):
    route_to(50, 42, name)
    key('Return', 'space', 'greater', 'greater', 'greater', 'greater', 'Return', game=True)
    roundtrip(name+'-price', (308, 300, 888, 500))
    old = save.read_bytes() if save.exists() else None
    key('Return', game=True)
    wait(lambda: save.exists() and save.read_bytes() != old)
    saved = json.loads(save.read_text())
    (out/(name+'-save.json')).write_bytes(save.read_bytes())
    return saved['characters'][14]


xlog = (out/'xvfb.log').open('w')
xvfb = subprocess.Popen(['Xvfb', ':97', '-screen', '0', '2560x1600x24', '-nolisten', 'tcp'], stdout=xlog, stderr=xlog)
try:
    time.sleep(.4)
    x11 = ctypes.CDLL('libX11.so.6'); x11.XOpenDisplay.restype = ctypes.c_void_p
    for fn in ('XAutoRepeatOff', 'XFlush', 'XCloseDisplay'): getattr(x11, fn).argtypes = [ctypes.c_void_p]
    display = x11.XOpenDisplay(b':97'); assert display
    x11.XAutoRepeatOff(display); x11.XFlush(display)
    start('trainer', load=inputs/'trainer.json')
    key('Up', 'Return', 'space', *(['greater']*4), 'Return', game=True)
    roundtrip('training-price', (308, 300, 888, 500))
    key('Return', game=True)
    assert gold(observe()[0]) == 1259
    roundtrip('training-after-tuition', (308, 300, 888, 500))
    key('space', game=True)
    roundtrip('training-skills')
    key('Return', game=True)
    roundtrip('training-side')
    key('Return', '1', game=True)
    roundtrip('training-count-draft', (308, 300, 888, 500))
    key('Return', game=True)
    roundtrip('training-done', (308, 300, 888, 500))
    key('space', game=True)
    leave_door()
    trained = stay('training-inn')
    assert trained['gold'] == 1199 and trained['sheet']['adventure_points'] == 135, trained
    longsword = next(w for w in trained['sheet']['weapons'] if w['weapon'] == 92)
    assert longsword['offence_raw'] == 100 and longsword['defence_raw'] == 0, longsword
    trained_hash = sha(save)
    stop()
    start('training-reloaded', language=None)
    key('1', game=True)
    roundtrip('training-reloaded-sheet')
    assert sha(save) == trained_hash
    stop()

    start('scroll', load=inputs/'spell.json')
    key('Up', 'Return', 'space', *(['greater']*4), 'Return', game=True)
    roundtrip('scroll-join-price', (308, 300, 888, 500))
    key('Return', game=True)
    assert gold(observe()[0]) == 999
    roundtrip('scroll-member', (308, 300, 888, 500))
    key('space', game=True)
    roundtrip('scroll-menu')
    key('Return', game=True)
    roundtrip('scroll-offers')
    key('Return', game=True)
    roundtrip('scroll-spell-price', (308, 300, 888, 500))
    key('Return', game=True)
    assert gold(observe()[0]) == 659
    roundtrip('scroll-bought')
    leave_door()
    spell = stay('scroll-inn')
    assert spell['gold'] == 599 and spell['sheet']['adventure_points'] == 235, spell
    assert spell['order']['name'] == 'White Pearl' and len(spell['spells']) == 1, spell
    assert spell['spells'][0]['name'] == 'Daynalon', spell
    spell_hash = sha(save)
    stop()
    start('spell-reloaded', language=None)
    assert gold(observe()[0]) == 599
    route_to(14, 9, 'wizard-revisit')
    key('Return', 'space', *(['greater']*4), 'Return', game=True)
    roundtrip('scroll-reloaded-menu')
    key('Down', 'Return', game=True)
    roundtrip('spell-edit-pick')
    key('Return', game=True)
    row, _ = observe(); assert 'spell_edit' in row['town'], row
    roundtrip('spell-editor')
    key('Down', game=True)
    roundtrip('spell-editor-next-field')
    assert sha(save) == spell_hash
    stop()  # 查看編輯工作副本，沒有提交或另存。
    assert all(sha(inputs/name) == value for name,value in fixture_hashes.items())
    for log in out.glob('*.log'): assert 'i18n missing key=' not in log.read_text(errors='replace')
    report = dict(status='PASS', spec='docs/spec/044-english-support.md', binary_sha256=sha(binary),
                  verifier_sha256=sha(Path(__file__)), inputs=fixture_hashes, plan=json.loads((inputs/'plan.json').read_text()),
                  trained_character=trained, spell_character=spell, checks=checks, actions=actions,
                  screenshots={p.name:sha(p) for p in out.glob('*.png')}, original_parity_claimed=False,
                  scope='既有正式程式的單人受控訓練與法術服務英文GUI；編輯頁僅查看，未提交',
                  limitations=['尚未驗法術戰鬥施放、編輯提交、全部課程／法術與多人','非自然完整旅程或原版對拍'])
    (out/'receipt.json').write_text(json.dumps(report, ensure_ascii=False, indent=2)+'\n')
    print('PASS training, scroll services and saved reload', flush=True)
finally:
    if proc is not None and proc.poll() is None: proc.terminate(); proc.wait(timeout=10)
    if stream is not None and not stream.closed: stream.close()
    xvfb.terminate(); xvfb.wait(timeout=10); xlog.close()
