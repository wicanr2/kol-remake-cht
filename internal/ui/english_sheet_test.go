package ui

import (
	"reflect"
	"testing"

	"github.com/wicanr2/kol-remake-cht/internal/font"
	"github.com/wicanr2/kol-remake-cht/internal/i18n"
	"github.com/wicanr2/kol-remake-cht/internal/screen"
	"github.com/wicanr2/kol-remake-cht/internal/town"
)

func TestOriginalEnglishWeaponHeadersKeepOffenceAndDefence(t *testing.T) {
	bank, err := town.LoadUIText("../../assets/original-derived-data/ui-text.json")
	if err != nil {
		t.Fatal(err)
	}
	labels := town.UISegments(bank, nil, town.BankUI, town.SheetLabels)
	if got := sheetWeaponHeaders(labelRaw(labels, sheetLabelWeaponHeader)); !reflect.DeepEqual(got, []string{"WEAPON SKILL", "OFF", "DEF"}) {
		t.Fatalf("原文武器表頭分欄錯誤：%q", got)
	}
	if got := sheetWeaponHeaders("武器技能 攻擊 防禦"); !reflect.DeepEqual(got, []string{"武器技能", "攻擊", "防禦"}) {
		t.Fatal("繁中表頭改變", got)
	}
}

func TestEnglishModernFooterFitsNarrowOriginalButtons(t *testing.T) {
	tab := i18n.English()
	if err := tab.LoadInterface("../../docs/i18n/interface.tsv"); err != nil {
		t.Fatal(err)
	}
	f, err := font.Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	dst := screen.NewCanvasScaled(3).Image()
	if err = DrawDisplaySettings(dst, f, tab, DisplaySettings{}); err != nil {
		t.Fatal(err)
	}
	for _, enabled := range []bool{false, true} {
		if err = DrawMusicControlLocalized(dst, f, tab, enabled); err != nil {
			t.Fatal(err)
		}
	}
}
