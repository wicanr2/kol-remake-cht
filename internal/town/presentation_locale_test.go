package town

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/wicanr2/kol-remake-cht/internal/i18n"
)

func TestLiveGiftConfirmationMovesOneCompleteItemOnlyAfterAccept(t *testing.T) {
	s := itemSession(t)
	buildings, err := LoadBuildings("../../assets/original-derived-data/town-buildings.json")
	if err != nil {
		t.Fatal(err)
	}
	reward := *buildings.Town(1).Doors[0].QuestGivesItem
	filler := Good{Name: "FILLER", Record: strings.Repeat("01", CarriedStride)}
	for n := 0; n < 5; n++ {
		s.Party[0].Backpack = append(s.Party[0].Backpack, filler)
	}
	s.Party = append(s.Party, Member{Name: "CARRIER", Sheet: theodoric(), Backpack: []Good{filler, filler, filler, filler, filler, reward}})
	for i := range s.Party {
		s.Party[i].SyncCarried()
	}
	s.setSpeaker(1)
	s.Inside.Sheet = s.buildSheet(s.Party[1])
	s.UIText, err = LoadUIText("../../assets/original-derived-data/ui-text.json")
	if err != nil {
		t.Fatal(err)
	}
	tr, err := LoadTranslations("../../docs/i18n/town-zh-Hant.json")
	if err != nil {
		t.Fatal(err)
	}
	tr.UI, err = LoadUITranslations("../../docs/i18n/ui-zh-Hant.json")
	if err != nil {
		t.Fatal(err)
	}
	s.SetLocale(nil, nil, nil)
	s.Rand = func(int) int { t.Fatal("贈與或語言切換擲骰"); return 0 }
	s.SaveGame = func() error { t.Fatal("贈與或語言切換保存遊戲"); return nil }
	s.OpenItemPage()
	s.Inside.ItemPage.Selected = ItemSlotCount - 1
	s.AcceptItemSlot()
	act(s, IconItemGive)
	beforeParty, _ := json.Marshal(s.Party)
	for _, key := range []string{"2", "6"} {
		s.Key(key)
		if !s.Inside.ItemPage.Giving || s.Inside.ItemPage.GiftConfirm {
			t.Fatal("自己或不存在的收件人被接受", key)
		}
	}
	s.Key("1")
	p := s.Inside.ItemPage
	if !p.GiftConfirm || p.Giving || p.GiftTarget != 0 {
		t.Fatal("沒有停在贈與待確認")
	}
	state := func() string {
		data, err := json.Marshal([]any{s.Party, p.Selected, p.Giving, p.GiftConfirm, p.GiftTarget, p.Acting, s.Inside.Icons, s.Inside.Selected})
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	before := state()
	english := append([]string(nil), p.GiftMessage...)
	for _, locale := range []*Translations{tr, nil, tr, nil} {
		s.SetLocale(locale, nil, nil)
		if state() != before || (locale == nil) != reflect.DeepEqual(english, p.GiftMessage) {
			t.Fatal("贈與待確認未換語言，或物品／收件人改變")
		}
	}
	for _, key := range []string{"U", "D", "1", "2", "ESC"} {
		s.Key(key)
		if state() != before {
			t.Fatal("無效鍵提前搬移物品或離開等待", key)
		}
	}
	afterParty, _ := json.Marshal(s.Party)
	if string(beforeParty) != string(afterParty) {
		t.Fatal("正式確認前已搬移")
	}
	s.Key("RET")
	if len(s.Party[0].Backpack) != 6 || len(s.Party[1].Backpack) != 5 || !reflect.DeepEqual(s.Party[0].Backpack[5], reward) {
		t.Fatal("沒有只搬移完整獎勵物品")
	}
	if strings.ToLower(hexOf(s.Party[0].Carried[6])) != reward.Record || hexOf(s.Party[1].Carried[6]) != strings.Repeat("00", CarriedStride) {
		t.Fatal("原始物品鏡像沒有同步")
	}
	if p.GiftConfirm || p.Giving || p.Selected != 0 || len(p.GiftMessage) != 0 {
		t.Fatal("確認後沒有清除等待並回清單首列")
	}
}

func TestLiveQuestDeliveryWithFullPacksPreservesReportBoundary(t *testing.T) {
	buildings, err := LoadBuildings("../../assets/original-derived-data/town-buildings.json")
	if err != nil {
		t.Fatal(err)
	}
	door := &buildings.Town(1).Doors[0]
	if door.QuestSite != 3 || door.QuestGivesItem == nil {
		t.Fatal("沒有讀到原任務交換資料")
	}
	var sites struct {
		Sites []struct {
			Index int
			Item  Good `json:"quest_item"`
		}
	}
	raw, err := os.ReadFile("../../assets/original-derived-data/quest-sites.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &sites); err != nil {
		t.Fatal(err)
	}
	var wanted Good
	for _, site := range sites.Sites {
		if site.Index == door.QuestSite {
			wanted = site.Item
		}
	}
	if wanted.Record != door.QuestWantsBytes {
		t.Fatal("任務物品與交付建築不符")
	}
	s := &Session{Mode: ModeInside, Outdoor: &Outdoor{Town: 1}, door: door,
		Inside: &Inn{Icons: []int{IconSprite(IconSpacebar)}}}
	s.Text, err = LoadText("../../assets/original-derived-data/town-text.json")
	if err != nil {
		t.Fatal(err)
	}
	s.UIText, err = LoadUIText("../../assets/original-derived-data/ui-text.json")
	if err != nil {
		t.Fatal(err)
	}
	tr, err := LoadTranslations("../../docs/i18n/town-zh-Hant.json")
	if err != nil {
		t.Fatal(err)
	}
	tr.UI, err = LoadUITranslations("../../docs/i18n/ui-zh-Hant.json")
	if err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"LEADER", "CARRIER", "REPORTED"} {
		m := Member{Name: name, Speaker: i == 0, Quests: make([]int, 6), Progress: make([]int, 5)}
		for j := 0; j < BackpackSlots; j++ {
			m.Backpack = append(m.Backpack, *door.QuestGivesItem)
		}
		SetQuestFlag(m.Quests, door.QuestSite, QuestDone)
		if i == 1 {
			m.Backpack[BackpackSlots-1] = wanted
		}
		if i == 2 {
			SetQuestFlag(m.Quests, door.QuestSite, QuestReported)
			m.Progress[0] = 1
		}
		m.SyncCarried()
		s.Party = append(s.Party, m)
	}
	s.SetLocale(nil, nil, nil)
	s.Rand = func(int) int { t.Fatal("交付或切換語言擲骰"); return 0 }
	s.SaveGame = func() error { t.Fatal("交付或切換語言保存遊戲"); return nil }
	packBefore, _ := json.Marshal(s.Party[0].Backpack)
	s.Continue()
	if len(s.TurnedIn) != 1 || s.TurnedIn[0].Member != 1 || s.TurnedIn[0].Slot != BackpackSlots || !s.turnInAwaitingReport {
		t.Fatal("滿背包沒有只交換第二名隊員的原格", s.TurnedIn)
	}
	if s.Party[1].Backpack[BackpackSlots-1].Record != door.QuestGivesBytes || len(s.Party[1].Backpack) != BackpackSlots || s.Party[0].Progress[0] != 0 || s.Party[1].Progress[0] != 0 {
		t.Fatal("交付物品未換回獎勵，或台詞前就回報")
	}
	checkLocale := func() {
		t.Helper()
		model := func() string {
			data, err := json.Marshal([]any{s.Party, s.TurnedIn, s.turnInChecked, s.turnInAwaitingReport, s.greeted, s.askingWho, s.Inside.Selected, s.Inside.Icons})
			if err != nil {
				t.Fatal(err)
			}
			return string(data)
		}
		before := model()
		english := append([]string(nil), s.Inside.Dialog...)
		for _, locale := range []*Translations{tr, nil, tr, nil} {
			s.SetLocale(locale, nil, nil)
			if model() != before || (locale == nil) != reflect.DeepEqual(english, s.Inside.Dialog) {
				t.Fatal("語言切換未更新文字，或改變物品、回報邊界及選取")
			}
		}
	}
	checkLocale()
	s.Continue()
	checkLocale()
	for _, m := range s.Party {
		if QuestFlag(m.Quests, door.QuestSite) != QuestReported || m.Progress[0] != 1 {
			t.Fatal("全隊完成者未各回報一次，或重複增加已回報者", m.Name, m.Progress)
		}
	}
	s.Continue()
	for _, m := range s.Party {
		if m.Progress[0] != 1 {
			t.Fatal("重複確認又增加回報", m.Name)
		}
	}
	packAfter, _ := json.Marshal(s.Party[0].Backpack)
	if string(packBefore) != string(packAfter) {
		t.Fatal("交付改動了第一名隊員的滿背包")
	}
}

func TestSaveFailureLocalePreservesRollbackAndDoesNotRetry(t *testing.T) {
	for _, faithful := range []bool{false, true} {
		t.Run(map[bool]string{false: "modern", true: "faithful"}[faithful], func(t *testing.T) {
			s := innSession(t, 56, Member{Name: "Theodoric", Gold: 1009, Speaker: true})
			s.FaithfulInnStay = faithful
			table := &i18n.Table{Language: "en"}
			if err := table.LoadInterface("../../docs/i18n/interface.tsv"); err != nil {
				t.Fatal(err)
			}
			s.InterfaceText = table.T
			calls := 0
			boom := errors.New("fixture: cannot write")
			s.SaveGame = func() error { calls++; return boom }
			before, _ := json.Marshal([]any{s.Party, s.Roster})
			s.StartRest()
			yes(s)
			if faithful {
				yes(s)
			}
			english := append([]string(nil), s.Inside.Dialog...)
			if !reflect.DeepEqual(english, []string{table.T(SaveFailedKey)}) || calls != 1 {
				t.Fatal("沒有停在一次保存失敗後的英文通知", english, calls)
			}
			for _, language := range []string{"zh-Hant", "en", "zh-Hant", "en"} {
				table.Language = language
				var tr *Translations
				if language == "zh-Hant" {
					tr = &Translations{}
				}
				s.SetLocale(tr, nil, nil)
				if !reflect.DeepEqual(s.Inside.Dialog, []string{table.T(SaveFailedKey)}) {
					t.Fatal("失敗通知沒有沿來源切換", language, s.Inside.Dialog)
				}
				after, _ := json.Marshal([]any{s.Party, s.Roster})
				if string(before) != string(after) || calls != 1 || !errors.Is(s.SaveError, boom) {
					t.Fatal("翻譯改動回復後的隊伍、名冊或重新嘗試保存", language, calls)
				}
			}
			s.Continue()
			if calls != 1 || s.Resting() {
				t.Fatal("關閉失敗通知應結束住宿，不能重試保存", calls)
			}
		})
	}
}

func TestLocaleSwitchRetainsShopTransactionAndOriginalNames(t *testing.T) {
	s := shopSession(t, 3000, [2]int{0x07, 0x02}, armourerGoods())
	s.UIText = shopText()
	s.StartShop()
	yes(s)
	before, _ := json.Marshal(s.Party)
	english := append([]string(nil), s.Inside.Dialog...)
	stage, cursor, selection := s.shop.stage, s.shop.cursor, s.Inside.Selected
	tr := &Translations{UI: NewUITranslations(map[string]string{itoa(AskBuyRecord): "要買嗎？"})}
	calls := 0
	s.Rand = func(n int) int { calls++; return 0 }
	s.SaveGame = func() error { t.Fatal("語言切換觸發保存"); return nil }
	s.SetLocale(tr, func(name string) string { return "顯示譯名" }, nil)
	if !reflect.DeepEqual(s.Inside.Dialog, []string{"要買嗎？"}) {
		t.Fatal(s.Inside.Dialog)
	}
	if s.shop.stage != stage || s.shop.cursor != cursor || s.Inside.Selected != selection || calls != 0 {
		t.Fatal("交易或亂數狀態改變")
	}
	after, _ := json.Marshal(s.Party)
	if string(before) != string(after) {
		t.Fatal("顯示翻譯改了角色／物品")
	}
	s.SetLocale(nil, nil, nil)
	if !reflect.DeepEqual(english, s.Inside.Dialog) {
		t.Fatal("英文原文沒有還原", s.Inside.Dialog)
	}
	yes(s)
	if s.Party[0].Gold != 3000-armourerGoods()[0].Price {
		t.Fatal("正常確認沒有只扣一次", s.Party[0].Gold)
	}
}

func TestArenaLocaleRetainsCandidatesBetDraftAndSignedBets(t *testing.T) {
	bank, err := LoadUIText("../../assets/original-derived-data/ui-text.json")
	if err != nil {
		t.Fatal(err)
	}
	s := &Session{UIText: bank, Outdoor: &Outdoor{}, Party: []Member{
		arenaMember("FIGHTER", 0, 300), arenaMember("WATCHER", 3, 600),
	}}
	s.Party[1].Gold = 50
	s.SetLocale(nil, nil, nil)
	s.SaveGame = func() error { t.Fatal("切語言保存遊戲"); return nil }
	s.Rand = func(int) int { t.Fatal("切語言擲骰"); return 0 }
	tr := &Translations{UI: NewUITranslations(map[string]string{
		itoa(ArenaWhichRecord): "誰要出場？", itoa(ArenaSureRecord): "確定入場？",
		itoa(ArenaBetHowMuchRecord): "下注多少？", itoa(ArenaBetFriendRecord): "押他獲勝？",
		itoa(ArenaBetAskMany): "有人要下注嗎？", itoa(ArenaBetTunnelRecord): "下注處。",
		itoa(ArenaBetGoodRecord): "已記住選擇。",
	})}
	check := func() {
		t.Helper()
		before := *s.arena
		before.candidates = append([]int(nil), s.arena.candidates...)
		before.bets = append([]int(nil), s.arena.bets...)
		before.digits = append([]rune(nil), s.arena.digits...)
		party, _ := json.Marshal(s.Party)
		text := append([]string(nil), s.Inside.Dialog...)
		selection := s.Inside.Selected
		for _, locale := range []*Translations{tr, nil, tr, nil} {
			s.SetLocale(locale, nil, nil)
			if !reflect.DeepEqual(before, *s.arena) || s.Inside.Selected != selection || s.PendingFight() != nil {
				t.Fatal("競技場狀態被翻譯改動")
			}
			after, _ := json.Marshal(s.Party)
			if string(party) != string(after) {
				t.Fatal("賭注或金額重複變更")
			}
		}
		if !reflect.DeepEqual(text, s.Inside.Dialog) {
			t.Fatal("英文原文未還原")
		}
	}
	s.EnterArena(&Inn{})
	check()
	s.ArenaChoose()
	check()
	s.ArenaAnswer(true)
	check()
	s.Continue()
	s.BetAnswer(true)
	s.Inside.List.Selected = 1
	s.BetChoose()
	s.TypeBet('2')
	s.TypeBet('5')
	check()
	s.SubmitBet()
	check()
	s.BetSide(false)
	check()
	if s.ArenaBets()[1] != -25 || s.Party[1].Gold != 50 {
		t.Fatal("下注未保留正負值與本金")
	}
}

func TestSpellDenialShowsMessageAndPreservesDraftAcrossLocales(t *testing.T) {
	s := scrollSession(t, 1000, 109)
	s.Magic = spellDictionary(t)
	var err error
	s.UIText, err = LoadUIText("../../assets/original-derived-data/ui-text.json")
	if err != nil {
		t.Fatal(err)
	}
	tr, err := LoadTranslations("../../docs/i18n/town-zh-Hant.json")
	if err != nil {
		t.Fatal(err)
	}
	tr.UI, err = LoadUITranslations("../../docs/i18n/ui-zh-Hant.json")
	if err != nil {
		t.Fatal(err)
	}
	order := hostelOrder()
	order.Name, order.Allow = "White Pearl", []int{1, 2}
	s.Party[0].Order, s.door.Order = order, order
	s.Party[0].Spells = []Spell{{Name: "Daynalon", Effect: 6, PowerCode: 10, Guards: []int{16, 0, 0, 0}}}
	s.StartScroll()
	s.MoveScroll(1)
	yes(s)
	yes(s)
	s.MoveSpellField(SpellFieldClassFirst)
	party, _ := json.Marshal(s.Party)
	draft, _ := json.Marshal(s.scroll.edit.draft)
	yes(s)
	s.MoveScroll(3)
	yes(s)
	english := append([]string(nil), s.Inside.Dialog...)
	if s.Inside.SpellEdit != nil || !strings.Contains(strings.Join(english, " "), "unknown to") {
		t.Fatal("拒絕訊息被編輯頁遮住", s.Inside.SpellEdit, english)
	}
	for _, locale := range []*Translations{tr, nil, tr, nil} {
		s.SetLocale(locale, nil, nil)
		if s.Inside.SpellEdit != nil {
			t.Fatal("切換語言重新蓋住拒絕訊息")
		}
		if locale != nil && reflect.DeepEqual(english, s.Inside.Dialog) {
			t.Fatal("拒絕訊息停留在英文")
		}
		if locale == nil && !reflect.DeepEqual(english, s.Inside.Dialog) {
			t.Fatal("英文訊息未還原")
		}
		afterParty, _ := json.Marshal(s.Party)
		afterDraft, _ := json.Marshal(s.scroll.edit.draft)
		if string(afterParty) != string(party) || string(afterDraft) != string(draft) || s.scroll.edit.field != SpellFieldClassFirst {
			t.Fatal("拒絕或語言切換改變角色、資源、法術草稿或欄位")
		}
	}
	s.Continue()
	if s.Inside.SpellEdit == nil || s.Inside.SpellEdit.Menu != nil || s.Inside.SpellEdit.Cursor != SpellFieldClassFirst {
		t.Fatal("讀完拒絕訊息後沒有回到原編輯欄位")
	}
}

func TestSpellRangeMenuFollowsLocaleWithoutChangingDraftOrSelection(t *testing.T) {
	for _, startChinese := range []bool{false, true} {
		t.Run(map[bool]string{false: "opened-english", true: "opened-chinese"}[startChinese], func(t *testing.T) {
			s := scrollSession(t, 1000, 109)
			s.Magic = spellDictionary(t)
			var err error
			s.UIText, err = LoadUIText("../../assets/original-derived-data/ui-text.json")
			if err != nil {
				t.Fatal(err)
			}
			tr := &Translations{UI: NewUITranslations(map[string]string{
				itoa(SpellRangeRecord): "短程", itoa(SpellRangeRecord + 1): "長程",
			})}
			s.Party[0].Order = s.door.Order
			s.Party[0].Spells = []Spell{{Name: "Pearl Might", Effect: 1, Guards: []int{16, 0, 0, 0}}}
			if startChinese {
				s.SetLocale(tr, nil, nil)
			}
			s.StartScroll()
			s.MoveScroll(1)
			yes(s)
			yes(s)
			s.MoveSpellField(SpellFieldTargetFlag)
			yes(s)
			s.MoveScroll(1)
			model := func() string {
				e := s.scroll.edit
				data, err := json.Marshal([]any{s.Party, s.Roster, e.draft, e.slot, e.field, e.top, e.cursor, e.options, e.typing, e.saving})
				if err != nil {
					t.Fatal(err)
				}
				return string(data)
			}
			before := model()
			s.Rand = func(int) int { t.Fatal("切換射程選單擲骰"); return 0 }
			s.SaveGame = func() error { t.Fatal("切換射程選單保存遊戲"); return nil }
			for _, locale := range []*Translations{tr, nil, tr, nil} {
				s.SetLocale(locale, nil, nil)
				menu := s.Inside.SpellEdit.Menu
				want := []string{s.uiRecord(SpellRangeRecord), s.uiRecord(SpellRangeRecord + 1)}
				if menu == nil || !reflect.DeepEqual(menu.Rows, want) || menu.Selected != 1 || menu.Total != 2 {
					t.Fatal("射程選單未依語言更新或選取位置改變", menu, want)
				}
				if model() != before {
					t.Fatal("切換改變草稿、選項索引、角色或資源")
				}
			}
			yes(s)
			if SpellFieldValue(s.Magic, s.scroll.edit.draft, SpellFieldTargetFlag) != 1 {
				t.Fatal("切換後確認未採用選中的Long索引")
			}
			if SpellFieldValue(s.Magic, s.Party[0].Spells[0], SpellFieldTargetFlag) != 0 {
				t.Fatal("尚未提交就改動角色法術")
			}
		})
	}
}

func TestLiveTrainingCountAndScrollMenu(t *testing.T) {
	s := trainSession(t, 3000)
	s.train = &trainState{side: 0, count: 3}
	s.trainPrompt(nil)
	english := append([]string(nil), s.Inside.Dialog...)
	if !strings.Contains(strings.Join(english, " "), "Points did you want?") {
		t.Fatal(english)
	}
	tr := &Translations{UI: NewUITranslations(map[string]string{
		itoa(HowManyRecord): "想練多少", itoa(SideRecord): "攻擊", itoa(SkillWordRecord): "技能@",
		itoa(PointsRecord): "點數", itoa(LearnSpellRecord): "學習法術",
	})}
	s.SetLocale(tr, nil, nil)
	if s.train.count != 3 || !strings.Contains(strings.Join(s.Inside.Dialog, " "), "點數3"+TextCaret) {
		t.Fatal(s.Inside.Dialog)
	}
	s.SetLocale(nil, nil, nil)
	if !reflect.DeepEqual(english, s.Inside.Dialog) {
		t.Fatal(s.Inside.Dialog)
	}
	s.scroll = &scrollState{}
	s.showScrollMenu()
	s.SetLocale(tr, nil, nil)
	if s.Inside.List.Rows[0] != "學習法術" {
		t.Fatal(s.Inside.List)
	}
	s.SetLocale(nil, nil, nil)
	if s.Inside.List.Rows[0] != s.uiRecord(LearnSpellRecord) {
		t.Fatal(s.Inside.List)
	}
}

func TestLocalePendingSourceSurvivesAdvance(t *testing.T) {
	s := shopSession(t, 3000, [2]int{0x07, 0x02}, armourerGoods())
	s.UIText = shopText()
	s.saySource(func(v *Session) []string { return v.uiLines(AskBuyRecord) }, func(v *Session) []string { return v.uiLines(AskEatRecord) })
	tr := &Translations{UI: NewUITranslations(map[string]string{itoa(AskBuyRecord): "買嗎？", itoa(AskEatRecord): "吃嗎？"})}
	s.SetLocale(tr, nil, nil)
	s.Continue()
	if !reflect.DeepEqual(s.Inside.Dialog, []string{"吃嗎？"}) {
		t.Fatal(s.Inside.Dialog)
	}
	s.SetLocale(nil, nil, nil)
	if !reflect.DeepEqual(s.Inside.Dialog, s.uiLines(AskEatRecord)) {
		t.Fatal("下一段來源遺失", s.Inside.Dialog)
	}
}
