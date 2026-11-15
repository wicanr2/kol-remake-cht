package town

import (
	"errors"
	"reflect"
	"testing"
)

func TestArenaMaterialBoundariesAndNoLossReward(t *testing.T) {
	c := forgeCatalogForTest(t)
	for _, tc := range []struct {
		level int
		want  ForgeMaterial
	}{
		{1, ForgeCopper}, {9, ForgeCopper}, {10, ForgeMagic}, {19, ForgeMagic}, {20, ForgeBlack}, {9999, ForgeBlack},
	} {
		r, err := c.NewArenaMaterialReward(tc.level, true)
		if err != nil {
			t.Fatal(err)
		}
		id, g := r.Material()
		if id != tc.want || !validForgeGood(g) || r.Status() != "pending" {
			t.Fatalf("level %d produced %s", tc.level, id)
		}
	}
	if r, err := c.NewArenaMaterialReward(20, false); r != nil || err != nil {
		t.Fatal("loss generated material")
	}
	if _, err := c.NewArenaMaterialReward(0, true); !errors.Is(err, ErrForgeData) {
		t.Fatal("invalid fight level accepted")
	}
}

func TestArenaMaterialFullRecipientThenOneClaim(t *testing.T) {
	c := forgeCatalogForTest(t)
	party := []Member{forgeMemberForTest(c, ForgeCopper), forgeMemberForTest(c, ForgeCopper)}
	party[1].Backpack = party[1].Backpack[:5]
	r, _ := c.NewArenaMaterialReward(20, true)
	firstBefore := forgeMemberBytes(t, party[0])
	if err := r.Claim(party, 0); !errors.Is(err, ErrForgeBackpack) || r.Status() != "pending" || forgeMemberBytes(t, party[0]) != firstBefore {
		t.Fatal("full recipient lost reward or changed data")
	}
	if err := r.Claim(party, -1); !errors.Is(err, ErrForgeRecipient) || r.Status() != "pending" {
		t.Fatal("invalid recipient changed pending reward")
	}
	if err := r.Claim(party, 1); err != nil {
		t.Fatal(err)
	}
	_, material := r.Material()
	if party[1].Backpack[5] != material || r.Status() != "claimed" || len(party[1].Carried) != 17 {
		t.Fatal("claim did not preserve full material")
	}
	before := []string{forgeMemberBytes(t, party[0]), forgeMemberBytes(t, party[1])}
	if err := r.Claim(party, 1); !errors.Is(err, ErrForgeSettled) {
		t.Fatal("duplicate claim accepted")
	}
	if !reflect.DeepEqual(before, []string{forgeMemberBytes(t, party[0]), forgeMemberBytes(t, party[1])}) {
		t.Fatal("duplicate claim modified party")
	}
	if err := r.Forfeit(); !errors.Is(err, ErrForgeSettled) {
		t.Fatal("claimed reward was forfeited")
	}
}

func TestArenaMaterialExplicitForfeitPreventsClaim(t *testing.T) {
	c := forgeCatalogForTest(t)
	r, _ := c.NewArenaMaterialReward(10, true)
	party := []Member{forgeMemberForTest(c, ForgeCopper)}
	before := forgeMemberBytes(t, party[0])
	if err := r.Forfeit(); err != nil || r.Status() != "forfeited" {
		t.Fatal("forfeit failed")
	}
	if err := r.Claim(party, 0); !errors.Is(err, ErrForgeSettled) || before != forgeMemberBytes(t, party[0]) {
		t.Fatal("forfeited reward returned")
	}
}
