package game

import (
	"bytes"
	"testing"

	"github.com/wicanr2/kol-remake-cht/internal/battle"
)

func TestDisplayModelRetainsDamageAndRNGWithoutLocalizedText(t *testing.T) {
	r := newRand(1)
	s := &battle.State{Rand: r, Actors: []battle.Actor{{Name: "PLAYER", Head: 10, Chest: 10}}}
	g := &game{quest: &questBattle{state: s}}
	read := func() []byte {
		raw, err := g.displayModel()
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	before := read()
	s.Exec.Text = []string{"A hit"}
	s.Exec.Pending = [][]string{{"傷害"}}
	if !bytes.Equal(before, read()) || r.State() != 1 {
		t.Fatal("顯示內容污染規則摘要或消耗亂數")
	}
	s.Actors[0].Chest--
	if bytes.Equal(before, read()) {
		t.Fatal("傷勢沒有納入摘要")
	}
	before = read()
	r.Roll(10)
	if bytes.Equal(before, read()) {
		t.Fatal("亂數狀態沒有納入摘要")
	}
}

func TestDisplayModelObservesArenaSettlementAndSeparateRNG(t *testing.T) {
	g := &game{arenaFighter: 0, arenaBets: []int{0, 25, -10}, arena: &arenaDeps{rand: newRand(1), field: newRand(1)}}
	read := func() []byte {
		raw, err := g.displayModel()
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	before := read()
	if !bytes.Equal(before, read()) || g.arena.rand.State() != 1 || g.arena.field.State() != 1 {
		t.Fatal("診斷消耗亂數")
	}
	g.arenaBets[1]++
	if bytes.Equal(before, read()) {
		t.Fatal("結算賭注遺漏")
	}
	before = read()
	g.arena.rand.Roll(10)
	if bytes.Equal(before, read()) {
		t.Fatal("競技場亂數遺漏")
	}
	before = read()
	g.arena.field.Roll(10)
	if bytes.Equal(before, read()) {
		t.Fatal("場地亂數遺漏")
	}
}
