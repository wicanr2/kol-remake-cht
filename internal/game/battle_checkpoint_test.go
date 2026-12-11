package game

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wicanr2/kol-remake-cht/internal/battle"
	"github.com/wicanr2/kol-remake-cht/internal/roster"
	"github.com/wicanr2/kol-remake-cht/internal/save"
	"github.com/wicanr2/kol-remake-cht/internal/town"
	"github.com/wicanr2/kol-remake-cht/internal/world"
)

func TestRoundSaveRestoresArenaBetsOnce(t *testing.T) {
	base := filepath.Join(t.TempDir(), "campaign.dat")
	makeGame := func() *game {
		party := []town.Member{
			{ID: "one", Name: "First", Gold: 100, Speaker: true, Sheet: &town.Sheet{Rank: 2}},
			{ID: "two", Name: "Second", Gold: 50, Sheet: &town.Sheet{Rank: 2}},
		}
		r := &roster.Roster{Slots: make([]roster.Slot, 16)}
		for i := range party {
			m := &party[i]
			for j := range m.Sheet.Stats {
				m.Sheet.Stats[j] = 60
			}
			m.SyncCarried()
			r.Slots[i] = roster.Slot{Slot: i, ID: m.ID, Name: m.Name, Occupied: true}
		}
		play := &town.Session{Party: party, LeftTown: true, Outdoor: &town.Outdoor{}, UIText: &town.UIText{}}
		screen := &world.Screen{Travel: &world.Travel{X: 55, Y: 13, Step: 1}, Clock: world.NewClock()}
		g := &game{
			play: play, quest: &questBattle{}, arenaFighter: -1,
			arena:               &arenaDeps{rand: newRand(8), field: newRand(9)},
			worldSession:        &world.Session{Mode: world.ModeArena, Screen: screen, Rand: newRand(1)},
			monsterReloadMemory: &battle.MonsterReloadMemory{}, roundBase: base,
		}
		g.roundCampaign = func() (*save.Save, error) { return buildCompleteSave(play, screen, r, false) }
		return g
	}
	manual := makeGame()
	members := []battle.Member{battleMember(manual.play.Party[0]), battleMember(manual.play.Party[1])}
	st := battle.NewArena(1, 0, 2, battle.Monster{Size: 40, Health: 40}, members, battle.NewField())
	st.Rand = manual.arena.rand
	st.MonsterReloadMemory = manual.monsterReloadMemory
	st.Continue(st.Rand)
	manual.quest.state = st
	manual.arenaFighter, manual.arenaFightLevel, manual.arenaBets = 1, 2, []int{12, -7}
	if err := manual.writeRoundSave(); err != nil {
		t.Fatal(err)
	}
	path, saved, err := startupRoundSave(base, "", false)
	if err != nil || path != base+roundSaveSuffix || saved == nil {
		t.Fatalf("checkpoint startup selection: %s, %v", path, err)
	}
	reloaded := makeGame()
	reloaded.play.Party = completeParty(saved.campaign)
	if err := reloaded.restoreRoundSave(saved, nil); err != nil {
		t.Fatal(err)
	}
	other := reloaded.quest.state
	if !reflect.DeepEqual(st.Actors, other.Actors) || st.Current() != other.Current() ||
		manual.arena.rand.State() != reloaded.arena.rand.State() || reloaded.arena.rand != other.Rand {
		t.Fatal("arena actors, order, or shared battle random source changed")
	}
	other.Party[0].Quests[0] = 1
	if reloaded.play.Party[0].Quests[0] != 1 {
		t.Fatal("battle quest flags lost their campaign binding")
	}
	for _, g := range []*game{manual, reloaded} {
		s := g.quest.state
		s.Stage, s.Verdict = battle.StageDone, battle.VerdictWon
		for i := 0; i < 4; i++ {
			g.battleStep()
		}
		if g.quest.state != nil || g.play.Party[0].Gold != 112 || g.play.Party[1].Gold != 43 {
			t.Fatalf("bets did not settle exactly once: %d / %d", g.play.Party[0].Gold, g.play.Party[1].Gold)
		}
	}
	if manual.play.Party[1].Sheet.Rank != reloaded.play.Party[1].Sheet.Rank {
		t.Fatal("arena promotion differed after restart")
	}
	ordinary, err := manual.roundCampaign()
	if err != nil {
		t.Fatal(err)
	}
	if err := save.Write(base, ordinary); err != nil {
		t.Fatal(err)
	}
	if path, saved, err := startupRoundSave(base, base, false); err != nil || path != base || saved != nil {
		t.Fatalf("old checkpoint displaced regular save: %q %t %v", path, saved != nil, err)
	}
}
