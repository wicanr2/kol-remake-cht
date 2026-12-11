package ui

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/wicanr2/kol-remake-cht/internal/battle"
	"github.com/wicanr2/kol-remake-cht/internal/book"
	"github.com/wicanr2/kol-remake-cht/internal/font"
	"github.com/wicanr2/kol-remake-cht/internal/town"
)

// BattleCJKTextArea 是 960×600 畫布上的文字安全矩形及行距。
type BattleCJKTextArea struct {
	Bounds image.Rectangle `json:"bounds"`
	Step   int             `json:"step"`
}

// BattleCJKTextLayout 匯出戰鬥畫面的文字安全矩形，供版面驗收。
func BattleCJKTextLayout() map[string]BattleCJKTextArea {
	return map[string]BattleCJKTextArea{
		"encounter":        battleCJKEncounterArea(),
		"message":          battleCJKMessageArea(),
		"equipment_name":   battleCJKSheetText.name,
		"equipment_labels": battleCJKSheetText.labels,
		"equipment_values": battleCJKSheetText.values,
		"equipment_ammo":   battleCJKSheetText.ammunition,
	}
}

const battleCJKSheetLine = 6 * book.CJKScale

var battleCJKSheetText = struct {
	name, labels, values, ammunition BattleCJKTextArea
}{
	name:       BattleCJKTextArea{Bounds: image.Rect(72, 21, 408, 39), Step: battleCJKSheetLine},
	labels:     BattleCJKTextArea{Bounds: image.Rect(72, 72, 144, 180), Step: battleCJKSheetLine},
	values:     BattleCJKTextArea{Bounds: image.Rect(144, 72, 408, 180), Step: battleCJKSheetLine},
	ammunition: BattleCJKTextArea{Bounds: image.Rect(72, 180, 408, 198), Step: battleCJKSheetLine},
}

func battleCJKEncounterArea() BattleCJKTextArea {
	box, text := battle.EncounterBox, battle.EncounterText
	const scale = book.CJKScale
	return BattleCJKTextArea{
		Bounds: image.Rect(text.X*scale, text.Y*scale, (box.X+box.Width)*scale, (box.Y+box.Height)*scale),
		Step:   text.Step * scale,
	}
}

func battleCJKMessageArea() BattleCJKTextArea {
	box, text := battle.MessageBox, battle.MessageArea
	const scale = book.CJKScale
	return BattleCJKTextArea{
		Bounds: image.Rect(text.Col*town.CellWidth*scale, text.Y*scale,
			(box.X+box.Width-town.CellWidth)*scale, (box.Y+box.Height-3)*scale),
		Step: text.LineHeight * scale,
	}
}

// BattleFieldCJK 畫中文模式的戰場那一頁。
//
// 與 `BattleField` 用**同一份版面**，每一個座標乘上 `book.CJKScale`。三倍之後
// 訊息區的行高 6 變成 18，正好是中文字模格的高度，所以四行都放得下；戰場、
// 三個框與圖示列也都照原版的相對位置。
//
// 這一頁不對拍——原版沒有中文畫面。英文那一版（逐畫面對拍用）不動。
func BattleFieldCJK(dst *ebiten.Image, sprites Sprites, tiles *BattleTiles,
	f *font.Font, t Translator, s *battle.State, body *BattleBody) error {
	sc := book.CJKScale
	bg, err := sprites.Get(town.Background.Archive, town.Background.Index)
	if err != nil {
		return err
	}
	drawScaled(dst, bg, 0, 0, sc)

	w := battle.FieldWindow
	shadow(dst, w.X*sc, w.Y*sc, w.Width*sc, w.Height*sc)
	fill(dst, w.X*sc, w.Y*sc, w.Width*sc, w.Height*sc, town.ColourBoxEdge)

	drawn, err := drawHDBattleField(dst, tiles, s, sc)
	if err != nil {
		return err
	}
	if !drawn {
		cx, cy := s.Camera()
		mounted := false
		if a, ok := s.ViewActor(); ok {
			mounted = a.Flag1E != 0
		}
		sight := s.Field.Visible(cx, cy, mounted)
		v := battle.FieldView
		for r := 0; r < battle.ViewRows; r++ {
			for c := 0; c < battle.ViewCols; c++ {
				row := clampField(cx - battle.ViewCentre.Row + r)
				col := clampField(cy - battle.ViewCentre.Col + c)
				centre := r == battle.ViewCentre.Row && c == battle.ViewCentre.Col
				img := tiles.Tile(battle.TileUnseen)
				if sight[r][c] || centre {
					tile := s.Field.At(row, col)
					if sprite := s.SpriteAt(row, col); sprite >= 0 {
						img = tiles.WithSprite(tile, sprite)
					} else {
						img = tiles.Tile(tile)
					}
				}
				drawScaled(dst, img, (v.X+c*battle.TileSide)*sc, (v.Y+r*battle.TileSide)*sc, sc)
			}
		}
	}
	cur := battle.FieldCursor
	frame(dst, cur.X*sc, cur.Y*sc, cur.Width*sc, cur.Height*sc, town.ColourSelected)
	if err := drawBattleTargetMarker(dst, sprites, tiles, s, sc); err != nil {
		return err
	}

	for _, box := range [2]struct{ X, Y, Width, Height int }{
		{battle.SheetBox.X, battle.SheetBox.Y, battle.SheetBox.Width, battle.SheetBox.Height},
		{battle.BodyBox.X, battle.BodyBox.Y, battle.BodyBox.Width, battle.BodyBox.Height},
	} {
		x, y, bw, bh := box.X*sc, box.Y*sc, box.Width*sc, box.Height*sc
		shadow(dst, x, y, bw, bh)
		fill(dst, x, y, bw, bh, town.ColourBoxEdge)
		fill(dst, x+1, y+1, bw-2, bh-2, town.ColourBoxFill)
	}

	if err := body.DrawScaled(dst, sprites, s, sc); err != nil {
		return err
	}
	if err := drawBattleSheetCJK(dst, sprites, f, t, s, sc); err != nil {
		return err
	}
	if err := drawBattleCommandPanelCJK(dst, sprites, f, t, s, sc); err != nil {
		return err
	}
	if err := drawBattleResultScaled(dst, sprites, s, sc); err != nil {
		return err
	}

	// 執行段：整條訊息區換成一張卷軸，圖示列被蓋掉（RE-089、RE-090）。
	if s.Spoil.SwapPending || s.Plan.Prompt == battle.PromptExecuting ||
		s.Plan.Prompt == battle.PromptFlee ||
		s.Plan.Prompt == battle.PromptPickUp ||
		s.Plan.Prompt == battle.PromptArea {
		box := battle.MessageBox
		scroll, err := sprites.Get(battle.MessageScroll.Archive, battle.MessageScroll.Index)
		if err != nil {
			return err
		}
		drawScaled(dst, scroll, box.X*sc, box.Y*sc, sc)
		drawBattleMessageCJK(dst, f, t, s.Exec.Text)
		return nil
	}
	return drawBattleIconsCJK(dst, sprites, s, sc)
}

func drawBattleMessageCJK(dst *ebiten.Image, f *font.Font, t Translator, lines []string) {
	area := battleCJKMessageArea()
	paragraph := joinCJKLines(lines, t)
	ink := battle.MessageInk
	if drawReadingSizedInk(dst, f, t, []string{paragraph}, area.Bounds, color.RGBA{ink[0], ink[1], ink[2], 255}) {
		return
	}
	for i, line := range wrapCJKParagraph(f, paragraph, area.Bounds.Dx()) {
		y := area.Bounds.Min.Y + i*area.Step
		drawBattleMessageText(dst, f, area.Bounds.Min.X, y, line)
	}
}

// BattleEncounterCJK 是中文模式的遭遇那一頁：同一份版面乘上倍率，訊息改用
// 中文字模。`lines` 已經是繪製端取出的譯文（任務遭遇走 KOLDATA 記錄 0xE9），
// 所以這裡不再查表。
func BattleEncounterCJK(dst *ebiten.Image, sprites Sprites, f *font.Font,
	t Translator, s *battle.State, lines []string) error {
	sc := book.CJKScale
	bg, err := sprites.Get(town.Background.Archive, town.Background.Index)
	if err != nil {
		return err
	}
	drawScaled(dst, bg, 0, 0, sc)

	c := battle.EncounterClear
	shadow(dst, c.X*sc, c.Y*sc, c.Width*sc, c.Height*sc)
	fill(dst, c.X*sc, c.Y*sc, c.Width*sc, c.Height*sc, battle.ColourFieldEdge)
	fill(dst, c.X*sc+1, c.Y*sc+1, c.Width*sc-2, c.Height*sc-2, town.ColourBoxFill)

	pic, err := sprites.Get(battle.MonsterArchive, s.Site.Monster)
	if err != nil {
		return err
	}
	for _, spot := range s.Spots() {
		drawScaled(dst, pic, spot[0]*sc, spot[1]*sc, sc)
	}

	box := battle.EncounterBox
	fill(dst, box.X*sc, box.Y*sc, box.Width*sc, box.Height*sc, town.ColourBoxFill)
	fr := battle.EncounterFrame
	frame(dst, fr.X*sc, fr.Y*sc, fr.Width*sc, fr.Height*sc, town.ColourBoxEdge)
	area := battleCJKEncounterArea()
	if !drawReadingSized(dst, f, t, lines, area.Bounds) {
		for i, line := range lines {
			cellInAt(dst, f, area.Bounds.Min.X, area.Bounds.Min.Y+i*area.Step, line, town.ColourText)
		}
	}

	icon, err := sprites.Get("KOLMPICS", town.IconSprite(town.IconSpacebar))
	if err != nil {
		return err
	}
	b := town.IconBar
	drawScaled(dst, icon, b.X*sc, (b.Y+1)*sc, sc)
	frame(dst, b.X*sc, b.Y*sc, b.Width*sc, b.Height*sc, town.ColourSelected)
	return nil
}

// BattleSpoilsCJK 畫中文模式的戰利品清單。戰場底層與英文 renderer 共用同一份狀態，
// 但清單本身直接在 960×600 畫布上畫中文字，避免把原版小字模放大後再當成中文頁。
// 原版沒有中文畫面；這裡只保留已知的框、列距、選中顏色與圖示覆蓋範圍。
func BattleSpoilsCJK(dst *ebiten.Image, sprites Sprites, tiles *BattleTiles,
	f *font.Font, t Translator, s *battle.State, title []town.Segment, body *BattleBody) error {
	if err := BattleFieldCJK(dst, sprites, tiles, f, t, s, body); err != nil {
		return err
	}
	sc := book.CJKScale
	b := battle.SpoilBox
	drawBattleBoxCJK(dst, b.X, b.Y, b.Width, b.Height, sc)
	drawBattleTitleCJK(dst, f, title, b.X, b.Width, sc)

	l := battle.SpoilList
	textX := l.Col * town.CellWidth
	safe := battleCJKListSafeWidth(b.X, b.Width, textX, sc)
	for i, line := range s.SpoilLines() {
		if s.Spoil.Phase == battle.SpoilPickItem {
			line = displayName(t, line)
		}
		y := l.Row + i*l.LineStep
		ink := town.ColourListIdle
		if i == s.Spoil.Cursor {
			ink = town.ColourText
		}
		drawBattleListTextCJK(dst, f, textX*sc, y*sc, line, safe, ink)
	}
	if s.Spoil.SwapPending {
		return nil
	}
	if s.Spoil.Phase == battle.SpoilPickItem {
		rows := s.SpoilLines()
		if i := s.Spoil.Cursor; i >= 0 && i < len(rows) {
			drawItemIcon(dst, sprites, rows[i], image.Rect(258*sc, 112*sc, 290*sc, 144*sc))
		}
	}
	return drawSpoilIconsCJK(dst, sprites, s, sc)
}

// BattleSpellListCJK 畫中文模式的法術／正負效果清單。rows 已由 internal/game 依狀態機
// 選好；法術名保持資料原文，正負效果文字則沿用已翻譯的 KOLDATA。
func BattleSpellListCJK(dst *ebiten.Image, sprites Sprites, tiles *BattleTiles,
	f *font.Font, t Translator, s *battle.State, title []town.Segment,
	rows []string, body *BattleBody) error {
	if err := BattleFieldCJK(dst, sprites, tiles, f, t, s, body); err != nil {
		return err
	}
	sc := book.CJKScale
	b := battle.SpellListBox
	drawBattleBoxCJK(dst, b.X, b.Y, b.Width, b.Height, sc)
	drawBattleTitleCJK(dst, f, title, b.X, b.Width, sc)

	l := battle.SpellListRows
	l.Row = s.SpellListRow()
	textX := l.Col * town.CellWidth
	safe := battleCJKListSafeWidth(b.X, b.Width, textX, sc)
	first, end := s.SpellListRange(len(rows))
	arrowX := l.ArrowCol * town.CellWidth
	if len(rows) > l.Visible {
		safe = min(safe, (arrowX-textX)*sc)
	}
	for i, row := range rows[first:end] {
		y := l.Row + i*l.LineStep
		ink := town.ColourListIdle
		if first+i == s.Plan.ListPick {
			ink = town.ColourSelected
		}
		drawBattleListTextCJK(dst, f, textX*sc, y*sc, row, safe, ink)
	}
	if len(rows) > l.Visible {
		a := town.ColourListArrow
		f.Draw(dst, arrowX*sc, l.Row*sc, "▲", a[0], a[1], a[2])
		f.Draw(dst, arrowX*sc, (l.Row+(l.Visible-1)*l.LineStep)*sc, "▼", a[0], a[1], a[2])
	}
	// SPEC-034：法術注解放在確認與返回右側。
	if p := s.Plan.ListPick; s.Plan.Prompt == battle.PromptSpell && p >= 0 && p < len(rows) {
		if gloss := spellGloss(t, rows[p]); gloss != "" {
			scroll, err := sprites.Get(battle.MessageScroll.Archive, battle.MessageScroll.Index)
			if err != nil {
				return err
			}
			paper, text := battleSpellGlossRects(sc)
			drawBattleSpellGlossScroll(dst, scroll, paper)
			clipped := ClipNativeText(dst, text)
			scrollTextCJK(clipped, f, text.Min.X, text.Min.Y, clip(f, rows[p]+"：", text.Dx()))
			scrollTextCJK(clipped, f, text.Min.X, text.Min.Y+battle.MessageArea.LineHeight*sc, clip(f, gloss, text.Dx()))
		}
	}
	return nil
}

func battleSpellGlossRects(scale int) (paper, text image.Rectangle) {
	bar, box, area := town.IconBar, battle.MessageBox, battle.MessageArea
	left := bar.X + bar.Step + bar.Width + town.CellWidth
	right := box.X + box.Width
	const textInset = 12
	paper = image.Rect(left*scale, box.Y*scale, right*scale, (box.Y+box.Height)*scale)
	text = image.Rect((left+textInset)*scale, area.Y*scale,
		(right-textInset)*scale, (area.Y+2*area.LineHeight)*scale)
	return paper, text
}

func drawBattleSpellGlossScroll(dst, scroll *ebiten.Image, rect image.Rectangle) {
	if n := activeHDUI; n != nil && dst == n.dst {
		h := n.h
		if h.sceneEvents != nil {
			if art, ok := h.sceneEvents.byRGB[h.fingerprint(scroll)]; ok && art.paper {
				scroll = art.paint
			}
		}
		rect = image.Rectangle{Min: rect.Min.Mul(2), Max: rect.Max.Mul(2)}
		n.paper, n.paperRect = true, rect
		h.drawHD(dst, scroll, rect)
		return
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(rect.Dx())/float64(scroll.Bounds().Dx()), float64(rect.Dy())/float64(scroll.Bounds().Dy()))
	op.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
	dst.DrawImage(scroll, &op)
}

// rewrapCJK 把一頁已依原版字元數斷好的訊息接回整句，再依中文字模的實際寬度
// 重新斷行。原版斷行以 byte 計（`sub_1C1BF`），一個中文字佔三個 byte，照用會
// 讓每行只剩十個字、卷軸右側大半空著。斷點若落在兩個英文字母之間，接回時補一
// 個空白；英文模式的軟換行也補空白，避免句尾標點黏住下一句。中文之間不補。
func rewrapCJK(f *font.Font, lines []string, t Translator, width int) []string {
	return wrapCJKParagraph(f, joinCJKLines(lines, t), width)
}

func joinCJKLines(lines []string, t Translator) string {
	joined := ""
	for _, line := range lines {
		line = t.T(line)
		if joined != "" && line != "" && (englishText(t) || isASCIIWord(lastRune(joined)) && isASCIIWord(firstRune(line))) {
			joined += " "
		}
		joined += line
	}
	if englishText(t) {
		// 現代排版接回所有格；原版訊息及320寬的呈現保持原樣。
		const suffix = " 's spell wears off!"
		if strings.HasSuffix(joined, suffix) {
			joined = strings.TrimSuffix(joined, suffix) + strings.TrimPrefix(suffix, " ")
		}
	}
	return joined
}

func wrapCJKParagraph(f *font.Font, paragraph string, width int) []string {
	var out []string
	rest := []rune(paragraph)
	for len(rest) > 0 {
		n := len(rest)
		for n > 1 {
			if w, _ := f.Measure(string(rest[:n])); w <= width {
				break
			}
			n--
		}
		// 不把英文單字切成兩半：往回找空白。
		if n < len(rest) && isASCIIWord(rest[n-1]) && isASCIIWord(rest[n]) {
			for k := n - 1; k > 0; k-- {
				if rest[k] == ' ' {
					n = k
					break
				}
			}
		}
		// 行首遇到句尾標點時，將前一字或拉丁單字一併移到下一行。
		if n < len(rest) && strings.ContainsRune(readingClosingPunctuation, rest[n]) {
			k := n - 1
			for k > 0 && strings.ContainsRune(readingClosingPunctuation, rest[k]) {
				k--
			}
			for k > 0 && isASCIIWord(rest[k]) && isASCIIWord(rest[k-1]) {
				k--
			}
			if k > 0 {
				n = k
			}
		}
		out = append(out, strings.TrimRight(string(rest[:n]), " "))
		rest = []rune(strings.TrimLeft(string(rest[n:]), " "))
	}
	return out
}

func isASCIIWord(r rune) bool {
	return r < 0x80 && (r == '\'' || r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z')
}

func lastRune(s string) rune {
	r := []rune(s)
	if len(r) == 0 {
		return 0
	}
	return r[len(r)-1]
}

func firstRune(s string) rune {
	for _, r := range s {
		return r
	}
	return 0
}

// scrollTextCJK 把一行字直接畫在羊皮紙卷軸上：墨色是黑色，不能像黑底面板那樣
// 先填 ColourBoxFill，否則整行會變成看不見字的黑塊。
func scrollTextCJK(dst *ebiten.Image, f *font.Font, x, y int, text string) {
	if text == "" {
		return
	}
	ink := battle.MessageInk
	f.Draw(dst, x, y, text, ink[0], ink[1], ink[2])
}

// drawBattleBoxCJK 與英文戰鬥框使用相同的投影、外框與內填色，只把座標乘上倍率。
func drawBattleBoxCJK(dst *ebiten.Image, x, y, width, height, scale int) {
	x, y, width, height = x*scale, y*scale, width*scale, height*scale
	shadow(dst, x, y, width, height)
	fill(dst, x, y, width, height, town.ColourBoxEdge)
	fill(dst, x+1, y+1, width-2, height-2, town.ColourBoxFill)
}

// battleCJKListSafeWidth 給固定列的文字安全矩形：框右側保留四個原版像素，
// 與英文法術游標框及戰利品內緣一致。
func battleCJKListSafeWidth(boxX, boxWidth, textX, scale int) int {
	return (boxX + boxWidth - 4 - textX) * scale
}

func drawBattleTitleCJK(dst *ebiten.Image, f *font.Font, title []town.Segment,
	boxX, boxWidth, scale int) {
	for _, seg := range title {
		x := seg.Col * town.CellWidth * scale
		y := seg.Row * scale
		safe := battleCJKListSafeWidth(boxX, boxWidth, seg.Col*town.CellWidth, scale)
		drawBattleListTextCJK(dst, f, x, y, seg.Text, safe, town.ColourText)
	}
}

func drawBattleListTextCJK(dst *ebiten.Image, f *font.Font,
	x, y int, text string, safe int, ink [3]uint8) {
	cellInAt(dst, f, x, y, clip(f, text, safe), ink)
}

// drawSpoilIconsCJK 清掉報獎勵卷軸所在的同一塊底圖，再放回 YES／U-TURN 圖示。
func drawSpoilIconsCJK(dst *ebiten.Image, sprites Sprites, s *battle.State, scale int) error {
	bg, err := sprites.Get(town.Background.Archive, town.Background.Index)
	if err != nil {
		return err
	}
	m := battle.MessageBox
	strip := image.Rect(m.X, m.Y, m.X+m.Width, m.Y+m.Height)
	drawScaled(dst, bg.SubImage(strip).(*ebiten.Image), m.X*scale, m.Y*scale, scale)

	b := town.IconBar
	for i, code := range battle.SpoilIcons {
		icon, err := sprites.Get("KOLMPICS", town.IconSprite(code))
		if err != nil {
			return err
		}
		x := (b.X + i*b.Step) * scale
		drawScaled(dst, icon, x, (b.Y+1)*scale, scale)
		ink := town.ColourIdle
		if i == s.Spoil.Icon {
			ink = town.ColourSelected
		}
		frame(dst, x, b.Y*scale, b.Width*scale, b.Height*scale, ink)
	}
	return nil
}

// drawBattleSheetCJK 是左上那一格的裝備欄。六列標籤走譯文，
// 物品值由 displayName 查顯示譯名；第六列是腰帶武器（SPEC-019）。
func drawBattleSheetCJK(dst *ebiten.Image, sprites Sprites, f *font.Font,
	t Translator, s *battle.State, sc int) error {
	d, show := s.EquipmentPanel()
	if !show {
		return nil
	}
	at := func(area BattleCJKTextArea, row int, value string) {
		x, y := area.Bounds.Min.X, area.Bounds.Min.Y+row*area.Step
		cellInAt(dst, f, x, y, value, town.ColourText)
	}
	if !d.Monster {
		at(battleCJKSheetText.name, 0, d.Name)
	}
	if d.Equipment {
		for i := 0; i < d.Count; i++ {
			at(battleCJKSheetText.labels, i, t.T(battle.EquipmentLabels[i]))
			at(battleCJKSheetText.values, i, displayName(t, d.Rows[i]))
		}
		if d.AmmunitionLabel != "" {
			at(battleCJKSheetText.ammunition, 0, fmt.Sprintf("%s%d", t.T(d.AmmunitionLabel), d.Ammunition))
		}
		return nil
	}
	archive, x, y := "CHARPICS", 56, 37
	if d.Monster {
		archive = "MONPICS"
	}
	var pic *ebiten.Image
	var err error
	if d.Monster {
		pic, err = sprites.Get(archive, d.Portrait)
	} else {
		pic, err = memberPortrait(sprites, d.Portrait, d.Picture)
	}
	if err != nil {
		return err
	}
	if pic == nil {
		return fmt.Errorf("%s 肖像 %d 缺少圖片", archive, d.Portrait)
	}
	if d.Monster {
		origin, err := MonsterSheetOrigin(pic.Bounds().Size())
		if err != nil {
			return err
		}
		x, y = origin.X, origin.Y
	}
	drawScaled(dst, pic, x*sc, y*sc, sc)
	return nil
}

// drawBattleCommandPanelCJK 是左下那一列命令圖示與它們的標籤。
func drawBattleCommandPanelCJK(dst *ebiten.Image, sprites Sprites, f *font.Font,
	t Translator, s *battle.State, sc int) error {
	for _, item := range s.CommandPanel() {
		pic, err := sprites.Get("KOLMPICS", item.Code+battle.IconOffset)
		if err != nil {
			return err
		}
		if pic == nil || pic.Bounds().Dx() != 24 || pic.Bounds().Dy() != 20 {
			return fmt.Errorf("命令圖示 %d 缺少 24×20 圖片", item.Code)
		}
		// 標籤在圖示上方一行。中文字高 18 而原版那一段只留 8×3 = 24 px，
		// 剛好放得下。
		cellInAt(dst, f, item.X*sc, (item.Y-8)*sc, t.T(item.Label), [3]uint8{255, 255, 255})
		drawScaled(dst, pic, item.X*sc, item.Y*sc, sc)
	}
	return nil
}

// drawBattleIconsCJK 是底下那一條圖示列，與英文版同一組位置乘上倍率。
func drawBattleIconsCJK(dst *ebiten.Image, sprites Sprites, s *battle.State, sc int) error {
	b := town.IconBar
	for i, code := range s.Plan.Bar {
		icon, err := sprites.Get("KOLMPICS", town.IconSprite(code))
		if err != nil {
			return err
		}
		x := (b.X + i*b.Step) * sc
		drawScaled(dst, icon, x, (b.Y+1)*sc, sc)
		c := town.ColourIdle
		if i == s.Plan.Selected {
			c = town.ColourSelected
		}
		// SPEC-010：一個原版邏輯像素的外框也等比放大，不能只放大矩形尺寸。
		for inset := 0; inset < sc; inset++ {
			frame(dst, x+inset, b.Y*sc+inset,
				b.Width*sc-2*inset, b.Height*sc-2*inset, c)
		}
	}
	return nil
}

var _ = ebiten.NewImage
