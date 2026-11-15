package ui

import (
	"encoding/json"
	"image"
	"os"
	"testing"
)

func TestHDActionFittingDoesNotEllipsizeBecauseOfRounding(t *testing.T) {
	raw, err := os.ReadFile("../../assets/hd/first-slice/interface/font-atlas.json")
	if err != nil {
		t.Fatal(err)
	}
	var atlas struct {
		Glyphs map[string]HDGlyph `json:"glyphs"`
	}
	if err = json.Unmarshal(raw, &atlas); err != nil {
		t.Fatal(err)
	}
	s := &hdInterface{glyphs: atlas.Glyphs}
	safe := image.Rect(0, 0, 124, 30)
	// 真實Continue字寬按比例縮小後為124.00000000000001，舊判準會誤加省略號。
	for _, word := range []string{"Continue", "Confirm", "Attack"} {
		size := s.fittedLabelSize(word, safe, 26*1.5)
		if size <= 0 || size > 30 || s.measure(word, size) > 124 {
			t.Fatal("已縮字仍觸發省略", word, size, s.measure(word, size))
		}
		if word == "Continue" && size < 27 {
			t.Fatal("不應以過小字級迴避邊界", size)
		}
	}
}
