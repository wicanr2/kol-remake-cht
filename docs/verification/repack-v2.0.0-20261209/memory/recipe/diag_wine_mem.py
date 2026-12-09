import json, os, subprocess, sys, threading, time, zipfile
from pathlib import Path
label = sys.argv[1]; pkg = Path('/pkg'); out = Path('/diag') / label; out.mkdir()
tmp = Path('/scratch'); env = dict(os.environ, DISPLAY=':99', HOME=str(tmp/'h'), XDG_CONFIG_HOME=str(tmp/'c'), WINEPREFIX=str(tmp/'w'), WINEDEBUG='-all', WINEDLLOVERRIDES='mscoree,mshtml=')
for d in ('h', 'c', 'w'): (tmp/d).mkdir()
x = subprocess.Popen(['Xvfb', ':99', '-screen', '0', '1920x1200x24', '-nolisten', 'tcp']); time.sleep(1)
dest = tmp/'game'; dest.mkdir()
with zipfile.ZipFile(pkg) as z: z.extractall(dest)
root = next(dest.iterdir()); log = out/'gui.log'
samples = []; stop = False; stage = ['start']
def stat():
    m = dict(l.split() for l in Path('/sys/fs/cgroup/memory.stat').read_text().splitlines())
    rss = {}
    for p in Path('/proc').iterdir():
        if p.name.isdigit():
            try:
                s = (p/'status').read_text(); name = (p/'comm').read_text().strip()
                v = [l for l in s.splitlines() if l.startswith('VmRSS:')]
                if v: rss[name] = max(rss.get(name, 0), int(v[0].split()[1]) * 1024)
            except OSError: pass
    return dict(t=time.monotonic(), stage=stage[0], anon=int(m['anon']), shmem=int(m['shmem']), file=int(m['file']), rss=rss)
def sampler():
    while not stop:
        samples.append(stat()); time.sleep(.25)
th = threading.Thread(target=sampler); th.start()
def xdo(*a): return subprocess.run(['xdotool', *map(str, a)], env=env, capture_output=True, text=True, timeout=10)
def wait(pred, s=180):
    end = time.monotonic() + s
    while time.monotonic() < end:
        if pred(): return True
        time.sleep(.1)
    return False
txt = lambda: log.read_text(errors='replace')
def key(w, k):
    xdo('keydown', '--window', w, k); time.sleep(.8); r = xdo('keyup', '--window', w, k); time.sleep(.8); return r.returncode
result = {}
try:
    with log.open('w') as s:
        p = subprocess.Popen(['/usr/lib/wine/wine64', str(root/'kol.exe'), '-seed', '1', '-log-input'], cwd=root, env=env, stdout=s, stderr=subprocess.STDOUT)
        assert wait(lambda: xdo('search', '--onlyvisible', '--name', '^武士傳說$').returncode == 0)
        w = xdo('search', '--onlyvisible', '--name', '^武士傳說$').stdout.split()[-1]
        xdo('windowfocus', '--sync', w); wait(lambda: 'music cue=title' in txt(), 60)
        for k in ('space', 'Return', '5'): key(w, k)
        stage[0] = 'f10'; key(w, 'F10'); result['f10'] = wait(lambda: 'display-frame hd=false open=true' in txt())
        stage[0] = 'hd-1'; key(w, 'Down'); key(w, 'Return')
        result['hd1'] = wait(lambda: 'display-frame hd=true open=true cursor=1' in txt())
        time.sleep(8)
        stage[0] = 'ega'; key(w, 'Up'); key(w, 'Return'); result['ega'] = wait(lambda: 'display-frame hd=false open=true cursor=0' in txt())
        time.sleep(4)
        n = txt().count('display-frame hd=true open=true cursor=1')
        stage[0] = 'hd-2'; key(w, 'Down'); key(w, 'Return')
        result['hd2'] = wait(lambda: txt().count('display-frame hd=true open=true cursor=1') > n)
        time.sleep(8)
        result['alive'] = p.poll() is None
        p.terminate()
        try: p.wait(timeout=15)
        except Exception: pass
finally:
    stop = True; th.join()
    subprocess.run(['/usr/lib/wine/wineserver', '-k'], env=env); x.terminate()
peak = lambda key: max(s[key] for s in samples)
per = {}
for s in samples:
    for n, v in s['rss'].items(): per[n] = max(per.get(n, 0), v)
by_stage = {}
for s in samples:
    by_stage[s['stage']] = max(by_stage.get(s['stage'], 0), s['anon'])
result.update(label=label, anon_peak=peak('anon'), shmem_peak=peak('shmem'), anon_peak_by_stage=by_stage,
              rss_peak_by_process=dict(sorted(per.items(), key=lambda kv: -kv[1])[:5]),
              memory_events=Path('/sys/fs/cgroup/memory.events').read_text(), cgroup_peak=int(Path('/sys/fs/cgroup/memory.peak').read_text()))
(out/'report.json').write_text(json.dumps(result, ensure_ascii=False, indent=2))
print(json.dumps(result, ensure_ascii=False, indent=1))
