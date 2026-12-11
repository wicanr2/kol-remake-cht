package game

import (
	"testing"

	"github.com/wicanr2/kol-remake-cht/internal/battle"
	"github.com/wicanr2/kol-remake-cht/internal/town"
)

func TestArenaMaterialAfterWritebackAndExactlyOnce(t *testing.T) {
	buildings, err := town.LoadBuildings("../../assets/original-derived-data/town-buildings.json")
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := town.NewForgeCatalog(buildings)
	if err != nil {
		t.Fatal(err)
	}
	ingot, _ := catalog.Material(town.ForgeCopper)
	pic, err := loadBattlePNG("../../assets/original-derived-png/ega/BATTLE/battle-map-24.png")
	if err != nil {
		t.Fatal(err)
	}
	field, err := battle.LoadField(pic)
	if err != nil {
		t.Fatal(err)
	}
	for _, won := range []bool{true, false} {
		t.Run(map[bool]string{true: "won", false: "lost"}[won], func(t *testing.T) {
			s := &town.Session{Outdoor: &town.Outdoor{}, UIText: &town.UIText{}, ForgeCatalog: catalog,
				Party:         []town.Member{{Name: "TEST", Gold: 1000, Backpack: []town.Good{ingot}, Sheet: &town.Sheet{Stats: [7]int{255, 255, 255, 255, 255, 255, 255}, Weapons: []town.WeaponRow{{Weapon: 92, OffenceRaw: 300, DefenceRaw: 300}}}}},
				InterfaceText: func(key string) string { return key }}
			g := &game{play: s, quest: &questBattle{}, arenaFighter: -1, arena: &arenaDeps{mapField: field, monsters: &battle.Monsters{}, bank: &town.UIText{}, rand: newRand(1), field: newRand(1)}}
			if !s.EnterArena(&town.Inn{}) {
				t.Fatal("entry failed")
			}
			s.Key("RET")
			g.startArenaFight()
			if g.quest.state == nil || g.arenaFightLevel < 1 {
				t.Fatal("fight level not frozen")
			}
			st := g.quest.state
			st.Stage = battle.StageDone
			st.Verdict = battle.VerdictLost
			if won {
				st.Verdict = battle.VerdictWon
			}
			g.battleStep()
			if g.quest.state != nil {
				t.Fatal("battle did not finish")
			}
			if !won {
				if s.InArena() {
					t.Fatal("loss awarded material")
				}
				return
			}
			if !s.InArena() || s.Inside.Service == nil || len(s.Party[0].Backpack) != 1 {
				t.Fatal("reward was given before choice or missing")
			}
			s.Key("RET")
			if len(s.Party[0].Backpack) != 2 || s.Party[0].Backpack[1].Name != "Copper Ingot" || s.Party[0].Backpack[0].Record != ingot.Record {
				t.Fatal("writeback overwrote item or reward missing")
			}
			s.Key("SPACE")
			g.battleStep()
			if len(s.Party[0].Backpack) != 2 || s.InArena() {
				t.Fatal("reward repeated")
			}
		})
	}
}
