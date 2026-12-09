package battle

import "fmt"

type CheckpointShot struct {
	Round, Target, Style, Guard int
	Cell                        Cell
	Weapon                      Weapon
}

type CheckpointReloadMemory struct {
	Slot    int
	Source  byte
	HadHead bool
	Unknown bool
}

// RoundCheckpoint preserves a battle at the first party command of a round.
// Runtime assets, presentation waits, assists, and random objects are restored separately.
type RoundCheckpoint struct {
	Battle                          State
	Random                          uint32
	AIRoll, AIStyle, AIGuard        int
	RangedPending, EquipmentPending bool
	QuestCalled                     bool
	Shots                           map[int]CheckpointShot
	ReloadMemory                    CheckpointReloadMemory
}

func (s *State) AtRoundStart() bool {
	if s == nil || s.Stage != StageField || s.Plan.Prompt != PromptCommand || s.Plan.EquipmentPanel ||
		s.Round.Number < 1 || s.Round.Replans != 1 || s.Round.choseCommand ||
		s.Round.Turn < 0 || s.Round.Turn >= len(s.Round.Order) {
		return false
	}
	for turn, index := range s.Round.Order[:s.Round.Turn+1] {
		if index < 0 || index >= len(s.Actors) {
			return false
		}
		if a := s.Actors[index]; a.Side == SideParty && !a.Down() {
			return turn == s.Round.Turn && index == s.Cursor
		}
	}
	return false
}

func (s *State) Checkpoint() (*RoundCheckpoint, error) {
	if !s.AtRoundStart() {
		return nil, fmt.Errorf("battle checkpoint requires the first command of a round")
	}
	random, ok := s.Rand.(interface{ State() uint32 })
	if !ok {
		return nil, fmt.Errorf("battle checkpoint random source cannot be restored")
	}
	out := &RoundCheckpoint{
		Battle: *s, Random: random.State(), AIRoll: s.aiRoll, AIStyle: s.aiStyle, AIGuard: s.aiGuard,
		RangedPending: s.rangedPending, EquipmentPending: s.equipmentPending, QuestCalled: s.questCalled,
		Shots:        make(map[int]CheckpointShot, len(s.Plan.previousShots)),
		ReloadMemory: CheckpointReloadMemory{Slot: -1},
	}
	out.Battle.Assistance = Assistance{}
	out.Battle.Rand, out.Battle.MonsterReloadMemory, out.Battle.SpoilItems = nil, nil, nil
	out.Battle.Exec = Execution{}
	for i, shot := range s.Plan.previousShots {
		out.Shots[i] = CheckpointShot{shot.round, shot.target, shot.style, shot.guard, shot.cell, shot.weapon}
	}
	if memory := s.MonsterReloadMemory; memory != nil {
		value, known := memory.value()
		out.ReloadMemory.Source, out.ReloadMemory.Unknown = byte(value), !known
		for i := range s.Actors {
			if memory.actor == &s.Actors[i] {
				out.ReloadMemory = CheckpointReloadMemory{i, memory.source, memory.hadHead, memory.unknown}
				break
			}
		}
	}
	return out, nil
}

func (c *RoundCheckpoint) Restore(items []SpoilItem, memory *MonsterReloadMemory, random Rand) (*State, error) {
	s := c.Battle
	if !s.AtRoundStart() || s.Site == nil || s.Field == nil || len(s.Field.Tiles) != FieldSide*FieldSide ||
		len(s.Actors) != MaxActors || len(s.Party) == 0 || len(s.Party) > PartySlots ||
		s.PickUp != nil || s.Area != nil || s.Verdict != VerdictContinue ||
		s.Plan.Selected < 0 || s.Plan.Selected >= len(s.Plan.Bar) ||
		c.ReloadMemory.Slot < -1 || c.ReloadMemory.Slot >= len(s.Actors) || memory == nil || random == nil {
		return nil, fmt.Errorf("invalid battle checkpoint")
	}
	var seen [MaxActors]bool
	for _, index := range s.Round.Order {
		if index < 0 || index >= len(seen) || seen[index] {
			return nil, fmt.Errorf("invalid battle checkpoint turn order")
		}
		seen[index] = true
	}
	for _, a := range s.Actors {
		switch a.Side {
		case SideEmpty:
			continue
		case SideParty:
			if a.Member < 0 || a.Member >= len(s.Party) {
				return nil, fmt.Errorf("invalid battle checkpoint party slot")
			}
		case SideMonster:
		default:
			return nil, fmt.Errorf("invalid battle checkpoint side")
		}
		if a.X < 0 || a.Y < 0 || a.X >= FieldSide || a.Y >= FieldSide || a.Facing < 0 || a.Facing > 7 {
			return nil, fmt.Errorf("invalid battle checkpoint actor position")
		}
	}
	s.Plan.previousShots = make(map[int]plannedShot, len(c.Shots))
	for i, shot := range c.Shots {
		if i < 0 || i >= PartySlots || shot.Target < -1 || shot.Target >= len(s.Actors) {
			return nil, fmt.Errorf("invalid battle checkpoint shot")
		}
		s.Plan.previousShots[i] = plannedShot{shot.Round, shot.Cell, shot.Target, shot.Weapon, shot.Style, shot.Guard}
	}
	s.Rand, s.Round.inspectionRand = random, random
	s.Round.inspectionPosition = s.Round.Turn + 1
	s.aiRoll, s.aiStyle, s.aiGuard = c.AIRoll, c.AIStyle, c.AIGuard
	s.rangedPending, s.equipmentPending, s.questCalled = c.RangedPending, c.EquipmentPending, c.QuestCalled
	s.Exec = Execution{}
	s.RefreshView()
	s.SpoilItems = items
	s.MonsterReloadMemory = memory
	*memory = MonsterReloadMemory{source: c.ReloadMemory.Source, hadHead: c.ReloadMemory.HadHead, unknown: c.ReloadMemory.Unknown}
	if slot := c.ReloadMemory.Slot; slot >= 0 {
		memory.actor = &s.Actors[slot]
	}
	return &s, nil
}
