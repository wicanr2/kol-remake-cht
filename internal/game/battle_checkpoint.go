package game

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/wicanr2/kol-remake-cht/internal/battle"
	"github.com/wicanr2/kol-remake-cht/internal/rng"
	"github.com/wicanr2/kol-remake-cht/internal/save"
	"github.com/wicanr2/kol-remake-cht/internal/ui"
	"github.com/wicanr2/kol-remake-cht/internal/world"
)

const roundSaveSuffix = ".battle.json"
const roundSaveSchema = "kol-round-save-v1"

type roundSave struct {
	Schema       string                  `json:"schema"`
	Base         string                  `json:"base_sha256"`
	Campaign     json.RawMessage         `json:"campaign"`
	Battle       *battle.RoundCheckpoint `json:"battle"`
	Travel       world.BattleTravel      `json:"travel"`
	Source       string                  `json:"source"`
	WorldRandom  *uint32                 `json:"world_random"`
	ArenaRandom  *uint32                 `json:"arena_random"`
	ArenaTerrain *uint32                 `json:"arena_terrain_random"`
	Fighter      int                     `json:"fighter"`
	Level        int                     `json:"level"`
	Bets         []int                   `json:"bets"`
	RosterTail   [2]int                  `json:"roster_tail"`
	campaign     *save.Save
}

func saveFingerprint(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func readRoundSave(path string) (*roundSave, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var saved roundSave
	if err := json.Unmarshal(raw, &saved); err != nil {
		return nil, err
	}
	if saved.Schema != roundSaveSchema || saved.Battle == nil ||
		saved.WorldRandom == nil || saved.ArenaRandom == nil || saved.ArenaTerrain == nil {
		return nil, fmt.Errorf("invalid round save")
	}
	saved.campaign, err = save.Decode(saved.Campaign)
	if err != nil {
		return nil, err
	}
	c := saved.campaign
	if c.Schema != save.CompleteSchema || c.Location.Kind != save.LocationWorld ||
		c.World.X < 0 || c.World.X >= world.GridSide || c.World.Y < 0 || c.World.Y >= world.GridSide ||
		c.World.SubX < 0 || c.World.SubX >= world.SubCells || c.World.SubY < 0 || c.World.SubY >= world.SubCells {
		return nil, fmt.Errorf("invalid round save location")
	}
	if err := saved.Travel.Validate(); err != nil {
		return nil, err
	}
	switch saved.Source {
	case "quest", "ambush":
		if saved.Fighter != -1 || saved.Battle.Battle.RankFight || saved.Battle.Random != *saved.WorldRandom {
			return nil, fmt.Errorf("invalid wilderness battle checkpoint")
		}
	case "arena":
		if saved.Fighter < 0 || saved.Fighter >= len(c.Characters.Party) || saved.Level < 1 ||
			len(saved.Bets) > len(c.Characters.Party) || !saved.Battle.Battle.RankFight ||
			saved.Battle.Random != *saved.ArenaRandom {
			return nil, fmt.Errorf("invalid arena battle checkpoint")
		}
	default:
		return nil, fmt.Errorf("invalid round save battle source")
	}
	if len(c.Characters.Party) != len(saved.Battle.Battle.Party) {
		return nil, fmt.Errorf("round save party does not match")
	}
	for i, slot := range c.Characters.Party {
		if c.Characters.Characters[slot].Name != saved.Battle.Battle.Party[i].Name {
			return nil, fmt.Errorf("round save party member does not match")
		}
	}
	if _, err := saved.Battle.Restore(nil, &battle.MonsterReloadMemory{}, rng.NewState(saved.Battle.Random)); err != nil {
		return nil, err
	}
	return &saved, nil
}

func startupRoundSave(writePath, readPath string, explicit bool) (string, *roundSave, error) {
	path := writePath + roundSaveSuffix
	if explicit {
		if !strings.HasSuffix(readPath, roundSaveSuffix) {
			return readPath, nil, nil
		}
		path = readPath
	}
	saved, err := readRoundSave(path)
	if errors.Is(err, os.ErrNotExist) && !explicit {
		return readPath, nil, nil
	}
	if err != nil {
		return readPath, nil, err
	}
	if !explicit {
		base, err := saveFingerprint(writePath)
		if err != nil || base != saved.Base {
			return readPath, nil, err
		}
	}
	return path, saved, nil
}

func (g *game) writeRoundSave() error {
	s := g.quest.state
	b, err := s.Checkpoint()
	if err != nil {
		return err
	}
	source := "arena"
	switch {
	case g.quest.worldQuest == s:
		source = "quest"
	case g.quest.worldAmbush == s:
		source = "ambush"
	case g.arenaFighter < 0:
		return fmt.Errorf("unknown battle checkpoint source")
	}
	campaign, err := g.roundCampaign()
	if err != nil {
		return err
	}
	rawCampaign, err := json.Marshal(campaign)
	if err != nil {
		return err
	}
	base, err := saveFingerprint(g.roundBase)
	if err != nil {
		return err
	}
	worldRNG, ok := g.worldSession.Rand.(*lcg)
	if !ok {
		return fmt.Errorf("unsupported world checkpoint random source")
	}
	worldRandom, arenaRandom, arenaTerrain := worldRNG.State(), g.arena.rand.State(), g.arena.field.State()
	saved := roundSave{
		Schema: roundSaveSchema, Base: base, Campaign: rawCampaign, Battle: b,
		Travel: g.worldSession.BattleTravel(), Source: source,
		WorldRandom: &worldRandom, ArenaRandom: &arenaRandom, ArenaTerrain: &arenaTerrain,
		Fighter: g.arenaFighter, Level: g.arenaFightLevel, Bets: g.arenaBets,
		RosterTail: g.play.RosterListTail,
	}
	raw, err := json.Marshal(saved)
	if err != nil {
		return err
	}
	return save.WriteCheckpoint(g.roundBase+roundSaveSuffix, append(raw, '\n'))
}

func (g *game) restoreRoundSave(saved *roundSave, tiles *ui.BattleTiles) error {
	if g.play == nil || g.worldSession == nil || g.arena == nil || g.quest == nil {
		return fmt.Errorf("battle checkpoint resources unavailable")
	}
	if err := g.worldSession.RestoreBattleTravel(saved.Travel); err != nil {
		return err
	}
	random := rng.NewState(saved.Battle.Random)
	b, err := saved.Battle.Restore(g.arena.spoils, g.monsterReloadMemory, random)
	if err != nil {
		return err
	}
	// Quest completion updates the campaign roster through this shared slice.
	for i := range b.Party {
		b.Party[i].Quests = g.play.Party[i].Quests
	}
	g.worldSession.Rand = rng.NewState(*saved.WorldRandom)
	g.arena.rand, g.arena.field = rng.NewState(*saved.ArenaRandom), rng.NewState(*saved.ArenaTerrain)
	g.play.RosterListTail = saved.RosterTail
	g.quest.state, g.quest.tiles = b, tiles
	g.quest.bank, g.quest.trans, g.quest.english = g.arena.bank, g.arena.trans, g.arena.english
	switch saved.Source {
	case "quest":
		g.quest.worldQuest, g.worldSession.Rand = b, b.Rand
	case "ambush":
		g.quest.worldAmbush, g.worldSession.Rand = b, b.Rand
	case "arena":
		g.arena.rand = random
		g.arenaFighter, g.arenaFightLevel, g.arenaBets = saved.Fighter, saved.Level, saved.Bets
	}
	return nil
}

func (g *game) requestRoundSave() {
	if len(g.notice) != 0 {
		return
	}
	kind := "round-start"
	if g.roundCampaign != nil && g.worldSession != nil && g.arena != nil &&
		g.quest != nil && g.quest.state.AtRoundStart() {
		if err := g.writeRoundSave(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			kind = "round-error"
		} else {
			kind = "round-saved"
		}
	}
	g.toolbar.quick = false
	g.notice = g.saveNotice(kind)
}
