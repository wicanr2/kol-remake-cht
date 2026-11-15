#!/usr/bin/env python3
"""SPEC-044：多人交付、滿背包及保存的隔離實機驗收。"""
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
p.add_argument('--gift-only', action='store_true')
a = p.parse_args()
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


def reported():
    row, _ = observe()
    return [int(re.search(r'reported=(\d+)', line)[1]) for line in row['town']['party']]


def leave_building():
    key('Return', game=True)
    if observe()[0]['town']['mode'] == 2:
        key('space', game=True)
    assert observe()[0]['town']['mode'] == 0


def carrier_items(name, try_gift=False):
    key('2', game=True)
    assert observe()[0]['town']['outside_sheet']['member'] == 'ZyX'
    key('greater', 'Return', game=True)
    assert observe()[0]['town']['outside_sheet']['page'] == 'items'
    key('Up', game=True)  # 第0列往上繞到第16列，即背包第六格。
    roundtrip(name + '-items', None)
    if try_gift:
        key('Return', game=True)
        roundtrip('reward-detail', None)
        # 此列是背包武器：U-TURN、TAKE、GIVE、DROP。
        key('greater', 'greater', 'Return', game=True)
        roundtrip('gift-recipient', None)
        _, before = observe()
        key('1', game=True)
        assert observe()[1] == before, '收件人滿背包時改動了物品'
        roundtrip('gift-full-pack', None)
        key('Return', game=True)  # 唯一U-TURN，取消贈與並回清單。
    key('greater', 'Return', 'Return', game=True)
    assert observe()[0]['town']['mode'] == 0


def delivery():
    global active_fixture
    plan = json.loads((inputs / 'delivery-plan.json').read_text())
    prepared = json.loads(active_fixture.read_text())
    input_hashes = {q.name: sha(q) for q in inputs.glob('*.json')}
    initial_progress = [prepared['characters'][i]['progress'][0] for i in plan['party']]
    initial_gold = [prepared['characters'][i]['gold'] for i in plan['party']]
    expected_reports = [n + 1 for n in initial_progress]
    start('party-delivery', load=active_fixture)
    assert values()['gold'] == initial_gold
    carrier_items('before-delivery')
    route_to(*plan['door_xy'], 'mayor')
    key('Return', game=True)
    assert reported() == initial_progress
    roundtrip('delivery-entry', None)
    key('space', game=True)
    row, _ = observe()
    assert row['town'].get('turned_in') == 1 and reported() == initial_progress
    roundtrip('delivery-awaiting-report', None)
    sized('delivery-dialogue')
    key('space', game=True)
    assert reported() == expected_reports
    roundtrip('delivery-reported-who', None)
    key('1', game=True)
    assert reported() == expected_reports
    roundtrip('delivery-speaker-selected', None)
    leave_building()
    carrier_items('after-delivery', try_gift=True)
    assert reported() == expected_reports and values()['gold'] == initial_gold
    assert not save.exists(), '交付及取消贈與不應寫遊戲保存'

    # 走回原客棧，選第一名只住宿一人。現代保存仍包含整個在籍隊伍。
    route_to(50, 42, 'inn')
    key('Return', 'space', '1', game=True)
    key(*(['greater'] * 4), 'Return', game=True)
    roundtrip('stay-whole-party', None)
    key('greater', 'Return', game=True)  # Whole party? NO。
    roundtrip('stay-first-price', None)
    key('Return', game=True)
    wait(lambda: save.exists())
    saved = json.loads(save.read_text())
    assert saved['schema'] == 'kol-save-v3' and saved['party'] == plan['party']
    for index, member_index in enumerate(plan['party']):
        member, original = saved['characters'][member_index], prepared['characters'][member_index]
        assert member['id'] == original['id'] and member['name'] == original['name']
        assert member['progress'][0] == expected_reports[index]
        site = plan['site']; shift = 2 * (site % 4)
        assert (member['quests'][site // 4] >> shift) & 3 == 3
        assert member['sheet']['adventure_points'] == original['sheet']['adventure_points']
        assert len(member['backpack']) == 6
        if index == 0:
            assert member['backpack'] == original['backpack']
        else:
            assert member['backpack'][:5] == original['backpack'][:5]
            assert member['backpack'][5]['record'] == plan['gives']
            assert member['carried'][6] == plan['gives']
            assert plan['wants'] not in member['carried']
        for field in ('in_hand', 'worn', 'spells', 'order', 'token'):
            assert member[field] == original[field], (member_index, field)
    assert saved['characters'][14]['gold'] == initial_gold[0] - 60
    assert saved['characters'][15]['gold'] == initial_gold[1]
    saved_hash = sha(save)
    (out / 'delivery-saved.json').write_bytes(save.read_bytes())
    stop()
    active_fixture = save
    start('party-delivery-reloaded', language=None, load=save)
    assert reported() == expected_reports
    carrier_items('reloaded')
    route_to(*plan['door_xy'], 'mayor-revisit')
    key('Return', 'space', game=True)
    row, _ = observe()
    assert not row['town'].get('turned_in') and reported() == expected_reports
    roundtrip('revisited-no-second-delivery', None)
    assert sha(save) == saved_hash, '重載與再次查看改寫保存'
    stop()
    assert all(sha(inputs / name) == h for name, h in input_hashes.items())
    return dict(plan=plan, initial_progress=initial_progress, final_progress=expected_reports,
                gold_before=initial_gold, gold_saved=[saved['characters'][i]['gold'] for i in plan['party']],
                saved_sha256=saved_hash, saved_party=saved['party'], input_hashes=input_hashes,
                full_pack_reward_replaced_in_place=True, full_pack_gift_cancelled=True,
                cold_reload=True, repeated_delivery=False)


def gift():
    global active_fixture
    original = json.loads(active_fixture.read_text())
    input_hash = sha(active_fixture)
    reward = original['characters'][15]['backpack'][5]
    record = reward['record']
    assert original['party'] == [14, 15]
    assert all(len(original['characters'][i]['backpack']) == 6 for i in original['party'])
    initial_gold = [original['characters'][i]['gold'] for i in original['party']]

    def open_items(number):
        key(str(number), game=True)
        key('greater', 'Return', 'Up', game=True)
        assert observe()[0]['town']['outside_sheet']['page'] == 'items'

    def close_items():
        key('greater', 'Return', 'Return', game=True)
        assert observe()[0]['town']['mode'] == 0

    start('gift', load=active_fixture)
    assert values()['gold'] == initial_gold
    open_items(1)
    _, full_model = observe()
    key('Return', *(['greater'] * 3), 'Return', game=True)
    roundtrip('drop-confirm', None)
    key('greater', 'Return', game=True)  # 先答NO，物品與空位均不改。
    assert observe()[1] == full_model
    roundtrip('drop-cancelled', None)
    # 取消丟棄會回到清單首列；重新選取背包末格才再次丟棄。
    key('Up', game=True)
    key('Return', *(['greater'] * 3), 'Return', 'Return', game=True)
    roundtrip('filler-dropped', None)
    assert observe()[1] != full_model, '確認丟棄沒有騰出背包空位'
    key('space', game=True)
    close_items()

    open_items(2)
    roundtrip('gift-source-item', None)
    key('Return', 'greater', 'greater', 'Return', game=True)
    roundtrip('gift-choose-recipient', None)
    before, model = observe()
    key('2', '6', game=True)
    assert observe() == (before, model), '自己或不存在的收件人被接受'
    roundtrip('gift-invalid-recipient', None)
    key('1', game=True)
    assert observe()[1] == model, '選完收件人就提前搬移物品'
    roundtrip('gift-awaiting-confirmation', None)
    before, model = observe()
    sized('gift-confirmation-size')
    key('F3'); key('Down', 'Down', 'Down'); key('Return', event=True)
    assert json.loads(prefs.read_text())['english_font'] == 'sourceserif4'
    shot('gift-confirmation-source-serif')
    assert observe()[1] == model
    key('F11'); shot('gift-confirmation-original')
    assert observe()[1] == model
    key('F11'); shot('gift-confirmation-hd')
    key('F3'); key('Up', 'Up', 'Up'); key('Return', event=True)
    assert json.loads(prefs.read_text())['english_font'] == 'current'
    assert observe() == (before, model), '顯示控制提前確認贈與或改變等待'
    key('Up', 'Down', '1', '2', game=True)
    assert observe() == (before, model), '無效鍵提前確認贈與'
    key('Return', game=True)
    assert observe()[1] != model
    roundtrip('gift-committed', None)
    close_items()
    open_items(1)
    roundtrip('recipient-reward', None)
    close_items()
    open_items(2)
    roundtrip('donor-empty-slot', None)
    key('Return', game=True)
    roundtrip('donor-empty-message', None)
    key('space', game=True)
    close_items()
    assert values()['gold'] == initial_gold and not save.exists()

    route_to(50, 42, 'gift-inn')
    key('Return', 'space', '1', game=True)
    key(*(['greater'] * 4), 'Return', game=True)
    roundtrip('gift-stay-whole-party', None)
    key('greater', 'Return', game=True)
    roundtrip('gift-stay-first-price', None)
    key('Return', game=True)
    wait(lambda: save.exists())
    saved = json.loads(save.read_text())
    assert saved['schema'] == 'kol-save-v3' and saved['party'] == original['party']
    receiver, donor = saved['characters'][14], saved['characters'][15]
    assert receiver['backpack'] == original['characters'][14]['backpack'][:5] + [reward]
    assert donor['backpack'] == original['characters'][15]['backpack'][:5]
    assert receiver['carried'][6] == record and not any(bytes.fromhex(donor['carried'][6]))
    assert sum(saved['characters'][i]['carried'].count(record) for i in saved['party']) == 1
    assert receiver['gold'] == initial_gold[0] - 60 and donor['gold'] == initial_gold[1]
    for index in saved['party']:
        for field in ('id', 'name', 'quests', 'progress', 'in_hand', 'worn', 'spells', 'order', 'token', 'picture', 'shield'):
            assert saved['characters'][index][field] == original['characters'][index][field], (index, field)
        assert saved['characters'][index]['sheet']['adventure_points'] == original['characters'][index]['sheet']['adventure_points']
    (out / 'gift-saved.json').write_bytes(save.read_bytes())
    saved_hash = sha(save)
    stop()
    active_fixture = save
    start('gift-reloaded', language=None, load=save)
    open_items(1)
    roundtrip('gift-reloaded-recipient', None)
    close_items()
    open_items(2)
    key('Return', game=True)
    roundtrip('gift-reloaded-empty-message', None)
    key('space', game=True)
    close_items()
    assert sha(save) == saved_hash and sha(inputs / 'gift-source.json') == input_hash
    stop()
    return dict(source_sha256=input_hash, saved_sha256=saved_hash, party=saved['party'],
                gold_before=initial_gold, gold_saved=[receiver['gold'], donor['gold']],
                reward_record=record, recipient=14, donor=15, recipient_pack_count=6, donor_pack_count=5,
                unique_party_reward_count=1, drop_no_then_yes=True, invalid_recipients_ignored=True,
                deferred_confirmation=True, font='sourceserif4', sizes=[80, 100, 150],
                graphics=['hd', 'ega', 'hd'], cold_reload=True)


inputs = a.inputs.resolve()
active_fixture = inputs / ('gift-source.json' if a.gift_only else 'party-delivery.json')
xlog = (out / 'xvfb.log').open('w')
xvfb = subprocess.Popen(['Xvfb', ':95', '-screen', '0', '2560x1600x24', '-nolisten', 'tcp'], stdout=xlog, stderr=xlog)
try:
    time.sleep(.4)
    x11 = ctypes.CDLL('libX11.so.6'); x11.XOpenDisplay.restype = ctypes.c_void_p
    for fn in ('XAutoRepeatOff', 'XFlush', 'XCloseDisplay'):
        getattr(x11, fn).argtypes = [ctypes.c_void_p]
    display = x11.XOpenDisplay(b':95'); assert display
    x11.XAutoRepeatOff(display); x11.XFlush(display)
    result = gift() if a.gift_only else delivery()
    assert all('i18n missing key=' not in q.read_text(errors='replace') for q in out.glob('*.log'))
    receipt = dict(status='PASS', spec='docs/spec/044-english-support.md', binary_sha256=sha(binary),
                   verifier_sha256=sha(Path(__file__)), result=result, checks=checks, actions=actions,
                   screenshots={q.name: sha(q) for q in out.glob('*.png')}, original_parity_claimed=False,
                   run_options=dict(gift_only=a.gift_only),
                   limits=(['沿上一批實際保存的受控雙人及獎勵武器，只驗一個有效收件人與原空格',
                            '未驗全部收件人、物品類型、自然全旅程或平台真機'] if a.gift_only else ['只驗兩名隊員、任務3及原格交換，物品與任務旗標為受控準備',
                           '贈與只驗收件人背包滿及取消，未驗成功轉交或全部物品類型',
                           '未驗自然全旅程、原版同狀態或平台真機']))
    (out / 'receipt.json').write_text(json.dumps(receipt, ensure_ascii=False, indent=2) + '\n')
    print('PASS gift confirmation, save and cold reload' if a.gift_only else 'PASS party delivery, full packs and cold reload', result, flush=True)
finally:
    if proc is not None and proc.poll() is None:
        proc.terminate(); proc.wait(timeout=10)
    if stream is not None and not stream.closed:
        stream.close()
    xvfb.terminate(); xvfb.wait(timeout=10); xlog.close()


