package game

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/wicanr2/kol-remake-cht/internal/assets"
)

func (c *spriteCache) loadItemIcons(assetRoot string) error {
	dir := filepath.Clean(filepath.Join(assetRoot, "..", "..", "item-icons"))
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		fmt.Fprintln(os.Stderr, "item icons unavailable: legacy assets without item-icons; keeping text")
		return nil
	}
	icons, err := assets.LoadItemIcons(dir)
	if err != nil {
		return err
	}
	c.itemIcons = icons
	c.itemImages = map[string]*ebiten.Image{}
	c.missingItems = map[string]bool{}
	return nil
}

func (c *spriteCache) ItemIcon(name string, hd bool) (*ebiten.Image, bool) {
	if c.itemIcons == nil {
		return nil, false
	}
	key := fmt.Sprintf("%t:%s", hd, strings.ToUpper(name))
	if pic := c.itemImages[key]; pic != nil {
		return pic, !c.missingItems[strings.ToUpper(name)]
	}
	source, ok := c.itemIcons.Icon(name, hd)
	if !ok && !c.missingItems[strings.ToUpper(name)] {
		fmt.Fprintf(os.Stderr, "item icon missing: %q; using canvas_sack\n", name)
		c.missingItems[strings.ToUpper(name)] = true
	}
	if source == nil {
		return nil, false
	}
	pic := ebiten.NewImageFromImage(source)
	c.itemImages[key] = pic
	return pic, ok
}
