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

func shopPreviewRect(scale int) image.Rectangle {
	box := town.DialogBox
	const size = 32
	right, top := box.X+box.Width-1, box.Y+1
	return image.Rect((right-size)*scale, top*scale, right*scale, (top+size)*scale)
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
	l := town.ServiceLayout
	b := l.Panel
	x, y, w, h := b.X*scale, b.Y*scale, b.Width*scale, b.Height*scale
	fill(dst, x, y, w, h, town.ColourBoxFill)
	frame(dst, x, y, w, h, town.ColourSheetHeader)
	f.Draw(dst, b.TextX*scale, l.TitleY*scale, in.Service.Title, 255, 255, 255)
	for i, text := range in.Service.Lines {
		f.Draw(dst, b.TextX*scale, (b.TextY+i*b.LineStep)*scale, text, 255, 255, 255)
	}
	if in.List != nil {
		for i, text := range in.List.Rows {
			c := town.ColourListIdle
			if i == in.List.Selected {
				c = town.ColourText
			}
			row := len(in.Service.Lines) + i
			f.Draw(dst, b.TextX*scale, (b.TextY+row*b.LineStep)*scale, text, c[0], c[1], c[2])
		}
	}
	if good := in.Service.Preview; good != nil {
		r := l.Preview
		drawItemIcon(dst, sprites, good.Name, image.Rect(r.X0*scale, r.Y0*scale, (r.X1+1)*scale, (r.Y1+1)*scale))
	}
	if scale == 1 {
		return drawIconBar(dst, sprites, in)
	}
	return drawIconBarCJK(dst, sprites, in)
}
