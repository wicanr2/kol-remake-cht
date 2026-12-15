#!/usr/bin/env python3
"""Docker限定：以 tools/record_v2_promo.py 的雙語真窗錄影合成 V2 系列繁中與英文推廣片（V2.0 起）。

每種語言一支 1920x1080、25 fps 的影片：片頭字卡、十段實錄、片尾字卡，配樂為 HD 主題曲。
版型沿用 tools/compose_update_promo.py：遊戲畫面等比放大到 900 高，下方字幕列，
左下標示錄製條件，右下標示版本。戰鬥回合段加速播放並在畫面上標示倍率。

  python3 tools/compose_v2_promo.py --root /src --out /dist/v.2.0.0-20261209 \
    --capture zh-Hant=/w/promo-zh-Hant --capture en=/w/promo-en --font <jf-openhuninn-2.1.ttf> --work /w/compose
"""
import argparse
import hashlib
import json
import math
from pathlib import Path
import re
import subprocess

import numpy as np
from PIL import Image, ImageDraw, ImageFont

W, H, FPS = 1920, 1080, 25
FONT_SHA256 = '9d5bf4932d31fe94c18cd8cfddc98bc1b14ce10f4e354c682179db290a99c825'
ORDER = ['town-inn', 'language', 'font-size', 'graphics', 'forge', 'quest-encounter',
         'battle-assists', 'battle-round', 'battle-save', 'battle-resume']
SPEED = {'battle-round': 2.5}
# 續玩段只展示重載後停在回合開頭，畫面本來就靜止。
STATIC_OK = {'battle-resume'}
# F5 後的回合存檔提示是黑底文字頁。
BLACK_OK = {'battle-save'}
TEXT = {
    'zh-Hant': dict(
        captions={
            'town-inn': '城鎮與旅店：HD 美術',
            'language': 'F2 即時切換繁體中文與英文',
            'font-size': 'F3 換字型、F4 調字級，即時套用',
            'graphics': 'F11 切換 HD 美術與原版 EGA 畫面',
            'forge': '鐵匠打造：用材料鑄造武器',
            'quest-encounter': '任務遭遇：接近營地，進入戰鬥',
            'battle-assists': 'F8 戰鬥輔助：重複射擊、未接敵快轉、選敵圓環加速',
            'battle-round': '戰鬥回合',
            'battle-save': 'F5 在回合開頭保存戰鬥',
            'battle-resume': '重新啟動，回到同一回合'},
        intro=['{label} 功能實錄', '英文介面・字型字級・鐵匠打造・戰鬥輔助・回合存檔'],
        intro_caption='{label} 功能實錄',
        end=['Windows ／ Linux ／ macOS', '純 EGA 完整版　｜　EGA＋HD 完整版', '戰鬥輔助預設關閉，可隨時於 F8 開關'],
        end_caption='三平台，純 EGA 與 EGA＋HD 兩類完整版',
        condition='受控夾具・實際鍵鼠操作',
        speed='{:g} 倍快轉'),
    'en': dict(
        captions={
            'town-inn': 'Town and inn with HD art',
            'language': 'F2 switches between Traditional Chinese and English',
            'font-size': 'F3 changes the font and F4 the text size, instantly',
            'graphics': 'F11 toggles HD art and the original EGA look',
            'forge': 'Smithing: forge weapons from materials',
            'quest-encounter': 'Quest encounter: approach the camp and fight',
            'battle-assists': 'F8 battle assists: repeat shot, fast out of contact, target ring speed',
            'battle-round': 'A battle round',
            'battle-save': 'F5 saves the battle at the start of a round',
            'battle-resume': 'Restart and continue from the same round'},
        intro=['{label} feature tour', 'English UI · fonts and text size · smithing · battle assists · round saves'],
        intro_caption='{label} feature tour',
        end=['Windows / Linux / macOS', 'EGA full edition  |  EGA+HD full edition', 'Battle assists are off by default; toggle them with F8'],
        end_caption='Three platforms, EGA and EGA+HD full editions',
        condition='Controlled fixtures · real keyboard and mouse input',
        speed='{:g}x speed'),
}

sha = lambda f: hashlib.sha256(Path(f).read_bytes()).hexdigest()


def write(path, data):
    Path(path).write_text(json.dumps(data, ensure_ascii=False, indent=2) + '\n')


def run(cmd, log=None, seconds=600):
    r = subprocess.run(list(map(str, cmd)), capture_output=True, timeout=seconds)
    if log:
        Path(log).write_bytes(r.stdout + r.stderr)
    if r.returncode:
        raise RuntimeError(r.stderr.decode(errors='replace')[-2500:])
    return r.stdout


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--root', type=Path, required=True)
    p.add_argument('--out', type=Path, required=True)
    p.add_argument('--capture', action='append', required=True, help='語言=錄影目錄')
    p.add_argument('--font', type=Path, required=True)
    p.add_argument('--work', type=Path, required=True)
    a = p.parse_args()
    assert Path('/.dockerenv').exists() and not a.work.exists()
    a.work.mkdir()
    assert sha(a.font) == FONT_SHA256
    captures = dict(item.split('=', 1) for item in a.capture)
    assert set(captures) == set(TEXT), captures
    inputs = json.loads((a.out / 'build-inputs.json').read_text())
    version = inputs['version']
    assert re.fullmatch(r'v\.2\.\d+\.\d+-\d{8}', version)
    # 片頭字卡標示主次版號，例如 v.2.1.0-20261215 為 V2.1。
    label = 'V' + '.'.join(version[2:].split('-')[0].split('.')[:2])
    for text_set in TEXT.values():
        text_set['intro'] = [line.format(label=label) for line in text_set['intro']]
        text_set['intro_caption'] = text_set['intro_caption'].format(label=label)
    binary = inputs['binaries']['linux-x86_64']['sha256']
    promo = a.out / 'promo'
    promo.mkdir(exist_ok=True)
    music_path = a.root / 'assets/audio/hd/manifest.json'
    music = json.loads(music_path.read_text())
    track = next(t for t in music['tracks'] if t['id'] == 'title')
    audio = music_path.parent / track['file']
    assert sha(audio) == track['sha256']
    summary = []
    for lang in TEXT:
        summary.append(compose(a, lang, Path(captures[lang]), version, binary, promo, audio, music, track))
    write(promo / 'metadata.json', dict(
        status='PASS', schema='kol-v2-promo/1', version=version, videos=summary,
        tool_sha256=sha(Path(__file__)), recorder_sha256=sha(a.root / 'tools/record_v2_promo.py'),
        original_parity_claimed=False,
        rights='原作衍生遊戲畫面影片，僅本機保存；配樂為本專案自製 HD 主題曲，權利見 assets/audio/hd/manifest.json'))
    print('PROMO PASS', version, [v['video'] for v in summary], flush=True)


def compose(a, lang, capture, version, binary, promo, audio, music, track):
    text_set = TEXT[lang]
    work = a.work / lang
    work.mkdir()
    out = promo / lang
    out.mkdir()
    receipt = json.loads((capture / 'receipt.json').read_text())
    assert receipt['status'] == 'PASS' and receipt['language'] == lang, (lang, receipt.get('status'))
    assert receipt['binary_sha256'] == binary, '錄影執行檔與封包不同'
    raw = {c['name']: c for c in json.loads((capture / 'chapters.json').read_text())}
    assert list(raw) == ORDER, list(raw)
    for c in raw.values():
        assert sha(capture / c['file']) == c['sha256'], c['name']

    def text(s, size, color=(244, 232, 200)):
        f = ImageFont.truetype(str(a.font), size)
        box = f.getbbox(s)
        im = Image.new('RGBA', (max(1, box[2] - box[0]), max(1, box[3] - box[1])))
        ImageDraw.Draw(im).text((-box[0], -box[1]), s, font=f, fill=(*color, 255))
        assert im.width <= W - 160 and im.height <= 150, (s, im.size)
        return im

    def centered(im, s, y, size=40, color=(244, 232, 200)):
        label = text(s, size, color)
        assert y >= 0 and y + label.height <= H
        im.alpha_composite(label, ((W - label.width) // 2, y))

    def overlay(name):
        im = Image.new('RGBA', (W, H))
        d = ImageDraw.Draw(im)
        d.rectangle((0, 934, W, H), fill=(32, 20, 20, 255))
        accent = (200, 153, 46)
        d.line((80, 936, W - 80, 936), fill=(*accent, 255), width=2)
        centered(im, text_set['captions'][name], 964, 40)
        if name in SPEED:
            im.alpha_composite(text(text_set['speed'].format(SPEED[name]), 34, accent), (48, 100))
        im.alpha_composite(text(text_set['condition'], 22, (186, 172, 145)), (80, 1038))
        tag = text(version, 22, (186, 172, 145))
        im.alpha_composite(tag, (W - tag.width - 80, 1038))
        return im

    def still(chapter, fraction):
        path = work / f'{chapter}-still.png'
        c = raw[chapter]
        run(['ffmpeg', '-y', '-v', 'error', '-ss', f'{c["seconds"] * fraction:.2f}', '-i', capture / c['file'],
             '-frames:v', '1', '-update', '1', path])
        return path

    def card(name, source, lines):
        im = Image.new('RGBA', (W, H), (32, 20, 20, 255))
        image = Image.open(source).convert('RGBA')
        image.thumbnail((1440, 900))
        im.alpha_composite(image, ((W - image.width) // 2, (H - image.height) // 2))
        im.alpha_composite(Image.new('RGBA', (W, H), (18, 8, 8, 200)))
        centered(im, '武士傳說', 260, 104, (224, 180, 82))
        centered(im, version, 410, 42)
        for i, line in enumerate(lines):
            centered(im, line, 530 + i * 90, 44 if i == 0 else 34)
        path = work / (name + '.png')
        im.convert('RGB').save(path)
        return path

    segments, timeline, now = [], [], 0.0
    plan = [dict(name='intro', seconds=5), *[dict(raw[n]) for n in ORDER], dict(name='end', seconds=6)]
    for c in plan:
        name = c['name']
        dest = work / (name + '.mp4')
        if name in ('intro', 'end'):
            source = still('town-inn', .3) if name == 'intro' else still('graphics', .5)
            path = card(name, source, text_set[name])
            duration = c['seconds']
            run(['ffmpeg', '-y', '-v', 'error', '-loop', '1', '-i', path, '-t', duration, '-r', FPS,
                 '-c:v', 'libx264', '-preset', 'veryfast', '-crf', '18', '-threads', '2', '-pix_fmt', 'yuv420p', dest])
            entry = dict(name=name, caption=text_set[name + '_caption'], section='card')
            black = []
        else:
            speed = SPEED.get(name, 1.0)
            frames = round(c['seconds'] / speed * FPS)
            duration = frames / FPS
            scaled = round(960 * 900 / c['height'] / 2) * 2
            layer = work / (name + '-overlay.png')
            overlay(name).save(layer)
            filters = (f'[0:v]setpts=(PTS-STARTPTS)/{speed:g},scale={scaled}:900:flags=lanczos,'
                       f'pad={W}:{H}:(ow-iw)/2:30:color=0x201414,fps={FPS},tpad=stop_mode=clone:stop_duration=1[v];'
                       '[v][1:v]overlay=0:0,format=yuv420p[out]')
            run(['ffmpeg', '-y', '-v', 'error', '-i', capture / c['file'], '-loop', '1', '-i', layer,
                 '-filter_complex_threads', '1', '-filter_complex', filters, '-map', '[out]', '-frames:v', frames,
                 '-an', '-c:v', 'libx264', '-preset', 'veryfast', '-crf', '18', '-threads', '2', dest],
                work / (name + '-encode.log'))
            # 只在遊戲畫面內查黑幀，外框與字幕列不能掩蓋錄影中斷。
            crop = f'crop={scaled - 20}:880:{(W - scaled) // 2 + 10}:40'
            analysis = work / (name + '-black.log')
            run(['ffmpeg', '-v', 'info', '-i', dest, '-vf', crop + ',blackdetect=d=0.1:pix_th=0.02:pic_th=0.98',
                 '-an', '-f', 'null', '-'], analysis)
            black = [list(map(float, m)) for m in re.findall(
                r'black_start:([0-9.]+) black_end:([0-9.]+) black_duration:([0-9.]+)', analysis.read_text())]
            assert not black or name in BLACK_OK, (lang, name, black)
            entry = dict(name=name, caption=text_set['captions'][name], section='capture', speed=speed,
                         source_file=c['file'], source_sha256=c['sha256'], source_seconds=c['seconds'],
                         source_height=c['height'], scaled_width=scaled, controlled=c['controlled'],
                         actions=len(c['actions']), black_intervals=black)
        segments.append(dest)
        timeline.append(dict(entry, start=round(now, 3), seconds=duration, sha256=sha(dest)))
        now += duration
        print('ENCODED', lang, name, round(duration, 2), flush=True)

    concat = work / 'concat.txt'
    concat.write_text(''.join(f"file '{s}'\n" for s in segments))
    silent = work / 'silent.mp4'
    run(['ffmpeg', '-y', '-v', 'error', '-f', 'concat', '-safe', '0', '-i', concat, '-c', 'copy', silent])
    target = promo / f'kol-{version}-promo-{lang}-1080p.mp4'
    assert not target.exists()
    run(['ffmpeg', '-y', '-v', 'error', '-i', silent, '-stream_loop', '-1', '-i', audio, '-filter_complex',
         f'[1:a]atrim=0:{now:.3f},afade=t=in:d=1.2,afade=t=out:st={now - 2:.3f}:d=2,volume=0.75[a]',
         '-map', '0:v', '-map', '[a]', '-c:v', 'copy', '-c:a', 'aac', '-b:a', '192k', '-t', f'{now:.3f}',
         '-movflags', '+faststart', target])

    probe = json.loads(run(['ffprobe', '-v', 'error', '-show_streams', '-show_format', '-of', 'json', target]))
    video = next(s for s in probe['streams'] if s['codec_type'] == 'video')
    sound = next(s for s in probe['streams'] if s['codec_type'] == 'audio')
    assert (video['width'], video['height'], video['r_frame_rate']) == (W, H, '25/1')
    assert abs(float(probe['format']['duration']) - now) < .15 and sound['sample_rate'] == '44100'
    pcm = run(['ffmpeg', '-v', 'error', '-i', target, '-map', '0:a', '-f', 's16le', '-ac', '2', 'pipe:1'])
    samples = np.frombuffer(pcm, dtype='<i2').astype(np.int32)
    peak = int(np.abs(samples).max())
    rms = float(np.sqrt(np.mean(samples.astype(float) ** 2)))
    assert 100 < peak < 32767 and rms > 20
    # 全片黑幀只能落在允許的章節內；凍結偵測只記錄，字卡與閱讀停頓本來就會觸發。
    analysis = out / 'frame-analysis.log'
    run(['ffmpeg', '-v', 'info', '-i', target, '-vf',
         'crop=1150:880:385:40,blackdetect=d=0.15:pix_th=0.02:pic_th=0.98,freezedetect=n=-70dB:d=4',
         '-an', '-f', 'null', '-'], analysis)
    allowed = [(c['start'], c['start'] + c['seconds']) for c in timeline if c['name'] in BLACK_OK]
    for start, end in re.findall(r'black_start:([0-9.]+) black_end:([0-9.]+)', analysis.read_text()):
        assert any(s - .1 <= float(start) and float(end) <= e + .1 for s, e in allowed), (lang, start, end)

    for c in timeline:
        frames = []
        for n, fraction in enumerate((.08, .3, .5, .7, .92)):
            frame = out / f'{c["name"]}-{n}.png'
            run(['ffmpeg', '-y', '-v', 'error', '-ss', f'{c["start"] + c["seconds"] * fraction:.3f}', '-i', target,
                 '-frames:v', '1', '-update', '1', frame])
            frames.append(Image.open(frame).convert('RGB').crop((385, 40, 1535, 920)).tobytes())
        if c['section'] == 'capture' and c['name'] not in STATIC_OK:
            assert len(set(frames)) > 1, ('操作章節沒有畫面變化', lang, c['name'])
    sheet = Image.new('RGB', (1920, math.ceil(len(timeline) / 4) * 270), (32, 20, 20))
    for i, c in enumerate(timeline):
        sheet.paste(Image.open(out / f'{c["name"]}-2.png').resize((480, 270)), ((i % 4) * 480, (i // 4) * 270))
    sheet.save(out / 'contact-sheet.png')
    write(out / 'chapters.json', timeline)
    write(out / 'ffprobe.json', probe)
    meta = dict(
        status='PASS', language=lang, version=version, video=target.name, video_sha256=sha(target),
        seconds=round(now, 3), fps=FPS, resolution=[W, H], binary_sha256=binary,
        recording=dict(receipt_sha256=sha(capture / 'receipt.json'), chapters_sha256=sha(capture / 'chapters.json'),
                       recorder_sha256=receipt['recorder_sha256'], seed=receipt['seed'], replay_check=receipt['replay_check']),
        audio=dict(source=str(audio.relative_to(a.root)), sha256=sha(audio), rights=music['rights'], peak=peak, rms=rms,
                   human_listening=track['human_listening'], relistened_this_run=False),
        font=dict(source='jf-openhuninn-2.1', sha256=FONT_SHA256, license='OFL-1.1'),
        speed=SPEED, static_chapters=sorted(STATIC_OK), black_allowed_chapters=sorted(BLACK_OK),
        original_parity_claimed=False, remake_capture=True, subtitle_bounds_checked=True,
        limits='受控夾具與固定種子；字卡、暫停與閱讀頁會觸發凍結偵測。平台真機範圍未擴大。')
    write(out / 'metadata.json', meta)
    return dict(language=lang, video=target.name, sha256=meta['video_sha256'], seconds=meta['seconds'])


if __name__ == '__main__':
    main()
