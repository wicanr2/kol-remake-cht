package input

import "testing"

func TestMapDirectionOriginalSectors(t *testing.T) {
	// These are INT 33h coordinates from the verified 3×3 selector.
	for _, tc := range []struct {
		x, y int
		want string
	}{
		{210, 60, "A"}, {400, 58, "U"}, {580, 60, "S"},
		{208, 98, "L"}, {400, 99, ""}, {592, 98, "R"},
		{210, 153, "Z"}, {400, 154, "D"}, {580, 153, "X"},
		{400, 98, "L"}, // equality follows the original strict comparisons
		{400, 97, "U"},
	} {
		got, hit := MapDirection(tc.x, tc.y, 0, 0, 16)
		if !hit || got != tc.want {
			t.Errorf("INT 33h (%d,%d) = %q, %t; want %q, true", tc.x, tc.y, got, hit, tc.want)
		}
	}
	for _, tc := range [][2]int{{207, 98}, {593, 98}, {400, 57}, {400, 155}} {
		if got, hit := MapDirection(tc[0], tc[1], 0, 0, 16); hit || got != "" {
			t.Errorf("INT 33h %v outside map = %q, %t", tc, got, hit)
		}
	}
	// The visible map may use town-tile offsets or wilderness subcell offsets.
	// Both position this sample on a different side than offset (0,0).
	if got, _ := MapDirection(400, 102, 1, 1, 16); got != "U" {
		t.Errorf("town marker offset = %q, want U", got)
	}
	if got, _ := MapDirection(400, 102, 3, 3, 2); got != "U" {
		t.Errorf("wilderness subcell offset = %q, want U", got)
	}
}

func TestMovementRepeatStopsAtModalUntilRelease(t *testing.T) {
	var gate MovementGate
	steps := 0
	for tick := 1; tick <= 30; tick++ {
		if gate.Ready(true, true) && RepeatMovement(tick) {
			steps++
		}
	}
	if steps != 4 {
		t.Fatalf("連走 %d 次", steps)
	}
	if gate.Ready(false, true) || gate.Ready(true, true) {
		t.Fatal("按住方向穿過等待頁")
	}
	gate.Ready(true, false)
	if !gate.Ready(true, true) || !RepeatMovement(1) {
		t.Fatal("放開再按不能移動")
	}
}
