package ui

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/wicanr2/kol-remake-cht/internal/portrait"

	"github.com/wicanr2/kol-remake-cht/internal/font"
	"github.com/wicanr2/kol-remake-cht/internal/town"
)

// drawItemPage 畫資料頁上的物品那一頁（`sub_16986`，RE-127）。完整清單層與選中後
// 的明細層是兩個原版分支：選中後先以 `sub_1103F(0)` 蓋整頁，再畫明細框。
//
// 清單那十七列落在分隔線右邊的窄欄裡（字格欄 32 ＝ x 256），寬度剛好六個字元。
// 沒有反白的列是青色（EGA 索引 3）、選中的是白色（0x0F）。
func drawItemPage(dst *ebiten.Image, sprites Sprites, small, large *font.Font,
	p *town.ItemPage, party []town.Member, wild bool) error {
	l := town.ItemPageLayout
	interactionBase := itemPageUsesInteractionBase(p)

	// 兩個分支都先以 `sub_1103F(0)` 對應的整頁底圖覆蓋目前畫布。
	if err := drawSheetPageFull(dst, sprites); err != nil {
		return err
	}

	// SPEC-031第17節／RE-232：確認等待保留上方隊伍肖像。
	if p.GiftConfirm {
		if err := drawPartySlots(dst, sprites, small, party); err != nil {
			return err
		}
	}
	if !interactionBase {
		// 完整清單層才畫木屋背板、立繪、右欄、外框、分隔線、清單與小框。
		if err := drawSheetPageBack(dst, sprites, wild); err != nil {
			return err
		}

		// 左邊那個人：一層一層貼上去，順序就是原版畫的順序（RE-126）。
		// X 與寬的單位是 byte 欄，所以乘八才是像素。
		for _, piece := range p.Figure {
			pic, err := pieceImage(sprites, piece)
			if err != nil {
				return err
			}
			draw(dst, pic, piece.X*PixelsPerByte, piece.Y)
		}
		// 在框線之前保留背景／立繪的原生欄，供原版快取位元修改使用。
		edge, err := itemEdgeSource(dst, p)
		if err != nil {
			return err
		}

		fill(dst, l.RightPane.X0, l.RightPane.Y0,
			l.RightPane.Width(), l.RightPane.Height(), town.ColourBoxFill)
		frame(dst, l.Frame.X0, l.Frame.Y0, l.Frame.Width(), l.Frame.Height(),
			town.ColourSheetFrame)
		fill(dst, l.Divider.X0, l.Divider.Y0,
			l.Divider.Width(), l.Divider.Height(), town.ColourSheetFrame)
		// 框畫完投一次影（`sub_1B7E9(0x0F, 2, 0x131, 0x9C, 3)`）：右邊與下面各一條
		// 四像素寬的黑帶。
		shadow(dst, l.Frame.X0, l.Frame.Y0, l.Frame.Width(), l.Frame.Height())
		if edge != nil {
			drawRestoredItemEdge(dst, edge, p)
		}

		for i, row := range p.Rows {
			colour := town.ColourListIdle
			if i == p.Selected {
				colour = town.ColourText
			}
			cellIn(dst, large, l.ListCol, l.ListRow+i*l.ListStep, row, colour)
		}

		// 清單移動時左上角那個小框（`sub_16D0B`）：三行——部位名稱加冒號、那件東西的
		// 名字、骰式與重量。重量靠右，位數少就往右挪。
		if m := p.Mark; m != nil {
			fill(dst, m.X+1, m.Y+1, town.MarkWidth-1, town.MarkHeight-1,
				town.ColourBoxFill)
			frame(dst, m.X, m.Y, town.MarkWidth+1, town.MarkHeight+1,
				town.ColourSheetHeader)
			// `sub_1BA9D` 是三件事的複合：填內部（`sub_1B779`）、畫框（`sub_1B6DC`）、
			// **再投影**（`sub_1B7E9`）。用它畫的每一個框都自帶那一圈四像素的黑帶。
			shadow(dst, m.X, m.Y, town.MarkWidth+1, town.MarkHeight+1)
			col := m.X/small.Advance() + 1
			row := m.Y + town.MarkTextTop
			cell(dst, small, col, row, m.Slot)
			if m.Name != "" {
				cell(dst, small, col, row+town.MarkLineStep, m.Name)
				third := row + 2*town.MarkLineStep
				cell(dst, small, col, third, m.Dice)
				if m.Skill != "" {
					cell(dst, small, m.SkillX()/small.Advance(), third, m.Skill)
				}
				w := col + town.MarkWeightCol - 1
				if m.Weight < 100 {
					w++
				}
				if m.Weight < 10 {
					w++
				}
				cell(dst, small, w, third, fmt.Sprintf("%d", m.Weight))
			}
		}
	}

	// 明細、空格那幾句與動作做完那一句都畫在左邊那一框裡。
	if p.Detail == nil && len(p.Message) == 0 && len(p.Note) == 0 {
		return nil
	}
	// 明細框是 `sub_1BA9D` 畫的複合框：填色、框線、再投影（`sub_1B7E9`）。
	// 右緣與下緣各自延伸四像素，與原版 `0x1BAF1` 的呼叫順序一致。
	fill(dst, l.Detail.X0+1, l.Detail.Y0+1,
		l.Detail.Width()-2, l.Detail.Height()-2, town.ColourBoxFill)
	frame(dst, l.Detail.X0, l.Detail.Y0, l.Detail.Width(), l.Detail.Height(),
		town.ColourSheetHeader)
	shadow(dst, l.Detail.X0, l.Detail.Y0, l.Detail.Width(), l.Detail.Height())
	// 明細那幾段使用商店 `sub_153FF` 的模式 8 大字模（`book-large`，RE-075）。
	// frame-072 量得第一段字形從 y=66 起；`goodDetail` 的第一段原始列是 102，
	// 以對話框文字列 86 換算時，這一頁的文字基準是 50（明細框頂端往下 8 px）。
	// 這個垂直平移已由 frame-072 的像素列與字模高度交叉確認，不再沿用原先
	// 以 `small` 字模和框內 2 px 起點作的強推論。
	f := large
	dc := (l.Detail.X0 + 2) / f.Advance()
	dr := l.Detail.Y0 - 8
	sc := (town.DialogBox.TextX) / f.Advance()
	sr := town.DialogBox.TextY
	// 動作做完那一句蓋在明細上面（原版是整頁重畫再印，效果相同）。
	if len(p.Note) > 0 {
		for i, line := range p.Note {
			cell(dst, f, dc, dr+i*town.LineStep, line)
		}
		if p.Giving {
			for i, m := range party {
				cell(dst, f, dc, dr+(i+2)*town.LineStep,
					fmt.Sprintf("%d %s", i+1, m.Name))
			}
		}
		return nil
	}
	if p.Detail != nil {
		if p.Preview != nil {
			// SPEC-046：320×200 的明細小圖在右上角，底緣貼齊欄位的起點。
			drawItemIcon(dst, sprites, p.Preview.Name, image.Rect(233, 59, 256, 82))
		}
		for _, seg := range p.Detail {
			cell(dst, f, seg.Col-sc+dc, seg.Row-sr+dr, seg.Text)
		}
		message := p.DropMessage
		if p.GiftConfirm {
			message = p.GiftMessage
		}
		if len(message) > 0 {
			r := l.DropMessage
			fill(dst, r.X0+1, r.Y0+1, r.Width()-2, r.Height()-2, town.ColourBoxFill)
			frame(dst, r.X0, r.Y0, r.Width(), r.Height(), town.ColourSheetHeader)
			shadow(dst, r.X0, r.Y0, r.Width(), r.Height())
			for i, line := range message {
				cell(dst, f, l.DropTextCol, l.DropTextRow+i*town.LineStep, line)
			}
		}
		return nil
	}
	// 空格訊息由sub_16986另設字格欄8、像素列76，不用模式8明細基準。
	for i, line := range p.Message {
		cell(dst, f, 8, 76+i*town.LineStep, line)
	}
	return nil
}

// itemPageUsesInteractionBase mirrors the split in `sub_16986`: a selected item or
// item-page message starts from `sub_1103F(0)` rather than the complete list layer.
// The state fields are the existing typed-data mapping; this helper only selects the
// rendering layer and does not alter item actions or persistence.
func itemPageUsesInteractionBase(p *town.ItemPage) bool {
	return p.Acting || p.Detail != nil || len(p.Message) > 0
}

// PixelsPerByte 是 EGA 平面模式一個 byte 橫跨幾個像素。立繪的版面表用 byte 欄
// 當水平單位（RE-126）。
const PixelsPerByte = 8

// cellIn 與 cell 相同，但可以指定顏色——清單靠它區分反白與沒反白的列。
func cellIn(dst *ebiten.Image, f *font.Font, col, row int, s string, c [3]uint8) {
	if s == "" {
		return
	}
	x := col * f.Advance()
	fill(dst, x, row, len([]rune(s))*f.Advance(), f.Height(), town.ColourBoxFill)
	f.Draw(dst, x, row, s, c[0], c[1], c[2])
}

// drawPartyPage 畫隊伍立繪那一頁（`sub_18D61`，RE-126）：整頁清成黑、畫一圈框，
// 再把六個人由後往前貼上去。
func drawPartyPage(dst *ebiten.Image, sprites Sprites, pieces []portrait.Piece, wild bool) error {
	r := town.PartyPageFrame
	if err := drawSheetPageFull(dst, sprites); err != nil {
		return err
	}
	if err := drawSheetPageBack(dst, sprites, wild); err != nil {
		return err
	}
	frame(dst, r.X0, r.Y0, r.Width(), r.Height(), town.ColourSheetFrame)
	// 同物品那一頁：框之後投一次影（`sub_18F21`）。
	shadow(dst, r.X0, r.Y0, r.Width(), r.Height())
	for _, piece := range pieces {
		pic, err := pieceImage(sprites, piece)
		if err != nil {
			return err
		}
		draw(dst, pic, piece.X*PixelsPerByte, piece.Y)
	}
	return nil
}

// drawSheetPageFull 畫這兩頁最先蓋上去的那一張整頁圖（`sub_1103F(0)`）。它蓋掉
// 整個旅店畫面，連頂端的隊員格都不留。
func drawSheetPageFull(dst *ebiten.Image, sprites Sprites) error {
	pic, err := sprites.Get(town.Background.Archive, town.Background.Index)
	if err != nil {
		return err
	}
	draw(dst, pic, 0, 0)
	return nil
}

// drawSheetPageBack 畫資料頁那兩頁的背景（`sub_1103F(0x21)` 與 `(0x64)`，RE-127）：
// 一間木屋的內裝，上下兩張各貼一次；在野外打開時換成第 4 張整張（RE-150）。
func drawSheetPageBack(dst *ebiten.Image, sprites Sprites, wild bool) error {
	b := town.SheetPageBack
	for _, c := range town.SheetPageBackPieces(wild) {
		pic, err := sprites.Get(b.Archive, c.Index)
		if err != nil {
			return err
		}
		draw(dst, pic, b.X, c.Y)
	}
	return nil
}
