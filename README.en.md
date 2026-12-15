# Knights of Legend Remake

[繁體中文](README.md) | **English**

A clean rewrite of Origin Systems' *Knights of Legend*, built with Go and Ebitengine, with Traditional Chinese localization and English support. The runtime reads reproducibly extracted PNG graphics and Ogg Vorbis audio. Extraction and research tools are separate from the game.

The remake includes character creation, party management, towns, world travel, tactical combat, quests, endings, and `kol-save-v3` saves. English text reuses the original English sources where available.

**English support, modern font choices, live language controls, smithing, and faster combat options are included in the local V2.1 full packages. The public v1.0.5 engine downloads do not include them yet.** Representative English player flows have passed validation; the [English support specification](docs/spec/044-english-support.md) records the scope and remaining limitations.

## Versions and current status

| Version | Availability | Contents |
|---|---|---|
| `v.1.0.5-20261018` | Public engine downloads | Requires legally obtained, extracted game data. Includes the earlier EGA/HD presentation and music controls. |
| `v.2.1.0-20261215` | Local full packages | Same features as V2.0, with mouse targets fixed on the arena and requisition pages after leaving town. The Android touch port is still in development and is not included. |
| `v.2.0.0-20261209` | Superseded local packages | Six packages across Linux, Windows, and macOS, with EGA-only and EGA+HD variants. Adds live language, font, text-size, and graphics controls; automatic system-language detection; arena material rewards, six smithing recipes, item icons for both themes; repeat shot, fast out of contact, target ring speed, and round-start battle saves. Also includes the v1.0.6 player fixes and the v1.0.7 toolbar and optional assists. |

Arena promotion victories award ingots, and weapon smiths offer six fixed weapon and armour recipes using one character's materials and gold. Crafted equipment uses the existing save format. [SPEC-045](docs/spec/045-arena-smith.md) records the rules and validation limits. Item icons cover both Original/EGA and HD themes; equipment drawn on the character will be handled later. These features are included in the local V2.0 and V2.1 packages. See [CONTEXT.md](CONTEXT.md) for current status.

Native Windows and macOS acceptance remains incomplete. Linux and Wine package checks ran in Docker; macOS packages received build and structure checks. These checks do not establish native macOS gameplay support or full original-game parity.

## Playing the game

### Public engine packages

Download the [public engine release](https://github.com/wicanr2/kol-remake-cht/releases/tag/v.1.0.5-20261018), then import game data from your legally obtained copy. The importer requires Python 3.11 or later. Follow the import commands and save-location instructions in the package's `README.txt`.

| Platform | EGA-only engine | EGA+HD engine |
|---|---|---|
| Windows AMD64 | [ZIP](https://github.com/wicanr2/kol-remake-cht/releases/download/v.1.0.5-20261018/kol-v.1.0.5-20261018-release-ega-windows-amd64.zip) | [ZIP](https://github.com/wicanr2/kol-remake-cht/releases/download/v.1.0.5-20261018/kol-v.1.0.5-20261018-release-ega-hd-windows-amd64.zip) |
| Linux x86_64 | [AppImage](https://github.com/wicanr2/kol-remake-cht/releases/download/v.1.0.5-20261018/kol-v.1.0.5-20261018-release-ega-linux-x86_64.AppImage) | [AppImage](https://github.com/wicanr2/kol-remake-cht/releases/download/v.1.0.5-20261018/kol-v.1.0.5-20261018-release-ega-hd-linux-x86_64.AppImage) |
| macOS ARM64 / Intel | [Universal ZIP](https://github.com/wicanr2/kol-remake-cht/releases/download/v.1.0.5-20261018/kol-v.1.0.5-20261018-release-ega-macos-universal.zip) | [Universal ZIP](https://github.com/wicanr2/kol-remake-cht/releases/download/v.1.0.5-20261018/kol-v.1.0.5-20261018-release-ega-hd-macos-universal.zip) |

[SHA-256 checksums](https://github.com/wicanr2/kol-remake-cht/releases/download/v.1.0.5-20261018/SHA256SUMS.txt) and [package-validation records](docs/verification/release-v1.0.5-20261018.md) accompany these downloads. The EGA-only import uses 912 files; EGA+HD uses 1,744. Both include Traditional Chinese and the four music tracks after import. The EGA-only package cannot enable HD without the required assets.

### Local full packages

Full packages contain game-derived data and remain local. They are not public release downloads.

| Platform | EGA-only | EGA+HD | Launch |
|---|---|---|---|
| Linux x86_64 | [AppImage](dist-all/v.2.1.0-20261215/full/ega/kol-v.2.1.0-20261215-full-ega-linux-x86_64.AppImage) | [AppImage](dist-all/v.2.1.0-20261215/full/ega-hd/kol-v.2.1.0-20261215-full-ega-hd-linux-x86_64.AppImage) | Make executable with `chmod +x`, then run. Where FUSE is unavailable, use `--appimage-extract-and-run`. |
| Windows AMD64 | [ZIP](dist-all/v.2.1.0-20261215/full/ega/kol-v.2.1.0-20261215-full-ega-windows-amd64.zip) | [ZIP](dist-all/v.2.1.0-20261215/full/ega-hd/kol-v.2.1.0-20261215-full-ega-hd-windows-amd64.zip) | Extract, then open `kol.exe`. |
| macOS ARM64 / Intel | [Universal ZIP](dist-all/v.2.1.0-20261215/full/ega/kol-v.2.1.0-20261215-full-ega-macos-universal.zip) | [Universal ZIP](dist-all/v.2.1.0-20261215/full/ega-hd/kol-v.2.1.0-20261215-full-ega-hd-macos-universal.zip) | Open `武士傳說.app`. Native gameplay has not been validated. |

The macOS application is unsigned. The Chinese installation notes describe first-launch handling under System Settings → Privacy & Security. Package manifests are in [SHA256SUMS.json](dist-all/v.2.1.0-20261215/SHA256SUMS.json); the [V2.1 package validation](docs/verification/repack-v2.1.0-20261215.md) (in Chinese) records the actual platform coverage.

The [English promo video](dist-all/v.2.1.0-20261215/promo/kol-v.2.1.0-20261215-promo-en-1080p.mp4) (120 seconds) and [Traditional Chinese version](dist-all/v.2.1.0-20261215/promo/kol-v.2.1.0-20261215-promo-zh-Hant-1080p.mp4) (120 seconds) also remain local. They show real keyboard and mouse play: the town and inn, F2 language, F3 font and F4 text size, F11 graphics, smithing, a quest encounter, F8 combat assists, a combat round, an F5 round save, and resuming after a restart. The existing GitHub releases and tags are unchanged.

### Saving and loading

Progress is saved through inn stays. Save files and preferences live in the user configuration directory:

| Platform | Directory |
|---|---|
| Linux | `~/.config/kol-remake-cht/` |
| macOS | `~/Library/Application Support/kol-remake-cht/` |
| Windows | `%AppData%\kol-remake-cht\` |

From v1.0.6 onward, startup automatically resumes an existing `save.dat`. The public v1.0.5 engine still requires explicit `-load <path>`. Corrupt startup saves report an error rather than silently replacing the data.

In V2.0, press F5 at the first party member’s command bar when a round begins, or choose **Save battle** on the F8 toolbar. The game writes `save.dat.battle.json` beside your regular save. Normal startup resumes a valid battle save until you save again at an inn. Use `-load save.dat` to open the inn save directly. [Save specification](docs/spec/023-complete-save.md)

Language, font, size, and graphics preferences are stored separately in `toolbar.json`. They do not alter character, quest, or item data and do not require an inn stay. Windows startup errors are logged to `kol.log`; the previous log is `kol-previous.log` in the same configuration directory.

## Language, fonts, and controls

The following live display controls are included in the local V2.0 packages. They are not included in the public v1.0.5 downloads.

| Control | Shortcut | Behavior |
|---|---|---|
| Language | F2 | Switch immediately between English, Traditional Chinese, and following the system language. |
| Font | F3 | Choose a font for the current language. Chinese and English choices are remembered separately. |
| Game text size | F4 | Choose 80%, 90%, 100%, 110%, 125%, or 150%. |
| Original/EGA or HD graphics | F11 | Switch the current scene when the required HD assets are available. |
| Shortcut help | F1 | Show available shortcuts. |
| Pause | F7 | Pause or resume. |
| Optional assists | F8 | Open the assist controls. |
| Music | F9 | Toggle music independently of graphics. |
| Display settings | F10 | Open the settings window. |
| Toolbar visibility | F12 | Hide or show the toolbar. |

The toolbar dropdowns support mouse selection, arrow keys, and Enter. Esc closes a menu. Inputs are kept within the open settings or dropdown so they do not also trigger a game action.

In V2.0, F8 also offers repeat shot, fast out of contact, and target ring playback at 1×, 1.5×, or 2×. All three settings persist across restarts. Fast out of contact advances confirmed turns and returns control as soon as a party member sees an enemy. [Combat speed specification](docs/spec/028-optional-battle-speed.md)

With no manually saved language choice, interactive startup detects the system language. Chinese locales use Traditional Chinese; other unsupported languages fall back to English. A saved manual choice takes precedence over the system, and explicit `-lang` takes precedence over saved preferences. F2 can restore following the system.

Chinese offers the current font and the rounded jf Open Huninn font. English offers those choices plus the original bitmap font, **Source Serif 4**, **Atkinson Hyperlegible Next**, and **IBM Plex Mono**. The default remains the current font. Modern fonts are baked offline into PNG atlases; no system font installation is required. Their [sources and licenses](internal/game/englishfont/source.json) are retained with the project.

Text size is an upper preference, not a promise that every field renders at 150%. Long passages reflow or shrink to fit their safe areas. Dense native grids are capped at 100%; 80% and 90% can still make them smaller. Some Original/EGA dialogue retains the original line breaks.

General game inputs:

| Input | Action |
|---|---|
| Arrow keys | Move or navigate. |
| `A`, `S`, `Z`, `X` | Diagonal movement. |
| `,` and `.` | Move the selection frame along the action-icon row. |
| Enter | Confirm or execute. |
| Esc or right mouse button | Return or cancel, according to the current screen. |
| Mouse wheel | Move the cursor; it does not confirm an encounter. |
| Ctrl+Q | Exit. |

## Optional assists and recent player fixes

Since v1.0.7, the local packages include optional player no-fatigue, enemy fatigue multipliers of 1/2/3/6, fear immunity, and permanent character floors. Combat assists start disabled each session. Enemy rest recovery stays under the existing rules. No-fatigue does not revive a character or prevent damage.

Permanent floors can target the current speaker or the whole party. They raise values only when below the chosen floor. The UI uses displayed attribute units from 1 to 170; weapon-skill and gold fields are prefilled with 200 and 9,000. These are optional assist inputs, not normal progression changes. Permanent changes are saved through an inn stay; disabling assists does not undo them. Permanent editing is unavailable during combat.

See the [current toolbar screenshots](#screenshots) for the live English controls.

The v1.0.6 fixes, also included in V2.0, cover automatic save resume, arrow-key choices, character switching with 1–6, case-sensitive character naming, item selling, clickable training and spell lists, attack-location choices, and held-arrow movement. Held movement stops at doors, encounters, and prompts until the key is released and pressed again.

The existing armour fitting and weight-adjustment services have also been checked. They are separate from the newly approved weapon-forging expansion. See [player-fix validation](docs/verification/player-feedback-20261024.md) and [assist validation](docs/verification/assist-toolbar-20261024.md).

## Screenshots

### English HD overview

![English HD overview with inn dialogue, town, wilderness, encounter, combat and spell editor](docs/screenshots/current-overview-en.png)

The current Linux development build was captured in controlled scenes. The [screenshot manifest](docs/screenshots/current-manifest.json) records the executable, inputs, actions and image hashes.

### English dialogue and controls

F2 selects the language, F3 the font, F4 the text size and F11 the graphics mode. F8 opens the Assists menu, where you can save at the start of a combat planning round. The captures below use an isolated test party.

| Inn dialogue with Source Serif 4 at 150% | Font menu |
|---|---|
| ![English HD inn dialogue using Source Serif 4](docs/screenshots/current-inn-dialogue-en-hd.png) | ![English font menu with all six options](docs/screenshots/current-fonts-en.png) |
| **Wilderness quest prompt** | **Combat planning** |
| ![English wilderness quest prompt](docs/screenshots/current-quest-en-hd.png) | ![English combat planning](docs/screenshots/current-battle-en-hd.png) |
| **Inn dialogue in Original mode** | **Combat assists in HD** |
| ![English inn dialogue in Original mode](docs/screenshots/current-inn-dialogue-en-ega.png) | ![English combat assists toolbar in HD](docs/screenshots/current-battle-assists-en-hd.png) |

### What “Original/EGA” and “HD” mean

| Presentation | Canvas | Graphics and text |
|---|---|---|
| Original DOS reference | 320×200 | Original English bitmap text and EGA art. |
| Remake's modern EGA presentation | 960×600 | Original-derived graphics scaled with nearest-neighbour sampling, with modern English or Traditional Chinese text. |
| Remake HD | 1920×1200 | Repainted graphics and native HD text, preserving the aspect ratio. |

The original game has no Traditional Chinese mode. Switching between remake themes compares two remake presentations; only captures explicitly identified as original DOS references include the original running game.

The HD work covers books and character creation, party and equipment pages, shops and services, town and world maps, tactical combat, wounds, weather, events, portraits, monsters, NPCs, mounts, and action icons. The [full gallery](README.md#目前畫面) and [HD validation](docs/verification/hd-full-runtime-20261017.md) retain the detailed coverage and source records. Most supporting documentation is in Traditional Chinese.

HD images load on demand. The cache has a size limit and releases older images; returning to EGA releases HD resources. A failed HD load falls back to EGA with a notice. Native Windows loading times have not been measured.

## Music

Four original medieval chamber-music tracks cover the title/inn and exploration/combat. Runtime audio uses Ogg Vorbis. F9 toggles music independently; changing graphics does not restart it. Music is enabled by default and its toggle lasts for the current session.

Listening pages and source records are retained for [title and inn music](docs/verification/hd-music-20261012/review.html) and [exploration and combat music](docs/verification/hd-adventure-music-20261013/review.html). See [runtime music validation](docs/verification/hd-music-runtime-20261013.md). The title thunder has also received listening and [playback checks](docs/verification/audio/README.md).

## The game and this project

The game takes place on the Ashtalarea peninsula, recovering from a war against Pildar's armies. Seggallion, the knight who united the defenders, has disappeared. A party of up to six adventurers gathers information in towns, accepts quests, and explores the surrounding wilderness and ruins.

Party composition, equipment, wounds, fatigue, and planned attacks and defences shape combat. Town visits provide healing, training, trading, and inn saves. The [Traditional Chinese manual](docs/manual/README.md) follows the original manual's structure and retains page references. It covers the 79-page manual and five-page reference card; it is not an English manual translation.

The project grew out of Chinese-speaking players' memories of the game's detailed characters, paper-doll equipment, fatigue, and combat planning, alongside its slow battles and repeated confirmations. These are player-experience observations and hypotheses, not proof of original implementation details.

Important references include 魔旅士's [“Knights of Legend 武士傳說”](https://morrisjfwong.com/blog/knights-of-legend-%E6%AD%A6%E5%A3%AB%E5%82%B3%E8%AA%AA-dos-game/), published April 16, 2010, and the Chinese CRPG Book's [“傳說騎士”](https://crpgbook.cn/2022/01/01/065-knights-of-legend/). The former's interest in a Chinese manual helped motivate the documentation work. These sources explain the project's motivation; rules still require manuals, source data, or reproducible original-game evidence.

## Validation and known limits

The project distinguishes startup, playability, controlled-scene acceptance, and strict original-game parity. Current [controlled-scene acceptance](docs/spec/040-controlled-scene-acceptance.md) allows test-only party preparation, locked health, and increased damage to reach a scene and inspect its presentation. Passing such a scene does not prove an unmodified full playthrough or original-game parity.

Representative development-build checks cover character creation, language/font controls, dialogue, training and spell services, quests, combat messages and spells, item transfer, inn saving, cold reload, and save-failure handling. Dense layouts and some original line breaks have the limits described above. Not every quest, item, spell, longest string, or error combination has been exercised.

A normal new-game journey through every quest to an ending has not been validated. Seven endings have controlled-display evidence. Native platform acceptance and remaining rule/data gaps are tracked separately in [CONTEXT.md](CONTEXT.md) and [WORKLIST.md](WORKLIST.md).

For an English text or usability report, include the build/version, platform, language, font, text size, graphics theme, steps, expected and actual results, and a screenshot where useful. Original English proofreading and suggestions for new remake UI wording should be identified separately. Save files are optional and are not uploaded automatically.

## Development and documentation

Development, extraction, conversion, tests, builds, and game captures run in Docker. The runtime only loads prepared PNG graphics and OGG audio; it does not parse original proprietary graphics archives. The source uses Go and Ebitengine, with rules, typed data, rendering, input, audio, and saving kept separate where possible.

| Entry | Purpose |
|---|---|
| [AGENTS.md](AGENTS.md) | Project rules and Docker-only workflow. |
| [CONTEXT.md](CONTEXT.md) | Current state, active decisions, and handoff. |
| [WORKLIST.md](WORKLIST.md) | Executable work items and acceptance conditions. |
| [WORKLOG.md](WORKLOG.md) | Development history and validation results. |
| [Specifications](docs/spec/README.md) | DRAFT, READY, and scoped CONFORMED behavior specifications. |
| [Research index](docs/re/README.md) | Original-data and reverse-engineering evidence. |
| [Traditional Chinese manual](docs/manual/README.md) | Manual, reference card, and terminology. |
| [Screenshot index](docs/screenshots/README.md) | Gallery and frame sources. |

The current HD graphics and companion files are present in the repository under the recorded publication decision. The [rights review](docs/RELEASE-RIGHTS-REVIEW.md#儲存庫公開化與hd全量收錄) and [file manifest](docs/verification/public-repository-20261017.json) explain the scope. Original ZIP, EXE, PDF, and source audio inputs are not added to Git. Publishing the repository does not grant rights to the original game assets.

## License and credits

This project uses the **Retro Remake Source-Available License 1.0 (RRSAL-1.0)**. Read [LICENSE](LICENSE) for the full terms. This is source-available software, not an OSI open-source license. The Traditional Chinese license text governs; its English translation is provided for convenience.

Noncommercial use, modification, and redistribution are permitted subject to the license's conditions, including retaining the license, attribution, and change notices. The license explicitly permits streams, videos, reviews, reporting, papers, and exhibitions; platform revenue sharing and audience donations are treated as described in the license. Commercial use requires a separate agreement; contact <wicanr2@gmail.com>.

The license does not grant rights to Origin Systems' or other rights holders' original executables, data, artwork, maps, music, sound, text, or trademarks. Original-derived material retains its separate rights restrictions. This project is not an official Origin Systems release.

Third-party components retain their own licenses. Text atlases use Noto Sans CJK TC, Noto Serif CJK TC, jf Open Huninn, and the separately documented modern English fonts. The project retains their font sources and licenses. Music previews use the FluidR3 GM soundfont under its stated license. The runtime uses Ebitengine and its dependencies.
