#!/usr/bin/env python3
"""Docker限定：正式鍵鼠驗系統語言、依語言字型與設定保存。"""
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
for name in ('root', 'bin', 'inputs', 'out'):
    p.add_argument('--'+name, type=Path, required=True)
p.add_argument('--details-only', action='store_true')
a = p.parse_args()
assert Path('/.dockerenv').exists() and not a.out.exists()
root, binary, inputs, out = a.root.resolve(), a.bin.resolve(), a.inputs.resolve(), a.out.resolve()
out.mkdir()
assert out.stat().st_uid == os.getuid()
(out/'asound.conf').write_text('pcm.!default { type null }\n')
env = dict(os.environ, DISPLAY=':96', HOME='/tmp', XDG_CONFIG_HOME=str(out/'config'),
           ALSA_CONFIG_PATH=str(out/'asound.conf'), LIBGL_ALWAYS_SOFTWARE='1')
for k in ('LANGUAGE', 'LC_ALL', 'LC_MESSAGES'):
    env.pop(k, None)
sha = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
fixture = inputs/'party-reported.json'
fixture_sha = sha(fixture)
prefs = out/'config/kol-remake-cht/toolbar.json'
modes = ['current', 'rounded', 'original', 'sourceserif4', 'atkinsonhyperlegiblenext', 'ibmplexmono']
proc = stream = window = logfile = None
actions, checks = [], []


def xdo(*args):
    return subprocess.check_output(['xdotool', *map(str, args)], env=env, stderr=subprocess.DEVNULL).decode().strip()


def wait(fn, seconds=40):
    end = time.monotonic()+seconds
    while time.monotonic() < end:
        if fn(): return
        if proc is not None and proc.poll() is not None: raise RuntimeError(logfile.read_text())
        time.sleep(.05)
    raise TimeoutError(str(logfile))


def key(*keys, event=False, game=False):
    for k in keys:
        offset = len(logfile.read_text())
        xdo('keydown', '--window', window, k)
        try:
            if game:
                wait(lambda: 'input scene=' in logfile.read_text()[offset:])
            elif event or k.startswith('F') or k == 'Escape':
                wait(lambda: re.search(r'display action=[^\n]*\n[\s\S]*?toolbar-frame ', logfile.read_text()[offset:]))
            else: time.sleep(.18)
        finally: xdo('keyup', '--window', window, k)
        time.sleep(.2)
        actions.append(dict(key=k, log=logfile.name))


def click(x, y):
    offset = len(logfile.read_text())
    xdo('mousemove', '--window', window, x, y)
    xdo('mousedown', '--window', window, 1)
    try: wait(lambda: re.search(r'display action=[^\n]*\n[\s\S]*?toolbar-frame ', logfile.read_text()[offset:]))
    finally: xdo('mouseup', '--window', window, 1)
    time.sleep(.25)
    actions.append(dict(click=[x,y], log=logfile.name))


def start(name, locale, expected, argument=None):
    global proc, stream, logfile, window
    env['LANG'] = locale
    logfile = out/(name+'.log'); stream = logfile.open('w')
    cmd = [str(binary), '-graphics', 'hd', '-scale', '1', '-seed', '1', '-music', 'off',
           '-log-input', '-load', str(fixture), '-save', str(out/'unused-save.dat')]
    if argument: cmd += ['-lang', argument]
    proc = subprocess.Popen(cmd, cwd=root, env=env, stdout=stream, stderr=stream)
    def visible():
        global window
        try: window = xdo('search','--onlyvisible','--name','武士傳說').splitlines()[0]; return True
        except (subprocess.CalledProcessError,IndexError): return False
    wait(visible)
    xdo('windowmove',window,0,0); xdo('windowfocus',window)
    time.sleep(1)
    key('F10'); key('Escape')
    xdo('windowsize',window,960,648); time.sleep(.3)
    key('F10'); key('Escape')
    assert 'interface-language language='+expected+' ' in logfile.read_text(), logfile.read_text()
    checks.append(dict(start=name, locale=locale, language=expected, command=cmd))


def stop():
    global proc
    xdo('keydown','--window',window,'ctrl+q'); proc.wait(timeout=15)
    xdo('keyup','ctrl+q')
    assert proc.returncode == 0
    stream.close(); proc = None


def shot(name):
    xdo('mousemove','--window',window,959,0); time.sleep(.2)
    path = out/(name+'.png')
    subprocess.run(['ffmpeg','-y','-nostdin','-v','error','-f','x11grab','-draw_mouse','0',
                    '-framerate','10','-video_size','960x648','-i',':96','-frames:v','3','-update','1',str(path)],
                   env=env,check=True,timeout=15)
    return np.asarray(Image.open(path).convert('RGB')).astype(np.int16)


def choose(menu, index, keyboard=False, current=0):
    if keyboard:
        key('F'+str(menu+1))
        key(*(['Down']*max(0,index-current)+['Up']*max(0,current-index)))
        key('Return',event=True)
    else:
        click([60,165,260][menu-1],24)
        click([6,128,216][menu-1]+90,67+42*index)


def model():
    key('F1'); key('Escape')
    text = logfile.read_text()
    return (json.loads(re.findall(r'^display-snapshot (.*)$',text,re.M)[-1]),
            re.findall(r'^display-model (\w+)$',text,re.M)[-1])


def details():
    for index,mode in enumerate(modes):
        start(mode+'-dialogue','en_US.UTF-8','en','en')
        key('Up','Down','Return',game=True)
        initial = model()
        choose(2,index)
        assert model()==initial
        original = shot(mode+'-dialogue-100')
        choose(3,5); shot(mode+'-dialogue-150')
        choose(1,0); shot(mode+'-dialogue-zh-150'); choose(1,1)
        assert model()==initial
        choose(3,2)
        restored = shot(mode+'-dialogue-restored')
        assert np.max(np.abs(original[300:500,308:888]-restored[300:500,308:888]))<=1
        key('F11'); shot(mode+'-dialogue-original-art'); key('F11')
        key('space','greater','Return',game=True)
        sheet = model()
        shot(mode+'-sheet')
        choose(1,0); shot(mode+'-sheet-zh'); choose(1,1)
        assert model()==sheet
        shot(mode+'-sheet-restored')
        checks.append(dict(font=mode,dialogue_model=initial[1],sheet_model=sheet[1]))
        stop()


xlog = (out/'xvfb.log').open('w')
xvfb = subprocess.Popen(['Xvfb',':96','-screen','0','2560x1600x24','-nolisten','tcp'],stdout=xlog,stderr=xlog)
try:
    time.sleep(.4)
    x11 = ctypes.CDLL('libX11.so.6'); x11.XOpenDisplay.restype = ctypes.c_void_p
    for fn in ('XAutoRepeatOff','XFlush','XCloseDisplay'): getattr(x11,fn).argtypes=[ctypes.c_void_p]
    display = x11.XOpenDisplay(b':96'); assert display
    x11.XAutoRepeatOff(display); x11.XFlush(display)
    if a.details_only:
        details()
    else:
        for name,locale,language in [('auto-zh','zh_TW.UTF-8','zh-Hant'),('auto-en','en_US.UTF-8','en'),('auto-other','ja_JP.UTF-8','en')]:
            start(name,locale,language)
            shot(name)
            assert not prefs.exists(), '自動偵測不應建立手動偏好'
            stop()
        start('manual-reference','en_US.UTF-8','en','en')
        original_model = model()
        baseline = shot('current-en')
        for index,mode in enumerate(modes):
            choose(2,index,keyboard=index%2==1,current=max(0,index-1))
            assert json.loads(prefs.read_text())['english_font']==mode
            assert model()==original_model, '字型改變遊戲狀態'
            shot(mode+'-100')
            choose(3,5); shot(mode+'-150'); choose(3,2)
            choose(1,0)
            assert json.loads(prefs.read_text())['english_font']==mode
            choose(2,1)
            zh = shot(mode+'-zh-rounded')
            choose(1,1)
            assert json.loads(prefs.read_text())['english_font']==mode
            assert model()==original_model
            restored = shot(mode+'-restored')
            choose(1,0); choose(2,0); choose(1,1)
            key('F10'); click(750,258); shot(mode+'-settings')
            # F10六列皆有獨立可點按範圍，選擇與F3保持一致。
            click(500,335+34*index)
            assert json.loads(prefs.read_text())['english_font']==mode
            key('Escape')
            key('F11'); shot(mode+'-original-art'); key('F11')
            assert json.loads(prefs.read_text())['english_font']==mode
            checks.append(dict(font=mode,model=original_model[1]))
        choose(2,0)
        restored = shot('current-restored')
        assert np.max(np.abs(baseline[48:]-restored[48:]))<=1, '現有字型沒有還原原畫面'
        choose(2,5)
        stop()
        start('saved-override','zh_TW.UTF-8','en')
        assert json.loads(prefs.read_text())['english_font']=='ibmplexmono'
        shot('saved-override')
        choose(1,2)
        assert json.loads(prefs.read_text())['language']==''
        shot('follow-system-zh')
        stop()
        start('follow-system-en','en_US.UTF-8','en')
        shot('follow-system-en'); stop()
        start('argument-override','zh_TW.UTF-8','en','en')
        shot('argument-override'); stop()
    assert sha(fixture)==fixture_sha and not (out/'unused-save.dat').exists()
    assert all('i18n missing key=' not in f.read_text(errors='replace') for f in out.glob('*.log'))
    report = dict(status='PASS',binary_sha256=sha(binary),verifier_sha256=sha(Path(__file__)),
                  input_sha256=fixture_sha,checks=checks,actions=actions,
                  screenshots={f.name:sha(f) for f in out.glob('*.png')},
                  limitations=['Linux Docker/Xvfb受控單人場景，非Windows/macOS真機或全部畫面驗收'])
    (out/'receipt.json').write_text(json.dumps(report,ensure_ascii=False,indent=2)+'\n')
    print('PASS system language and all language-specific fonts',flush=True)
finally:
    if proc is not None and proc.poll() is None: proc.terminate(); proc.wait(timeout=10)
    if stream is not None and not stream.closed: stream.close()
    xvfb.terminate(); xvfb.wait(timeout=10); xlog.close()
