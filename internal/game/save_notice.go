package game

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/wicanr2/kol-remake-cht/internal/ui"
)

var saveNotices = map[string][]string{
	"import":           {"remake.notice.import.1", "remake.notice.import.2", "remake.notice.import.3", "remake.notice.import.4", "remake.notice.continue"},
	"create":           {"remake.notice.create", "remake.notice.path", "remake.notice.retry"},
	"delete":           {"remake.notice.delete", "remake.notice.party", "remake.notice.path", "remake.notice.continue"},
	"full":             {"remake.notice.full", "remake.notice.continue"},
	"music":            {"remake.notice.music"},
	"art":              {"remake.notice.art"},
	"round-start":      {"remake.notice.round_start", "remake.notice.continue"},
	"round-saved":      {"remake.notice.round_saved", "remake.notice.continue"},
	"round-error":      {"remake.notice.round_error", "remake.notice.path", "remake.notice.continue"},
	"round-read-error": {"remake.notice.round_read_error", "remake.notice.continue"},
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
	lineHeight, gap, left, top := 22, 8, 24, 32
	if g.cjk == nil {
		lineHeight, gap, left, top = 12, 4, 16, 16
	}
	width, height := dst.Bounds().Dx(), dst.Bounds().Dy()
	if ui.NativeRendering(dst) {
		width /= 2
		height /= 2
	}
	safe := image.Rect(left, top, width-left, height-left)
	ui.DrawNoticeText(dst, f, g.interfaceStrings, g.notice, safe, lineHeight, gap)
}
