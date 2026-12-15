package input

import "image"

// TouchLayout 是觸控版面（SPEC-047 第 5 節）。座標是畫面像素；DP 是每 dp 的像素數。
//
// 遊戲區是置中的 16:10。20:9 手機橫放時兩側各剩約 128 dp：左側欄放 ☰ 選單與返回，
// 右側欄放情境鍵。兩側不足 SideMinDp（16:9 手機、平板）時，情境鍵改成畫面下緣的半透明列，
// 只在需要時出現。
type TouchLayout struct {
	Screen, Game image.Rectangle
	Left, Right  image.Rectangle
	// Bottom 為真時情境鍵排在下緣。
	Bottom bool
	DP     float64
}

const (
	// SideMinDp 是兩側欄放得下情境鍵的最小寬度。
	SideMinDp = 96
	// ButtonDp 是觸控目標的建議下限（Android 無障礙指引）。
	ButtonDp = 48
	// GapDp 是按鍵之間與按鍵到邊緣的間距。
	GapDp = 8
	// systemNarrowDp 是左側欄窄到這個寬度以下時，系統鍵改疊在遊戲區左上角。
	systemNarrowDp = 32
	// keyMaxDp 是情境鍵的最大高度；鍵少時不拉成一整條。
	keyMaxDp = 72
	// bottomRowDp 是下緣情境鍵列的高度。
	bottomRowDp = 56
)

// NewTouchLayout 依畫面像素與密度算出版面。
func NewTouchLayout(w, h int, dp float64) TouchLayout {
	if dp < 1 {
		dp = 1
	}
	gw := min(w, h*16/10)
	gh := gw * 10 / 16
	x, y := (w-gw)/2, (h-gh)/2
	l := TouchLayout{
		Screen: image.Rect(0, 0, w, h),
		Game:   image.Rect(x, y, x+gw, y+gh),
		Left:   image.Rect(0, 0, x, h),
		Right:  image.Rect(x+gw, 0, w, h),
		DP:     dp,
	}
	l.Bottom = float64(x) < SideMinDp*dp
	return l
}

func (l TouchLayout) px(v float64) int { return int(v * l.DP) }

// SystemButtons 是 ☰ 選單與返回。左側欄夠寬時排在欄內上方；太窄時以半透明鍵疊在
// 遊戲區左上角。
func (l TouchLayout) SystemButtons() [2]image.Rectangle {
	gap, h := l.px(GapDp), l.px(keyMaxDp)
	if l.Left.Dx() >= l.px(systemNarrowDp) {
		inset := min(gap, l.Left.Dx()/8)
		r := image.Rect(l.Left.Min.X+inset, gap, l.Left.Max.X-inset, gap+h)
		return [2]image.Rectangle{r, r.Add(image.Pt(0, h+gap))}
	}
	w := l.px(ButtonDp + GapDp*2)
	r := image.Rect(l.Game.Min.X+gap, l.Game.Min.Y+gap, l.Game.Min.X+gap+w, l.Game.Min.Y+gap+l.px(ButtonDp))
	return [2]image.Rectangle{r, r.Add(image.Pt(w+gap, 0))}
}

// KeyRects 排 n 顆情境鍵，兩側欄模式分 cols 欄、在右側欄垂直置中；下緣模式排成一列，
// 水平置中。
func (l TouchLayout) KeyRects(n, cols int) []image.Rectangle {
	if n <= 0 {
		return nil
	}
	gap := l.px(GapDp)
	out := make([]image.Rectangle, 0, n)
	if l.Bottom {
		h := l.px(bottomRowDp)
		w := min(l.px(SideMinDp), (l.Screen.Dx()-gap*(n+1))/n)
		total := n*w + (n-1)*gap
		x0 := l.Screen.Min.X + (l.Screen.Dx()-total)/2
		y0 := l.Screen.Max.Y - gap - h
		for i := 0; i < n; i++ {
			x := x0 + i*(w+gap)
			out = append(out, image.Rect(x, y0, x+w, y0+h))
		}
		return out
	}
	if cols < 1 {
		cols = 1
	}
	rows := (n + cols - 1) / cols
	area := l.Right.Inset(gap)
	h := min(l.px(keyMaxDp), (area.Dy()-(rows-1)*gap)/rows)
	w := (area.Dx() - (cols-1)*gap) / cols
	total := rows*h + (rows-1)*gap
	y0 := area.Min.Y + (area.Dy()-total)/2
	for i := 0; i < n; i++ {
		c, r := i%cols, i/cols
		x, y := area.Min.X+c*(w+gap), y0+r*(h+gap)
		out = append(out, image.Rect(x, y, x+w, y+h))
	}
	return out
}

// KeyboardRows 是遊戲內英文鍵盤的字母列，依 QWERTY 排列；原版名字只收字母與空白。
var KeyboardRows = []string{"QWERTYUIOP", "ASDFGHJKL", "ZXCVBNM"}

// KeyboardKey 是鍵盤上一顆鍵。Token 是送出的 token：字母是大寫一個字，另有 SPACE、BS、
// RET、ESC。
type KeyboardKey struct {
	Rect  image.Rectangle
	Token string
}

// Keyboard 排出蓋住畫面下半部的鍵盤：三列字母，第四列是取消、空白、退格、確定。
// 回傳的 panel 是鍵盤底板，echo 是底板上方顯示目前輸入的那一條。
func (l TouchLayout) Keyboard() (panel, echo image.Rectangle, keys []KeyboardKey) {
	s := l.Screen
	gap := l.px(GapDp) / 2
	panel = image.Rect(s.Min.X, s.Min.Y+s.Dy()/2, s.Max.X, s.Max.Y)
	echoH := l.px(40)
	echo = image.Rect(s.Min.X, panel.Min.Y-echoH, s.Max.X, panel.Min.Y)
	rowH := (panel.Dy() - gap*5) / 4
	cell := (panel.Dx() - gap*11) / 10
	for r, row := range KeyboardRows {
		n := len(row)
		total := n*cell + (n-1)*gap
		x0 := panel.Min.X + (panel.Dx()-total)/2
		y := panel.Min.Y + gap + r*(rowH+gap)
		for i, ch := range row {
			x := x0 + i*(cell+gap)
			keys = append(keys, KeyboardKey{Rect: image.Rect(x, y, x+cell, y+rowH), Token: string(ch)})
		}
	}
	// 最後一列：取消 2 格、空白 4 格、退格 2 格、確定 2 格，共 10 格寬。
	y := panel.Min.Y + gap + 3*(rowH+gap)
	x := panel.Min.X + gap
	for _, k := range []struct {
		token string
		span  int
	}{{"ESC", 2}, {"SPACE", 4}, {"BS", 2}, {"RET", 2}} {
		w := k.span*cell + (k.span-1)*gap
		keys = append(keys, KeyboardKey{Rect: image.Rect(x, y, x+w, y+rowH), Token: k.token})
		x += w + gap
	}
	return panel, echo, keys
}
