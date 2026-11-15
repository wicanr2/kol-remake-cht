#!/usr/bin/env python3
"""英文 HD 正常啟動、建角、舊設定操作與新程序重載抽樣。"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import time

p = argparse.ArgumentParser(description=__doc__)
p.add_argument('--root', type=Path, required=True)
p.add_argument('--bin', type=Path, required=True)
p.add_argument('--out', type=Path, required=True)
p.add_argument('--graphics', choices=('ega', 'hd'), default='hd')
a = p.parse_args()
assert Path('/.dockerenv').exists()
root, binary, out = a.root.resolve(), a.bin.resolve(), a.out.resolve()
assert not out.exists()
out.mkdir()
assert out.stat().st_uid == os.getuid()
(out / 'asound.conf').write_text('pcm.!default { type null }\n')
env = dict(os.environ, DISPLAY=':95', HOME='/tmp', XDG_CONFIG_HOME=str(out / 'config'),
           ALSA_CONFIG_PATH=str(out / 'asound.conf'), LIBGL_ALWAYS_SOFTWARE='1')
sha = lambda f: hashlib.sha256(f.read_bytes()).hexdigest()
proc = stream = log = window = None
actions = []
save = out / 'config/kol-remake-cht/save.dat'

def xdo(*args):
    return subprocess.check_output(['xdotool', *map(str, args)], env=env, stderr=subprocess.DEVNULL).decode().strip()

def wait(fn, seconds=45):
    end = time.monotonic() + seconds
    while time.monotonic() < end:
        if fn(): return
        if proc is not None and proc.poll() is not None: raise RuntimeError(log.read_text())
        time.sleep(.05)
    raise TimeoutError(str(log))

def start(name):
    global proc, stream, log, window
    log = out / (name + '.log'); stream = log.open('w')
    cmd = [str(binary), '-lang', 'en', '-graphics', a.graphics, '-scale', '1',
           '-seed', '1', '-music', 'off', '-log-input']
    proc = subprocess.Popen(cmd, cwd=root, env=env, stdout=stream, stderr=stream)
    def visible():
        global window
        try: window = xdo('search', '--onlyvisible', '--name', '武士傳說').splitlines()[0]; return True
        except (subprocess.CalledProcessError, IndexError): return False
    wait(visible)
    xdo('windowmove', window, 0, 0); xdo('windowfocus', window); time.sleep(1)
    actions.append(dict(start=name, command=cmd))

def key(k, game=False):
    n = log.read_text().count('input scene=')
    xdo('keydown', '--window', window, k)
    try:
        if game: wait(lambda: log.read_text().count('input scene=') > n)
        else: time.sleep(.25)
    finally: xdo('keyup', '--window', window, k)
    time.sleep(.25)
    actions.append(dict(key=k, game=game))

def shot(name):
    values = dict(l.split('=', 1) for l in xdo('getwindowgeometry', '--shell', window).splitlines())
    width, height = int(values['WIDTH']), int(values['HEIGHT'])
    xdo('mousemove', '--window', window, width - 1, 0); time.sleep(.2)
    subprocess.run(['ffmpeg', '-y', '-nostdin', '-v', 'error', '-f', 'x11grab', '-draw_mouse', '0',
                    '-video_size', f'{width}x{height}', '-i', ':95', '-frames:v', '1', '-update', '1',
                    str(out / (name + '.png'))], env=env, check=True, timeout=20)

def graphics_choice(mode):
    values = dict(l.split('=', 1) for l in xdo('getwindowgeometry', '--shell', window).splitlines())
    width = int(values['WIDTH'])
    x = 40 if mode == 'ega' else 150
    n = log.read_text().count('toolbar-frame ')
    xdo('mousemove', '--window', window, x * width // 960, 24 * width // 960)
    xdo('mousedown', '--window', window, 1)
    try: wait(lambda: log.read_text().count('toolbar-frame ') > n)
    finally: xdo('mouseup', '--window', window, 1)
    time.sleep(.4)
    states = re.findall(r'display action=\S+ hd=(\w+) state=(\w+)', log.read_text())
    assert states[-1][0] == ('true' if mode == 'hd' else 'false')
    actions.append(dict(graphics=mode, state=states[-1][1]))
    shot('switched-' + mode)
    return states[-1][1]

def stop():
    global proc, stream
    xdo('keydown', '--window', window, 'ctrl+q'); proc.wait(timeout=15)
    xdo('keyup', 'ctrl+q')
    assert proc.returncode == 0, log.read_text()
    stream.close(); proc = None

xlog = (out / 'xvfb.log').open('w')
xvfb = subprocess.Popen(['Xvfb', ':95', '-screen', '0', '2560x1600x24', '-nolisten', 'tcp'], stdout=xlog, stderr=xlog)
try:
    time.sleep(.5)
    start('normal-english-' + a.graphics)
    for k in ['Return', 'Return', '5', 'Down', 'Return', 'l', 'o', 'g', 'a', 'n',
              'Return', 'Return', 'Return', 'Return', 'Down', 'Return', 'Return']:
        key(k, game=True)
    wait(save.exists)
    data = json.loads(save.read_text())
    assert data['characters'][14]['name'] == 'logan'
    initial = sha(save)
    shot('created-character')
    key('F10'); shot('english-display-settings')
    state = re.findall(r'display action=\S+ hd=\w+ state=(\w+)', log.read_text())[-1]
    count = log.read_text().count('input scene=')
    key('space'); key('1')
    assert log.read_text().count('input scene=') == count, '設定輸入穿透'
    key('Right'); key('Down'); key('Return'); shot('english-font-settings')
    assert re.findall(r'display action=\S+ hd=\w+ state=(\w+)', log.read_text())[-1] == state
    key('Escape'); key('F8'); shot('english-assistance'); key('Escape')
    other = 'ega' if a.graphics == 'hd' else 'hd'
    assert graphics_choice(other) == state
    assert graphics_choice(a.graphics) == state
    assert sha(save) == initial, '設定修改了角色保存'
    assert 'i18n missing key=' not in log.read_text()
    stop()
    start('cold-reload')
    assert sha(save) == initial
    assert json.loads(save.read_text())['characters'][14] == data['characters'][14]
    shot('cold-reload'); stop()
    report = dict(passed=True, scope=f'Linux Docker/Xvfb {a.graphics} normal creation and existing settings; not live language switching',
                  binary_sha256=sha(binary), seed=1, actions=actions, save_sha256=initial,
                  screenshots={p.name: sha(p) for p in out.glob('*.png')},
                  original_parity_claimed=False, limitations=['未驗收即時語言切換與新字級／工具列', '沒有驗住宿或長任務流程', 'Windows／macOS真機未驗'])
    (out / 'receipt.json').write_text(json.dumps(report, ensure_ascii=False, indent=2) + '\n')
    print(f'English {a.graphics} GUI PASS', flush=True)
finally:
    if proc is not None and proc.poll() is None:
        proc.terminate(); proc.wait(timeout=10)
    if stream is not None and not stream.closed: stream.close()
    xvfb.terminate(); xvfb.wait(timeout=10); xlog.close()
