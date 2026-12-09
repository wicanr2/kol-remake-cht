package main

import (
	"image"
	"reflect"
	"testing"

	"github.com/wicanr2/kol-remake-cht/internal/battle"
	"github.com/wicanr2/kol-remake-cht/internal/ui"
)

func TestBattleMarkerSpeedUsesPresentationTicks(t *testing.T) {
	marker := image.NewRGBA(image.Rect(0, 0, 16, 160))
	for _, tc := range []struct {
		interactive      bool
		speed, firstStep int
	}{
		{true, 100, 10},
		{true, 150, 7},
		{true, 200, 5},
		{false, 200, 10},
	} {
		tiles := &ui.BattleTiles{}
		state := &battle.State{Plan: battle.Planning{Prompt: battle.PromptTarget}}
		g := &game{interactive: tc.interactive, quest: &questBattle{state: state, tiles: tiles}}
		g.toolbar.ready = true
		g.toolbar.prefs.BattleMarkerSpeedPercent = tc.speed
		first, err := tiles.TargetRing(marker)
		if err != nil {
			t.Fatal(err)
		}
		for range tc.firstStep - 1 {
			g.advanceBattleMarker()
		}
		still, _ := tiles.TargetRing(marker)
		if still != first {
			t.Fatalf("倍率 %d、互動 %t：圓環過早切換畫格", tc.speed, tc.interactive)
		}
		g.advanceBattleMarker()
		next, _ := tiles.TargetRing(marker)
		if next == first || state.Plan.Prompt != battle.PromptTarget {
			t.Fatalf("倍率 %d、互動 %t：畫格未更新或選敵狀態改變", tc.speed, tc.interactive)
		}
	}
}

func TestFastBattleStopsOnContactAndQuestions(t *testing.T) {
	s := &battle.State{
		Stage: battle.StageField,
		Field: battle.NewField(),
		Plan:  battle.Planning{Prompt: battle.PromptExecuting},
		Actors: []battle.Actor{
			{Side: battle.SideParty, Head: 10, Chest: 10, X: 12, Y: 12},
			{Side: battle.SideMonster, Head: 10, Chest: 10, X: 12, Y: 17},
		},
	}
	g := &game{quest: &questBattle{state: s}, fastBattle: s}
	g.toolbar.prefs.FastBattle = true
	if fastBattleBlocker(s) != "" {
		t.Fatal("enemies beyond the view should allow fast-forward")
	}
	s.Actors[1].Y = 16
	if got := fastBattleBlocker(s); got != "enemy-visible" {
		t.Fatalf("visible enemy produced stop reason %q", got)
	}
	g.advanceFastBattle()
	if g.fastBattle != nil {
		t.Fatal("fast-forward continued with a visible enemy")
	}
	s.Actors[1].Y = 17
	for _, prompt := range []battle.Prompt{
		battle.PromptFlee, battle.PromptArea, battle.PromptPickUp,
		battle.PromptCommand, battle.PromptNextRound,
	} {
		s.Plan.Prompt = prompt
		if fastBattleBlocker(s) == "" {
			t.Errorf("fast-forward accepted prompt %v", prompt)
		}
	}
}

func TestFastBattleStopsWhenMovementIsBlocked(t *testing.T) {
	s := &battle.State{
		Stage: battle.StageField,
		Field: battle.NewField(),
		Plan:  battle.Planning{Prompt: battle.PromptExecuting},
		Rand:  newRand(1),
		Actors: []battle.Actor{
			{Side: battle.SideParty, Head: 10, Chest: 10, X: 20, Y: 20,
				Facing: 4, Command: battle.CmdMove, Style: battle.MoveFormBase},
			{Side: battle.SideParty, Head: 10, Chest: 10, X: 21, Y: 20,
				Command: battle.CmdRest},
			{Side: battle.SideMonster, Head: 10, Chest: 10, X: 40, Y: 40,
				Command: battle.CmdRest},
		},
		Exec: battle.Execution{Order: []int{0, 1, 2}},
	}
	g := &game{quest: &questBattle{state: s}, fastBattle: s}
	g.toolbar.prefs.FastBattle = true
	g.battleStep()

	if len(s.Exec.Log) != 1 || s.Exec.Log[0].Message != battle.BlockedRecord {
		t.Fatalf("expected one blocked move, got %+v", s.Exec.Log)
	}
	if g.fastBattle != nil {
		t.Fatal("fast-forward continued after a blocked move")
	}
	for range 2 * fastBattleInterval {
		g.advanceFastBattle()
	}
	if len(s.Exec.Log) != 1 || s.Plan.Prompt != battle.PromptExecuting {
		t.Fatal("battle advanced before the player confirmed the message")
	}
	g.battleStep()
	if len(s.Exec.Log) != 2 || s.Exec.Log[1].Message != battle.RestingRecord {
		t.Fatal("manual confirmation did not resume execution")
	}
}

func TestFastBattleKeepsSameRestAndNextRound(t *testing.T) {
	makeGame := func() (*game, *lcg) {
		random := newRand(1)
		s := &battle.State{
			Stage: battle.StageField,
			Field: battle.NewField(),
			Site:  &battle.Site{Index: -1},
			Plan:  battle.Planning{Prompt: battle.PromptExecuting},
			Rand:  random,
			Actors: []battle.Actor{
				{Side: battle.SideParty, Member: 0, Head: 10, Chest: 10, Stamina: 50,
					Fatigue: 15, X: 20, Y: 20, Command: battle.CmdRest},
				{Side: battle.SideMonster, Member: -1, Head: 10, Chest: 10, Stamina: 50,
					Fatigue: 15, X: 40, Y: 40, Command: battle.CmdRest},
			},
			Party: []battle.Member{{Name: "Scout"}},
			Exec:  battle.Execution{Order: []int{0, 1}},
			Round: battle.Round{Number: 1},
		}
		return &game{quest: &questBattle{state: s}, arenaFighter: -1}, random
	}
	fast, fastRand := makeGame()
	manual, manualRand := makeGame()
	fast.toolbar.prefs.FastBattle = true
	fast.fastBattle = fast.quest.state
	for tick := 0; tick < 180 && fast.fastBattle != nil; tick++ {
		fast.advanceFastBattle()
	}
	for n := 0; n < 20 && manual.quest.state.Plan.Prompt == battle.PromptExecuting; n++ {
		manual.battleStep()
	}
	f, m := fast.quest.state, manual.quest.state
	if f.Plan.Prompt != battle.PromptCommand || m.Plan.Prompt != battle.PromptCommand || fast.fastBattle != nil {
		t.Fatalf("expected to stop at next planning prompt; fast=%v, manual=%v", f.Plan.Prompt, m.Plan.Prompt)
	}
	if !reflect.DeepEqual(f.Actors, m.Actors) || !reflect.DeepEqual(f.Round.Order, m.Round.Order) ||
		fastRand.State() != manualRand.State() {
		t.Fatal("fast-forward changed the rules or consumed a different random sequence")
	}
}
