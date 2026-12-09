#!/usr/bin/env python3
"""SPEC-044：正式鍵鼠即時語言、字型、字級、美術與保存重載抽樣。"""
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

from repack_full_variants import program_inputs

p = argparse.ArgumentParser(description=__doc__)
p.add_argument('--root', type=Path, required=True)
p.add_argument('--bin', type=Path, required=True)
p.add_argument('--out', type=Path, required=True)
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


def start(name, language=None):
    global proc, stream, logfile, window
    logfile = out / (name + '.log'); stream = logfile.open('w')
    cmd = [str(binary), '-scale', '1', '-seed', '1', '-music', 'off', '-log-input']
    cmd += ['-text-log', str(out / (name + '-text.jsonl'))]
    if language is not None: cmd += ['-lang', language]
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
        frame = logfile.read_text().count('toolbar-frame ')
        xdo('keydown', '--window', window, k)
        try:
            if game: wait(lambda: logfile.read_text().count('input scene=') > before)
            elif event or k.startswith('F') or k == 'Escape':
                wait(lambda: logfile.read_text().count('toolbar-frame ') > frame)
            else: time.sleep(.18)
        finally: xdo('keyup', '--window', window, k)
        time.sleep(.2)
        actions.append(dict(key=k, game=game, log=logfile.name))


def geometry():
    raw = dict(line.split('=', 1) for line in xdo('getwindowgeometry', '--shell', window).splitlines())
    return int(raw['WIDTH']), int(raw['HEIGHT'])


def click(x, y):
    width, _ = geometry()
    frame = logfile.read_text().count('toolbar-frame ')
    xdo('mousemove', '--window', window, round(x * width / 960), round(y * width / 960))
    xdo('mousedown', '--window', window, 1)
    try: wait(lambda: logfile.read_text().count('toolbar-frame ') > frame)
    finally: xdo('mouseup', '--window', window, 1)
    time.sleep(.3)
    actions.append(dict(click=[x, y], width=width, log=logfile.name))


def shot(name):
    width, height = geometry()
    # 游標固定到工具列上緣，避免字型前後比較包含不同的遊戲游標位置。
    xdo('mousemove', '--window', window, width - 1, 0)
    time.sleep(.2)
    path = out / (name + '.png')
    subprocess.run(['ffmpeg', '-y', '-nostdin', '-v', 'error', '-f', 'x11grab', '-draw_mouse', '0',
                    '-video_size', f'{width}x{height}', '-i', ':94', '-frames:v', '1', '-update', '1', str(path)],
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


def create(*letters):
    key('Return', *letters, game=True)
    key('Return', 'Return', 'Return', 'Return', 'Down', 'Return', 'Return', game=True)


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
        current=({'zh-Hant':0,'en':1,'':2}[pref.get('language','en')] if menu==1 else
                 {'current':0,'rounded':1,'original':2,'sourceserif4':3,'atkinsonhyperlegiblenext':4,'ibmplexmono':5}[pref.get('english_font' if pref.get('language')=='en' else 'game_font','current')] if menu==2 else
                 [80,90,100,110,125,150].index(pref.get('text_percent',100)))
        direction='Down' if option>current else 'Up'
        key(*([direction]*abs(option-current)))
        key('Return', event=True)
    else:
        click([6,128,216][menu-1]+90,67+42*option)
    saved=json.loads(prefs.read_text())
    field='english_font' if saved.get('language')=='en' else 'game_font'
    assert saved[['language',field,'text_percent'][menu-1]] == [
        ['zh-Hant','en',''],['current','rounded','original','sourceserif4','atkinsonhyperlegiblenext','ibmplexmono'],[80,90,100,110,125,150]][menu-1][option]

xlog=(out/'xvfb.log').open('w')
xvfb=subprocess.Popen(['Xvfb', ':94','-screen','0','2560x1600x24','-nolisten','tcp'],stdout=xlog,stderr=xlog)
try:
    time.sleep(.4)
    x11=ctypes.CDLL('libX11.so.6');x11.XOpenDisplay.restype=ctypes.c_void_p
    for fn in ('XAutoRepeatOff','XFlush','XCloseDisplay'):getattr(x11,fn).argtypes=[ctypes.c_void_p]
    display=x11.XOpenDisplay(b':94');assert display
    x11.XAutoRepeatOff(display);x11.XFlush(display)
    start('normal-player','en')
    key('Return','Return','5','Down',game=True)
    create('a','shift+b','c','shift+d');create('shift+z','y','shift+x')
    data=json.loads(save.read_text())
    key('Escape','6',*(['Down']*14),'Return','space',game=True)
    key('less','Return','Return',game=True)
    c=data['characters'][14]
    names=[v['name'] for v in data['characters'] if v and v['name']!=c['name'] and v['place']==c['place'] and v['town_code']==c['town_code']]
    key(*(['Down']*names.index('ZyX')),'Return',game=True)
    initial=sha(save)
    original=shot('english-inn')
    click(745,24);shot('english-help');key('Escape')
    key('F1');key('Escape')
    for shortcut in ('F2', 'F3', 'F4'):
        key(shortcut);key('Escape')
    click(480,24);click(650,72);shot('english-character-assists')
    key('Escape');key('Escape')
    click(820,24)
    paused_input = logfile.read_text().count('input scene=')
    key('space')
    assert logfile.read_text().count('input scene=') == paused_input
    click(820,24)
    click(565,24);click(565,24)
    assert 'display action=music-true' in logfile.read_text()
    assert 'display action=music-false' in logfile.read_text()
    click(660,24);key('Right');shot('english-view-fonts');key('Escape')
    english_text = {json.loads(line)['text'] for line in
                    (out / 'normal-player-text.jsonl').read_text().splitlines()}
    required = {
        'Help F1', 'Shortcuts and toolbar', 'Follow system', 'Game paused', 'Boost characters',
        'Reset assists', 'Display settings', 'Music On', 'Music Off', 'Original bitmap',
        'Current font', 'Rounded font', 'IBM Plex Mono', 'Source Serif 4',
        'Atkinson Next', '80%', '90%', '100%', '110%', '125%', '150%',
    }
    assert required <= english_text, f'英文工具列缺少欄位 {sorted(required - english_text)}'
    assert all(text in {'繁體中文'} or not re.search(r'[\u3400-\u9fff]|\[remake\.|%!', text)
               for text in english_text), '英文工具列或玩家畫面混入未翻譯文字'
    checks.append('實際點開說明、角色輔助、暫停、配樂與設定；核對三組下拉與英文文案')
    key('F2'); baseline=state(); before=logfile.read_text().count('input scene=')
    key('space','1')
    assert logfile.read_text().count('input scene=')==before,'下拉輸入穿透'
    key('Escape')
    choices(1,0,True);chinese=shot('chinese-inn')
    choices(1,1);restored=shot('english-inn-restored')
    assert state()==baseline,'語言往返改變目前場景'
    assert np.array_equal(original[48:],restored[48:]) and np.max(np.abs(original[:48]-restored[:48]))<=1,'語言往返沒有恢復同一畫面'
    assert np.count_nonzero(original[48:]!=chinese[48:])>100
    checks.append('正常建角、招募與客棧內中英即時往返；輸入隔離、同一段對話像素還原')
    choices(2,1,True);rounded=shot('english-rounded-inn')
    assert np.count_nonzero(original[48:]!=rounded[48:])>100,'英文粉圓未套用'
    choices(2,0);restored=shot('english-current-restored');assert np.array_equal(original[48:],restored[48:])
    for index in [5,0,2]:
        choices(3,index,index!=0);shot('english-size-'+str([80,90,100,110,125,150][index]))
    restored=shot('english-size-restored');assert np.array_equal(original[48:],restored[48:])
    key('F11');time.sleep(.6);hd=shot('hd-english-inn')
    assert states()[-1][1]=='true' and state()==baseline
    choices(1,0);shot('hd-chinese-inn')
    choices(3,5);shot('hd-chinese-size-150')
    choices(2,1);shot('hd-chinese-rounded')
    choices(1,1,True);shot('hd-english-rounded')
    choices(3,0);shot('hd-english-size-80')
    key('F12')
    key('F2');key('Up');key('Return',event=True);shot('hidden-chinese')
    key('F12')
    assert sha(save)==initial,'顯示偏好寫入角色保存'
    checks.append('雙語字型與80／100／150字級、工具列與快捷鍵、HD／原貌及收合後快捷鍵；保存不變')
    # 回原貌、英文、標準字級，沿原有客棧流程住宿並保存。
    choices(1,1);choices(3,2);key('F11');time.sleep(.4)
    key('less','less','Return','Return','Return','Return',game=True)
    saved=json.loads(save.read_text())
    assert [saved['characters'][i]['gold'] for i in (14,15)]==[1440,1440]
    saved_sha=sha(save)
    # 保存英文、HD、粉圓、125%，下一個程序不傳語言或美術。
    choices(3,4)
    ready = logfile.read_text().count('toolbar-input-ready')
    click(365,24)
    wait(lambda: logfile.read_text().count('toolbar-input-ready') > ready)
    key('greater','Return',game=True)
    before_reload=shot('saved-character-sheet')
    assert json.loads(prefs.read_text())['graphics']=='hd'
    stop()
    start('cold-reload')
    reloaded=shot('reloaded-english-hd')
    key('1',game=True);after_reload=shot('reloaded-character-sheet')
    assert np.max(np.abs(before_reload[48:514,40:920]-after_reload[48:514,40:920]))<=1,'重載後人物頁與真正保存的人物不符'
    assert sha(save)==saved_sha
    key('F2');assert states()[-1][1]=='true'
    key('Escape');choices(1,0);shot('reloaded-chinese-sheet')
    choices(1,1);choices(3,2);choices(2,0)
    assert sha(save)==saved_sha
    checks.append('正常住宿只扣一次60、新程序無-load重載、實際開人物頁及雙語往返；四項偏好保存')
    assert 'i18n missing key=' not in logfile.read_text()
    stop()

    start('language-override', 'zh-Hant')
    assert 'interface-language language=zh-Hant explicit=true saved="en"' in logfile.read_text()
    click(260,24)
    click(306,67+42)
    saved_preferences = json.loads(prefs.read_text())
    assert saved_preferences['text_percent'] == 90
    assert saved_preferences['language'] == 'en', '字級調整覆寫了已保存的語言'
    stop()
    start('language-override-reload')
    assert 'interface-language language=en explicit=false saved="en"' in logfile.read_text()
    choices(1,2)
    assert sha(save) == saved_sha
    checks.append('命令列語言只套用本次啟動；調整字級保留已保存語言，F2 可改回跟隨系統')
    stop()

    sources=program_inputs(root)
    receipt=dict(status='PASS',spec='docs/spec/044-english-support.md',binary_sha256=sha(binary),
      verifier_sha256=sha(Path(__file__)),program_inputs=sources,seed=1,checks=checks,actions=actions,
      save_sha256=saved_sha,screenshots={f.name:sha(f) for f in out.glob('*.png')},
      platform='Linux Docker/Xvfb',original_parity_claimed=False,
      limitations=['Windows／macOS真機未驗','本工具未涵蓋完整任務與全部戰鬥分支'],
      capture='正式互動程式正常鍵鼠、建角、招募、住宿及重載；沒有場景注入',
      rights='原作衍生遊戲畫面PNG，依2026-10-17公開化決定保存；原作權利未改變')
    (out/'receipt.json').write_text(json.dumps(receipt,ensure_ascii=False,indent=2)+'\n')
    print(json.dumps(dict(status='PASS',checks=checks),ensure_ascii=False))
finally:
    if proc is not None and proc.poll() is None:proc.terminate();proc.wait(timeout=10)
    if stream is not None and not stream.closed:stream.close()
    xvfb.terminate();xvfb.wait(timeout=10);xlog.close()
