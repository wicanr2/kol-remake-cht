import json, os, subprocess, sys, time
from pathlib import Path
label, binary, extra = sys.argv[1], sys.argv[2], sys.argv[3:]
out = Path('/diag') / label; out.mkdir()
env = dict(os.environ, DISPLAY=':98', HOME='/tmp/h', XDG_CONFIG_HOME='/tmp/c', LIBGL_ALWAYS_SOFTWARE='1')
for d in ('/tmp/h', '/tmp/c'): Path(d).mkdir()
(Path('/tmp/asound.conf')).write_text('pcm.!default { type null }\n'); env['ALSA_CONFIG_PATH'] = '/tmp/asound.conf'
x = subprocess.Popen(['Xvfb', ':98', '-screen', '0', '1920x1200x24', '-nolisten', 'tcp'], stderr=subprocess.DEVNULL); time.sleep(1)
log = out / 'gui.log'; txt = lambda: log.read_text(errors='replace')
def xdo(*a): return subprocess.run(['xdotool', *map(str, a)], env=env, capture_output=True, text=True, timeout=10)
def wait(pred, s=120):
    end = time.monotonic() + s
    while time.monotonic() < end:
        if pred(): return True
        time.sleep(.1)
    return False
def key(w, k): xdo('keydown', '--window', w, k); time.sleep(.5); xdo('keyup', '--window', w, k); time.sleep(.5)
rows = []
with log.open('w') as s:
    p = subprocess.Popen([binary, '-seed', '1', '-log-input', '-music', 'off', *extra], cwd='/src', env=env, stdout=s, stderr=subprocess.STDOUT)
    def rss():
        for l in Path(f'/proc/{p.pid}/status').read_text().splitlines():
            if l.startswith('VmRSS:'): return int(l.split()[1]) * 1024
    def settle(stage, seconds=8):
        vals = []
        for _ in range(int(seconds / .5)): vals.append(rss()); time.sleep(.5)
        rows.append(dict(stage=stage, peak=max(vals), settled=min(vals[-4:])))
    assert wait(lambda: xdo('search', '--onlyvisible', '--name', '武士傳說').returncode == 0), txt()[-2000:]
    w = xdo('search', '--onlyvisible', '--name', '武士傳說').stdout.split()[-1]
    xdo('windowfocus', '--sync', w); time.sleep(3)
    for k in ('space', 'Return', '5'): key(w, k)
    settle('contents-ega', 6)
    key(w, 'F10'); ok = wait(lambda: 'display-frame hd=false open=true' in txt(), 30)
    for i in range(3):
        n = txt().count('display-frame hd=true open=true cursor=1')
        key(w, 'Down'); key(w, 'Return'); ok &= wait(lambda: txt().count('display-frame hd=true open=true cursor=1') > n, 90)
        settle(f'hd-{i+1}', 10)
        n = txt().count('display-frame hd=false open=true cursor=0')
        key(w, 'Up'); key(w, 'Return'); ok &= wait(lambda: txt().count('display-frame hd=false open=true cursor=0') > n, 60)
        settle(f'ega-{i+1}', 6)
    alive = p.poll() is None
    p.terminate(); p.wait(timeout=10)
x.terminate()
result = dict(label=label, binary_sha256=__import__('hashlib').sha256(Path(binary).read_bytes()).hexdigest(), ok=bool(ok), alive=alive, rows=rows)
(out / 'report.json').write_text(json.dumps(result, indent=2))
print(label, 'ok' if ok else 'MARKERS-MISSING', ' '.join(f"{r['stage']}={r['settled']/2**30:.2f}" for r in rows))
