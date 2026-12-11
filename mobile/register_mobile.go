//go:build android || ios

package mobile

import "github.com/hajimehoshi/ebiten/v2/mobile"

// 只在行動平台登記遊戲：桌面版的 mobile.SetGame 會直接 panic，核對函式才能在桌面測試。
func init() {
	mobile.SetGame(app)
}
