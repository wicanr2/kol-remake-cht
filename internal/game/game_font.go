package game

import (
	"embed"
	"fmt"
	"image"
	"image/color"
	"io/fs"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/wicanr2/kol-remake-cht/internal/font"
)

//go:embed roundedfont/*.png roundedfont/*.json
var roundedFonts embed.FS

//go:embed englishfont/*.png englishfont/*.json englishfont/*.txt
var englishFonts embed.FS

var englishFontModes = []string{"current", "rounded", "original", "sourceserif4", "atkinsonhyperlegiblenext", "ibmplexmono"}

func validEnglishFont(mode string) bool {
	for _, candidate := range englishFontModes {
		if mode == candidate {
			return true
		}
	}
	return false
}

func (g *game) fontModes() []string {
	if g.strings != nil && g.strings.IsEnglish() {
		return englishFontModes
	}
	return englishFontModes[:2]
}

func (g *game) activeGameFont() string {
	if g.strings != nil && g.strings.IsEnglish() {
		return g.toolbar.prefs.EnglishFont
	}
	return g.toolbar.prefs.GameFont
}

func fontLabelKey(mode string) string {
	return "remake.display." + mode
}

type gameFontSettings struct {
	normal, large *font.Font
	tab           int
	problem       toolbarStatus
	latin         map[string]*font.Font
}

// 與定版原型共用960寬桌面座標，包含上方工具列；不使用遊戲座標。
var desktopDisplay = struct {
	panel   image.Rectangle
	tabs    [2]image.Rectangle
	choices [2]image.Rectangle
	back    image.Rectangle
}{
	image.Rect(400, 182, 942, 600),
	[2]image.Rectangle{image.Rect(420, 240, 650, 278), image.Rect(664, 240, 922, 278)},
	[2]image.Rectangle{image.Rect(420, 330, 922, 374), image.Rect(420, 386, 922, 430)},
	image.Rect(718, 550, 922, 586),
}

func (g *game) setGameFont(mode string) error {
	if !validEnglishFont(mode) || (g.strings == nil || !g.strings.IsEnglish()) && mode != "current" && mode != "rounded" {
		return fmt.Errorf("無效的遊戲字型")
	}
	previous := g.toolbar.prefs
	if g.strings != nil && g.strings.IsEnglish() {
		g.toolbar.prefs.EnglishFont = mode
	} else {
		g.toolbar.prefs.GameFont = mode
	}
	if err := g.applyGameFonts(); err != nil {
		g.toolbar.prefs = previous
		_ = g.applyGameFonts()
		return err
	}
	g.invalidateBookText()
	if g.logInput {
		fmt.Printf("game-font mode=%s\n", mode)
	}
	g.drawn = false
	return nil
}

func (g *game) applyGameFonts() error {
	mode := g.activeGameFont()
	if g.cjk != nil {
		if g.toolbar.prefs.GameFont == "rounded" {
			if g.gameFont.normal == nil {
				root, err := fs.Sub(roundedFonts, "roundedfont")
				if err != nil {
					return err
				}
				normal, err := font.LoadFS(root, "rounded-16")
				if err != nil {
					return err
				}
				large, err := font.LoadFS(root, "rounded-32")
				if err != nil {
					return err
				}
				g.gameFont.normal, g.gameFont.large = normal, large
			}
			if err := g.cjk.SetAlternatives(g.gameFont.normal, g.gameFont.large); err != nil {
				return err
			}
		} else if err := g.cjk.SetAlternatives(nil, nil); err != nil {
			return err
		}
		g.cjk.SetLatinAlternative(nil)
		_ = g.cjk.SetLatinTypeface(nil, 0, 0, 0)
		switch mode {
		case "rounded":
			g.cjk.SetLatinAlternative(g.toolbar.face)
		case "original":
			if g.large == nil {
				return fmt.Errorf("原版字型未載入")
			}
			return g.cjk.SetLatinTypeface(g.large, 16, 7, 0)
		case "sourceserif4", "atkinsonhyperlegiblenext", "ibmplexmono":
			if g.gameFont.latin == nil {
				g.gameFont.latin = map[string]*font.Font{}
			}
			if g.gameFont.latin[mode] == nil {
				root, err := fs.Sub(englishFonts, "englishfont")
				if err != nil {
					return err
				}
				face, err := font.LoadFS(root, mode)
				if err != nil {
					return err
				}
				g.gameFont.latin[mode] = face
			}
			return g.cjk.SetLatinTypeface(g.gameFont.latin[mode], 64, 76, 10)
		}
	}
	return nil
}

func (g *game) displayCursor() int {
	if g.gameFont.tab == 1 {
		for i, mode := range g.fontModes() {
			if mode == g.activeGameFont() {
				return i
			}
		}
		return 0
	}
	if g.hd != nil {
		return 1
	}
	return 0
}

func (g *game) displayChoices() []image.Rectangle {
	if g.gameFont.tab == 1 && len(g.fontModes()) > 2 {
		choices := make([]image.Rectangle, len(g.fontModes()))
		for i := range choices {
			choices[i] = image.Rect(420, 320+i*34, 922, 350+i*34)
		}
		return choices
	}
	return desktopDisplay.choices[:]
}

func (g *game) toggleDisplayPanel() {
	g.displaySettings.Open = !g.displaySettings.Open
	g.displaySettings.Cursor = g.displayCursor()
	g.displaySettings.Problem = false
	g.gameFont.problem = toolbarStatus{}
	g.toolbar.release = true
}

func (g *game) switchDisplayTab(tab int) {
	g.gameFont.tab = tab
	g.displaySettings.Cursor = g.displayCursor()
	g.gameFont.problem = toolbarStatus{}
	g.displayEvent(fmt.Sprintf("tab-%d", tab))
}

func (g *game) updateDesktopDisplay(point image.Point, clicked bool) {
	count := len(g.displayChoices())
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft) || inpututil.IsKeyJustPressed(ebiten.KeyArrowRight) {
		g.switchDisplayTab(1 - g.gameFont.tab)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) || inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		g.displaySettings.Cursor = (g.displaySettings.Cursor + 1) % (count + 1)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) {
		g.displaySettings.Cursor = (g.displaySettings.Cursor + count) % (count + 1)
	}
	choice := -1
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) {
		choice = g.displaySettings.Cursor
	}
	if clicked {
		for i, r := range desktopDisplay.tabs {
			if point.In(r) {
				g.switchDisplayTab(i)
				return
			}
		}
		for i, r := range g.displayChoices() {
			if point.In(r) {
				choice = i
			}
		}
		if point.In(desktopDisplay.back) {
			choice = count
		}
	}
	if choice == count {
		g.displaySettings.Open = false
		g.displayEvent("back")
		return
	}
	if choice < 0 {
		return
	}
	g.displaySettings.Cursor = choice
	if g.gameFont.tab == 1 {
		mode := g.fontModes()[choice]
		if err := g.setGameFont(mode); err != nil {
			g.gameFont.problem = toolbarStatus{key: "remake.error.font"}
		} else {
			g.toolbar.message = toolbarStatus{}
			g.rememberToolbar()
			g.gameFont.problem = g.toolbar.message
		}
		g.displayEvent("font-" + mode)
		return
	}
	if choice == 1 && (g.strings == nil || !g.hdInstalled()) {
		g.displaySettings.Problem = true
		g.displayEvent("hd-unavailable")
		return
	}
	mode := [2]string{"ega", "hd"}[choice]
	err := g.setGraphics(mode)
	g.displaySettings.Problem = err != nil
	if err == nil {
		g.toolbar.prefs.Graphics = mode
		g.rememberToolbar()
	}
	g.displayEvent(mode)
}

// drawDesktopDisplay 使用工具列原有粉圓，避免改字型時設定頁自己換寬。
func (g *game) drawDesktopDisplay(dst *ebiten.Image) {
	if !g.displaySettings.Open {
		return
	}
	ink := color.RGBA{230, 235, 245, 255}
	gold := color.RGBA{181, 161, 106, 255}
	toolbarRect(dst, desktopDisplay.panel, color.RGBA{17, 29, 39, 255})
	vector.StrokeRect(dst, 400, 182, 542, 418, 2, color.RGBA{158, 148, 120, 255}, false)
	title := ebiten.NewImage(400, 24)
	defer title.Deallocate() // 每幀暫時紋理，見 toolbarButton。
	g.toolbar.face.Draw(title, 0, 0, g.interfaceText("remake.display.title"), 230, 235, 245)
	var titleOp ebiten.DrawImageOptions
	titleOp.GeoM.Scale(1.2, 1.2)
	titleOp.GeoM.Translate(422, 200)
	titleOp.Filter = ebiten.FilterLinear
	dst.DrawImage(title, &titleOp)
	label := func(r image.Rectangle, text string, selected, focus bool, pad int) {
		bg := color.RGBA{42, 52, 70, 255}
		if selected {
			bg = color.RGBA{40, 90, 115, 255}
		}
		toolbarRect(dst, r, bg)
		if focus || selected {
			c := gold
			if focus {
				c = ink
			}
			vector.StrokeRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 1, c, false)
		}
		g.toolbarText(dst, r.Min.X+pad, r.Min.Y+(r.Dy()-20)/2, text)
	}
	for i, text := range []string{g.interfaceText("remake.display.art"), g.interfaceText("remake.display.font")} {
		label(desktopDisplay.tabs[i], text, i == g.gameFont.tab, false, 16)
	}
	heading, labels := g.interfaceText("remake.display.gamefont"), []string{}
	for _, mode := range g.fontModes() {
		key := fontLabelKey(mode)
		if mode == "atkinsonhyperlegiblenext" {
			key += ".full"
		}
		labels = append(labels, g.interfaceText(key))
	}
	if g.gameFont.tab == 0 {
		heading, labels = g.interfaceText("remake.display.gameart"), []string{g.interfaceText("remake.display.ega"), g.interfaceText("remake.display.hd")}
	}
	g.toolbarText(dst, 422, 296, heading)
	for i, text := range labels {
		active := i == g.displayCursor()
		if active {
			text += g.interfaceText("remake.display.active")
		}
		label(g.displayChoices()[i], text, active, i == g.displaySettings.Cursor, 18)
	}
	lines := [3]string{g.interfaceText("remake.display.preview.save"), g.interfaceText("remake.display.toolbarfont"), g.interfaceText("remake.display.spacing")}
	if g.gameFont.tab == 0 {
		lines = [3]string{g.interfaceText("remake.display.preview"), g.interfaceText("remake.display.party"), g.interfaceText("remake.display.keys")}
		if g.strings == nil || !g.hdInstalled() {
			lines[0] = g.interfaceText("remake.error.hd.missing")
		}
		if g.displaySettings.Problem {
			lines[0] = g.interfaceText("remake.error.hd.load")
		}
	} else if g.strings.IsEnglish() {
		lines[1] = g.interfaceText("remake.display.englishfont")
	}
	if g.gameFont.problem.key != "" {
		lines[0] = g.toolbarStatusText(g.gameFont.problem)
	}
	if len(labels) > 2 {
		g.toolbarLine(dst, 422, 526, 500, lines[0])
	} else {
		for i, y := range []int{454, 488, 520} {
			g.toolbarLine(dst, 422, y, 500, lines[i])
		}
	}
	label(desktopDisplay.back, g.interfaceText("remake.display.back"), false, g.displaySettings.Cursor == len(labels), 22)
}

func fitToolbarText(face *font.Font, text string, maxWidth int) string {
	if width, _ := face.Measure(text); width <= maxWidth {
		return text
	}
	runes := []rune(text)
	for len(runes) > 0 {
		runes = runes[:len(runes)-1]
		result := string(runes) + "…"
		if width, _ := face.Measure(result); width <= maxWidth {
			return result
		}
	}
	return "…"
}
