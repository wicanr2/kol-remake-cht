package ui

import (
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/wicanr2/kol-remake-cht/internal/font"
)

// wrapReading 保留段落，原資料中的軟換行可依實際字寬重新安排。
func wrapReading(lines []string, english bool, size, width float64, measure func(string, float64) float64) []string {
	sep := ""
	if english {
		sep = " "
	}
	var paragraphs []string
	part := []string{}
	flush := func() {
		if len(part) > 0 {
			paragraphs = append(paragraphs, strings.Join(part, sep))
			part = nil
		}
	}
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			flush()
			paragraphs = append(paragraphs, "")
		} else {
			part = append(part, strings.TrimSpace(line))
		}
	}
	flush()
	var out []string
	for _, paragraph := range paragraphs {
		if paragraph == "" {
			out = append(out, "")
			continue
		}
		words := strings.Fields(paragraph)
		if !english {
			words = nil
			for _, c := range paragraph {
				words = append(words, string(c))
			}
		}
		line := ""
		for _, word := range words {
			candidate := word
			if line != "" {
				candidate = line + sep + word
			}
			if line != "" && measure(candidate, size) > width {
				out = append(out, line)
				line = ""
				candidate = word
			}
			if measure(candidate, size) <= width {
				line = candidate
				continue
			}
			for _, c := range word {
				if line != "" && measure(line+string(c), size) > width {
					out = append(out, line)
					line = ""
				}
				line += string(c)
			}
		}
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func fitReading(lines []string, english bool, size, width, height float64, measure func(string, float64) float64) ([]string, float64, int) {
	for size >= 6 {
		wrapped := wrapReading(lines, english, size, width, measure)
		step := int(math.Ceil(size * 1.25))
		if len(wrapped)*step <= int(height) {
			return wrapped, size, step
		}
		size--
	}
	return nil, 0, 0
}

func drawReadingSized(dst *ebiten.Image, f *font.Font, t Translator, lines []string, r image.Rectangle) bool {
	return drawReadingSizedInk(dst, f, t, lines, r, color.RGBA{255, 255, 255, 255})
}

func drawReadingSizedInk(dst *ebiten.Image, f *font.Font, t Translator, lines []string, r image.Rectangle, ink color.RGBA) bool {
	if f.TextPercent() == 100 {
		return false
	}
	if activeHDUI != nil {
		n := activeHDUI
		safe := image.Rect(r.Min.X*2, r.Min.Y*2, r.Max.X*2, r.Max.Y*2)
		hdTextInk := hdInk
		if n.book || n.paper && safe.Min.In(n.paperRect) {
			hdTextInk = color.RGBA{48, 36, 29, 255}
		}
		return n.h.style.readingSizedInk(n.dst, lines, safe, hdTextInk)
	}
	measure := func(text string, size float64) float64 {
		w, _ := f.Measure(text)
		return float64(w) * size / float64(f.Height())
	}
	wrapped, size, step := fitReading(lines, englishText(t), float64(f.Height()*f.TextPercent())/100, float64(r.Dx()), float64(r.Dy()), measure)
	if size == 0 {
		return false
	}
	for i, line := range wrapped {
		if line == "" {
			continue
		}
		w, h := f.Measure(line)
		label := ebiten.NewImage(w, h)
		f.DrawBase(label, 0, 0, line, ink.R, ink.G, ink.B)
		var op ebiten.DrawImageOptions
		op.GeoM.Scale(size/float64(f.Height()), size/float64(f.Height()))
		op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y+i*step))
		op.Filter = ebiten.FilterLinear
		dst.DrawImage(label, &op)
	}
	return true
}

func (s *hdInterface) readingSized(dst *ebiten.Image, lines []string, r image.Rectangle) bool {
	return s.readingSizedInk(dst, lines, r, hdInk)
}

func (s *hdInterface) readingSizedInk(dst *ebiten.Image, lines []string, r image.Rectangle, ink color.RGBA) bool {
	if s.textFont == nil || s.textFont.TextPercent() == 100 {
		return false
	}
	wrapped, size, step := fitReading(lines, englishText(s.t), 34*float64(s.textFont.TextPercent())/100, float64(r.Dx()), float64(r.Dy()), s.measure)
	if size == 0 {
		return false
	}
	for i, line := range wrapped {
		s.labelExact(dst, line, image.Rect(r.Min.X, r.Min.Y+i*step, r.Max.X, r.Min.Y+(i+1)*step), size, ink, false)
	}
	return true
}
