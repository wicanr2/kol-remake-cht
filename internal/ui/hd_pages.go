package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/wicanr2/kol-remake-cht/internal/bitmapedit"
	"github.com/wicanr2/kol-remake-cht/internal/book"
	"github.com/wicanr2/kol-remake-cht/internal/font"
)

type HDPageSource struct {
	Archive string
	Index   int
	RGB     string
}
type hdPages struct {
	backgroundCrops    map[image.Rectangle]*ebiten.Image
	backgroundCropKeys map[image.Rectangle]string
	book               *ebiten.Image
	scroll             *ebiten.Image
	scrollKey          string
	portraits          map[string]*ebiten.Image
	books              map[string]int
	background         string
	backgroundImage    *ebiten.Image
	icons              map[string]*ebiten.Image
	sources            []HDPageSource
	validated          bool
	npcMountSizes      map[string]image.Point
	editorImage        *ebiten.Image
	editorPixels       bitmapedit.Bitmap
}
type hdNativeRender struct {
	clips     map[*ebiten.Image]image.Rectangle
	h         *HD
	dst       *ebiten.Image
	book      bool
	paper     bool
	paperRect image.Rectangle
	err       error
}

var activeHDUI *hdNativeRender

func (h *HD) AttachPages(book image.Image, portraits map[string]image.Image, books map[string]int, background string, sources []HDPageSource) {
	p := &hdPages{book: h.newPaint(book), portraits: map[string]*ebiten.Image{}, books: books, background: background, icons: map[string]*ebiten.Image{}, sources: sources}
	for key, pic := range portraits {
		p.portraits[key] = h.newPaint(pic)
	}
	h.pages = p
}

func (h *HD) AttachScroll(pic image.Image, source HDPageSource) {
	h.pages.scroll = h.newPaint(pic)
	h.pages.scrollKey = source.RGB
	h.pages.sources = append(h.pages.sources, source)
	h.pages.validated = false
}

// ValidatePageSources 在繪圖環境就緒後，先核對實際PNG圖號及RGB指紋。
func (h *HD) ValidatePageSources(sprites Sprites) error {
	p := h.pages
	if p == nil || p.validated {
		return nil
	}
	for _, source := range p.sources {
		pic, err := sprites.Get(source.Archive, source.Index)
		if err != nil {
			return err
		}
		if source.RGB == p.background {
			p.backgroundImage = pic
		}
		if h.fingerprint(pic) != source.RGB {
			return fmt.Errorf("HD頁面來源%s第%d圖指紋不符", source.Archive, source.Index)
		}
		if h.motion != nil {
			if size, ok := h.motion.sourceSizes[source.RGB]; ok && pic.Bounds().Size() != size {
				return fmt.Errorf("HD動畫實際來源尺寸不符")
			}
		}
		if h.sceneEvents != nil {
			if art, ok := h.sceneEvents.byRGB[source.RGB]; ok && pic.Bounds().Size() != art.size {
				return fmt.Errorf("HD事件來源實際尺寸不符")
			}
		}
		if size, ok := p.npcMountSizes[source.RGB]; ok && pic.Bounds().Size() != size {
			return fmt.Errorf("HD NPC與坐騎來源%s第%d圖實際尺寸不符", source.Archive, source.Index)
		}
		if source.Archive == "MONPICS" && h.monsters != nil &&
			(source.Index < 0 || source.Index >= 32 || pic.Bounds().Size() != h.monsters.pictures[source.Index].size) {
			return fmt.Errorf("HD怪物來源實際尺寸不符")
		}
		if h.facades != nil {
			if _, ok := h.facades.pictures[townFacadeID(source.Archive, source.Index)]; ok && pic.Bounds().Size() != image.Pt(192, 96) {
				return fmt.Errorf("HD城鎮門面來源實際尺寸不符")
			}
		}
		if h.equipment != nil {
			if size, ok := h.equipment.SourceSizes[fmt.Sprintf("%s:%d", source.Archive, source.Index)]; ok &&
				(pic.Bounds().Dx() != size[0] || pic.Bounds().Dy() != size[1]) {
				return fmt.Errorf("HD裝備來源%s第%d圖實際尺寸不符", source.Archive, source.Index)
			}
		}
		if h.crests != nil && source.Index == 0 {
			if _, ok := h.crests.pictures[source.Archive]; ok && pic.Bounds().Size() != image.Pt(56, 57) {
				return fmt.Errorf("HD七城徽章來源實際尺寸不符")
			}
		}
		if source.Archive == "CHARPICS" && (pic.Bounds().Dx() != 40 || pic.Bounds().Dy() != 38) {
			return fmt.Errorf("HD角色來源第%d圖須為40×38", source.Index)
		}
	}
	if err := h.validateActions(sprites); err != nil {
		return err
	}
	for i := 3; i < 71; i++ {
		cmd := hdCommandFor(i-3, false)
		if cmd.key == "" {
			continue
		}
		pic, err := sprites.Get("KOLMPICS", i)
		if err != nil {
			return err
		}
		p.icons[h.fingerprint(pic)] = h.style.image("icon-" + cmd.key + ".png")
	}
	if h.actions != nil {
		for key, icon := range h.actions.icons {
			p.icons[key] = icon
		}
	}
	p.validated = true
	return nil
}

// RenderUI 只在同一呈現主執行緒替換繪製，不動文字量測、輸入及保存。
func (h *HD) RenderUI(dst *ebiten.Image, render func() error) error {
	if h.pages == nil || !h.pages.validated {
		return fmt.Errorf("HD頁面素材尚未完整核對")
	}
	n := &hdNativeRender{h: h, dst: dst}
	previous := activeHDUI
	activeHDUI = n
	defer func() { activeHDUI = previous }()
	if err := font.WithPainter(n, render); err != nil {
		return err
	}
	return n.err
}

func (h *HD) pagePortrait(src *ebiten.Image) (*ebiten.Image, bool) {
	if h.pages == nil {
		return nil, false
	}
	if h.sceneEvents != nil {
		if art, ok := h.sceneEvents.byRGB[h.fingerprint(src)]; ok && art.portrait {
			return art.paint, true
		}
	}
	pic, ok := h.pages.portraits[h.fingerprint(src)]
	return pic, ok
}

func fillHDUI(dst *ebiten.Image, x, y, w, height int, c [3]uint8) bool {
	n := activeHDUI
	if n == nil || dst != n.dst {
		return false
	}
	confirm := book.CJKConfirm
	if c == [3]uint8{255, 255, 255} && x == confirm.X+1 && y == confirm.Y+1 &&
		w == confirm.Width-2 && height == confirm.Height-2 {
		bg := color.RGBA{20, 17, 22, 255}
		if n.book {
			bg = color.RGBA{238, 221, 185, 255}
		}
		vector.DrawFilledRect(dst, float32(x*2), float32(y*2), float32(w*2), float32(height*2), bg, false)
		vector.StrokeRect(dst, float32(x*2-2), float32(y*2-2), float32(w*2+4), float32(height*2+4), 2, hdGold, false)
		return true
	}
	ink := hdMuted
	if n.paper && image.Pt(x*2, y*2).In(n.paperRect) && c == [3]uint8{255, 255, 255} {
		vector.DrawFilledRect(dst, float32(x*2), float32(y*2), float32(w*2), float32(height*2), color.RGBA{238, 221, 185, 255}, false)
		return true
	}
	switch c {
	case [3]uint8{0, 0, 0}:
		ink = color.RGBA{50, 24, 27, 255}
	case [3]uint8{255, 255, 255}, [3]uint8{170, 85, 0}:
		ink = hdGold
	case [3]uint8{0, 170, 170}:
		ink = color.RGBA{120, 104, 87, 255}
	case [3]uint8{255, 85, 85}:
		ink = color.RGBA{255, 133, 125, 255}
	case [3]uint8{85, 85, 255}:
		ink = color.RGBA{120, 104, 87, 255}
	}
	vector.DrawFilledRect(dst, float32(x*2), float32(y*2), float32(w*2), float32(height*2), ink, false)
	return true
}

func drawHDUI(dst, src *ebiten.Image, x, y, scale int) bool {
	n := activeHDUI
	if n == nil || dst != n.dst {
		return false
	}
	h := n.h
	if n.book && src.Bounds() == image.Rect(160, 0, 320, 200) && x == 480 && y == 0 && scale == 3 {
		return true
	}
	key := h.fingerprint(src)
	if h.motion != nil {
		if index, ok := h.motion.cards[key]; ok {
			h.drawNativeTitleCard(dst, index)
			return true
		}
	}
	if h.pages.scroll != nil && key == h.pages.scrollKey {
		n.paper = true
		n.paperRect = image.Rect(0, 0, 1920, 1200)
		h.drawHD(dst, h.pages.scroll, image.Rect(0, 0, 1920, 1200))
		return true
	}
	if key == h.pages.background {
		n.paper = false
		dst.DrawImage(h.style.image("background.png"), nil)
		return true
	}
	if page, ok := h.pages.books[key]; ok {
		n.book = true
		if page != 100 {
			h.drawHD(dst, h.pages.book, image.Rect(0, 0, 1920, 1200))
			if page == book.Contents {
				h.style.label(dst, "ORIGIN", image.Rect(180, 540, 846, 660), 72, color.RGBA{95, 63, 37, 255}, true)
				h.style.label(dst, "1989", image.Rect(180, 670, 846, 720), 32, color.RGBA{95, 63, 37, 255}, true)
				vector.StrokeCircle(dst, 453, 696, 13, 2, color.RGBA{95, 63, 37, 255}, true)
				h.style.label(dst, "C", image.Rect(442, 683, 465, 710), 18, color.RGBA{95, 63, 37, 255}, true)
			}
		}
		return true
	}
	painted := src
	monsterPaint := false
	if h.motion != nil {
		if id, ok := h.motion.byRGB[key]; ok {
			for _, placement := range []struct {
				prefix string
				x, y   int
			}{{"set0pics-", 112, 53}, {"set1pics-", 96, 53}, {"set2pics-", 48, 53}, {"facepics-", 104, 80}} {
				if len(id) >= len(placement.prefix) && id[:len(placement.prefix)] == placement.prefix && (x != placement.x*3 || y != placement.y*3 || scale != 3) {
					n.err = fmt.Errorf("HD片頭覆蓋座標不符")
					return true
				}
			}
			if !h.motion.titleReady && (len(id) >= 8 && (id[:8] == "set0pics" || id[:8] == "set1pics" || id[:8] == "set2pics")) {
				if err := h.motion.prepareTitleMattes(); err != nil {
					n.err = err
					return true
				}
				h.motion.titleReady = true
			}
			painted = h.motion.images[id]
		}
	}
	if h.sceneEvents != nil {
		if art, ok := h.sceneEvents.byRGB[key]; ok {
			painted = art.paint
			if art.paper {
				n.paper = true
			}
		}
	}
	if h.monsters != nil {
		for _, art := range h.monsters.pictures {
			if key == art.source.RGB {
				painted = art.paint
				monsterPaint = true
				break
			}
		}
	}
	if h.crests != nil {
		if crest, ok := h.crests.byRGB[key]; ok {
			painted = crest
		}
	}
	if i, ok := h.matching[key]; ok {
		painted = h.portraits[i]
	} else if key == h.style.npcKey {
		painted = h.style.image("innkeeper-cropped.png")
	} else if key == h.style.crestKey {
		painted = h.style.image("crest.png")
	}
	r := image.Rect(x*2, y*2, (x+src.Bounds().Dx()*scale)*2, (y+src.Bounds().Dy()*scale)*2)
	if n.paper && h.sceneEvents != nil {
		if art, ok := h.sceneEvents.byRGB[key]; ok && art.paper {
			n.paperRect = r
		}
	}
	if parent := h.pages.backgroundImage; parent != nil && src.Bounds().Min != (image.Point{}) && src.Bounds().In(parent.Bounds()) {
		b := src.Bounds()
		if h.pages.backgroundCropKeys == nil {
			h.pages.backgroundCropKeys = map[image.Rectangle]string{}
			h.pages.backgroundCrops = map[image.Rectangle]*ebiten.Image{}
		}
		expected := h.pages.backgroundCropKeys[b]
		if expected == "" {
			expected = h.fingerprint(parent.SubImage(b).(*ebiten.Image))
			h.pages.backgroundCropKeys[b] = expected
		}
		if expected == key {
			b := src.Bounds()
			paint := h.pages.backgroundCrops[b]
			if paint == nil {
				paint = h.paintSubImage(h.style.image("background.png"), image.Rect(b.Min.X*6, b.Min.Y*6, b.Max.X*6, b.Max.Y*6))
				h.pages.backgroundCrops[b] = paint
			}
			h.drawHD(dst, paint, r)
			n.paper = false
			return true
		}
	}
	if pic, ok := h.pages.portraits[key]; ok {
		h.drawHD(dst, pic, r)
		vector.StrokeRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 2, hdGold, false)
		return true
	}
	if icon, ok := h.pages.icons[key]; ok {
		painted = icon
	}
	if painted != src {
		if monsterPaint {
			r = fitHDPortrait(painted.Bounds(), r)
		}
		h.drawHD(dst, painted, r)
		h.drawEnglishSpacebarLabel(dst, key, r)
		if h.motion != nil && h.motion.byRGB[key] == "book-cover" {
			h.drawNativeCoverTitle(dst)
		}
		return true
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(scale*2), float64(scale*2))
	op.GeoM.Translate(float64(x*2), float64(y*2))
	op.Filter = ebiten.FilterNearest
	dst.DrawImage(src, &op)
	return true
}

func hdGridTextScale(f *font.Font) float64 {
	return float64(min(f.TextPercent(), 100)) / 100
}

func (n *hdNativeRender) DrawFont(dst *ebiten.Image, f *font.Font, x, y int, text string, foreground color.RGBA, background *color.RGBA) (int, bool) {
	r, g, b := foreground.R, foreground.G, foreground.B
	clipRect, clipped := n.clips[dst]
	if dst != n.dst && !clipped {
		return 0, false
	}
	if clipped {
		dst = n.dst
	}
	ink := hdInk
	switch [3]uint8{r, g, b} {
	case [3]uint8{0, 170, 170}:
		ink = hdMuted
	case [3]uint8{170, 85, 0}:
		ink = hdGold
	case [3]uint8{255, 85, 85}, [3]uint8{170, 0, 0}:
		ink = color.RGBA{255, 133, 125, 255}
	}
	if n.book || n.paper && image.Pt(x*2, y*2).In(n.paperRect) {
		ink = color.RGBA{48, 36, 29, 255}
		switch [3]uint8{r, g, b} {
		case [3]uint8{0, 170, 170}:
			ink = color.RGBA{117, 94, 75, 255}
		case [3]uint8{170, 85, 0}:
			ink = color.RGBA{136, 60, 32, 255}
		case [3]uint8{255, 85, 85}, [3]uint8{170, 0, 0}:
			ink = color.RGBA{169, 36, 31, 255}
		}
	}
	// 選圖頁姓名位於深色名牌，沿書頁深墨色會失去對比。
	nameplate := n.book && x == book.CJKLayout.PortraitNameX && y == book.CJKLayout.PortraitNameY
	textScale := hdGridTextScale(f)
	if nameplate {
		ink = hdInk
		width, _ := f.Measure(text)
		if width*2 > 240 {
			textScale *= 240 / float64(width*2)
		}
	}
	pen, drawn := float64(x*2), 0
	for _, ch := range text {
		advance := float64(f.RuneAdvance(ch)*2) * textScale
		glyph, ok := n.h.style.glyphs[string(ch)]
		if !ok {
			n.err = fmt.Errorf("HD介面缺字：%c", ch)
			pen += advance
			continue
		}
		if ch != ' ' {
			cell := image.Rect(int(math.Floor(pen)), y*2, int(math.Ceil(pen+advance)), (y+f.Height())*2)
			if nameplate {
				cell = cell.Intersect(image.Rect(x*2, y*2, x*2+240, (y+f.Height())*2))
			}
			if !cell.In(dst.Bounds()) {
				n.err = fmt.Errorf("HD介面文字超界：%q at %v", text, cell)
			}
			clip := cell
			if clipped {
				clip = clip.Intersect(clipRect)
			}
			if f.DrawAlternative(dst, ch, pen, float64(y*2), 2*textScale, 2*textScale, ink, clip) {
				drawn++
				pen += advance
				continue
			}
			scaleX := .5 * textScale
			if glyph.Advance*scaleX > advance {
				scaleX = advance / glyph.Advance
			}
			var op ebiten.DrawImageOptions
			op.GeoM.Scale(scaleX, .5*textScale)
			baseline := float64(y*2) + 32
			if textScale < 1 {
				baseline = float64(y*2) + (float64(f.Height()*2)+32*textScale)/2
			}
			op.GeoM.Translate(pen-10*scaleX, baseline-76*.5*textScale)
			op.ColorScale.ScaleWithColor(ink)
			op.Filter = ebiten.FilterLinear
			if clipped {
				cell = cell.Intersect(clipRect)
			}
			if !cell.Empty() {
				dst.SubImage(cell).(*ebiten.Image).DrawImage(n.h.style.image("font-atlas.png").SubImage(hdRect(glyph.X, glyph.Y, 96, 96)).(*ebiten.Image), &op)
			}
		}
		drawn++
		pen += advance
	}
	return drawn, true
}

func (n *hdNativeRender) drawEditor(e *bitmapedit.Editor, blink bool) error {
	dst, h := n.dst, n.h
	dst.DrawImage(h.style.image("background.png"), nil)
	panel := func(x, y, w, height int, active bool) {
		ink := color.RGBA{120, 104, 87, 255}
		if active {
			ink = hdGold
		}
		vector.DrawFilledRect(dst, float32(x), float32(y), float32(w), float32(height), color.RGBA{20, 17, 22, 255}, false)
		vector.StrokeRect(dst, float32(x), float32(y), float32(w), float32(height), 2, ink, false)
	}
	panel(84, 12, 984, 936, true)
	panel(1194, 30, 252, 240, false)
	pix := e.Pix
	if !e.ToolsMode && blink {
		pix.Set(e.X, e.Y, pix.At(e.X, e.Y)^15)
	}
	if h.pages.editorImage == nil {
		h.pages.editorImage = ebiten.NewImage(bitmapedit.Width, bitmapedit.Height)
		h.pages.editorImage.WritePixels(pix.Image().Pix)
		h.pages.editorPixels = pix
	}
	if pix != h.pages.editorPixels {
		h.pages.editorImage.WritePixels(pix.Image().Pix)
		h.pages.editorPixels = pix
	}
	for _, p := range []struct{ x, y, scale int }{{96, 24, 24}, {1200, 36, 6}} {
		var op ebiten.DrawImageOptions
		op.GeoM.Scale(float64(p.scale), float64(p.scale))
		op.GeoM.Translate(float64(p.x), float64(p.y))
		op.Filter = ebiten.FilterNearest
		dst.DrawImage(h.pages.editorImage, &op)
	}
	panel(1632, 84, 144, 132, true)
	vector.DrawFilledRect(dst, 1638, 90, 132, 120, bitmapedit.Palette[e.Color], false)
	for i := 0; i < 16; i++ {
		x, y := 1200+(i%4)*144, 372+(i/4)*132
		vector.DrawFilledRect(dst, float32(x), float32(y), 144, 132, bitmapedit.Palette[i], false)
		ink := color.RGBA{120, 104, 87, 255}
		if e.ToolsMode && e.Color == i {
			ink = hdGold
		}
		vector.StrokeRect(dst, float32(x), float32(y), 144, 132, 3, ink, false)
	}
	labels := []string{h.style.word("remake.command.back"), h.style.word("remake.editor.reload"), h.style.word("remake.editor.done"), h.style.word("remake.editor.fill"), h.style.word("remake.editor.right"), h.style.word("remake.editor.up"), h.style.word("remake.editor.flipx"), h.style.word("remake.editor.flipy")}
	for i, label := range labels {
		for _, ch := range label {
			if _, ok := h.style.glyphs[string(ch)]; !ok {
				return fmt.Errorf("HD編輯器缺字：%c", ch)
			}
		}
		x, y := 192+i*192, 1020
		panel(x, y, 144, 132, e.ToolsMode && e.Tool == i)
		if i == 0 || i == 2 {
			key := "back"
			if i == 2 {
				key = "yes"
			}
			h.drawHD(dst, h.style.image("icon-"+key+".png"), image.Rect(x+35, y+12, x+109, y+86))
		} else {
			c := hdGold
			switch i {
			case 1:
				vector.StrokeCircle(dst, float32(x+72), float32(y+50), 26, 4, c, true)
				vector.StrokeLine(dst, float32(x+45), float32(y+29), float32(x+45), float32(y+49), 4, c, true)
			case 3:
				vector.DrawFilledRect(dst, float32(x+44), float32(y+24), 56, 52, c, false)
			case 4:
				vector.StrokeLine(dst, float32(x+37), float32(y+50), float32(x+105), float32(y+50), 5, c, true)
				vector.StrokeLine(dst, float32(x+105), float32(y+50), float32(x+88), float32(y+33), 5, c, true)
				vector.StrokeLine(dst, float32(x+105), float32(y+50), float32(x+88), float32(y+67), 5, c, true)
			case 5:
				vector.StrokeLine(dst, float32(x+72), float32(y+80), float32(x+72), float32(y+20), 5, c, true)
				vector.StrokeLine(dst, float32(x+72), float32(y+20), float32(x+55), float32(y+37), 5, c, true)
				vector.StrokeLine(dst, float32(x+72), float32(y+20), float32(x+89), float32(y+37), 5, c, true)
			case 6:
				vector.StrokeRect(dst, float32(x+34), float32(y+26), 30, 50, 3, c, true)
				vector.StrokeRect(dst, float32(x+80), float32(y+26), 30, 50, 3, c, true)
				vector.StrokeLine(dst, float32(x+72), float32(y+18), float32(x+72), float32(y+84), 2, c, true)
			case 7:
				vector.StrokeRect(dst, float32(x+46), float32(y+20), 52, 25, 3, c, true)
				vector.StrokeRect(dst, float32(x+46), float32(y+58), 52, 25, 3, c, true)
				vector.StrokeLine(dst, float32(x+34), float32(y+51), float32(x+110), float32(y+51), 2, c, true)
			}
		}
		h.style.label(dst, label, image.Rect(x+6, y+96, x+138, y+128), 26, hdInk, true)
	}
	return nil
}
