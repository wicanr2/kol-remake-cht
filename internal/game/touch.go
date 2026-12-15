package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/wicanr2/kol-remake-cht/internal/flow"
	"github.com/wicanr2/kol-remake-cht/internal/input"
)

// 觸控版面（SPEC-047 第 2、3、5 節）。桌面版的畫面（工具列加遊戲區，desktopSize）照舊
// 畫在一張離屏圖上，再等比放進置中的 16:10 遊戲區；兩側欄畫 ☰ 選單、返回與情境鍵，
// 打字時下半部蓋上遊戲內英文鍵盤。
//
// 觸控輸入換算回桌面座標寫進 g.ptr：點一下是左鍵、長按是右鍵、上下滑是滾輪，
// 之後的可點區、fallback 與狀態機都與滑鼠相同。情境鍵與鍵盤直接送 token。
// ☰ 選單就是桌面版的工具列：平常收合，按 ☰ 才出現在遊戲區上方。

// backRequested 由 Android 的返回回呼設定（RequestBack），遊戲執行緒在下一次 Update 取用。
var backRequested atomic.Bool

// RequestBack 是系統返回鍵。Java 在介面執行緒呼叫，這裡只立旗標。
func RequestBack() { backRequested.Store(true) }

type touchUI struct {
	tracker input.TouchTracker
	layout  input.TouchLayout
	// extraDP 乘上裝置倍率才是每 dp 的像素；桌面模擬用它把視窗當成手機。
	extraDP float64
	// mouse 為真時沒有觸控就讀滑鼠左鍵當手指（桌面 -touch-ui）。
	mouse   bool
	desk    *ebiten.Image
	queue   []string
	ids     []ebiten.TouchID
	finger  ebiten.TouchID
	mapWalk bool
	// inDesk 是這一次按壓從遊戲區開始，不是按在鍵上。
	inDesk bool
	// ready 表示已記過 touch-ready（驗收工具等它才開始點）。
	ready bool
	labels map[string]*ebiten.Image
}

func newTouchUI(extraDP float64, mouse bool) *touchUI {
	if extraDP <= 0 {
		extraDP = 1
	}
	return &touchUI{extraDP: extraDP, mouse: mouse, finger: -1, labels: map[string]*ebiten.Image{}}
}

// parseTouchFlag 讀 `-touch-ui` 的「寬x高@密度」，例如 1371x617@1.5 是 914×411 dp 的 20:9 手機。
func parseTouchFlag(v string) (w, h int, dp float64, err error) {
	size, density, found := strings.Cut(v, "@")
	if !found {
		density = "1"
	}
	ws, hs, ok := strings.Cut(size, "x")
	if !ok {
		return 0, 0, 0, fmt.Errorf("-touch-ui 要寫成 寬x高@密度：%q", v)
	}
	if w, err = strconv.Atoi(ws); err != nil || w < 320 {
		return 0, 0, 0, fmt.Errorf("-touch-ui 寬度不合：%q", v)
	}
	if h, err = strconv.Atoi(hs); err != nil || h < 200 {
		return 0, 0, 0, fmt.Errorf("-touch-ui 高度不合：%q", v)
	}
	if dp, err = strconv.ParseFloat(density, 64); err != nil || dp < 1 || dp > 4 {
		return 0, 0, 0, fmt.Errorf("-touch-ui 密度不合：%q", v)
	}
	return w, h, dp, nil
}

// enableTouch 換成觸控版面：工具列收進 ☰ 選單。
func (g *game) enableTouch(extraDP float64, mouse bool) {
	g.touch = newTouchUI(extraDP, mouse)
	g.toolbar.hidden = true
}

// layoutTouch 是觸控版的 Layout：畫面用裝置像素，避免縮放兩次。
func (g *game) layoutTouch(ow, oh int) (int, int) {
	t := g.touch
	scale := ebiten.Monitor().DeviceScaleFactor()
	if scale <= 0 {
		scale = 1
	}
	w, h := int(float64(ow)*scale), int(float64(oh)*scale)
	if w < 1 || h < 1 {
		w, h = 960, 600
	}
	if t.layout.Screen.Dx() != w || t.layout.Screen.Dy() != h || t.layout.DP != scale*t.extraDP {
		t.layout = input.NewTouchLayout(w, h, scale*t.extraDP)
	}
	return w, h
}

// deskRect 是桌面畫面等比放進遊戲區的位置。
func (g *game) deskRect() image.Rectangle {
	w, h := g.desktopSize()
	area := g.touch.layout.Game
	if area.Empty() || w <= 0 || h <= 0 {
		return image.Rectangle{}
	}
	sw, sh := area.Dx(), area.Dx()*h/w
	if sh > area.Dy() {
		sh = area.Dy()
		sw = sh * w / h
	}
	x, y := area.Min.X+(area.Dx()-sw)/2, area.Min.Y+(area.Dy()-sh)/2
	return image.Rect(x, y, x+sw, y+sh)
}

func (g *game) toDesk(x, y int) (int, int) {
	r := g.deskRect()
	if r.Empty() {
		return -1000, -1000
	}
	w, h := g.desktopSize()
	return (x - r.Min.X) * w / r.Dx(), (y - r.Min.Y) * h / r.Dy()
}

// readFinger 取這一幀的手指：沿用上一幀那根；放開後換第一根。桌面模擬沒有觸控時讀滑鼠。
func (t *touchUI) readFinger() (bool, int, int) {
	t.ids = ebiten.AppendTouchIDs(t.ids[:0])
	for _, id := range t.ids {
		if id == t.finger {
			x, y := ebiten.TouchPosition(id)
			return true, x, y
		}
	}
	if len(t.ids) > 0 {
		t.finger = t.ids[0]
		x, y := ebiten.TouchPosition(t.finger)
		return true, x, y
	}
	t.finger = -1
	if t.mouse {
		x, y := ebiten.CursorPosition()
		return ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft), x, y
	}
	return false, 0, 0
}

// touchChrome 是目前畫面上的鍵：系統鍵、情境鍵與鍵盤。
type touchChrome struct {
	system   [2]image.Rectangle
	keys     []touchKey
	keyRects []image.Rectangle
	typing   bool
	text     string
	max      int
	panel    image.Rectangle
	echo     image.Rectangle
	board    []input.KeyboardKey
}

func (g *game) touchChrome() touchChrome {
	l := g.touch.layout
	c := touchChrome{system: l.SystemButtons()}
	c.text, c.max, c.typing = g.typingField()
	if c.typing {
		c.panel, c.echo, c.board = l.Keyboard()
		return c
	}
	var cols int
	c.keys, cols = g.contextKeys()
	c.keyRects = l.KeyRects(len(c.keys), cols)
	return c
}

// hitChrome 回傳點在哪一顆鍵上：系統鍵、情境鍵或鍵盤；都沒點到時 ok 為假。
// 鍵盤底板上沒點到鍵也算點在鍵盤上，不往下傳給遊戲。
func (c touchChrome) hit(p image.Point) (system int, tokens []string, ok bool) {
	for i, r := range c.system {
		if p.In(r) {
			return i, nil, true
		}
	}
	if c.typing {
		for _, k := range c.board {
			if p.In(k.Rect) {
				return -1, []string{k.Token}, true
			}
		}
		return -1, nil, p.In(c.panel) || p.In(c.echo)
	}
	for i, r := range c.keyRects {
		if p.In(r) {
			return -1, c.keys[i].Tokens, true
		}
	}
	return -1, nil, false
}

// readTouch 把這一幀的觸控換成 g.ptr 與要送的 token。
func (g *game) readTouch() {
	t := g.touch
	down, x, y := t.readFinger()
	gestures := t.tracker.Step(down, x, y, t.layout.DP)
	g.ptr = pointerState{}
	t.queue = t.queue[:0]
	if backRequested.Swap(false) {
		g.touchBack()
	}
	chrome := g.touchChrome()
	desk := g.deskRect()
	if t.tracker.JustDown() {
		// 驗收工具等這一行才放開：更新很慢時，太早放開遊戲根本看不到這一下。
		g.logTouch("down", image.Pt(x, y), nil)
		_, _, onKey := chrome.hit(image.Pt(x, y))
		t.inDesk = !onKey && image.Pt(x, y).In(desk)
		t.mapWalk = false
		if t.inDesk && g.toolbarIdle() {
			g.ptr.x, g.ptr.y = g.toDesk(x, y)
			cx, cy := g.cursorPosition()
			switch {
			case g.updateMapMouseDirection(cx, cy):
				// 地圖上按下就走一步，按住依鍵盤長按的節拍連走（D3、D6）。
				t.tracker.Claim()
				t.mapWalk = true
				g.ptr.left = true
			case g.flow != nil && g.flow.Scene == flow.SceneEditor:
				// 編輯器的畫布要能拖著畫：按下就點，之後跟著手指。
				t.tracker.Claim()
				g.ptr.left = true
			}
		}
	}
	if hx, hy, ticks, ok := t.tracker.Held(); ok && t.inDesk {
		g.ptr.x, g.ptr.y = g.toDesk(hx, hy)
		g.ptr.held = true
		if t.mapWalk {
			if !g.walkingInput() {
				// 走進建築或遇到等待頁就停，放開再按才重新走（MovementGate 的觸控版）。
				t.mapWalk = false
			} else if ticks > 1 && input.RepeatMovement(ticks) {
				g.ptr.walk = true
			}
		}
	}
	for _, ge := range gestures {
		p := image.Pt(ge.X, ge.Y)
		switch ge.Kind {
		case input.GestureTap:
			if system, tokens, ok := chrome.hit(p); ok {
				switch system {
				case 0:
					g.toggleTouchMenu()
				case 1:
					g.touchBack()
				default:
					t.queue = append(t.queue, tokens...)
				}
				g.logTouch("tap-key", p, tokens)
				continue
			}
			if p.In(desk) {
				g.ptr.x, g.ptr.y = g.toDesk(p.X, p.Y)
				g.ptr.left, g.ptr.tap = true, true
				g.logTouch("tap", p, nil)
			}
		case input.GestureLongPress:
			if t.inDesk {
				g.ptr.x, g.ptr.y = g.toDesk(p.X, p.Y)
				g.ptr.right = true
				g.logTouch("long-press", p, nil)
			}
		case input.GestureSwipe:
			if t.inDesk {
				if ge.Token == "U" {
					g.ptr.wheel = 1
				} else {
					g.ptr.wheel = -1
				}
				g.ptr.wheelSteps++
				g.logTouch("swipe-"+ge.Token, p, nil)
			}
		}
	}
}

// toolbarIdle 表示工具列與設定面板都沒有開著；開著時地圖與編輯器不搶按壓。
func (g *game) toolbarIdle() bool {
	t := &g.toolbar
	return t.hidden && t.menu == 0 && !t.quick && !t.character && !t.help && !t.paused && !g.displaySettings.Open
}

// touchTokens 是這一幀由情境鍵、鍵盤與返回鍵送出的 token。
func (g *game) touchTokens() []string {
	if g.touch == nil {
		return nil
	}
	return g.touch.queue
}

// toggleTouchMenu 是 ☰：顯示或收合工具列（等同 F12）。
func (g *game) toggleTouchMenu() {
	g.toolbarAction(7)
}

// touchBack 是返回鍵（D7）。先關掉開著的面板；遊戲畫面依序送 ESC、選 U-TURN，
// 兩者都沒有就打開 ☰ 選單。
func (g *game) touchBack() {
	t := &g.toolbar
	switch {
	case t.menu != 0:
		t.menu = 0
		t.release = true
	case t.character:
		t.character = false
		t.release = true
	case t.help || t.paused || t.quick:
		t.help, t.paused, t.quick = false, false, false
		t.release = true
	case g.displaySettings.Open:
		g.displaySettings.Open = false
	case !t.hidden:
		g.toolbarAction(7)
	default:
		if tokens := g.backTokens(); len(tokens) > 0 {
			g.touch.queue = append(g.touch.queue, tokens...)
		} else {
			g.toolbarAction(7)
		}
	}
	g.displayEvent("touch-back")
}

func (g *game) logTouch(kind string, p image.Point, tokens []string) {
	if !g.logInput {
		return
	}
	fmt.Fprintf(os.Stderr, "touch %s at=(%d,%d) keys=%v\n", kind, p.X, p.Y, tokens)
}

// drawTouch 畫觸控版面：桌面畫面放進遊戲區，再畫兩側欄、情境鍵與鍵盤。
func (g *game) drawTouch(dst *ebiten.Image) {
	t := g.touch
	dst.Fill(color.Black)
	w, h := g.desktopSize()
	if t.desk == nil || t.desk.Bounds().Dx() != w || t.desk.Bounds().Dy() != h {
		if t.desk != nil {
			t.desk.Deallocate()
		}
		t.desk = ebiten.NewImage(w, h)
	}
	t.desk.Clear()
	g.drawDesktop(t.desk)
	r := g.deskRect()
	if !r.Empty() {
		var op ebiten.DrawImageOptions
		op.GeoM.Scale(float64(r.Dx())/float64(w), float64(r.Dy())/float64(h))
		op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
		op.Filter = ebiten.FilterLinear
		dst.DrawImage(t.desk, &op)
	}
	if g.toolbar.face == nil {
		return
	}
	c := g.touchChrome()
	overlay := t.layout.Left.Dx() < c.system[0].Dx()
	g.touchButton(dst, c.system[0], g.interfaceText("remake.touch.menu"), !g.toolbar.hidden, overlay, true)
	g.touchButton(dst, c.system[1], g.interfaceText("remake.touch.back"), false, overlay, false)
	if c.typing {
		g.drawTouchKeyboard(dst, c)
		return
	}
	for i, k := range c.keys {
		g.touchButton(dst, c.keyRects[i], k.Text, false, t.layout.Bottom, false)
	}
}

func (g *game) drawTouchKeyboard(dst *ebiten.Image, c touchChrome) {
	toolbarRect(dst, c.echo, color.RGBA{14, 18, 26, 235})
	toolbarRect(dst, c.panel, color.RGBA{14, 18, 26, 235})
	echo := c.text + "_　" + strconv.Itoa(len([]rune(c.text))) + "/" + strconv.Itoa(c.max)
	pad := c.echo.Dy() / 8
	g.touchLabel(dst, c.echo.Inset(pad), echo, false)
	names := map[string]string{
		"ESC": "remake.touch.cancel", "SPACE": "remake.touch.space",
		"BS": "remake.touch.backspace", "RET": "remake.touch.ok",
	}
	for _, k := range c.board {
		text := k.Token
		if key, ok := names[k.Token]; ok {
			text = g.interfaceText(key)
		}
		g.touchButton(dst, k.Rect, text, false, false, false)
	}
}

// touchButton 畫一顆鍵。translucent 用在疊在遊戲畫面上的鍵；menu 在字前加 ☰ 的三條橫線。
func (g *game) touchButton(dst *ebiten.Image, r image.Rectangle, text string, on, translucent, menu bool) {
	if r.Empty() {
		return
	}
	bg := color.RGBA{42, 52, 70, 255}
	if on {
		bg = color.RGBA{40, 90, 115, 255}
	}
	if translucent {
		bg.A = 170
		bg.R, bg.G, bg.B = bg.R*170/255, bg.G*170/255, bg.B*170/255
	}
	toolbarRect(dst, r, bg)
	vector.StrokeRect(dst, float32(r.Min.X)+0.5, float32(r.Min.Y)+0.5, float32(r.Dx())-1, float32(r.Dy())-1, 1, color.RGBA{90, 104, 130, 255}, false)
	inner := r.Inset(max(2, min(r.Dx(), r.Dy())/10))
	if menu {
		// ☰ 用三條橫線畫，不靠字型裡有沒有這個符號。
		bar := max(2, inner.Dy()/14)
		bw := min(inner.Dx()/2, inner.Dy()*2/3)
		x := inner.Min.X + (inner.Dx()-bw)/2
		for i := 0; i < 3; i++ {
			y := inner.Min.Y + inner.Dy()/10 + i*bar*3
			toolbarRect(dst, image.Rect(x, y, x+bw, y+bar), color.RGBA{230, 235, 245, 255})
		}
		inner.Min.Y += inner.Dy()/10 + bar*9
	}
	g.touchLabel(dst, inner, text, true)
}

// touchLabel 把字以工具列字型畫進 r：等比放大到約 18 dp 高，放不下就縮小；center 為真時置中。
func (g *game) touchLabel(dst *ebiten.Image, r image.Rectangle, text string, center bool) {
	if text == "" || r.Empty() {
		return
	}
	t := g.touch
	label := t.labels[text]
	if label == nil {
		w, h := g.toolbarTextFont(text).Measure(text)
		if w <= 0 || h <= 0 {
			return
		}
		label = ebiten.NewImage(w, h)
		g.toolbarText(label, 0, 0, text)
		if len(t.labels) > 256 {
			for k, img := range t.labels {
				img.Deallocate()
				delete(t.labels, k)
			}
		}
		t.labels[text] = label
	}
	b := label.Bounds()
	scale := 18 * t.layout.DP / float64(b.Dy())
	if s := float64(r.Dx()) / float64(b.Dx()); s < scale {
		scale = s
	}
	if s := float64(r.Dy()) / float64(b.Dy()); s < scale {
		scale = s
	}
	w, h := float64(b.Dx())*scale, float64(b.Dy())*scale
	x := float64(r.Min.X)
	if center {
		x += (float64(r.Dx()) - w) / 2
	}
	y := float64(r.Min.Y) + (float64(r.Dy())-h)/2
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x, y)
	op.Filter = ebiten.FilterLinear
	dst.DrawImage(label, &op)
}

// touchSnapshot 是觸控版快照多記的一段（只在觸控版面出現，桌面收據格式不變）：
// 畫面上的情境鍵與鍵盤、☰ 選單，以及書本各頁的游標，讓模擬器驗收只靠記錄就能核對每一下。
func (g *game) touchSnapshot() map[string]any {
	out := map[string]any{"menu_open": !g.toolbar.hidden,
		"fps": math.Round(ebiten.ActualFPS()*10) / 10, "tps": math.Round(ebiten.ActualTPS()*10) / 10}
	keys, cols := g.contextKeys()
	if len(keys) > 0 {
		tokens := make([]string, 0, len(keys))
		texts := make([]string, 0, len(keys))
		for _, k := range keys {
			tokens = append(tokens, strings.Join(k.Tokens, " "))
			texts = append(texts, k.Text)
		}
		out["keys"], out["key_text"], out["key_cols"] = tokens, texts, cols
	}
	if text, max, ok := g.typingField(); ok {
		out["typing"], out["typing_max"] = text, max
	}
	if g.play != nil && g.play.BettingAmount() {
		out["bet"] = g.play.BetDigits()
	}
	// 戰場規劃段：指令列、白框、輪到誰與目標格游標。`-trace-detail` 才會進戰鬥快照，
	// 觸控驗收要靠它們找圖示與格子，所以另記在這一節。
	if q := g.quest; q != nil && q.state != nil {
		s := q.state
		out["battle"] = map[string]any{"bar": s.Plan.Bar, "selected": s.Plan.Selected,
			"cursor": s.Cursor, "cell": []int{s.Plan.Cursor.Row, s.Plan.Cursor.Col}}
	}
	if f := g.flow; f != nil {
		book := map[string]any{"menu_cursor": f.MenuCursor, "select_cursor": f.SelectCursor,
			"edit_cursor": f.EditCursor}
		if f.Roster != nil {
			book["roster"] = len(f.Roster.Occupied())
		}
		if c := f.Create; c != nil {
			book["create"] = map[string]any{"stage": int(c.Stage), "cursor": c.Cursor,
				"name": c.Name, "portrait": c.Portrait}
		}
		if r := f.Remove; r != nil {
			book["delete"] = map[string]any{"cursor": r.Cursor, "confirm": r.Confirm, "deleted": r.Deleted}
		}
		out["book"] = book
	}
	if l := g.touch.layout; !l.Screen.Empty() {
		out["screen"] = []int{l.Screen.Dx(), l.Screen.Dy()}
		out["dp"] = l.DP
		out["bottom"] = l.Bottom
		// 畫面上的實際位置：桌面影像（含工具列）、系統鍵、情境鍵與鍵盤，驗收工具據此點按。
		w, h := g.desktopSize()
		out["desk"] = map[string]any{"rect": rectList(g.deskRect()), "size": []int{w, h},
			"header": g.toolbarHeader()}
		// 遊戲邏輯座標（可點區與游標用的座標）換到畫面：螢幕 = 原點 + 邏輯座標 × 倍率。
		if r := g.deskRect(); !r.Empty() && w > 0 && h > 0 {
			b := g.outputCanvas().Image().Bounds()
			mul := 1.0
			if g.hd != nil {
				mul = 2
			}
			kx := mul * float64(r.Dx()) / float64(b.Dx())
			ky := mul * float64(w) / float64(b.Dx()) * float64(r.Dy()) / float64(h)
			y0 := float64(r.Min.Y) + float64(g.toolbarHeader()*w/960)*float64(r.Dy())/float64(h)
			out["canvas_map"] = []float64{float64(r.Min.X), y0, kx, ky}
		}
		var targets []any
		for _, t := range g.flowTargets() {
			row := map[string]any{"rect": rectList(t.Rect), "tokens": t.Tokens}
			if len(t.Preview) > 0 {
				row["preview"] = t.Preview
			}
			targets = append(targets, row)
		}
		if len(targets) > 0 {
			out["targets"] = targets
		}
		c := g.touchChrome()
		out["system"] = []any{rectList(c.system[0]), rectList(c.system[1])}
		rects := make([]any, 0, len(c.keyRects)+len(c.board))
		for _, r := range c.keyRects {
			rects = append(rects, rectList(r))
		}
		out["key_rects"] = rects
		if c.typing {
			board := map[string]any{}
			for _, k := range c.board {
				if _, ok := board[k.Token]; !ok {
					board[k.Token] = rectList(k.Rect)
				}
			}
			out["keyboard"] = board
		}
	}
	return out
}

func rectList(r image.Rectangle) []int {
	return []int{r.Min.X, r.Min.Y, r.Max.X, r.Max.Y}
}
