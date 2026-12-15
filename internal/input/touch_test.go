package input

import (
	"reflect"
	"testing"
)

// press 讓手指在 (x, y) 按住 ticks 幀再放開，回傳全部手勢。
func press(t *TouchTracker, x, y, ticks int, dp float64) []Gesture {
	var out []Gesture
	for i := 0; i < ticks; i++ {
		out = append(out, t.Step(true, x, y, dp)...)
	}
	return append(out, t.Step(false, x, y, dp)...)
}

func TestTapOnRelease(t *testing.T) {
	var tr TouchTracker
	got := press(&tr, 100, 50, 5, 2)
	want := []Gesture{{Kind: GestureTap, X: 100, Y: 50}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("點一下：%v", got)
	}
	if _, _, _, ok := tr.Held(); ok {
		t.Fatal("放開後仍算按住")
	}
}

func TestLongPressFiresOnceAndSuppressesTap(t *testing.T) {
	var tr TouchTracker
	got := press(&tr, 10, 20, LongPressTicks+20, 1)
	want := []Gesture{{Kind: GestureLongPress, X: 10, Y: 20}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("長按：%v", got)
	}
	tr = TouchTracker{}
	if got := press(&tr, 10, 20, LongPressTicks-1, 1); len(got) != 1 || got[0].Kind != GestureTap {
		t.Fatalf("差一幀不到長按應算點一下：%v", got)
	}
}

func TestSmallJitterStillTaps(t *testing.T) {
	var tr TouchTracker
	tr.Step(true, 100, 100, 2)
	tr.Step(true, 110, 115, 2) // 2 dp／px，容許 20 px
	if got := tr.Step(false, 110, 115, 2); len(got) != 1 || got[0].Kind != GestureTap || got[0].X != 100 {
		t.Fatalf("晃動在容許範圍內仍是點一下：%v", got)
	}
}

func TestSwipeSendsWheelSteps(t *testing.T) {
	var tr TouchTracker
	dp := 2.0
	step := int(SwipeStepDp * dp)
	tr.Step(true, 200, 300, dp)
	var got []string
	// 手指往上推兩格半：送兩次 D。
	for y := 300; y >= 300-step*5/2; y -= 4 {
		for _, g := range tr.Step(true, 202, y, dp) {
			if g.Kind != GestureSwipe {
				t.Fatalf("滑動中出現 %v", g)
			}
			got = append(got, g.Token)
		}
	}
	// 再往下拉回超過一格：送 U。
	for y := 300 - step*5/2; y <= 300-step; y += 4 {
		for _, g := range tr.Step(true, 202, y, dp) {
			got = append(got, g.Token)
		}
	}
	if end := tr.Step(false, 202, 300, dp); len(end) != 0 {
		t.Fatalf("滑完放開不應再點一下：%v", end)
	}
	if !reflect.DeepEqual(got, []string{"D", "D", "U"}) {
		t.Fatalf("上下滑：%v", got)
	}
}

func TestHorizontalDragIsNotSwipe(t *testing.T) {
	var tr TouchTracker
	tr.Step(true, 100, 100, 1)
	var got []Gesture
	for x := 100; x < 300; x += 10 {
		got = append(got, tr.Step(true, x, 105, 1)...)
	}
	got = append(got, tr.Step(false, 300, 105, 1)...)
	if len(got) != 0 {
		t.Fatalf("橫拖不送任何手勢：%v", got)
	}
}

func TestClaimSuppressesGestures(t *testing.T) {
	var tr TouchTracker
	tr.Step(true, 50, 50, 1)
	if !tr.JustDown() {
		t.Fatal("按下那一幀應是 JustDown")
	}
	tr.Claim()
	var got []Gesture
	for i := 0; i < LongPressTicks+5; i++ {
		got = append(got, tr.Step(true, 50, 50+i, 1)...)
	}
	x, y, ticks, ok := tr.Held()
	if !ok || x != 50 || y != 50+LongPressTicks+4 || ticks != LongPressTicks+6 {
		t.Fatalf("Held=%d,%d,%d,%v", x, y, ticks, ok)
	}
	got = append(got, tr.Step(false, 50, 50, 1)...)
	if len(got) != 0 {
		t.Fatalf("交給呼叫端之後不應再分類：%v", got)
	}
}

func TestTapHitPreviewsUnselectedRow(t *testing.T) {
	targets := []Target{Row(0, 0, 100, 10, 0, 1, "U", "D"), Row(0, 0, 100, 10, 1, 1, "U", "D"), Row(0, 0, 100, 10, 2, 1, "U", "D")}
	if got := TapHit(targets, 5, 5, "RET"); !reflect.DeepEqual(got, []string{"U"}) {
		t.Fatalf("未反白列第一下只移反白：%v", got)
	}
	if got := TapHit(targets, 5, 15, "RET"); !reflect.DeepEqual(got, []string{"RET"}) {
		t.Fatalf("反白列點一下即確認：%v", got)
	}
	if got := Hit(targets, 5, 25, "RET"); !reflect.DeepEqual(got, []string{"D", "RET"}) {
		t.Fatalf("滑鼠仍一點即確認：%v", got)
	}
	if got := TapHit(targets, 500, 500, "RET"); !reflect.DeepEqual(got, []string{"RET"}) {
		t.Fatalf("點空白送 fallback：%v", got)
	}
}
