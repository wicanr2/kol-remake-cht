package ui

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/wicanr2/kol-remake-cht/internal/town"
	"image"
	"image/color"
)

type HDActionSource struct {
	HDPageSource
	Rect image.Rectangle
}
type hdActions struct {
	icons       map[string]*ebiten.Image
	sources     []HDPageSource
	spacebarRGB string
}

// AttachActions 接受已通過資產驗證的完整圖集，先驗完再替換子組。
func (h *HD) AttachActions(atlas image.Image, sources []HDActionSource) error {
	if atlas == nil || atlas.Bounds() != image.Rect(0, 0, 1296, 960) || len(sources) != 68 || h.pages == nil {
		return fmt.Errorf("HD動作圖示需要完整圖集與頁面")
	}
	ids := []int{}
	for _, span := range [][2]int{{3, 27}, {31, 31}, {36, 69}, {74, 81}} {
		for i := span[0]; i <= span[1]; i++ {
			ids = append(ids, i)
		}
	}
	seen := map[string]bool{}
	for i, s := range sources {
		x, y := i%9*144, i/9*120
		if s.Archive != "KOLMPICS" || s.Index != ids[i] || len(s.RGB) != 64 || seen[s.RGB] || s.Rect != image.Rect(x, y, x+144, y+120) {
			return fmt.Errorf("HD動作來源或矩形不符：第%d格", i)
		}
		seen[s.RGB] = true
	}
	pic := h.newPaint(atlas)
	a := &hdActions{icons: map[string]*ebiten.Image{}}
	for _, s := range sources {
		a.icons[s.RGB] = h.paintSubImage(pic, s.Rect)
		a.sources = append(a.sources, s.HDPageSource)
		if s.Index == town.IconSprite(town.IconSpacebar) {
			a.spacebarRGB = s.RGB
		}
	}
	h.actions = a
	h.pages.validated = false
	return nil
}

// 圖內的「空白」來自 hd_action_icons.js 第4圖。只替換已驗來源的文字內框，
// 不更動共用PNG、點擊範圍或中文畫面。矩形由該Canvas的平移、縮放與裁切得出。
func (h *HD) drawEnglishSpacebarLabel(dst *ebiten.Image, sourceRGB string, r image.Rectangle) {
	if h.actions == nil || sourceRGB != h.actions.spacebarRGB || !englishText(h.style.t) {
		return
	}
	x := func(v int) int { return r.Min.X + v*r.Dx()/144 }
	y := func(v int) int { return r.Min.Y + v*r.Dy()/120 }
	text := image.Rect(x(28), y(32), x(107), y(78))
	vector.DrawFilledRect(dst, float32(text.Min.X), float32(text.Min.Y), float32(text.Dx()), float32(text.Dy()), color.RGBA{48, 39, 43, 255}, false)
	h.style.label(dst, h.style.word("remake.command.space"), text, 20*float64(r.Dx())/144, hdGold, true)
}

func (h *HD) validateActions(sprites Sprites) error {
	if h.actions == nil {
		return nil
	}
	for _, s := range h.actions.sources {
		pic, err := sprites.Get(s.Archive, s.Index)
		if err != nil {
			return err
		}
		if pic.Bounds().Dx() != 24 || pic.Bounds().Dy() != 20 || h.fingerprint(pic) != s.RGB {
			return fmt.Errorf("HD動作第%d圖實際sprite不符", s.Index)
		}
	}
	return nil
}
