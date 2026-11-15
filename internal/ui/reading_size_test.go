package ui

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/wicanr2/kol-remake-cht/internal/font"
	"github.com/wicanr2/kol-remake-cht/internal/i18n"
	"image"
	"image/color"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestReadingSizeKeepsLongEnglishAndChineseInsidePanel(t *testing.T) {
	measure := func(s string, size float64) float64 { return float64(utf8.RuneCountInString(s)) * size }
	for _, c := range []struct {
		english bool
		lines   []string
	}{
		{true, []string{"A blacksmith offers a very long explanation about", "armor and equipment.", "", "Supercalifragilisticexpialidocious"}},
		{false, []string{"鐵匠正在解釋護甲與裝備的調整方法。", "目前的材料、裝備與隊伍狀態都必須保留。"}},
	} {
		for _, percent := range []int{80, 90, 100, 110, 125, 150} {
			lines, size, step := fitReading(c.lines, c.english, 18*float64(percent)/100, 180, 240, measure)
			if len(lines) == 0 || len(lines)*step > 240 {
				t.Fatal(percent, lines, size, step)
			}
			for _, line := range lines {
				if measure(line, size) > 180 {
					t.Fatal("超界", line)
				}
			}
			normalize := func(s string) string { return strings.Join(strings.Fields(s), "") }
			if normalize(strings.Join(lines, "")) != normalize(strings.Join(c.lines, "")) {
				t.Fatal("文字遺失", lines)
			}
		}
	}
}

type readingInkObserver struct{ inks []color.RGBA }

func (p *readingInkObserver) DrawFont(_ *ebiten.Image, _ *font.Font, _, _ int, text string, ink color.RGBA, _ *color.RGBA) (int, bool) {
	p.inks = append(p.inks, ink)
	return len([]rune(text)), true
}

func TestSizedReadingPreservesBlackInkOnWhiteScroll(t *testing.T) {
	f, err := font.Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	f.SetTextPercent(150)
	dst := ebiten.NewImage(420, 100)
	defer dst.Deallocate()
	p := &readingInkObserver{}
	old := activeHDUI
	activeHDUI = nil
	defer func() { activeHDUI = old }()
	err = font.WithPainter(p, func() error {
		if !drawReadingSizedInk(dst, f, i18n.English(), []string{"A wounded knight."}, image.Rect(10, 10, 410, 90), color.RGBA{0, 0, 0, 255}) {
			t.Fatal("未重排")
		}
		return nil
	})
	if err != nil || len(p.inks) == 0 {
		t.Fatal("沒有繪製文字", err)
	}
	for _, ink := range p.inks {
		if ink != (color.RGBA{0, 0, 0, 255}) {
			t.Fatal("紙面黑字被換成白字", ink)
		}
	}
}
