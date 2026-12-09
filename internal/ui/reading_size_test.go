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

func TestReadingWrapKeepsChineseClosingPunctuationWithItsText(t *testing.T) {
	measure := func(s string, size float64) float64 { return float64(utf8.RuneCountInString(s)) * size }
	lines := wrapReading([]string{"抱著一線希望，走近石牆。」"}, false, 1, 6, measure)
	if got := strings.Join(lines, "|"); got != "抱著一線希|望，走近石|牆。」" {
		t.Fatalf("繁中段落斷行錯誤：%q", got)
	}
}

func TestReadingWrapKeepsLatinWordsInMixedDialogue(t *testing.T) {
	measure := func(s string, size float64) float64 { return float64(utf8.RuneCountInString(s)) * size }
	lines := wrapReading([]string{"找那戰士之魂，說 Scalfeth。」"}, false, 1, 13, measure)
	if got := strings.Join(lines, "|"); got != "找那戰士之魂，說 |Scalfeth。」" {
		t.Fatalf("繁中對話的英文暗語被切開：%q", got)
	}
}

func TestNoticeLayoutKeepsWordsParagraphsAndMargins(t *testing.T) {
	bounds := image.Rect(24, 32, 264, 260)
	measure := func(text string, size float64) float64 {
		return float64(utf8.RuneCountInString(text)) * size / 2
	}
	source := []string{"Save with the first party member at the start of a round.", "Press any key to continue."}
	rows, size, height := fitNotice(source, true, bounds, 24, 16, 22, 8, measure)
	if size != 24 || height != 33 || len(rows) < 4 {
		t.Fatalf("notice layout = %+v, %v, %v", rows, size, height)
	}
	var got []string
	gaps := 0
	for i, row := range rows {
		got = append(got, strings.Fields(row.text)...)
		if row.y < bounds.Min.Y || row.y+height > bounds.Max.Y ||
			measure(row.text, size) > float64(bounds.Dx()) {
			t.Fatal("notice left its safe area", row)
		}
		if i > 0 && row.y-rows[i-1].y == height+8 {
			gaps++
		}
	}
	if strings.Join(got, " ") != strings.Join(source, " ") || gaps != 1 {
		t.Fatalf("notice split a word or lost the paragraph gap: %+v", rows)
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
