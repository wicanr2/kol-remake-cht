package ui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/wicanr2/kol-remake-cht/internal/battle"
	"github.com/wicanr2/kol-remake-cht/internal/font"
)

// BattleSheet 使用固定大小的文字安全區，保留外框與相鄰戰場。
type BattleSheet struct {
	canvas       *ebiten.Image
	NameFont     *font.Font
	commandLarge bool
}

func (p *BattleSheet) Draw(dst *ebiten.Image, sprites Sprites, f *font.Font, s *battle.State) error {
	d, show := s.EquipmentPanel()
	if !show {
		return nil
	}
	// RE-278：怪物肖像沒有文字輸出，沿用前一個人物框選出的字型。
	if !d.Monster {
		p.commandLarge = true
	}
	if d.Equipment {
		p.commandLarge = false
	}
	if p.canvas == nil {
		p.canvas = ebiten.NewImage(119, 73)
	}
	p.canvas.Clear()
	text := func(x, y int, value string) { f.Draw(p.canvas, x-17, y-3, strings.ToUpper(value), 255, 255, 255) }
	if !d.Monster {
		if err := p.drawName(d.Name); err != nil {
			return err
		}
	}
	if d.Equipment {
		for i := 0; i < d.Count; i++ {
			text(24, 24+6*i, battle.EquipmentLabels[i])
			text(40, 24+6*i, d.Rows[i])
		}
		if d.AmmunitionLabel != "" {
			text(24, 60, fmt.Sprintf("%s%d", d.AmmunitionLabel, d.Ammunition))
		}
	} else {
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
		w, h := pic.Bounds().Dx(), pic.Bounds().Dy()
		if d.Monster {
			origin, err := MonsterSheetOrigin(pic.Bounds().Size())
			if err != nil {
				return err
			}
			x, y = origin.X, origin.Y
		} else if w != 40 || h != 38 {
			return fmt.Errorf("CHARPICS %d 肖像尺寸須為 40×38", d.Portrait)
		}
		draw(p.canvas, pic, x-17, y-3)
	}
	draw(dst, p.canvas, 17, 3)
	return nil
}

func (p *BattleSheet) drawName(name string) error {
	const width, lineHeight = 112, 8
	f := p.NameFont
	if f == nil {
		return fmt.Errorf("戰鬥人物名稱缺少大字型")
	}
	rows := [2]string{name}
	if w, _ := f.Measure(name); w > width && f.Advance() > 0 {
		rows = splitBattleName(name, width/f.Advance())
	}
	for _, row := range rows {
		if w, h := f.Measure(row); w > width || h > lineHeight {
			return fmt.Errorf("戰鬥人物名稱超出文字安全區")
		}
	}
	for i, row := range rows {
		if row == "" {
			continue
		}
		if f.Draw(p.canvas, 24-17, 7-3+i*lineHeight, row, 255, 255, 255) != utf8.RuneCountInString(row) {
			return fmt.Errorf("戰鬥人物名稱含未涵蓋的字元")
		}
	}
	return nil
}

// splitBattleName 優先取兩列都放得下、且最靠近中點的詞間空格。
func splitBattleName(name string, cells int) [2]string {
	runes := []rune(name)
	mid := len(runes) / 2
	best := len(runes)
	left, right := mid, mid
	for i := max(1, len(runes)-cells-1); i <= min(cells, len(runes)-2); i++ {
		distance := max(i-mid, mid-i)
		if runes[i] == ' ' && distance < best {
			best = distance
			left, right = i, i+1
		}
	}
	return [2]string{string(runes[:left]), string(runes[right:])}
}
