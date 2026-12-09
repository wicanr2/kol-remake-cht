package ui

import (
	"image"
	"image/color"
	"reflect"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/wicanr2/kol-remake-cht/internal/book"
	"github.com/wicanr2/kol-remake-cht/internal/font"
	"github.com/wicanr2/kol-remake-cht/internal/town"
)

type spellHeadingPositions map[string]image.Point

func (p spellHeadingPositions) DrawFont(_ *ebiten.Image, _ *font.Font, x, y int, text string, _ color.RGBA, _ *color.RGBA) (int, bool) {
	p[text] = image.Pt(x, y)
	return 0, true
}

func TestModernEnglishSpellHeadingsAlignWithColumns(t *testing.T) {
	bank, err := town.LoadUIText("../../assets/original-derived-data/ui-text.json")
	if err != nil {
		t.Fatal(err)
	}
	page := &town.SpellEditPage{Labels: bank.Segments(town.BankUI, town.SpellTitleRecord)}
	dst := ebiten.NewImage(320*book.CJKScale, 200*book.CJKScale)
	defer dst.Deallocate()
	bg := ebiten.NewImage(320, 200)
	defer bg.Deallocate()
	positions := make(spellHeadingPositions)
	if err := font.WithPainter(positions, func() error {
		return drawSpellEditCJK(dst, promptSprites{bg}, &font.Font{}, nil, page)
	}); err != nil {
		t.Fatal(err)
	}
	want := spellHeadingPositions{
		"CLASS": {X: 264, Y: 162}, "SUBCLASS": {X: 552, Y: 162},
		"STAT": {X: 168, Y: 312}, "RANGE": {X: 432, Y: 312},
		"DUR": {X: 576, Y: 312}, "DMG": {X: 696, Y: 312},
		"Adventure Point Cost..": {X: 168, Y: 390}, "Gold Crown Cost.......": {X: 168, Y: 414},
	}
	if !reflect.DeepEqual(positions, want) {
		t.Fatalf("heading positions %v, want %v", positions, want)
	}
}
