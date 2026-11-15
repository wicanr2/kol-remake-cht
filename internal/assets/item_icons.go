package assets

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

// ItemIcons只讀正式PNG與映射，不讀生成原稿，也不改物品資料。
type ItemIcons struct {
	byName map[string]string
	images map[string]map[string]image.Image
}

func LoadItemIcons(dir string) (*ItemIcons, error) {
	var manifest struct {
		Schema string `json:"schema"`
		Sheets []struct {
			Theme      string `json:"theme"`
			File       string `json:"file"`
			SHA256     string `json:"sha256"`
			NativeSize int    `json:"native_size"`
			Size       [2]int `json:"size"`
			Items      []struct {
				ID   string `json:"id"`
				Rect [4]int `json:"rect"`
			} `json:"items"`
		} `json:"sheets"`
	}
	var catalog struct {
		Schema   string `json:"schema"`
		Mappings []struct {
			Name string `json:"name"`
			Icon string `json:"icon"`
		} `json:"mappings"`
	}
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(raw, &manifest); err != nil {
		return nil, err
	}
	raw, err = os.ReadFile(filepath.Join(dir, "catalog.json"))
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(raw, &catalog); err != nil {
		return nil, err
	}
	if manifest.Schema != "kol-item-icons/1" || catalog.Schema != "kol-item-icons-catalog/1" {
		return nil, fmt.Errorf("item icons: unknown schema")
	}
	out := &ItemIcons{byName: map[string]string{}, images: map[string]map[string]image.Image{"original": {}, "hd": {}}}
	for _, sheet := range manifest.Sheets {
		bank, ok := out.images[sheet.Theme]
		if !ok {
			return nil, fmt.Errorf("item icons: unknown theme")
		}
		native := 32
		if sheet.Theme == "hd" {
			native = 128
		}
		if sheet.NativeSize != native || sheet.Size[0] <= 0 || sheet.Size[1] <= 0 || sheet.Size[0] > 4096 || sheet.Size[1] > 4096 {
			return nil, fmt.Errorf("item icons: invalid dimensions")
		}
		name := filepath.Base(sheet.File)
		if sheet.File != "assets/item-icons/"+name || !strings.HasSuffix(name, ".png") {
			return nil, fmt.Errorf("item icons: invalid PNG path")
		}
		bytes, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		h := sha256.Sum256(bytes)
		if hex.EncodeToString(h[:]) != sheet.SHA256 {
			return nil, fmt.Errorf("item icons: PNG hash mismatch %s", name)
		}
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		pic, err := png.Decode(f)
		f.Close()
		if err != nil {
			return nil, err
		}
		if pic.Bounds().Size() != image.Pt(sheet.Size[0], sheet.Size[1]) {
			return nil, fmt.Errorf("item icons: PNG dimensions mismatch")
		}
		for _, item := range sheet.Items {
			if item.ID == "" || bank[item.ID] != nil {
				return nil, fmt.Errorf("item icons: duplicate or empty ID")
			}
			r := item.Rect
			rect := image.Rect(r[0], r[1], r[0]+r[2], r[1]+r[3])
			if r[2] != native || r[3] != native || !rect.In(pic.Bounds()) {
				return nil, fmt.Errorf("item icons: crop out of bounds")
			}
			sub, ok := pic.(interface {
				SubImage(image.Rectangle) image.Image
			})
			if !ok {
				return nil, fmt.Errorf("item icons: unsupported PNG")
			}
			bank[item.ID] = sub.SubImage(rect)
		}
	}
	if len(out.images["original"]) == 0 || len(out.images["original"]) != len(out.images["hd"]) {
		return nil, fmt.Errorf("item icons: theme coverage mismatch")
	}
	for id := range out.images["original"] {
		if out.images["hd"][id] == nil {
			return nil, fmt.Errorf("item icons: missing HD ID")
		}
	}
	for _, row := range catalog.Mappings {
		name := strings.ToUpper(strings.TrimSpace(row.Name))
		if name == "" || out.byName[name] != "" || out.images["original"][row.Icon] == nil {
			return nil, fmt.Errorf("item icons: invalid mapping %s", row.Name)
		}
		out.byName[name] = row.Icon
	}
	if out.images["original"]["canvas_sack"] == nil {
		return nil, fmt.Errorf("item icons: missing fallback")
	}
	return out, nil
}

// Icon回傳原名對應圖；未知物品有可見袋子回退，bool供上層記錄缺項。
func (i *ItemIcons) Icon(name string, hd bool) (image.Image, bool) {
	if i == nil {
		return nil, false
	}
	id, ok := i.byName[strings.ToUpper(strings.TrimSpace(name))]
	if !ok {
		id = "canvas_sack"
	}
	theme := "original"
	if hd {
		theme = "hd"
	}
	return i.images[theme][id], ok
}
