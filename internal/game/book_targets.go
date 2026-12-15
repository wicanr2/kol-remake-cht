package game

import (
	"image"

	"github.com/wicanr2/kol-remake-cht/internal/book"
	"github.com/wicanr2/kol-remake-cht/internal/charcreate"
	"github.com/wicanr2/kol-remake-cht/internal/input"
)

// 書本各頁的可點區（SPEC-047 第 3 節）。這些頁原本只收鍵盤；可點區轉成同樣的 token，
// 狀態機不知道輸入來自滑鼠或觸控。桌面滑鼠與 Android 觸控共用這一份。

// contentsOriginal 是原貌目錄頁的第 5、6 項。目錄頁只收這兩個數字（flow.contents）。
// 字烘在 BOOKPICS 1，列範圍量自該圖右頁的墨色列：「Character options」兩行在 y=124–147，
// 「Play the game」在 y=151–162，下一項「Run the intro」自 y=164 起；文字在 x=175–305。
var contentsOriginal = []input.Target{
	{Rect: image.Rect(172, 122, 306, 150), Tokens: []string{"5"}},
	{Rect: image.Rect(172, 150, 306, 164), Tokens: []string{"6"}},
}

// contentsTargets 是目錄頁的第 5、6 項。中文頁依 book.CJKContents 排列，第 5 項是索引 4。
func contentsTargets(cjk bool) []input.Target {
	if !cjk {
		return contentsOriginal
	}
	c, l := book.CJKContents, book.CJKTextBox
	row := func(index int, token string) input.Target {
		y := c.ItemY + index*c.ItemStep
		return input.Target{Rect: image.Rect(l.RightX, y, c.NumberRight, y+c.ItemStep), Tokens: []string{token}}
	}
	return []input.Target{row(4, "5"), row(5, "6")}
}

// rosterRowTargets 是書本共用的角色清單（選隊長、選要編輯的角色、刪除角色）的各列。
// 一列橫跨名字與所在地兩欄；點下去等於移游標再按 Return。
func rosterRowTargets(count, cursor int, cjk bool) []input.Target {
	x, y, w, step := book.RosterNames.X, book.RosterNames.Y, 300-book.RosterNames.X, book.RosterNames.Step
	if cjk {
		l := book.CJKLayout
		x, y, step = l.RosterNamesX, l.RosterY, l.RosterStep
		w = book.CJKTextBox.RightX + book.CJKTextBox.RightW - x
	}
	out := make([]input.Target, 0, count)
	for i := 0; i < count; i++ {
		out = append(out, input.Row(x, y, w, step, i, cursor, "U", "D"))
	}
	return out
}

// newCharTargets 是建角各層的可點區。名字層靠鍵盤（Android 用遊戲內鍵盤），這裡不列。
//
//   - 種族、副選項、職業、屬性：右頁清單的各列。屬性層的游標從 REROLL STATS 開始，
//     點 ACCEPT STATS 那一列就是 D、RET，不必先用方向鍵。
//   - 圖像：原貌頁點右側的 ^／_ 箭頭換上一張／下一張；中文頁沒有畫箭頭，點圖框上半／下半。
//     下方的 CANCEL 送 ESC、ACCEPT 送 RET。
//
// measure 回傳字串寬度（像素），tr 是中文介面的翻譯；原貌頁 tr 不會被呼叫。
func newCharTargets(st *charcreate.State, cjk bool, measure func(string) int, tr func(string) string) []input.Target {
	if st == nil {
		return nil
	}
	switch st.Stage {
	case charcreate.StageRace, charcreate.StageSecondary, charcreate.StageProfession, charcreate.StageStats:
		x, y, w, step := book.RightList.X, book.RightList.Y, 300-book.RightList.X, book.RightList.Step
		if cjk {
			l := book.CJKLayout
			x, y, step, w = l.RightX, l.RightListY, l.RightStep, book.CJKTextBox.RightW
		}
		n := st.ListLength()
		out := make([]input.Target, 0, n)
		for i := 0; i < n; i++ {
			out = append(out, input.Row(x, y, w, step, i, st.Cursor, "U", "D"))
		}
		return out
	case charcreate.StagePicture:
		var out []input.Target
		var actX, actY, actH int
		var cancel, gap, accept string
		if cjk {
			l := book.CJKLayout
			half := (l.PortraitFrameH) / 2
			out = append(out,
				input.Target{Rect: image.Rect(l.PortraitFrameX, l.PortraitFrameY, l.PortraitFrameX+l.PortraitFrameW, l.PortraitFrameY+half), Tokens: []string{"U"}},
				input.Target{Rect: image.Rect(l.PortraitFrameX, l.PortraitFrameY+half, l.PortraitFrameX+l.PortraitFrameW, l.PortraitFrameY+l.PortraitFrameH), Tokens: []string{"D"}})
			actX, actY, actH = l.ActionsX, l.ActionsY, book.CJKCell
			cancel, gap, accept = tr("CANCEL"), "　", tr("ACCEPT")
		} else {
			a := book.PortraitArrows
			// 箭頭字模 8×8；點選範圍向外放寬，上下兩個不重疊。
			out = append(out,
				input.Target{Rect: image.Rect(a.X-6, a.Up-4, a.X+14, a.Up+20), Tokens: []string{"U"}},
				input.Target{Rect: image.Rect(a.X-6, a.Down-14, a.X+14, a.Down+12), Tokens: []string{"D"}})
			act := book.PictureActions
			actX, actY, actH = act.X, act.Y, 8
			cancel, gap, accept = "CANCEL", "   ", "ACCEPT"
		}
		cancelW := measure(cancel)
		acceptX := actX + measure(cancel+gap)
		out = append(out,
			input.Target{Rect: image.Rect(actX, actY-2, actX+cancelW, actY+actH+2), Tokens: []string{"ESC"}},
			input.Target{Rect: image.Rect(acceptX, actY-2, acceptX+measure(accept), actY+actH+2), Tokens: []string{"RET"}})
		return out
	}
	return nil
}

// measureText 是目前介面字型的字串寬度；字型還沒載入（單元測試）時退回每字 8 px。
func (g *game) measureText(s string) int {
	f := g.small
	if g.strings != nil {
		f = g.cjk
	}
	if f == nil {
		return 8 * len([]rune(s))
	}
	w, _ := f.Measure(s)
	return w
}

// translate 是中文介面的翻譯；沒有翻譯表時原樣回傳。
func (g *game) translate(s string) string {
	if g.strings == nil {
		return s
	}
	return g.strings.T(s)
}
