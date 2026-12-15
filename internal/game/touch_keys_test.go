package game

import (
	"io/fs"
	"reflect"
	"strconv"
	"testing"

	"github.com/wicanr2/kol-remake-cht/internal/battle"
	"github.com/wicanr2/kol-remake-cht/internal/bitmapedit"
	"github.com/wicanr2/kol-remake-cht/internal/charcreate"
	"github.com/wicanr2/kol-remake-cht/internal/flow"
	"github.com/wicanr2/kol-remake-cht/internal/font"
	"github.com/wicanr2/kol-remake-cht/internal/i18n"
	"github.com/wicanr2/kol-remake-cht/internal/input"
	"github.com/wicanr2/kol-remake-cht/internal/roster"
	"github.com/wicanr2/kol-remake-cht/internal/town"
	"github.com/wicanr2/kol-remake-cht/internal/world"
)

func touchKeyTokens(keys []touchKey) [][]string {
	out := make([][]string, len(keys))
	for i, k := range keys {
		out[i] = k.Tokens
	}
	return out
}

// SPEC-047 第 3 節「刪除角色」：確認窗用「是／否」情境鍵，按「是」就刪。
func TestTouchKeysDeleteConfirm(t *testing.T) {
	r := rosterOf("A", "B")
	f := &flow.Flow{Scene: flow.SceneDelete, Roster: r, Remove: roster.NewDeleteFlow(r)}
	g := bookGame(true, f)
	if keys, _ := g.contextKeys(); keys != nil {
		t.Fatalf("清單上不應有情境鍵：%v", keys)
	}
	f.Key("RET")
	keys, _ := g.contextKeys()
	if !reflect.DeepEqual(touchKeyTokens(keys), [][]string{{"Y"}, {"N"}}) {
		t.Fatalf("確認窗情境鍵 %v", touchKeyTokens(keys))
	}
	f.Key(keys[0].Tokens[0])
	if f.Remove.Confirm || len(r.Occupied()) != 1 {
		t.Fatal("按「是」沒有刪掉角色")
	}
}

// 「圖像編輯器」：存檔問句只收 y／n，其餘時候有落筆、提筆、取色與切換。
func TestTouchKeysBitmapEditor(t *testing.T) {
	f := &flow.Flow{Scene: flow.SceneEditor, Editor: bitmapedit.New(bitmapedit.Bitmap{}, nil)}
	g := bookGame(true, f)
	keys, _ := g.contextKeys()
	if !reflect.DeepEqual(touchKeyTokens(keys), [][]string{{"d"}, {"u"}, {"c"}, {"ESC"}}) {
		t.Fatalf("編輯器情境鍵 %v", touchKeyTokens(keys))
	}
	f.Editor.Asking = true
	keys, _ = g.contextKeys()
	if !reflect.DeepEqual(touchKeyTokens(keys), [][]string{{"y"}, {"n"}}) {
		t.Fatalf("存檔問句情境鍵 %v", touchKeyTokens(keys))
	}
}

// 「戰鬥要逃跑嗎、要撿嗎」用是／否；「法術選部位」用 1–6，標部位名稱。
func TestTouchKeysBattlePrompts(t *testing.T) {
	s := &battle.State{Stage: battle.StageField}
	g := &game{flow: &flow.Flow{Scene: flow.SceneTown}, quest: &questBattle{state: s}, strings: &i18n.Table{}}
	for _, p := range []battle.Prompt{battle.PromptFlee, battle.PromptPickUp} {
		s.Plan.Prompt = p
		keys, _ := g.contextKeys()
		if !reflect.DeepEqual(touchKeyTokens(keys), [][]string{{"Y"}, {"N"}}) {
			t.Fatalf("問句 %v 情境鍵 %v", p, touchKeyTokens(keys))
		}
	}
	s.Plan.Prompt = battle.PromptArea
	keys, _ := g.contextKeys()
	if len(keys) != 6 {
		t.Fatalf("部位鍵 %d 顆", len(keys))
	}
	for i, k := range keys {
		if !reflect.DeepEqual(k.Tokens, []string{strconv.Itoa(i + 1)}) {
			t.Fatalf("部位鍵 %d：%v", i, k.Tokens)
		}
	}
	s.Plan.Prompt = battle.PromptCommand
	if keys, _ := g.contextKeys(); keys != nil {
		t.Fatalf("下指令時不顯示情境鍵：%v", touchKeyTokens(keys))
	}
}

// 「賭場金額」：數字情境鍵打金額，確定送出，與鍵盤路徑走到同一個下一步。
func TestTouchKeysArenaBet(t *testing.T) {
	g := arenaMouseGame(t, true, arenaMouseMember("A", 0), arenaMouseMember("B", 50))
	clickRow(g, 0)
	clickIcon(g, 0)
	clickIcon(g, 0)
	clickIcon(g, 0)
	clickRow(g, 1)
	if !g.play.BettingAmount() {
		t.Fatal("沒有走到金額")
	}
	keys, cols := g.contextKeys()
	if len(keys) != 12 || cols != 2 {
		t.Fatalf("金額鍵 %d 顆 %d 欄", len(keys), cols)
	}
	press := func(tok string) {
		for _, k := range keys {
			if k.Tokens[0] == tok {
				_ = g.playToken(tok)
				return
			}
		}
		t.Fatalf("沒有 %s 鍵", tok)
	}
	press("7")
	press("BS")
	press("5")
	press("RET")
	wantIcons(t, g, "押他會贏嗎", town.IconYes, town.IconNo)
	if keys, _ := g.contextKeys(); keys != nil {
		t.Fatalf("送出金額後不應再有數字鍵：%v", touchKeyTokens(keys))
	}
}

// 「建角名字」用遊戲內鍵盤；字母鍵送大寫字母、退格送 BS。
func TestTouchKeyboardTypesName(t *testing.T) {
	st := charcreate.New(nil, nil)
	f := &flow.Flow{Scene: flow.SceneNewChar, Create: st}
	g := bookGame(true, f)
	if _, max, ok := g.typingField(); !ok || max != charcreate.NameCapacity {
		t.Fatalf("名字層應顯示鍵盤，上限 %d", max)
	}
	for _, tok := range []string{"A", "R", "T", "SPACE", "X", "BS"} {
		f.Key(tok)
	}
	if text, _, _ := g.typingField(); text != "ART " {
		t.Fatalf("打出 %q", text)
	}
	_, _, keys := input.NewTouchLayout(2400, 1080, 2.625).Keyboard()
	seen := map[string]bool{}
	for _, k := range keys {
		seen[k.Token] = true
	}
	for _, tok := range []string{"A", "R", "T", "SPACE", "X", "BS", "RET", "ESC"} {
		if !seen[tok] {
			t.Fatalf("鍵盤缺 %s", tok)
		}
	}
}

// 返回鍵（D7）：有 ESC 的畫面送 ESC；城鎮、競技場與戰鬥選 U-TURN；目錄頁兩者都沒有。
func TestTouchBackTokens(t *testing.T) {
	for _, scene := range []flow.Scene{flow.SceneMenu, flow.SceneSelect, flow.SceneEditPick, flow.SceneNewChar, flow.SceneDelete, flow.SceneEditor} {
		if got := bookGame(true, &flow.Flow{Scene: scene}).backTokens(); !reflect.DeepEqual(got, []string{"ESC"}) {
			t.Fatalf("%s 返回送 %v", scene, got)
		}
	}
	if got := bookGame(true, &flow.Flow{Scene: flow.SceneContents}).backTokens(); got != nil {
		t.Fatalf("目錄頁返回應打開選單：%v", got)
	}

	g := arenaMouseGame(t, true, arenaMouseMember("A", 0), arenaMouseMember("B", 0))
	got := g.backTokens()
	if !reflect.DeepEqual(got, []string{">", "RET"}) {
		t.Fatalf("競技場返回送 %v", got)
	}
	for _, tok := range got {
		_ = g.playToken(tok)
	}
	if g.play.InArena() {
		t.Fatal("返回沒有離開競技場")
	}

	s := &battle.State{Stage: battle.StageField}
	s.Plan.Bar, s.Plan.Selected = []int{battle.CmdYes, battle.CmdCancel}, 0
	b := &game{flow: &flow.Flow{Scene: flow.SceneTown}, quest: &questBattle{state: s}}
	if got := b.backTokens(); !reflect.DeepEqual(got, []string{">", "RET"}) {
		t.Fatalf("戰鬥返回送 %v", got)
	}
	s.Plan.Selected = 1
	if got := b.backTokens(); !reflect.DeepEqual(got, []string{"RET"}) {
		t.Fatalf("白框已在 U-TURN 時返回送 %v", got)
	}

	ws := &world.Session{Mode: world.ModeMap, Screen: &world.Screen{Icons: []int{world.IconDoor, world.IconUTurn}}}
	w := &game{flow: &flow.Flow{Scene: flow.SceneTown}, worldSession: ws,
		play: &town.Session{LeftTown: true, WorldEntered: true, Outdoor: &town.Outdoor{}}}
	if got := w.backTokens(); !reflect.DeepEqual(got, []string{"ICON:1"}) {
		t.Fatalf("野外返回送 %v", got)
	}
}

// 觸控鍵上的字兩種語言都要有字模：工具列字型或中文介面字型。
func TestTouchLabelsHaveGlyphs(t *testing.T) {
	root, err := fs.Sub(toolbarFonts, "toolbarfont")
	if err != nil {
		t.Fatal(err)
	}
	face, err := font.LoadFS(root, "toolbar")
	if err != nil {
		t.Fatal(err)
	}
	cjk, err := font.Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	labels := &i18n.Table{}
	if err := labels.LoadInterface("../../docs/i18n/interface.tsv"); err != nil {
		t.Fatal(err)
	}
	g := &game{cjk: cjk, interfaceStrings: labels}
	g.toolbar.face = face
	keys := []string{"menu", "back", "yes", "no", "ok", "cancel", "space", "backspace", "pen_down", "pen_up", "pick", "toggle"}
	for i := 1; i <= 6; i++ {
		keys = append(keys, "area."+strconv.Itoa(i))
	}
	for _, language := range []string{"en", "zh-Hant"} {
		labels.Language = language
		for _, k := range keys {
			text := g.interfaceText("remake.touch." + k)
			if text == "" || text[0] == '[' {
				t.Fatalf("%s 缺譯文 %s", language, k)
			}
			f := g.toolbarTextFont(text)
			for _, r := range text {
				if r != ' ' && !f.HasRune(r) {
					t.Errorf("%s %s 缺字 %q", language, k, r)
				}
			}
		}
	}
	for _, r := range "QWERTYUIOPASDFGHJKLZXCVBNM0123456789_/　" {
		if !face.HasRune(r) {
			t.Errorf("工具列字型缺 %q", r)
		}
	}
}

// 隊員情境鍵：編號加名字，長名字截成前 8 字。
func TestPartyKeysShortenLongNames(t *testing.T) {
	keys := partyKeys([]town.Member{{Name: "ddduhh"}, {Name: "WWWWWWWWWWWWWWWW"}})
	if keys[0].Text != "1 ddduhh" || keys[1].Text != "2 WWWWWWWW.." {
		t.Fatalf("標籤：%q %q", keys[0].Text, keys[1].Text)
	}
	if !reflect.DeepEqual(touchKeyTokens(keys), [][]string{{"1"}, {"2"}}) {
		t.Fatalf("token：%v", touchKeyTokens(keys))
	}
}
