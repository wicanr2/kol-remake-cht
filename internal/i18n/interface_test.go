package i18n

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnglishModernUIKeepsOriginalText(t *testing.T) {
	tab, err := Load("../../docs/i18n/newchar-zh-Hant.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = tab.LoadDisplayNames("../../docs/i18n/display-names-zh-Hant.tsv"); err != nil {
		t.Fatal(err)
	}
	if err = tab.LoadParagraphs("../../docs/i18n/world-prompts-zh-Hant.tsv"); err != nil {
		t.Fatal(err)
	}
	if err = tab.LoadInterface("../../docs/i18n/interface.tsv"); err != nil {
		t.Fatal(err)
	}
	if got := tab.T("remake.toolbar.original"); got != "原貌" {
		t.Fatal(got)
	}
	tab.Language = "en"
	if !tab.IsEnglish() || tab.DisplayName("Dagger") != "Dagger" || tab.T("NAME") != "NAME" ||
		tab.Paragraph("Will you partake?") != "Will you partake?" || tab.SpellGloss("any spell") != "" ||
		tab.T("remake.toolbar.original") != "Original" {
		t.Fatal("英文顯示受繁中資源污染")
	}
	if got := tab.T("remake.not.present"); got != "[remake.not.present]" || !tab.missingInterface["remake.not.present"] {
		t.Fatal("缺項沒有可追蹤標記", got)
	}
	tab.Language = "zh-Hant"
	if tab.DisplayName("Dagger") != "匕首" {
		t.Fatal("英文查詢修改了既有譯名")
	}
}

func TestInterfaceCatalogRejectsDamageAtomically(t *testing.T) {
	tab := English()
	if err := tab.LoadInterface("../../docs/i18n/interface.tsv"); err != nil {
		t.Fatal(err)
	}
	header := "key\ten\tzh-Hant\tstatus\tsource\n"
	for _, body := range []string{
		"remake.a\tText\t譯文\t暫譯\tsource\nremake.a\tOther\t其他\t暫譯\tsource\n",
		"remake.a\t\t譯文\t暫譯\tsource\n",
		"remake.a\tText %d\t譯文 %s\t暫譯\tsource\n",
		"remake.a\t%q\t%q\t暫譯\tsource\n",
		"remake.a\tText\t譯文\t待查\tsource\n",
		"remake.a\tText\t譯文\t暫譯\n",
		string([]byte{0xff}),
	} {
		path := filepath.Join(t.TempDir(), "bad.tsv")
		if err := os.WriteFile(path, []byte(header+body), 0600); err != nil {
			t.Fatal(err)
		}
		if err := tab.LoadInterface(path); err == nil {
			t.Fatal("損壞字串表被接受", body)
		}
		if tab.T("remake.toolbar.original") != "Original" {
			t.Fatal("載入失敗污染字串表")
		}
	}
}
