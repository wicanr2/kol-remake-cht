#!/usr/bin/env python3
"""SPEC-047 第 3 期觸控驗收：同一份情境腳本，在桌面 Xvfb 或 Android 模擬器上逐步點按。

Docker 限定。桌面用 kol-platform-verify 映像，執行檔帶 `-touch-ui 寬x高@密度`，滑鼠左鍵當手指；
Android 用 kol-android 映像，由 tools/android_touch_verify_in_container.sh 開好模擬器後呼叫，
以 `adb shell input` 送觸控、`screencap` 截圖、logcat 收遊戲記錄（`-log-input`）。

每一步等遊戲記下這一下的結果（`display action=` 與其後的快照、下一幀的回條），
再以快照的 `touch` 段核對情境鍵、鍵盤、☰ 選單與書本游標，並截圖。
點按位置取自快照記下的畫面位置（可點區、情境鍵、鍵盤），落點仍由遊戲自己的命中判斷決定。

  verify_touch.py desktop --bin <kol> --root <工作樹> --out <新目錄> --scenario book [--size 1371x617@1.5]
  verify_touch.py android --apk-dir <輸出> --out <新目錄> --scenario book [--fixture save.json [--round r.json]]
"""
import argparse
import hashlib
import json
import os
import re
import shutil
import subprocess
import time
from pathlib import Path

APP = 'io.github.wicanr2.kolremake.app'
sha = lambda path: hashlib.sha256(Path(path).read_bytes()).hexdigest()


class Failed(Exception):
    pass


# ---------------------------------------------------------------- 後端

class Desktop:
    """Xvfb 真窗：滑鼠當手指，返回鍵改點畫面上的「返回」。"""
    kind = 'desktop'

    def __init__(self, a, out):
        self.a, self.out = a, out
        (out / 'asound.conf').write_text('pcm.!default { type null }\n')
        self.config = out / 'config'
        self.env = dict(os.environ, DISPLAY=a.display, HOME='/tmp', XDG_CONFIG_HOME=str(self.config),
                        ALSA_CONFIG_PATH=str(out / 'asound.conf'), LIBGL_ALWAYS_SOFTWARE='1',
                        # llvmpipe 預設開與主機核心數相同的執行緒；容器只給 2 核時會一直被節流。
                        LP_NUM_THREADS='2')
        self.xvfb = subprocess.Popen(['Xvfb', a.display, '-screen', '0', '2600x1200x24', '-nolisten', 'tcp'],
                                     stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        time.sleep(1)
        self.proc = self.window = None
        self.offset = (0, 0)

    def view_size(self):
        w, h = self.a.size.split('@')[0].split('x')
        return int(w), int(h)

    def install_save(self, fixture, round_save):
        place_saves(self.config / 'kol-remake-cht', fixture, round_save)

    def launch(self):
        self.logfile = self.out / 'game.log'
        self.stream = self.logfile.open('w')
        argv = [str(self.a.bin), '-touch-ui', self.a.size, '-music', 'off', '-log-input',
                '-lang', self.a.lang, '-seed', '1']
        self.proc = subprocess.Popen(argv, cwd=self.a.root, env=self.env, stdout=self.stream,
                                     stderr=subprocess.STDOUT)
        end = time.monotonic() + 60
        while time.monotonic() < end:
            try:
                self.window = self.xdo('search', '--onlyvisible', '--pid', self.proc.pid).split()[0]
                break
            except (subprocess.CalledProcessError, IndexError):
                time.sleep(.1)
        if not self.window:
            raise Failed('視窗沒有出現')
        self.xdo('windowmove', self.window, 0, 0)
        return argv

    def xdo(self, *args):
        return subprocess.run(['xdotool', *map(str, args)], env=self.env, capture_output=True,
                              text=True, check=True).stdout

    def lines(self):
        return self.logfile.read_text(errors='replace').splitlines()

    def alive(self):
        return self.proc.poll() is None

    def down(self, x, y):
        self.xdo('mousemove', '--window', self.window, int(x), int(y))
        time.sleep(.05)
        self.xdo('mousedown', '--window', self.window, 1)

    def move(self, x, y):
        self.xdo('mousemove', '--window', self.window, int(x), int(y))

    def up(self, x, y):
        self.xdo('mouseup', '--window', self.window, 1)

    def back(self, run):
        # 桌面沒有系統返回鍵，點左側欄的「返回」。
        run.press(*run.system(1))

    def shot(self, path):
        subprocess.run(['import', '-window', self.window, str(path)], env=self.env, check=True, timeout=30)

    def info(self):
        return dict(size=self.a.size, binary_sha256=sha(self.a.bin))

    def close(self):
        if self.proc and self.alive():
            self.proc.terminate()
            try:
                self.proc.wait(10)
            except subprocess.TimeoutExpired:
                self.proc.kill()
        self.xvfb.terminate()


class Android:
    """模擬器：adb input 送觸控，返回鍵送 KEYCODE_BACK（D7 的系統返回）。"""
    kind = 'android'

    def __init__(self, a, out):
        self.a, self.out = a, out
        self.logfile = out / 'logcat.txt'
        self.logcat = None
        self.offset = (0, 0)

    def adb(self, *args, check=True, binary=False):
        r = subprocess.run(['adb', *map(str, args)], capture_output=True, check=check, timeout=120)
        return r.stdout if binary else r.stdout.decode(errors='replace')

    def install_save(self, fixture, round_save):
        files = '/data/data/%s/files' % APP
        base = files + '/config/kol-remake-cht'
        self.adb('shell', 'am', 'force-stop', APP)
        self.adb('shell', 'rm', '-rf', base + '/save.dat', base + '/save.dat.battle.json')
        if fixture is None:
            return
        uid = self.adb('shell', 'stat', '-c', '%u', '/data/data/' + APP).strip()
        self.adb('shell', 'mkdir', '-p', base)
        self.adb('push', fixture, base + '/save.dat')
        if round_save:
            self.adb('push', round_save, base + '/save.dat.battle.json')
        self.adb('shell', 'chown', '-R', '%s:%s' % (uid, uid), files + '/config')
        self.adb('shell', 'restorecon', '-R', files + '/config')

    def launch(self):
        self.adb('logcat', '-c')
        self.logcat = subprocess.Popen(['adb', 'logcat', '-v', 'tag', 'GoLog:V', 'kol:V', '*:S'],
                                       stdout=self.logfile.open('w'), stderr=subprocess.DEVNULL)
        argv = ['am', 'start', '-W', '-n', APP + '/.MainActivity', '--ez', 'log_input', 'true']
        self.adb('shell', *argv)
        # 遊戲畫面所在的 View 依 WindowInsets 內縮（MainActivity），點按座標要加上左上角內縮。
        end = time.monotonic() + 120
        while time.monotonic() < end:
            inset = [l for l in self.raw() if l.startswith('I/kol') and '遊戲區內縮' in l]
            if inset:
                m = re.search(r'左(\d+) 上(\d+)', inset[-1])
                self.offset = (int(m.group(1)), int(m.group(2)))
                if any('display' in l or 'audio cue' in l or 'interface-language' in l for l in self.lines()):
                    break
            time.sleep(1)
        time.sleep(3)
        inset = [l for l in self.raw() if '遊戲區內縮' in l]
        m = re.search(r'左(\d+) 上(\d+) 右(\d+) 下(\d+)', inset[-1])
        self.inset = tuple(int(v) for v in m.groups())
        self.offset = self.inset[:2]
        return argv

    def view_size(self):
        size = self.adb('shell', 'wm', 'size').split()[-1]
        h, w = sorted(int(v) for v in size.split('x'))
        left, top, right, bottom = self.inset
        return w - left - right, h - top - bottom

    def raw(self):
        return self.logfile.read_text(errors='replace').splitlines()

    def lines(self):
        """GoLog 把一行切成 1024 位元組一段送進 logcat；把快照那幾段接回一行。"""
        out, pending = [], None
        for raw in self.raw():
            m = re.match(r'([VDIWEF])/GoLog\s*: ?(.*)$', raw)
            if not m:
                continue
            prio, msg = m.groups()
            if pending is not None and prio == 'I':
                pending += msg
                try:
                    json.loads(pending[len('display-snapshot '):])
                except ValueError:
                    continue
                out.append(pending)
                pending = None
                continue
            if prio == 'I' and msg.startswith('display-snapshot '):
                try:
                    json.loads(msg[len('display-snapshot '):])
                    out.append(msg)
                except ValueError:
                    pending = msg
                continue
            out.append(msg)
        return out

    def alive(self):
        return bool(self.adb('shell', 'pidof', APP, check=False).strip())

    def motion(self, kind, x, y):
        self.adb('shell', 'input', 'motionevent', kind, int(x) + self.offset[0], int(y) + self.offset[1])

    def down(self, x, y):
        self.motion('DOWN', x, y)

    def move(self, x, y):
        self.motion('MOVE', x, y)

    def up(self, x, y):
        self.motion('UP', x, y)

    def back(self, run):
        self.adb('shell', 'input', 'keyevent', 'KEYCODE_BACK')

    def shot(self, path):
        Path(path).write_bytes(self.adb('exec-out', 'screencap', '-p', binary=True))

    def info(self):
        size = self.adb('shell', 'wm', 'size').strip()
        density = self.adb('shell', 'wm', 'density').strip()
        apk = Path(self.a.apk_dir) / 'kol-ega.apk'
        return dict(wm_size=size, wm_density=density, apk_sha256=sha(apk), view_inset=list(self.inset))

    def close(self):
        if self.logcat:
            self.logcat.terminate()


def place_saves(directory, fixture, round_save):
    directory.mkdir(parents=True, exist_ok=True)
    for name in ('save.dat', 'save.dat.battle.json'):
        (directory / name).unlink(missing_ok=True)
    if fixture is not None:
        shutil.copyfile(fixture, directory / 'save.dat')
    if round_save is not None:
        shutil.copyfile(round_save, directory / 'save.dat.battle.json')


# ---------------------------------------------------------------- 共用步驟

class Run:
    def __init__(self, backend, out):
        self.b, self.out = backend, out
        self.steps, self.n = [], 0
        self.state = {}

    def count(self):
        return sum(1 for l in self.b.lines() if l.startswith('display action='))

    def snapshots(self):
        return [l for l in self.b.lines() if l.startswith('display-snapshot ')]

    def ready(self):
        """等遊戲記下 touch-ready（讀完存檔、遊戲區排好），取那一份快照當起點。"""
        started = time.monotonic()
        self.wait(lambda: any(l.startswith('display action=touch-ready ') for l in self.b.lines()), 900,
                  '遊戲載入（touch-ready）')
        snap = self.snapshots()
        self.state = json.loads(snap[-1][len('display-snapshot '):])
        self.ready_seconds = round(time.monotonic() - started, 1)
        time.sleep(1)

    def wait(self, pred, seconds, why):
        end = time.monotonic() + seconds
        while time.monotonic() < end:
            if pred():
                return
            if not self.b.alive():
                raise Failed('遊戲提早結束：' + why)
            time.sleep(.1)
        raise Failed('逾時：' + why)

    def act(self, name, fn, check=None, shot=True, react=True, settle=None):
        """做一個動作，等遊戲回報結果，核對並截圖。react=False 表示這一下預期沒有反應。"""
        before, snaps = self.count(), len(self.snapshots())
        touches = len([l for l in self.b.lines() if l.startswith('touch ')])
        self.mark = len(self.b.lines())
        started = time.monotonic()
        fn()
        if react:
            # 按壓落在兩次更新之間時遊戲看不到；沒有任何記錄就加長按住時間再按一次。
            for attempt in range(3):
                try:
                    self.wait(lambda: len(self.snapshots()) > snaps, max(8, self.frame(12)), name + ' 沒有反應')
                    break
                except Failed:
                    if attempt == 2 or len([l for l in self.b.lines() if l.startswith('touch ')]) != touches:
                        raise
                    print('RETRY', name, flush=True)
                    fn()
            # 同一下可能連著兩次事件（返回鍵先記一次、token 處理完再記一次）；等記錄靜下來。
            last = -1
            while True:
                time.sleep(.6 if self.b.kind == 'desktop' else 1.5)
                n = len(self.snapshots())
                if n == last:
                    break
                last = n
            lines = self.b.lines()
            tail = max(i for i, l in enumerate(lines) if l.startswith('display-snapshot '))
            self.wait(lambda: any(re.match(r'(display|toolbar)-frame ', l) for l in self.b.lines()[tail:]),
                      40, name + ' 沒有畫出下一幀')
        else:
            time.sleep(2 if self.b.kind == 'desktop' else 4)
            if self.count() != before:
                raise Failed(name + ' 預期沒有反應，卻有記錄')
        time.sleep(settle if settle is not None else max(1.2 if self.b.kind == 'desktop' else 2.5, self.frame(3)))
        snap = self.snapshots()
        self.state = json.loads(snap[-1][len('display-snapshot '):]) if snap else {}
        row = dict(step=len(self.steps) + 1, name=name, seconds=round(time.monotonic() - started, 2),
                   scene=self.state.get('scene'), touch=summary(self.state.get('touch', {})))
        input_lines = [l for l in self.b.lines() if l.startswith(('touch ', 'input scene='))]
        row['log_tail'] = input_lines[-3:]
        if check is not None:
            ok = check(self.state)
            row['check'] = 'PASS' if ok else 'FAIL'
            if not ok:
                self.record(row, True)
                raise Failed(name + ' 核對不符：' + json.dumps(row, ensure_ascii=False)[:1500])
        self.record(row, shot)
        print('PASS' if check else 'STEP', row['step'], name, row['scene'], flush=True)
        return self.state

    def record(self, row, shot):
        if shot:
            self.n += 1
            path = self.out / ('%03d-%s.png' % (self.n, re.sub(r'[^0-9A-Za-z_-]+', '-', row['name'])[:40]))
            self.b.shot(path)
            row['screenshot'] = dict(file=path.name, sha256=sha(path))
        self.steps.append(row)

    # 畫面位置 ---------------------------------------------------------
    def touch(self):
        return self.state.get('touch') or {}

    def canvas(self, x, y):
        x0, y0, kx, ky = self.touch()['canvas_map']
        return x0 + x * kx, y0 + y * ky

    def target(self, pick):
        targets = self.touch().get('targets') or []
        if isinstance(pick, int):
            t = targets[pick]
        else:
            found = [t for t in targets if pick(t)]
            if not found:
                raise Failed('找不到可點區：' + json.dumps(targets)[:800])
            t = found[0]
        x0, y0, x1, y1 = t['rect']
        return self.canvas((x0 + x1) / 2, (y0 + y1) / 2)

    def key(self, text=None, tokens=None):
        t = self.touch()
        for i, label in enumerate(t.get('key_text') or []):
            if label == text or (tokens is not None and t['keys'][i] == tokens):
                x0, y0, x1, y1 = t['key_rects'][i]
                return (x0 + x1) / 2, (y0 + y1) / 2
        raise Failed('找不到情境鍵 %r %r：%r' % (text, tokens, t.get('key_text')))

    def board(self, token):
        x0, y0, x1, y1 = self.touch()['keyboard'][token]
        return (x0 + x1) / 2, (y0 + y1) / 2

    def system(self, i):
        x0, y0, x1, y1 = self.touch()['system'][i]
        return (x0 + x1) / 2, (y0 + y1) / 2

    # 動作 -------------------------------------------------------------
    # 手勢的長短看遊戲的紀錄決定（見 press）。frame 只用來估等候與截圖前的停頓。
    def frame(self, n):
        # 還沒量到 tps（剛啟動那一份快照是 0）就當作遊戲的額定 60。
        tps = self.touch().get('tps') or 0
        return n / tps if tps >= 1 else n / 60

    def seen(self, mark, prefix, count=1, limit=120):
        """等遊戲記下 count 行以 prefix 開頭的紀錄（從第 mark 行起算）。逾時回 False，不丟例外。"""
        end = time.monotonic() + limit
        while time.monotonic() < end:
            if sum(1 for l in self.b.lines()[mark:] if l.startswith(prefix)) >= count:
                return True
            if not self.b.alive():
                raise Failed('遊戲提早結束')
            time.sleep(.05)
        return False

    def press(self, x, y, until=None):
        """按下，等遊戲記下 touch down（它真的看到手指）才放開。until=(prefix, n) 表示按住到
        遊戲另記下 n 行 prefix 才放開（長按、按住連走）。不用 tps 猜時間：模擬器的更新頻率
        在 0.3 到數十之間跳動，照上一份快照的 tps 算，點一下可能按成長按，也可能短到看不到。"""
        mark = len(self.b.lines())
        self.b.down(x, y)
        self.seen(mark, 'touch down ')
        if until is not None:
            self.seen(mark, *until, limit=240)
        self.b.up(x, y)

    def tap(self, name, point, **kw):
        return self.act(name, lambda: self.press(*point), **kw)

    def long_press(self, name, point, **kw):
        return self.act(name, lambda: self.press(*point, until=('touch long-press ', 1)), **kw)

    def swipe(self, name, start, end, steps=10, **kw):
        """先移第一小段再等 touch down：遊戲第一眼若已看到移動後的位置，就從那裡起算，
        不會停在原地滿 30 次更新而變成長按。之後每 0.3 秒移一段，到終點按住到記下 swipe 才放開。"""
        def run():
            mark = len(self.b.lines())
            at = lambda i: (start[0] + (end[0] - start[0]) * i / steps, start[1] + (end[1] - start[1]) * i / steps)
            self.b.down(*start)
            self.b.move(*at(1))
            self.seen(mark, 'touch down ')
            for i in range(2, steps + 1):
                self.b.move(*at(i))
                time.sleep(.3)
            self.seen(mark, 'touch swipe-', limit=120)
            self.b.up(*end)
        return self.act(name, run, **kw)

    def back(self, name, **kw):
        return self.act(name, lambda: self.b.back(self), **kw)

    def icon(self, name, sprite, **kw):
        """圖示列：白框不在那一格時第一下只移白框，第二下確認（與滑鼠相同）。"""
        icons = town(self.state).get('icons') or []
        if sprite not in icons:
            raise Failed('%s：圖示列 %r 沒有 %d' % (name, icons, sprite))
        i = icons.index(sprite)
        if town(self.state).get('selected') != i:
            self.tap(name + '-select', self.target(i), check=lambda s: town(s).get('selected') == i)
        return self.tap(name, self.target(i), **kw)

    def bar(self, name, cmd, **kw):
        """戰場指令列：白框不在那一格時第一下只移白框，第二下確認。
        法術清單與正負選擇那兩層，清單列排在圖示前面。"""
        b = bstate(self.state)
        bar = b.get('bar') or []
        if cmd not in bar:
            raise Failed('%s：指令列 %r 沒有 0x%02X' % (name, bar, cmd))
        i = bar.index(cmd)
        off = 0
        if battle(self.state).get('prompt') in (PROMPT_SPELL, PROMPT_AFFECT):
            off = len(self.touch().get('targets') or []) - len(bar)
        if b.get('selected') != i:
            self.tap(name + '-select', self.target(off + i), check=lambda s: bstate(s).get('selected') == i)
        return self.tap(name, self.target(off + i), **kw)

    def choose(self, name, index, **kw):
        """清單第 index 列：反白不在那一列時先點一下移反白（D4），再點一下確認。"""
        t = (self.touch().get('targets') or [])[index]
        if t.get('preview'):
            self.tap(name + '-preview', self.target(index),
                     check=lambda s: not ((s.get('touch') or {}).get('targets') or [{}] * (index + 1))[index].get('preview'))
        return self.tap(name, self.target(index), **kw)


def summary(t):
    keep = ('fps', 'tps', 'menu_open', 'keys', 'key_text', 'typing', 'typing_max', 'book', 'bottom')
    return {k: t[k] for k in keep if k in t}


def scene(name):
    return lambda s: s.get('scene') == name


def book(s):
    return (s.get('touch') or {}).get('book') or {}


# ---------------------------------------------------------------- 情境

def scenario_book(r):
    """書本與建角：第 3 節的目錄、返回、選角色、建角各層、命名鍵盤、刪除與圖像編輯器，
    另含 ☰ 選單、長按與上下滑。從沒有存檔的新安裝開始。"""
    b = r.b
    # 標題與封面：點畫面中央（遊戲區一定蓋住中央）。之後的位置都取自快照。
    w, h = b.view_size()
    r.tap('title', (w / 2, h / 2), check=scene('flow:cover'))
    r.tap('cover', (w / 2, h / 2), check=scene('flow:contents'))
    r.tap('menu-open', r.system(0), check=lambda s: s['touch']['menu_open'])
    r.back('menu-close-by-back', check=lambda s: not s['touch']['menu_open'] and s['scene'] == 'flow:contents')
    # 第 3 節：目錄頁 5、6。
    # 選隊長清單收滾輪：上下滑各一次（手指往上＝D、往下＝U），步驟記錄要有 swipe。
    r.tap('contents-6', r.target(lambda t: t['tokens'] == ['6']), check=scene('flow:select'))
    x0, y0 = r.canvas(480, 300)
    dy = r.touch()['dp'] * 60
    r.swipe('select-swipe-up', (x0, y0 + dy), (x0, y0 - dy),
            check=lambda s: book(s)['select_cursor'] >= 2 and swiped(r, 'D'))
    cursor = book(r.state)['select_cursor']
    r.swipe('select-swipe-down', (x0, y0 - dy), (x0, y0 + dy),
            check=lambda s: book(s)['select_cursor'] < cursor and swiped(r, 'U'))
    r.back('select-back', check=scene('flow:contents'))
    r.tap('contents-5', r.target(lambda t: t['tokens'] == ['5']), check=scene('flow:menu'))
    r.back('menu-back', check=scene('flow:contents'))
    r.tap('contents-5-again', r.target(lambda t: t['tokens'] == ['5']), check=scene('flow:menu'))
    # 選要編輯的角色：第一下只移反白，第二下確認；返回送 ESC。
    r.tap('menu-edit-picture-preview', r.target(3), check=lambda s: book(s)['menu_cursor'] == 3)
    r.tap('menu-edit-picture', r.target(3), check=scene('flow:editpick'))
    r.tap('editpick-row2-preview', r.target(2), check=lambda s: book(s)['edit_cursor'] == 2)
    r.back('editpick-back', check=scene('flow:menu'))
    # 圖像編輯器：落筆、提筆、取色、切換工具列；改過之後離開，存檔問句答否。
    r.choose('menu-edit-picture-2', 3, check=scene('flow:editpick'))
    r.choose('editpick-open', book(r.state)['edit_cursor'], check=scene('flow:editor'))
    ed = lambda s: s.get('bitmap_editor') or {}
    # 編輯器開在工具列模式；切換鍵進畫布模式後試落筆、提筆、取色，在畫布點一格，再切回工具列點離開。
    r.tap('editor-canvas-mode', r.key(tokens='ESC'), check=lambda s: ed(s).get('tools_mode') is False)
    r.tap('editor-pen-down', r.key(tokens='d'), check=lambda s: ed(s).get('pen') is True)
    r.tap('editor-pen-up', r.key(tokens='u'), check=lambda s: ed(s).get('pen') is False)
    color = ed(r.state)['color']
    r.tap('editor-pick', r.key(tokens='c'), check=lambda s: 'color' in ed(s))
    pix = ed(r.state)['pix_sha256']
    r.tap('editor-plot', r.canvas(60 * 3, 60 * 3), check=lambda s: ed(s).get('modified') is True
          and (ed(s).get('x'), ed(s).get('y')) != (20, 20))
    r.tap('editor-tools-mode', r.key(tokens='ESC'), check=lambda s: ed(s).get('tools_mode') is True)
    exit_tool = r.canvas(48 * 3, 180 * 3)
    r.tap('editor-exit', exit_tool, check=lambda s: ed(s).get('tool') == 0)
    if not ed(r.state).get('asking'):
        r.tap('editor-exit-run', exit_tool, check=lambda s: ed(s).get('asking') is True)
    if r_keys(r.state) != ['y', 'n']:
        raise Failed('存檔問句的情境鍵不是 y／n：%r' % r_keys(r.state))
    r.tap('editor-save-no', r.key(tokens='n'), check=lambda s: s['scene'] != 'flow:editor')
    # 建角：命名鍵盤（字母、退格、空白、確定），種族、副選項、職業各選一列，屬性點 ACCEPT STATS，
    # 肖像點上下箭頭，最後 ACCEPT。
    roster = book(r.state)['roster']
    if r.state['scene'] != 'flow:menu':
        r.back('editpick-back-2', check=scene('flow:menu'))
    r.choose('menu-create', 1, check=lambda s: s['scene'] == 'flow:newchar' and s['touch'].get('typing') == '')
    for ch in 'ARX':
        r.tap('name-' + ch, r.board(ch), check=lambda s, ch=ch: s['touch']['typing'].endswith(ch))
    r.tap('name-bs', r.board('BS'), check=lambda s: s['touch']['typing'] == 'AR')
    r.tap('name-T', r.board('T'), check=lambda s: s['touch']['typing'] == 'ART')
    r.tap('name-space', r.board('SPACE'), check=lambda s: s['touch']['typing'] == 'ART ')
    r.tap('name-I', r.board('I'), check=lambda s: s['touch']['typing'] == 'ART I')
    r.tap('name-ok', r.board('RET'), check=lambda s: book(s)['create']['stage'] == 1
          and book(s)['create']['name'] == 'ART I' and 'typing' not in s['touch'])
    stage = lambda n: (lambda s: book(s)['create']['stage'] == n)
    r.choose('race-elf', 1, check=stage(2))
    r.choose('secondary-first', 0, check=stage(3))
    r.choose('profession-first', 0, check=stage(4))
    r.choose('stats-accept', 1, check=stage(5))
    portrait = book(r.state)['create']['portrait']
    r.tap('picture-down', r.target(lambda t: t['tokens'] == ['D']),
          check=lambda s: book(s)['create']['portrait'] != portrait)
    r.tap('picture-up', r.target(lambda t: t['tokens'] == ['U']),
          check=lambda s: book(s)['create']['portrait'] == portrait)
    r.tap('picture-accept', r.target(lambda t: t['tokens'] == ['RET']),
          check=lambda s: s['scene'] == 'flow:menu' and book(s)['roster'] == roster + 1)
    # 刪除角色：點一列，確認窗用情境鍵「否」再「是」。
    r.choose('menu-delete', 2, check=scene('flow:delete'))
    r.choose('delete-pick', 1, check=lambda s: book(s)['delete']['confirm'] and r_keys(s) == ['Y', 'N'])
    r.tap('delete-no', r.key(tokens='N'), check=lambda s: not book(s)['delete']['confirm']
          and book(s)['delete']['deleted'] == 0)
    r.choose('delete-pick-again', 1, check=lambda s: book(s)['delete']['confirm'])
    r.tap('delete-yes', r.key(tokens='Y'), check=lambda s: book(s)['delete']['deleted'] == 1)
    r.back('delete-back', check=scene('flow:menu'))
    r.back('menu-back-2', check=scene('flow:contents'))
    # 開始遊戲：目錄 6、選隊長，進旅店。長按等於右鍵空白鍵，讀完旅店那一句。
    r.tap('contents-6-start', r.target(lambda t: t['tokens'] == ['6']), check=scene('flow:select'))
    r.choose('select-leader', 0, check=lambda s: s['scene'] != 'flow:select')
    # 旅店：長按等於右鍵空白鍵，讀完進門那一句（第 2 節 D6）。
    icons = town(r.state).get('icons')
    r.long_press('inn-long-press', r.canvas(700, 400),
                 check=lambda s: town(s).get('icons') != icons and gestured(r, 'long-press'))
    # MOUTH 問話：遊戲內鍵盤打字、退格、確定（第 3 節）。
    r.icon('inn-mouth', SPRITE_MOUTH, check=lambda s: s['touch'].get('typing') == ''
           and s['touch'].get('typing_max') == 23)
    for ch in 'ELVX':
        r.tap('mouth-' + ch, r.board(ch), check=lambda s, ch=ch: s['touch'].get('typing', '').endswith(ch))
    r.tap('mouth-bs', r.board('BS'), check=lambda s: s['touch'].get('typing') == 'ELV')
    r.tap('mouth-ok', r.board('RET'), check=lambda s: 'typing' not in s['touch'])
    # 讀完回答：點一下等於左鍵，空白鍵圖示列只有一格時直接送出。
    for i in range(6):
        if town(r.state).get('icons') != [SPRITE_SPACEBAR]:
            break
        r.tap('mouth-reply-%d' % i, r.target(0), check=lambda s: True)
    # 旅店沒有 U-TURN 也沒有 ESC：返回鍵依 D7 打開 ☰ 選單，再按一次收起。
    r.back('inn-back-opens-menu', check=lambda s: s['touch']['menu_open'])
    r.back('inn-back-closes-menu', check=lambda s: not s['touch']['menu_open'])
    # 從門出去，回到城鎮地圖。
    r.icon('inn-door', SPRITE_DOOR, check=lambda s: town(s).get('mode') != 2)
    while town(r.state).get('icons') == [SPRITE_SPACEBAR]:
        r.tap('door-text', r.target(0), check=lambda s: True)
    # 地圖上按住：依手指相對隊伍的方位連走（D3）。按住約 70 次更新，至少要走兩格。
    walked = None
    for name, (mx, my) in (('L', (0x180 - 120, 0x62)), ('R', (0x190 + 130, 0x62)),
                           ('U', (0x190, 0x62 - 34)), ('D', (0x190, 0x62 + 40))):
        x0, y0 = town(r.state).get('x'), town(r.state).get('y')
        point = r.canvas(mx * 3 // 2, my * 3)
        # 按住到遊戲記下三批方向 token 才放開（第一步、18 次更新後開始連走）。
        r.act('walk-hold-' + name, lambda point=point: r.press(*point, until=('input scene=town', 3)),
              check=lambda s: True)
        x1, y1 = town(r.state).get('x'), town(r.state).get('y')
        if abs(x1 - x0) + abs(y1 - y0) >= 2:
            walked = dict(direction=name, start=[x0, y0], end=[x1, y1])
            break
    if walked is None:
        raise Failed('按住地圖四個方向都沒有連走兩格')
    return dict(editor_color_before_pick=color, editor_pix_before_plot=pix, walked=walked)


SPRITE_SPACEBAR, SPRITE_DOOR, SPRITE_MOUTH, SPRITE_TRAIN, SPRITE_UTURN = 4, 5, 6, 13, 18
SPRITE_YES, SPRITE_NO, SPRITE_AWARD = 10, 11, 15
SPRITE_SHEET_ITEMS, SPRITE_ITEM_USE, SPRITE_ITEM_GIVE = 19, 0x09 + 3, 0x0E + 3


def town(s):
    return s.get('town') or {}


def gestured(r, kind):
    return any(l.startswith('touch ' + kind) for l in r.b.lines()[r.mark:])


def swiped(r, token):
    """這一步的記錄裡有 swipe-token，且沒有被當成點按。"""
    lines = r.b.lines()
    start = r.mark
    gestures = [l for l in lines[start:] if l.startswith('touch ')]
    return any(l.startswith('touch swipe-' + token) for l in gestures) and not any(
        l.startswith('touch tap ') for l in gestures)


def r_keys(s):
    return (s.get('touch') or {}).get('keys')


def bootstrap(r):
    """讀存檔開場：點 ☰ 兩下（開、關），核對選單開關。位置取自 touch-ready 那一份快照。"""
    r.tap('boot-menu-open', r.system(0), check=lambda s: s['touch']['menu_open'])
    r.tap('boot-menu-close', r.system(0), check=lambda s: not s['touch']['menu_open'])


def spacebar(r, name):
    """讀完只有空白鍵圖示的那幾頁：點那一格。"""
    n = 0
    while town(r.state).get('icons') == [SPRITE_SPACEBAR] and n < 8:
        r.tap('%s-space-%d' % (name, n), r.target(0), check=lambda s: True)
        n += 1


def rows(r):
    """清單列（圖示列以外、帶 RET 的可點區），由上而下。"""
    icons = len(town(r.state).get('icons') or [])
    targets = (r.touch().get('targets') or [])[icons:]
    return [i + icons for i, t in sorted(enumerate(targets), key=lambda it: it[1]['rect'][1])
            if t['tokens'] and t['tokens'][-1] == 'RET']


def scenario_town(r):
    """城鎮：訓練的點數情境鍵、資料頁換人與物品頁「給誰」（第 3 節）。夾具放在城 1 訓練所門邊。"""
    bootstrap(r)
    # 城鎮地圖沒有 ESC 與 U-TURN：返回鍵依 D7 打開 ☰ 選單，再按一次收起。
    r.back('map-back-opens-menu', check=lambda s: s['touch']['menu_open'])
    r.back('map-back-closes-menu', check=lambda s: not s['touch']['menu_open'])
    start = (town(r.state).get('x'), town(r.state).get('y'))
    r.tap('walk-to-door', r.canvas(0x190 * 3 // 2, (0x62 + 40) * 3),
          check=lambda s: (town(s).get('x'), town(s).get('y')) != start or town(s).get('at_door'))
    r.tap('enter', r.target(town(r.state).get('selected', 0)), check=lambda s: town(s).get('mode') == 2)
    spacebar(r, 'enter')
    # 兩人以上的隊伍先問「哪一位需要幫忙」：點第一位的肖像（等於按 1）。
    if town(r.state).get('icons') == [SPRITE_DOOR]:
        r.tap('speaker-1', r.target(lambda t: t['tokens'] == ['1']),
              check=lambda s: SPRITE_AWARD in (town(s).get('icons') or []))
    r.icon('award', SPRITE_AWARD, check=lambda s: True)
    for i in range(6):
        t = town(r.state)
        if r.touch().get('keys') and 'RET' in r.touch()['keys']:
            break
        if t.get('icons') == [SPRITE_SPACEBAR]:
            spacebar(r, 'award-%d' % i)
        elif SPRITE_YES in (t.get('icons') or []) and not rows(r):
            r.icon('award-yes-%d' % i, SPRITE_YES, check=lambda s: True)
        elif rows(r):
            r.tap('award-row-%d' % i, r.target(rows(r)[0]), check=lambda s: True)
        else:
            raise Failed('訓練流程不認得的畫面：%r' % t)
    if r.touch().get('keys') != ['1', '2', '3', '4', '5', 'RET']:
        raise Failed('訓練點數的情境鍵不對：%r' % r.touch().get('keys'))
    r.tap('train-1', r.key(tokens='1'), check=lambda s: s['touch'].get('keys') == ['1', '2', '3', '4', '5', 'RET'])
    r.tap('train-ok', r.key(tokens='RET'), check=lambda s: s['touch'].get('keys') != ['1', '2', '3', '4', '5', 'RET'])
    spacebar(r, 'train-done')
    # 出門回到城鎮地圖，點第一位的肖像打開資料頁（城鎮戶外按 1，RE-150）。
    r.icon('train-leave', SPRITE_DOOR, check=lambda s: True)
    spacebar(r, 'left')
    if town(r.state).get('mode') == 2:
        raise Failed('讀完道別仍在建築內：%r' % town(r.state))
    names = [p.split(' gold=')[0] for p in town(r.state).get('party', [])]
    r.tap('portrait-1', r.target(lambda t: t['tokens'] == ['1']),
          check=lambda s: sheet(s).get('member') == names[0] and r_keys(s) == ['1', '2'])
    # 資料頁換人：情境鍵標隊員名字，點第二位。
    r.tap('sheet-switch-2', r.key(tokens='2'), check=lambda s: sheet(s).get('member') == names[1])
    # 物品頁：點物品格進動作層，選「給」，再用情境鍵點要給誰。
    r.icon('sheet-items', SPRITE_SHEET_ITEMS, check=lambda s: sheet(s).get('page') == 'items')
    before = carried(r.state)
    r.icon('item-use', SPRITE_ITEM_USE, check=lambda s: town(s).get('item_acting') is True)
    r.icon('item-give', SPRITE_ITEM_GIVE, check=lambda s: r_keys(s) == ['1', '2'] and town(s).get('item_note'))
    r.tap('give-to-1', r.key(tokens='1'), check=lambda s: True)
    for i in range(4):
        if carried(r.state) != before:
            break
        if SPRITE_YES in (town(r.state).get('icons') or []):
            r.icon('give-yes-%d' % i, SPRITE_YES, check=lambda s: True)
        else:
            r.tap('give-confirm-%d' % i, r.target(0), check=lambda s: True)
    after = carried(r.state)
    if not (after[0] == before[0] + 1 and after[1] == before[1] - 1):
        raise Failed('給東西之後件數不對：%r → %r' % (before, after))
    return dict(party=names, carried_before=before, carried_after=after)


def sheet(s):
    return town(s).get('outside_sheet') or {}


def carried(s):
    return [int(re.search(r'carried=(\d+)', p).group(1)) for p in town(s).get('party', [])]


CMD_YES, CMD_CAST, CMD_DROP, CMD_PICKUP, CMD_MOVE, CMD_REST = 0x07, 0x0D, 0x15, 0x26, 0x27, 0x05
MOVE_WALK, FLEE_BAR = 0x3C, 0x30
STAGE_ENCOUNTER, STAGE_FIELD, STAGE_FLEE = 1, 2, 3
(PROMPT_COMMAND, PROMPT_TARGET, PROMPT_MOVE, PROMPT_SPELL, PROMPT_AFFECT, PROMPT_NEXT,
 PROMPT_FLEE, PROMPT_EXEC, PROMPT_PICKUP, PROMPT_AREA) = 0, 1, 4, 6, 7, 8, 9, 10, 11, 12


def battle(s):
    return s.get('battle') or {}


def bstate(s):
    return (s.get('touch') or {}).get('battle') or {}


def scenario_battle(r):
    """戰鬥的「要逃跑嗎」「要撿嗎」與法術選部位（第 3 節）。夾具放在任務 0 西邊一格，
    法術改成效果 6。規劃照 issue-34-40 battle-reading 的 cast-fast.py：第 1 回合放下武器、
    隊友走到身旁；第 2 回合施法，執行段問部位；第 3 回合撿，問要不要撿；第 4 回合逃走。"""
    bootstrap(r)
    w = r.state.get('world') or {}
    start = (w.get('x'), w.get('y'))
    marker_y = 0x62 + w.get('sub_y', 0) * 2
    r.tap('walk-east', r.canvas((0x190 + 100) * 3 // 2, marker_y * 3),
          check=lambda s: (s.get('world') or {}).get('quest_prompt') or battle(s))
    if not battle(r.state):
        r.tap('quest-prompt', r.canvas(480, 300), check=lambda s: battle(s).get('stage') == STAGE_ENCOUNTER)
    r.tap('encounter', r.canvas(480, 300),
          check=lambda s: battle(s).get('stage') == STAGE_FIELD and battle(s).get('prompt') == PROMPT_COMMAND)
    seen = {}

    def plan(rnd, moves):
        """把這一回合每一名的規劃做完，停在「Begin next round?」。moves[名次] 是那一名要做的事。"""
        for _ in range(4):
            if battle(r.state).get('prompt') == PROMPT_NEXT:
                return
            who = bstate(r.state).get('cursor')
            moves.get(who, rest)(rnd, who)
            r.bar('r%d-yes-%d' % (rnd, who), CMD_YES, check=lambda s: True)
        raise Failed('第 %d 回合規劃沒有走到 Begin next round' % rnd)

    def rest(rnd, who):
        r.bar('r%d-rest-%d' % (rnd, who), CMD_REST, check=lambda s: battle(s).get('prompt') == PROMPT_COMMAND)

    def drop(rnd, who):
        r.bar('r%d-drop' % rnd, CMD_DROP, check=lambda s: battle(s).get('prompt') == PROMPT_COMMAND)

    def step_beside(rnd, who):
        r.bar('r%d-move' % rnd, CMD_MOVE, check=lambda s: battle(s).get('prompt') == PROMPT_TARGET)
        r.tap('r%d-move-cell' % rnd, r.target(lambda t: t['tokens'] == ['CELL:4,3']),
              check=lambda s: bstate(s).get('cell') == [4, 3])
        r.bar('r%d-move-ok' % rnd, CMD_YES, check=lambda s: battle(s).get('prompt') == PROMPT_MOVE)
        r.bar('r%d-walk' % rnd, MOVE_WALK, check=lambda s: battle(s).get('prompt') == PROMPT_COMMAND)

    def cast(rnd, who):
        r.bar('r%d-cast' % rnd, CMD_CAST, check=lambda s: battle(s).get('prompt') == PROMPT_SPELL)
        r.choose('r%d-spell' % rnd, 0, check=lambda s: battle(s).get('prompt') == PROMPT_AFFECT)
        r.choose('r%d-positive' % rnd, 0, check=lambda s: battle(s).get('prompt') == PROMPT_TARGET)
        r.tap('r%d-cast-cell' % rnd, r.target(lambda t: t['tokens'] == ['CELL:4,5']),
              check=lambda s: bstate(s).get('cell') == [4, 5])
        r.bar('r%d-cast-ok' % rnd, CMD_YES, check=lambda s: battle(s).get('prompt') == PROMPT_COMMAND)

    def pick_up(rnd, who):
        r.bar('r%d-pickup' % rnd, CMD_PICKUP, check=lambda s: battle(s).get('prompt') == PROMPT_COMMAND)

    def execute(rnd, answers):
        """執行段：一句一點；停在問句時點情境鍵。answers[prompt] 是要點的 token。"""
        for i in range(80):
            b = battle(r.state)
            if b.get('stage') not in (STAGE_FIELD, STAGE_FLEE) or (b.get('prompt') == PROMPT_COMMAND and i > 0):
                return
            p = b.get('prompt')
            if p in answers:
                want = {PROMPT_FLEE: ['Y', 'N'], PROMPT_PICKUP: ['Y', 'N'],
                        PROMPT_AREA: ['1', '2', '3', '4', '5', '6']}[p]
                if r_keys(r.state) != want:
                    raise Failed('第 %d 回合 prompt %d 的情境鍵是 %r' % (rnd, p, r_keys(r.state)))
                tok = answers.pop(p)
                seen[p] = dict(round=rnd, keys=want, key_text=r.touch().get('key_text'), answer=tok)
                r.tap('r%d-answer-%d-%s' % (rnd, p, tok), r.key(tokens=tok),
                      check=lambda s, p=p: battle(s).get('prompt') != p)
                continue
            if p in (PROMPT_FLEE, PROMPT_PICKUP, PROMPT_AREA):
                raise Failed('第 %d 回合意外停在 prompt %d' % (rnd, p))
            if p == 0 and i == 0:
                return
            r.tap('r%d-exec-%d' % (rnd, i), r.canvas(480, 300), check=lambda s: True)
        raise Failed('第 %d 回合 80 句內沒有走完執行段' % rnd)

    # 第 1 回合：放下武器，隊友走到身旁。「Begin next round?」點逃走格答「否」，
    # 依原版跳回這一回合重新規劃（state.go 的 StageFlee 分支，RE-143），再規劃一次。
    plan(1, {0: drop, 1: step_beside})
    r.bar('r1-flee', FLEE_BAR, check=lambda s: battle(s).get('prompt') == PROMPT_FLEE)
    if r_keys(r.state) != ['Y', 'N']:
        raise Failed('逃走問句的情境鍵是 %r' % r_keys(r.state))
    seen['flee_no'] = dict(round=1, key_text=r.touch().get('key_text'))
    r.tap('r1-flee-no', r.key(tokens='N'), check=lambda s: battle(s).get('prompt') == PROMPT_COMMAND)
    plan(1, {0: drop, 1: step_beside})
    r.bar('r1-begin', CMD_YES, check=lambda s: battle(s).get('prompt') != PROMPT_NEXT)
    execute(1, {})
    # 第 2 回合：施法，執行段問部位，點「1」。
    plan(2, {0: cast})
    r.bar('r2-begin', CMD_YES, check=lambda s: battle(s).get('prompt') != PROMPT_NEXT)
    execute(2, {PROMPT_AREA: '1'})
    if PROMPT_AREA not in seen:
        raise Failed('第 2 回合沒有問部位')
    # 第 3 回合：撿腳下的武器，執行段問要不要撿，點「否」。
    plan(3, {0: pick_up})
    r.bar('r3-begin', CMD_YES, check=lambda s: battle(s).get('prompt') != PROMPT_NEXT)
    execute(3, {PROMPT_PICKUP: 'N'})
    if PROMPT_PICKUP not in seen:
        raise Failed('第 3 回合沒有問要不要撿')
    # 第 4 回合：逃走格答「是」。從逃走格逃走每一名各擲一次（BarFleeChance），
    # 這裡只核對問句收起、結果照固定 seed 記下。
    plan(4, {})
    r.bar('r4-flee', FLEE_BAR, check=lambda s: battle(s).get('prompt') == PROMPT_FLEE)
    seen['flee_yes'] = dict(round=4, key_text=r.touch().get('key_text'))
    r.tap('r4-flee-yes', r.key(tokens='Y'), check=lambda s: not battle(s) or battle(s).get('prompt') != PROMPT_FLEE)
    for i in range(40):
        b = battle(r.state)
        if not b or b.get('prompt') == PROMPT_COMMAND or b.get('stage') not in (STAGE_FIELD, STAGE_FLEE):
            break
        r.tap('r4-after-%d' % i, r.canvas(480, 300), check=lambda s: True)
    b = battle(r.state)
    seen['flee_yes'].update(verdict=b.get('verdict'), stage=b.get('stage'), prompt=b.get('prompt'),
                            in_battle=bool(b), world=bool(r.state.get('world')))
    return dict(start=list(start), answers=seen)


def keys_by_touch(r, name, script):
    """把既有的鍵盤腳本逐段換成觸控：SPACE 長按；一串 > 或 < 接 RET 點圖示列那一格；
    一串 D 或 U 接 RET 點清單那一列（兩步確認）；單獨的 RET 點白框所在那一格，
    沒有就點畫面中央（等於左鍵）。"""
    toks, i, n = script.split(), 0, 0
    while i < len(toks):
        n += 1
        label = '%s-%02d' % (name, n)
        if toks[i] == 'SPACE':
            r.long_press(label + '-space', r.canvas(480, 300), check=lambda s: True)
            i += 1
            continue
        moves = []
        while toks[i] in ('>', '<', 'D', 'U'):
            moves.append(toks[i])
            i += 1
        if toks[i] != 'RET':
            raise Failed('%s：腳本第 %d 個 token %r 不是 RET' % (name, i, toks[i]))
        i += 1
        targets = r.touch().get('targets') or []
        if not moves:
            exact = [j for j, t in enumerate(targets) if t['tokens'] == ['RET']]
            point = r.target(exact[0]) if exact else r.canvas(480, 300)
            r.tap(label + '-ret', point, check=lambda s: True)
        elif set(moves) <= {'>', '<'}:
            at = (town(r.state).get('selected') or 0) + moves.count('>') - moves.count('<')
            if town(r.state).get('selected') != at:
                r.tap(label + '-icon-select', r.target(at), check=lambda s: town(s).get('selected') == at)
            r.tap(label + '-icon', r.target(at), check=lambda s: True)
        else:
            want = moves + ['RET']
            found = [j for j, t in enumerate(targets) if [x for x in t['tokens'] if x not in '<>'] == want]
            if not found:
                raise Failed('%s：找不到送 %r 的清單列：%s' % (name, want, json.dumps(targets)[:600]))
            r.choose(label + '-row', found[0], check=lambda s: True)


def scenario_spell(r):
    """法術名稱的遊戲內鍵盤（第 3 節）。夾具是 issue-34-40 spell-editor-columns 的
    door-load.json，進城鎮法術所的按鍵同 tools/capture_readme_screenshots.py，逐段換成觸控。"""
    bootstrap(r)
    r.tap('walk-left', r.canvas((0x180 - 120) * 3 // 2, 0x62 * 3), check=lambda s: town(s).get('at_door'))
    keys_by_touch(r, 'to-editor', 'RET SPACE > > > > RET RET SPACE RET RET RET > > > > RET D RET RET')
    edit = lambda s: town(s).get('spell_edit') or {}
    if edit(r.state).get('cursor') != 0:
        raise Failed('沒有停在法術編輯器的名稱欄：%r' % edit(r.state))
    before = edit(r.state).get('name')
    icons = len(town(r.state).get('icons') or [])
    r.tap('name-field', r.target(icons), check=lambda s: 'typing' in s['touch'])
    if r.touch().get('typing_max') != 12:
        raise Failed('法術名稱上限不是 12：%r' % r.touch().get('typing_max'))
    for n in range(14):
        if not r.touch().get('typing'):
            break
        r.tap('name-bs-%d' % n, r.board('BS'), check=lambda s: True)
    for ch in 'NOVA':
        r.tap('name-' + ch, r.board(ch), check=lambda s, ch=ch: s['touch'].get('typing', '').upper().endswith(ch))
    r.tap('name-ok', r.board('RET'), check=lambda s: 'typing' not in s['touch'] and edit(s).get('name', '').lower() == 'nova')
    return dict(name_before=before, name_after=edit(r.state).get('name'))


def scenario_arena(r):
    """競技場押注金額：數字情境鍵、退格與確定（第 3 節）。夾具放在競技場那一格 (55,13)。
    點按順序同 tools/verify_arena_mouse_gui.py 第 3 段，只走到押誰會贏為止，不開打。"""
    bootstrap(r)
    icons = lambda *want: (lambda s: town(s).get('icons') == list(want))
    r.tap('arena-enter', r.target(0), check=icons(SPRITE_YES, SPRITE_UTURN))
    r.tap('arena-fighter', r.target(rows(r)[0]), check=icons(SPRITE_YES, SPRITE_NO))
    r.icon('arena-confirm-yes', SPRITE_YES, check=icons(SPRITE_SPACEBAR))
    r.tap('arena-tunnel', r.target(0), check=icons(SPRITE_YES, SPRITE_NO))
    r.icon('arena-bet-yes', SPRITE_YES, check=icons(SPRITE_YES, SPRITE_UTURN))
    second = rows(r)[1]
    r.choose('arena-bet-who', second, check=lambda s: s['touch'].get('bet') == '')
    digits = ['1', '2', '3', '4', '5', '6', '7', '8', '9', '0', 'BS', 'RET']
    if r_keys(r.state) != digits:
        raise Failed('押注金額的情境鍵不對：%r' % r_keys(r.state))
    bet = lambda v: (lambda s: s['touch'].get('bet') == v)
    r.tap('bet-5', r.key(tokens='5'), check=bet('5'))
    r.tap('bet-0', r.key(tokens='0'), check=bet('50'))
    r.tap('bet-9-ignored', r.key(tokens='9'), check=bet('50'))
    r.tap('bet-bs', r.key(tokens='BS'), check=bet('5'))
    r.tap('bet-ok', r.key(tokens='RET'), check=lambda s: 'bet' not in s['touch'] and
          town(s).get('icons') == [SPRITE_YES, SPRITE_NO])
    return dict(bet='5', icons_after=town(r.state).get('icons'))


SCENARIOS = {'book': scenario_book, 'town': scenario_town, 'arena': scenario_arena,
             'battle': scenario_battle, 'spell': scenario_spell}


def fixture_town(doc):
    doc['location'] = dict(kind='town', town=1, entry_point=0, x=53, y=52)
    return ['location 改為城 1 布瑞特堡壘訓練所門邊 (53,52)，同 docs/verification/player-path/town-train.json']


def fixture_arena(doc):
    """同 tools/verify_arena_mouse_gui.py 的 build_fixture。"""
    assert doc.get('schema') == 'kol-save-v3' and len(doc['party']) >= 2, '需要兩人以上的 v3 存檔'
    doc['world'] = dict(doc['world'], x=55, y=13, sub_x=4, sub_y=4)
    changes = ['world 改為競技場那一格 (55,13)，次格 (4,4)']
    melee = lambda slot: doc['characters'][slot]['in_hand']['name'] in [
        w['name'] for w in doc['characters'][slot]['sheet']['weapons']]
    if not melee(doc['party'][0]) and melee(doc['party'][1]):
        doc['party'][:2] = doc['party'][1::-1]
        changes.append('隊伍前兩名對調，由手持近戰武器的一名上場')
    assert melee(doc['party'][0]), '前兩名都沒有手持近戰武器'
    for n, slot in enumerate(doc['party'][:2]):
        c = doc['characters'][slot]
        changes.append(f"隊員 {n}（{c['name']}）帳面位階 {c['sheet']['rank']} 改為 0")
        c['sheet']['rank'] = 0
        c['wounds'] = 0
        if n == 1:
            assert c['gold'] >= 5, '押注那一名要有 5 枚金幣'
    return changes


def fixture_battle(doc):
    """issue-34-40 battle-reading 的 spell-cast.json：任務 0 西邊一格，兩人隊伍，
    第一名會施 Pearl Might。效果改成 6（部位），執行段才會問部位。"""
    assert doc.get('schema') == 'kol-save-v3' and len(doc['party']) >= 2, '需要兩人以上的 v3 存檔'
    c = doc['characters'][doc['party'][0]]
    sp = c['spells'][0]
    assert sp['power_code'] & 0x80 == 0, '要選目標格的法術不問部位'
    changes = [f"隊員 0（{c['name']}）的法術 {sp['name']} 效果 {sp['effect']} 改為 6（部位）"]
    sp['effect'] = 6
    return changes


def fixture_spell(doc):
    """issue-34-40 spell-editor-columns 的 door-load.json：城 1 法術所門邊，不改動。"""
    assert doc.get('schema') == 'kol-save-v3' and doc['location']['kind'] == 'town'
    return []


FIXTURES = {'town': fixture_town, 'arena': fixture_arena, 'battle': fixture_battle, 'spell': fixture_spell}


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument('backend', choices=['desktop', 'android'])
    p.add_argument('--out', type=Path, required=True)
    p.add_argument('--scenario', choices=sorted(SCENARIOS), required=True)
    p.add_argument('--fixture', type=Path)
    p.add_argument('--base', type=Path, help='夾具的來源存檔（v3）；情境依 FIXTURES 改出夾具')
    p.add_argument('--round', type=Path)
    p.add_argument('--bin', type=Path)
    p.add_argument('--root', type=Path, default=Path('/src'))
    p.add_argument('--size', default='1371x617@1.5')
    p.add_argument('--lang', default='zh-Hant')
    p.add_argument('--display', default=':95')
    p.add_argument('--apk-dir', type=Path)
    a = p.parse_args()
    assert Path('/.dockerenv').exists(), '只在容器內執行'
    out = a.out.resolve()
    assert not out.exists(), '輸出目錄必須是新的'
    out.mkdir(parents=True)
    backend = (Desktop if a.backend == 'desktop' else Android)(a, out)
    r = Run(backend, out)
    receipt = dict(schema='kol-touch-verify-v1', spec='docs/spec/047-android-touch.md 第 3 節',
                   backend=a.backend, scenario=a.scenario, seed=1, tool_sha256=sha(__file__),
                   started=time.strftime('%Y-%m-%dT%H:%M:%S%z'))
    for name in ('fixture', 'round'):
        path = getattr(a, name)
        if path is not None:
            receipt[name] = dict(file=path.name, sha256=sha(path))
    status = 'FAIL'
    if a.base is not None and a.scenario in FIXTURES:
        raw = a.base.read_bytes()
        doc = json.loads(raw)
        changes = FIXTURES[a.scenario](doc)
        a.fixture = out / (a.scenario + '-fixture.json')
        a.fixture.write_text(json.dumps(doc, ensure_ascii=False, indent=1) + '\n')
        receipt['fixture'] = dict(base=a.base.name, base_sha256=hashlib.sha256(raw).hexdigest(),
                                  file=a.fixture.name, sha256=sha(a.fixture), changes=changes,
                                  evidence='SPEC-040 受控場景輸入，不是正常玩家路徑取得資格')
    try:
        backend.install_save(a.fixture, a.round)
        receipt['argv'] = backend.launch()
        receipt['device'] = backend.info()
        r.ready()
        receipt['ready_seconds'] = r.ready_seconds
        receipt['result'] = SCENARIOS[a.scenario](r)
        status = 'PASS'
    except Failed as e:
        receipt['error'] = str(e)
        print('FAIL', e, flush=True)
    finally:
        receipt['status'], receipt['steps'] = status, r.steps
        receipt['finished'] = time.strftime('%Y-%m-%dT%H:%M:%S%z')
        backend.close()
        (out / 'receipt.json').write_text(json.dumps(receipt, ensure_ascii=False, indent=1) + '\n')
    print(status, out, flush=True)
    raise SystemExit(0 if status == 'PASS' else 1)


if __name__ == '__main__':
    main()
