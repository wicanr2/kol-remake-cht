"""從隔離快照建立僅本機 Linux AppImage；由 build_dist.sh 的容器入口呼叫。"""
import argparse
from datetime import date
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

from repack_full_variants import (
    APPIMAGE_RUNTIME, APPIMAGE_RUNTIME_SHA256, RESOURCE_BASELINE, ROOT,
    make_appimage, make_icon, package_document_paths, package_readmes,
    program_inputs, resource_inputs, run, sha,
    stage_linux_launcher, stage_resources, write, write_full_manifest,
)


def copy_program(source, program):
    for name, digest in program.items():
        original, target = ROOT / name, source / name
        assert not original.is_symlink(), f"輸入不允許符號連結：{original}"
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(original, target)
        assert sha(target) == digest, f"輸入在複製時改變：{original}"


def bundled_inputs(resources):
    inputs = {item['path']: item['sha256'] for item in resources}
    for name in package_document_paths():
        path = ROOT / name
        candidates = sorted(path.rglob('*')) if path.is_dir() else [path]
        for candidate in candidates:
            assert not candidate.is_symlink(), f"輸入不允許符號連結：{candidate}"
            if candidate.is_file():
                inputs[candidate.relative_to(ROOT).as_posix()] = sha(candidate)
    return inputs


def build(args, temporary, package_date):
    out = args.output
    owner = (os.getuid(), os.getgid())
    assert (out.stat().st_uid, out.stat().st_gid) == owner
    assert not any(p.name != ".keep" for p in out.iterdir()), "輸出必須為全新空目錄"
    theme, platform = 'ega', 'linux-x86_64'
    program = program_inputs(ROOT)
    resources = resource_inputs(RESOURCE_BASELINE, theme)
    bundled = bundled_inputs(resources)
    inputs = {**program, **bundled}

    for name in ("full", "release", "promo"):
        (out / name).mkdir()
    for name in ("release", "promo"):
        (out / name / "尚未交付.txt").write_text(
            f"版本 {args.version} 僅建立本機 Linux 完整包；本目錄尚未交付。\n")

    source = temporary / 'source'
    app = temporary / 'AppDir'
    binary = app / 'usr/bin/kol'
    copy_program(source, program)
    binary.parent.mkdir(parents=True)
    env = dict(os.environ, GOWORK='off', GOPROXY='off', GOSUMDB='off', GOTOOLCHAIN='local',
               GOENV='off', GOFLAGS='', GOOS='linux', GOARCH='amd64', CGO_ENABLED='1',
               GOCACHE=str(temporary / 'go-cache'), GOMODCACHE='/go/pkg/mod')
    with (out / "build.log").open("w") as log:
        run(['/usr/local/go/bin/go', 'build', '-mod=readonly', '-trimpath', '-buildvcs=false',
             '-ldflags', f'-X github.com/wicanr2/kol-remake-cht/internal/game.buildVersion={args.version}', '-o', binary, './cmd/kol'],
            cwd=source, env=env, stdout=log, stderr=subprocess.STDOUT)

    stage_resources(app, resources)
    for name, digest in bundled.items():
        assert sha(app / name) == digest, f"輸入在複製時改變：{name}"
    icon = temporary / 'kol.png'
    make_icon(icon)
    stage_linux_launcher(app, icon)
    (app / 'VERSION').write_text(args.version + '\n')
    (app / 'DO-NOT-DISTRIBUTE.txt').write_text('含原作衍生資料，僅本機保存，不得上傳或散布。\n')
    for name, content in package_readmes(args.version, theme, platform).items():
        (app / name).write_bytes(content)
    write_full_manifest(app, app, args.version, platform, theme, resources)
    artifact = out / 'full' / f'kol-{args.version}-full-linux-x86_64.AppImage'
    with (out / 'package.log').open('w') as log:
        make_appimage(artifact, app, (package_date.year, package_date.month, package_date.day), log)

    for name, digest in inputs.items():
        assert sha(ROOT / name) == digest, f"建置期間輸入異動：{name}"
    archive_sha256 = sha(artifact)
    write(out / 'build-inputs.json', dict(
        version=args.version, platform='linux/amd64', rights='僅本機',
        validation='待從 AppImage 執行正常玩家路徑驗收',
        binary_sha256=sha(binary), appimage_sha256=archive_sha256,
        inputs=[dict(path=name, sha256=digest) for name, digest in sorted(inputs.items())],
        resource_baseline_sha256=sha(RESOURCE_BASELINE),
        tools={APPIMAGE_RUNTIME.name: APPIMAGE_RUNTIME_SHA256,
               'mksquashfs': sha(Path(shutil.which('mksquashfs')))},
    ))
    (out / 'full/SHA256SUMS').write_text(f'{archive_sha256}  {artifact.name}\n')
    run(['python3', ROOT / 'tools/write_dist_manifest.py', '--dist', out,
         '--version', args.version, '--platform', 'linux/amd64'])
    assert all((p.stat().st_uid, p.stat().st_gid) == owner for p in out.rglob("*")), "輸出擁有權錯誤"
    print(artifact)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--version", required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    match = re.fullmatch(r"v\.[0-9]+\.[0-9]+\.[0-9]+-([0-9]{4})([0-9]{2})([0-9]{2})", args.version)
    if not match:
        parser.error("版號格式錯誤")
    try:
        package_date = date(*map(int, match.groups()))
    except ValueError:
        parser.error("版號日期錯誤")
    if not Path("/.dockerenv").exists():
        parser.error("只能在 Docker 內執行")
    with tempfile.TemporaryDirectory(prefix='kol-linux-') as temporary:
        build(args, Path(temporary), package_date)


if __name__ == "__main__":
    main()
