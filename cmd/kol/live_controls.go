package main

import (
	"fmt"
	"image"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

var textPercents = []int{80, 90, 100, 110, 125, 150}
var liveButtons = []image.Rectangle{
	image.Rect(6, 6, 122, 42), image.Rect(128, 6, 210, 42), image.Rect(216, 6, 306, 42), image.Rect(312, 6, 432, 42),
	image.Rect(438, 6, 520, 42), image.Rect(526, 6, 608, 42), image.Rect(614, 6, 710, 42), image.Rect(716, 6, 774, 42),
	image.Rect(780, 6, 870, 42), image.Rect(876, 6, 954, 42),
}

func validTextPercent(n int) bool {
	for _, v := range textPercents {
		if v == n {
			return true
		}
	}
	return false
}
func (g *game) setTextPercent(n int) error {
	if !validTextPercent(n) {
		return fmt.Errorf("無效字級：%d", n)
	}
	if g.cjk != nil {
		g.cjk.SetTextPercent(n)
	}
	g.toolbar.prefs.TextPercent = n
	g.invalidateBookText()
	g.drawn = false
	return nil
}

func (g *game) invalidateBookText() {
	if g.book != nil {
		g.bookTextIndex = g.book.Index()
		g.book = nil
	}
	g.hdBook, g.hdBookOriginal = nil, nil
}

func (g *game) setLanguage(language string) error {
	if language != "en" && language != "zh-Hant" {
		return fmt.Errorf("無效語言：%s", language)
	}
	if g.strings == nil || g.localeApply == nil {
		return fmt.Errorf("語言資源未完整載入")
	}
	previous := g.strings.Language
	g.strings.Language = language
	if g.interfaceStrings != nil {
		g.interfaceStrings.Language = language
	}
	g.hdLanguage = language
	if err := g.applyGameFonts(); err != nil {
		g.strings.Language = previous
		if g.interfaceStrings != nil {
			g.interfaceStrings.Language = previous
		}
		g.hdLanguage = previous
		_ = g.applyGameFonts()
		return err
	}
	g.localeApply(language)
	if len(g.notice) > 0 && g.noticeKind != "" {
		g.notice = g.saveNotice(g.noticeKind)
	}
	g.endTrans = g.localeTranslations
	g.titleSubs = g.localeSubtitles
	if language == "en" {
		g.endTrans = nil
		g.titleSubs = nil
	}
	if g.quest != nil {
		g.quest.trans = g.endTrans
		g.quest.english = language == "en"
	}
	if g.arena != nil {
		g.arena.trans = g.endTrans
		g.arena.english = language == "en"
	}
	g.refreshBattleLocale(previous, language)
	g.invalidateBookText()
	g.toolbar.prefs.Language = language
	g.languageOverride = false
	g.drawn = false
	return nil
}

func (g *game) followSystemLanguage() error {
	if err := g.setLanguage(systemLanguage()); err != nil {
		return err
	}
	g.toolbar.prefs.Language = ""
	return nil
}

func (g *game) openLiveMenu(menu int) {
	t := &g.toolbar
	if t.menu == menu {
		t.menu = 0
		t.release = true
		return
	}
	t.menu = menu
	t.menuFocus = 0
	// 下拉選單暫時接管輸入，保留已開啟的說明與通知供切換後重畫。
	t.quick, t.character = false, false
	g.displaySettings.Open = false
	if menu == 1 && g.strings.IsEnglish() {
		t.menuFocus = 1
	}
	if menu == 1 && t.prefs.Language == "" && !g.languageOverride {
		t.menuFocus = 2
	}
	if menu == 2 {
		for i, mode := range g.fontModes() {
			if mode == g.activeGameFont() {
				t.menuFocus = i
			}
		}
	}
	if menu == 3 {
		for i, n := range textPercents {
			if n == t.prefs.TextPercent {
				t.menuFocus = i
			}
		}
	}
	g.displayEvent(fmt.Sprintf("live-menu-%d", menu))
	g.resizeToolbarWindow()
}
func (g *game) liveMenuCount(menu int) int {
	if menu == 1 {
		return 3
	}
	if menu == 2 {
		return len(g.fontModes())
	}
	if menu == 3 {
		return len(textPercents)
	}
	return 2
}
func liveMenuRect(menu, i int) image.Rectangle {
	x := liveButtons[menu-1].Min.X
	return image.Rect(x, 48+i*42, x+216, 86+i*42)
}

func (g *game) applyLiveChoice(i int) {
	t := &g.toolbar
	var err error
	var errorKey string
	switch t.menu {
	case 1:
		errorKey = "remake.error.language"
		if i == 2 {
			err = g.followSystemLanguage()
		} else {
			err = g.setLanguage([]string{"zh-Hant", "en"}[i])
		}
	case 2:
		errorKey = "remake.error.font"
		err = g.setGameFont(g.fontModes()[i])
	case 3:
		errorKey = "remake.error.number"
		err = g.setTextPercent(textPercents[i])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		t.message = toolbarStatus{key: errorKey}
		t.help = true
	} else {
		g.rememberToolbar()
	}
	t.menu = 0
	t.release = true
	g.displayEvent("live-choice")
}

func (g *game) updateLiveControls(p image.Point, click bool) bool {
	t := &g.toolbar
	for i, k := range []ebiten.Key{ebiten.KeyF2, ebiten.KeyF3, ebiten.KeyF4} {
		if inpututil.IsKeyJustPressed(k) {
			g.openLiveMenu(i + 1)
			return true
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		g.toggleLiveGraphics()
		return true
	}
	if click && !t.hidden && p.Y < 48 {
		for i, r := range liveButtons {
			if !p.In(r) {
				continue
			}
			switch i {
			case 0, 1, 2:
				g.openLiveMenu(i + 1)
			case 3:
				g.toggleLiveGraphics()
			case 4:
				g.toolbarAction(2)
			case 5:
				g.toolbarAction(3)
			case 6:
				g.toolbarAction(4)
			case 7:
				g.toolbarAction(6)
			case 8:
				g.toolbarAction(5)
			case 9:
				g.toolbarAction(7)
			}
			return true
		}
	}
	if t.menu == 0 {
		return false
	}
	for _, k := range []ebiten.Key{ebiten.KeyF1, ebiten.KeyF7, ebiten.KeyF8, ebiten.KeyF9, ebiten.KeyF10, ebiten.KeyF12} {
		if inpututil.IsKeyJustPressed(k) {
			t.menu = 0
			return false
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		t.menu = 0
		t.release = true
		g.displayEvent("live-back")
		return true
	}
	count := g.liveMenuCount(t.menu)
	toolbarFocus(&t.menuFocus, count)
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) {
		g.applyLiveChoice(t.menuFocus)
		return true
	}
	if click {
		for i := 0; i < count; i++ {
			if p.In(liveMenuRect(t.menu, i)) {
				g.applyLiveChoice(i)
				return true
			}
		}
		t.menu = 0
		t.release = true
	}
	return true
}
func (g *game) toggleLiveGraphics() {
	mode := "hd"
	if g.hd != nil {
		mode = "ega"
	}
	var errorKey string
	if mode == "hd" && !g.hdInstalled() {
		errorKey = "remake.error.hd.missing"
	} else if err := g.setGraphics(mode); err != nil {
		errorKey = "remake.error.hd.load"
	}
	if errorKey != "" {
		g.toolbar.message = toolbarStatus{key: errorKey}
		g.toolbar.help = true
	} else {
		g.toolbar.prefs.Graphics = mode
		g.rememberToolbar()
	}
	g.toolbar.menu = 0
	g.toolbar.release = true
	g.resizeToolbarWindow()
	g.displayEvent("live-graphics")
}

func (g *game) drawLiveControls(dst *ebiten.Image) {
	t := &g.toolbar
	if !t.hidden {
		language := g.interfaceText("remake.locale.chinese")
		if g.strings.IsEnglish() {
			language = g.interfaceText("remake.locale.english")
		}
		art := g.interfaceText("remake.toolbar.original")
		if g.hd != nil {
			art = "HD"
		}
		labels := []string{
			language + " F2", g.interfaceText("remake.live.font"), fmt.Sprintf("%d%% F4", t.prefs.TextPercent), art + " F11",
			g.interfaceText("remake.live.assist"), g.interfaceText("remake.live.music"), g.interfaceText("remake.live.settings"),
			g.interfaceText("remake.toolbar.help") + " F1", g.interfaceText("remake.live.pause"), g.interfaceText("remake.live.hide"),
		}
		for i, label := range labels {
			g.toolbarButton(dst, liveButtons[i], label, i == t.menu-1 && t.menu > 0, false)
		}
	}
	if t.menu == 0 {
		return
	}
	for i := 0; i < g.liveMenuCount(t.menu); i++ {
		label := ""
		switch t.menu {
		case 1:
			label = g.interfaceText([]string{"remake.locale.chinese", "remake.locale.english", "remake.locale.system"}[i])
		case 2:
			label = g.interfaceText(fontLabelKey(g.fontModes()[i]))
		case 3:
			label = fmt.Sprintf("%d%%", textPercents[i])
		}
		g.toolbarButton(dst, liveMenuRect(t.menu, i), label, i == t.menuFocus, i == t.menuFocus)
	}
}
