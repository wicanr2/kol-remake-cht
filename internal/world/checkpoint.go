package world

import "fmt"

type BattleTravelWait struct {
	Step   *uint16
	DY     int
	Cost   int
	NewDay bool
}

// BattleTravel preserves the outdoor state suspended behind an active battle.
type BattleTravel struct {
	Mode                 Mode
	Cursor               int
	Direction, Excluded  int
	Step, Terrain, Group int
	Icons                []int
	Vacated              []bool
	Arrival              *uint16
	ArrivalDY            int
	TimePart             *BattleTravelWait
}

func (s *Session) BattleTravel() BattleTravel {
	b := BattleTravel{
		Mode: s.Mode, Cursor: s.Cursor, Direction: s.Direction, Excluded: s.Excluded,
		Step: s.Screen.Travel.Step, Terrain: s.Screen.TerrainCode, Group: s.Screen.Group,
		Icons: s.Screen.Icons, Vacated: s.Screen.Vacated,
		Arrival: s.pendingArrivalIndex, ArrivalDY: s.pendingArrivalDY,
	}
	if p := s.pendingTimePart; p != nil {
		b.TimePart = &BattleTravelWait{p.stepIndex, p.dy, p.cost, p.newDay}
	}
	return b
}

func (b BattleTravel) Validate() error {
	if b.Mode != ModeMap && b.Mode != ModeArena || b.Cursor < 0 || b.Cursor >= max(1, len(b.Icons)) ||
		len(b.Icons) > 3 || len(b.Icons) != len(b.Vacated) || b.Step != 1 && b.Step != 10 ||
		b.Direction < NoDirection || b.Direction > 7 || b.Excluded < NoDirection || b.Excluded > 7 ||
		b.Group < 0 || b.Group > CampWeather || b.Terrain < -1 ||
		b.ArrivalDY < -1 || b.ArrivalDY > 1 || b.Arrival != nil && b.TimePart != nil {
		return fmt.Errorf("invalid battle travel checkpoint")
	}
	for _, id := range b.Icons {
		switch id - 3 {
		case IconDoor, IconUTurn, IconRoad, IconSignpost:
		default:
			return fmt.Errorf("invalid battle travel icon")
		}
	}
	if w := b.TimePart; w != nil {
		if w.DY < -1 || w.DY > 1 || w.Cost < 0 || w.Cost > 4200 {
			return fmt.Errorf("invalid battle travel cost")
		}
	}
	return nil
}

func (s *Session) RestoreBattleTravel(b BattleTravel) error {
	if err := b.Validate(); err != nil {
		return err
	}
	var wait *timePartUpdate
	if w := b.TimePart; w != nil {
		wait = &timePartUpdate{w.Step, w.DY, w.Cost, w.NewDay}
	}
	s.Mode, s.Cursor, s.Direction, s.Excluded = b.Mode, b.Cursor, b.Direction, b.Excluded
	s.Screen.Travel.Step = b.Step
	s.Screen.TerrainCode, s.Screen.Group = b.Terrain, b.Group
	s.Screen.Icons, s.Screen.Vacated, s.Screen.Selected = b.Icons, b.Vacated, b.Cursor
	s.pendingArrivalIndex, s.pendingArrivalDY, s.pendingTimePart = b.Arrival, b.ArrivalDY, wait
	s.Town = nil
	return nil
}
