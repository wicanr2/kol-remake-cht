package town

import "strings"

// 顯示來源只重建文字，不執行輸入、交易、亂數或狀態轉移。它不進遊戲存檔。
type lineSource func(*Session) []string
type detailSource func(*Session) []Segment
type listSource func(*Session) *InnList

func (s *Session) setDialog(source lineSource) {
	s.Inside.dialogSource = source
	s.Inside.Dialog = source(s)
}
func (s *Session) setTitle(source lineSource) {
	s.Inside.titleSource = source
	s.Inside.Title = source(s)
}
func (s *Session) setDetail(source detailSource) {
	s.Inside.detailSource = source
	s.Inside.Detail = source(s)
	if len(s.Inside.Detail) == 0 {
		s.Inside.Preview = nil
	}
}
func (s *Session) setList(source listSource) {
	s.Inside.listSource = source
	s.Inside.List = source(s)
}

func (s *Session) saySource(now, next lineSource) {
	var after []string
	if next != nil {
		after = next(s)
	}
	s.say(now(s), after)
	s.Inside.dialogSource = now
	s.pendingSource = next
}
func (s *Session) shopSaySource(source lineSource, next func()) {
	s.shopSay(source(s), next)
	s.Inside.dialogSource = source
}
func (s *Session) trainSaySource(source lineSource, next func()) {
	s.trainSay(source(s), next)
	s.Inside.dialogSource = source
}
func (s *Session) restSaySource(source lineSource, next func()) {
	s.restSay(source(s), next)
	s.Inside.dialogSource = source
}
func (s *Session) scrollSaySource(source lineSource, next func()) {
	s.scrollSay(source(s), next)
	s.Inside.dialogSource = source
}

// SetLocale 保留整個交易、輸入、角色及亂數狀態，只刷新現有呈現。
func (s *Session) SetLocale(trans *Translations, name, gloss func(string) string) {
	s.Trans, s.DisplayName, s.SpellGloss = trans, name, gloss
	s.localeEnglish = trans == nil
	if s.pendingSource != nil {
		s.pending = s.pendingSource(s)
	}
	s.refreshLocaleView(s.Inside)
	s.refreshService()
	if s.quest != nil {
		pages := s.questPages()
		if s.quest.nextPage <= len(pages) {
			s.quest.pages = pages[s.quest.nextPage:]
		}
	}
	if s.sheetHost != nil {
		s.refreshLocaleView(s.sheetHost.inside)
	}
}

func (s *Session) refreshLocaleView(in *Inn) {
	if in == nil {
		return
	}
	if in.Sheet != nil {
		i := s.speakerIndex()
		if i < 0 || !strings.EqualFold(s.Party[i].Name, in.Sheet.Name) {
			i = s.memberIndex(in.Sheet.Name)
		}
		if i >= 0 {
			in.Sheet, in.SheetLabels = s.buildSheet(s.Party[i]), s.sheetLabels()
		}
	}
	if in.titleSource != nil {
		in.Title = in.titleSource(s)
	}
	if in.dialogSource != nil {
		in.Dialog = in.dialogSource(s)
		in.DialogZh = nil
	}
	if in.detailSource != nil {
		in.Detail = in.detailSource(s)
	}
	if in.listSource != nil {
		selected := 0
		if in.List != nil {
			selected = in.List.Selected
		}
		in.List = in.listSource(s)
		if in.List != nil {
			in.List.Selected = selected
		}
	}
	if in.ItemPage != nil {
		in.ItemPage.Rows = s.itemRows()
		if mark := in.ItemPage.Mark; mark != nil {
			mark.Slot = s.itemMarkLabel(in.ItemPage.Selected)
		}
		if len(in.ItemPage.Note) > 0 {
			in.ItemPage.Note = nonEmpty(s.uiLines(in.ItemPage.noteRecord))
		}
		if len(in.ItemPage.DropMessage) > 0 {
			in.ItemPage.DropMessage = s.itemDropMessage(in.ItemPage.dropRecord)
		}
		if len(in.ItemPage.GiftMessage) > 0 {
			in.ItemPage.GiftMessage = s.itemDropMessage(in.ItemPage.giftRecord)
		}
		if len(in.ItemPage.Message) > 0 {
			in.ItemPage.Message = s.emptySlotLines(in.ItemPage.Selected)
		}
		if len(in.ItemPage.Detail) > 0 {
			if i := s.speakerIndex(); i >= 0 {
				if good := s.Party[i].itemAt(in.ItemPage.Selected); good != nil {
					in.ItemPage.Detail = upperSegments(s.goodDetail(*good))
					in.Detail = in.ItemPage.Detail
				}
			}
		}
	}
	if in.SpellEdit != nil && s.scroll != nil && s.scroll.edit != nil {
		in.SpellEdit = s.spellEditPage()
		in.Detail = in.SpellEdit.Costs
	}
}

func (s *Session) setGoodDetail(g Good) {
	s.setDetail(func(v *Session) []Segment { return v.goodDetail(g) })
	s.Inside.Preview = &g
}
