package town

// ArenaMaterialReward只表示一場已結算升階戰的待領材料。
// 它不執行升階／下注／保存；上層須讓本場所有重繪與語言切換共用同一筆。
type ArenaMaterialReward struct {
	material ForgeMaterial
	good     Good
	status   string
}

func (c *ForgeCatalog) NewArenaMaterialReward(level int, won bool) (*ArenaMaterialReward, error) {
	if !won {
		return nil, nil
	}
	if level < 1 {
		return nil, ErrForgeData
	}
	id := ForgeBlack
	if level <= 9 {
		id = ForgeCopper
	} else if level <= 19 {
		id = ForgeMagic
	}
	g, ok := c.Material(id)
	if !ok {
		return nil, ErrForgeData
	}
	return &ArenaMaterialReward{material: id, good: g, status: "pending"}, nil
}

func (r *ArenaMaterialReward) Material() (ForgeMaterial, Good) {
	if r == nil {
		return "", Good{}
	}
	return r.material, r.good
}

func (r *ArenaMaterialReward) Status() string {
	if r == nil {
		return ""
	}
	return r.status
}

func (r *ArenaMaterialReward) Claim(party []Member, recipient int) error {
	if r == nil || r.status != "pending" {
		return ErrForgeSettled
	}
	if recipient < 0 || recipient >= len(party) || len(party) > 6 {
		return ErrForgeRecipient
	}
	m := &party[recipient]
	if !forgeInventoryValid(m) {
		return ErrForgeData
	}
	slot := m.emptyPackSlot()
	if slot < 0 {
		return ErrForgeBackpack
	}
	m.putPack(slot, r.good)
	m.SyncCarried()
	r.status = "claimed"
	return nil
}

func (r *ArenaMaterialReward) Forfeit() error {
	if r == nil || r.status != "pending" {
		return ErrForgeSettled
	}
	r.status = "forfeited"
	return nil
}
