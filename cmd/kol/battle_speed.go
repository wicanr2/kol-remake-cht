package main

import (
	"fmt"
	"os"

	"github.com/wicanr2/kol-remake-cht/internal/battle"
)

// Leave time to see routine movement and take over before the next action.
const fastBattleInterval = 6

func (g *game) advanceFastBattle() {
	s := g.fastBattle
	if s == nil {
		return
	}
	if !g.toolbar.prefs.FastBattle || g.quest == nil || g.quest.state != s {
		g.stopFastBattle("unavailable")
		return
	}
	if reason := fastBattleBlocker(s); reason != "" {
		g.stopFastBattle(reason)
		return
	}
	g.fastBattleTicks++
	if g.fastBattleTicks >= fastBattleInterval {
		g.fastBattleTicks = 0
		g.battleStep()
	}
}

func (g *game) stopFastBattle(reason string) {
	if g.fastBattle == nil {
		return
	}
	if g.logInput {
		fmt.Fprintf(os.Stderr, "fast-battle stop reason=%s round=%d\n", reason, g.fastBattle.Round.Number)
	}
	g.fastBattle = nil
}

func fastBattleBlocker(s *battle.State) string {
	if s.Stage != battle.StageField || s.Plan.Prompt != battle.PromptExecuting || s.Field == nil ||
		s.PickUp != nil || s.Area != nil || s.EnemyCount() == 0 || s.PartyDown() {
		return "player-required"
	}
	// Measure contact from the living party's field of view. The action
	// camera can temporarily follow an enemy beyond their view.
	for _, a := range s.Actors {
		if a.Side == battle.SideParty && !a.Down() && enemyInView(s, a) {
			return "enemy-visible"
		}
	}
	return ""
}

func enemyInView(s *battle.State, viewer battle.Actor) bool {
	sight := s.Field.Visible(viewer.X, viewer.Y, viewer.Flag1E != 0)
	for _, enemy := range s.Actors {
		if enemy.Side != battle.SideMonster || enemy.Down() {
			continue
		}
		row := enemy.X - viewer.X + battle.ViewCentre.Row
		col := enemy.Y - viewer.Y + battle.ViewCentre.Col
		if row >= 0 && row < battle.ViewRows && col >= 0 && col < battle.ViewCols &&
			(sight[row][col] || (row == battle.ViewCentre.Row && col == battle.ViewCentre.Col)) {
			return true
		}
	}
	return false
}

func fastBattleRoutine(result battle.ActResult) bool {
	if result.Outcome != nil || result.Cast != nil || result.Exhausted != 0 ||
		result.HitPending || result.DamageOnly || result.KnockOnly || len(result.Records) != 0 {
		return false
	}
	return result.Message == battle.MovedRecord || result.Message == battle.RestingRecord
}
