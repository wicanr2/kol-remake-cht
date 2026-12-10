package main

import (
	"image"
	"reflect"
	"testing"

	"github.com/wicanr2/kol-remake-cht/internal/flow"
	"github.com/wicanr2/kol-remake-cht/internal/i18n"
	"github.com/wicanr2/kol-remake-cht/internal/input"
	"github.com/wicanr2/kol-remake-cht/internal/town"
	"github.com/wicanr2/kol-remake-cht/internal/world"
)

// 競技場與領料借建築畫面（RE-108），可點區要跟著畫面上的圖示列與清單走，
// 不能沿用底下野外那一列。這裡全程只用左鍵，經 flowTargets 與 playToken
// 這條正式路徑，與 Update 裡的分派相同。

func arenaMouseMember(name string, gold int) town.Member {
	// 帳面位階 0、攻防 300 換成實得位階 3，夠格上場。
	return town.Member{Name: name, Gold: gold, Sheet: &town.Sheet{
		Weapons: []town.WeaponRow{{OffenceRaw: 300, DefenceRaw: 300}}}}
}

func arenaMouseGame(t *testing.T, cjk bool, party ...town.Member) *game {
	t.Helper()
	s := &town.Session{Party: party, Trans: &town.Translations{}, UIText: &town.UIText{},
		Outdoor: &town.Outdoor{}, LeftTown: true, WorldEntered: true}
	// 野外那一列故意給六格、白框停在第 0 格，舊的錯誤分派會把點擊交給它。
	ws := &world.Session{Mode: world.ModeArena,
		Screen: &world.Screen{Icons: []int{1, 2, 3, 4, 5, 6}, Selected: 0}}
	g := &game{flow: &flow.Flow{Scene: flow.SceneTown}, play: s, worldSession: ws}
	if cjk {
		g.strings = &i18n.Table{}
	}
	if !s.EnterArena(&town.Inn{Party: s.Party}) {
		t.Fatal("進不了競技場")
	}
	return g
}

// leftClick 在 p 按一下左鍵；點不中任何可點區就送 fallback，與 mouseTokens 相同。
// 正式迴圈出城後忽略這一層不認得的 token，這裡照做。
func leftClick(g *game, p image.Point) []string {
	tokens := input.Hit(g.flowTargets(), p.X, p.Y, "RET")
	for _, tok := range tokens {
		_ = g.playToken(tok)
	}
	return tokens
}

// clickIcon 點建築圖示列的第 i 格。
func clickIcon(g *game, i int) []string {
	cell := iconTargets(i+1, 0, g.strings != nil)[i].Rect
	return leftClick(g, cell.Min.Add(image.Pt(1, 1)))
}

// clickRow 點建築清單的第 i 列。
func clickRow(g *game, i int) []string {
	row := recruitTargets(g.play.Inside, g.strings != nil)[i].Rect
	return leftClick(g, row.Min.Add(image.Pt(1, 1)))
}

func iconIDs(in *town.Inn) []int {
	out := make([]int, len(in.Icons))
	for i, sprite := range in.Icons {
		out[i] = sprite - town.IconSprite(0)
	}
	return out
}

func wantIcons(t *testing.T, g *game, step string, ids ...int) {
	t.Helper()
	if got := iconIDs(g.play.Inside); !reflect.DeepEqual(got, ids) {
		t.Fatalf("%s：圖示列 %v，要 %v", step, got, ids)
	}
}

// 圖示列第二格以後要能用兩下左鍵選到：第一下移白框，第二下確認（RE-167）。
func TestArenaMouseChoosesNoAndUTurn(t *testing.T) {
	for _, cjk := range []bool{false, true} {
		// 「誰要上場」清單上選 U-TURN 離開競技場。
		g := arenaMouseGame(t, cjk, arenaMouseMember("A", 0), arenaMouseMember("B", 0))
		wantIcons(t, g, "誰要上場", town.IconYes, town.IconUTurn)
		if got := clickIcon(g, 1); !reflect.DeepEqual(got, []string{">"}) {
			t.Fatalf("中文=%v 第一下點 U-TURN 送 %v，要只移白框", cjk, got)
		}
		if g.play.Inside.Selected != 1 {
			t.Fatalf("中文=%v 白框停在 %d，要在 U-TURN", cjk, g.play.Inside.Selected)
		}
		clickIcon(g, 1)
		if g.play.InArena() {
			t.Fatalf("中文=%v 第二下點 U-TURN 沒有離開競技場", cjk)
		}

		// 點清單第二列選 B，再在「確定要進去嗎」選 NO。
		g = arenaMouseGame(t, cjk, arenaMouseMember("A", 0), arenaMouseMember("B", 0))
		if got := clickRow(g, 1); !reflect.DeepEqual(got, []string{"D", "RET"}) {
			t.Fatalf("中文=%v 點第二列送 %v", cjk, got)
		}
		wantIcons(t, g, "確定要進去嗎", town.IconYes, town.IconNo)
		clickIcon(g, 1)
		clickIcon(g, 1)
		wantIcons(t, g, "答 NO 之後", town.IconSpacebar)
		if g.play.PendingFight() != nil {
			t.Fatalf("中文=%v 答 NO 卻排了一場", cjk)
		}
	}
}

// 賭場：不下注、改押注對象、押他會輸，每一步只用左鍵與金額的數字鍵。
func TestArenaMouseBettingAnswers(t *testing.T) {
	for _, cjk := range []bool{false, true} {
		g := arenaMouseGame(t, cjk, arenaMouseMember("A", 0), arenaMouseMember("B", 50))
		clickRow(g, 0)
		clickIcon(g, 0) // 確定要進去：YES
		wantIcons(t, g, "賭場敘述", town.IconSpacebar)
		clickIcon(g, 0)
		wantIcons(t, g, "要不要下注", town.IconYes, town.IconNo)

		clickIcon(g, 0) // 要下注：YES
		wantIcons(t, g, "哪一位要押", town.IconYes, town.IconUTurn)
		clickIcon(g, 1)
		clickIcon(g, 1) // U-TURN 回到「要不要下注」
		wantIcons(t, g, "U-TURN 之後", town.IconYes, town.IconNo)

		clickIcon(g, 0)
		clickRow(g, 1) // 由 B 押
		if !g.play.BettingAmount() {
			t.Fatalf("中文=%v 點 B 之後沒有問金額", cjk)
		}
		_ = g.playToken("5")
		leftClick(g, image.Pt(0, 0)) // 金額頁沒有圖示，點空白處送出
		wantIcons(t, g, "押他會贏嗎", town.IconYes, town.IconNo)
		clickIcon(g, 1)
		clickIcon(g, 1) // NO：押他會輸
		if bets := g.play.ArenaBets(); len(bets) != 2 || bets[1] != -5 {
			t.Fatalf("中文=%v 賭注 %v，B 要押 −5", cjk, bets)
		}

		clickIcon(g, 0) // 讀完那一句回到「要不要下注」
		wantIcons(t, g, "押完之後", town.IconYes, town.IconNo)
		clickIcon(g, 1)
		clickIcon(g, 1) // NO：不再下注，開打
		if f := g.play.PendingFight(); f == nil || f.Member != 0 || !reflect.DeepEqual(f.Bets, []int{0, -5}) {
			t.Fatalf("中文=%v 開打的那一場 %+v", cjk, f)
		}
	}
}

// 領料頁：U-TURN 進「放棄嗎」，答 NO 回到選人，再點清單列由 B 領取。
func TestArenaMouseMaterialPickup(t *testing.T) {
	buildings, err := town.LoadBuildings("../../assets/original-derived-data/town-buildings.json")
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := town.NewForgeCatalog(buildings)
	if err != nil {
		t.Fatal(err)
	}
	for _, cjk := range []bool{false, true} {
		g := arenaMouseGame(t, cjk, arenaMouseMember("A", 0), arenaMouseMember("B", 0))
		g.play.ForgeCatalog = catalog
		g.play.InterfaceText = func(key string) string { return key }
		g.play.LeaveArena()
		reward, err := catalog.NewArenaMaterialReward(1, true)
		if err != nil {
			t.Fatal(err)
		}
		if !g.play.BeginArenaMaterial(reward) {
			t.Fatal("領料頁沒有打開")
		}
		wantIcons(t, g, "選誰領取", town.IconYes, town.IconMirror, town.IconUTurn)
		clickIcon(g, 2)
		clickIcon(g, 2)
		wantIcons(t, g, "放棄嗎", town.IconYes, town.IconNo)
		clickIcon(g, 1)
		clickIcon(g, 1)
		wantIcons(t, g, "答 NO 之後", town.IconYes, town.IconMirror, town.IconUTurn)
		clickRow(g, 1)
		if reward.Status() == "pending" || len(g.play.Party[1].Backpack) != 1 {
			t.Fatalf("中文=%v 點 B 那一列沒有由 B 領取：%s", cjk, reward.Status())
		}
	}
}

// 競技場的滾輪只在有清單的那幾頁捲動，與建築內相同。
func TestArenaWheelOnlyOnLists(t *testing.T) {
	g := arenaMouseGame(t, false, arenaMouseMember("A", 0), arenaMouseMember("B", 0))
	if !g.wheelAllowed() {
		t.Fatal("「誰要上場」清單要收滾輪")
	}
	clickRow(g, 0)
	if g.wheelAllowed() {
		t.Fatal("「確定要進去嗎」沒有清單，不該收滾輪")
	}
}
