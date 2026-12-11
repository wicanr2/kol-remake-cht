#!/usr/bin/env python3
"""Docker限定：固定OFL來源烘成英文PNG；執行期不讀TTF。"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess

from PIL import Image, ImageDraw, ImageFont

p = argparse.ArgumentParser(description=__doc__)
p.add_argument('--root', type=Path, required=True)
p.add_argument('--sources', type=Path, required=True)
a = p.parse_args()
assert Path('/.dockerenv').exists()
dest = a.root/'internal/game/englishfont'
assert dest.parent.stat().st_uid == os.getuid()
dest.mkdir(exist_ok=True)
sha = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
records = json.loads((a.sources/'font-sources.json').read_text())
chars = {chr(c) for c in range(32, 127)}
chars.update(ch for ch in json.loads((a.root/'assets/hd/first-slice/interface/font-atlas.json').read_text())['glyphs']
             if 0x20 <= ord(ch) <= 0x2ff or 0x2000 <= ord(ch) <= 0x206f)
fonts, provenance = [], []
for record in records:
    name = record['family']; path = a.sources/name/record['ttf']
    assert sha(path) == record['files'][record['ttf']]['sha256']
    face = ImageFont.truetype(str(path), 64)
    try: axes = face.get_variation_axes()
    except OSError: axes = []
    settings, values = [], []
    for axis in axes:
        title = axis['name'].decode() if isinstance(axis['name'], bytes) else axis['name']
        v = 400 if title.lower() == 'weight' else 18 if title.lower() == 'optical size' else axis['default']
        v = max(axis['minimum'], min(axis['maximum'], v))
        settings.append(dict(axis=title, value=v)); values.append(v)
    if values: face.set_variation_by_axes(values)
    ranges = subprocess.check_output(['fc-query', '--format', '%{charset}', str(path)], text=True).split()
    coverage = [(int(s.split('-')[0], 16), int(s.split('-')[-1], 16)) for s in ranges]
    glyphs, fallback = [], []
    for ch in sorted(chars):
        if not any(lo <= ord(ch) <= hi for lo,hi in coverage):
            fallback.append(ord(ch)); continue
        advance = round(face.getlength(ch))
        l,t,r,b = face.getbbox(ch, anchor='ls')
        if not (0 < advance <= 96 and l+10 >= 0 and r+10 <= 96 and t+76 >= 0 and b+76 <= 96):
            fallback.append(ord(ch)); continue
        i = len(glyphs)
        glyphs.append(dict(codepoint=ord(ch), sheet_column=i%16, sheet_row=i//16, advance=advance))
    assert all(cp not in fallback for cp in range(32,127))
    image = Image.new('RGBA', (1536, ((len(glyphs)+15)//16)*96))
    draw = ImageDraw.Draw(image)
    for g in glyphs:
        draw.text((g['sheet_column']*96+10,g['sheet_row']*96+76), chr(g['codepoint']), font=face, anchor='ls', fill='white')
    image.save(dest/(name+'.png'))
    fonts.append(dict(name=name,file=name+'.png',advance=64,first_codepoint=0,glyph_count=len(glyphs),
                      cell=dict(width=96,height=96),sheet=dict(columns=16,width=image.width,height=image.height),
                      glyphs=glyphs,png_sha256=sha(dest/(name+'.png'))))
    license_path = a.sources/name/'OFL.txt'
    assert sha(license_path)==record['files']['OFL.txt']['sha256']
    shutil.copyfile(license_path,dest/('OFL-'+name+'.txt'))
    provenance.append(dict(**record,axes=settings,fallback_codepoints=fallback,png_sha256=sha(dest/(name+'.png'))))
(dest/'manifest.json').write_text(json.dumps(dict(schema='kol-font-manifest-v2',fonts=fonts),ensure_ascii=False,indent=2)+'\n')
(dest/'source.json').write_text(json.dumps(dict(sources=provenance,em_size=64,baseline=76,origin_x=10,
    generator='tools/bake_english_fonts.py',generator_sha256=sha(Path(__file__)),runtime='embedded PNG only',
    original_bitmap='reuse externally loaded book-large PNG; no original font embedded in engine'),ensure_ascii=False,indent=2)+'\n')
print('BAKED',[(f['name'],f['glyph_count']) for f in fonts],flush=True)
