package game

import (
	"encoding/hex"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wicanr2/kol-remake-cht/internal/battle"
	"github.com/wicanr2/kol-remake-cht/internal/roster"
	"github.com/wicanr2/kol-remake-cht/internal/save"
	"github.com/wicanr2/kol-remake-cht/internal/town"
	"github.com/wicanr2/kol-remake-cht/internal/world"
)

func TestConsecutiveVictoriesKeepRewardsAndSpoilsAfterSave(t *testing.T) {
	items, err := battle.LoadSpoilItems("../../assets/original-derived-data/items.json")
	if err != nil {
		t.Fatal(err)
	}
	const index = 19
	entry := items[index]
	if entry.Index != index || entry.Name != "War Hammer" {
		t.Fatalf("unexpected drop table entry: %+v", entry)
	}
	member := town.Member{ID: "PLAYER", Name: "PLAYER", Speaker: true, Sheet: &town.Sheet{}}
	g := &game{
		play:  &town.Session{Party: []town.Member{member}, LeftTown: true},
		quest: &questBattle{}, arenaFighter: -1,
	}
	conditions := []int{37, 49}
	for i, condition := range conditions {
		s := &battle.State{
			Stage: battle.StageDone, Verdict: battle.VerdictWon, Gold: 15, Adventure: 23,
			Party: []battle.Member{battleMember(g.play.Party[0])},
			Actors: []battle.Actor{
				{Side: battle.SideParty, Member: 0, Head: 10, Chest: 10},
				{Side: battle.SideMonster, Member: -1},
			},
		}
		// Isolate the drop: pass its gate, award one item, choose row 19, and roll condition.
		dice := &scriptedRolls{values: []int{1, 1, index + 1, condition}, next: newRand(1)}
		if slots := s.DropSpoils(items, dice); !reflect.DeepEqual(slots, []int{0}) || len(dice.values) != 0 {
			t.Fatalf("victory %d: unexpected drop slots or draw count: %v, %v", i+1, slots, dice.values)
		}
		g.quest.state = s
		g.battleStep()
		if s.Stage != battle.StageSpoils {
			t.Fatalf("victory %d skipped the spoil list", i+1)
		}
		if err := g.playToken("RET"); err != nil {
			t.Fatal(err)
		}
		g.battleStep()
		if g.quest.state != nil {
			t.Fatalf("victory %d did not finish after taking the last spoil", i+1)
		}
		if m := g.play.Party[0]; m.Gold != (i+1)*15 || m.Sheet.AdventurePoints != (i+1)*23 {
			t.Fatalf("victory %d did not pay exactly once: %d gold, %d points", i+1, m.Gold, m.Sheet.AdventurePoints)
		}
	}
	r := &roster.Roster{Slots: make([]roster.Slot, 16)}
	r.Slots[0] = roster.Slot{Slot: 0, ID: member.ID, Name: member.Name, Occupied: true}
	w := &world.Screen{Travel: &world.Travel{}, Clock: world.NewClock()}
	campaign, err := buildCompleteSave(g.play, w, r, false)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "spoils.json")
	if err := save.Write(path, campaign); err != nil {
		t.Fatal(err)
	}
	loaded, err := save.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	got := savedParty(loaded)[0]
	if len(got.Backpack) != len(conditions) || got.Gold != 30 || got.Sheet.AdventurePoints != 46 {
		t.Fatalf("saved rewards did not survive reload: %+v", got)
	}
	for slot, condition := range conditions {
		item := got.Backpack[slot]
		wantRecord := entry.Record[:22] + fmt.Sprintf("%02x", condition) + entry.Record[24:]
		if item.Name != entry.Name || item.Index != index || item.Condition != condition ||
			item.Record != wantRecord || hex.EncodeToString(got.Carried[slot+1]) != wantRecord {
			t.Fatalf("saved spoil %d lost catalog or item data: %+v", slot+1, item)
		}
	}
}

// 驗證已結算狀態接正式共同出口、完整v2檔案往返；正常GUI另產收據。
func TestBattleLootSaveKeepsPocketHoles(t *testing.T) {
	m := town.Member{ID: "PLAYER", Name: "PLAYER", Gold: 1009, Sheet: &town.Sheet{}}
	for k := 0; k < 6; k++ {
		raw := make([]byte, 16)
		raw[0] = byte(k + 1)
		m.Backpack = append(m.Backpack, town.Good{Name: "ITEM", Record: hex.EncodeToString(raw)})
	}
	m.SyncCarried()
	s := battle.NewQuest(&battle.Site{Index: -1, PartyX: []int{0}, PartyY: []int{0}}, []battle.Member{battleMember(m)}, battle.Monster{LootChance: 20}, battle.NewField())
	s.Stage, s.Verdict = battle.StageDone, battle.VerdictLost
	s.Actors[0].Head = 0
	s.Actors[0].Damage = 48
	s.Exec.Text = []string{"已顯示敗北"}
	// 元件測試顯式控制骰值：只清背包第三格與錢包，其餘槽保留。
	s.Rand = &lootHoleRand{}
	g := &game{play: &town.Session{Party: []town.Member{m}, LeftTown: true}, quest: &questBattle{state: s}, arenaFighter: -1}
	g.battleStep()
	got := g.play.Party[0]
	if g.quest.state != nil || got.Wounds != 24 || got.Gold != 0 || len(got.Backpack) != 6 || got.Backpack[2].Name != "" || got.Backpack[3].Record != m.Backpack[3].Record || got.Carried[3][0] != 0 || got.Carried[4][0] != 4 {
		t.Fatal("搜刮出口未保留固定背包槽")
	}
	r := &roster.Roster{Slots: make([]roster.Slot, 16)}
	r.Slots[0] = roster.Slot{Slot: 0, ID: m.ID, Name: m.Name, Occupied: true}
	w := &world.Screen{Travel: &world.Travel{}, Clock: world.NewClock()}
	complete, err := buildCompleteSave(g.play, w, r, false)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "loot-v2.json")
	if err := save.Write(path, complete); err != nil {
		t.Fatal(err)
	}
	loaded, err := save.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	party := savedParty(loaded)
	if len(party) != 1 || party[0].Gold != 0 || party[0].Wounds != 24 || !reflect.DeepEqual(party[0].Backpack, got.Backpack) || !reflect.DeepEqual(party[0].Carried, got.Carried) {
		t.Fatal("搜刮後資料重載不符")
	}
}

type lootHoleRand struct{ calls int }

func (r *lootHoleRand) Roll(int) int {
	r.calls++
	if r.calls == 3 || r.calls == 16 {
		return 1
	}
	return 100
}
