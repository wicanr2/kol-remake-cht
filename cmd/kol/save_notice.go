package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/wicanr2/kol-remake-cht/internal/ui"
	"image/color"
)

var saveNotices = map[string][]string{
	"import": {"remake.notice.import.1", "remake.notice.import.2", "remake.notice.import.3", "remake.notice.import.4", "remake.notice.continue"},
	"create": {"remake.notice.create", "remake.notice.path", "remake.notice.retry"},
	"delete": {"remake.notice.delete", "remake.notice.party", "remake.notice.path", "remake.notice.continue"},
	"full":   {"remake.notice.full", "remake.notice.continue"},
	"music":  {"remake.notice.music"},
	"art":    {"remake.notice.art"},
}

func (g *game) saveNotice(kind string) []string {
	g.noticeKind = kind
	var lines []string
	for _, key := range saveNotices[kind] {
		lines = append(lines, g.interfaceText(key))
	}
	return lines
}

func (g *game) drawNotice(dst *ebiten.Image) {
	dst.Fill(color.RGBA{A: 255})
	f := g.cjk
	if f == nil {
		f = g.large
	}
	if f == nil {
		return
	}
	// 留出四邊安全範圍；長錯誤訊息逐列換行，不讓檔案路徑蓋過提示。
	cell, lineHeight, gap, left, top := 16, 22, 8, 24, 32
	if g.cjk == nil {
		cell, lineHeight, gap, left, top = 8, 12, 4, 16, 16
	}
	width, height := dst.Bounds().Dx(), dst.Bounds().Dy()
	if ui.NativeRendering(dst) {
		width /= 2
		height /= 2
	}
	columns := (width - 2*left) / cell
	if columns < 1 {
		return
	}
	y := top
	for _, line := range g.notice {
		runes := []rune(line)
		for len(runes) > 0 && y+cell < height-left {
			n := len(runes)
			if n > columns {
				n = columns
			}
			f.Draw(dst, left, y, string(runes[:n]), 255, 255, 255)
			runes = runes[n:]
			y += lineHeight
		}
		y += gap
	}
}
