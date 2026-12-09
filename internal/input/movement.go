package input

// RepeatMovement 將實體按住時間換成地圖連走節拍。選單不使用它。
func RepeatMovement(duration int) bool {
	return duration == 1 || duration >= 18 && (duration-18)%6 == 0
}

// MapDirection reproduces sub_1B100's integer sector calculation (RE-167).
// Mouse X is in the original 640-wide coordinate space. A hit with no
// direction retains the last direction sampled inside the map.
func MapDirection(mouseX, mouseY, markerCol, markerRow, markerStep int) (string, bool) {
	if mouseX <= 0xcf || mouseX >= 0x251 || mouseY <= 0x39 || mouseY >= 0x9b {
		return "", false
	}
	markerX := 0x180 + 2*markerCol*markerStep
	markerY := 0x62 + markerRow*markerStep
	verticalMargin := absInt(((mouseX-markerX)/8)*100/48) * 48 / 100
	horizontalMargin := absInt((mouseY-markerY)*100/96) * 192 / 100

	row, col := 0, 0
	if mouseY > markerY-verticalMargin {
		row++
	}
	if mouseY > markerY+verticalMargin {
		row++
	}
	// The left/right comparisons use 0x190 even when markerX has moved.
	if mouseX > 0x190-horizontalMargin {
		col++
	}
	if mouseX > 0x190+horizontalMargin {
		col++
	}
	return [3][3]string{
		{"A", "U", "S"},
		{"L", "", "R"},
		{"Z", "D", "X"},
	}[row][col], true
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// MovementGate 在等待頁出現後要求放開移動鍵，避免按住方向穿過遭遇。
type MovementGate struct{ blocked bool }

func (g *MovementGate) Ready(walking, held bool) bool {
	if !held {
		g.blocked = false
	} else if !walking {
		g.blocked = true
	}
	return walking && !g.blocked
}
