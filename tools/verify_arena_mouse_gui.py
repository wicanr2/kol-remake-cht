#!/usr/bin/env python3
"""Docker 限定：Linux 真窗只用左鍵走競技場各頁的 YES、NO、U-TURN（SPEC-047 第 0 期）。

受控場景依 SPEC-040：從既有存檔複製一份，把隊伍放到競技場那一格 (55,13)，
兩名隊員的帳面位階降到 0 讓他們夠格，上場那一名的七項屬性提高到 255，
好讓固定 seed 1 的那一場打得贏、走得到領料頁。來源存檔唯讀，不修改。

競技場與領料頁的每一步選擇都用左鍵：清單點列、圖示列第一下移白框、第二下確認
（RE-167）。只有三處用鍵盤，收據逐筆標明：
  - 押注金額的數字（金額欄只收鍵盤，觸控補法屬 SPEC-047 第 3 期）；
  - 那一場戰鬥的指令與確認（場景準備，不在本項範圍；目標格用左鍵點戰場）；
  - F1／Escape 取狀態快照（工具列功能，不送進遊戲）。

  python3 -I tools/verify_arena_mouse_gui.py --root /src --bin /work/kol \\
      --base /base/ega-party.json --out /work/zh-ega --lang zh-Hant --graphics ega
"""
import argparse
import copy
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
p.add_argument('--base', type=Path, required=True)
p.add_argument('--out', type=Path, required=True)
p.add_argument('--lang', default='zh-Hant')
p.add_argument('--graphics', default='ega')
p.add_argument('--display', default=':96')
p.add_argument('--base-origin', default='', help='來源存檔在主機上的位置，只寫進收據')
a = p.parse_args()
assert Path('/.dockerenv').exists(), '只在容器內執行'
assert not a.out.exists(), '輸出目錄必須是新的'
a.out.mkdir(parents=True)
assert a.out.stat().st_uid == os.getuid()
root, out, binary = a.root.resolve(), a.out.resolve(), a.bin.resolve()
(out / 'asound.conf').write_text('pcm.!default { type null }\n')
env = dict(os.environ, DISPLAY=a.display, HOME='/tmp', XDG_CONFIG_HOME=str(out / 'config'),
           ALSA_CONFIG_PATH=str(out / 'asound.conf'), LIBGL_ALWAYS_SOFTWARE='1')
sha = lambda path: hashlib.sha256(Path(path).read_bytes()).hexdigest()

# 版面常數取自 internal/town：CJKInn 的圖示列與對話框、CJKListRowStep、ServiceLayout。
# 中文與英文介面都放大 3 倍畫在 960×600 的文字畫布上。
CANVAS_W, CANVAS_H = 960, 600
ICON_X, ICON_Y, ICON_STEP, ICON_W, ICON_H = 96, 510, 96, 72, 66
LIST_X, LIST_Y, LIST_W, LIST_STEP = 315, 258, 585 - 32, 16
SERVICE_X, SERVICE_TEXT_Y, SERVICE_STEP, SERVICE_W = 20 * 3, 78, 10, 224 * 3
# 快照記的是畫面上的 KOLMPICS 圖號，也就是 internal/town 的 IconYes 等編號加 3。
YES, NO, UTURN, MIRROR, SPACEBAR = 10, 11, 18, 20, 4
DOOR_WORLD = 0  # 野外入口那一列的第 0 格是 DOOR，白框預設停在那裡。

proc = stream = logfile = window = None
actions, checks = [], []
fixture = out / 'arena-ready.json'


def build_fixture():
    raw = a.base.read_bytes()
    doc = json.loads(raw)
    assert doc.get('schema') == 'kol-save-v3' and len(doc['party']) >= 2, '需要兩人以上的 v3 存檔'
    before = copy.deepcopy(doc)
    doc['world'] = dict(doc['world'], x=55, y=13, sub_x=4, sub_y=4)
    changes = ['world 改為競技場那一格 (55,13)，次格 (4,4)']
    # 上場那一名要能近戰：手上的武器必須是資料頁武器列裡的一種。第一名不是就與第二名對調。
    melee = lambda slot: doc['characters'][slot]['in_hand']['name'] in [
        w['name'] for w in doc['characters'][slot]['sheet']['weapons']]
    if not melee(doc['party'][0]) and melee(doc['party'][1]):
        doc['party'][:2] = doc['party'][1::-1]
        changes.append('隊伍前兩名對調，由手持近戰武器的一名上場')
    assert melee(doc['party'][0]), '前兩名都沒有手持近戰武器'
    for n, slot in enumerate(doc['party'][:2]):
        c = doc['characters'][slot]
        earned = sum(w['offence_raw'] + w['defence_raw'] for w in c['sheet']['weapons']) // 200
        assert earned > 0, (c['name'], '實得位階 0，降帳面位階也不夠格')
        changes.append(f"隊員 {n}（{c['name']}）帳面位階 {c['sheet']['rank']} 改為 0，實得 {earned}")
        c['sheet']['rank'] = 0
        c['wounds'] = 0
        if n == 0:
            changes.append(f"隊員 0 七項屬性 {c['sheet']['stats']} 改為 255")
            c['sheet']['stats'] = [255] * 7
        else:
            assert c['gold'] >= 5, '押注那一名要有 5 枚金幣'
    fixture.write_text(json.dumps(doc, ensure_ascii=False, indent=1) + '\n')
    return dict(source=a.base_origin or a.base.name, source_sha256=hashlib.sha256(raw).hexdigest(),
                fixture_sha256=sha(fixture), changes=changes,
                evidence='SPEC-040 受控場景輸入，不是正常玩家路徑取得資格',
                party_before=[before['characters'][s]['name'] for s in before['party']],
                party_after=[doc['characters'][s]['name'] for s in doc['party']])


def xdo(*args):
    return subprocess.check_output(['xdotool', *map(str, args)], env=env,
                                   stderr=subprocess.DEVNULL).decode().strip()


def log_text():
    return logfile.read_text(errors='replace')


def wait(fn, seconds=60):
    end = time.monotonic() + seconds
    while time.monotonic() < end:
        if fn():
            return
        if proc is not None and proc.poll() is not None:
            raise RuntimeError('遊戲提早結束：\n' + log_text()[-4000:])
        time.sleep(.05)
    raise TimeoutError(str(logfile))


def geometry():
    raw = dict(line.split('=', 1) for line in xdo('getwindowgeometry', '--shell', window).splitlines())
    return int(raw['WIDTH']), int(raw['HEIGHT'])


def toolbar_key(k):
    """F 鍵與 Escape 是工具列功能：等這一次的事件與其後的繪製回條。"""
    offset = len(log_text())
    xdo('keydown', '--window', window, k)
    try:
        wait(lambda: re.search(r'display action=[^\n]*\n[\s\S]*?toolbar-frame ', log_text()[offset:]))
    finally:
        xdo('keyup', '--window', window, k)
    if k == 'Escape':
        wait(lambda: 'toolbar-input-ready' in log_text()[offset:])
    time.sleep(.2)


def game_key(k, why):
    before = log_text().count('input scene=')
    xdo('keydown', '--window', window, k)
    try:
        wait(lambda: log_text().count('input scene=') > before)
    finally:
        xdo('keyup', '--window', window, k)
    time.sleep(.25)
    actions.append(dict(key=k, why=why))


def last_input():
    lines = re.findall(r'^input scene=.*游標=\((-?\d+),(-?\d+)\).*token=\[(.*)\]$', log_text(), re.M)
    x, y, tokens = lines[-1]
    return (int(x), int(y)), tokens.split()


def click(step, cx, cy, expect):
    """在文字畫布座標 (cx, cy) 按一下左鍵，核對遊戲記下的游標與 token。"""
    width, height = geometry()
    scale = width / CANVAS_W
    header = height - round(CANVAS_H * scale)
    wx, wy = round(cx * scale), header + round(cy * scale)
    before = log_text().count('input scene=')
    xdo('mousemove', '--window', window, wx, wy)
    time.sleep(.1)
    xdo('mousedown', '--window', window, 1)
    try:
        wait(lambda: log_text().count('input scene=') > before)
    finally:
        xdo('mouseup', '--window', window, 1)
    time.sleep(.3)
    xdo('mousemove', '--window', window, width - 1, 0)
    cursor, tokens = last_input()
    assert tokens == expect, (step, '送出', tokens, '應為', expect)
    actions.append(dict(step=step, click_canvas=[cx, cy], click_window=[wx, wy],
                        logged_cursor=list(cursor), tokens=tokens))


def icon(step, i, expect):
    click(step, ICON_X + ICON_STEP * i + ICON_W // 2, ICON_Y + ICON_H // 2, expect)


def row(step, i, expect):
    click(step, LIST_X + 80, LIST_Y + LIST_STEP * i + LIST_STEP // 2, expect)


def service_row(step, i, lines, expect):
    y = (SERVICE_TEXT_Y + lines * SERVICE_STEP) * 3
    click(step, SERVICE_X + 40, y + SERVICE_STEP * 3 * i + SERVICE_STEP * 3 // 2, expect)


def observe():
    toolbar_key('F1')
    toolbar_key('Escape')
    rows = re.findall(r'^display-snapshot (.*)$', log_text(), re.M)
    assert rows and 'display-model-error' not in log_text()
    return json.loads(rows[-1])


def model():
    rows = re.findall(r'^display-model ([0-9a-f]+)$', log_text(), re.M)
    return rows[-1] if rows else None


def expect_page(name, icons, selected=0, shot_name=None, **extra):
    snap = observe()
    t = snap.get('town', {})
    assert t.get('icons') == icons and t.get('selected') == selected, (name, t.get('icons'), t.get('selected'))
    for k, v in extra.items():
        assert t.get(k) == v, (name, k, t.get(k), v)
    entry = dict(name=name, icons=icons, selected=selected)
    if shot_name:
        entry['screenshot'] = shot(shot_name)
    checks.append(entry)
    print('PASS', name, flush=True)
    return snap


def expect_world(name):
    snap = observe()
    t, w = snap.get('town', {}), snap.get('world', {})
    assert 'icons' not in t and (w.get('x'), w.get('y')) == (55, 13) and not snap.get('battle'), (name, snap)
    checks.append(dict(name=name, world=[55, 13]))
    print('PASS', name, flush=True)


def shot(name):
    path = out / (name + '.png')
    subprocess.run(['import', '-window', window, str(path)], env=env, check=True, timeout=20)
    return dict(file=path.name, sha256=sha(path))


def values():
    """隊伍的位階、金幣與背包，取自 F1 快照時一併印出的 display-party-values。"""
    observe()
    return json.loads(re.findall(r'^display-party-values (.*)$', log_text(), re.M)[-1])


# 戰場：9×9 視窗以行動者為中心 (4,4)，格寬 16（internal/battle 的 FieldView、TileSide、
# ViewCentre），中文版面放大 3 倍。名冊的座標第一個數對應列、第二個數對應欄。
FIELD_X, FIELD_Y, TILE, CENTRE = 152, 8, 16, 4
CMD_YES, CMD_WEAPON, CMD_MOVE = 0x07, 0x21, 0x27
ROSTER = re.compile(r'^\d+ (.+) (party|foe|watch) (\d+),(\d+) ')


def fight():
    """場景準備：打完那一場。相鄰就用武器攻擊，否則朝對手走一步；目標格用左鍵點戰場。"""
    def pick(icon_id, b):
        bar = b['bar']
        for _ in range((bar.index(icon_id) - b['selected']) % len(bar)):
            game_key('greater', '戰鬥：移動指令白框')
        game_key('Return', '戰鬥：執行指令')

    def positions(b):
        found = {}
        for line in b['roster']:
            m = ROSTER.match(line)
            if m:
                found.setdefault(m[2], (int(m[3]), int(m[4])))
        return found['party'], found['foe']

    # acted 是已經下過指令的那一輪：同一輪回到指令列就選 YES 結束規劃。
    messages, target, acted = [], None, None
    for _ in range(400):
        snap = observe()
        b = snap.get('battle')
        if b is None:
            return dict(messages=messages)
        if b.get('exec_text'):
            messages.append(b['exec_text'])
            if b['stage'] == 5:
                game_key('Return', '戰鬥：讀過結算')
                continue
        if b['stage'] == 1:
            game_key('Return', '戰鬥：讀過遭遇頁')
            continue
        if b['stage'] == 4:
            game_key('Escape', '戰鬥：離開戰利品')
            continue
        prompt = b['prompt']
        if prompt == 0:
            (fr, fc), (tr, tc) = positions(b)
            dr, dc = tr - fr, tc - fc
            if acted == b['round']:
                pick(CMD_YES, b)
            elif max(abs(dr), abs(dc)) <= 1:
                target = (CENTRE + dr, CENTRE + dc)
                pick(CMD_WEAPON, b)
            else:
                target = (CENTRE + (dr > 0) - (dr < 0), CENTRE + (dc > 0) - (dc < 0))
                pick(CMD_MOVE, b)
        elif prompt == 1:
            r, c = target
            click('battle-target', (FIELD_X + TILE * c + TILE // 2) * 3,
                  (FIELD_Y + TILE * r + TILE // 2) * 3, [f'CELL:{r},{c}'])
            game_key('Return', '戰鬥：確認目標格')
        elif prompt == 2:
            # 第 0 格是取消；第 3 格是攻擊選項 2，接著問攻擊部位（與英文競技場驗收相同）。
            for _ in range(3):
                game_key('greater', '戰鬥：選攻擊式')
            game_key('Return', '戰鬥：確認攻擊式')
        elif prompt in (4, 5):
            # 移動方式與防禦式：第 0 格是取消，選第 1 格（與英文競技場驗收相同）。
            game_key('greater', '戰鬥：選移動方式或防禦式')
            game_key('Return', '戰鬥：確認')
            acted = b['round']
        elif prompt == 13:
            if 0x41 in b['bar']:
                pick(0x41, b)
            else:
                game_key('Return', '戰鬥：確認攻擊部位')
            acted = b['round']
        elif prompt in (8, 10):
            game_key('Return', '戰鬥：下一輪／讀訊息')
        elif prompt in (9, 11):
            game_key('n', '戰鬥：不逃、不撿')
        else:
            raise AssertionError(('未處理的提示', b))
    raise AssertionError('固定 seed 1，400 步內沒有結束；不重擲或挑選結果')


fixture_info = build_fixture()
xlog = (out / 'xvfb.log').open('w')
xvfb = subprocess.Popen(['Xvfb', a.display, '-screen', '0', '1600x1000x24', '-nolisten', 'tcp'],
                        stdout=xlog, stderr=xlog)
try:
    for _ in range(100):
        if Path('/tmp/.X11-unix/X' + a.display.lstrip(':')).exists():
            break
        time.sleep(.05)
    logfile = out / 'game.log'
    stream = logfile.open('w')
    command = [str(binary), '-scale', '1', '-seed', '1', '-music', 'off', '-log-input',
               '-lang', a.lang, '-graphics', a.graphics, '-load', str(fixture),
               '-save', str(out / 'save.dat')]
    proc = subprocess.Popen(command, cwd=root, env=env, stdout=stream, stderr=stream)

    def visible():
        global window
        try:
            window = xdo('search', '--onlyvisible', '--pid', proc.pid).splitlines()[0]
            return True
        except (subprocess.CalledProcessError, IndexError):
            return False
    wait(visible)
    xdo('windowmove', window, 0, 0)
    xdo('windowfocus', window)
    time.sleep(1)
    # 視窗可見時未必已畫完首幀：先取工具列回條，再把視窗調成 960×648（HD 預設比 Xvfb 螢幕大）。
    toolbar_key('F10')
    toolbar_key('Escape')
    xdo('windowsize', window, 960, 648)
    wait(lambda: geometry() == (960, 648))
    toolbar_key('F10')
    toolbar_key('Escape')

    snap = observe()
    assert (snap['world']['x'], snap['world']['y']) == (55, 13), snap.get('world')
    shot('00-arena-door')

    # 1. 誰要上場：U-TURN 離開。
    icon('enter-1', DOOR_WORLD, ['RET'])
    expect_page('choose', [YES, UTURN], 0, '01-choose')
    icon('choose-uturn-select', 1, ['>'])
    expect_page('choose-uturn-framed', [YES, UTURN], 1, '02-choose-uturn-framed')
    icon('choose-uturn-confirm', 1, ['RET'])
    expect_world('left-by-uturn')

    # 2. 點第二列選人，確定要進去嗎：NO。
    icon('enter-2', DOOR_WORLD, ['RET'])
    expect_page('choose-again', [YES, UTURN], 0)
    row('choose-second-member', 1, ['D', 'RET'])
    expect_page('confirm', [YES, NO], 0, '03-confirm')
    icon('confirm-no-select', 1, ['>'])
    expect_page('confirm-no-framed', [YES, NO], 1, '04-confirm-no-framed')
    icon('confirm-no', 1, ['RET'])
    expect_page('courage', [SPACEBAR], 0, '05-courage')
    icon('courage-spacebar', 0, ['RET'])
    expect_world('left-after-no')

    # 3. 點第一列上場、YES 進賭場；下注頁的 YES、U-TURN、NO。
    icon('enter-3', DOOR_WORLD, ['RET'])
    expect_page('choose-third', [YES, UTURN], 0)
    row('choose-fighter', 0, ['RET'])
    expect_page('confirm-fighter', [YES, NO], 0)
    icon('confirm-yes', 0, ['RET'])
    expect_page('tunnel', [SPACEBAR], 0, '06-tunnel')
    icon('tunnel-spacebar', 0, ['RET'])
    expect_page('bet-ask', [YES, NO], 0, '07-bet-ask')
    icon('bet-yes', 0, ['RET'])
    expect_page('bet-who', [YES, UTURN], 0, '08-bet-who')
    icon('bet-who-uturn-select', 1, ['>'])
    icon('bet-who-uturn', 1, ['RET'])
    expect_page('bet-ask-after-uturn', [YES, NO], 0, '09-bet-ask-after-uturn')
    icon('bet-yes-again', 0, ['RET'])
    expect_page('bet-who-again', [YES, UTURN], 0)
    row('bet-who-second', 1, ['D', 'RET'])
    snap = observe()
    assert snap['town'].get('icons') in (None, []), snap['town']
    game_key('5', '押注金額：金額欄只收鍵盤')
    shot('10-bet-amount')
    click('bet-amount-submit', 480, 120, ['RET'])
    expect_page('bet-side', [YES, NO], 0, '11-bet-side')
    icon('bet-side-no-select', 1, ['>'])
    icon('bet-side-no', 1, ['RET'])
    expect_page('bet-good', [SPACEBAR], 0)
    icon('bet-good-spacebar', 0, ['RET'])
    expect_page('bet-ask-final', [YES, NO], 0)
    gold_before = values()['gold']
    icon('bet-no-select', 1, ['>'])
    icon('bet-no-fight', 1, ['RET'])
    snap = observe()
    assert snap.get('battle'), '答 NO 不再下注之後應開打'
    shot('12-arena-battle')

    # 4. 場景準備：打完那一場；打贏才有領料頁。
    battle = fight()
    snap = observe()
    service = snap.get('town', {}).get('service') or {}
    assert service.get('kind') == 'arena_material' and service.get('stage') == 'choose', \
        ('沒有走到領料頁；固定 seed 1 不重擲', snap.get('town'))
    before = values()
    assert before['gold'][1] == gold_before[1] - 5, ('打贏後押他會輸的第二名應少 5 枚', gold_before, before['gold'])

    # 5. 領料頁：U-TURN 進「放棄嗎」，答 NO 回到選人，再點第二列由第二名領取。
    expect_page('material-choose', [YES, MIRROR, UTURN], 0, '13-material-choose')
    icon('material-uturn-select', 2, ['>', '>'])
    expect_page('material-uturn-framed', [YES, MIRROR, UTURN], 2, '14-material-uturn-framed')
    icon('material-uturn', 2, ['RET'])
    expect_page('material-forfeit', [YES, NO], 0, '15-material-forfeit')
    icon('material-forfeit-no-select', 1, ['>'])
    icon('material-forfeit-no', 1, ['RET'])
    snap = expect_page('material-choose-again', [YES, MIRROR, UTURN], 0)
    lines = len(snap['town']['service_view']['lines'])
    service_row('material-second-member', 1, lines, ['D', 'RET'])
    snap = expect_page('material-claimed', [SPACEBAR], 0, '16-material-claimed')
    assert snap['town']['service']['status'] != 'pending', snap['town']['service']
    after = values()
    carried_before = [len(b or []) for b in before['backpacks']]
    carried_after = [len(b or []) for b in after['backpacks']]
    assert carried_after[1] == carried_before[1] + 1 and carried_after[0] == carried_before[0], \
        (carried_before, carried_after)
    checks.append(dict(name='material-to-second-member', carried_before=carried_before,
                       carried_after=carried_after, gold_before_fight=gold_before,
                       gold_after_fight=before['gold']))
    icon('material-done', 0, ['RET'])
    expect_world('left-after-material')

    xdo('keydown', '--window', window, 'ctrl+q')
    proc.wait(timeout=20)
    xdo('keyup', 'ctrl+q')
    assert proc.returncode == 0, log_text()[-4000:]
    stream.close()
    text = log_text()
    assert '繪製失敗' not in text and 'i18n missing key=' not in text
    assert sha(a.base) == fixture_info['source_sha256']
    receipt = dict(
        status='PASS', spec='SPEC-047 第 0 期', worklist='arena-mouse-targets',
        language=a.lang, graphics=a.graphics, seed=1, command=command,
        binary_sha256=sha(binary), verifier_sha256=sha(Path(__file__)),
        fixture=fixture_info, checks=checks, actions=actions, battle=battle,
        keyboard_only=['押注金額的數字 5', '那一場戰鬥的指令與確認（場景準備；目標格用左鍵點）', 'F1／Escape 狀態快照與 F10 首幀回條'],
        screenshots={p.name: sha(p) for p in sorted(out.glob('*.png'))},
        platform='Linux Docker/Xvfb', original_parity_claimed=False,
        capture='正式互動程式（不帶 sceneverify 標籤），左鍵經 X11 事件送入視窗',
        rights='原作衍生遊戲畫面PNG，依2026-10-17公開化決定保存；原作權利未改變',
        limitations=['受控場景（SPEC-040），不是正常取得資格的全旅程',
                     '只驗 Linux Xvfb 真窗，未驗 Windows 與 macOS',
                     '領料頁的 MIRROR 沒有點；押注金額仍需鍵盤',
                     '英文介面未跑；它與中文共用 960×600 文字畫布與同一組可點區'])
    (out / 'receipt.json').write_text(json.dumps(receipt, ensure_ascii=False, indent=2) + '\n')
    print('PASS arena mouse GUI', a.lang, a.graphics, flush=True)
finally:
    if proc is not None and proc.poll() is None:
        proc.terminate()
        proc.wait(timeout=10)
    xvfb.terminate()
    xvfb.wait(timeout=10)
