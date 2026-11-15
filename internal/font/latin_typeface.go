package font

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
)

// LatinTypeface uses the existing PNG font format with explicit baseline metrics.
// It changes presentation only; missing glyphs retain the current face.
type LatinTypeface struct {
	face                 *Font
	em, baseline, origin int
	missing              map[rune]bool
}

func (f *Font) SetLatinTypeface(face *Font, em, baseline, origin int) error {
	if face == nil {
		f.latinTypeface = nil
		return nil
	}
	if face == f || face.latinTypeface != nil || em <= 0 || baseline < 0 || baseline > face.Height() || origin < 0 || origin >= face.meta.Cell.Width {
		return fmt.Errorf("invalid Latin font metrics")
	}
	for ch, g := range face.mapped {
		advance := g.Advance
		if advance == 0 {
			advance = face.meta.Advance
		}
		if ch >= 0x2e80 || advance <= 0 || advance > face.meta.Cell.Width || g.SheetColumn < 0 || g.SheetRow < 0 ||
			(g.SheetColumn+1)*face.meta.Cell.Width > face.meta.Sheet.Width || (g.SheetRow+1)*face.Height() > face.meta.Sheet.Height {
			return fmt.Errorf("invalid Latin glyph: %U", ch)
		}
	}
	for ch := rune(' '); ch <= 'z'; ch++ {
		if !face.HasRune(ch) {
			return fmt.Errorf("Latin font missing %U", ch)
		}
	}
	f.latinTypeface = &LatinTypeface{face: face, em: em, baseline: baseline, origin: origin, missing: map[rune]bool{}}
	return nil
}

func (f *Font) HasLatinTypeface() bool { return f != nil && f.latinTypeface != nil }

func (f *Font) LatinAdvance(ch rune, size float64) (float64, bool) {
	if f == nil || f.latinTypeface == nil || ch < ' ' || ch >= 0x2e80 {
		return 0, false
	}
	t := f.latinTypeface
	if !t.face.HasRune(ch) {
		if !t.missing[ch] {
			fmt.Fprintf(os.Stderr, "font fallback face=%s codepoint=%U\n", t.face.meta.Name, ch)
			t.missing[ch] = true
		}
		return 0, false
	}
	return float64(t.face.advance(ch)) * size / float64(t.em), true
}

func (f *Font) latinWidth(ch rune) (int, bool) {
	w, ok := f.LatinAdvance(ch, float64(f.meta.Cell.Width))
	return int(math.Ceil(w)), ok
}

func (f *Font) drawLatin(dst *ebiten.Image, ch rune, x, y, size float64, ink color.RGBA, clip image.Rectangle) bool {
	if _, ok := f.LatinAdvance(ch, size); !ok {
		return false
	}
	t := f.latinTypeface
	glyph, ok := t.face.glyph(ch)
	if !ok {
		return false
	}
	scale := size / float64(t.em)
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x-float64(t.origin)*scale, y+size*.88-float64(t.baseline)*scale)
	op.Filter = ebiten.FilterLinear
	op.ColorScale.ScaleWithColor(ink)
	clip = clip.Intersect(dst.Bounds())
	if !clip.Empty() {
		dst.SubImage(clip).(*ebiten.Image).DrawImage(glyph, &op)
	}
	return true
}
