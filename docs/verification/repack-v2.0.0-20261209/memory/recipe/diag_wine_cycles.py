import json, os, subprocess, sys, threading, time, zipfile
from pathlib import Path
label = sys.argv[1]; cycles = int(sys.argv[2]); pkg = Path('/pkg'); out = Path('/diag') / label; out.mkdir()
tmp = Path('/scratch'); env = dict(os.environ, DISPLAY=':99', HOME=str(tmp/'h'), XDG_CONFIG_HOME=str(tmp/'c'), WINEPREFIX=str(tmp/'w'), WINEDEBUG='-all', WINEDLLOVERRIDES='mscoree,mshtml=')
for d in ('h', 'c', 'w'): (tmp/d).mkdir()
x = subprocess.Popen(['Xvfb', ':99', '-screen', '0', '1920x1200x24', '-nolisten', 'tcp']); time.sleep(1)
dest = tmp/'game'; dest.mkdir()
with zipfile.ZipFile(pkg) as z: z.extractall(dest)
root = next(dest.iterdir()); log = out/'gui.log'
if os.environ.get('KOL_EXE'): __import__('shutil').copyfile(os.environ['KOL_EXE'], root/'kol.exe')
def anon(): return int(dict(l.split() for l in Path('/sys/fs/cgroup/memory.stat').read_text().splitlines())['anon'])
def xdo(*a): return subprocess.run(['xdotool', *map(str, a)], env=env, capture_output=True, text=True, timeout=10)
def wait(pred, s=180):
    end = time.monotonic() + s
    while time.monotonic() < end:
        if pred(): return True
        time.sleep(.1)
    return False
txt = lambda: log.read_text(errors='replace')
def key(w, k): xdo('keydown', '--window', w, k); time.sleep(.6); xdo('keyup', '--window', w, k); time.sleep(.6)
def settle(seconds=10):
    vals = []
    for _ in range(int(seconds / .5)): vals.append(anon()); time.sleep(.5)
    return dict(peak=max(vals), settled=min(vals[-4:]))
rows = []
with log.open('w') as s:
    p = subprocess.Popen(['/usr/lib/wine/wine64', str(root/'kol.exe'), '-seed', '1', '-log-input'], cwd=root, env=env, stdout=s, stderr=subprocess.STDOUT)
    assert wait(lambda: xdo('search', '--onlyvisible', '--name', '^武士傳說$').returncode == 0)
    w = xdo('search', '--onlyvisible', '--name', '^武士傳說$').stdout.split()[-1]
    xdo('windowfocus', '--sync', w); wait(lambda: 'music cue=title' in txt(), 60)
    for k in ('space', 'Return', '5'): key(w, k)
    rows.append(dict(stage='contents-ega', **settle(6)))
    key(w, 'F10'); assert wait(lambda: 'display-frame hd=false open=true' in txt())
    for i in range(cycles):
        n = txt().count('display-frame hd=true open=true cursor=1')
        key(w, 'Down'); key(w, 'Return'); assert wait(lambda: txt().count('display-frame hd=true open=true cursor=1') > n)
        rows.append(dict(stage=f'hd-{i+1}', **settle()))
        n = txt().count('display-frame hd=false open=true cursor=0')
        key(w, 'Up'); key(w, 'Return'); assert wait(lambda: txt().count('display-frame hd=false open=true cursor=0') > n)
        rows.append(dict(stage=f'ega-{i+1}', **settle()))
        print(rows[-2], rows[-1], flush=True)
    alive = p.poll() is None
    p.terminate()
    try: p.wait(timeout=15)
    except Exception: pass
subprocess.run(['/usr/lib/wine/wineserver', '-k'], env=env); x.terminate()
result = dict(label=label, alive=alive, rows=rows, memory_events=Path('/sys/fs/cgroup/memory.events').read_text())
(out/'cycles.json').write_text(json.dumps(result, indent=2))
for r in rows: print(r['stage'], round(r['peak']/2**30, 2), round(r['settled']/2**30, 2))
