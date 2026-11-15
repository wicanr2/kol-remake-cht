package ui

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/wicanr2/kol-remake-cht/internal/font"
	"github.com/wicanr2/kol-remake-cht/internal/town"
)

type itemIconSprites interface {
	ItemIcon(string, bool) (*ebiten.Image, bool)
}

func drawItemIcon(dst *ebiten.Image, sprites Sprites, name string, rect image.Rectangle) {
	if name == "" {
		return
	}
	icons, ok := sprites.(itemIconSprites)
	if !ok {
		return
	}
	hd := activeHDUI != nil && dst == activeHDUI.dst
	pic, _ := icons.ItemIcon(name, hd)
	if pic == nil {
		return
	}
	if hd {
		rect = image.Rect(rect.Min.X*2, rect.Min.Y*2, rect.Max.X*2, rect.Max.Y*2)
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(rect.Dx())/float64(pic.Bounds().Dx()), float64(rect.Dy())/float64(pic.Bounds().Dy()))
	op.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
	op.Filter = ebiten.FilterNearest
	if hd {
		op.Filter = ebiten.FilterLinear
	}
	dst.DrawImage(pic, &op)
}

// 新服務沿既有隊伍、圖示列與文字引擎，圖像放在獨立安全區。
func drawServicePage(dst *ebiten.Image, sprites Sprites, f *font.Font, in *town.Inn, scale int) error {
	bg, err := sprites.Get(town.Background.Archive, town.Background.Index)
	if err != nil {
		return err
	}
	drawScaled(dst, bg, 0, 0, scale)
	if scale == 1 {
		if err := drawPartySlots(dst, sprites, f, in.Party); err != nil {
			return err
		}
	} else {
		if err := drawCJKPartySlots(dst, sprites, f, in.Party); err != nil {
			return err
		}
	}
	x, y, w, h := 12*scale, 60*scale, 296*scale, 108*scale
	fill(dst, x, y, w, h, town.ColourBoxFill)
	frame(dst, x, y, w, h, town.ColourSheetHeader)
	f.Draw(dst, 20*scale, 64*scale, in.Service.Title, 255, 255, 255)
	line := 0
	for _, text := range in.Service.Lines {
		f.Draw(dst, 20*scale, (78+line*10)*scale, text, 255, 255, 255)
		line++
	}
	if in.List != nil {
		for i, text := range in.List.Rows {
			c := town.ColourListIdle
			if i == in.List.Selected {
				c = town.ColourText
			}
			f.Draw(dst, 20*scale, (78+(line+i)*10)*scale, text, c[0], c[1], c[2])
		}
	}
	if good := in.Service.Preview; good != nil {
		drawItemIcon(dst, sprites, good.Name, image.Rect(258*scale, 100*scale, 298*scale, 140*scale))
	}
	if scale == 1 {
		return drawIconBar(dst, sprites, in)
	}
	return drawIconBarCJK(dst, sprites, in)
}
