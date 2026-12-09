package town

import (
	"errors"
	"fmt"
)

// ServicePage只保存呈現，不進角色或存檔。清單選擇仍走同一個Session。
type ServicePage struct {
	Title   string   `json:"title"`
	Lines   []string `json:"lines,omitempty"`
	Preview *Good    `json:"preview,omitempty"`
}

// ServiceLayout 供打造與領料頁繪圖及清單命中共用。座標以 320×200 畫布計。
var ServiceLayout = struct {
	Panel     Box
	TitleY    int
	ListWidth int
	Preview   Rect
}{
	Panel:  Box{X: 12, Y: 60, Width: 296, Height: 108, TextX: 20, TextY: 78, LineStep: 10},
	TitleY: 64, ListWidth: 224, Preview: Rect{258, 100, 297, 139},
}

type forgeFlow struct {
	stage                        string
	cursor, member, recipe, slot int
	problem                      string
}

type materialFlow struct {
	reward  *ArenaMaterialReward
	stage   string
	cursor  int
	problem string
}

func (s *Session) Servicing() bool { return s.forge != nil || s.material != nil }
func (s *Session) serviceWord(key string, args ...any) string {
	text := s.interfaceText("remake.forge." + key)
	if len(args) > 0 {
		return fmt.Sprintf(text, args...)
	}
	return text
}
func (s *Session) serviceName(name string) string {
	if s.DisplayName != nil {
		return s.DisplayName(name)
	}
	return name
}
func (s *Session) serviceList(rows []string, selected int) {
	s.Inside.List = nil
	if len(rows) > 0 {
		s.Inside.List = &InnList{Rows: rows, Selected: selected}
	}
}

func (s *Session) serviceIcons(ids []int) {
	same := len(ids) == len(s.Inside.Icons)
	for i, id := range ids {
		if i >= len(s.Inside.Icons) || IconSprite(id) != s.Inside.Icons[i] {
			same = false
			break
		}
	}
	selected := s.Inside.Selected
	s.setInsideIcons(ids)
	if same && selected >= 0 && selected < len(ids) {
		s.Inside.Selected = selected
	}
}

func (s *Session) startForge() {
	if s.ForgeCatalog == nil || len(s.Party) == 0 {
		return
	}
	s.forge = &forgeFlow{stage: "member", member: -1, slot: -1}
	s.refreshService()
}

// BeginArenaMaterial只能由戰後完整回寫之後開啟；不再升階、下注或建立新獎勵。
func (s *Session) BeginArenaMaterial(reward *ArenaMaterialReward) bool {
	if reward == nil || reward.Status() != "pending" || s.material != nil {
		return false
	}
	s.material = &materialFlow{reward: reward, stage: "choose"}
	s.Mode = ModeInside
	s.Inside = &Inn{Party: s.Party, Wild: true}
	s.Inside.Portrait.Archive, s.Inside.Portrait.Index = ArenaPortraitArchive, ArenaPortraitTester
	s.refreshService()
	return true
}

func (s *Session) refreshService() {
	if !s.Servicing() || s.Inside == nil || s.ShowingSheet() {
		return
	}
	s.Inside.Detail = nil
	s.Inside.Dialog = nil
	s.Inside.DialogZh = nil
	s.Inside.Preview = nil
	s.Inside.Service = &ServicePage{}
	page := s.Inside.Service
	page.Title = s.serviceWord("title")
	if f := s.forge; f != nil {
		switch f.stage {
		case "member":
			page.Lines = []string{s.serviceWord("choose_crafter")}
			rows := make([]string, len(s.Party))
			for i, m := range s.Party {
				rows[i] = s.serviceWord("crafter_balance", m.Name, m.Gold)
			}
			s.serviceList(rows, f.cursor)
			s.serviceIcons([]int{IconYes, IconUTurn})
		case "recipe":
			page.Lines = []string{s.serviceWord("crafter", s.Party[f.member].Name), s.serviceWord("gold", s.Party[f.member].Gold)}
			rows := []string{}
			for _, r := range s.ForgeCatalog.Recipes() {
				rows = append(rows, fmt.Sprintf("%s  %d", s.serviceName(r.Result.Name), r.Fee))
			}
			s.serviceList(rows, f.cursor)
			r := s.ForgeCatalog.Recipes()[f.cursor]
			page.Preview = &r.Result
			s.serviceIcons([]int{IconYes, IconUTurn})
		case "confirm", "result":
			r := s.ForgeCatalog.Recipes()[f.recipe]
			material, _ := s.ForgeCatalog.Material(r.Material)
			page.Preview = &r.Result
			page.Lines = []string{s.serviceWord("crafter", s.Party[f.member].Name), s.serviceName(r.Result.Name), s.serviceWord("material", s.serviceName(material.Name)), s.serviceWord("fee", r.Fee), s.serviceWord("gold", s.Party[f.member].Gold)}
			stat := "protection_stats"
			if r.Result.Damage {
				stat = "damage_stats"
			}
			dice := fmt.Sprintf("%dd%d%+d", r.Result.Dice.Count, r.Result.Dice.Sides, r.Result.Dice.Bonus)
			page.Lines = append(page.Lines, s.serviceWord(stat, dice, r.Result.Encumbrance))
			if f.stage == "result" {
				page.Lines = []string{s.serviceWord(f.problem), s.serviceName(r.Result.Name)}
			}
			s.serviceList(nil, 0)
			if f.stage == "result" {
				s.serviceIcons([]int{IconSpacebar})
			} else {
				s.serviceIcons([]int{IconYes, IconNo})
			}
		}
		return
	}
	m := s.material
	_, good := m.reward.Material()
	page.Title = s.serviceWord("reward_title")
	page.Preview = &good
	page.Lines = []string{s.serviceWord("reward", s.serviceName(good.Name)), s.serviceWord("choose_recipient")}
	if m.problem != "" {
		page.Lines = append(page.Lines, s.serviceWord(m.problem))
	}
	if m.stage == "forfeit" {
		page.Lines = []string{s.serviceWord("forfeit_question")}
		s.serviceList(nil, 0)
		s.serviceIcons([]int{IconYes, IconNo})
		return
	}
	if m.stage == "done" {
		page.Lines = []string{s.serviceWord(m.problem)}
		s.serviceList(nil, 0)
		s.serviceIcons([]int{IconSpacebar})
		return
	}
	rows := make([]string, len(s.Party))
	for i, member := range s.Party {
		rows[i] = member.Name
	}
	s.serviceList(rows, m.cursor)
	s.serviceIcons([]int{IconYes, IconMirror, IconUTurn})
}

func (s *Session) MoveService(delta int) {
	if s.Inside == nil || s.Inside.List == nil {
		return
	}
	n := len(s.Inside.List.Rows)
	if n == 0 {
		return
	}
	index := ((s.Inside.List.Selected+delta)%n + n) % n
	if s.forge != nil {
		s.forge.cursor = index
	} else if s.material != nil {
		s.material.cursor = index
		s.material.problem = ""
	}
	s.refreshService()
}

// ServiceModel只供既有顯示診斷記錄語言無關的暫態，不是保存格式。
func (s *Session) ServiceModel() any {
	if f := s.forge; f != nil {
		return map[string]any{"kind": "forge", "stage": f.stage, "cursor": f.cursor, "member": f.member, "recipe": f.recipe, "slot": f.slot}
	}
	if m := s.material; m != nil {
		return map[string]any{"kind": "arena_material", "stage": m.stage, "cursor": m.cursor, "status": m.reward.Status()}
	}
	return nil
}

func (s *Session) serviceAnswer(id int) {
	if s.Inside != nil && s.Inside.List != nil {
		i := s.Inside.List.Selected
		if i >= 0 && i < len(s.Inside.List.Rows) {
			if s.forge != nil {
				s.forge.cursor = i
			}
			if s.material != nil {
				s.material.cursor = i
			}
		}
	}
	if f := s.forge; f != nil {
		switch f.stage {
		case "member":
			if id == IconUTurn {
				s.endForge()
				return
			}
			if id != IconYes {
				return
			}
			f.member, f.cursor, f.stage = f.cursor, 0, "recipe"
		case "recipe":
			if id == IconUTurn {
				f.stage, f.cursor = "member", f.member
				break
			}
			if id != IconYes {
				return
			}
			f.recipe, f.stage, f.slot = f.cursor, "confirm", -1
			r := s.ForgeCatalog.Recipes()[f.recipe]
			for i, g := range s.Party[f.member].Backpack {
				if material, ok := s.ForgeCatalog.MaterialID(g); ok && material == r.Material {
					f.slot = i
					break
				}
			}
		case "confirm":
			if id == IconNo || id == IconUTurn {
				f.stage, f.cursor = "recipe", f.recipe
				break
			}
			if id != IconYes {
				return
			}
			f.problem = "done"
			var err error
			if f.slot < 0 {
				err = ErrForgeMaterial
			} else {
				_, err = s.ForgeCatalog.Craft(&s.Party[f.member], f.slot, s.ForgeCatalog.Recipes()[f.recipe].ID)
			}
			if err != nil {
				f.problem = forgeProblem(err)
			} else {
				s.syncParty()
			}
			f.stage = "result"
		case "result":
			if id != IconSpacebar {
				return
			}
			f.stage, f.cursor = "recipe", f.recipe
		}
		s.refreshService()
		return
	}
	m := s.material
	if m == nil {
		return
	}
	switch m.stage {
	case "choose":
		if id == IconUTurn {
			m.stage = "forfeit"
			break
		}
		if id == IconMirror {
			s.OpenSheetOutside(m.cursor, true)
			return
		}
		if id != IconYes {
			return
		}
		if err := m.reward.Claim(s.Party, m.cursor); err != nil {
			m.problem = forgeProblem(err)
		} else {
			s.syncParty()
			m.stage, m.problem = "done", "claimed"
		}
	case "forfeit":
		if id == IconNo || id == IconUTurn {
			m.stage = "choose"
			break
		}
		if id != IconYes {
			return
		}
		if err := m.reward.Forfeit(); err != nil {
			return
		}
		m.stage, m.problem = "done", "forfeited"
	case "done":
		if id != IconSpacebar {
			return
		}
		s.material = nil
		s.Inside = nil
		s.Mode = ModeMap
		return
	}
	s.refreshService()
}

func (s *Session) endForge() {
	s.forge = nil
	if s.Inside != nil {
		s.Inside.Service = nil
		s.Inside.Preview = nil
	}
	s.endShop()
}

func forgeProblem(err error) string {
	switch {
	case errors.Is(err, ErrForgeFunds):
		return "insufficient_gold"
	case errors.Is(err, ErrForgeMaterial):
		return "missing_material"
	case errors.Is(err, ErrForgeBackpack):
		return "backpack_full"
	default:
		return "invalid_data"
	}
}

func (s *Session) serviceKey(token string) bool {
	switch token {
	case "U":
		s.MoveService(-1)
	case "D":
		s.MoveService(1)
	case "RET":
		s.Accept()
	case "SPACE":
		if len(s.Inside.Icons) == 1 {
			s.serviceAnswer(IconSpacebar)
		}
	case "ESC":
		s.serviceAnswer(IconUTurn)
	case "<", "L":
		s.MoveCursor(-1)
	case ">", "R":
		s.MoveCursor(1)
	case "1", "2", "3", "4", "5", "6":
		if s.Inside.List != nil {
			i := int(token[0] - '1')
			if i < len(s.Inside.List.Rows) {
				s.MoveService(i - s.Inside.List.Selected)
			}
		}
	default:
		return true
	}
	return true
}
