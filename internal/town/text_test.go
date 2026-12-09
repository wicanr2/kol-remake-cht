package town

import (
	"testing"
	"unicode/utf8"
)

func TestTownTextDisplayStopsAtDecoderLimit(t *testing.T) {
	text, err := LoadText("../../assets/original-derived-data/town-text.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, city := range text.Towns {
		for _, building := range city.Buildings {
			for _, message := range building.Messages {
				for _, line := range message.Display {
					if utf8.RuneCountInString(line) > 24 {
						t.Errorf("town %d door %d message %d: display exceeds 24 characters: %q",
							city.Town, building.Door, message.Index, line)
					}
				}
			}
		}
	}

	// The buffer fills before the closing quote can remove the preceding spaces.
	message := text.Building(2, 2).Message(6)
	if message == nil || len(message.Display) < 3 || len(message.Lines) < 3 {
		t.Fatal("missing town 2 door 2 message 6")
	}
	if got := message.Display[2]; got != "eyes begin to water." {
		t.Errorf("display: got %q", got)
	}
	if got := message.Lines[2]; got != `eyes begin to water."` {
		t.Errorf("unbounded decoding: got %q", got)
	}
}
