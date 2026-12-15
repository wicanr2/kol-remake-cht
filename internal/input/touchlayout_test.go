package input

import (
	"image"
	"testing"
)

func overlaps(rs []image.Rectangle) bool {
	for i := range rs {
		for j := i + 1; j < len(rs); j++ {
			if rs[i].Overlaps(rs[j]) {
				return true
			}
		}
	}
	return false
}

// 2400×1080、密度 2.625：914×411 dp，遊戲區 658×411 dp，兩側各約 128 dp（SPEC-047 第 5 節）。
func TestTouchLayoutWidePhone(t *testing.T) {
	dp := 2.625
	l := NewTouchLayout(2400, 1080, dp)
	if l.Bottom {
		t.Fatal("20:9 應有兩側欄")
	}
	if l.Game.Dy() != 1080 || l.Game.Dx() != 1728 {
		t.Fatalf("遊戲區 %v", l.Game)
	}
	if side := float64(l.Left.Dx()) / dp; side < 120 || side > 130 {
		t.Fatalf("側欄 %.0f dp", side)
	}
	sys := l.SystemButtons()
	for _, r := range sys {
		if !r.In(l.Left) || float64(r.Dy()) < ButtonDp*dp || float64(r.Dx()) < ButtonDp*dp {
			t.Fatalf("系統鍵 %v 不在左側欄或小於 48 dp", r)
		}
	}
	if sys[0].Overlaps(sys[1]) {
		t.Fatal("系統鍵重疊")
	}
	for _, c := range []struct{ n, cols int }{{2, 1}, {6, 1}, {12, 2}, {6, 2}} {
		keys := l.KeyRects(c.n, c.cols)
		if len(keys) != c.n || overlaps(keys) {
			t.Fatalf("%d 鍵 %d 欄：%v", c.n, c.cols, keys)
		}
		for _, k := range keys {
			if !k.In(l.Right) || float64(k.Dy()) < ButtonDp*dp {
				t.Fatalf("情境鍵 %v 不在右側欄或太矮", k)
			}
		}
	}
}

// 1920×1080、密度 2.625：731×411 dp，兩側約 36 dp，情境鍵改到下緣。
func TestTouchLayoutNarrowPhone(t *testing.T) {
	dp := 2.625
	l := NewTouchLayout(1920, 1080, dp)
	if !l.Bottom {
		t.Fatal("16:9 情境鍵應改到下緣")
	}
	for _, r := range l.SystemButtons() {
		if !r.In(l.Left) {
			t.Fatalf("側欄 %d px 仍夠放系統鍵：%v", l.Left.Dx(), r)
		}
	}
	keys := l.KeyRects(12, 2)
	if len(keys) != 12 || overlaps(keys) {
		t.Fatalf("下緣 12 鍵：%v", keys)
	}
	for _, k := range keys {
		if !k.In(l.Screen) || k.Max.Y < l.Screen.Max.Y-int(80*dp) || float64(k.Dy()) < ButtonDp*dp {
			t.Fatalf("下緣鍵 %v 不在畫面下緣", k)
		}
	}
}

// 平板 16:10 沒有側欄，系統鍵疊在遊戲區左上角。
func TestTouchLayoutTablet(t *testing.T) {
	l := NewTouchLayout(1280, 800, 1)
	if !l.Bottom || l.Left.Dx() != 0 {
		t.Fatalf("平板版面 %+v", l)
	}
	sys := l.SystemButtons()
	for _, r := range sys {
		if !r.In(l.Game) {
			t.Fatalf("系統鍵 %v 應疊在遊戲區內", r)
		}
	}
}

func TestKeyboardCoversBottomHalf(t *testing.T) {
	l := NewTouchLayout(2400, 1080, 2.625)
	panel, echo, keys := l.Keyboard()
	if panel.Min.Y != 540 || panel.Max.Y != 1080 || echo.Max.Y != panel.Min.Y {
		t.Fatalf("鍵盤 %v 回顯 %v", panel, echo)
	}
	if len(keys) != 26+4 {
		t.Fatalf("鍵數 %d", len(keys))
	}
	seen := map[string]bool{}
	var rects []image.Rectangle
	for _, k := range keys {
		seen[k.Token] = true
		rects = append(rects, k.Rect)
		if !k.Rect.In(panel) {
			t.Fatalf("鍵 %s %v 超出底板", k.Token, k.Rect)
		}
	}
	if overlaps(rects) {
		t.Fatal("鍵盤按鍵重疊")
	}
	for _, tok := range []string{"A", "Z", "Q", "M", "SPACE", "BS", "RET", "ESC"} {
		if !seen[tok] {
			t.Fatalf("缺 %s", tok)
		}
	}
}
