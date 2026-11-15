package battle

import "strings"

// 一場戰鬥的狀態機：規劃、執行、移動、命中結算與勝負判定
// （RE-079／RE-080，SPEC-008／010）。逐項的解讀進度見規格；未解的部分集中在
// SPEC-008 末尾那一節。

// Stage 是戰鬥停在哪一步。
type Stage int

const (
	// StageIntro 是任務地點的敘述與「Will you partake?」。
	StageIntro Stage = iota
	// StageEncounter 是那一張滿版怪物圖（記錄 0xE9）。
	StageEncounter
	// StageField 是戰場畫面，問「Begin next round?」。
	StageField
	// StageFlee 是「Do you want to flee?」那一問。進得來的只有一條路：執行段走完、
	// 還沒分勝負、而且有人站到戰場邊上（`0x21045`，RE-103）。
	StageFlee
	// StageSpoils 是打贏之後那張戰利品清單（RE-096）。
	StageSpoils
	// StageDone 是這一場結束，該回野外了。
	StageDone
)

// 戰鬥會用到的 KOLDATA 記錄。
const (
	// PartakeRecord 是任務地點的「Will you partake?」。
	PartakeRecord = 0xEA
	// QuestCreaturesRecord 是滿版怪物圖上那一句。
	QuestCreaturesRecord = 0xE9
	// EquipmentRecord 是左上角的裝備欄骨架：`W:@H:@T:@L:@S:@B:@`。
	EquipmentRecord = 0x101
	// NextRoundRecord 是「Begin next round?」。
	NextRoundRecord = 0x108
	// FleeRecord 是「Do you want to flee?」。
	FleeRecord = 0x109
	// FleeLifeRecord ＋ FleeSingleRecord／FleePluralRecord 是逃走那一句。
	FleeLifeRecord   = 0x17B
	FleeSingleRecord = 0x17C
	FleePluralRecord = 0x17D
)

// Member 是隊伍那一側要用到的欄位；battle 不認得 town 的型別，由呼叫端填。
type Member struct {
	Name string
	// Portrait 是角色存檔縮圖已匹配的 CHARPICS 索引（SPEC-019）。
	Portrait int
	// Picture／Shield 是書本改過的圖（SPEC-036），nil 表示沿用模板與預設盾牌。
	Picture, Shield *string
	// Worn 是六個裝備欄的名稱，順序同記錄 0x101：武器、頭、軀幹、腿、盾、腰帶。
	Worn [6]string
	// Skills 是四列武器的攻防原始值，用來算戰鬥等級（RE-080）。
	Skills []int
	// WeaponRows 是角色記錄 `+0x52` 起那四筆：每一類武器的攻防技能。
	// **手上換一件別類的武器就換一列**（`sub_26AC2` 每次取用都重查），
	// 所以要整份帶著，不能只留選中的那一組。
	WeaponRows []WeaponSkillRow
	// Foresight／Size／Health 是規劃順序與昏迷門檻要用的三個屬性（角色記錄 0x21、0x1F、0x20）。
	Foresight, Size, Health int
	// Strength／Quickness 是攻擊與防禦要用的兩個屬性；Nutrition 用來折算力量。
	Strength, Quickness, Nutrition int
	// Weapon 是手上那件武器；Attack／Parry 是那一列的攻防技能。
	Weapon Weapon
	// BeltWeapon 與腰帶名稱一起交換，保留原版整筆物品搬移的語意（RE-094）。
	BeltWeapon    Weapon
	Attack, Parry int
	// UnarmedWeapon 是徒手各式拿的那一格穿戴品（`UnarmedSlots`）。
	UnarmedWeapon [6]Weapon
	// ArmourWeight 是三件護甲的重量和；ShieldWeight／ShieldGrade 是盾牌
	// （沒有盾牌時 ShieldGrade 是 NoShield）。
	ArmourWeight, ShieldWeight, ShieldGrade int
	Armour                                  [3]*Item
	// Wounds 是開場就帶著的傷（角色記錄 0x1B）。
	Wounds int
	// HasWeapon 是角色記錄 +0x30 非零，也就是手上真的有武器
	// （`sub_228B7` 幾乎每一格都先問這個）。
	HasWeapon bool
	// Female 是角色記錄 0x1A，訊息的代名詞要用（RE-086）。
	Female bool
	// WeaponName 是手上那件武器的名字（`|E`）；BeltName 是 +0x190 那一格的
	// 名字（`|I`）。
	WeaponName, BeltName string
	// HasSecondItem 是角色記錄 +0x190 非零，語意還沒定（SPEC-010 末段）。
	// PackCount 是 `Spells` 裡非空的筆數——**那十六筆是法術**（RE-100），
	// 指令列因此在「有法術」時才放出施法那一格。
	HasSecondItem bool
	PackCount     int
	// Intellect 是角色的智力（資料頁的 StatIntellect）。法術的效果 4 會動它。
	Intellect int
	// Quests 是角色記錄 0x1E2 起那六個 byte 的任務旗標（RE-079／RE-101）。
	// 打贏任務戰鬥時原地改成「完成」。
	Quests []int
	// Spells 是角色記錄 0x200 起、每 16 byte 一筆、共十六筆的法術（RE-100）。
	// `PackCount` 數的就是這一份裡非空的筆數。
	Spells []Spell
	// Ward 是角色記錄 +0x28，擋法術要用（RE-100）。
	Ward int
	// Race 是角色記錄 +0x24（0 Human、1 Elven、2 Dwarven、3 Kelden）。戰鬥開始時
	// 由它決定參戰者記錄 `+0x03`，移動方式那一列要用（RE-148）。
	Race int
	// Charms 是穿戴部位 3／5／7／8（披風、靴、項鍊、戒指）那四件的種類 byte
	// （物品 `+0x0D`），空格為 0。戰鬥開始時依它設 `+0x03`…`+0x06`（RE-154）。
	Charms [4]int
	// Pack 是背包六格的名字（角色記錄 0xA0 起，一格 16 byte，RE-075）。
	// 空字串是空格。戰利品優先往這裡放。
	Pack [BackpackSlots]string
	// 完整物品資料隨名稱一起搬移，供戰後回寫（RE-094／096）。
	HandItem, BeltItem *Item
	PackItems          [BackpackSlots]*Item
	// WornItems 保留穿戴十格原始物品供SPEC-027出口搜刮；索引7不搜刮。
	WornItems [10]*Item
	// GoldLooted 只記本場是否清錢包，避免覆蓋呼叫端已結算的賭金或獎勵。
	GoldLooted bool
	// LootCleared 區分空槽未變與搜刮整槽清零，供原始Carried回寫（RE-182）。
	LootCleared [16]bool
}

// State 是一場戰鬥。
type State struct {
	Assistance          Assistance `json:"-"`
	MonsterReloadMemory *MonsterReloadMemory
	// ReturnScratch是原版word_39A54的戰鬥內暫存，按實際寫入階段覆寫。
	// 不加入人物／存檔，也不在第一個寫入之前推定原版初值。
	ReturnScratch uint16
	// lootSettled 防止共同出口重入時再次搜刮或消耗亂數。
	lootSettled bool
	// fleeFromBar 表示目前那一問是從「Begin next round?」的逃走格來的（RE-143），
	// 不是戰場邊上那一條（RE-103）。
	fleeFromBar bool
	// fledFromBar 表示這一場是從逃走格逃掉的：只有那一條把兩個計數設成 0xFF，
	// 出口才印逃走那一句（RE-146）。
	fledFromBar bool
	// aiRoll 是敵人 AI 開頭擲的那一次（`word_3AC5E`），Shade Ring 的篩選用它（`hiddenFrom`）。
	aiRoll int
	// aiStyle／aiGuard 是原版兩個全域（`word_30A78`／`word_30916`）：每個 AI 出口都會寫，
	// 走不出去的那條退路（`0x23CD6`）拿進來當攻擊選項與列號的舊值（RE-168）。
	aiStyle, aiGuard int
	// resultOver 表示結果圖已經收掉：打贏進戰利品畫面之後就不再畫。
	resultOver       bool
	rangedPending    bool
	equipmentPending bool
	// SPEC-011／RE-202：正常伏擊確認遭遇圖後，先生成地形並校正敵人位置。
	ambushPending bool
	Site          *Site
	Stage         Stage
	Actors        []Actor
	Field         *Field
	// Party 是隊伍那一側的顯示資料，索引同 Actors 的前六個位置。
	Party []Member
	// Cursor 是目前輪到誰：Round.Order 走到的那一名的索引。
	Cursor int
	// Round 是回合與出手順序。
	Round Round
	// Plan 是規劃段停在哪一層選單（SPEC-010）。
	Plan Planning
	// LastCommand 是全域 `word_31122`：最後一個寫進參戰者 `+0x25` 的指令碼。隊員寫回、
	// 敵人 AI 與回合收尾都會改它；主指令列的地圖標記看它（`planSummary`）。
	LastCommand int
	// Exec 是執行段的出手順序（RE-084）。
	Exec Execution
	// Rand 是排規劃順序要用的亂數來源。
	Rand Rand
	// Area 是效果 6 的法術停在「挑一個部位」那一層時的狀態（RE-100）。
	Area *AreaQuestion
	// spellReaction 是負面部位法術傷害頁之後才結算的擊退（RE-207）。
	spellReaction *spellReaction
	// Monster 是這一場的敵人種類。原版一場戰鬥只放同一種（RE-090），
	// 所以這裡是一份不是一組。
	Monster Monster
	// StyleMaskTail 是敵人抽攻擊式時遮罩第 8、9 筆讀到的共用緩衝殘值（RE-159）：
	// 城鎮上一次名冊清單留下的兩格（`town.Session.RosterListTail`），沒打開過是 0。
	StyleMaskTail [2]int
	// QuestItem 是這一個任務要的那件東西的名字（原版存在 `0xB956` 那十六個
	// byte，來自任務 payload 的 `+0x29`，RE-113）。帶著它逃出戰場就算完成，
	// 不必把怪物打完。空字串表示這一場沒有那樣的東西。
	//
	// 任務地點那一條由 `NewQuest` 從 `Site.QuestItem` 填，同時把那一件放到地上
	// 第 0 格——座標是記錄的 `+0x27`（列）與 `+0x28`（欄），由
	// `sub_2B0FF:0x2B1F0` 抄進戰場物品第 0 件的那兩張表（RE-128 那一輪解出）。
	QuestItem string
	// Verdict 是這一場的結果；打贏時 Gold 是每個人分到的金冠、Adventure 是每個人
	// 分到的冒險點數（RE-091／RE-096）。
	Verdict   Verdict
	Gold      int
	Adventure int
	// RankFight 為真表示這一場打完要替某一名升階（原版 `word_345DE != 0xFFFF`：
	// 競技場與訓練戰）。那種戰鬥**整段戰後獎勵都跳過**（`0x2124E` 的閘門，
	// RE-096）——不發冒險點數也不發金冠，改走升階那一條。誰升階由呼叫端記著。
	RankFight bool
	// MonsterLevel 是這一場敵人的等級（`word_3B26A`）：訊息上的「LEVEL n」、
	// 技能折算與金冠的輪數都用它，而參戰者記錄那一格的等級是它 ÷ 5 ＋ 1
	// （上限 5，`0x1EE12`）——**兩個不同的尺度**（RE-097）。
	MonsterLevel int
	// SpoilItems 是 `ITEM.LST` 的物品表，打贏之後擲掉落物要用（RE-096）。
	// 沒載入就不會掉東西。
	SpoilItems []SpoilItem
	// Spoil 是戰利品畫面的游標與清單。
	Spoil SpoilScreen
	// QuestDone 是打贏那一刻有幾名隊員的任務旗標被標成完成（RE-101）。
	QuestDone int
	// Ground 是戰場上的十六格物品（RE-094）。丟會放進來、撿會拿走，打贏之後
	// `DropSpoils` 擲出來的東西也放這裡（RE-091 的 `sub_289EE(0)` 前半）。
	// **掉落物沒有座標**——打完之後這十六格就是戰利品池，領取靠清單不是走過去撿。
	Ground [GroundSlots]GroundItem
	// PickUp 是撿那一手停在「要不要撿」那一問時的狀態（RE-113）；沒問就是 nil。
	PickUp *PickUpAsk
	// resume 是那一問答完之後還要印的一句。執行段下一次取手時先把它交出去，
	// 順序才與原版一樣（問句、回答、結果三句接在同一手後面）。
	resume *ActResult
	// questCalled 是「任務物品」那一句喊過了沒有（原版 `word_32382`，`0x2049B`）。
	// 一場只喊一次。
	questCalled bool
}

// PickUpAsk 是「要不要撿」那一問問的是誰、哪一格（`0x20332`…`0x203B5`）。
type PickUpAsk struct {
	// Actor 是正在撿的那一名；Slot 是地上第幾格。
	Actor int
	Slot  int
}

// NewQuest 依任務地點的記錄擺好一場戰鬥。
func NewQuest(site *Site, party []Member, monster Monster, field *Field) *State {
	s := &State{equipmentPending: len(monster.EquipmentVariants) == 4, rangedPending: true, Site: site, Stage: StageIntro, Field: field, Party: party,
		Monster: monster}
	// 任務地點才有那一件東西（`sub_2886C` 先看 `word_34968`，RE-113）。
	if site.Index >= 0 {
		s.QuestItem = strings.ToUpper(site.QuestItem.Name)
		// 那一件就擺在戰場上（`sub_2B0FF:0x2B1F0`）：走到那一格才撿得到，
		// 帶著它逃出戰場就算完成。名字非空才放——原版看的是記錄的第 0 格。
		if q := site.QuestItem; q.Name != "" {
			s.Ground[0] = GroundItem{Name: strings.ToUpper(q.Name),
				X: q.Spot.X, Y: q.Spot.Y, Weapon: q.Item.CombatWeapon(), Item: &q.Item}
		}
	}
	s.Actors = make([]Actor, MaxActors)
	for i := range s.Actors {
		s.Actors[i].Side = SideEmpty
		s.Actors[i].Member = -1
	}
	for i := range party {
		if i >= PartySlots || i >= len(site.PartyX) || i >= len(site.PartyY) {
			break
		}
		m := party[i]
		level := CombatLevel(m.Skills)
		enc, speed := Encumbrance(level, m.Weapon, m.ArmourWeight, m.ShieldWeight)
		// 力量先折算飢餓再拿去算耐力——原版是先 `sub_2198A` 寫好 `+0x08`，
		// 緊接著 `sub_21AC4` 才讀它填 `[0x1C50 + 2i]`（RE-129）。
		strength := Nourished(m.Strength, m.Nutrition)
		s.Actors[i] = Actor{Kind: PartyKind, Side: SideParty,
			X: site.PartyX[i], Y: site.PartyY[i],
			Name: m.Name, Member: i, Ward: m.Ward,
			Level: level, Foresight: m.Foresight, Size: m.Size,
			Strength: strength, Quickness: m.Quickness, Intellect: m.Intellect,
			Attack: m.Attack, Parry: m.Parry, Weapon: m.Weapon,
			UnarmedWeapon: m.UnarmedWeapon,
			Encumbrance:   enc, WeaponSpeed: speed, ShieldGrade: m.ShieldGrade,
			LoadLevel: level, ArmourWeight: m.ArmourWeight,
			Armour:       cloneArmour(m.Armour[:]),
			ShieldWeight: m.ShieldWeight, WeaponRows: m.WeaponRows,
			Threshold: Threshold(m.Size, m.Health), Damage: m.Wounds,
			Stamina: strength + m.Health, Race: m.Race, Flag03: MoveAbility(m.Race)}
		// `sub_2193A` 先 `sub_21D94`（種族）再 `sub_21E0B`（穿戴），所以裝備蓋在種族之上。
		s.Actors[i].ApplyCharms(m.Charms)
		s.Actors[i].SetParts()
		s.Actors[i].ReloadGear()
	}
	for i := 0; i < site.Count && i < len(site.MonsterX) && i < len(site.MonsterY); i++ {
		slot := PartySlots + i
		if slot >= MaxActors {
			break
		}
		weapon := monster.Weapon.CombatWeapon()
		shieldWeight, shieldGrade := 0, NoShield
		if monster.Shield != nil {
			shieldWeight, shieldGrade = monster.Shield.Encumbrance, monster.Shield.SizeClass
		}
		level := MonsterCombatLevel(site.Level)
		enc, speed := Encumbrance(level, weapon, monster.ArmourWeight, shieldWeight)
		s.Actors[slot] = Actor{Side: SideMonster,
			X: site.MonsterX[i], Y: site.MonsterY[i],
			Name: site.MonsterName, Level: level, Member: -1,
			Foresight: monster.Foresight, Size: monster.Size,
			Strength: monster.Strength, Quickness: monster.Quickness,
			// 敵人的技能要按等級縮放（`sub_26AC2:0x26AF6`）。
			Attack: monster.AttackSkill * site.Level / 5,
			Parry:  monster.ParrySkill * site.Level / 5,
			// 戰後結算讀的是記錄裡的原值，另外留一份（RE-096）。
			BaseAttack: monster.AttackSkill, BaseParry: monster.ParrySkill,
			GoldRoll: monster.Gold.Raw,
			FleeAt:   monster.FleeAt, FleeRecover: monster.FleeRecover,
			Weapon: weapon, HandItem: monster.Weapon, Encumbrance: enc, WeaponSpeed: speed,
			LoadLevel: level, ArmourWeight: monster.ArmourWeight,
			Armour:       cloneArmour(monster.Worn),
			ShieldWeight: shieldWeight,
			ShieldGrade:  shieldGrade, Unarmed: monster.Weapon == nil,
			Threshold: Threshold(monster.Size, monster.Health),
			Stamina:   monster.Strength + monster.Health,
			Shatters:  monster.Shatters}
		// 怪物那一側**沒有**徒手取穿戴品這個機制，所以 `UnarmedWeapon` 留空：
		// 四式的 `var_4` 一律指向本體記錄 `+0x20`（武器），把那一格整格清零也
		// 不改變（`docs/re/20260910-monster-unarmed-slots.md`）。取用端在
		// `Actor.AttackWeapon`。
		s.Actors[slot].SetParts()
		s.Actors[slot].ReloadGear()
	}
	for i := PartySlots; i < len(s.Actors); i++ {
		if s.Actors[i].Side == SideMonster {
			s.Actors[i].Intellect = monster.Intellect
		}
	}
	s.MonsterLevel = site.Level
	return s
}

// MonsterCombatLevel 把怪物等級換成參戰者記錄那一格的等級（`0x1EE12`）：
// 除以 5 再加一，超過 5 就是 5。規劃順序與敵人 AI 的權重用的是這一個尺度，
// 不是原始等級（RE-097）。
func MonsterCombatLevel(level int) int {
	n := level/5 + 1
	if n > 5 {
		return 5
	}
	return n
}

// Answer 是圖示列上的是／否。回傳這一場是不是結束了。
func (s *State) Answer(yes bool) bool {
	switch s.Stage {
	case StageIntro:
		if !yes {
			s.Stage = StageDone
			return true
		}
		s.Stage = StageEncounter
	case StageField:
		// 整輪規劃完問「Begin next round?」：YES 進執行段；U-TURN 跳回 `0x1EF3A`
		// 重新規劃這一回合（RE-143）。逃走格由 `ChooseNextRound` 另外處理，
		// 戰場邊上那一條逃走在執行段之後由 `OfferFlee` 決定（RE-103）。
		if yes {
			// 答應之後進執行段：一手一句訊息，由 Step 推進（RE-084）。
			if s.Rand != nil {
				s.BeginExecution(s.Rand)
				s.Exec.Log = nil
				// 圖示列留著不清：原版進執行段之後沒有重畫那一列，
				// 訊息是逐格蓋在它上面的（RE-089）。
				s.Plan.Prompt = PromptExecuting
				break
			}
			s.AdvanceToParty()
			s.BeginTurn()
			break
		}
		if s.Rand != nil {
			s.Replan(s.Rand)
		}
		s.AdvanceToParty()
		s.BeginTurn()
	case StageFlee:
		// 從「Begin next round?」的逃走格來的那一問（RE-143）：答應走 BarFlee，
		// 不答應跳回 `0x1EF3A` 重新規劃這一回合，與 U-TURN 相同。
		if s.fleeFromBar {
			if yes {
				if s.Rand != nil {
					s.BarFlee(s.Rand)
				}
				return true
			}
			s.fleeFromBar = false
			s.Stage = StageField
			if s.Rand != nil {
				s.Replan(s.Rand)
			}
			s.AdvanceToParty()
			s.BeginTurn()
			return true
		}
		if yes {
			s.Flee()
			return true
		}
		// 不逃就排下一回合，回戰場（`0x21195` 的 n 走回 `0x2119B`）。
		s.Stage = StageField
		if s.Rand != nil {
			s.BeginPlanning(s.Rand)
		}
		s.AdvanceToParty()
		s.BeginTurn()
	}
	return false
}

// PartyDown 回報隊伍是不是全倒了。
func (s *State) PartyDown() bool {
	for i := 0; i < PartySlots && i < len(s.Actors); i++ {
		a := s.Actors[i]
		if a.Side == SideParty && !a.Down() {
			return false
		}
	}
	return true
}

// Continue 是滿版怪物圖上按下的那一個鍵：進戰場，並排出第一回合的規劃順序。
func (s *State) Continue(rng Rand) {
	if s.Stage != StageEncounter {
		return
	}
	if s.ambushPending && rng != nil {
		if s.Field == nil {
			s.Field = Generate(rng)
		}
		s.placeAmbushEnemies(rng)
		s.ambushPending = false
	}
	s.Stage = StageField
	s.BeginPlanning(rng)
	s.AdvanceToParty()
	s.BeginTurn()
}

// Leader 回傳目前顯示裝備欄的那一名隊員；沒有就回 nil。
func (s *State) Leader() *Member {
	if s.Cursor < 0 || s.Cursor >= len(s.Party) {
		return nil
	}
	return &s.Party[s.Cursor]
}

// 遭遇那一張滿版怪物圖的版面（`sub_2A975` 與 `sub_2B0FF:0x2B2E4`）。

// ColourFieldEdge 是遭遇那一張外框的顏色：EGA 索引 3。
var ColourFieldEdge = [3]uint8{0, 170, 170}

// EncounterClear 是先清掉的那一塊。
var EncounterClear = struct{ X, Y, Width, Height int }{X: 14, Y: 2, Width: 292, Height: 155}

// EncounterBox 是文字框的黑底（`sub_1B779(3Ch, 0Ah, 0F8h, 26h, 0)`）；
// EncounterFrame 是外面那一圈白框（`sub_1B6DC(3Dh, 9, 0F9h, 27h, 0Fh)`）。
var (
	EncounterBox   = struct{ X, Y, Width, Height int }{X: 60, Y: 10, Width: 189, Height: 29}
	EncounterFrame = struct{ X, Y, Width, Height int }{X: 61, Y: 9, Width: 189, Height: 31}
)

// EncounterText 是文字的起點與行距（記錄 0xE9 自帶 `~V0B~H08`）。
// 這一頁用的是 8×6 的小字型，行距 6。
var EncounterText = struct{ X, Y, Step int }{X: 64, Y: 11, Step: 6}

// MonsterSpots 是怪物畫在哪裡（DGROUP+0x13B0，一筆是 byte 欄與掃描列）。
var MonsterSpots = [12][2]int{{15, 44}, {5, 44}, {25, 44}, {10, 54}, {20, 54},
	{3, 64}, {15, 64}, {27, 64}, {10, 73}, {20, 73}, {3, 82}, {27, 82}}

// MonsterArchive 是怪物圖的 archive；一隻怪物一張圖。
const MonsterArchive = "MONPICS"

// Spots 回傳這一場要畫幾隻怪物、各自畫在哪個像素座標。
func (s *State) Spots() [][2]int {
	n := len(s.Site.MonsterX)
	if s.Site.Count < n {
		n = s.Site.Count
	}
	if n > len(MonsterSpots) {
		n = len(MonsterSpots)
	}
	out := make([][2]int, n)
	for i := 0; i < n; i++ {
		out[i] = [2]int{MonsterSpots[i][0] * 8, MonsterSpots[i][1]}
	}
	return out
}

// 戰場那一頁的版面（RE-079）。

// FieldWindow 是戰場視窗的白框（`sub_1E3A8:0x1E558` 的
// `sub_1BA9D(97h, 7, 128h, 98h, 0Fh)`）；FieldView 是裡面 9×9 格的內容區。
var (
	FieldWindow = struct{ X, Y, Width, Height int }{X: 151, Y: 7, Width: 146, Height: 146}
	FieldView   = struct{ X, Y int }{X: 152, Y: 8}
)

// SheetBox 是左上角的裝備欄框（`0x1F3D5` 的 `sub_1BA9D(10h, 2, 88h, 4Ch, 0Fh)`）；
// BodyBox 是左下角的人形框（`0x1FB20` 的 `sub_1BA9D(8, 52h, 8Eh, 9Dh, 0Fh)`）。
var (
	SheetBox = struct{ X, Y, Width, Height int }{X: 16, Y: 2, Width: 121, Height: 75}
	BodyBox  = struct{ X, Y, Width, Height int }{X: 8, Y: 82, Width: 135, Height: 76}
)

// FieldArchive 是戰場磚圖；TileAtlasColumns 是 atlas 一列幾塊。
const (
	FieldArchive     = "BATTLE"
	TileAtlasColumns = 10
)

// SpriteAt 回傳站在某一格的參戰者要畫哪一塊磚；那一格沒有人就回 −1。
// 原版是逐一比對參戰者的 +0x1F／+0x20（`sub_223C0:0x225BF`…`0x22682`）：
// 隊伍前六名各畫自己的號碼圖，其餘畫共用的敵人圖，倒下的另有兩張。
func (s *State) SpriteAt(x, y int) int {
	sprite := -1
	for i, a := range s.Actors {
		if s.Exec.viewBefore != nil && i == s.viewActorIndex() {
			a = *s.Exec.viewBefore
		}
		if a.Side == SideEmpty || a.X != x || a.Y != y {
			continue
		}
		// RE-242：原版 encoded 8／9 可被下一槽蓋過；中心槽優先。
		if sprite >= 0 && i != s.viewActorIndex() && sprite != SpriteMonsterDown && sprite != SpritePartyDown {
			continue
		}
		if a.Down() {
			sprite = SpritePartyDown
			if i >= PartySlots {
				sprite = SpriteMonsterDown
			}
		} else {
			sprite = SpritePartyBase + i
			if i >= PartySlots {
				sprite = SpriteMonster
			}
		}
	}
	if sprite >= 0 {
		return sprite
	}
	for _, item := range s.Ground {
		if item.Name != "" && item.X == x && item.Y == y {
			return SpriteObject
		}
	}
	return -1
}

// Camera 回傳原版最近一次戰場重畫的中心（SPEC-008／RE-242）。
func (s *State) Camera() (int, int) {
	if a, ok := s.ViewActor(); ok {
		return a.X, a.Y
	}
	return FieldSide / 2, FieldSide / 2
}

func (s *State) viewActorIndex() int {
	if s.Exec.viewActor != nil {
		return *s.Exec.viewActor
	}
	return s.Cursor
}

// ViewActor 共用鏡頭、騎乘視線與同格圖示優先度；不改 Actor 的規則狀態。
func (s *State) ViewActor() (Actor, bool) {
	i := s.viewActorIndex()
	if i < 0 || i >= len(s.Actors) {
		return Actor{}, false
	}
	a := s.Actors[i]
	if s.Exec.viewBefore != nil {
		a = *s.Exec.viewBefore
	}
	return a, a.Side != SideEmpty
}

// RefreshView 是移動第一句確認後的原版重畫點，座標早已完成移動。
func (s *State) RefreshView() {
	// RE-290: the second wait follows sub_223C0 for the actual moving actor.
	focus := s.Cursor
	s.Exec.viewActor, s.Exec.viewBefore = &focus, nil
}

// SetEnemyAIGlobals 設定原版兩個 AI 全域（`word_30A78`／`word_30916`）的舊值，
// 只給與原版對拍的測試用：正式流程它們由上一個 AI 決策留下（RE-168）。
func (s *State) SetEnemyAIGlobals(style, guard int) { s.aiStyle, s.aiGuard = style, guard }
