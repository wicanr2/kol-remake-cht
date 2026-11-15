package font

import "github.com/hajimehoshi/ebiten/v2"

// TextPercent 是遊戲長文的偏好；固定欄位仍按各自安全矩形容納。
func (f *Font) TextPercent() int {
	if f == nil || f.textPercent == 0 {
		return 100
	}
	return f.textPercent
}
func (f *Font) SetTextPercent(n int) { f.textPercent = n }

// DrawBase 供段落重排先畫原字級，外層再依可用空間縮放。
func (f *Font) DrawBase(dst *ebiten.Image, x, y int, text string, r, g, b uint8) int {
	base := *f
	base.textPercent = 100
	return base.Draw(dst, x, y, text, r, g, b)
}
