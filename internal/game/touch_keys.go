package game

import (
	"strconv"

	"github.com/wicanr2/kol-remake-cht/internal/battle"
	"github.com/wicanr2/kol-remake-cht/internal/charcreate"
	"github.com/wicanr2/kol-remake-cht/internal/flow"
	"github.com/wicanr2/kol-remake-cht/internal/input"
	"github.com/wicanr2/kol-remake-cht/internal/town"
	"github.com/wicanr2/kol-remake-cht/internal/world"
)

// 觸控的情境鍵、文字欄與返回鍵（SPEC-047 第 3 節與 D7）。只看狀態、不碰 Ebitengine，
// 送出的都是既有 token，所以狀態機不知道輸入來自觸控。

// touchKey 是一顆情境鍵。Text 是畫在鍵上的字；Tokens 是按下時送的 token。
type touchKey struct {
	Text   string
	Tokens []string
}

// partyKeys 依隊伍順序回傳 1…6 的情境鍵，鍵上標隊員名字。
func partyKeys(party []town.Member) []touchKey {
	n := min(len(party), town.MaxParty)
	out := make([]touchKey, 0, n)
	for i := 0; i < n; i++ {
		d := strconv.Itoa(i + 1)
		out = append(out, touchKey{Text: d + " " + shortName(party[i].Name), Tokens: []string{d}})
	}
	return out
}

// contextKeys 是目前畫面要顯示的情境鍵與欄數。只收特定按鍵的問句才有；其餘回傳空的。
func (g *game) contextKeys() ([]touchKey, int) {
	if g.flow == nil || len(g.notice) > 0 {
		return nil, 0
	}
	yesNo := func(y, n string) []touchKey {
		return []touchKey{
			{Text: g.interfaceText("remake.touch.yes"), Tokens: []string{y}},
			{Text: g.interfaceText("remake.touch.no"), Tokens: []string{n}},
		}
	}
	switch g.flow.Scene {
	case flow.SceneDelete:
		if g.flow.Remove != nil && g.flow.Remove.Confirm {
			return yesNo("Y", "N"), 1
		}
	case flow.SceneEditor:
		e := g.flow.Editor
		if e == nil {
			return nil, 0
		}
		if e.Asking {
			return yesNo("y", "n"), 1
		}
		return []touchKey{
			{Text: g.interfaceText("remake.touch.pen_down"), Tokens: []string{"d"}},
			{Text: g.interfaceText("remake.touch.pen_up"), Tokens: []string{"u"}},
			{Text: g.interfaceText("remake.touch.pick"), Tokens: []string{"c"}},
			{Text: g.interfaceText("remake.touch.toggle"), Tokens: []string{"ESC"}},
		}, 1
	case flow.SceneTown:
		if g.endingReached() {
			return nil, 0
		}
		if q := g.quest; q != nil && q.state != nil {
			s := q.state
			if s.Stage == battle.StageSpoils {
				return nil, 0
			}
			switch s.Plan.Prompt {
			case battle.PromptFlee, battle.PromptPickUp:
				return yesNo("Y", "N"), 1
			case battle.PromptArea:
				out := make([]touchKey, 0, 6)
				for i := 1; i <= 6; i++ {
					d := strconv.Itoa(i)
					out = append(out, touchKey{Text: g.interfaceText("remake.touch.area." + d), Tokens: []string{d}})
				}
				return out, 1
			}
			return nil, 0
		}
		s := g.play
		if s == nil {
			return nil, 0
		}
		switch {
		case s.BettingAmount():
			out := make([]touchKey, 0, 12)
			for _, d := range []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "0"} {
				out = append(out, touchKey{Text: d, Tokens: []string{d}})
			}
			out = append(out,
				touchKey{Text: g.interfaceText("remake.touch.backspace"), Tokens: []string{"BS"}},
				touchKey{Text: g.interfaceText("remake.touch.ok"), Tokens: []string{"RET"}})
			return out, 2
		case s.TrainingCount():
			out := make([]touchKey, 0, 6)
			for i := 1; i <= town.TrainMaxLevel; i++ {
				d := strconv.Itoa(i)
				out = append(out, touchKey{Text: d, Tokens: []string{d}})
			}
			return append(out, touchKey{Text: g.interfaceText("remake.touch.ok"), Tokens: []string{"RET"}}), 2
		case s.PartyDigitsAccepted():
			return partyKeys(s.Party), 1
		}
	}
	return nil, 0
}

// typingField 是目前要用遊戲內鍵盤輸入的文字欄：已打的字與上限。
func (g *game) typingField() (string, int, bool) {
	if g.flow == nil || len(g.notice) > 0 {
		return "", 0, false
	}
	switch g.flow.Scene {
	case flow.SceneNewChar:
		if c := g.flow.Create; c != nil && c.Stage == charcreate.StageName {
			return c.Name, charcreate.NameCapacity, true
		}
	case flow.SceneTown:
		if g.quest != nil && g.quest.state != nil {
			return "", 0, false
		}
		if s := g.play; s != nil {
			if s.Asking() {
				return s.AskInput(), town.MouthMaxChars, true
			}
			if s.SpellNameTyping() {
				return s.SpellNameInput(), town.SpellNameMax, true
			}
		}
	}
	return "", 0, false
}

// backTokens 是系統返回鍵（D7）：有 ESC 的畫面送 ESC；否則選圖示列上的 U-TURN；
// 兩者都沒有回傳空的，由呼叫端打開 ☰ 選單。
func (g *game) backTokens() []string {
	if g.flow == nil {
		return nil
	}
	switch g.flow.Scene {
	case flow.SceneContents:
		return nil
	case flow.SceneTown:
	default:
		return []string{"ESC"}
	}
	if g.endingReached() {
		return nil
	}
	if q := g.quest; q != nil && q.state != nil {
		s := q.state
		switch s.Stage {
		case battle.StageSpoils:
			// 戰利品清單的 ESC 與 U-TURN 都是取消（RE-115）。
			return []string{"ESC"}
		case battle.StageField:
			return uturnTokens(s.Plan.Bar, s.Plan.Selected, battle.CmdCancel)
		}
		return nil
	}
	s := g.play
	if s == nil {
		return nil
	}
	uturn := town.IconSprite(town.IconUTurn)
	if g.leftTown() && !s.ShowingSheetOutside() && !s.InArena() {
		ws := g.worldSession
		if ws == nil || ws.Screen == nil || ws.Camping {
			return nil
		}
		for i, id := range ws.Screen.Icons {
			if id == world.IconUTurn {
				if i == ws.Screen.Selected {
					return []string{"RET"}
				}
				return []string{"ICON:" + strconv.Itoa(i)}
			}
		}
		return nil
	}
	if s.Mode == town.ModeInside || g.leftTown() {
		if s.Inside == nil {
			return nil
		}
		return uturnTokens(s.Inside.Icons, s.Inside.Selected, uturn)
	}
	if s.Outdoor == nil {
		return nil
	}
	icons, selected := s.Outdoor.IconRow()
	return uturnTokens(icons, selected, uturn)
}

// uturnTokens 把白框移到 U-TURN 那一格再確認；圖示列沒有 U-TURN 回傳空的。
func uturnTokens(icons []int, selected, uturn int) []string {
	for i, id := range icons {
		if id != uturn {
			continue
		}
		tokens := input.Cell(0, 0, 0, 0, 0, i, selected).Tokens
		if i != selected {
			tokens = append(tokens, "RET")
		}
		return tokens
	}
	return nil
}

// partyKeyChars 是隊員情境鍵上名字的字數上限。名字最長 16 字，整串縮進一顆鍵會小到讀不出來；
// 前 8 字加上編號已足以分辨，完整名字仍在遊戲畫面的清單上。
const partyKeyChars = 8

func shortName(name string) string {
	r := []rune(name)
	if len(r) <= partyKeyChars {
		return name
	}
	return string(r[:partyKeyChars]) + ".."
}
