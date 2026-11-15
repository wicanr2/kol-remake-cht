package assets

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestItemIconsActualCoverageAndFallback(t *testing.T) {
	i, err := LoadItemIcons("../../assets/item-icons")
	if err != nil {
		t.Fatal(err)
	}
	if len(i.byName) != 370 || len(i.images["original"]) != 197 {
		t.Fatal("incomplete source coverage")
	}
	for _, hd := range []bool{false, true} {
		pic, ok := i.Icon("COPPER SWORD", hd)
		side := 32
		if hd {
			side = 128
		}
		if !ok || pic.Bounds().Dx() != side || pic.Bounds().Dy() != side {
			t.Fatal("wrong theme or size")
		}
		pic, ok = i.Icon("unknown test object", hd)
		if ok || pic == nil {
			t.Fatal("missing traceable fallback")
		}
	}
}

func TestItemIconsRejectUnsafeMappingAndPNG(t *testing.T) {
	source := "../../assets/item-icons"
	for _, which := range []string{"path", "crop", "hash", "mapping"} {
		t.Run(which, func(t *testing.T) {
			dir := t.TempDir()
			entries, err := os.ReadDir(source)
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range entries {
				if e.IsDir() {
					continue
				}
				raw, err := os.ReadFile(filepath.Join(source, e.Name()))
				if err != nil {
					t.Fatal(err)
				}
				if err = os.WriteFile(filepath.Join(dir, e.Name()), raw, 0600); err != nil {
					t.Fatal(err)
				}
			}
			name := "manifest.json"
			if which == "mapping" {
				name = "catalog.json"
			}
			raw, _ := os.ReadFile(filepath.Join(dir, name))
			var data map[string]any
			json.Unmarshal(raw, &data)
			if which == "mapping" {
				rows := data["mappings"].([]any)
				rows[0].(map[string]any)["icon"] = "does-not-exist"
			} else {
				sheet := data["sheets"].([]any)[0].(map[string]any)
				switch which {
				case "path":
					sheet["file"] = "../escape.png"
				case "hash":
					sheet["sha256"] = "bad"
				case "crop":
					sheet["items"].([]any)[0].(map[string]any)["rect"] = []int{99999, 0, 32, 32}
				}
			}
			raw, _ = json.Marshal(data)
			os.WriteFile(filepath.Join(dir, name), raw, 0600)
			if _, err = LoadItemIcons(dir); err == nil {
				t.Fatal("accepted invalid asset")
			}
		})
	}
}
