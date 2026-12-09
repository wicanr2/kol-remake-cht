#!/usr/bin/env python3
"""Capture the current README gallery from the Linux game window and scene renderer."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile
import time

from PIL import Image, ImageGrab, ImageOps


ROOT = Path(__file__).resolve().parent.parent
DISPLAY = ":97"
KEYS = {"R": "Right", "L": "Left", "U": "Up", "D": "Down",
        "RET": "Return", "SPACE": "space", ">": "period", "<": "comma"}


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def read(path):
    return json.loads(path.read_text())


def write(path, data):
    path.write_text(json.dumps(data, ensure_ascii=False, indent=2) + "\n")


class Gallery:
    def __init__(self, binary, fixtures, output, temp):
        self.binary, self.fixtures, self.output, self.temp = binary, fixtures, output, temp
        self.env = dict(os.environ, DISPLAY=DISPLAY, LIBGL_ALWAYS_SOFTWARE="1")
        self.frames = {}
        self.runs = {}

    def xdo(self, *args):
        return subprocess.check_output(["xdotool", *map(str, args)], env=self.env,
                                       stderr=subprocess.DEVNULL, text=True).strip()

    def wait(self, predicate, seconds=16):
        until = time.monotonic() + seconds
        while time.monotonic() < until:
            if self.game.poll() is not None:
                break
            if predicate():
                return
            time.sleep(.07)
        raise RuntimeError(self.log.read_text()[-4000:])

    def window_ready(self):
        try:
            self.window = self.xdo("search", "--onlyvisible", "--name", "武士傳說").splitlines()[0]
        except (subprocess.CalledProcessError, IndexError):
            return False
        return True

    def event(self, key, marker):
        offset = self.log.stat().st_size
        self.xdo("keydown", "--window", self.window, key)
        try:
            self.wait(lambda: marker in self.log.read_bytes()[offset:])
        finally:
            self.xdo("keyup", "--window", self.window, key)
        self.actions.append(key)
        time.sleep(.1)

    def play(self, tokens):
        for token in tokens.split():
            self.event(KEYS.get(token, token), f"token=[{token}]".encode())

    def toolbar(self, key):
        offset = self.log.stat().st_size
        self.event(key, b"display action=")
        self.wait(lambda: b"toolbar-frame " in self.log.read_bytes()[offset:])
        report = self.log.read_bytes()[offset:]
        if key == "Escape" and b"header=48" in report:
            self.wait(lambda: b"toolbar-input-ready" in self.log.read_bytes()[offset:])

    def click(self, x, y):
        self.xdo("mousemove", "--window", self.window, x, y)
        offset = self.log.stat().st_size
        self.xdo("mousedown", 1)
        try:
            self.wait(lambda: b"toolbar-frame " in self.log.read_bytes()[offset:])
        finally:
            self.xdo("mouseup", 1)
        if b"display action=live-choice " in self.log.read_bytes()[offset:]:
            self.wait(lambda: b"toolbar-input-ready" in self.log.read_bytes()[offset:])
        self.actions.append([x, y])

    def snapshot(self):
        self.toolbar("F1")
        rows = [json.loads(line.removeprefix("display-snapshot "))
                for line in self.log.read_text().splitlines() if line.startswith("display-snapshot ")]
        self.toolbar("Escape")
        return rows[-1]

    def store(self, name, image, **metadata):
        path = self.output / f"current-{name}.png"
        image.convert("RGB").save(path, optimize=True)
        self.frames[path.name] = dict(pixels=list(image.size), sha256=sha(path), **metadata)
        print(path.name, image.size, flush=True)

    def shot(self, name, expected=(), state=None):
        self.xdo("mousemove", "--window", self.window, 958, 2)
        bars = re.findall(r"^toolbar-frame .* header=(\d+)$", self.log.read_text(), re.MULTILINE)
        height = 600 + int(bars[-1])
        geometry = f"WIDTH=960\nHEIGHT={height}"
        if geometry not in self.xdo("getwindowgeometry", "--shell", self.window):
            self.xdo("windowsize", self.window, 960, height)
            self.wait(lambda: geometry in self.xdo("getwindowgeometry", "--shell", self.window))
        time.sleep(.95 if "-hd-" in self.run else .35)

        def complete():
            nonlocal image
            image = ImageGrab.grab(bbox=(0, 0, 960, height), xdisplay=DISPLAY).convert("RGB")
            return image.getpixel((900, 10)) == (42, 52, 70) and image.getcolors(8) is None

        image = None
        self.wait(complete)
        if expected:
            drawn = {row["text"] for row in map(json.loads, self.text.read_text().splitlines())}
            assert set(expected) <= drawn, (name, set(expected) - drawn)
        self.store(name, image, run=self.run, actions=list(self.actions),
                   expected_text=list(expected), state=state)

    def live(self, name, mode, lang, fixture, capture, *extra):
        self.run, self.actions = f"{name}-{mode}-{lang}", []
        self.log = self.temp / (self.run + ".log")
        self.text = self.temp / (self.run + ".jsonl")
        args = ["-scale", "1", "-graphics", mode, "-lang", lang, "-seed", "1",
                "-music", "off", "-load", str(fixture), "-save",
                str(self.temp / (self.run + "-save.json")), "-log-input",
                "-text-log", str(self.text), *map(str, extra)]
        env = dict(self.env, XDG_CONFIG_HOME=str(self.temp / (self.run + "-config")))
        with self.log.open("w") as stream:
            self.game = subprocess.Popen([str(self.binary), *args], cwd=ROOT, env=env,
                                         stdout=stream, stderr=subprocess.STDOUT)
            try:
                self.wait(self.window_ready)
                self.xdo("windowmove", self.window, 0, 0)
                self.xdo("windowfocus", self.window)
                self.wait(lambda: self.text.exists() and self.text.stat().st_size > 0)
                self.toolbar("F1")
                self.toolbar("Escape")
                self.xdo("windowsize", self.window, 960, 648)
                self.runs[self.run] = dict(mode=mode, language=lang, method="Linux X11 window",
                                           command=args, fixture_sha256=sha(fixture))
                capture()
            finally:
                self.game.terminate()
                self.game.wait(timeout=10)

    def still(self, name, mode, *extra):
        path = self.temp / (name + ".png")
        args = ["-graphics", mode, "-lang", "zh-Hant", "-seed", "1", "-music", "off",
                "-shot", str(path), *map(str, extra)]
        subprocess.run([str(self.binary), *args], cwd=ROOT, env=self.env, check=True,
                       capture_output=True, timeout=40)
        with Image.open(path) as image:
            assert image.size == ((1920, 1200) if mode == "hd" else (960, 600)), image.size
            image = image.resize((960, 600), Image.Resampling.LANCZOS)
            self.store(name, image, method="controlled scene renderer", command=args,
                       mode=mode, language="zh-Hant")

    def capture(self):
        town_source = self.fixtures / "spell-editor-columns/door-load.json"
        battle_source = self.fixtures / "battle-reading-20261203/spell-cast.json"
        quest = self.fixtures / "battle-reading-20261203/sites.json"
        armor = self.fixtures / "list-arrows-20261203/armor.json"
        inn = self.temp / "inn.json"
        town = read(town_source)
        town["location"].update(x=49, y=42)
        town["characters"][13]["name"] = "Aldric"
        town["party"] = [13, 12, 7, 8, 9, 10]
        write(inn, town)
        battle = self.temp / "battle.json"
        combat = read(battle_source)
        for index in (7, 13):
            combat["characters"][index]["name"] = town["characters"][index]["name"]
        write(battle, combat)
        self.runs["fixture_sources"] = {
            str(path.relative_to(ROOT)): sha(path) for path in (town_source, battle_source, quest, armor)}

        for language, mode, tag in [("zh-Hant", "ega", "zh-ega"), ("zh-Hant", "hd", "zh-hd"),
                                    ("en", "hd", "en-hd"), ("en", "ega", "en-ega")]:
            def visit_inn():
                self.shot("town-" + tag)
                self.play("R")
                door = self.snapshot()["town"]
                assert (door["mode"], door["x"], door["y"]) == (1, 50, 42), door
                self.shot("inn-door-" + tag, state=door)
                self.play("RET SPACE")
                self.shot("inn-" + tag)
                if mode == "ega" and language == "zh-Hant":
                    self.toolbar("F8")
                    self.shot("assists-zh")
                    self.click(650, 72)
                    self.shot("character-assists-zh")
                    self.toolbar("Escape")
                    self.toolbar("Escape")
                self.toolbar("F10")
                self.shot("settings-" + tag)
                self.toolbar("Escape")
                self.toolbar("F3")
                if language == "en" and mode == "hd":
                    self.shot("fonts-en", ("Source Serif 4", "IBM Plex Mono"))
                    self.click(180, 193)
                    self.toolbar("F4")
                    self.click(265, 277)
                    preferences = read(self.temp / (self.run + "-config/kol-remake-cht/toolbar.json"))
                    assert preferences["english_font"] == "sourceserif4"
                    assert preferences["text_percent"] == 150
                elif language == "zh-Hant" and mode == "ega":
                    self.shot("fonts-zh")
                    self.toolbar("Escape")
                else:
                    self.toolbar("Escape")
                self.shot("inn-dialogue-" + tag)

            def encounter():
                self.shot("world-" + tag)
                self.play("R")
                state = self.snapshot()["world"]
                assert state.get("quest_prompt"), state
                self.shot("quest-" + tag, state=state)
                self.play("RET")
                state = self.snapshot()["battle"]
                assert state["stage"] == 1, state
                self.shot("encounter-" + tag, state=state)
                self.play("RET")
                state = self.snapshot()["battle"]
                assert state["stage"] == 2 and state["round"] == 1, state
                self.shot("battle-" + tag, state=state)
                if tag == "en-hd":
                    self.toolbar("F8")
                    self.shot("battle-assists-" + tag, ("Repeat shot: Off",), state=state)

            self.live("inn", mode, language, inn, visit_inn)
            self.live("wilderness", mode, language, battle, encounter, "-quest-sites", quest)

        for lang, tag in [("zh-Hant", "zh"), ("en", "en")]:
            def spell_editor():
                self.play("L RET SPACE > > > > RET RET SPACE RET RET RET > > > > RET D RET RET")
                state = self.snapshot()["town"]["spell_edit"]
                assert state["cursor"] == 0, state
                self.shot("spell-editor-" + tag, state=state)

            self.live("spell-editor", "hd", lang, town_source, spell_editor)

        for mode in ("ega", "hd"):
            def shop():
                self.play("L RET SPACE > > > > RET")
                state = self.snapshot()["town"]["list"]
                assert state["Total"] == 30, state
                self.shot("armor-" + mode, state=state)

            self.live("armoury", mode, "zh-Hant", armor, shop)
            self.still("title-" + mode, mode, "-title-frame", 66)
            self.still("cover-" + mode, mode, "-scene", "cover")
            self.still("contents-" + mode, mode, "-scene", "contents")
            self.still("character-" + mode, mode, "-scene", "script",
                       "-script", "A l d r i c RET RET RET RET DOWN RET")
            self.still("snow-" + mode, mode, "-scene", "world", "-world-pos", "23,29",
                       "-world-weather", 4)

    def overview(self):
        for tag, lang in [("zh", "zh-Hant"), ("en", "en")]:
            sources = [f"current-{scene}-{tag}-hd.png" for scene in
                       ("inn-dialogue", "town", "world", "encounter", "battle")]
            sources.append(f"current-spell-editor-{tag}.png")
            canvas = Image.new("RGB", (1200, 542), "#241c16")
            for index, source in enumerate(sources):
                with Image.open(self.output / source) as image:
                    tile = ImageOps.expand(image.resize((392, 265), Image.Resampling.LANCZOS),
                                           border=1, fill="#8b6a48")
                    canvas.paste(tile, (3 + index % 3 * 400, 2 + index // 3 * 271))
            self.store("overview-" + tag, canvas, sources=sources, mode="hd", language=lang,
                       composition="proportional screenshot thumbnails without cropping")

    def manifest(self):
        sources = {source for frame in self.frames.values() for source in frame.get("sources", [])}
        readme = "\n".join((ROOT / name).read_text() for name in ("README.md", "README.en.md"))
        for name in list(self.frames):
            if name not in sources and f"docs/screenshots/{name}" not in readme:
                (self.output / name).unlink()
                del self.frames[name]
        write(self.output / "current-manifest.json", dict(
            schema="kol-readme-screenshots/1", executable_sha256=sha(self.binary),
            capture_tool_sha256=sha(Path(__file__)), runs=self.runs, frames=self.frames,
            rights="已驗證的重製版 PNG 執行畫面。公開儲存庫收錄範圍依 AGENTS.md 與公開化審查。",
            evidence_scope="Linux 開發版與受控場景。未涵蓋完整通關或三平台。"))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--fixtures", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    assert Path("/.dockerenv").is_file()
    assert (args.output.stat().st_uid, args.output.stat().st_gid) == (os.getuid(), os.getgid())
    with tempfile.TemporaryDirectory(dir=args.output) as scratch:
        gallery = Gallery(args.binary.resolve(), args.fixtures.resolve(), args.output.resolve(), Path(scratch))
        xvfb = subprocess.Popen(["Xvfb", DISPLAY, "-screen", "0", "2100x1450x24", "-nolisten", "tcp"])
        try:
            for _ in range(60):
                if subprocess.run(["xdpyinfo"], env=gallery.env, capture_output=True).returncode == 0:
                    break
                time.sleep(.1)
            else:
                raise RuntimeError("Xvfb did not start")
            gallery.capture()
            gallery.overview()
            gallery.manifest()
        finally:
            xvfb.terminate()
            xvfb.wait(timeout=10)


if __name__ == "__main__":
    main()
