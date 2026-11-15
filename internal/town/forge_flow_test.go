package town

import (
	"reflect"
	"testing"
)

func forgeSessionForTest(t *testing.T) *Session {
	c := forgeCatalogForTest(t)
	m := forgeMemberForTest(c, ForgeCopper)
	return &Session{Mode: ModeInside, Inside: &Inn{Party: []Member{m}}, Party: []Member{m}, ForgeCatalog: c,
		door: &Door{}, InterfaceText: func(key string) string {
			switch key {
			case "remake.forge.crafter", "remake.forge.gold", "remake.forge.material", "remake.forge.fee", "remake.forge.reward":
				return "%v"
			}
			return key
		}}
}

func TestForgeFlowCancelLocaleCraftAndRepeatedConfirm(t *testing.T) {
	s := forgeSessionForTest(t)
	before := forgeMemberBytes(t, s.Party[0])
	s.StartTrain()
	s.Key("RET")
	s.Key("RET")
	if s.forge.stage != "confirm" {
		t.Fatal("missing confirm")
	}
	s.Key("R")
	s.SetLocale(&Translations{}, nil, nil)
	if s.Inside.Selected != 1 {
		t.Fatal("locale changed NO to YES")
	}
	s.Key("RET")
	if s.forge.stage != "recipe" || forgeMemberBytes(t, s.Party[0]) != before {
		t.Fatal("cancel mutated member")
	}
	s.Key("RET")
	s.Key("RET")
	if s.forge.stage != "result" || s.forge.problem != "done" || s.Party[0].Gold != 9600 || s.Party[0].Backpack[5].Name != "Copper Sword" {
		t.Fatalf("craft failed: %+v", s.forge)
	}
	after := forgeMemberBytes(t, s.Party[0])
	s.Key("RET")
	if s.forge.stage != "recipe" || forgeMemberBytes(t, s.Party[0]) != after {
		t.Fatal("result confirmation crafted again")
	}
}

func TestArenaMaterialFlowFullOtherRecipientAndForfeit(t *testing.T) {
	s := forgeSessionForTest(t)
	helper := Member{ID: "other", Name: "Other"}
	s.Party = append(s.Party, helper)
	r, err := s.ForgeCatalog.NewArenaMaterialReward(20, true)
	if err != nil {
		t.Fatal(err)
	}
	if !s.BeginArenaMaterial(r) {
		t.Fatal("reward page missing")
	}
	before := forgeMemberBytes(t, s.Party[0])
	s.Key("RET")
	if r.Status() != "pending" || s.material.problem != "backpack_full" || forgeMemberBytes(t, s.Party[0]) != before {
		t.Fatal("full pack lost or claimed reward")
	}
	s.Key("D")
	s.Key("RET")
	if r.Status() != "claimed" || len(s.Party[1].Backpack) != 1 || s.Party[1].Backpack[0].Name != "Black Ingot" {
		t.Fatal("other recipient did not receive ingot")
	}
	want := append([]Good(nil), s.Party[1].Backpack...)
	s.SetLocale(nil, nil, nil)
	s.Key("RET")
	if s.InArena() || !reflect.DeepEqual(want, s.Party[1].Backpack) {
		t.Fatal("repeat or failed return")
	}
	r, _ = s.ForgeCatalog.NewArenaMaterialReward(1, true)
	s.BeginArenaMaterial(r)
	s.serviceAnswer(IconUTurn)
	s.Key("R")
	s.SetLocale(nil, nil, nil)
	if s.Inside.Selected != 1 {
		t.Fatal("locale changed forfeit NO")
	}
	s.Key("RET")
	if r.Status() != "pending" || s.material.stage != "choose" {
		t.Fatal("cancel forfeit failed")
	}
	s.serviceAnswer(IconUTurn)
	s.serviceAnswer(IconYes)
	s.Key("RET")
	if r.Status() != "forfeited" || s.InArena() {
		t.Fatal("explicit forfeit failed")
	}
}
