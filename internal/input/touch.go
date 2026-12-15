package input

// 觸控手勢分類（SPEC-047 第 2 節）。只追一根手指；第二根手指在第一根放開前不理會。
// 呼叫端每一幀送一次這一幀的手指狀態，座標用畫面像素；距離門檻依 dp 換算，
// 所以同一份門檻在不同密度的螢幕上手感一致。
//
// 時間以幀計：Ebitengine 固定每秒 60 次 Update，與 RepeatMovement 的節拍同一套。

const (
	// LongPressTicks 是長按的門檻，0.5 秒。
	LongPressTicks = 30
	// TouchSlopDp 是手指晃動的容許範圍；超過就不再算點一下或長按。
	TouchSlopDp = 10
	// SwipeStepDp 是上下滑每經過這段距離送一次滾輪。
	SwipeStepDp = 24
)

// GestureKind 是手勢種類。
type GestureKind int

const (
	GestureTap GestureKind = iota + 1
	GestureLongPress
	GestureSwipe
)

// Gesture 是一次分類結果。點一下與長按帶按下時的位置；上下滑帶 U 或 D。
type Gesture struct {
	Kind  GestureKind
	X, Y  int
	Token string
}

// TouchTracker 把逐幀的手指狀態分成點一下、長按與上下滑。
//
//   - 點一下在放開時送出，位置是按下的位置；手指移動超過容許範圍就不算。
//   - 長按在按滿 LongPressTicks 那一幀送出，放開時不再送點一下。
//   - 上下滑在移動途中每過 SwipeStepDp 送一次。手指往上推等於清單往下捲，送 D。
//   - Claim 把這一次按壓交給呼叫端自己處理（地圖連走、編輯器拖曳），之後不再分類。
type TouchTracker struct {
	down           bool
	startX, startY int
	x, y           int
	anchorY        int
	ticks          int
	moved, fired   bool
	swiping        bool
	claimed        bool
}

// Step 送入這一幀的手指狀態。dp 是每 dp 的畫面像素數，至少當 1。
func (t *TouchTracker) Step(down bool, x, y int, dp float64) []Gesture {
	if dp < 1 {
		dp = 1
	}
	slop := int(TouchSlopDp * dp)
	swipe := int(SwipeStepDp * dp)
	if !down {
		if !t.down {
			return nil
		}
		var out []Gesture
		if !t.moved && !t.fired && !t.claimed {
			out = append(out, Gesture{Kind: GestureTap, X: t.startX, Y: t.startY})
		}
		*t = TouchTracker{}
		return out
	}
	if !t.down {
		*t = TouchTracker{down: true, startX: x, startY: y, x: x, y: y, anchorY: y, ticks: 1}
		return nil
	}
	t.ticks++
	t.x, t.y = x, y
	if absInt(x-t.startX) > slop || absInt(y-t.startY) > slop {
		t.moved = true
	}
	if t.claimed {
		return nil
	}
	var out []Gesture
	if t.moved && !t.fired {
		dy := y - t.anchorY
		if !t.swiping && absInt(dy) > absInt(x-t.startX) {
			t.swiping = true
		}
		for t.swiping && absInt(dy) >= swipe {
			tok, step := "D", -swipe
			if dy > 0 {
				tok, step = "U", swipe
			}
			out = append(out, Gesture{Kind: GestureSwipe, Token: tok})
			t.anchorY += step
			dy = y - t.anchorY
		}
	}
	if !t.moved && !t.fired && t.ticks == LongPressTicks {
		t.fired = true
		out = append(out, Gesture{Kind: GestureLongPress, X: t.startX, Y: t.startY})
	}
	return out
}

// Claim 讓這一次按壓不再產生點一下、長按或上下滑。
func (t *TouchTracker) Claim() {
	if t.down {
		t.claimed = true
	}
}

// Held 回傳手指目前的位置與按住的幀數（按下那一幀是 1）。手指不在時 ok 為假。
func (t *TouchTracker) Held() (x, y, ticks int, ok bool) {
	return t.x, t.y, t.ticks, t.down
}

// JustDown 表示這一幀剛按下。
func (t *TouchTracker) JustDown() bool { return t.down && t.ticks == 1 }

// Claimed 表示這一次按壓已交給呼叫端。
func (t *TouchTracker) Claimed() bool { return t.claimed }
