package town

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/wicanr2/kol-remake-cht/internal/i18n"
)

func forgeCatalogForTest(t *testing.T) *ForgeCatalog {
	t.Helper()
	b, err := LoadBuildings("../../assets/original-derived-data/town-buildings.json")
	if err != nil {
		t.Fatal(err)
	}
	c, err := NewForgeCatalog(b)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func forgeMemberForTest(c *ForgeCatalog, material ForgeMaterial) Member {
	g, _ := c.Material(material)
	return Member{ID: "forge-test", Name: "Crafter", Gold: 10000, Speaker: true,
		Backpack: []Good{c.recipes[0].Result, c.recipes[0].Result, c.recipes[0].Result,
			c.recipes[0].Result, c.recipes[0].Result, g}}
}

func forgeMemberBytes(t *testing.T, m Member) string {
	t.Helper()
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestForgePreviewLocalizesCurrencyAndStats(t *testing.T) {
	words := i18n.English()
	if err := words.LoadInterface("../../docs/i18n/interface.tsv"); err != nil {
		t.Fatal(err)
	}
	const name = "WWWWWWWWWWWWWWWW"
	s := &Session{
		Inside:        &Inn{},
		Party:         []Member{{Name: name, Gold: forgeMaxGold}},
		ForgeCatalog:  forgeCatalogForTest(t),
		InterfaceText: words.T,
	}
	for _, tc := range []struct {
		lang, balance, weapon, armour string
	}{
		{"en", name + "  GC:16777215", "DMG: 1d8+1  ENC:35", "PRT: 2d6+7  ENC:135"},
		{"zh-Hant", name + "  金冠：16777215", "傷害：1d8+1  負重：35", "防護：2d6+7  負重：135"},
	} {
		words.Language = tc.lang
		s.startForge()
		if got := s.Inside.List.Rows[0]; got != tc.balance {
			t.Fatalf("%s 打造者餘額 %q，預期 %q", tc.lang, got, tc.balance)
		}
		s.forge.member, s.forge.stage = 0, "confirm"
		for index, want := range map[int]string{0: tc.weapon, 5: tc.armour} {
			s.forge.recipe = index
			s.refreshService()
			lines := s.Inside.Service.Lines
			if got := lines[len(lines)-1]; got != want {
				t.Fatalf("%s 配方 %d 顯示 %q，預期 %q", tc.lang, index, got, want)
			}
		}
	}
}

func TestForgeSixRecipesReplaceMaterialAndSyncRecords(t *testing.T) {
	c := forgeCatalogForTest(t)
	if len(c.Recipes()) != 6 {
		t.Fatal("six approved recipes required")
	}
	for _, r := range c.Recipes() {
		t.Run(r.ID, func(t *testing.T) {
			m := forgeMemberForTest(c, r.Material)
			m.Gold = r.Fee + 123
			before := append([]Good(nil), m.Backpack[:5]...)
			result, err := c.Craft(&m, 5, r.ID)
			if err != nil {
				t.Fatal(err)
			}
			if m.Gold != 123 || len(m.Backpack) != 6 || m.Backpack[5] != r.Result || result != r.Result ||
				!reflect.DeepEqual(before, m.Backpack[:5]) || hex.EncodeToString(m.Carried[6]) != result.Record {
				t.Fatalf("transaction mismatch: %+v", m)
			}
			if !validForgeGood(result) || result.Condition != 255 {
				t.Fatal("result record and typed values differ")
			}
			beforeAgain := forgeMemberBytes(t, m)
			if _, err := c.Craft(&m, 5, r.ID); !errors.Is(err, ErrForgeMaterial) || forgeMemberBytes(t, m) != beforeAgain {
				t.Fatal("a crafted item was consumed again")
			}
		})
	}
	got := c.Recipes()
	got[0].Fee, got[0].Result.Name = -100, "Changed"
	if c.Recipes()[0].Fee != 400 || c.Recipes()[0].Result.Name != "Copper Sword" {
		t.Fatal("preview mutated the recipe catalog")
	}
}

func TestForgeRejectionsDoNotMutateParty(t *testing.T) {
	cases := []struct {
		name   string
		change func(*ForgeCatalog, *Member, *int, *string)
		want   error
	}{
		{"funds", func(_ *ForgeCatalog, m *Member, _ *int, _ *string) { m.Gold = 399 }, ErrForgeFunds},
		{"negative-gold", func(_ *ForgeCatalog, m *Member, _ *int, _ *string) { m.Gold = -1 }, ErrForgeData},
		{"overflow-gold", func(_ *ForgeCatalog, m *Member, _ *int, _ *string) { m.Gold = forgeMaxGold + 1 }, ErrForgeData},
		{"slot-before", func(_ *ForgeCatalog, _ *Member, slot *int, _ *string) { *slot = -1 }, ErrForgeData},
		{"slot-after", func(_ *ForgeCatalog, _ *Member, slot *int, _ *string) { *slot = 6 }, ErrForgeData},
		{"extra-slot", func(_ *ForgeCatalog, m *Member, _ *int, _ *string) { m.Backpack = append(m.Backpack, Good{}) }, ErrForgeData},
		{"recipe", func(_ *ForgeCatalog, _ *Member, _ *int, id *string) { *id = "unknown" }, ErrForgeRecipe},
		{"wrong-material", func(c *ForgeCatalog, m *Member, _ *int, _ *string) { m.Backpack[5], _ = c.Material(ForgeBlack) }, ErrForgeMaterial},
		{"typed-tamper", func(_ *ForgeCatalog, m *Member, _ *int, _ *string) { m.Backpack[5].Dice.Bonus++ }, ErrForgeMaterial},
		{"broken-other-record", func(_ *ForgeCatalog, m *Member, _ *int, _ *string) { m.Backpack[0].Record = "invalid" }, ErrForgeData},
		{"negative-fee", func(c *ForgeCatalog, _ *Member, _ *int, _ *string) { c.recipes[0].Fee = -10 }, ErrForgeData},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := forgeCatalogForTest(t)
			m := forgeMemberForTest(c, ForgeCopper)
			slot, id := 5, "copper_sword"
			tc.change(c, &m, &slot, &id)
			before := forgeMemberBytes(t, m)
			if _, err := c.Craft(&m, slot, id); !errors.Is(err, tc.want) || before != forgeMemberBytes(t, m) {
				t.Fatalf("error %v, expected %v; data changed=%t", err, tc.want, before != forgeMemberBytes(t, m))
			}
		})
	}
}

func TestForgeMaterialIdentityAndSourceGuards(t *testing.T) {
	c := forgeCatalogForTest(t)
	g, _ := c.Material(ForgeBlack)
	raw, _ := hex.DecodeString(g.Record)
	// 保留加值，把價格改成1；狀況與名稱填充位也可改，不改物品身分。
	raw[8], raw[9], raw[11] = raw[8]&0xF0, 1, 23
	raw[7] |= 0x1F
	g.Price, g.Condition, g.Record = 1, 23, hex.EncodeToString(raw)
	if id, ok := c.MaterialID(g); !ok || id != ForgeBlack {
		t.Fatal("mutable fields changed material identity")
	}
	if _, ok := c.MaterialID(c.recipes[2].Result); ok {
		t.Fatal("crafted sword recognized as an ingot")
	}
	for _, name := range []string{"", "Name Is Too Long", "銅錠", "K", "Sword+1"} {
		if _, err := forgePackedName(name); !errors.Is(err, ErrForgeData) {
			t.Fatalf("invalid name %q accepted", name)
		}
	}
	b, err := LoadBuildings("../../assets/original-derived-data/town-buildings.json")
	if err != nil {
		t.Fatal(err)
	}
	d := &b.Town(1).Doors[7]
	d.Goods = append(d.Goods, d.Goods[3])
	if _, err := NewForgeCatalog(b); !errors.Is(err, ErrForgeData) {
		t.Fatal("duplicate source item accepted")
	}
	if _, err := NewForgeCatalog(nil); !errors.Is(err, ErrForgeData) {
		t.Fatal("missing source accepted")
	}
}
