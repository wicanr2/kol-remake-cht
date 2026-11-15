package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"unicode"

	"github.com/wicanr2/kol-remake-cht/internal/i18n"
)

func TestSaveNoticesHaveChineseGlyphs(t *testing.T) {
	raw, err := os.ReadFile("../../assets/ui-font/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Fonts []struct {
			Name   string `json:"name"`
			Glyphs []struct {
				Codepoint int `json:"codepoint"`
			} `json:"glyphs"`
		} `json:"fonts"`
	}
	if err = json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	available := map[rune]bool{}
	for _, f := range manifest.Fonts {
		if f.Name == "zh-hant-16" {
			for _, g := range f.Glyphs {
				available[rune(g.Codepoint)] = true
			}
		}
	}
	tab := i18n.English()
	if err := tab.LoadInterface("../../docs/i18n/interface.tsv"); err != nil {
		t.Fatal(err)
	}
	tab.Language = "zh-Hant"
	g := &game{interfaceStrings: tab}
	for kind := range saveNotices {
		for _, s := range g.saveNotice(kind) {
			for _, r := range s {
				if !unicode.IsSpace(r) && !available[r] {
					t.Errorf("%s 提示缺字：%c", kind, r)
				}
			}
		}
	}
}

func TestVisibleNoticeSwitchesWithoutDismissingOrChangingSource(t *testing.T) {
	tab := i18n.English()
	if err := tab.LoadInterface("../../docs/i18n/interface.tsv"); err != nil {
		t.Fatal(err)
	}
	g := &game{strings: tab, interfaceStrings: tab, localeApply: func(string) {}}
	for kind := range saveNotices {
		if err := g.setLanguage("en"); err != nil {
			t.Fatal(err)
		}
		g.notice = g.saveNotice(kind)
		english := strings.Join(g.notice, "\n")
		if english == "" || strings.Contains(english, "remake.notice.") {
			t.Fatal("通知未載入", kind)
		}
		if err := g.setLanguage("zh-Hant"); err != nil {
			t.Fatal(err)
		}
		if len(g.notice) == 0 || g.noticeKind != kind || strings.Join(g.notice, "\n") == english {
			t.Fatal("通知來源、語言或顯示狀態錯誤", kind)
		}
		if err := g.setLanguage("en"); err != nil {
			t.Fatal(err)
		}
		if strings.Join(g.notice, "\n") != english {
			t.Fatal("通知英文未還原", kind)
		}
	}
}
