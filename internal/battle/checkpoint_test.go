package battle

import (
	"encoding/json"
	"testing"

	"github.com/wicanr2/kol-remake-cht/internal/rng"
)

func TestCheckpointKeepsEmptyShotAndRequiresRoundStart(t *testing.T) {
	s := planningState(Member{Name: "Scout"})
	s.Rand = rng.New(1)
	s.BeginPlanning(s.Rand)
	s.AdvanceToParty()
	s.BeginTurn()
	s.Plan.previousShots = map[int]plannedShot{0: {round: s.Round.Number - 1, target: -1, cell: Cell{6, 4}}}
	c, err := s.Checkpoint()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var decoded RoundCheckpoint
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	restored, err := decoded.Restore(nil, &MonsterReloadMemory{}, rng.NewState(decoded.Random))
	if err != nil {
		t.Fatal(err)
	}
	if restored.Plan.previousShots[0] != s.Plan.previousShots[0] ||
		restored.Rand.(*rng.LCG).State() != s.Rand.(*rng.LCG).State() {
		t.Fatal("reload lost a legal shot at an empty cell or changed the random stream")
	}
	restored.MoveSelection(-1)
	restored.Choose()
	if restored.Plan.Prompt != PromptCommand || restored.AtRoundStart() {
		t.Fatal("selecting rest should close the save point even before passing to the next member")
	}
}
