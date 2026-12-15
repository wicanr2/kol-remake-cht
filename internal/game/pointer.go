package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// pointerState 是這一幀的指標輸入，座標在桌面版面（desktopSize）裡，與 Ebitengine 的
// CursorPosition 在桌面版回傳的是同一個座標空間。
//
// 桌面版每幀從滑鼠讀；觸控版由手勢換算（touch.go）：點一下是左鍵、長按是右鍵、
// 上下滑是滾輪。其餘程式只讀這一份，不直接讀滑鼠，觸控與滑鼠才會走同一條路徑。
type pointerState struct {
	x, y int
	// left、right 是這一幀剛按下。
	left, right bool
	// held、rightHeld 是按住。
	held, rightHeld bool
	// wheel 是滾輪；正值向上。
	wheel float64
	// wheelSteps 是這一幀滑過幾格（觸控上下滑；一幀可能跨好幾格）。滑鼠滾輪一幀一格，留 0。
	wheelSteps int
	// tap 表示這一下來自觸控，清單列改用兩步確認（SPEC-047 D4）。
	tap bool
	// walk 是觸控在地圖上按住時，這一幀依節拍該再走一步。
	walk bool
}

func (g *game) readMouse() {
	x, y := ebiten.CursorPosition()
	_, dy := ebiten.Wheel()
	g.ptr = pointerState{
		x: x, y: y,
		left:      inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		right:     inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight),
		held:      ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft),
		rightHeld: ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight),
		wheel:     dy,
	}
}

// readPointer 在互動模式每幀開頭呼叫一次。
func (g *game) readPointer() {
	if g.touch != nil {
		g.readTouch()
		return
	}
	g.readMouse()
}
