package ui

import (
	"slices"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/wicanr2/kol-remake-cht/internal/font"
)

func TestLegacyBattleSheetDrawsLongNameOnTwoRows(t *testing.T) {
	f, err := font.Load("../../assets/original-derived-png/fonts", "book-large")
	if err != nil {
		t.Fatal(err)
	}
	p := &BattleSheet{canvas: ebiten.NewImage(119, 73), NameFont: f}
	defer p.canvas.Deallocate()
	old := font.DrawObserver
	defer func() { font.DrawObserver = old }()
	for _, c := range []struct {
		name string
		want []string
	}{
		{"Poontang", []string{"Poontang"}},
		{strings.Repeat("W", 14), []string{strings.Repeat("W", 14)}},
		{strings.Repeat("W", 15), []string{"WWWWWWW", "WWWWWWWW"}},
		{strings.Repeat("W", 16), []string{"WWWWWWWW", "WWWWWWWW"}},
		{"Anne Marie Woods", []string{"Anne Marie", "Woods"}},
		{strings.Repeat(" ", 15) + "W", []string{strings.Repeat(" ", 8), "      W"}},
		{strings.Repeat("W", 15) + " ", []string{"WWWWWWWW", "WWWWWWW "}},
	} {
		var drawn []string
		font.DrawObserver = func(_, row string) { drawn = append(drawn, row) }
		if err := p.drawName(c.name); err != nil {
			t.Errorf("%q: %v", c.name, err)
			continue
		}
		if !slices.Equal(drawn, c.want) {
			t.Errorf("%q drew %q, want %q", c.name, drawn, c.want)
		}
	}
}
