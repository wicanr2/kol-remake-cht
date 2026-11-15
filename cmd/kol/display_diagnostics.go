package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
)

// 僅供-log-input核對顯示操作。讀取既有狀態，不推進遊戲或亂數。
func (g *game) logDisplayModel() {
	raw, err := g.displayModel()
	if err != nil {
		fmt.Printf("display-model-error %s\n", err)
		return
	}
	fmt.Printf("display-model %x\n", sha256.Sum256(raw))
	if g.play != nil {
		var ranks, earned, gold []int
		var backpacks [][]string
		for _, member := range g.play.Party {
			rank, actual := -1, -1
			if member.Sheet != nil {
				rank, actual = member.Sheet.Rank, member.Sheet.EarnedRank()
			}
			ranks, earned, gold = append(ranks, rank), append(earned, actual), append(gold, member.Gold)
			var names []string
			for _, item := range member.Backpack {
				names = append(names, item.Name)
			}
			backpacks = append(backpacks, names)
		}
		values, _ := json.Marshal(map[string]any{"ranks": ranks, "earned": earned, "gold": gold, "backpacks": backpacks})
		fmt.Printf("display-party-values %s\n", values)
	}
}

func (g *game) displayModel() ([]byte, error) {
	model := map[string]any{}
	if g.play != nil {
		model["party"] = g.play.Party
		model["arena_bets"] = g.play.ArenaBets()
		model["pending_arena_fight"] = g.play.PendingFight()
		model["service"] = g.play.ServiceModel()
	}
	model["arena_fighter"] = g.arenaFighter
	model["settlement_bets"] = g.arenaBets
	if g.arena != nil {
		if g.arena.rand != nil {
			model["arena_rng"] = g.arena.rand.State()
		}
		if g.arena.field != nil {
			model["arena_field_rng"] = g.arena.field.State()
		}
	}
	if g.quest != nil && g.quest.state != nil {
		state := *g.quest.state
		state.Exec.Text, state.Exec.Pending = nil, nil
		state.Rand = nil
		model["battle"] = &state
		if r, ok := g.quest.state.Rand.(interface{ State() uint32 }); ok {
			model["battle_rng"] = r.State()
		}
	}
	if g.worldSession != nil {
		if r, ok := g.worldSession.Rand.(interface{ State() uint32 }); ok {
			model["world_rng"] = r.State()
		}
	}
	return json.Marshal(model)
}
