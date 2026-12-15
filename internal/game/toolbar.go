package game

import (
	"embed"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/wicanr2/kol-remake-cht/internal/battle"
	"github.com/wicanr2/kol-remake-cht/internal/font"
	"github.com/wicanr2/kol-remake-cht/internal/town"
)

//go:embed toolbarfont/*.png toolbarfont/manifest.json toolbarfont/OFL.txt toolbarfont/source.json
var toolbarFonts embed.FS

func (g *game) interfaceText(key string) string {
	if g.interfaceStrings != nil {
		return g.interfaceStrings.T(key)
	}
	return g.strings.T(key)
}

// 偏好保存顯示選擇、可調數值與戰鬥加速。臨時戰鬥輔助每次啟動都關閉。
type toolbarPreferences struct {
	EnemyMultiplier          int    `json:"enemy_multiplier"`
	Stats                    string `json:"stats_floor"`
	Skills                   string `json:"skills_floor"`
	Gold                     string `json:"gold_floor"`
	GameFont                 string `json:"game_font"`
	EnglishFont              string `json:"english_font"`
	Language                 string `json:"language"`
	TextPercent              int    `json:"text_percent"`
	Graphics                 string `json:"graphics"`
	RepeatShot               bool   `json:"repeat_shot"`
	FastBattle               bool   `json:"fast_battle"`
	BattleMarkerSpeedPercent int    `json:"battle_marker_speed_percent"`
}

const normalBattleMarkerSpeed = 100

func defaultToolbarPreferences() toolbarPreferences {
	return toolbarPreferences{
		EnemyMultiplier: 6, Skills: "200", Gold: "9000", GameFont: "current",
		EnglishFont: "current", TextPercent: 100, Graphics: "ega",
		BattleMarkerSpeedPercent: normalBattleMarkerSpeed,
	}
}

func toolbarPreferencesPath() (string, error) {
	dir, err := userConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "kol-remake-cht", "toolbar.json"), nil
}

func loadToolbarPreferences(path string) (toolbarPreferences, error) {
	p := defaultToolbarPreferences()
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	if err = json.Unmarshal(raw, &p); err != nil {
		return defaultToolbarPreferences(), err
	}
	// 舊偏好使用單一字型，先沿用到英文，之後兩種語言分開保存。
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return defaultToolbarPreferences(), err
	}
	if _, exists := fields["english_font"]; !exists {
		p.EnglishFont = p.GameFont
	}
	if p.GameFont != "current" && p.GameFont != "rounded" {
		return defaultToolbarPreferences(), fmt.Errorf("無效的遊戲字型")
	}
	if !validEnglishFont(p.EnglishFont) {
		return defaultToolbarPreferences(), fmt.Errorf("無效的英文字型")
	}
	if p.Language != "" && p.Language != "en" && p.Language != "zh-Hant" || p.Graphics != "ega" && p.Graphics != "hd" || !validTextPercent(p.TextPercent) {
		return defaultToolbarPreferences(), fmt.Errorf("無效的語言、字級或美術偏好")
	}
	if p.EnemyMultiplier != 1 && p.EnemyMultiplier != 2 && p.EnemyMultiplier != 3 && p.EnemyMultiplier != 6 {
		return defaultToolbarPreferences(), fmt.Errorf("無效的疲勞倍率")
	}
	switch p.BattleMarkerSpeedPercent {
	case normalBattleMarkerSpeed, 150, 200:
	default:
		p.BattleMarkerSpeedPercent = normalBattleMarkerSpeed
	}
	for i, v := range []string{p.Stats, p.Skills, p.Gold} {
		if i == 0 && v == "" {
			continue
		}
		n, e := strconv.Atoi(v)
		max := []int{170, 200, 16777215}[i]
		if e != nil || n < 0 || n > max || i != 2 && n == 0 {
			return defaultToolbarPreferences(), fmt.Errorf("無效的角色下限")
		}
	}
	return p, nil
}

func saveToolbarPreferences(path string, p toolbarPreferences) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".toolbar-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err = tmp.Write(raw); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

type toolbarStatus struct {
	key  string
	args []any
}

func (g *game) toolbarStatusText(status toolbarStatus) string {
	text := g.interfaceText(status.key)
	if len(status.args) != 0 {
		text = fmt.Sprintf(text, status.args...)
	}
	return text
}

type toolbarState struct {
	menu                                                        int
	menuFocus                                                   int
	awaitFrame                                                  bool
	ready, hidden, quick, paused, help, character, all, release bool
	focus                                                       int
	message                                                     toolbarStatus
	prefs                                                       toolbarPreferences
	assist                                                      battle.Assistance
	face                                                        *font.Font
	gameLayer, uiLayer                                          *ebiten.Image
}

var toolbarTop = []image.Rectangle{
	image.Rect(8, 8, 104, 40), image.Rect(112, 8, 208, 40), image.Rect(216, 8, 352, 40), image.Rect(360, 8, 472, 40),
	image.Rect(480, 8, 592, 40), image.Rect(600, 8, 704, 40), image.Rect(712, 8, 832, 40), image.Rect(840, 8, 952, 40),
}
var toolbarQuick = []image.Rectangle{
	image.Rect(8, 56, 184, 88), image.Rect(192, 56, 400, 88), image.Rect(408, 56, 552, 88), image.Rect(560, 56, 752, 88), image.Rect(760, 56, 952, 88),
	image.Rect(8, 96, 232, 128), image.Rect(240, 96, 464, 128),
	image.Rect(472, 96, 696, 128),
	image.Rect(704, 96, 952, 128),
}

const battleMarkerSpeedButton = 8

var toolbarCharacter = []image.Rectangle{
	image.Rect(320, 204, 536, 240), image.Rect(552, 204, 840, 240),
	image.Rect(448, 264, 648, 300), image.Rect(680, 264, 840, 300),
	image.Rect(448, 324, 648, 360), image.Rect(680, 324, 840, 360),
	image.Rect(448, 384, 648, 420), image.Rect(680, 384, 840, 420), image.Rect(704, 504, 856, 540),
}

func (g *game) toolbarHeader() int {
	if g.toolbar.hidden {
		return 0
	}
	if g.toolbar.quick {
		return toolbarQuick[len(toolbarQuick)-1].Max.Y + 8
	}
	return 48
}
func (g *game) desktopSize() (int, int) {
	b := g.outputCanvas().Image().Bounds()
	w := b.Dx()
	if w < 960 {
		w = 960
	}
	return w, b.Dy()*w/b.Dx() + g.toolbarHeader()*w/960
}
func (g *game) gamePoint(x, y int) (int, int) {
	w, _ := g.desktopSize()
	b := g.outputCanvas().Image().Bounds()
	y -= g.toolbarHeader() * w / 960
	if y < 0 {
		return -1000, -1000
	}
	return x * b.Dx() / w, y * b.Dx() / w
}
func (g *game) toolbarSession() *town.Session {
	if g.play != nil {
		return g.play
	}
	if g.flow != nil {
		return g.flow.Town
	}
	return nil
}
func (g *game) syncAssistance() {
	if g.quest != nil && g.quest.state != nil {
		g.quest.state.Assistance = g.toolbar.assist
		g.quest.state.ApplyAssistance()
	}
}
func (g *game) rememberToolbar() {
	p, err := toolbarPreferencesPath()
	if err == nil {
		err = saveToolbarPreferences(p, g.toolbar.prefs)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		g.toolbar.message = toolbarStatus{key: "remake.error.preferences.save"}
	}
}
func (g *game) toolbarAction(i int) {
	t := &g.toolbar
	t.menu = 0
	defer g.resizeToolbarWindow()
	switch i {
	case 0, 1:
		mode := []string{"ega", "hd"}[i]
		if i == 1 && (g.strings == nil || !g.hdInstalled()) {
			t.message = toolbarStatus{key: "remake.error.hd.missing"}
			t.help = true
			return
		}
		if err := g.setGraphics(mode); err != nil {
			t.message = toolbarStatus{key: "remake.error.display"}
			t.help = true
		}
		g.displayEvent(mode)
	case 2:
		t.quick = !t.quick
		if t.quick {
			t.hidden = false
			g.displaySettings.Open = false
		}
		t.character = false
		t.focus = 0
	case 3:
		if err := g.setMusic(!g.musicEnabled); err != nil {
			g.musicUnavailableNotice()
		}
		g.displayEvent(fmt.Sprintf("music-%t", g.musicEnabled))
	case 4:
		t.character, t.help, t.paused = false, false, false
		t.quick = false
		g.toggleDisplayPanel()
	case 5:
		t.paused = !t.paused
	case 6:
		t.help = !t.help
	case 7:
		t.hidden = !t.hidden
		if t.hidden {
			t.quick, t.character, t.help = false, false, false
		}
	case 8:
		t.assist.NoFatigue = !t.assist.NoFatigue
	case 9:
		next := map[int]int{0: 2, 1: 2, 2: 3, 3: 6, 6: 1}[t.assist.EnemyFatigue]
		if t.assist.EnemyFatigue == 0 && t.prefs.EnemyMultiplier > 1 {
			next = t.prefs.EnemyMultiplier
		}
		t.assist.EnemyFatigue = next
		t.prefs.EnemyMultiplier = next
		g.rememberToolbar()
	case 10:
		t.assist.FearImmune = !t.assist.FearImmune
	case 11:
		t.character = true
		t.focus = 0
		t.message = toolbarStatus{}
	case 12:
		t.assist = battle.Assistance{}
	case 13:
		t.prefs.RepeatShot = !t.prefs.RepeatShot
		g.rememberToolbar()
		g.displayEvent("repeat-shot")
	case 14:
		t.prefs.FastBattle = !t.prefs.FastBattle
		g.rememberToolbar()
		g.displayEvent("fast-battle")
	case 15:
		g.requestRoundSave()
		t.release = true
		g.displayEvent("round-save")
		return
	case 8 + battleMarkerSpeedButton:
		switch t.prefs.BattleMarkerSpeedPercent {
		case normalBattleMarkerSpeed:
			t.prefs.BattleMarkerSpeedPercent = 150
		case 150:
			t.prefs.BattleMarkerSpeedPercent = 200
		default:
			t.prefs.BattleMarkerSpeedPercent = normalBattleMarkerSpeed
		}
		g.rememberToolbar()
		g.displayEvent("battle-marker-speed")
	}
	t.release = true
	g.syncAssistance()
	if g.logInput {
		fmt.Printf("toolbar action=%d no_fatigue=%t enemy_multiplier=%d fear_immune=%t\n", i, t.assist.NoFatigue, t.assist.Multiplier(), t.assist.FearImmune)
	}
	g.displayEvent(fmt.Sprintf("toolbar-%d", i))
}

func (g *game) resizeToolbarWindow() {
	if !g.interactive || g.touch != nil {
		return
	}
	w, _ := ebiten.WindowSize()
	dw, dh := g.desktopSize()
	ebiten.SetWindowSize(w, dh*w/dw)
}

func (g *game) strengthenFromToolbar(kind string, value string) {
	t := &g.toolbar
	if g.quest != nil && g.quest.state != nil {
		t.message = toolbarStatus{key: "remake.error.assist.battle"}
		return
	}
	s := g.toolbarSession()
	if s == nil {
		t.message = toolbarStatus{key: "remake.error.party"}
		return
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		t.message = toolbarStatus{key: "remake.error.number"}
		return
	}
	count, err := s.Strengthen(t.all, kind, n)
	if err != nil {
		t.message = toolbarStatus{key: err.Error()}
		return
	}
	// 世界隊伍與城鎮持有同一份角色，回城／新戰鬥也應看到修改。
	if g.play == s {
		g.worldParty = s.Party
	}
	t.message = toolbarStatus{key: "remake.assist.done", args: []any{count}}
	if g.logInput {
		raw, _ := json.Marshal(s.Party)
		fmt.Printf("toolbar-party %s\n", raw)
	}
	g.rememberToolbar()
	g.displayEvent("strengthen-" + kind)
}
func (g *game) characterAction(i int) {
	t := &g.toolbar
	switch i {
	case 0:
		t.all = false
	case 1:
		t.all = true
	case 3:
		g.strengthenFromToolbar("stats", t.prefs.Stats)
	case 5:
		g.strengthenFromToolbar("skills", t.prefs.Skills)
	case 7:
		g.strengthenFromToolbar("gold", t.prefs.Gold)
	case 8:
		t.character = false
		t.release = true
	}
}

// 回到遊戲前等待全部鍵鈕釋放，避免方向鍵／Enter 穿透到遭遇與世界移動。
func (g *game) toolbarInputHeld() bool {
	return len(inpututil.AppendPressedKeys(nil)) > 0 || g.ptr.held || g.ptr.rightHeld
}
func (g *game) updateToolbar() (bool, error) {
	t := &g.toolbar
	if !t.ready {
		root, _ := fs.Sub(toolbarFonts, "toolbarfont")
		f, err := font.LoadFS(root, "toolbar")
		if err != nil {
			return true, err
		}
		t.face = f
		t.prefs = defaultToolbarPreferences()
		path, err := toolbarPreferencesPath()
		if err == nil {
			t.prefs, err = loadToolbarPreferences(path)
		}
		if err != nil {
			t.message = toolbarStatus{key: "remake.error.preferences.load"}
			t.help = true
		}
		_ = g.setTextPercent(t.prefs.TextPercent)
		if err := g.applyGameFonts(); err != nil {
			t.prefs.GameFont = "current"
			t.prefs.EnglishFont = "current"
			_ = g.applyGameFonts()
			t.message = toolbarStatus{key: "remake.error.font"}
			t.help = true
		}
		t.ready = true
	}
	g.syncAssistance()
	x, y := g.ptr.x, g.ptr.y
	w, _ := g.desktopSize()
	p := image.Pt(x*960/w, y*960/w)
	click := g.ptr.left
	if g.updateLiveControls(p, click) {
		return true, nil
	}
	for _, hot := range []struct {
		k      ebiten.Key
		action int
	}{{ebiten.KeyF1, 6}, {ebiten.KeyF5, 15}, {ebiten.KeyF8, 2}, {ebiten.KeyF7, 5}, {ebiten.KeyF12, 7}, {ebiten.KeyF9, 3}, {ebiten.KeyF10, 4}} {
		if inpututil.IsKeyJustPressed(hot.k) {
			g.toolbarAction(hot.action)
			return true, nil
		}
	}
	if t.release {
		// 設定頁持續攔截遊戲輸入，控制項間切換不需要等待釋放。
		// 釋放閘門只在返回遊戲時生效。
		if t.quick || t.character || t.help || t.paused || g.displaySettings.Open {
			t.release = false
		} else {
			if !g.toolbarInputHeld() {
				t.release = false
				if g.logInput {
					fmt.Println("toolbar-input-ready")
				}
			}
			return true, nil
		}
	}
	if click && !t.hidden && p.Y < g.toolbarHeader() {

		if t.quick {
			for i, r := range toolbarQuick {
				if p.In(r) {
					g.toolbarAction(i + 8)
					return true, nil
				}
			}
		}
		return true, nil
	}
	if t.character {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			t.character = false
			t.release = true
			g.resizeToolbarWindow()
			g.displayEvent("toolbar-back-character")
			return true, nil
		}
		if click {
			for i, r := range toolbarCharacter {
				if p.In(r) {
					t.focus = i
					g.characterAction(i)
					g.displayEvent(fmt.Sprintf("toolbar-field-%d", i))
				}
			}
		}
		toolbarFocus(&t.focus, len(toolbarCharacter))
		var field *string
		switch t.focus {
		case 2:
			field = &t.prefs.Stats
		case 4:
			field = &t.prefs.Skills
		case 6:
			field = &t.prefs.Gold
		}
		if field != nil {
			for _, c := range ebiten.AppendInputChars(nil) {
				if c >= '0' && c <= '9' && len(*field) < 8 {
					*field += string(c)
				}
			}
			if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && len(*field) > 0 {
				*field = (*field)[:len(*field)-1]
			}
			if (ebiten.IsKeyPressed(ebiten.KeyControlLeft) || ebiten.IsKeyPressed(ebiten.KeyControlRight)) && inpututil.IsKeyJustPressed(ebiten.KeyA) {
				*field = ""
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) {
			g.characterAction(t.focus)
		}
		return true, nil
	}
	if g.displaySettings.Open {
		return false, nil
	}
	if t.help || t.paused || t.quick {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			t.help = false
			t.paused = false
			t.quick = false
			t.release = true
			g.resizeToolbarWindow()
			g.displayEvent("toolbar-back")
		}
		if t.quick && !t.help && !t.paused {
			toolbarFocus(&t.focus, len(toolbarQuick))
			if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
				g.toolbarAction(t.focus + 8)
			}
		}
		return true, nil
	}
	return false, nil
}
func toolbarFocus(index *int, count int) {
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) || inpututil.IsKeyJustPressed(ebiten.KeyArrowRight) || inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) {
		*index = (*index + 1) % count
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft) || inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) {
		*index = (*index + count - 1) % count
	}
}

func (g *game) Draw(dst *ebiten.Image) {
	if !g.interactive {
		g.drawGame(dst)
		return
	}
	if g.touch != nil {
		g.drawTouch(dst)
		return
	}
	g.drawDesktop(dst)
}

// drawDesktop 畫桌面版面：上方工具列、下方遊戲區。dst 的大小是 desktopSize。
func (g *game) drawDesktop(dst *ebiten.Image) {
	t := &g.toolbar
	b := g.outputCanvas().Image().Bounds()
	if t.gameLayer == nil || t.gameLayer.Bounds() != b {
		t.gameLayer = ebiten.NewImage(b.Dx(), b.Dy())
	}
	t.gameLayer.Clear()
	g.drawGame(t.gameLayer)
	w, _ := g.desktopSize()
	scale := float64(w) / 960
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(w)/float64(b.Dx()), float64(w)/float64(b.Dx()))
	op.GeoM.Translate(0, float64(g.toolbarHeader())*scale)
	dst.DrawImage(t.gameLayer, &op)
	if t.face == nil {
		return
	}
	if t.uiLayer == nil {
		t.uiLayer = ebiten.NewImage(960, 600+toolbarQuick[len(toolbarQuick)-1].Max.Y+8)
	}
	t.uiLayer.Clear()
	g.drawToolbar(t.uiLayer)
	op = ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	dst.DrawImage(t.uiLayer, &op)
	if t.awaitFrame {
		fmt.Printf("toolbar-frame hd=%t header=%d\n", g.hd != nil, g.toolbarHeader())
		t.awaitFrame = false
	}
}
func toolbarRect(dst *ebiten.Image, r image.Rectangle, c color.RGBA) {
	vector.DrawFilledRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), c, false)
}

func (g *game) toolbarTextFont(text string) *font.Font {
	if g.cjk != nil {
		for _, ch := range text {
			if ch != ' ' && !g.toolbar.face.HasRune(ch) {
				return g.cjk
			}
		}
	}
	return g.toolbar.face
}

func (g *game) toolbarText(dst *ebiten.Image, x, y int, s string) {
	g.toolbarTextFont(s).DrawBase(dst, x, y, s, 230, 235, 245)
}

func (g *game) toolbarLine(dst *ebiten.Image, x, y, maxWidth int, text string) {
	face := g.toolbarTextFont(text)
	face.DrawBase(dst, x, y, fitToolbarText(face, text, maxWidth), 230, 235, 245)
}

func (g *game) toolbarButton(dst *ebiten.Image, r image.Rectangle, s string, on, focus bool) {
	c := color.RGBA{42, 52, 70, 255}
	if on {
		c = color.RGBA{40, 90, 115, 255}
	}
	toolbarRect(dst, r, c)
	if focus {
		vector.StrokeRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 1, color.RGBA{240, 204, 115, 255}, false)
	}
	w, h := g.toolbarTextFont(s).Measure(s)
	if w <= r.Dx()-12 && h <= r.Dy()-8 {
		g.toolbarText(dst, r.Min.X+6, r.Min.Y+6, s)
	} else if w > 0 {
		label := ebiten.NewImage(w, h)
		// 每幀暫時紋理：Ebiten 要等 Go GC 才回收，不立即釋放會累積 GPU 記憶體。
		defer label.Deallocate()
		g.toolbarText(label, 0, 0, s)
		scale := float64(r.Dx()-12) / float64(w)
		if fit := float64(r.Dy()-8) / float64(h); fit < scale {
			scale = fit
		}
		var op ebiten.DrawImageOptions
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(float64(r.Min.X+6), float64(r.Min.Y)+(float64(r.Dy())-float64(h)*scale)/2)
		op.Filter = ebiten.FilterLinear
		dst.DrawImage(label, &op)
	}
}
func (g *game) drawToolbar(dst *ebiten.Image) {
	t := &g.toolbar
	if !t.hidden {
		toolbarRect(dst, image.Rect(0, 0, 960, g.toolbarHeader()), color.RGBA{22, 28, 40, 255})

		if t.quick {
			for i, s := range []string{fmt.Sprintf(g.interfaceText("remake.assist.fatigue"), g.toolbarOn(t.assist.NoFatigue)), fmt.Sprintf(g.interfaceText("remake.assist.enemy"), t.assist.Multiplier()), fmt.Sprintf(g.interfaceText("remake.assist.fear"), g.toolbarOn(t.assist.FearImmune)), g.interfaceText("remake.assist.permanent"), g.interfaceText("remake.assist.reset")} {
				g.toolbarButton(dst, toolbarQuick[i], s, i == 0 && t.assist.NoFatigue || i == 1 && t.assist.Multiplier() > 1 || i == 2 && t.assist.FearImmune, t.focus == i && !t.character)
			}
			label := fmt.Sprintf(g.interfaceText("remake.assist.repeat_shot"), g.toolbarOn(t.prefs.RepeatShot))
			g.toolbarButton(dst, toolbarQuick[5], label, t.prefs.RepeatShot, t.focus == 5 && !t.character)
			label = fmt.Sprintf(g.interfaceText("remake.assist.fast_battle"), g.toolbarOn(t.prefs.FastBattle))
			g.toolbarButton(dst, toolbarQuick[6], label, t.prefs.FastBattle, t.focus == 6 && !t.character)
			g.toolbarButton(dst, toolbarQuick[7], g.interfaceText("remake.battle.save"), false, t.focus == 7 && !t.character)
			speed := t.prefs.BattleMarkerSpeedPercent
			rate := strconv.FormatFloat(float64(speed)/normalBattleMarkerSpeed, 'f', -1, 64)
			label = fmt.Sprintf(g.interfaceText("remake.assist.marker_speed"), rate)
			g.toolbarButton(dst, toolbarQuick[battleMarkerSpeedButton], label,
				speed != normalBattleMarkerSpeed, t.focus == battleMarkerSpeedButton && !t.character)
		}
	}
	g.drawRepeatShotNotice(dst)
	if t.character || t.help || t.paused {
		toolbarRect(dst, image.Rect(184, 136, 888, 554), color.RGBA{25, 32, 46, 250})
		if t.character {
			g.toolbarText(dst, 208, 156, g.interfaceText("remake.assist.permanent"))
			g.toolbarText(dst, 208, 210, g.interfaceText("remake.assist.target"))
			labels := []string{g.interfaceText("remake.assist.speaker"), g.interfaceText("remake.assist.party"), t.prefs.Stats, g.interfaceText("remake.assist.apply"), t.prefs.Skills, g.interfaceText("remake.assist.apply"), t.prefs.Gold, g.interfaceText("remake.assist.topup"), g.interfaceText("remake.back")}
			for i, s := range labels {
				g.toolbarButton(dst, toolbarCharacter[i], s, i == 0 && !t.all || i == 1 && t.all, t.focus == i)
			}
			g.toolbarText(dst, 208, 270, g.interfaceText("remake.assist.stats"))
			g.toolbarText(dst, 208, 330, g.interfaceText("remake.assist.skills"))
			g.toolbarText(dst, 208, 390, g.interfaceText("remake.assist.gold"))
			g.toolbarText(dst, 208, 440, g.interfaceText("remake.assist.warning"))
			g.toolbarLine(dst, 208, 470, 656, g.toolbarStatusText(t.message))
		} else {
			title := g.interfaceText("remake.help.title")
			if t.paused {
				title = g.interfaceText("remake.help.paused")
			}
			g.toolbarText(dst, 208, 160, title)
			for i, s := range []string{g.interfaceText("remake.help.live"), g.interfaceText("remake.help.controls"), g.interfaceText("remake.help.pause"), g.interfaceText("remake.help.navigate"), g.interfaceText("remake.help.numbers"), g.interfaceText("remake.help.assists"), g.interfaceText("remake.help.release"), g.toolbarStatusText(t.message)} {
				g.toolbarLine(dst, 208, 216+i*40, 656, s)
			}
		}
	}
	g.drawDesktopDisplay(dst)
	g.drawLiveControls(dst)
}

func (g *game) drawRepeatShotNotice(dst *ebiten.Image) {
	if !g.toolbar.prefs.RepeatShot || g.toolbar.quick || g.quest == nil || g.quest.state == nil {
		return
	}
	plan := &g.quest.state.Plan
	if plan.Prompt != battle.PromptCommand || plan.RepeatShotError == battle.RepeatShotValid {
		return
	}
	key := map[battle.RepeatShotError]string{
		battle.RepeatShotNoAmmo:        "remake.repeat_shot.ammo",
		battle.RepeatShotNotLoaded:     "remake.repeat_shot.load",
		battle.RepeatShotWeaponChanged: "remake.repeat_shot.weapon",
		battle.RepeatShotInvalidTarget: "remake.repeat_shot.target",
	}[plan.RepeatShotError]
	y := g.toolbarHeader() + 6
	toolbarRect(dst, image.Rect(430, y, 952, y+34), color.RGBA{25, 32, 46, 245})
	g.toolbarLine(dst, 438, y+7, 506, g.interfaceText(key))
}

func (g *game) toolbarOn(on bool) string {
	if on {
		return g.interfaceText("remake.state.on")
	}
	return g.interfaceText("remake.state.off")
}
