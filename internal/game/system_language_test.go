package game

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSystemLanguageResolution(t *testing.T) {
	for _, c := range []struct {
		tags []string
		want string
	}{
		{[]string{"zh_TW.UTF-8"}, "zh-Hant"}, {[]string{"zh-Hans-CN"}, "zh-Hant"},
		{[]string{"en-GB"}, "en"}, {[]string{"ja-JP", "zh-Hant"}, "zh-Hant"},
		{[]string{"de-DE"}, "en"}, {nil, "en"}, {[]string{"C.UTF-8"}, "en"},
	} {
		if got := languageForPreferences(c.tags); got != c.want {
			t.Fatalf("%v: %s", c.tags, got)
		}
	}
	for _, c := range []struct {
		env  map[string]string
		want string
	}{
		{map[string]string{"LANG": "zh_TW.UTF-8"}, "zh-Hant"},
		{map[string]string{"LC_ALL": "en_US.UTF-8", "LC_MESSAGES": "zh_TW.UTF-8"}, "en"},
		{map[string]string{"LC_MESSAGES": "zh_HK.UTF-8", "LANG": "en_US.UTF-8"}, "zh-Hant"},
		{map[string]string{"LANG": "en_US.UTF-8", "LANGUAGE": "zh_TW:en"}, "zh-Hant"},
		{map[string]string{"LC_ALL": "C", "LANGUAGE": "zh_TW"}, "en"},
	} {
		got := languageForPreferences(environmentLanguages(func(k string) string { return c.env[k] }))
		if got != c.want {
			t.Fatalf("%v: %s", c.env, got)
		}
	}
	if startupLanguage("en", true, "zh-Hant", "zh-Hant") != "en" ||
		startupLanguage("en", false, "zh-Hant", "en") != "zh-Hant" ||
		startupLanguage("en", false, "", "zh-Hant") != "zh-Hant" {
		t.Fatal("啟動優先順序錯誤")
	}
}

func TestLanguageAndFontPreferenceMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "toolbar.json")
	for _, c := range []struct{ raw, language, chinese, english string }{
		{`{}`, "", "current", "current"},
		{`{"game_font":"rounded"}`, "", "rounded", "rounded"},
		{`{"language":"zh-Hant","game_font":"rounded","english_font":"ibmplexmono"}`, "zh-Hant", "rounded", "ibmplexmono"},
	} {
		if err := os.WriteFile(path, []byte(c.raw), 0600); err != nil {
			t.Fatal(err)
		}
		p, err := loadToolbarPreferences(path)
		if err != nil || p.Language != c.language || p.GameFont != c.chinese || p.EnglishFont != c.english {
			t.Fatal(p, err)
		}
		if err := saveToolbarPreferences(path, p); err != nil {
			t.Fatal(err)
		}
		if got, err := loadToolbarPreferences(path); err != nil || got != p {
			t.Fatal(got, err)
		}
	}
}
