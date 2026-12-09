#!/usr/bin/env python3
"""Docker限定：V2.0 推廣片的雙語真窗錄影。

沿用首頁截圖工具（capture_readme_screenshots.py）的夾具與重播路徑，以正式執行檔的
X11 視窗操作，每個章節依當下工具列高度單獨用 x11grab 錄成一段。狀態快照會打開說明
面板，所以錄影期間不取快照：戰鬥回合先不錄影試走一趟記下按鍵，再從相同夾具與種子
重播並錄影，結束後比對兩趟的戰鬥狀態。

  python3 tools/record_v2_promo.py --binary /work/kol --fixtures <issue-34-40 夾具目錄> \
    --forge <smith-max.json> --language zh-Hant --output /work/promo-zh-Hant
"""
import argparse
import ctypes
import json
import os
from pathlib import Path
import re
import signal
import subprocess
import time

from capture_readme_screenshots import DISPLAY, ROOT, Gallery, read, sha, write

FPS = 25
LANGUAGES = {'zh-Hant': 0, 'en': 1}
# 工具列下拉選單：按鈕左緣與選項列，座標見 tools/verify_live_controls.py 的 choices。
MENU_X = {'language': 96, 'font': 218, 'size': 306}
SIZES = [80, 90, 100, 110, 125, 150]


def option_y(index):
    return 67 + 42 * index


class Recorder(Gallery):
    def __init__(self, binary, fixtures, output, temp, language):
        super().__init__(binary, fixtures, output, temp)
        self.language = language
        self.chapters = []
        self.recording = None
        self.tokens = None

    def wait(self, predicate, seconds=16):
        # 共用主機高負載時，軟體繪圖的 HD 畫面回應可超過 Gallery 預設的 16 秒。
        return super().wait(predicate, max(seconds, 60))

    def play(self, tokens):
        super().play(tokens)
        if self.tokens is not None:
            now = time.monotonic()
            self.tokens.extend((token, now) for token in tokens.split())

    def header(self):
        bars = re.findall(r'^toolbar-frame .* header=(\d+)$', self.log.read_text(), re.MULTILINE)
        return int(bars[-1])

    def begin(self, name, controlled):
        assert self.recording is None
        self.xdo('mousemove', '--window', self.window, 958, 2)
        height = 600 + self.header()
        geometry = f'WIDTH=960\nHEIGHT={height}'
        if geometry not in self.xdo('getwindowgeometry', '--shell', self.window):
            self.xdo('windowsize', self.window, 960, height)
            self.wait(lambda: geometry in self.xdo('getwindowgeometry', '--shell', self.window))
        time.sleep(.7)
        path = self.output / f'{name}.mp4'
        log = (self.output / f'{name}-ffmpeg.log').open('w')
        self.recording = subprocess.Popen(
            ['ffmpeg', '-y', '-nostdin', '-v', 'error', '-f', 'x11grab', '-draw_mouse', '0',
             '-framerate', str(FPS), '-video_size', f'960x{height}', '-i', DISPLAY + '+0,0',
             '-c:v', 'libx264', '-preset', 'veryfast', '-crf', '14', '-pix_fmt', 'yuv420p', str(path)],
            env=self.env, stdout=subprocess.DEVNULL, stderr=log)
        self.recording_log = log
        time.sleep(1.0)
        self.current = dict(name=name, file=path.name, height=height, run=self.run,
                            controlled=controlled, first_action=len(self.actions))

    def end(self, hold=1.6):
        time.sleep(hold)
        self.recording.send_signal(signal.SIGINT)
        code = self.recording.wait(timeout=30)
        self.recording_log.close()
        self.recording = None
        path = self.output / self.current['file']
        assert code in (0, 255) and path.stat().st_size > 0, (self.current, code)
        probe = json.loads(subprocess.check_output(
            ['ffprobe', '-v', 'error', '-show_format', '-show_streams', '-of', 'json', str(path)]))
        video = probe['streams'][0]
        assert (video['width'], video['height']) == (960, self.current['height']), video
        first = self.current.pop('first_action')
        self.current.update(seconds=float(probe['format']['duration']), sha256=sha(path),
                            actions=self.actions[first:])
        self.chapters.append(self.current)
        print('CHAPTER', self.current['name'], round(self.current['seconds'], 2), flush=True)

    def pause(self, seconds):
        time.sleep(seconds)

    def game_click(self, x, y):
        """遊戲區內的點擊；Gallery.click 只等工具列回條。"""
        self.xdo('mousemove', '--window', self.window, x, y)
        offset = self.log.stat().st_size
        self.xdo('mousedown', 1)
        try:
            self.wait(lambda: b'token=[RET]' in self.log.read_bytes()[offset:])
        finally:
            self.xdo('mouseup', 1)
        self.actions.append([x, y])
        self.xdo('mousemove', '--window', self.window, 958, 2)

    def choose(self, menu, index):
        self.toolbar({'language': 'F2', 'font': 'F3', 'size': 'F4'}[menu])
        self.pause(.9)
        self.click(MENU_X[menu], option_y(index))

    def graphics(self):
        offset = self.log.stat().st_size
        self.event('F11', b'display action=')
        self.wait(lambda: b'toolbar-input-ready' in self.log.read_bytes()[offset:], 40)
        self.wait(lambda: b'toolbar-frame ' in self.log.read_bytes()[offset:], 40)

    def quit(self):
        self.xdo('keydown', '--window', self.window, 'ctrl')
        self.xdo('keydown', '--window', self.window, 'q')
        try:
            assert self.game.wait(timeout=20) == 0
        finally:
            self.xdo('keyup', 'q', 'ctrl')

    def launch(self, name, mode, fixture, save, capture, *extra):
        """與 Gallery.live 相同，但可省略 -load，並沿用指定的保存位置做冷重載。"""
        self.run, self.actions = f'{name}-{mode}-{self.language}', []
        self.log = self.temp / (self.run + '.log')
        self.text = self.temp / (self.run + '.jsonl')
        args = ['-scale', '1', '-graphics', mode, '-lang', self.language, '-seed', '1', '-music', 'off']
        if fixture is not None:
            args += ['-load', str(fixture)]
        args += ['-save', str(save), '-log-input', '-text-log', str(self.text), *map(str, extra)]
        self.config = self.temp / (name + '-config')
        env = dict(self.env, XDG_CONFIG_HOME=str(self.config))
        # 前一個程序結束後，Xvfb 可能還沒銷毀它的同名視窗；先等它消失，避免按鍵送進舊視窗。
        until = time.monotonic() + 15
        while subprocess.run(['xdotool', 'search', '--name', '武士傳說'], env=self.env,
                             capture_output=True).returncode == 0:
            assert time.monotonic() < until, '前一個遊戲視窗未關閉'
            time.sleep(.1)
        with self.log.open('w') as stream:
            self.game = subprocess.Popen([str(self.binary), *args], cwd=ROOT, env=env,
                                         stdout=stream, stderr=subprocess.STDOUT)
            try:
                self.wait(self.window_ready, 40)
                self.xdo('windowmove', self.window, 0, 0)
                self.xdo('windowfocus', self.window)
                self.wait(lambda: self.text.exists() and self.text.stat().st_size > 0, 40)
                self.toolbar('F1')
                self.toolbar('Escape')
                self.xdo('windowsize', self.window, 960, 648)
                self.runs[self.run] = dict(mode=mode, language=self.language, method='Linux X11 window',
                                           command=args, fixture_sha256=sha(fixture) if fixture else None)
                capture()
            except BaseException:
                print('LAUNCH-FAIL', self.run, 'window', getattr(self, 'window', None),
                      'exit', self.game.poll(), flush=True)
                raise
            finally:
                if self.recording is not None:
                    self.recording.send_signal(signal.SIGINT)
                    self.recording.wait(timeout=30)
                    self.recording = None
                if self.game.poll() is None:
                    self.game.terminate()
                    self.game.wait(timeout=10)


def battle_step(rec, state):
    """回合規劃一律選休息；其他提示依 verify_repeat.py 的處理方式。回傳是否已處理。"""
    prompt = state['prompt']
    if prompt == 0:
        bar = state['bar']
        shift = (bar.index(5) - state['selected']) % len(bar)
        rec.play(' '.join(['>'] * shift + ['RET']))
        rec.play('RET')
    elif prompt in (8, 10):
        rec.play('RET')
    elif prompt in (9, 11):
        rec.event('n', b'token=[N]')
        if rec.tokens is not None:
            rec.tokens.append(('N', time.monotonic()))
    else:
        raise AssertionError(state)


def set_assists(rec, record):
    rec.toolbar('F8')
    rec.wait(lambda: rec.header() > 48)
    if record:
        rec.begin('battle-assists', True)
        rec.pause(1.2)
    for x in (120, 350, 828, 828):
        rec.click(x, 112)
        rec.pause(1.0 if record else .2)
    path = rec.config / 'kol-remake-cht/toolbar.json'
    shown = read(path)
    assert shown['repeat_shot'] and shown['fast_battle'], shown
    assert shown['battle_marker_speed_percent'] == 200, shown
    if record:
        rec.end(1.4)
    # 未接敵快轉依按鍵間隔的遊戲時間自動推進；展示後關回，兩趟重播才會相同。
    rec.click(350, 112)
    prefs = read(path)
    assert prefs['repeat_shot'] and not prefs['fast_battle'], prefs
    rec.toolbar('Escape')
    return dict(shown=shown, kept=prefs)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--binary', type=Path, required=True)
    parser.add_argument('--fixtures', type=Path, required=True)
    parser.add_argument('--forge', type=Path, required=True)
    parser.add_argument('--language', choices=tuple(LANGUAGES), required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    assert Path('/.dockerenv').is_file() and not args.output.exists()
    args.output.mkdir()
    out = args.output.resolve()
    temp = out / 'scratch'
    temp.mkdir()
    lang = args.language
    other = 'en' if lang == 'zh-Hant' else 'zh-Hant'
    rec = Recorder(args.binary.resolve(), args.fixtures.resolve(), out, temp, lang)
    facts = {}

    # 夾具與首頁截圖相同；鐵匠夾具只改展示用姓名與金冠。
    town = read(rec.fixtures / 'spell-editor-columns/door-load.json')
    town['location'].update(x=49, y=42)
    town['characters'][13]['name'] = 'Aldric'
    town['party'] = [13, 12, 7, 8, 9, 10]
    inn = out / 'fixture-inn.json'
    write(inn, town)
    combat = read(rec.fixtures / 'battle-reading-20261203/spell-cast.json')
    for index in (7, 13):
        combat['characters'][index]['name'] = town['characters'][index]['name']
    battle = out / 'fixture-battle.json'
    write(battle, combat)
    quest = rec.fixtures / 'battle-reading-20261203/sites.json'
    smith = read(args.forge)
    member = smith['party'][0]
    smith['characters'][member].update(name='Aldric', gold=20000)
    forge = out / 'fixture-forge.json'
    write(forge, smith)
    fixtures = dict(
        sources={str(p.resolve().relative_to(ROOT)): sha(p) for p in (
            rec.fixtures / 'spell-editor-columns/door-load.json',
            rec.fixtures / 'battle-reading-20261203/spell-cast.json', quest, args.forge)},
        prepared={p.name: sha(p) for p in (inn, battle, forge)},
        changes=['旅店：與首頁截圖相同，城鎮落點 49,42、13 號改名 Aldric、六人隊伍',
                 '戰鬥：與首頁截圖相同，7 與 13 號沿用旅店姓名',
                 '鐵匠：極限測試夾具的 16 字姓名與 16777215 金冠改為 Aldric 與 20000，材料不變'])

    xvfb = subprocess.Popen(['Xvfb', DISPLAY, '-screen', '0', '2100x1450x24', '-nolisten', 'tcp'])
    try:
        for _ in range(60):
            if subprocess.run(['xdpyinfo'], env=rec.env, capture_output=True).returncode == 0:
                break
            time.sleep(.1)
        else:
            raise RuntimeError('Xvfb did not start')
        x11 = ctypes.CDLL('libX11.so.6')
        x11.XOpenDisplay.restype = ctypes.c_void_p
        for fn in ('XAutoRepeatOff', 'XFlush'):
            getattr(x11, fn).argtypes = [ctypes.c_void_p]
        display = x11.XOpenDisplay(DISPLAY.encode())
        assert display
        x11.XAutoRepeatOff(display)
        x11.XFlush(display)

        def town_and_inn():
            rec.begin('town-inn', True)
            rec.pause(1.8)
            rec.play('R')
            rec.pause(1.2)
            rec.play('RET')
            rec.pause(1.0)
            rec.play('SPACE')
            rec.pause(2.8)
            rec.end()

            rec.begin('language', True)
            rec.pause(1.2)
            rec.choose('language', LANGUAGES[other])
            rec.pause(3.2)
            rec.choose('language', LANGUAGES[lang])
            rec.pause(2.0)
            rec.end()

            rec.begin('font-size', True)
            rec.pause(1.0)
            rec.choose('font', 1 if lang == 'zh-Hant' else 3)
            rec.pause(2.2)
            rec.choose('size', SIZES.index(125))
            rec.pause(2.6)
            rec.choose('size', SIZES.index(100))
            rec.pause(.6)
            rec.choose('font', 0)
            rec.pause(1.4)
            rec.end()

            rec.begin('graphics', True)
            rec.pause(1.4)
            rec.graphics()
            rec.pause(2.6)
            rec.graphics()
            rec.pause(2.0)
            rec.end()

        rec.launch('inn', 'hd', inn, temp / 'inn-save.json', town_and_inn)

        def smithy():
            rec.begin('forge', True)
            rec.pause(1.4)
            for token in ('L', 'RET', 'SPACE', '<', 'RET'):
                rec.play(token)
                rec.pause(.5)
            rec.pause(1.2)
            rec.game_click(105, 320)
            rec.pause(1.6)
            rec.game_click(105, 350)
            rec.pause(2.4)
            rec.play('RET')
            rec.pause(2.2)
            rec.play('SPACE')
            rec.pause(1.0)
            rec.end()
            state = rec.snapshot()
            facts['forge'] = dict(gold=state.get('gold'), backpack=state.get('backpacks', [[]])[0][:4])

        rec.launch('forge', 'hd', forge, temp / 'forge-save.json', smithy, '-ambush-rolls', '100,100,100,100')

        # 戰鬥第一趟：不錄影，用快照記下兩回合的按鍵與狀態。
        planned = {}

        def plan():
            rec.play('R RET RET')
            planned['prefs'] = set_assists(rec, False)
            rec.tokens = []
            for _ in range(120):
                state = rec.snapshot()['battle']
                # 回合存檔只接受回合第一位存活隊員下令前；第 2 回合第一次出現下令提示即停。
                if state['round'] == 2 and state['prompt'] == 0:
                    break
                battle_step(rec, state)
            else:
                raise AssertionError('一回合後未回到規劃開頭')
            planned['tokens'], rec.tokens = rec.tokens, None
            planned['state'] = state

        rec.launch('battle-plan', 'hd', battle, temp / 'battle-plan-save.json', plan, '-quest-sites', quest)
        facts['battle_tokens'] = [token for token, _ in planned['tokens']]

        # 戰鬥第二趟：相同夾具與種子重播並錄影；回合開頭按 F5 保存後離開。
        save = temp / 'battle-save.json'
        slot = Path(str(save) + '.battle.json')  # 回合存檔寫在 -save 路徑加 .battle.json

        def fight():
            rec.begin('quest-encounter', True)
            rec.pause(1.6)
            rec.play('R')
            rec.pause(2.4)
            rec.play('RET')
            rec.pause(2.6)
            rec.play('RET')
            rec.pause(1.6)
            rec.end()
            set_assists(rec, True)
            rec.begin('battle-round', True)
            rec.pause(1.0)
            # 每步至少等到試走趟的間隔，動畫與訊息在兩趟都已走完才送下一鍵。
            previous = None
            for token, stamp in planned['tokens']:
                gap = .8 if previous is None else stamp - previous
                previous = stamp
                rec.pause(max(.45, gap))
                if token == 'N':
                    rec.event('n', b'token=[N]')
                else:
                    rec.play(token)
            rec.pause(1.0)
            rec.end()
            state = rec.snapshot()['battle']
            assert state == planned['state'], (state, planned['state'])
            rec.begin('battle-save', True)
            rec.pause(1.2)
            offset = rec.log.stat().st_size
            rec.toolbar('F5')
            rec.wait(lambda: b'display action=round-save' in rec.log.read_bytes()[offset:])
            rec.pause(2.6)
            rec.end(0.2)
            rec.event('Return', b'token=ack')
            assert slot.exists(), '回合存檔未寫入'
            facts['round_save'] = dict(file=slot.name, sha256=sha(slot), state=state)
            rec.quit()

        rec.launch('battle', 'hd', battle, save, fight, '-quest-sites', quest)

        def resume():
            rec.begin('battle-resume', True)
            rec.pause(3.4)
            rec.end()
            state = rec.snapshot()['battle']
            facts['resumed'] = state
            for field in ('round', 'prompt', 'cursor'):
                assert state[field] == facts['round_save']['state'][field], (field, state)

        rec.launch('resume', 'hd', None, save, resume, '-quest-sites', quest)
    finally:
        xvfb.terminate()
        xvfb.wait(timeout=10)

    write(out / 'chapters.json', rec.chapters)
    write(out / 'receipt.json', dict(
        status='PASS', schema='kol-v2-promo-recording/1', language=lang, seed=1,
        binary_sha256=sha(rec.binary), recorder_sha256=sha(Path(__file__)),
        gallery_sha256=sha(ROOT / 'tools/capture_readme_screenshots.py'),
        fixtures=fixtures, runs=rec.runs, chapters=rec.chapters, facts=facts,
        capture='正式互動程式 X11 視窗，x11grab 逐章錄製；受控夾具，沒有使用原版 oracle',
        replay_check='戰鬥錄影趟的狀態與不錄影試走趟相同；F5 保存後新程序不帶 -load 回到同一回合開頭',
        original_parity_claimed=False,
        rights='原作衍生遊戲畫面錄影，僅本機保存；原作權利未改變'))
    print('RECORDING PASS', lang, len(rec.chapters), flush=True)


if __name__ == '__main__':
    main()
