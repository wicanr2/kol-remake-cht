#!/usr/bin/env python3
"""Docker 內從固定來源重建三平台純 EGA／EGA＋HD 完整版。"""
import argparse
import datetime
import hashlib
import json
import os
from pathlib import Path
import plistlib
import re
import shutil
import subprocess
import tempfile
import wave
import zipfile

from make_macos_icon import make_icns
from verify_packages import verify_macos_app

ROOT = Path('/src')
RESOURCE_BASELINE = ROOT / 'docs/verification/release-v1.0.3-20261017/build-inputs.json'
APPIMAGE_RUNTIME = Path('/opt/runtime-x86_64')
APPIMAGE_RUNTIME_SHA256 = '1cc49bcf1e2ccd593c379adb17c9f85a36d619088296504de95b1d06215aebbf'
FULL_THEMES = ('ega', 'ega-hd')
FULL_PLATFORMS = {
    'windows-amd64': ('kol.exe', '.zip'),
    'linux-x86_64': ('kol', '.AppImage'),
    'macos-universal': ('kol-macos', '.zip'),
}

LINUX_APP_RUN = '''#!/bin/sh
HERE="$(dirname "$(readlink -f "$0")")"
KOL_LAUNCH_DIR="$(pwd -P)" || exit 1
export KOL_LAUNCH_DIR
if [ -n "${KOL_DATA_DIR:-}" ]; then cd "$KOL_DATA_DIR" || exit 1; else cd "$HERE" || exit 1; fi
exec "$HERE/usr/bin/kol" "$@"
'''


def sha(path):
    with path.open('rb') as stream:
        return hashlib.file_digest(stream, 'sha256').hexdigest()


def write(path, value):
    path.write_text(json.dumps(value, ensure_ascii=False, indent=2) + '\n')


def program_inputs(root):
    result = {str(p.relative_to(root)): sha(p) for d in ('cmd', 'internal')
              for p in sorted((root / d).rglob('*.go'))}
    result.update({n: sha(root / n) for n in ('go.mod', 'go.sum')})
    # 工具列及可選遊戲字模編入執行檔，須與Go來源一起接受驗收及追蹤。
    for family in ('toolbarfont', 'roundedfont', 'englishfont'):
        result.update({str(p.relative_to(root)): sha(p)
                       for p in sorted((root / 'internal/game' / family).iterdir()) if p.is_file()})
    return result


def select_resources(resources, theme):
    return [r for r in resources if theme == 'ega-hd' or not r['path'].startswith('assets/hd/')]


def resource_inputs(baseline, theme='ega-hd'):
    rows = []
    expected_resources = select_resources(json.loads(baseline.read_text())['resources'], theme)
    for old in expected_resources:
        path = ROOT / old['path']
        row = dict(path=old['path'], bytes=path.stat().st_size, sha256=sha(path))
        # 已登記的型別化資料可更新，例如重生城鎮英文。其餘舊素材沿用已驗雜湊。
        if path.parent != ROOT / 'assets/original-derived-data' or path.suffix != '.json':
            assert row == old, path
        rows.append(row)

    icon_root = ROOT / 'assets/item-icons'
    manifest_path = icon_root / 'manifest.json'
    manifest = json.loads(manifest_path.read_text())
    assert manifest['schema'] == 'kol-item-icons/1' and manifest['status'] == 'ASSETS_VALIDATED'
    expected = {
        icon_root / 'catalog.json': manifest['coverage']['catalog_sha256'],
        icon_root / 'source.json': manifest['source_sha256'],
    }
    for sheet in manifest['sheets']:
        path = ROOT / sheet['file']
        assert path.parent == icon_root and path.suffix == '.png' and path not in expected, path
        expected[path] = sheet['sha256']
    rows.append(dict(path=str(manifest_path.relative_to(ROOT)), bytes=manifest_path.stat().st_size,
                     sha256=sha(manifest_path)))
    for path, digest in sorted(expected.items()):
        assert sha(path) == digest, path
        rows.append(dict(path=str(path.relative_to(ROOT)), bytes=path.stat().st_size, sha256=digest))
    return rows


def package_document_paths():
    paths = ['LICENSE', 'internal/game/toolbarfont/OFL.txt', 'internal/game/toolbarfont/source.json',
             'internal/game/roundedfont/source.json', 'internal/game/englishfont/source.json',
             'docs/i18n', 'docs/manual', 'docs/re/title-sequence.json',
             'docs/re/town-inn-sample.json', 'docs/re/town-outdoor-sample.json',
             'docs/re/ida-fingerprints/KOLBOOK-character-writer-summary.json']
    paths.extend(str(path.relative_to(ROOT)) for path in sorted((ROOT / 'internal/game/englishfont').glob('OFL-*.txt')))
    return paths


def stage_resources(base, selected):
    for name in package_document_paths():
        source, dest = ROOT / name, base / name
        dest.parent.mkdir(parents=True, exist_ok=True)
        if source.is_dir():
            shutil.copytree(source, dest)
        else:
            shutil.copy2(source, dest)
    for row in selected:
        dest = base / row['path']
        dest.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(ROOT / row['path'], dest)


def prepare(args):
    assert not args.out.exists(), '拒絕覆寫交付'
    proof_path = args.acceptance or ROOT / 'docs/verification/windows-memory-20261017/receipt.json'
    proof = json.loads(proof_path.read_text())
    assert proof['status'] == 'PASS'
    program = program_inputs(ROOT)
    accepted_program = proof.get('program_inputs')
    if accepted_program is None:
        source = proof_path.parent / 'program-inputs.json'
        assert sha(source) == proof['artifacts']['program-inputs.json'], '驗收來源清冊雜湊不符'
        accepted_program = json.loads(source.read_text())['program']
    assert program == accepted_program, '正式程式已改變，須重新驗收'
    resources = resource_inputs(RESOURCE_BASELINE)
    args.out.mkdir()
    for name in ('full', 'release', 'promo', 'smoke'):
        (args.out / name).mkdir()
    args.work.mkdir()
    write(args.out / 'build-inputs.json', dict(version=args.version, source_commit=args.git_head,
          program_inputs=program, acceptance_receipt=str(proof_path.relative_to(ROOT)),
          acceptance_sha256=sha(proof_path), resources=resources,
          resource_baseline_sha256=sha(RESOURCE_BASELINE), full_only=True))
    print('PREPARED', len(program), len(resources), flush=True)


def run(command, **kwargs):
    return subprocess.run(list(map(str, command)), check=True, timeout=600, **kwargs)


def instructions(version, theme, platform, language='zh-Hant'):
    zh_launch, en_launch, save = {
        'windows-amd64': (
            '解壓後開啟 kol.exe。雙擊啟動的日誌 kol.log 與存檔放在同一目錄。',
            'Extract the ZIP, then open kol.exe. If launched by double-clicking, kol.log is written beside the save.',
            r'%AppData%\kol-remake-cht\save.dat',
        ),
        'linux-x86_64': (
            '用 chmod +x 賦予 AppImage 執行權限後開啟。系統無 FUSE 時加上 --appimage-extract-and-run。',
            'Make the AppImage executable with chmod +x, then run it. If FUSE is unavailable, add --appimage-extract-and-run.',
            '$XDG_CONFIG_HOME/kol-remake-cht/save.dat',
        ),
        'macos-universal': (
            '解壓後開啟「武士傳說.app」。支援 Apple Silicon 及 Intel，需 macOS 11 以上。',
            'Extract the ZIP, then open 武士傳說.app. Requires macOS 11 or later on Intel or Apple Silicon.',
            '~/Library/Application Support/kol-remake-cht/save.dat',
        ),
    }[platform]
    if language == 'en':
        artwork = ('This edition includes EGA artwork. F11 reports that HD artwork is unavailable.'
                   if theme == 'ega' else
                   'Press F11 to switch between original and HD artwork. The first HD switch may take a moment.')
        fallback = (' If XDG_CONFIG_HOME is unset, use ~/.config/kol-remake-cht/save.dat.'
                    if platform == 'linux-x86_64' else '')
        return f'''Knights of Legend {version} ({'EGA' if theme == 'ega' else 'EGA + HD'} full edition)
{en_launch}
The game data is included. {artwork}

The game uses your system language on first launch. Press F2 to change it while playing.
Press F1 for shortcuts, F3 for the font and F4 for text size. F7 pauses the game.
F8 opens combat assists, F9 toggles music, F10 opens display settings and F12 hides or restores the toolbar.
Temporary combat assists reset at launch. Repeat shot, fast out of contact, and target ring speed are saved.
Choose target ring playback at 1x, 1.5x, or 2x on the F8 toolbar. It defaults to 1x.
Boost the current speaker or the whole party outside combat. Changes to attributes, learned skills and gold persist after saving at an inn.
The soundtrack is on by default. Toolbar preferences are stored in toolbar.json.
Use arrow keys to move, comma and period to select icons, Enter to confirm, Esc to go back and Ctrl+Q to quit.
Press 1 through 6 to pick a party member on the character and equipment screens.

Stay at an inn to save. The game resumes your save when reopened.
The default save is {save}.{fallback}
At the start of a battle round, press F5 or choose Save battle from F8 before giving the first available party member a command.
Battle progress is saved in save.dat.battle.json. A newer inn save takes priority at startup.
Use -load "path to save.dat" to load the inn save directly. To start a separate game, use -load= -save "new-save.json".

This package contains original-derived game data for local use only. Do not redistribute it.
See LICENSE for the engine terms. 繁體中文說明見 README.txt。
'''
    artwork = ('純 EGA 版按 F11 會提示缺少 HD 手繪素材。' if theme == 'ega' else
               '按 F11 在原貌與 HD 手繪之間切換。首次切換至 HD 需要等候載入，回到原貌時釋放 HD 圖片。')
    fallback = '未設定 XDG_CONFIG_HOME 時，使用 ~/.config/kol-remake-cht/save.dat。' if platform == 'linux-x86_64' else ''
    return f'''《武士傳說》{version} {'純 EGA' if theme == 'ega' else 'EGA＋HD'} 完整版
{zh_launch}
已包含遊戲資料。{artwork}
English instructions are in README.en.txt.

首次啟動使用系統語言，遊戲中可用 F2 切換。
F1 查看快捷鍵，F3 選字型，F4 調字級，F7 暫停，F8 開啟輔助，F9 切換配樂，
F10 開啟畫面設定，F12 收合或恢復工具列。
四首配樂預設開啟。
支援滑鼠及方向鍵、Tab、Enter。
臨時戰鬥輔助在啟動時重設。重複射擊、未接敵快轉與選敵圓環速度會保留。
F8 的「選敵圓環」可選 1 倍、1.5 倍及 2 倍，預設 1 倍。
可選玩家不疲勞、敵疲勞 1／2／3／6 倍及免怯戰。
角色強化可選目前發言者或全隊，永久補足屬性、已學技能或金幣下限，住宿時保存。
角色強化在戰鬥中停用。關閉輔助後，已套用的強化會保留。設定另存至 toolbar.json。
方向鍵移動及選擇選項，逗號／句號移動圖示白框，Enter 執行，Esc 返回，Ctrl+Q 離開。
地圖方向鍵可長按連走，遇到問句後須放開再按。
人物或裝備頁按 1 至 6 切換隊員。輸入名稱可用 Shift 及 Caps Lock 切換大小寫。

住宿會保存進度，重開遊戲會自動讀回。
預設存檔放在 {save}。{fallback}
每輪戰鬥開始，第一位可規劃隊員還沒選指令時，可按 F5 或在 F8 工具列選「戰鬥存檔」。
戰鬥續玩點另存成 save.dat.battle.json。旅店存檔更新後，重開會先讀取較新的旅店進度。
要直接讀取旅店的存檔，可用 -load "save.dat 的路徑"。另開新遊戲請用 -load= -save "new-save.json"。

含原作衍生資料，限本機使用，請勿散布。引擎授權見 LICENSE。
'''


def package_readmes(version, theme, platform):
    return {name: instructions(version, theme, platform, language).replace('\n', '\r\n').encode('utf-8-sig')
            for name, language in (('README.txt', 'zh-Hant'), ('README.en.txt', 'en'))}


def make_icon(icon):
    run(['convert', '-size', '256x256', 'xc:#140606', '-fill', '#c8992e', '-draw',
         'polygon 128,18 220,60 220,140 128,238 36,140 36,60', '-strip', icon])


def stage_linux_launcher(base, icon):
    (base / 'AppRun').write_text(LINUX_APP_RUN)
    (base / 'AppRun').chmod(0o755)
    (base / 'kol.desktop').write_text('[Desktop Entry]\nType=Application\nName=武士傳說\n'
        'Exec=AppRun\nIcon=kol\nCategories=Game;RolePlaying;\nTerminal=false\n')
    shutil.copy2(icon, base / 'kol.png')
    shutil.copy2(icon, base / '.DirIcon')


def write_full_manifest(base, staged, version, platform, theme, selected):
    rows = [dict(path=str(p.relative_to(staged)), bytes=p.stat().st_size, sha256=sha(p))
            for p in sorted(staged.rglob('*')) if p.is_file()]
    write(base / 'manifest.json', dict(schema='kol-full-variant/1', version=version,
          platform=platform, graphics=theme, bundle='full', local_only=True,
          resource_files=len(selected), files=rows))


def make_appimage(target, staged, date, log):
    assert sha(APPIMAGE_RUNTIME) == APPIMAGE_RUNTIME_SHA256, 'AppImage runtime 雜湊不符'
    epoch = int(datetime.datetime(*date, tzinfo=datetime.timezone.utc).timestamp())
    env = os.environ.copy()
    # mksquashfs 4.5.1 拒絕同時使用 SOURCE_DATE_EPOCH 與明確的時間選項。
    env.pop('SOURCE_DATE_EPOCH', None)
    with tempfile.TemporaryDirectory(prefix='kol-appimage-', dir=target.parent) as tmp:
        squash = Path(tmp) / 'data.squashfs'
        run(['mksquashfs', staged, squash, '-noappend', '-comp', 'gzip', '-processors', '2',
             '-mkfs-time', str(epoch), '-all-time', str(epoch), '-all-root'],
            env=env, stdout=log, stderr=subprocess.STDOUT)
        image = Path(tmp) / target.name
        with image.open('wb') as stream:
            for source in (APPIMAGE_RUNTIME, squash):
                with source.open('rb') as src:
                    shutil.copyfileobj(src, stream, 1 << 20)
        image.chmod(0o755)
        target.hardlink_to(image)


def make_zip(target, staged, stem, date):
    with zipfile.ZipFile(target, 'w', compression=zipfile.ZIP_DEFLATED, compresslevel=6, allowZip64=True) as z:
        for p in sorted(staged.rglob('*')):
            if not p.is_file():
                continue
            info = zipfile.ZipInfo(stem + '/' + str(p.relative_to(staged)), (*date, 0, 0, 0))
            info.compress_type = zipfile.ZIP_DEFLATED
            info.external_attr = (0o100755 if p.stat().st_mode & 0o111 else 0o100644) << 16
            with z.open(info, 'w', force_zip64=True) as dest, p.open('rb') as source:
                shutil.copyfileobj(source, dest, 1 << 20)


def package_path(version, theme, platform):
    suffix = FULL_PLATFORMS[platform][1]
    return Path('full', theme, f'kol-{version}-full-{theme}-{platform}{suffix}')


def assemble(args):
    inputs = json.loads((args.out / 'build-inputs.json').read_text())
    assert inputs['program_inputs'] == program_inputs(ROOT)
    assert inputs['resource_baseline_sha256'] == sha(RESOURCE_BASELINE)
    assert inputs['resources'] == resource_inputs(RESOURCE_BASELINE), '準備後素材已改變'
    binaries = {p: args.work / name for p, (name, _) in FULL_PLATFORMS.items()}
    for path in binaries.values():
        assert path.is_file()
    inputs['binaries'] = {p: dict(bytes=b.stat().st_size, sha256=sha(b)) for p, b in binaries.items()}
    write(args.out / 'build-inputs.json', inputs)
    date = datetime.datetime.strptime(args.version[-8:], '%Y%m%d').timetuple()[:3]
    icon = args.work / 'kol.png'
    make_icon(icon)
    packages = []
    for theme in FULL_THEMES:
        selected = select_resources(inputs['resources'], theme)
        for platform, binary in binaries.items():
            target = args.out / package_path(args.version, theme, platform)
            stem = target.stem
            with tempfile.TemporaryDirectory(prefix='kol-full-', dir='/tmp') as tmp:
                staged = Path(tmp) / stem
                staged.mkdir()
                base = staged
                if platform == 'macos-universal':
                    contents = staged / '武士傳說.app/Contents'
                    base = contents / 'Resources'
                    (contents / 'MacOS').mkdir(parents=True)
                    base.mkdir()
                    shutil.copy2(binary, contents / 'MacOS/kol')
                    (contents / 'MacOS/kol').chmod(0o755)
                    (contents / 'Info.plist').write_bytes(plistlib.dumps(dict(
                        CFBundleName='武士傳說', CFBundleDisplayName='武士傳說', CFBundleExecutable='kol',
                        CFBundleIdentifier='tw.wicanr2.kol-remake-cht', CFBundleVersion=args.version[2:].split('-')[0],
                        CFBundleShortVersionString=args.version[2:].split('-')[0], KOLReleaseVersion=args.version,
                        CFBundlePackageType='APPL', CFBundleIconFile='kol',
                        LSMinimumSystemVersion='11.0', NSHighResolutionCapable=True)))
                    make_icns(icon, base / 'kol.icns')
                elif platform == 'linux-x86_64':
                    (base / 'usr/bin').mkdir(parents=True)
                    shutil.copy2(binary, base / 'usr/bin/kol')
                    stage_linux_launcher(base, icon)
                else:
                    shutil.copy2(binary, base / 'kol.exe')
                stage_resources(base, selected)
                (base / 'VERSION').write_text(args.version + '\n')
                readmes = package_readmes(args.version, theme, platform)
                for name, content in readmes.items():
                    (base / name).write_bytes(content)
                (base / 'DO-NOT-DISTRIBUTE.txt').write_text('含原作衍生資料，僅本機保存，不得上傳或散布。\n')
                if platform == 'macos-universal':
                    for name in (*readmes, 'LICENSE', 'DO-NOT-DISTRIBUTE.txt'):
                        shutil.copy2(base / name, staged / name)
                write_full_manifest(base, staged, args.version, platform, theme, selected)
                target.parent.mkdir(exist_ok=True)
                assert not target.exists()
                if target.suffix == '.AppImage':
                    with (args.out / 'smoke' / (stem + '-squashfs.log')).open('w') as log:
                        make_appimage(target, staged, date, log)
                else:
                    make_zip(target, staged, stem, date)
                packages.append(dict(path=str(target.relative_to(args.out)), bytes=target.stat().st_size,
                    sha256=sha(target), graphics=theme, platform=platform, bundle='full',
                    resource_files=len(selected), local_only=True))
                print('PACKAGED', target.name, target.stat().st_size, flush=True)
    write(args.out / 'SHA256SUMS.json', dict(version=args.version, files=packages))
    (args.out / 'full/SHA256SUMS.txt').write_text(''.join(f"{p['sha256']}  {Path(p['path']).relative_to('full')}\n" for p in packages))


def package_index(out, version):
    raw = (out / 'SHA256SUMS.json').read_bytes()
    index = json.loads(raw)
    assert index['version'] == version, '完整版清冊版號不符'
    packages = index['files']
    expected = {(theme, platform): package_path(version, theme, platform).as_posix()
                for theme in FULL_THEMES for platform in FULL_PLATFORMS}
    listed = {(row['graphics'], row['platform']): row['path'] for row in packages}
    assert len(packages) == len(expected) and listed == expected, '完整版清冊須涵蓋三平台各兩種畫風'
    assert all(row['bundle'] == 'full' and row['local_only'] is True for row in packages), '完整版用途標記不符'
    suffixes = {suffix.lower() for _, suffix in FULL_PLATFORMS.values()}
    actual = {p.relative_to(out).as_posix() for p in (out / 'full').rglob('*')
              if p.is_file() and p.suffix.lower() in suffixes}
    assert actual == set(expected.values()), '完整版目錄與封包清冊不符'
    return packages, hashlib.sha256(raw).hexdigest()


def verified_package(out, row):
    path = out / row['path']
    assert path.stat().st_size == row['bytes'] and sha(path) == row['sha256'], f'{path.name}：大小或 SHA-256 不符'
    return path


def verify(args):
    inputs = json.loads((args.out / 'build-inputs.json').read_text())
    assert inputs['version'] == args.version, '建置清冊版號不符'
    packages, index_sha256 = package_index(args.out, args.version)
    results = []
    for row in packages:
        path = verified_package(args.out, row)
        with tempfile.TemporaryDirectory(prefix='kol-verify-') as tmp:
            root = Path(tmp)
            if path.suffix == '.AppImage':
                run([path, '--appimage-extract'], cwd=root, stdout=subprocess.DEVNULL)
                staged = root / 'squashfs-root'
                executable, base = staged / 'usr/bin/kol', staged
                assert (staged / 'AppRun').stat().st_mode & 0o111
            else:
                with zipfile.ZipFile(path) as z:
                    assert z.testzip() is None
                    names = z.namelist()
                    assert len(names) == len(set(names)), f'{path.name}：ZIP 含重複路徑'
                    if row['platform'] == 'macos-universal':
                        plist = verify_macos_app(z, path.stem)
                        assert plist['KOLReleaseVersion'] == args.version
                    z.extractall(root)
                    for info in z.infolist():
                        if not info.filename.isascii():
                            assert info.flag_bits & 0x800
                    staged = root / path.stem
                    assert set(root.iterdir()) == {staged} and staged.is_dir(), f'{path.name}：ZIP 根目錄不符'
                base = staged / '武士傳說.app/Contents/Resources' if row['platform'] == 'macos-universal' else staged
                executable = staged / '武士傳說.app/Contents/MacOS/kol' if row['platform'] == 'macos-universal' else staged / 'kol.exe'
            assert sha(executable) == inputs['binaries'][row['platform']]['sha256']
            manifest_path = base / 'manifest.json'
            manifest = json.loads(manifest_path.read_text())
            assert (manifest['schema'] == 'kol-full-variant/1' and manifest['version'] == args.version and
                    manifest['graphics'] == row['graphics'] and manifest['platform'] == row['platform'] and
                    manifest['bundle'] == row['bundle'] and manifest['local_only'] is True), f'{path.name}：內部清冊標記不符'
            assert (base / 'VERSION').read_text().strip() == args.version
            assert (base / 'LICENSE').read_bytes() == (ROOT / 'LICENSE').read_bytes()
            for name in package_document_paths():
                if name.startswith('internal/game/englishfont/'):
                    assert sha(base / name) == inputs['program_inputs'][name], name
            readmes = package_readmes(args.version, row['graphics'], row['platform'])
            listed = {item['path'] for item in manifest['files']}
            for name, content in readmes.items():
                path_in_package = (base / name).relative_to(staged).as_posix()
                assert path_in_package in listed and (base / name).read_bytes() == content, name
                if row['platform'] == 'macos-universal':
                    assert name in listed and (staged / name).read_bytes() == content, name
            assert len(listed) == len(manifest['files']), f'{path.name}：內部清冊含重複路徑'
            actual = {p.relative_to(staged).as_posix() for p in staged.rglob('*')
                      if p.is_file() and p != manifest_path}
            assert listed == actual, f'{path.name}：內部清冊與檔案不符，差異 {sorted(listed ^ actual)[:5]}'
            for item in manifest['files']:
                p = staged / item['path']
                assert p.stat().st_size == item['bytes'] and sha(p) == item['sha256'], item['path']
            assert (base / 'assets/hd').exists() == (row['graphics'] == 'ega-hd')
            selected = [r for r in inputs['resources'] if row['graphics'] == 'ega-hd' or not r['path'].startswith('assets/hd/')]
            assert len(selected) == row['resource_files'] == manifest['resource_files']
            for item in selected:
                assert sha(base / item['path']) == item['sha256']
            assert not [p for p in staged.rglob('*') if p.is_file() and p.suffix.lower() in ('.pdf', '.wav', '.dat', '.rom')]
            results.append(dict(package=path.name, status='PASS', manifest_files=len(manifest['files']),
                resource_files=len(selected), hashes_checked=True, binary_hash_verified=True))
        print('VERIFIED', path.name, flush=True)
    write(args.out / 'smoke/package-content.json', dict(status='PASS', version=args.version,
          package_index_sha256=index_sha256, packages=results))


def finish(args):
    import numpy as np
    from PIL import Image
    inputs = json.loads((args.out / 'build-inputs.json').read_text())
    assert inputs['program_inputs'] == program_inputs(ROOT)
    content = json.loads((args.out / 'smoke/package-content.json').read_text())
    packages, index_sha256 = package_index(args.out, args.version)
    assert (content['status'] == 'PASS' and content['version'] == args.version and
            content.get('package_index_sha256') == index_sha256 and
            len(content['packages']) == len(packages)), '封包清冊已改變，須重新驗收'
    for row in packages:
        verified_package(args.out, row)
    runtimes = {}
    for platform in ('linux', 'windows'):
        report = json.loads((args.work / (platform + '-runtime.json')).read_text())
        assert report['status'] == 'PASS' and report['version'] == args.version
        assert 'oom_kill 0' in report['memory_events'] and len(report['runs']) == 2
        runtimes[platform] = report
    comparisons = []
    for theme in ('ega', 'ega-hd'):
        left = args.work / ('linux-' + theme + '-flow')
        right = args.work / ('windows-' + theme + '-flow')
        paths = sorted(left.glob('*.png'))
        assert len(paths) == 6 and [p.name for p in paths] == sorted(p.name for p in right.glob('*.png'))
        for p in paths:
            a, b = np.asarray(Image.open(p).convert('RGB')), np.asarray(Image.open(right / p.name).convert('RGB'))
            assert a.shape == b.shape
            maximum = int(np.max(np.abs(a.astype(np.int16) - b.astype(np.int16))))
            assert maximum <= (0 if theme == 'ega' else 1), (theme, p.name, maximum)
            comparisons.append(dict(graphics=theme, frame=p.name, maximum=maximum,
                linux_sha256=sha(p), windows_sha256=sha(right / p.name)))
        for suffix in ('-trace.json', '-text.jsonl'):
            assert (args.work / ('linux-' + theme + suffix)).read_bytes() == (args.work / ('windows-' + theme + suffix)).read_bytes(), suffix
        text = (args.work / ('linux-' + theme + '-text.jsonl')).read_text()
        drawn = {json.loads(line)['text'] for line in text.splitlines() if line}
        assert {'目錄', '建立角色', '新角色', '人類'} <= drawn, '流程缺少預期中文'
        # HD 書封中文先由 DrawNativeSubtitle 繪製，不進點陣 f.Draw 紀錄。
        if theme == 'ega':
            assert '武士傳說' in drawn
    mac = {}
    architecture = (args.work / 'macos-architectures.txt').read_text()
    assert 'arm64' in architecture and 'x86_64' in architecture
    for arch in ('arm64', 'x86_64'):
        load = (args.work / f'macos-{arch}-load.txt').read_text()
        libs = (args.work / f'macos-{arch}-libs.txt').read_text()
        minimum = subprocess.run(
            ['awk', '-v', f'arch={arch}', '-f', str(Path(__file__).with_name('verify_macos_target.awk'))],
            input=load, text=True, stdout=subprocess.PIPE, check=True,
        ).stdout.strip()
        if arch == 'arm64':
            assert 'LC_CODE_SIGNATURE' in load
        dependencies = [line.strip().split()[0] for line in libs.splitlines()[1:] if line.strip()]
        assert dependencies and all(n.startswith(('/usr/lib/', '/System/Library/')) for n in dependencies)
        mac[arch] = dict(minimum=minimum, code_signature_present='LC_CODE_SIGNATURE' in load, dependencies=dependencies)
    with wave.open(str(args.work / 'smoke/windows-audio.wav'), 'rb') as f:
        assert f.getnchannels() == 2 and f.getframerate() == 44100 and f.getsampwidth() == 2
        samples = np.frombuffer(f.readframes(f.getnframes()), dtype='<i2')
    peak = int(np.max(np.abs(samples.astype(np.int32))))
    assert 100 < peak < 32767
    assert not np.any(samples[-88200:]), '退出後仍有音訊'
    audio = dict(seconds=len(samples)/88200, peak=peak, non_silent=True, last_second_silent=True,
                 sha256=sha(args.work / 'smoke/windows-audio.wav'), human_relisten=False)
    write(args.work / 'comparisons.json', dict(status='PASS', frames=comparisons, text_and_model_equal=True))
    write(args.work / 'macos-structure.json', dict(status='PASS', architectures=mac, real_machine=False))
    write(args.work / 'audio-check.json', audio)
    receipt = dict(schema='kol-full-repack/1', status='PASS', verified_on=args.version[-8:-4]+'-'+args.version[-4:-2]+'-'+args.version[-2:],
        version=args.version, source_commit=inputs['source_commit'], program_inputs=inputs['program_inputs'],
        program_files=len(inputs['program_inputs']), resource_files=len(inputs['resources']),
        resources_match_prepared_manifest=True, memory_fix_reused=True, save_format_unchanged=True,
        player_feedback_fixes_included=True,
        assistance_toolbar_included='assist-toolbar-' in inputs['acceptance_receipt'],
        prior_acceptance=inputs['acceptance_receipt'], prior_acceptance_sha256=inputs['acceptance_sha256'],
        packages=packages,
        runtime=runtimes, compared_frames=len(comparisons)*2,
        ega_max=max(r['maximum'] for r in comparisons if r['graphics']=='ega'),
        hd_max=max(r['maximum'] for r in comparisons if r['graphics']=='ega-hd'),
        text_and_model_equal=True, macos=mac, macos_real_machine=False,
        windows_real_machine=False, audio=audio, publication_scope='六個完整版僅本機，未上傳；影片另有獨立驗收。',
        tools={n: sha(ROOT/'tools'/n) for n in ('repack_full_build.sh','repack_full_variants.py','verify_full_variants_runtime.py','make_macos_icon.py','verify_packages.py')})
    receipt['attachments'] = {str(p.relative_to(args.work)): dict(size=p.stat().st_size, sha256=sha(p))
        for p in sorted(args.work.rglob('*')) if p.is_file() and p.name != 'receipt.json'}
    write(args.work / 'receipt.json', receipt)
    for name in ('receipt.json', 'comparisons.json', 'macos-structure.json', 'audio-check.json', 'linux-runtime.json', 'windows-runtime.json'):
        shutil.copy2(args.work / name, args.out / 'smoke' / name)
    print('SIX FULL PACKAGES PASS', flush=True)


def main():
    assert Path('/.dockerenv').exists(), '只允許在 Docker 執行'
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('phase', choices=('prepare', 'assemble', 'verify', 'finish'))
    parser.add_argument('--version', required=True)
    parser.add_argument('--out', type=Path, required=True)
    parser.add_argument('--work', type=Path, required=True)
    parser.add_argument('--git-head')
    parser.add_argument('--acceptance', type=Path, help='已通過且鎖定程式來源的驗收收據')
    args = parser.parse_args()
    assert re.fullmatch(r'v\.\d+\.\d+\.\d+-\d{8}', args.version)
    globals()[args.phase](args)


if __name__ == '__main__':
    main()
