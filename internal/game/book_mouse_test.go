package game

import (
	"image"
	"reflect"
	"testing"

	"github.com/wicanr2/kol-remake-cht/internal/book"
	"github.com/wicanr2/kol-remake-cht/internal/charcreate"
	"github.com/wicanr2/kol-remake-cht/internal/flow"
	"github.com/wicanr2/kol-remake-cht/internal/i18n"
	"github.com/wicanr2/kol-remake-cht/internal/input"
	"github.com/wicanr2/kol-remake-cht/internal/roster"
)

func bookGame(cjk bool, f *flow.Flow) *game {
	g := &game{flow: f}
	if cjk {
		g.strings = &i18n.Table{}
	}
	return g
}

func center(r image.Rectangle) image.Point {
	return image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
}

func noOverlap(t *testing.T, targets []input.Target) {
	t.Helper()
	for i := range targets {
		for j := i + 1; j < len(targets); j++ {
			if targets[i].Rect.Overlaps(targets[j].Rect) {
				t.Fatalf("可點區 %d %v 與 %d %v 重疊", i, targets[i].Rect, j, targets[j].Rect)
			}
		}
	}
}

func TestContentsTapSendsItemNumber(t *testing.T) {
	for _, cjk := range []bool{false, true} {
		g := bookGame(cjk, &flow.Flow{Scene: flow.SceneContents})
		targets := g.flowTargets()
		if len(targets) != 2 {
			t.Fatalf("中文=%v 目錄頁可點項數 %d", cjk, len(targets))
		}
		noOverlap(t, targets)
		for i, want := range []string{"5", "6"} {
			p := center(targets[i].Rect)
			if got := input.Hit(targets, p.X, p.Y, "RET"); !reflect.DeepEqual(got, []string{want}) {
				t.Fatalf("中文=%v 第 %s 項送出 %v", cjk, want, got)
			}
		}
		if cjk {
			c := book.CJKContents
			if targets[0].Rect.Min.Y != c.ItemY+4*c.ItemStep {
				t.Fatal("中文目錄第 5 項沒有對齊畫面")
			}
		}
	}
}

func rosterOf(names ...string) *roster.Roster {
	r := &roster.Roster{}
	for i, n := range names {
		r.Slots = append(r.Slots, roster.Slot{Slot: i, Name: n, Occupied: true})
	}
	return r
}

func TestRosterListTapMovesCursorThenReturn(t *testing.T) {
	r := rosterOf("A", "B", "C")
	for _, cjk := range []bool{false, true} {
		for _, scene := range []flow.Scene{flow.SceneSelect, flow.SceneEditPick, flow.SceneDelete} {
			f := &flow.Flow{Scene: scene, Roster: r, SelectCursor: 1, EditCursor: 1,
				Remove: roster.NewDeleteFlow(r)}
			f.Remove.Cursor = 1
			targets := bookGame(cjk, f).flowTargets()
			if len(targets) != 3 {
				t.Fatalf("中文=%v %s 列數 %d", cjk, scene, len(targets))
			}
			noOverlap(t, targets)
			for i, want := range [][]string{{"U", "RET"}, {"RET"}, {"D", "RET"}} {
				if !reflect.DeepEqual(targets[i].Tokens, want) {
					t.Fatalf("中文=%v %s 第 %d 列：%v", cjk, scene, i, targets[i].Tokens)
				}
			}
		}
	}
}

func TestDeleteConfirmHasNoRowTargets(t *testing.T) {
	r := rosterOf("A", "B")
	f := &flow.Flow{Scene: flow.SceneDelete, Roster: r, Remove: roster.NewDeleteFlow(r)}
	f.Remove.Accept()
	if !f.Remove.Confirm {
		t.Fatal("確認視窗沒有打開")
	}
	if targets := bookGame(true, f).flowTargets(); targets != nil {
		t.Fatalf("確認視窗開著時清單仍可點：%v", targets)
	}
}

func TestNewCharStatsTapAcceptReachesPicture(t *testing.T) {
	for _, cjk := range []bool{false, true} {
		st := &charcreate.State{Stage: charcreate.StageStats}
		g := bookGame(cjk, &flow.Flow{Scene: flow.SceneNewChar, Create: st})
		targets := g.flowTargets()
		if len(targets) != 2 {
			t.Fatalf("中文=%v 屬性層可點列 %d", cjk, len(targets))
		}
		noOverlap(t, targets)
		if !reflect.DeepEqual(targets[1].Tokens, []string{"D", "RET"}) {
			t.Fatalf("中文=%v ACCEPT STATS：%v", cjk, targets[1].Tokens)
		}
		for _, tok := range targets[1].Tokens {
			g.flow.Key(tok)
		}
		if st.Stage != charcreate.StagePicture {
			t.Fatalf("中文=%v 點 ACCEPT STATS 後停在 %v", cjk, st.Stage)
		}
	}
}

func TestNewCharPictureTargets(t *testing.T) {
	for _, cjk := range []bool{false, true} {
		st := &charcreate.State{Stage: charcreate.StagePicture, Portrait: 3}
		g := bookGame(cjk, &flow.Flow{Scene: flow.SceneNewChar, Create: st})
		targets := g.flowTargets()
		var got []string
		for _, tg := range targets {
			got = append(got, tg.Tokens...)
			if tg.Rect.Empty() {
				t.Fatalf("中文=%v %v 範圍是空的", cjk, tg.Tokens)
			}
		}
		if !reflect.DeepEqual(got, []string{"U", "D", "ESC", "RET"}) {
			t.Fatalf("中文=%v 圖像層可點區 %v", cjk, got)
		}
		noOverlap(t, targets)
		up := center(targets[0].Rect)
		for _, tok := range input.Hit(targets, up.X, up.Y, "RET") {
			g.flow.Key(tok)
		}
		if st.Portrait != 2 || st.Stage != charcreate.StagePicture {
			t.Fatalf("中文=%v 點上一張後 圖=%d 層=%v", cjk, st.Portrait, st.Stage)
		}
	}
}

// 觸控一幀滑過好幾格時，每一格送一個 token；滑鼠滾輪（wheelSteps 為 0）一幀仍只送一個。
func TestSwipeStepsBecomeWheelTokens(t *testing.T) {
	f := &flow.Flow{Scene: flow.SceneSelect, Roster: rosterOf("A", "B", "C", "D")}
	g := bookGame(true, f)
	g.ptr = pointerState{x: -1, y: -1, wheel: -1, wheelSteps: 3}
	if got := g.mouseTokens(nil, ""); !reflect.DeepEqual(got, []string{"D", "D", "D"}) {
		t.Fatalf("滑三格：%v", got)
	}
	g.ptr = pointerState{x: -1, y: -1, wheel: 2.5}
	if got := g.mouseTokens(nil, ""); !reflect.DeepEqual(got, []string{"U"}) {
		t.Fatalf("滾輪一幀：%v", got)
	}
}
