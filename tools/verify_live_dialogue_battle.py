#!/usr/bin/env python3
"""SPEC-044：隔離準備場景，實際鍵鼠驗任務與戰鬥的即時語言及長文字。"""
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
env = dict(os.environ, DISPLAY=':94', HOME='/tmp', XDG_CONFIG_HOME=str(out / 'config'),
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


def start(name, language='en',load=None,sites=None):
    global proc, stream, logfile, window
    logfile = out / (name + '.log'); stream = logfile.open('w')
    cmd = [str(binary), '-scale', '1', '-seed', '1', '-music', 'off', '-log-input']
    if language is not None: cmd += ['-lang', language]
    cmd += ['-graphics','hd','-load',str(load),'-save',str(out / (name + '-save.json'))]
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
        if game:
            text = logfile.read_text()
            actions_log = list(re.finditer(r'^display action=(\S+)', text, re.M))
            if actions_log and actions_log[-1][1] in ('toolbar-back', 'live-back', 'live-choice', 'live-graphics'):
                offset = actions_log[-1].end()
                wait(lambda: 'toolbar-input-ready' in logfile.read_text()[offset:])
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
                    '-framerate', '10', '-video_size', f'{width}x{height}', '-i', ':94', '-frames:v', '3', '-update', '1', str(path)],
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
fixture_hashes={p.name:sha(p) for p in inputs.glob('*.json') if p.name in ['quest-original-v1.json','battle-party.json','battle-sites.json']}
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
    if region:
        x0,y0,x1,y1=region
        assert np.count_nonzero(np.abs(en[y0:y1,x0:x1]-zh[y0:y1,x0:x1])>1)>100,name+'：文字區未切換'
    en_message = ' '.join((before.get('battle') or {}).get('exec_text') or [])
    if en_message:
        zh_message = ' '.join((zhrow.get('battle') or {}).get('exec_text') or [])
        assert not re.search(r'[\u3400-\u9fff]', en_message), (name, en_message)
        assert re.search(r'[\u3400-\u9fff]', zh_message), (name, zh_message)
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
xlog=(out/'xvfb.log').open('w')
xvfb=subprocess.Popen(['Xvfb',':94','-screen','0','2560x1600x24','-nolisten','tcp'],stdout=xlog,stderr=xlog)
try:
    time.sleep(.4)
    x11=ctypes.CDLL('libX11.so.6');x11.XOpenDisplay.restype=ctypes.c_void_p
    for fn in ('XAutoRepeatOff','XFlush','XCloseDisplay'):getattr(x11,fn).argtypes=[ctypes.c_void_p]
    display=x11.XOpenDisplay(b':94');assert display;x11.XAutoRepeatOff(display);x11.XFlush(display)
    start('quest',load=inputs/'quest-original-v1.json')
    roundtrip('import-notice',(20,70,930,300))
    key('Return',game=True) # 既有v1匯入通知
    row,_=observe();assert row['town']['mode']==0 and row['town']['x']==9
    key('Up','Return',game=True)
    roundtrip('quest-entry',(308,300,888,500))
    key('space','1','greater','greater','greater','Return','n','o','b','j',game=True)
    roundtrip('quest-typing')
    key('Return',game=True)
    roundtrip('quest-page-one',(308,300,888,500));sized('quest-page-one-size')
    key('space',game=True);roundtrip('quest-page-two',(308,300,888,500))
    key('space',game=True);roundtrip('quest-confirm',(308,300,888,500))
    key('Return',game=True)
    row,_=observe();assert 'took_quest' in row['town'],row
    roundtrip('quest-accepted',(308,300,888,500))
    stop()
    start('battle',load=inputs/'battle-party.json',sites=inputs/'battle-sites.json')
    row,_=observe();assert row['world']['x']==47
    key('Right',game=True)
    row,_=observe();assert row['world'].get('quest_prompt'),row
    roundtrip('world-quest');sized('world-quest-size')
    key('Return',game=True)
    b=battle_row();assert b['stage']==1,b
    roundtrip('battle-encounter')
    key('space',game=True)
    b=battle_row();assert b['stage']==2,b
    roundtrip('battle-plan')
    pick_icon(0x21);key('Return',game=True)
    b=battle_row();assert b['prompt']==2,b
    roundtrip('battle-attack-form')
    key('greater','greater','greater','Return',game=True)
    b=battle_row();assert b['prompt']==13,b
    roundtrip('battle-attack-area')
    key('Down','Down','Return','Down','Return',game=True)
    pick_icon(7)
    b=battle_row();assert b['prompt']==8,b
    key('Return',game=True)
    b=battle_row();assert b.get('exec_text'),b
    roundtrip('battle-execution');sized('battle-message-size')
    _,model=observe();choices(3,5)
    click(365,24) # 美術工具列按鈕，直接切成原貌
    _,current=observe();assert current==model,'美術切換改變規則'
    picture=shot('battle-ega-message-150')
    assert np.count_nonzero(np.all(picture[554:624,78:882]<80,axis=2))>100,'原貌放大戰報在白紙上沒有黑字'
    roundtrip('battle-ega-message')
    click(365,24);choices(3,2)
    # 顯示下一頁後再切語言，確認不跳回前一頁；不預定骰出的內容。
    key('Return',game=True)
    b=battle_row()
    if b and b.get('exec_text'):roundtrip('battle-next-message')
    # 依實際選單走到有限戰果；這段不注入傷害、不跳規則。
    planned=False
    for step in range(110):
        b=battle_row()
        if b is None:break
        if b['stage']==5:
            roundtrip('battle-verdict-'+str(step))
            key('Return',game=True)
            continue
        if b['stage']==4:
            roundtrip('battle-spoils');key('Escape',game=True);break
        prompt=b['prompt']
        if prompt in (10,9,11):
            key('Return' if prompt==10 else 'n',game=True);continue
        if prompt==8:
            key('Return',game=True);continue
        if prompt==0:
            if planned:
                pick_icon(7);planned=False
            else:
                pick_icon(0x21 if 0x21 in b['bar'] else 5)
                if 0x21 not in b['bar']:planned=True
            continue
        if prompt==1:
            key('Return',game=True);continue
        if prompt==2:
            key('greater','greater','greater','Return',game=True);continue
        if prompt==13:
            pick_icon(0x41);continue
        if prompt==5:
            key('Down','Return',game=True);planned=True;continue
        raise AssertionError(('未處理的實際提示',b))
    else:raise AssertionError('110次操作內沒有抵達有限戰果')
    stop()
    assert all(sha(inputs/name)==value for name,value in fixture_hashes.items()),'改寫測試輸入'
    for log in out.glob('*.log'):assert 'i18n missing key=' not in log.read_text(errors='replace')
    report=dict(status='PASS',spec='docs/spec/044-english-support.md',binary_sha256=sha(binary),
      verifier_sha256=sha(Path(__file__)),inputs=fixture_hashes,seed=1,checks=checks,actions=actions,
      screenshots={p.name:sha(p) for p in out.glob('*.png')},original_parity_claimed=False,
      platform='Linux Docker/Xvfb',capture='正式互動程式與真實鍵鼠；準備輸入如plan.json，不是正常完整任務通關',
      limitations=['單一接任務與單敵戰鬥','未驗全部法術、競技場、長任務與平台真機'])
    (out/'receipt.json').write_text(json.dumps(report,ensure_ascii=False,indent=2)+'\n')
    print('PASS dynamic GUI',flush=True)
finally:
    if proc is not None and proc.poll() is None:proc.terminate();proc.wait(timeout=10)
    if stream is not None and not stream.closed:stream.close()
    xvfb.terminate();xvfb.wait(timeout=10);xlog.close()
