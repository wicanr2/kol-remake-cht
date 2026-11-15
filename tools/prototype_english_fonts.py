#!/usr/bin/env python3
"""Docker限定：用正式程式及隔離HD字模比較英文候選，不改正式資產或預設。"""
import argparse
import copy
import ctypes
import hashlib
import html
import json
import os
from pathlib import Path
import re
import subprocess
import time

from PIL import Image, ImageDraw, ImageFont, __version__ as pillow_version

p = argparse.ArgumentParser(description=__doc__)
p.add_argument('--root', type=Path, required=True)
p.add_argument('--inputs', type=Path, required=True)
p.add_argument('--out', type=Path, required=True)
p.add_argument('--preview-bin', type=Path)
p.add_argument('--preview-overlay', type=Path)
a = p.parse_args()
assert Path('/.dockerenv').exists() and not a.out.exists()
assert a.out.parent.stat().st_uid == os.getuid()
root, inputs, out = a.root.resolve(), a.inputs.resolve(), a.out.resolve()
out.mkdir()
sha = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
read = lambda path: json.loads(path.read_text())
original = root/'assets/hd/first-slice'
atlas_meta = read(original/'interface/font-atlas.json')
base = Image.open(original/'interface/font-atlas.png').convert('RGBA')
sources = {r['family']: r for r in read(inputs/'font-sources.json')}
baseline_binary = inputs/'kol-baseline'
binary = a.preview_bin.resolve() if a.preview_bin else baseline_binary
save = inputs/'party-reported.json'
save_sha = sha(save)
assert sha(baseline_binary) == read(inputs/'baseline-source-inputs.json')['binary_sha256']
assert bool(a.preview_bin) == bool(a.preview_overlay)
labels = {'current': '現有 HD 字型：Noto Serif', 'rounded': '現有選項：粉圓柔邊',
          'original': '原版點陣', 'sourceserif4': 'Source Serif 4',
          'atkinsonhyperlegiblenext': 'Atkinson Hyperlegible Next', 'ibmplexmono': 'IBM Plex Mono'}
notes = {'current': '現行HD原樣，作比較基準。', 'rounded': '正式程式已有的選項，英數也會替換。',
         'original': '沿原版BOOKDATA／KOLDATA字模，未有的標點沿現有字模。',
         'sourceserif4': '書頁感的襯線字，適合敘述。',
         'atkinsonhyperlegiblenext': '偏重字形辨識的無襯線字，適合小字與數字。',
         'ibmplexmono': '現代等寬字，適合表格與裝備數字。'}
cases = list(labels)


def key_for(row, field):
    return next(k for k in row if k.lower() == field)


def box(g):
    x, y = g[key_for(g, 'x')], g[key_for(g, 'y')]
    return x, y, x+96, y+96


def cjk_digest(image):
    digest = hashlib.sha256()
    for ch, g in sorted(atlas_meta['glyphs'].items()):
        if ord(ch) >= 0x2e80:
            digest.update(image.crop(box(g)).tobytes())
    return digest.hexdigest()


unchanged_cjk = cjk_digest(base)
builds = {}
legacy = read(root/'assets/original-derived-png/fonts/manifest.json')
legacy_face = next(f for f in legacy['fonts'] if f['name'] == 'book-large')
legacy_image = Image.open(root/'assets/original-derived-png/fonts'/legacy_face['file']).convert('RGBA')
legacy_glyphs = {g['codepoint']: g for g in legacy_face['glyphs']}
for name in cases[2:]:
    directory = out/('hd-'+name)
    directory.mkdir()
    for child in original.iterdir():
        if child.name != 'interface':
            (directory/child.name).symlink_to(child, target_is_directory=child.is_dir())
    interface = directory/'interface'; interface.mkdir()
    for child in (original/'interface').iterdir():
        if child.name not in ['font-atlas.png', 'font-atlas.json', 'font-LICENSE.txt', 'manifest.json']:
            (interface/child.name).symlink_to(child, target_is_directory=child.is_dir())
    image = base.copy()
    meta = copy.deepcopy(atlas_meta)
    changed, fallback, axes = [], [], []
    if name != 'original':
        source = sources[name]
        path = inputs/name/source['ttf']
        assert sha(path) == source['files'][source['ttf']]['sha256']
        face = ImageFont.truetype(str(path), 64)
        try:
            variation = face.get_variation_axes()
        except OSError:
            variation = []
        values = []
        for axis in variation:
            title = axis['name'].decode() if isinstance(axis['name'], bytes) else axis['name']
            value = 400 if title.lower() == 'weight' else 18 if title.lower() == 'optical size' else axis['default']
            value = max(axis['minimum'], min(axis['maximum'], value))
            axes.append(dict(name=title, value=value)); values.append(value)
        if values:
            face.set_variation_by_axes(values)
        ranges = subprocess.check_output(['fc-query', '--format', '%{charset}', str(path)], text=True).split()
        coverage = [(int(s.split('-')[0], 16), int(s.split('-')[-1], 16)) for s in ranges]
    for ch, g in meta['glyphs'].items():
        cp = ord(ch)
        if not (32 <= cp <= 0x2ff or 0x2000 <= cp <= 0x206f):
            continue
        tile = Image.new('RGBA', (96, 96))
        if name == 'original':
            old = legacy_glyphs.get(cp)
            if old is None:
                fallback.append(cp); continue
            x, y = old['sheet_column']*8, old['sheet_row']*8
            pixels = legacy_image.crop((x, y, x+8, y+8)).resize((32, 32), Image.Resampling.NEAREST)
            tile.alpha_composite(pixels, (10, 48))
            advance = 32
        else:
            if not any(lo <= cp <= hi for lo, hi in coverage):
                fallback.append(cp); continue
            advance = face.getlength(ch)
            left, top, right, bottom = face.getbbox(ch, anchor='ls')
            if not (0 < advance <= 96 and left+10 >= 0 and right+10 <= 96 and top+76 >= 0 and bottom+76 <= 96):
                fallback.append(cp); continue
            ImageDraw.Draw(tile).text((10, 76), ch, font=face, anchor='ls', fill='white')
        image.paste(tile, box(g)[:2])
        g[key_for(g, 'advance')] = advance
        changed.append(cp)
    assert all(cp in changed for cp in range(32, 123) if chr(cp) in meta['glyphs']), name
    assert cjk_digest(image) == unchanged_cjk, name+'：改到中文字模'
    image.save(interface/'font-atlas.png')
    (interface/'font-atlas.json').write_text(json.dumps(meta, ensure_ascii=False, separators=(',', ':'))+'\n')
    license_text = (original/'interface/font-LICENSE.txt').read_text()
    if name != 'original':
        license_text += '\n\nEnglish preview: '+labels[name]+'\n'+(inputs/name/'OFL.txt').read_text()
    (interface/'font-LICENSE.txt').write_text(license_text)
    manifest = read(original/'interface/manifest.json')
    manifest['files']['font-atlas.png']['sha256'] = sha(interface/'font-atlas.png')
    manifest['font_json_sha256'] = sha(interface/'font-atlas.json')
    manifest['font_license_sha256'] = sha(interface/'font-LICENSE.txt')
    manifest['prototype'] = dict(english_only=True, source=source if name != 'original' else legacy['source_payload'], axes=axes)
    (interface/'manifest.json').write_text(json.dumps(manifest, ensure_ascii=False, indent=2)+'\n')
    builds[name] = dict(changed=changed, fallback=fallback, axes=axes, cjk_sha256=unchanged_cjk,
                        files={p.name: sha(p) for p in interface.iterdir() if p.is_file() and not p.is_symlink()})
    image.close()
base.close()

proc = stream = logfile = window = None
states, pictures, commands = {}, {}, []
xlog = (out/'xvfb.log').open('w')
xvfb = subprocess.Popen(['Xvfb', ':96', '-screen', '0', '2560x1600x24', '-nolisten', 'tcp'], stdout=xlog, stderr=xlog)
(out/'asound.conf').write_text('pcm.!default { type null }\n')
env = dict(os.environ, DISPLAY=':96', XDG_CONFIG_HOME=str(out/'config'),
           ALSA_CONFIG_PATH=str(out/'asound.conf'), LIBGL_ALWAYS_SOFTWARE='1')


def xdo(*args):
    return subprocess.check_output(['xdotool', *map(str, args)], env=env, stderr=subprocess.DEVNULL).decode().strip()


def wait(check, seconds=45):
    until = time.monotonic()+seconds
    while time.monotonic() < until:
        if check(): return
        if proc is not None and proc.poll() is not None: raise RuntimeError(logfile.read_text())
        time.sleep(.05)
    raise TimeoutError(str(logfile))


def key(*keys, game=False):
    for k in keys:
        text = logfile.read_text(); offset = len(text); count = text.count('input scene=')
        xdo('keydown', '--window', window, k)
        try:
            if game: wait(lambda: logfile.read_text().count('input scene=') > count)
            elif k.startswith('F') or k in ('Escape', 'Return'):
                wait(lambda: re.search(r'display action=[^\n]*\n[\s\S]*?toolbar-frame ', logfile.read_text()[offset:]))
            else: time.sleep(.18)
        finally: xdo('keyup', '--window', window, k)
        time.sleep(.2)


def observe():
    key('F1', 'Escape')
    text = logfile.read_text()
    return dict(snapshot=json.loads(re.findall(r'^display-snapshot (.*)$', text, re.M)[-1]),
                model=re.findall(r'^display-model ([0-9a-f]+)$', text, re.M)[-1])


def shot(name):
    xdo('mousemove', '--window', window, 959, 0)
    time.sleep(.2)
    path = out/(name+'.png')
    subprocess.run(['ffmpeg', '-y', '-nostdin', '-v', 'error', '-f', 'x11grab', '-draw_mouse', '0',
                    '-framerate', '10', '-video_size', '960x648', '-i', ':96', '-frames:v', '3', '-update', '1', str(path)],
                   env=env, check=True, timeout=15)
    pictures[path.name] = sha(path)


try:
    time.sleep(.4)
    x11 = ctypes.CDLL('libX11.so.6'); x11.XOpenDisplay.restype = ctypes.c_void_p
    for fn in ('XAutoRepeatOff', 'XFlush', 'XCloseDisplay'): getattr(x11, fn).argtypes = [ctypes.c_void_p]
    display = x11.XOpenDisplay(b':96'); assert display
    x11.XAutoRepeatOff(display); x11.XFlush(display)
    for name in cases:
        env['XDG_CONFIG_HOME'] = str(out/('config-'+name))
        logfile = out/(name+'.log'); stream = logfile.open('w')
        assets = original if name in ('current', 'rounded') else out/('hd-'+name)
        command = [str(binary), '-lang', 'en', '-graphics', 'hd', '-hd-assets', str(assets),
                   '-load', str(save), '-music', 'off', '-scale', '1', '-seed', '1', '-log-input']
        commands.append(command)
        proc = subprocess.Popen(command, cwd=root, env=env, stdout=stream, stderr=stream)
        def visible():
            global window
            try: window = xdo('search', '--onlyvisible', '--name', '武士傳說').splitlines()[0]; return True
            except (subprocess.CalledProcessError, IndexError): return False
        wait(visible)
        xdo('windowmove', window, 0, 0); xdo('windowfocus', window); time.sleep(1)
        key('F10', 'Escape')
        xdo('windowsize', window, 960, 648)
        key('F10', 'Escape')
        if name == 'rounded': key('F3', 'Down', 'Return')
        key('Up', 'Down', 'Return', game=True)
        states[name] = {'dialogue': observe()}
        shot(name+'-dialogue')
        key('F4', 'Down', 'Down', 'Down', 'Return')
        assert states[name]['dialogue']['model'] == observe()['model']
        shot(name+'-dialogue-150')
        key('F4', 'Up', 'Up', 'Up', 'Return')
        key('space', 'greater', 'Return', game=True)
        states[name]['sheet'] = observe()
        shot(name+'-sheet')
        if name != 'current': assert states[name] == states['current'], name+'：字模預覽改動角色或遊戲狀態'
        assert 'i18n missing key=' not in logfile.read_text()
        xdo('keydown', '--window', window, 'ctrl+q'); proc.wait(timeout=15); xdo('keyup', 'ctrl+q')
        assert proc.returncode == 0
        stream.close(); proc = stream = None
        assert sha(save) == save_sha
        print('CAPTURED', name, flush=True)
finally:
    if proc is not None and proc.poll() is None: proc.terminate(); proc.wait(timeout=10)
    if stream is not None and not stream.closed: stream.close()
    xvfb.terminate(); xvfb.wait(timeout=10); xlog.close()

metadata = dict(status='PROTOTYPE_ONLY', production_changed=False, binary_sha256=sha(binary),
                baseline_binary_sha256=sha(baseline_binary),
                preview_overlay_sha256=sha(a.preview_overlay) if a.preview_overlay else None,
                production_label_source_sha256=sha(root/'internal/ui/hd_interface.go'),
                generator_sha256=sha(Path(__file__)), save_sha256=save_sha, source_fonts=sources,
                labels=labels, notes=notes, cases=cases, states=states, screenshots=pictures,
                builds=builds, commands=commands, pillow=pillow_version,
                limits=['外觀比較，尚未接F3新選項或保存新偏好','只驗隔離HD字模、對話與人物頁','原版點陣不存在的標點沿現有字模',
                        '正式接入前仍需英文／繁中、EGA／HD及存讀檔回歸'])
(out/'receipt.json').write_text(json.dumps(metadata, ensure_ascii=False, indent=2)+'\n')
options = ''.join('<option value="'+name+'">'+html.escape(labels[name])+'</option>' for name in cases)
data = json.dumps(dict(labels=labels, notes=notes), ensure_ascii=False)
page = '''<!doctype html><html lang="zh-Hant"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>武士傳說英文字型比較原型</title><style>[hidden]{display:none!important}body{margin:24px auto;max-width:1280px;background:#10151e;color:#eee0ca;font:18px sans-serif;line-height:1.6}select,button{font:inherit;padding:6px;margin:6px}img{display:block;max-width:100%;border:1px solid #665145}.controls{position:sticky;top:0;background:#10151e;padding:8px}p{margin:12px 8px}h1{font-size:28px}aside{color:#c9bfae}a{color:#9fcfff}.grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:16px}@media(max-width:800px){.grid{grid-template-columns:1fr}}</style>
<h1>英文字型比較原型</h1><p>相同保存、畫面與字級。正式遊戲及預設未修改。比較圖由隔離字型原型程式實際擷取；原型只增加窄標籤縮字，不改玩法。</p>
<p>建議新增三款現代英文作選項，保留現有字型、粉圓與原版點陣；英文選擇與中文分開記住，沿既有F3與F10操作。這是待確認方案。</p>
<div class="controls"><label>候選字型 <select id="font">'''+options+'''</select></label><label>畫面 <select id="scene"><option value="dialogue">對話100%</option><option value="dialogue-150">對話150%</option><option value="sheet">人物與數字100%</option></select></label><button id="all">開關全部比較</button></div>
<p id="note"></p><img id="preview" alt="字型預覽"><div id="gallery" class="grid" hidden></div>
<aside><p>三款新候選均核對OFL 1.1。像素字由原版字模放大，部分標點沿現有字型；HD現有英文是Noto Serif。粉圓已是正式選項。原始字距、安全矩形與新偏好仍需正式接入後驗證，本頁不是功能完成或原版對拍證據。</p></aside>
<p><a href="receipt.json">來源、授權、字模差分與畫格雜湊</a></p><script>const info='''+data+''';const font=document.querySelector('#font'),scene=document.querySelector('#scene'),preview=document.querySelector('#preview'),gallery=document.querySelector('#gallery');function refresh(){preview.src=font.value+'-'+scene.value+'.png';document.querySelector('#note').textContent=info.notes[font.value];gallery.innerHTML='';for(const [id,label]of Object.entries(info.labels)){const box=document.createElement('div'),p=document.createElement('p'),im=document.createElement('img');p.textContent=label;im.src=id+'-'+scene.value+'.png';im.alt=label;box.append(p,im);gallery.append(box)}}font.onchange=scene.onchange=refresh;document.querySelector('#all').onclick=()=>gallery.hidden=!gallery.hidden;refresh();</script></html>'''
(out/'index.html').write_text(page)
print('PROTOTYPE COMPLETE', len(pictures), 'screenshots', flush=True)
