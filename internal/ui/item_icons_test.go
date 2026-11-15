package ui

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/wicanr2/kol-remake-cht/internal/font"
	"github.com/wicanr2/kol-remake-cht/internal/i18n"
	"github.com/wicanr2/kol-remake-cht/internal/town"
)

type itemIconProbe struct {
	promptSprites
	names []string
}

func (p *itemIconProbe) ItemIcon(name string, _ bool) (*ebiten.Image, bool) {
	p.names = append(p.names, name)
	return p.pic, true
}

// 走完整呈現入口，避免小圖誤接到法術編輯等其他分支。
func TestItemIconOnShopItemAndServicePages(t *testing.T) {
	f, err := font.Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	good := town.Good{Name: "Copper Sword"}
	detail := []town.Segment{{Text: "Copper Sword"}}
	for _, modern := range []bool{false, true} {
		for _, page := range []string{"shop", "item", "service"} {
			in := &town.Inn{Preview: &good, Detail: detail}
			switch page {
			case "item":
				in.Sheet = &town.SheetPage{}
				in.ItemPage = &town.ItemPage{Detail: detail, Preview: &good, Acting: true}
			case "service":
				in.Service = &town.ServicePage{Title: "Smithing", Preview: &good}
			}
			p := &itemIconProbe{promptSprites: promptSprites{pic: ebiten.NewImage(512, 512)}}
			dst := ebiten.NewImage(960, 600)
			if modern {
				err = InnCJK(dst, p, f, i18n.English(), in)
			} else {
				err = Inn(dst, p, f, f, in)
			}
			if err != nil {
				t.Fatal(page, modern, err)
			}
			if len(p.names) != 1 || p.names[0] != good.Name {
				t.Fatalf("%s modern=%t: source-name icon calls %v", page, modern, p.names)
			}
			dst.Deallocate()
			p.pic.Deallocate()
		}
	}
}
