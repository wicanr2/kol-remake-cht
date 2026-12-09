#!/usr/bin/env python3
"""SPEC-044：隔離準備場景，實際鍵鼠驗既有競技場資格、下注、進場與結算。"""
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
p.add_argument('--menus-only',action='store_true')
p.add_argument('--battle-only',action='store_true')
p.add_argument('--save-after',action='store_true')
p.add_argument('--return-plan',type=Path)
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
        if not game and (k == 'Escape' or event):
            wait(lambda: 'toolbar-input-ready' in logfile.read_text()[offset:])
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
    if 'display action=live-choice ' in logfile.read_text()[offset:]:
        wait(lambda: 'toolbar-input-ready' in logfile.read_text()[offset:])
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


def observe():
    key('F1');key('Escape')
    text=logfile.read_text()
    rows=re.findall(r'^display-snapshot (.*)$',text,re.M)
    models=re.findall(r'^display-model ([0-9a-f]+)$',text,re.M)
    assert rows and models and 'display-model-error' not in text
    return json.loads(rows[-1]),models[-1]


def values():
    return json.loads(re.findall(r'^display-party-values (.*)$',logfile.read_text(),re.M)[-1])


def roundtrip(name,region=(308,300,888,500)):
    before,model=observe();initial_values=values()
    en=shot(name+'-en')
    choices(1,0,True)
    zhrow,zhmodel=observe();zh=shot(name+'-zh')
    assert zhmodel==model and values()==initial_values,name+'：切中文改變規則、賭注或亂數'
    choices(1,1)
    after,againmodel=observe();again=shot(name+'-en-restored')
    assert after==before and againmodel==model and values()==initial_values,name+'：往返沒有還原'
    if region:
        x0,y0,x1,y1=region
        assert np.max(np.abs(en[y0:y1,x0:x1]-again[y0:y1,x0:x1]))<=1,name+'：文字區未還原'
    checks.append(dict(name=name,model=model,before=before,chinese=zhrow,after=after,values=initial_values))
    print('PASS',name,flush=True)


def sized(name):
    before,model=observe()
    for index in [5,0,2]:
        choices(3,index)
        assert observe()[1]==model,name+'：字級變更了規則'
        shot(name+'-'+str([80,90,100,110,125,150][index]))


def pick_icon(icon):
    row,_=observe();b=row['battle'];bar=b['bar'];index=bar.index(icon)
    delta=(index-b['selected'])%len(bar)
    key(*(['greater']*delta),game=True);key('Return',game=True)


def save_and_reload(expected):
    assert a.return_plan is not None
    routing=json.loads(a.return_plan.read_text())
    key('Return',game=True)  # 人物頁的U-TURN。
    row,_=observe()
    assert (row['world']['x'],row['world']['y'])==(55,13)
    key('greater','Return',game=True)  # 競技場入口的U-TURN。
    for segment in routing['world_path']:
        target=tuple(segment['to_tile'])
        for step in range(18):
            row,_=observe()
            if (row['world']['x'],row['world']['y'])==target:break
            if row['world'].get('camping'):
                key('space',game=True)
                continue
            assert not row['world'].get('ride_prompt') and not row['world'].get('quest_prompt'),row
            key(segment['key'],game=True)
        else:raise AssertionError(('未走到登記世界格',segment,row))
    row,_=observe();assert (row['world']['x'],row['world']['y'])==tuple(routing['target'])
    roundtrip('arena-return-city',None)
    key('Return',game=True)
    row,_=observe();assert row['town']['town']==routing['town'] and not row['town']['left_town'],row
    route=json.loads((inputs/'ready.json').read_text())
    route['location']=dict(kind='town',town=routing['town'],entry_point=0,x=row['town']['x'],y=row['town']['y'])
    path=out/'inn-routing-only.json';path.write_text(json.dumps(route,ensure_ascii=False,indent=2)+'\n')
    inn=routing['inn'];assert inn['price']==0
    command=[str(binary),'-scene','play','-lang','en','-load',str(path),'-route-to',str(inn['x'])+','+str(inn['y'])]
    result=subprocess.run(command,cwd=root,env=env,text=True,capture_output=True,check=True,timeout=30)
    (out/'inn-route.txt').write_text(result.stdout);(out/'inn-route.log').write_text(result.stderr)
    mapping={'U':'Up','D':'Down','L':'Left','R':'Right'}
    key(*(mapping[k] for k in result.stdout.split()),game=True)
    row,_=observe();assert (row['town']['x'],row['town']['y'])==(inn['x'],inn['y']),row
    assert row['town']['mode']==1,row
    key('Return','space',game=True)
    assert observe()[0]['town']['mode']==2
    roundtrip('arena-inn-speaker')
    key('1',*(['greater']*4),'Return',game=True)
    assert observe()[0]['town']['mode']==2
    roundtrip('arena-stay-whole-party')
    key('greater','Return',game=True)  # 只讓目前發言者住宿，仍保存完整隊伍。
    assert observe()[0]['town']['mode']==2
    roundtrip('arena-stay-free')
    key('space',game=True)
    wait(lambda:save.exists())
    stored=json.loads(save.read_text())
    actual=[stored['characters'][i] for i in stored['party']]
    assert [c['gold'] for c in actual]==expected['gold']
    assert [c['sheet']['rank'] for c in actual]==expected['ranks']
    assert stored['schema']=='kol-save-v3' and stored['characters'][14]['sheet']['adventure_points']==235
    (out/'arena-stay-save.json').write_bytes(save.read_bytes())
    saved_hash=sha(save)
    stop()
    start('arena-cold-reload',language=None)
    key('1',game=True)
    roundtrip('arena-reloaded-sheet',None)
    assert values()['gold']==expected['gold'] and values()['ranks']==expected['ranks']
    assert sha(save)==saved_hash
    return dict(save_sha256=saved_hash,location=stored['location'],party_values=expected)


inputs=a.inputs.resolve()
fixture_hashes={p.name:sha(p) for p in inputs.glob('*.json')}
plan=json.loads((inputs/'plan.json').read_text())
xlog=(out/'xvfb.log').open('w')
xvfb=subprocess.Popen(['Xvfb',':95','-screen','0','2560x1600x24','-nolisten','tcp'],stdout=xlog,stderr=xlog)
try:
    time.sleep(.4)
    x11=ctypes.CDLL('libX11.so.6');x11.XOpenDisplay.restype=ctypes.c_void_p
    for fn in ('XAutoRepeatOff','XFlush','XCloseDisplay'):getattr(x11,fn).argtypes=[ctypes.c_void_p]
    display=x11.XOpenDisplay(b':95');assert display
    x11.XAutoRepeatOff(display);x11.XFlush(display)
    if not a.battle_only:
        for name in ['none-solo','none-many']:
            start(name,load=inputs/(name+'.json'))
            row,_=observe();assert row['world']['x']==55 and row['world']['y']==13
            key('Return',game=True)
            roundtrip(name)
            key('space',game=True)
            row,_=observe();assert row['town']['mode']==0 and not row.get('battle'),row
            stop()
        start('single-refuse',load=inputs/'solo.json')
        key('Return',game=True);roundtrip('single-confirm')
        key('greater','Return',game=True);roundtrip('single-refused')
        key('space',game=True)
        row,_=observe();assert row['town']['mode']==0 and not row.get('battle'),row
        stop()

        start('three-person-bets',load=inputs/'ready.json')
        initial,_=observe();initial_values=values()
        key('Return',game=True);roundtrip('fighter-list')
        key('Down','Return',game=True);roundtrip('ineligible-selection')
        key('Up','Return',game=True);roundtrip('multiple-confirm')
        key('Return',game=True);roundtrip('bet-booth')
        key('space',game=True);roundtrip('bet-question')
        key('Return','Return',game=True);roundtrip('bet-self-refused')
        key('space','Return','Down','Return',game=True)
        roundtrip('bet-amount-empty')
        key('9','9',game=True);roundtrip('bet-amount-99')
        key('Return',game=True);roundtrip('bet-insufficient')
        key('space','Return','Down','Return','0','Return',game=True)
        roundtrip('bet-zero-cancelled')
        key('Return','Down','Return','2','5',game=True)
        roundtrip('bet-amount-draft')
        key('BackSpace',game=True);roundtrip('bet-backspace')
        key('5','Return',game=True);roundtrip('bet-win-side')
        key('Return',game=True);roundtrip('bet-win-recorded')
        assert values()['gold']==initial_values['gold']
        key('Return','Down','Return',game=True);roundtrip('bet-repeat-refused')
        key('space','Return','Down','Down','Return','1','0','Return',game=True)
        roundtrip('bet-loss-side')
        key('greater','Return',game=True);roundtrip('bet-loss-recorded')
        key('space',game=True)
        row,_=observe();assert values()['gold']==initial_values['gold']
        sized('bet-question-size')
        key('greater','Return',game=True)
    else:
        start('arena-battle-only',load=inputs/'ready.json')
        initial,_=observe();initial_values=values()
        key('Return','Return','Return','space','Return','Down','Return','2','5','Return','Return',game=True)
        key('Return','Down','Down','Return','1','0','Return','greater','Return','space','greater','Return',game=True)
    row,_=observe();assert 'battle' in row,row
    roundtrip('arena-encounter',None)
    sized('arena-encounter-size')
    key('Return',game=True)
    row,_=observe();assert row['battle']['stage']==2,row
    roundtrip('arena-field',None)
    if a.menus_only:
        stop()
        outcome=dict(status='menus-and-encounter-only')
    else:
        planned=False;outcome=None;messages=[];seen=set()
        for step in range(240):
            row,_=observe();b=row.get('battle')
            if b is None:
                outcome=dict(verdict=verdict,after=values());break
            if b.get('exec_text'):
                messages.append(b['exec_text'])
                flat=' '.join(b['exec_text'])
                if b['stage']==5:
                    verdict=b['verdict']
                    kind='settlement' if 'bet!' in flat.lower() or 'gained a level' in flat.lower() else 'verdict'
                    if kind not in seen:
                        roundtrip('arena-'+kind,None);seen.add(kind)
                    key('Return',game=True);continue
            if b['stage']==4:
                roundtrip('arena-spoils',None)
                key('Escape',game=True);continue
            prompt=b['prompt']
            if prompt in (10,9,11): key('Return' if prompt==10 else 'n',game=True)
            elif prompt==8:key('Return',game=True)
            elif prompt==0:
                if planned:pick_icon(7);planned=False
                else:
                    pick_icon(0x21 if 0x21 in b['bar'] else 5)
                    if 0x21 not in b['bar']:planned=True
            elif prompt==1:key('Return',game=True)
            elif prompt==2:key('greater','greater','greater','Return',game=True)
            elif prompt==13:pick_icon(0x41)
            elif prompt==5:key('Down','Return',game=True);planned=True
            else:raise AssertionError(('未處理的實際提示',b))
        else:raise AssertionError('固定seed1，240步內未結束；不重擲或挑選結果')
        assert outcome is not None
        outcome['messages']=messages
        won=outcome['verdict']==2
        expected=initial_values['gold'][:]
        if not won:
            # 既有敗北搜刮以GoldLooted決定是否歸零；不是永遠保留本金。
            assert outcome['after']['gold'][0] in (0,initial_values['gold'][0]),outcome
            expected[0]=outcome['after']['gold'][0]
        expected[1]+=25 if won else -25
        expected[2]+=-10 if won else 10
        assert outcome['after']['gold']==expected,outcome
        assert outcome['after']['ranks'][0]==initial_values['ranks'][0]+(1 if won else 0),outcome
        roundtrip('arena-returned-world',None)
        key('1',game=True);roundtrip('arena-returned-sheet',None)
        assert values()['gold']==expected
        if a.save_after: outcome['saved']=save_and_reload(outcome['after'])
        stop()
    if not a.save_after: assert not save.exists(), '未住宿不應寫遊戲保存'
    assert all(sha(inputs/name)==h for name,h in fixture_hashes.items())
    assert all('i18n missing key=' not in f.read_text(errors='replace') for f in out.glob('*.log'))
    receipt=dict(status='PASS',binary_sha256=sha(binary),verifier_sha256=sha(Path(__file__)),
        run_options=dict(menus_only=a.menus_only,battle_only=a.battle_only,save_after=a.save_after),
        return_plan=dict(sha256=sha(a.return_plan),plan=json.loads(a.return_plan.read_text())) if a.return_plan else None,
        plan=plan,inputs=fixture_hashes,checks=checks,actions=actions,outcome=outcome,
        screenshots={p.name:sha(p) for p in out.glob('*.png')},original_parity_claimed=False,
        limitations=['受控三人隊伍與固定seed1，非自然全旅程或原版對拍','未驗全部怪物、下注分支與平台真機','僅--save-after包含登記客棧住宿與冷重開'])
    (out/'receipt.json').write_text(json.dumps(receipt,ensure_ascii=False,indent=2)+'\n')
    print('PASS existing arena English GUI',outcome,flush=True)
finally:
    if proc is not None and proc.poll() is None:proc.terminate();proc.wait(timeout=10)
    if stream is not None and not stream.closed:stream.close()
    xvfb.terminate();xvfb.wait(timeout=10);xlog.close()
