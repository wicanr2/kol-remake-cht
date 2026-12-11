package game

import (
	"reflect"
	"strings"
	"testing"

	"github.com/wicanr2/kol-remake-cht/internal/battle"
	"github.com/wicanr2/kol-remake-cht/internal/i18n"
	"github.com/wicanr2/kol-remake-cht/internal/town"
)

func TestLiveSpellOutcomesRetainWaitingStateAndRolledEffect(t *testing.T) {
	bank, err := town.LoadUIText("../../assets/original-derived-data/ui-text.json")
	if err != nil {
		t.Fatal(err)
	}
	tr, err := loadTranslations("../../docs/i18n/town-zh-Hant.json", "../../docs/i18n/ui-zh-Hant.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"hurt", "heal", "empty", "blocked"} {
		t.Run(name, func(t *testing.T) {
			rng := &areaPromptRand{}
			s := &battle.State{Rand: rng, Stage: battle.StageField,
				Party: []battle.Member{{Name: "CASTER", Spells: []battle.Spell{{Name: "Pearl Body", Effect: 6}}}, {Name: "TARGET"}},
				Actors: []battle.Actor{
					{Name: "CASTER", Side: battle.SideParty, Member: 0, Head: 10, Chest: 10, Threshold: 100, Stamina: 100, X: 5, Y: 5, Command: battle.CmdCast, Negative: name == "hurt"},
					{Name: "TARGET", Side: battle.SideParty, Member: 1, Head: 10, Chest: 10, Threshold: 100, Stamina: 100, X: 4, Y: 5},
				}}
			if name == "empty" {
				s.Actors[1].Side = battle.SideEmpty
			}
			if name == "blocked" {
				s.Actors[1].Ward = 0x10
			}
			s.Exec.Order, s.Plan.Prompt = []int{0}, battle.PromptExecuting
			g := &game{strings: &i18n.Table{Language: "en"}, quest: &questBattle{state: s, bank: bank, english: true},
				localeTranslations: tr, localeApply: func(string) {}, arenaFighter: -1}
			checkLocale := func() {
				t.Helper()
				before, err := g.displayModel()
				if err != nil {
					t.Fatal(err)
				}
				calls := append([]int(nil), rng.calls...)
				english := append([]string(nil), s.Exec.Text...)
				for _, language := range []string{"zh-Hant", "en", "zh-Hant", "en"} {
					if err := g.setLanguage(language); err != nil {
						t.Fatal(err)
					}
					after, err := g.displayModel()
					if err != nil || string(before) != string(after) || !reflect.DeepEqual(calls, rng.calls) {
						t.Fatal("切換語言改變法術等待、效果、角色或亂數", err)
					}
					if (language == "en") != reflect.DeepEqual(english, s.Exec.Text) {
						t.Fatal("法術訊息未依語言切換或原文未還原", language, s.Exec.Text)
					}
				}
			}
			g.battleStep()
			checkLocale()
			if name == "empty" || name == "blocked" {
				want := "nothing is there"
				if name == "blocked" {
					want = "has no effect"
				}
				if !strings.Contains(strings.Join(s.Exec.Text, " "), want) || len(rng.calls) != 0 || s.Area != nil || s.Actors[1].Chest != 10 {
					t.Fatal("空目標或無效果分支改動目標、擲骰或漏訊息", s.Exec.Text, rng.calls)
				}
				return
			}
			if s.Plan.Prompt != battle.PromptArea || s.Area == nil || s.Area.Negative != (name == "hurt") || s.Actors[1].Chest != 10 {
				t.Fatal("部位尚未回答就套效果，或遺失正負方向")
			}
			before, _ := g.displayModel()
			calls := append([]int(nil), rng.calls...)
			for _, token := range []string{"RET", "0", "7"} {
				if err := g.applyBattleToken(s, token, func(*battle.State) { t.Fatal("無效部位輸入推進另一手") }); err != nil {
					t.Fatal(err)
				}
				after, _ := g.displayModel()
				if string(after) != string(before) || !reflect.DeepEqual(calls, rng.calls) {
					t.Fatal("無效部位輸入改變等待、效果或亂數")
				}
			}
			if err := g.applyBattleToken(s, "2", func(*battle.State) { t.Fatal("回答部位推進另一手") }); err != nil {
				t.Fatal(err)
			}
			want := 11
			if name == "hurt" {
				want = 9
			}
			if s.Area != nil || s.Plan.Prompt != battle.PromptExecuting || s.Actors[1].Chest != want || !reflect.DeepEqual(calls, rng.calls) {
				t.Fatal("回答未只套用已擲完的效果", s.Actors[1].Chest, rng.calls)
			}
			checkLocale()
		})
	}
}

func TestSpellGuardUsesSavedPartyWardAfterBattleEntry(t *testing.T) {
	bank, err := town.LoadUIText("../../assets/original-derived-data/ui-text.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, allowed := range []bool{false, true} {
		t.Run(map[bool]string{false: "blocked", true: "allowed"}[allowed], func(t *testing.T) {
			caster := town.Member{Name: "CASTER", Sheet: &town.Sheet{Ward: 0x10},
				Spells: []town.Spell{{Name: "Pearl Might", Effect: 1, Guards: []int{0, 0, 0, 0}}}}
			target := town.Member{Name: "TARGET", Sheet: &town.Sheet{Ward: 0x10}}
			for i := range caster.Sheet.Stats {
				caster.Sheet.Stats[i], target.Sheet.Stats[i] = 100, 100
			}
			if allowed {
				caster.Spells[0].Guards[0] = 0x10
			}
			party := []battle.Member{battleMember(caster), battleMember(target)}
			site := &battle.Site{Index: -1, PartyX: []int{5, 4}, PartyY: []int{5, 5}}
			s := battle.NewQuest(site, party, battle.Monster{}, battle.NewField())
			if s.Party[1].Ward != 0x10 || s.Actors[1].Ward != s.Party[1].Ward {
				t.Fatal("保存角色的法術分類未帶入參戰者", s.Party[1].Ward, s.Actors[1].Ward)
			}
			rng := &areaPromptRand{}
			s.Rand, s.Stage = rng, battle.StageField
			s.Actors[0].Command, s.Actors[0].Facing = battle.CmdCast, 0
			s.Exec.Order, s.Plan.Prompt = []int{0}, battle.PromptExecuting
			before := s.Actors[1].Strength
			g := &game{strings: &i18n.Table{Language: "en"}, quest: &questBattle{state: s, bank: bank, english: true}, arenaFighter: -1}
			g.battleStep()
			if allowed {
				if s.Actors[1].Strength != before+1 || len(rng.calls) != 2 {
					t.Fatal("相符分類沒有施法，或擲骰次數改變", s.Actors[1].Strength, rng.calls)
				}
			} else if !strings.Contains(strings.Join(s.Exec.Text, " "), "has no effect") || s.Actors[1].Strength != before || len(rng.calls) != 0 {
				t.Fatal("不符分類仍生效或擲骰", s.Exec.Text, rng.calls)
			}
		})
	}
}

func TestLiveBattleLanguageRetainsPendingPageAndState(t *testing.T) {
	bank, err := town.LoadUIText("../../assets/original-derived-data/ui-text.json")
	if err != nil {
		t.Fatal(err)
	}
	tr, err := loadTranslations("../../docs/i18n/town-zh-Hant.json", "../../docs/i18n/ui-zh-Hant.json")
	if err != nil {
		t.Fatal(err)
	}
	rng := &areaPromptRand{}
	s := &battle.State{Rand: rng, Stage: battle.StageField, Party: []battle.Member{{Name: "PLAYER"}}, Gold: 123}
	g := &game{strings: &i18n.Table{Language: "en"}, quest: &questBattle{state: s, bank: bank, english: true}, localeTranslations: tr, localeApply: func(string) {}}
	g.presentBattleText(func(view *game, state *battle.State) {
		state.Exec.Text = []string{view.battleRecord(town.AskBuyRecord)}
		state.Exec.Pending = [][]string{{view.battleRecord(town.AskEatRecord)}}
	})
	first := append([]string(nil), s.Exec.Text...)
	second := append([]string(nil), s.Exec.Pending[0]...)
	before := *s
	before.Exec.Text, before.Exec.Pending = nil, nil
	if err := g.setLanguage("zh-Hant"); err != nil {
		t.Fatal(err)
	}
	if reflect.DeepEqual(first, s.Exec.Text) {
		t.Fatal("戰鬥文字沒有切換")
	}
	s.Exec.Text, s.Exec.Pending = s.Exec.Pending[0], s.Exec.Pending[1:]
	if err := g.setLanguage("en"); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(second, s.Exec.Text) || len(s.Exec.Pending) != 0 {
		t.Fatal("切換重播了已讀段落", s.Exec)
	}
	after := *s
	after.Exec.Text, after.Exec.Pending = nil, nil
	if !reflect.DeepEqual(before, after) || len(rng.calls) != 0 {
		t.Fatal("語言切換改變戰鬥資料或亂數")
	}
}
