#!/usr/bin/env python3
"""SPEC-044：法術編輯、提交與保存的隔離實機驗收。"""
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
p.add_argument('--battle-only',action='store_true')
p.add_argument('--menus-only',action='store_true')
p.add_argument('--outcomes-only',action='store_true')
a = p.parse_args()
assert sum((a.battle_only, a.menus_only, a.outcomes_only)) <= 1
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
    assert zhmodel==model and values()==initial_values,name+'：切中文改變遊戲狀態或亂數'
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


def route_to(x, y, name):
    row, _ = observe()
    town = row['town']
    routing = json.loads(Path(active_fixture).read_text())
    routing['location'] = dict(kind='town', town=town['town'], entry_point=0,
                               x=town['x'], y=town['y'])
    path = out/(name+'-routing-only.json')
    path.write_text(json.dumps(routing, ensure_ascii=False, indent=2)+'\n')
    cmd = [str(binary), '-scene', 'play', '-lang', 'en', '-load', str(path),
           '-route-to', f'{x},{y}']
    result = subprocess.run(cmd, cwd=root, env=env, text=True, capture_output=True,
                            timeout=30, check=True)
    (out/(name+'-route.txt')).write_text(result.stdout)
    (out/(name+'-route.log')).write_text(result.stderr)
    actions.append(dict(route=cmd, routing_sha256=sha(path), tokens=result.stdout.split()))
    tokens = {'R': 'Right', 'L': 'Left', 'U': 'Up', 'D': 'Down'}
    key(*(tokens[k] for k in result.stdout.split()), game=True)
    current, _ = observe()
    assert (current['town']['x'], current['town']['y']) == (x, y), current


def editor():
    row, _ = observe()
    assert 'spell_edit' in row['town'], row
    return row['town']['spell_edit']


def enter_editor():
    key(*(['greater'] * 4), 'Return', 'Down', 'Return', 'Return', game=True)
    assert editor()['cursor'] == 0


def record_changes():
    key('greater', 'Return', game=True)
    assert 'spell_edit' not in observe()[0]['town']


def rename_spell(check_typing=False):
    key('Return', game=True)
    assert editor()['typing'] == ''
    key('p', 'e', 'a', 'r', 'l', game=True)
    if check_typing:
        roundtrip('name-partial')
        assert editor()['typing'] == 'pearl'
    key('space', 'm', 'i', 'g', 'h', 'x', 'BackSpace', 't', game=True)
    assert editor()['typing'] == 'pearl might'
    key('Return', game=True)
    assert editor()['name'] == 'Pearl Might' and 'typing' not in editor()


def leave_building():
    key('Return', game=True)
    if observe()[0]['town']['mode'] == 2:
        key('space', game=True)
    assert observe()[0]['town']['mode'] == 0


def edit_and_save():
    global active_fixture
    start('spell-editor', load=active_fixture)
    route_to(14, 9, 'wizard')
    key('Return', 'space', game=True)
    base_model = observe()[1]
    assert values()['gold'] == [599]
    enter_editor()
    assert editor()['name'] == 'Daynalon' and editor()['adventure'] == 340
    roundtrip('editor-original')

    record_changes()
    roundtrip('insufficient-points-confirm')
    key('Return', game=True)
    assert observe()[1] == base_model
    roundtrip('insufficient-points')
    key('space', game=True)
    assert not save.exists()

    enter_editor()
    rename_spell(check_typing=True)
    roundtrip('name-draft-cancel')
    record_changes()
    roundtrip('discard-confirm')
    key('greater', 'Return', game=True)
    assert observe()[1] == base_model and not save.exists()

    enter_editor()
    assert editor()['name'] == 'Daynalon'
    key('Down', 'Return', 'Down', 'Down', 'Down', 'Return', game=True)
    assert 'spell_edit' not in observe()[0]['town'], '教派拒絕訊息被編輯頁遮住'
    assert observe()[1] == base_model
    roundtrip('denied-class')
    key('space', game=True)
    assert editor()['cursor'] == 1 and 'menu' not in editor()
    roundtrip('denied-return-editor')
    key('Up', game=True)
    rename_spell()
    key(*(['Up'] * 4), 'Return', 'Down', 'Return', game=True)
    assert editor()['cursor'] == 9 and editor()['stat'] == 'Strength'
    assert editor()['adventure'] == editor()['gold'] == 330
    roundtrip('strength-draft')
    key('Down', 'Down', 'Down', 'Return', game=True)
    roundtrip('power-menu')
    key('Return', game=True)
    assert editor()['adventure'] == editor()['gold'] == 230
    roundtrip('affordable-draft')
    sized('affordable-draft-size')
    key('F11'); shot('affordable-draft-original')
    assert observe()[1] == base_model
    key('F11'); shot('affordable-draft-hd')
    assert observe()[1] == base_model
    record_changes()
    roundtrip('commit-confirm')
    key('Return', game=True)
    observe()
    assert values()['gold'] == [369]
    committed_model = observe()[1]
    assert committed_model != base_model
    roundtrip('committed')

    enter_editor()
    assert editor()['name'] == 'Pearl Might'
    key('Up', 'Return', *(['Down'] * 7), 'Return', game=True)
    assert editor()['gold'] == editor()['adventure'] == 460
    record_changes()
    key('Return', game=True)
    assert observe()[1] == committed_model
    roundtrip('insufficient-gold')
    key('space', game=True)
    leave_building()
    route_to(50, 42, 'inn')
    key('Return', 'space', *(['greater'] * 4), 'Return', game=True)
    roundtrip('inn-price')
    key('Return', game=True)
    wait(lambda: save.exists())
    stored = json.loads(save.read_text())
    member = stored['characters'][14]
    expected = dict(name='Pearl Might', effect=1, turn_code=0, power_code=0, guards=[16, 0, 0, 0])
    assert stored['schema'] == 'kol-save-v3' and stored['party'] == [14]
    assert member['gold'] == 309 and member['sheet']['adventure_points'] == 5
    assert member['spells'] == [expected]
    original = json.loads(active_fixture.read_text())['characters'][14]
    for field in ['id', 'name', 'quests', 'progress', 'order', 'in_hand', 'worn', 'backpack']:
        assert member[field] == original[field], field
    (out / 'spell-edited-save.json').write_bytes(save.read_bytes())
    saved_hash = sha(save)
    stop()
    active_fixture = save
    start('spell-cold-reloaded', language=None, load=save)
    assert values()['gold'] == [309]
    key('1', game=True)
    roundtrip('reloaded-sheet')
    key('Return', game=True)
    route_to(14, 9, 'wizard-revisit')
    key('Return', 'space', game=True)
    enter_editor()
    assert editor()['name'] == 'Pearl Might' and editor()['stat'] == 'Strength'
    assert editor()['adventure'] == editor()['gold'] == 230
    roundtrip('reloaded-editor')
    assert sha(save) == saved_hash and values()['gold'] == [309]
    stop()
    return dict(save_sha256=saved_hash, gold=309, adventure_points=5, spell=expected,
                edit_cost=dict(gold=230, adventure=230), inn_price=60,
                preserved_fields=['id', 'name', 'quests', 'progress', 'order', 'in_hand', 'worn', 'backpack'])


def check_editor_menus():
    start('spell-menus', load=inputs / 'spell-edited-save.json')
    source_save = json.loads((inputs / 'spell-edited-save.json').read_text())
    route_to(14, 9, 'wizard-menus')
    key('Return', 'space', game=True)
    enter_editor()
    initial, model = observe()
    initial_values = values()
    for field in range(1, 13):
        key('Down', 'Return', game=True)
        page = editor()
        assert page['cursor'] == field and page.get('menu', 0) > 0, page
        if page['menu'] > 1:
            key('Down', game=True)
        roundtrip('field-menu-' + str(field), None)
        if field in (9, 10, 11, 12):
            sized('field-menu-' + str(field))
        key('greater', 'Return', game=True)
        assert 'menu' not in editor() and editor()['cursor'] == field
        assert observe()[1] == model and values() == initial_values
    # 反方向：先在繁中開射程選單，再切英文。兩個索引保持原順序。
    key('Up', 'Up', game=True)
    choices(1, 0, True)
    key('Return', 'Down', game=True)
    assert editor()['cursor'] == 10 and editor()['menu'] == 2
    shot('range-opened-zh')
    choices(1, 1)
    roundtrip('range-opened-zh-to-en', None)
    key('Return', game=True)
    assert 'menu' not in editor()
    assert observe()[1] == model and values() == initial_values
    roundtrip('range-long-draft', None)
    record_changes()
    key('greater', 'Return', game=True)
    assert observe()[1] == model and values() == initial_values
    assert not save.exists(), '取消編輯不應保存或扣款'
    stop()
    # 新程序再次讀同一實際保存，走到法師塔，核對取消後原法術仍在。
    start('spell-menus-cold-reload', load=inputs / 'spell-edited-save.json')
    route_to(14, 9, 'wizard-menus-reload')
    key('Return', 'space', game=True)
    enter_editor()
    assert editor()['name'] == initial['town']['spell_edit']['name']
    assert editor()['stat'] == initial['town']['spell_edit']['stat']
    key(*(['Down'] * 10), game=True)
    roundtrip('range-cold-reload', None)
    assert values() == initial_values and not save.exists()
    stop()
    return dict(fields=list(range(1, 13)), range_opened_in_both_languages=True,
                confirmed_long_then_discarded=True, no_save=True, cold_reload=True,
                source_schema=source_save['schema'], values=initial_values)


def battle_row():
    row, _ = observe()
    assert row.get('battle'), row
    return row['battle']


messages = []


def remember(b):
    if b.get('exec_text'):
        messages.append(dict(round=b['round'], text=b['exec_text']))


def run_until_planning():
    for _ in range(60):
        b = battle_row()
        remember(b)
        assert b['stage'] != 5, '施法場景意外結束，不能當成施放通過'
        if b['prompt'] == 0:
            return b
        assert b['prompt'] in (10, 9, 11), b
        key('Return' if b['prompt'] == 10 else 'n', game=True)
    raise AssertionError('固定seed1，60個訊息內未回規劃；不重擲')


def target(row, col):
    assert battle_row()['prompt'] == 1
    key('Up', 'Up', 'Left', 'Left', game=True)
    key(*(['Right'] * (col - 3)), *(['Down'] * (row - 3)), game=True)
    b = battle_row()
    assert b['cursor_cell'][:2] == [row, col], b
    key('Return', game=True)


def cast_and_expire():
    plan = json.loads((inputs / 'plan.json').read_text())
    hashes = {p.name: sha(p) for p in inputs.glob('*.json')}
    start('spell-cast', load=inputs / 'spell-cast.json', sites=inputs / 'sites.json')
    row, _ = observe()
    assert (row['world']['x'], row['world']['y']) == (48, 40)
    key('Right', game=True)
    assert observe()[0]['world'].get('quest_prompt')
    roundtrip('cast-world-quest', None)
    key('Return', game=True)
    assert battle_row()['stage'] == 1
    roundtrip('cast-encounter', None)
    key('Return', game=True)
    b = battle_row()
    assert b['stage'] == 2 and b['round'] == 1
    roundtrip('cast-planning', None)
    planned = set()
    while True:
        b = battle_row()
        if b['prompt'] == 8:
            break
        actor = b['cursor']
        assert b['prompt'] == 0 and actor in (0, 1) and actor not in planned, b
        if actor == 0:
            pick_icon(0x15)  # 正常放下手上武器，次回合才有施法圖示。
        else:
            pick_icon(0x27)
            target(4, 3)  # ZyX由41,39走向41,38。
            assert battle_row()['prompt'] == 4
            pick_icon(0x3C)
        assert battle_row()['prompt'] == 0 and battle_row()['cursor'] == actor
        pick_icon(0x07)  # 寫入行動後仍停在本人主列，YES才結束本人的規劃。
        planned.add(actor)
    assert planned == {0, 1}
    key('Return', game=True)
    b = run_until_planning()
    assert b['round'] == 2
    assert any('ZyX party 41,38 ' in s for s in b['roster']), b['roster']
    if b['cursor'] == 1:
        pick_icon(0x05)
        pick_icon(0x07)
        b = battle_row()
    assert b['cursor'] == 0 and b['prompt'] == 0
    assert 0x0D in b['bar'], '放下武器後沒有施法圖示'
    pick_icon(0x0D)
    assert battle_row()['prompt'] == 6
    roundtrip('cast-spell-list', None)
    pick_icon(0x0F)
    assert battle_row()['prompt'] == 0
    pick_icon(0x0D)
    key('Return', game=True)
    assert battle_row()['prompt'] == 7
    key('Down', game=True)
    roundtrip('cast-negative-draft', None)
    pick_icon(0x0F)
    assert battle_row()['prompt'] == 6
    roundtrip('cast-affect-cancelled', None)
    key('Return', game=True)
    assert battle_row()['prompt'] == 7
    roundtrip('cast-positive-choice', None)
    key('Return', game=True)
    assert battle_row()['prompt'] == 1
    target(4, 5)  # 從41,37選右鄰的Human隊友。
    assert battle_row()['cursor'] == 0 and battle_row()['prompt'] == 0
    pick_icon(0x07)
    b = battle_row()
    if b['prompt'] == 0:
        assert b['cursor'] == 1
        pick_icon(0x05)
        pick_icon(0x07)
    assert battle_row()['prompt'] == 8
    roundtrip('cast-round-ready', None)
    key('Return', game=True)
    positive = expired = False
    seen_effect = False
    for step in range(160):
        b = battle_row()
        remember(b)
        assert b['stage'] != 5, '場景已結束，未完整驗到施法失效'
        flat = ' '.join(b.get('exec_text', [])).lower()
        if 'spell has' in flat and 'positive' in flat:
            assert not ('no effect' in flat or 'nothing' in flat)
            positive = True
            if not seen_effect:
                roundtrip('cast-positive-effect', None)
                key('F11'); shot('cast-effect-original')
                key('F11'); shot('cast-effect-hd')
                seen_effect = True
        if 'wears off' in flat:
            assert positive and 'zyx' in flat, flat
            roundtrip('cast-wears-off', None)
            expired = True
            break
        assert b['round'] <= 8, '固定seed1，8回合內未失效；不重擲'
        if b['prompt'] == 0:
            pick_icon(0x05)  # 施法後兩人休息，不重複上一回合施法。
            pick_icon(0x07)
        elif b['prompt'] in (8, 10):
            key('Return', game=True)
        elif b['prompt'] in (9, 11):
            key('n', game=True)
        else:
            raise AssertionError(('未處理的施法狀態', b))
    assert positive and expired
    assert not save.exists(), '未住宿不應寫入遊戲保存'
    assert all(sha(inputs / name) == h for name, h in hashes.items())
    stop()
    return dict(positive_effect=True, expired=True, expired_round=b['round'], no_save=True,
                plan=plan, inputs=hashes, messages=messages)


def check_spell_outcomes():
    plan = json.loads((inputs / 'outcomes-plan.json').read_text())
    hashes = {p.name: sha(p) for p in inputs.glob('*.json')}
    start('spell-outcomes', load=inputs / 'spell-outcomes.json', sites=inputs / 'sites.json')
    key('Right', 'Return', 'Return', game=True)
    assert battle_row()['round'] == 1 and battle_row()['prompt'] == 0
    shot('outcomes-initial-planning')
    planned = set()
    while battle_row()['prompt'] != 8:
        b = battle_row()
        actor = b['cursor']
        assert actor in (0, 1) and actor not in planned and b['prompt'] == 0
        if actor == 0:
            pick_icon(0x15)
        else:
            pick_icon(0x27)
            target(4, 3)
            pick_icon(0x3C)
        pick_icon(0x07)
        planned.add(actor)
    key('Return', game=True)
    assert run_until_planning()['round'] == 2

    def chest():
        for line in battle_row()['roster']:
            match = re.match(r'1 ZyX party .* chest=(\d+)', line)
            if match:
                return int(match[1])
        raise AssertionError('缺少ZyX胸部摘要')

    def prepare(slot, negative, col, label):
        planned = set()
        while battle_row()['prompt'] != 8:
            b = battle_row()
            actor = b['cursor']
            assert actor in (0, 1) and actor not in planned and b['prompt'] == 0
            if actor == 0:
                pick_icon(0x0D)
                assert battle_row()['prompt'] == 6
                if label == 'hurt':
                    roundtrip('outcomes-spell-list', None)
                key(*(['Down'] * slot), 'Return', game=True)
                assert battle_row()['prompt'] == 7
                if negative:
                    key('Down', game=True)
                key('Return', game=True)
                target(4, col)
            else:
                pick_icon(0x05)
            pick_icon(0x07)
            planned.add(actor)
        key('Return', game=True)

    def execute_until(want):
        for _ in range(60):
            b = battle_row()
            remember(b)
            assert b['stage'] != 5, '場景提前結束，不視為施法通過'
            if want(b):
                return b
            assert b['prompt'] in (10, 9, 11), b
            key('Return' if b['prompt'] == 10 else 'n', game=True)
        raise AssertionError('固定seed1，60個訊息內未達預定分支；不重擲')

    results = []
    initial_chest = chest()
    for number, (label, slot, negative, col) in enumerate([
        ('hurt', 0, True, 5), ('heal', 0, False, 5),
        ('blocked', 1, False, 5), ('empty', 2, False, 3),
    ], 2):
        assert battle_row()['round'] == number
        before_chest = chest()
        prepare(slot, negative, col, label)
        if label in ('hurt', 'heal'):
            b = execute_until(lambda b: b['prompt'] == 12)
            text = ' '.join(b['exec_text']).lower()
            assert 'select an area' in text and label in text, text
            assert chest() == before_chest, '回答前就套用部位效果'
            roundtrip(label + '-area-question', None)
            if label == 'hurt':
                sized('hurt-area-question')
                original, model = observe()
                key('F11'); shot('hurt-area-original')
                assert observe()[1] == model
                key('F11'); shot('hurt-area-hd')
                assert observe() == (original, model)
            original, model = observe()
            key('0', '7')
            key('Return', game=True)
            assert observe() == (original, model), '無效部位輸入改變等待狀態'
            key('2', game=True)
            b = battle_row()
            assert b['prompt'] == 10
            after_chest = chest()
            if label == 'hurt':
                assert 1 <= before_chest - after_chest <= 3
                assert 'chest' in ' '.join(b['exec_text']).lower()
            else:
                assert before_chest < after_chest <= initial_chest
                assert 'positive' in ' '.join(b['exec_text']).lower()
            roundtrip(label + '-area-result', None)
        else:
            phrase = 'has no effect' if label == 'blocked' else 'nothing is there'
            b = execute_until(lambda b: phrase in ' '.join(b.get('exec_text', [])).lower())
            after_chest = chest()
            assert after_chest == before_chest
            roundtrip(label + '-spell-result', None)
        results.append(dict(case=label, round=number, chest_before=before_chest,
                            chest_after=after_chest, text=b['exec_text']))
        if label != 'empty':
            key('Return', game=True)
            assert run_until_planning()['round'] == number + 1
    assert not save.exists(), '本批不應保存戰鬥或受控法術'
    assert all(sha(inputs / name) == h for name, h in hashes.items())
    stop()
    return dict(plan=plan, cases=results, inputs=hashes, no_save=True, messages=messages)


inputs = a.inputs.resolve()
active_fixture = inputs / ('spell-outcomes.json' if a.outcomes_only else 'spell-cast.json' if a.battle_only else 'spell-edited-save.json' if a.menus_only else 'spell-learned.json')
source_fixture = active_fixture
input_hash = sha(active_fixture)
xlog = (out / 'xvfb.log').open('w')
xvfb = subprocess.Popen(['Xvfb', ':95', '-screen', '0', '2560x1600x24', '-nolisten', 'tcp'], stdout=xlog, stderr=xlog)
try:
    time.sleep(.4)
    x11 = ctypes.CDLL('libX11.so.6'); x11.XOpenDisplay.restype = ctypes.c_void_p
    for fn in ('XAutoRepeatOff', 'XFlush', 'XCloseDisplay'):
        getattr(x11, fn).argtypes = [ctypes.c_void_p]
    display = x11.XOpenDisplay(b':95'); assert display
    x11.XAutoRepeatOff(display); x11.XFlush(display)
    result = check_spell_outcomes() if a.outcomes_only else cast_and_expire() if a.battle_only else check_editor_menus() if a.menus_only else edit_and_save()
    assert sha(source_fixture) == input_hash
    assert all('i18n missing key=' not in p.read_text(errors='replace') for p in out.glob('*.log'))
    receipt = dict(status='PASS', spec='docs/spec/044-english-support.md', binary_sha256=sha(binary),
                   verifier_sha256=sha(Path(__file__)), input_sha256=input_hash, result=result,
                   run_options=dict(battle_only=a.battle_only, menus_only=a.menus_only, outcomes_only=a.outcomes_only), checks=checks, actions=actions, screenshots={p.name: sha(p) for p in out.glob('*.png')},
                   original_parity_claimed=False,
                   limits=(['沿前批受控站位、任務與一名敵人，另準備三個測試法術，非自然取得或全旅程', '僅胸部傷害／治療、Guard不符及空格；沒有鎖血、增傷或保存，不代表全部法術或原版同狀態'] if a.outcomes_only else ['受控位置、任務旗標、雙人隊伍與一名敵人，非自然全旅程', '一個正面Strength法術及其失效，未驗全部法術或原版同狀態'] if a.battle_only else ['沿前批實際保存，不是重新從建角完成的全旅程', '僅一名角色、一個教派與所列欄位', '未驗全部法術、名稱空白邊界或平台真機'] + (['十二個欄位選單僅查看、選取及取消；射程確認後捨棄，未另扣款或住宿'] if a.menus_only else [])))
    (out / 'receipt.json').write_text(json.dumps(receipt, ensure_ascii=False, indent=2) + '\n')
    print('PASS spell area and failed casts' if a.outcomes_only else 'PASS edited spell cast and expiry' if a.battle_only else 'PASS spell menus and discarded range' if a.menus_only else 'PASS spell editing, save and cold reload', result, flush=True)
finally:
    if proc is not None and proc.poll() is None:
        proc.terminate(); proc.wait(timeout=10)
    if stream is not None and not stream.closed:
        stream.close()
    xvfb.terminate(); xvfb.wait(timeout=10); xlog.close()



