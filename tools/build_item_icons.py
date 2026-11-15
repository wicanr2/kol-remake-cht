#!/usr/bin/env python3
"""將已審查的生成圖稿轉為原貌／HD小圖，不改物品資料。

Docker 內執行：python3 tools/build_item_icons.py
輸入與完整生成提示：assets/item-icons/source.json。
只做可重現的裁格、縮圖、色盤轉換及透明邊界驗證，不生成新內容。
"""
from pathlib import Path
import hashlib
import json

from PIL import Image, __version__ as pillow_version

ROOT = Path(__file__).resolve().parents[1]
DEST = ROOT / 'assets/item-icons'
EGA = [
    (0, 0, 0), (0, 0, 170), (0, 170, 0), (0, 170, 170),
    (170, 0, 0), (170, 0, 170), (170, 85, 0), (170, 170, 170),
    (85, 85, 85), (85, 85, 255), (85, 255, 85), (85, 255, 255),
    (255, 85, 85), (255, 85, 255), (255, 255, 85), (255, 255, 255),
]


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def row_cuts(alpha, columns, rows, x_cuts=None):
    """每欄找實際透明間隔；生成圖不保證精確等高。找不到就拒絕裁圖。"""
    result = []
    width, height = alpha.size
    for col in range(columns):
        left, right = ((x_cuts[col], x_cuts[col+1]) if x_cuts else
                       (width * col // columns, width * (col + 1) // columns))
        region = alpha.crop((left, 0, right, height))
        occupied = [region.crop((0, y, right-left, y+1)).getbbox() is not None
                    for y in range(height)]
        cuts = [0]
        for row in range(1, rows):
            expected = height * row // rows
            radius = height // rows // 3
            candidates = [y for y in range(expected-radius, expected+radius+1)
                          if y > cuts[-1] and not any(occupied[y-2:y+3])]
            assert candidates, f'第{col+1}欄第{row}列找不到安全透明間隔'
            cuts.append(min(candidates, key=lambda y: abs(y-expected)))
        cuts.append(height)
        result.append(cuts)
    return result


def convert(sheet):
    source = ROOT / sheet['file']
    assert sha(source) == sheet['sha256'], f'圖稿雜湊改變：{source}'
    with Image.open(source) as opened:
        assert opened.mode == 'RGBA', f'缺透明通道：{source}'
        image = opened.copy()
    columns, rows = sheet['grid']
    assert columns * rows == len(sheet['items'])
    strong = image.getchannel('A').point(lambda a: 255 if a >= 128 else 0)
    assert strong.getextrema() == (0, 255)
    # 生成圖的欄距也可能偏移。先找整張圖實際透明欄，再逐欄找透明列。
    # 不放寬「物件必須完整」的條件，也不以等分裁切掩蓋缺件。
    x_cuts = row_cuts(strong.transpose(Image.Transpose.TRANSPOSE), 1, columns)[0]
    cuts = row_cuts(strong, columns, rows, x_cuts)
    native = 32 if sheet['theme'] == 'original' else 128
    inner = 28 if sheet['theme'] == 'original' else 112
    resample = Image.Resampling.NEAREST if native == 32 else Image.Resampling.LANCZOS
    atlas = Image.new('RGBA', (columns*native, rows*native))
    entries = []
    palette = Image.new('P', (1, 1))
    palette.putpalette([v for c in EGA for v in c] + [0] * (768-48))
    for index, item in enumerate(sheet['items']):
        row, col = divmod(index, columns)
        rect = (x_cuts[col], cuts[col][row], x_cuts[col+1], cuts[col][row+1])
        mask = strong.crop(rect)
        bbox = mask.getbbox()
        assert bbox and mask.histogram()[255] > 100, f'物件缺失：{item}'
        # 每格至少留一個來源像素，防止將相鄰物品截進來。
        assert bbox[0] > 0 and bbox[1] > 0 and bbox[2] < mask.width and bbox[3] < mask.height, \
            f'來源物件碰到裁格邊：{item}'
        crop = image.crop(rect).crop(bbox)
        scale = inner / max(crop.size)
        size = tuple(max(1, round(v*scale)) for v in crop.size)
        crop = crop.resize(size, resample)
        if native == 32:
            alpha = crop.getchannel('A').point(lambda a: 255 if a >= 128 else 0)
            crop = crop.convert('RGB').quantize(palette=palette, dither=Image.Dither.NONE).convert('RGBA')
            crop.putalpha(alpha)
        x = col*native+(native-crop.width)//2
        y = row*native+(native-crop.height)//2
        atlas.paste(crop, (x, y))
        entries.append(dict(id=item, source_rect=rect, source_bbox=bbox,
                            rect=[col*native, row*native, native, native]))
    path = DEST / (sheet['id'] + '.png')
    atlas.save(path)
    with Image.open(path) as check:
        assert check.size == atlas.size and check.mode == 'RGBA'
        for entry in entries:
            x, y, w, h = entry['rect']
            icon = check.crop((x, y, x+w, y+h))
            bbox = icon.getchannel('A').getbbox()
            assert bbox and min(bbox[:2]) >= 1 and bbox[2] < w and bbox[3] < h
            if native == 32:
                assert set(icon.getchannel('A').getdata()) <= {0, 255}
                assert {px[:3] for px in icon.getdata() if px[3]} <= set(EGA)
    return dict(id=sheet['id'], theme=sheet['theme'], file=str(path.relative_to(ROOT)),
                sha256=sha(path), source=sheet['file'], source_sha256=sheet['sha256'],
                native_size=native, size=atlas.size, items=entries)


def main():
    config = DEST / 'source.json'
    source = json.loads(config.read_text())
    assert source['schema'] == 'kol-generated-item-icons-source/1'
    ids = [s['id'] for s in source['sheets']]
    assert len(ids) == len(set(ids))
    sheets = [convert(sheet) for sheet in source['sheets']]
    by_theme = {theme: {item['id'] for sheet in sheets if sheet['theme'] == theme
                        for item in sheet['items']} for theme in ('original', 'hd')}
    assert by_theme['original'] == by_theme['hd'], '兩種主題的物品不一致'
    catalog_file = DEST / 'catalog.json'
    catalog = json.loads(catalog_file.read_text()) if catalog_file.exists() else None
    coverage = None
    if catalog:
        names = [m['name'] for m in catalog['mappings']]
        assert len(names) == len(set(names)), '映射名稱重複'
        assert all(m['icon'] in by_theme['original'] for m in catalog['mappings']), '映射指向不存在圖像'
        assert not set(names) & set(catalog['unmapped']), '同名同時已映射與未映射'
        coverage = dict(mapped_names=len(names), pending_names=catalog['unmapped'],
                        unique_designs=len(by_theme['original']),
                        catalog_sha256=sha(catalog_file))
    report = dict(schema='kol-item-icons/1', status='ASSETS_VALIDATED',
                  limits='素材轉換與邊界驗證；遊戲接入及抽驗範圍另見docs/spec/046-item-icons.md，不代表原版外觀或全部物品可取得。',
                  tool='tools/build_item_icons.py', tool_sha256=sha(Path(__file__)),
                  pillow_version=pillow_version, source_sha256=sha(config),
                  original_palette=EGA, coverage=coverage, sheets=sheets)
    (DEST / 'manifest.json').write_text(json.dumps(report, ensure_ascii=False, indent=2)+'\n')
    print('PASS', len(sheets), 'sheets;', sum(len(s['items']) for s in sheets), 'icons')


if __name__ == '__main__':
    main()
