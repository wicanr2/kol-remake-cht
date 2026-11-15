package town

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
)

// SPEC-045：正常打造與領料規則。圖像、語言、視窗與磁碟保存由呼叫端處理。
type ForgeMaterial string

const (
	ForgeCopper  ForgeMaterial = "copper_ingot"
	ForgeMagic   ForgeMaterial = "magic_ingot"
	ForgeBlack   ForgeMaterial = "black_ingot"
	forgeMaxGold               = 1<<24 - 1
)

var (
	ErrForgeData      = errors.New("forge.invalid_data")
	ErrForgeRecipe    = errors.New("forge.invalid_recipe")
	ErrForgeMaterial  = errors.New("forge.invalid_material")
	ErrForgeFunds     = errors.New("forge.insufficient_gold")
	ErrForgeBackpack  = errors.New("forge.backpack_full")
	ErrForgeRecipient = errors.New("forge.invalid_recipient")
	ErrForgeSettled   = errors.New("forge.reward_already_settled")
)

type ForgeRecipe struct {
	ID       string
	Material ForgeMaterial
	Fee      int
	Result   Good
}

// ForgeCatalog保留經驗證的物品副本；對外只回傳值，避免預覽改到正式配方。
type ForgeCatalog struct {
	materials map[ForgeMaterial]Good
	recipes   []ForgeRecipe
}

// NewForgeCatalog從原有typed資料取模板，不讀原始archive，也不覆寫抽取資料。
func NewForgeCatalog(buildings *Buildings) (*ForgeCatalog, error) {
	if buildings == nil {
		return nil, ErrForgeData
	}
	findDoor := func(town, index int) *Door {
		var found *Door
		for ti := range buildings.Towns {
			t := &buildings.Towns[ti]
			if t.Town != town {
				continue
			}
			for di := range t.Doors {
				if t.Doors[di].Index == index {
					if found != nil {
						return nil
					}
					found = &t.Doors[di]
				}
			}
		}
		return found
	}
	findGood := func(town, index, item int) Good {
		var found *Good
		if d := findDoor(town, index); d != nil {
			for i := range d.Goods {
				if d.Goods[i].Index == item {
					if found != nil {
						return Good{}
					}
					found = &d.Goods[i]
				}
			}
		}
		if found != nil {
			return *found
		}
		return Good{}
	}
	sword, mail := findGood(1, 7, 3), findGood(1, 9, 22)
	if !validForgeGood(sword) || !validForgeGood(mail) || sword.Name != "Longsword" ||
		mail.Name != "Chain Shirt" || sword.Kind != 3 || sword.Class != 92 || sword.Hands != 0 ||
		sword.Position != 9 || sword.Encumbrance != 35 || sword.SizeClass != 3 || sword.Price != 128 ||
		sword.Dice != (Dice{Count: 1, Sides: 8, Low: 1, High: 8}) ||
		mail.Kind != 2 || mail.Class != 0 || mail.Position != 1 || mail.Encumbrance != 135 ||
		mail.SizeClass != 7 || mail.Price != 1400 || mail.Dice != (Dice{Count: 1, Sides: 6, Bonus: 6, Low: 7, High: 12}) ||
		sword.Condition != 255 || mail.Condition != 255 {
		return nil, fmt.Errorf("%w: template mismatch", ErrForgeData)
	}
	c := &ForgeCatalog{materials: map[ForgeMaterial]Good{ForgeCopper: findGood(5, 9, 18)}}
	for _, source := range []struct {
		id         ForgeMaterial
		town, door int
	}{{ForgeMagic, 6, 5}, {ForgeBlack, 7, 14}} {
		d := findDoor(source.town, source.door)
		if d == nil || d.QuestGivesItem == nil {
			return nil, fmt.Errorf("%w: missing material", ErrForgeData)
		}
		c.materials[source.id] = *d.QuestGivesItem
	}
	for id, name := range map[ForgeMaterial]string{ForgeCopper: "Copper Ingot", ForgeMagic: "Magic Ingot", ForgeBlack: "Black Ingot"} {
		g := c.materials[id]
		if g.Name != name || g.Kind != 0 || !validForgeGood(g) {
			return nil, fmt.Errorf("%w: material mismatch", ErrForgeData)
		}
	}
	for _, p := range []struct {
		id, name          string
		material          ForgeMaterial
		base              Good
		count, bonus, fee int
	}{
		{"copper_sword", "Copper Sword", ForgeCopper, sword, 1, 1, 400},
		{"magic_sword", "Magic Sword", ForgeMagic, sword, 2, 2, 1200},
		{"black_sword", "Black Sword", ForgeBlack, sword, 3, 3, 3000},
		{"copper_mail", "Copper Mail", ForgeCopper, mail, 1, 7, 1800},
		{"magic_mail", "Magic Mail", ForgeMagic, mail, 2, 6, 3600},
		{"black_mail", "Black Mail", ForgeBlack, mail, 2, 7, 7000},
	} {
		g, err := forgeResult(p.base, p.name, p.count, p.bonus)
		if err != nil {
			return nil, err
		}
		c.recipes = append(c.recipes, ForgeRecipe{ID: p.id, Material: p.material, Fee: p.fee, Result: g})
	}
	return c, nil
}

func (c *ForgeCatalog) Recipes() []ForgeRecipe {
	if c == nil {
		return nil
	}
	return append([]ForgeRecipe(nil), c.recipes...)
}

func (c *ForgeCatalog) Material(id ForgeMaterial) (Good, bool) {
	if c == nil {
		return Good{}, false
	}
	g, ok := c.materials[id]
	return g, ok
}

// MaterialID忽略價格、狀況與名稱未使用的填充位；其餘模板欄位必須一致。
// 不以顯示譯名或bit5單獨識別，也不接受typed與原始記錄不相符的物品。
func (c *ForgeCatalog) MaterialID(g Good) (ForgeMaterial, bool) {
	if c == nil || !validForgeGood(g) {
		return "", false
	}
	raw, _ := hex.DecodeString(g.Record)
	for id, original := range c.materials {
		other, _ := hex.DecodeString(original.Record)
		if forgeNameBits(raw) == forgeNameBits(other) && raw[8]&0xF0 == other[8]&0xF0 &&
			raw[10] == other[10] && bytes.Equal(raw[12:], other[12:]) {
			return id, true
		}
	}
	return "", false
}

// Craft只在所有檢查成功後扣款，消耗材料原格並同步完整carried；不寫磁碟。
func (c *ForgeCatalog) Craft(member *Member, slot int, recipeID string) (Good, error) {
	if member == nil || !forgeInventoryValid(member) || slot < 0 || slot >= BackpackSlots ||
		slot >= len(member.Backpack) || member.Gold < 0 || member.Gold > forgeMaxGold {
		return Good{}, ErrForgeData
	}
	var recipe ForgeRecipe
	for _, r := range c.Recipes() {
		if r.ID == recipeID {
			recipe = r
			break
		}
	}
	if recipe.ID == "" {
		return Good{}, ErrForgeRecipe
	}
	if recipe.Fee <= 0 || recipe.Fee > forgeMaxGold || !validForgeGood(recipe.Result) {
		return Good{}, ErrForgeData
	}
	material, ok := c.MaterialID(member.Backpack[slot])
	if !ok || material != recipe.Material {
		return Good{}, ErrForgeMaterial
	}
	if member.Gold < recipe.Fee {
		return Good{}, ErrForgeFunds
	}
	member.Gold -= recipe.Fee
	member.Backpack[slot] = recipe.Result
	member.SyncCarried()
	return recipe.Result, nil
}

func forgeResult(base Good, name string, count, bonus int) (Good, error) {
	if !validForgeGood(base) || count < 1 || count > 8 || bonus < 0 || bonus > 7 {
		return Good{}, ErrForgeData
	}
	prefix, err := forgePackedName(name)
	if err != nil {
		return Good{}, err
	}
	raw, _ := hex.DecodeString(base.Record)
	copy(raw[:8], prefix[:])
	raw[8] = raw[8]&15 | byte(bonus<<4)
	raw[12] = raw[12]&31 | byte((count-1)<<5)
	g := base
	g.Index, g.Name, g.Record = 0, name, hex.EncodeToString(raw)
	g.Dice = Dice{Count: count, Sides: base.Dice.Sides, Bonus: bonus, Low: count + bonus, High: count*base.Dice.Sides + bonus}
	if !validForgeGood(g) {
		return Good{}, ErrForgeData
	}
	return g, nil
}

func forgePackedName(name string) ([8]byte, error) {
	var out [8]byte
	if len(name) == 0 || len(name) > 12 {
		return out, ErrForgeData
	}
	value := uint64(len(name)) << 60
	for i := 0; i < len(name); i++ {
		ch := name[i]
		if ch >= 'A' && ch <= 'Z' {
			ch += 'a' - 'A'
		}
		var code uint64
		if ch != ' ' {
			if ch < 'a' || ch > 'z' {
				return out, ErrForgeData
			}
			code = uint64(ch-'a') + 1
		}
		value |= code << (60 - 5*(i+1))
	}
	binary.BigEndian.PutUint64(out[:], value)
	return out, nil
}

func forgeNameBits(raw []byte) uint64 {
	count := raw[0] >> 4
	if count == 0 || count > 12 {
		return 0
	}
	bits := 4 + int(count)*5
	return binary.BigEndian.Uint64(raw[:8]) >> (64 - bits)
}

func validForgeGood(g Good) bool {
	raw, err := hex.DecodeString(g.Record)
	prefix, nameErr := forgePackedName(g.Name)
	if err != nil || len(raw) != CarriedStride || nameErr != nil || forgeNameBits(raw) != forgeNameBits(prefix[:]) {
		return false
	}
	decoded, ok := orderTokenGood(Order{Token: g.Name, TokenRecord: g.Record})
	return ok && g.Price == decoded.Price && g.Kind == decoded.Kind && g.Damage == decoded.Damage &&
		g.Hands == decoded.Hands && g.Class == decoded.Class && g.Position == decoded.Position &&
		g.Encumbrance == decoded.Encumbrance && g.Condition == decoded.Condition &&
		g.Percent == decoded.Percent && g.SizeClass == decoded.SizeClass && g.Dice == decoded.Dice &&
		g.Picture == 0 && g.Movement == 0
}

func forgeInventoryValid(m *Member) bool {
	if m == nil || len(m.Backpack) > BackpackSlots {
		return false
	}
	valid := func(g *Good) bool {
		if g == nil || g.Name == "" {
			return true
		}
		raw, err := hex.DecodeString(g.Record)
		return err == nil && len(raw) == CarriedStride && raw[0] != 0
	}
	if !valid(m.InHand) {
		return false
	}
	for i := range m.Backpack {
		if !valid(&m.Backpack[i]) {
			return false
		}
	}
	for _, g := range m.Worn {
		if !valid(g) {
			return false
		}
	}
	return true
}
