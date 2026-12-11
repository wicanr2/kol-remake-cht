package game

import (
	"encoding/csv"
	"image"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/wicanr2/kol-remake-cht/internal/battle"
	"github.com/wicanr2/kol-remake-cht/internal/font"
	"github.com/wicanr2/kol-remake-cht/internal/i18n"
	"github.com/wicanr2/kol-remake-cht/internal/town"
	"github.com/wicanr2/kol-remake-cht/internal/ui"
	"github.com/wicanr2/kol-remake-cht/internal/world"
)

func TestNextRoundQuestionWithModernFont(t *testing.T) {
	face, err := font.Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	bank, err := town.LoadUIText("../../assets/original-derived-data/ui-text.json")
	if err != nil {
		t.Fatal(err)
	}
	state := &battle.State{Stage: battle.StageField}
	state.Plan.Prompt = battle.PromptNextRound
	g := &game{quest: &questBattle{state: state, bank: bank}}
	canvas := ebiten.NewImage(960, 600)
	t.Cleanup(canvas.Deallocate)
	if err := g.drawNextRoundQuestion(canvas, face, 3); err != nil {
		t.Fatal(err)
	}
}

func TestBattleEquipmentTextFitsSupportedFonts(t *testing.T) {
	f, err := font.Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	large, err := font.Load("../../assets/original-derived-png/fonts", "book-large")
	if err != nil {
		t.Fatal(err)
	}
	table, err := i18n.Load("../../docs/i18n/newchar-zh-Hant.json")
	if err != nil {
		t.Fatal(err)
	}
	const namesPath = "../../docs/i18n/display-names-zh-Hant.tsv"
	if err := table.LoadDisplayNames(namesPath); err != nil {
		t.Fatal(err)
	}
	catalogue, err := os.Open(namesPath)
	if err != nil {
		t.Fatal(err)
	}
	defer catalogue.Close()
	tsv := csv.NewReader(catalogue)
	tsv.Comma = '\t'
	names, err := tsv.ReadAll()
	if err != nil {
		t.Fatal(err)
	}

	g := &game{cjk: f, large: large, strings: table}
	g.toolbar.prefs = defaultToolbarPreferences()
	layout := ui.BattleCJKTextLayout()
	verify := func(area string, row int, text string) {
		t.Helper()
		field := layout[area]
		w, h := f.Measure(text)
		at := field.Bounds.Min.Add(image.Pt(0, row*field.Step))
		if box := image.Rect(at.X, at.Y, at.X+w, at.Y+h); !box.In(field.Bounds) {
			t.Errorf("%s/%s %s %q: %v 超出 %v", table.Language, g.activeGameFont(), area, text, box, field.Bounds)
		}
	}
	for _, language := range []string{"zh-Hant", "en"} {
		table.Language = language
		for _, mode := range g.fontModes() {
			if err := g.setGameFont(mode); err != nil {
				t.Fatal(err)
			}
			verify("equipment_name", 0, strings.Repeat("W", 16))
			for row, label := range battle.EquipmentLabels {
				verify("equipment_labels", row, table.T(label))
			}
			// 六列共用寬度。最後一列同時檢查靠近彈藥列的高度界線。
			for _, name := range names[1:] {
				verify("equipment_values", 5, table.DisplayName(name[1]))
			}
			verify("equipment_ammo", 0, table.T("ARROWS:")+"255")
			verify("equipment_ammo", 0, table.T("BOLTS:")+"255")
		}
	}
}

func TestWorldLabelsFitSupportedFonts(t *testing.T) {
	cjk, err := font.Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	large, err := font.Load("../../assets/original-derived-png/fonts", "book-large")
	if err != nil {
		t.Fatal(err)
	}
	stringsTable, err := i18n.Load("../../docs/i18n/newchar-zh-Hant.json")
	if err != nil {
		t.Fatal(err)
	}
	bank, err := town.LoadUIText("../../assets/original-derived-data/ui-text.json")
	if err != nil {
		t.Fatal(err)
	}
	trans, err := loadTranslations("../../docs/i18n/town-zh-Hant.json", "../../docs/i18n/ui-zh-Hant.json")
	if err != nil {
		t.Fatal(err)
	}

	g := &game{cjk: cjk, large: large, strings: stringsTable}
	g.toolbar.prefs = defaultToolbarPreferences()
	fields := world.CJKLabelBounds()
	for _, language := range []string{"zh-Hant", "en"} {
		stringsTable.Language = language
		namer := world.BankNamer{Padded: func(index int) string { return bank.RecordPadded(town.BankUI, index) }}
		if language == "zh-Hant" {
			namer.Zh = trans.UIRecord
		}
		labels := [2][]string{{namer.CampingText()}, nil}
		for index := range world.TimeNames {
			labels[0] = append(labels[0], namer.TimeText(index))
		}
		for code := range world.TerrainNames {
			labels[1] = append(labels[1], namer.TerrainText(code))
		}
		for _, mode := range g.fontModes() {
			if err := g.setGameFont(mode); err != nil {
				t.Fatal(err)
			}
			for row, values := range labels {
				maxWidth, widest := 0, ""
				field := fields[row]
				for _, raw := range values {
					text := strings.TrimSpace(raw)
					w, h := cjk.Measure(text)
					x := field.Min.X + (field.Dx()-w)/2
					box := image.Rect(x, field.Min.Y, x+w, field.Min.Y+h)
					if text == "" || !box.In(field) {
						t.Errorf("%s/%s label %q: %v exceeds %v", language, mode, text, box, field)
					}
					if w > maxWidth {
						maxWidth, widest = w, text
					}
				}
				t.Logf("%s/%s row %d: widest %q %d/%d", language, mode, row+1, widest, maxWidth, field.Dx())
			}
		}
	}
}

func TestGameFontPreferenceMigrationAndReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "toolbar.json")
	if err := os.WriteFile(path, []byte(`{"enemy_multiplier":3,"stats_floor":"110","skills_floor":"200","gold_floor":"9000"}`), 0600); err != nil {
		t.Fatal(err)
	}
	p, err := loadToolbarPreferences(path)
	if err != nil || p.GameFont != "current" || p.EnemyMultiplier != 3 {
		t.Fatal(p, err)
	}
	p.GameFont = "rounded"
	if err := saveToolbarPreferences(path, p); err != nil {
		t.Fatal(err)
	}
	got, err := loadToolbarPreferences(path)
	if err != nil || got != p {
		t.Fatal(got, err)
	}
	if err := os.WriteFile(path, []byte(`{"game_font":"unknown"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadToolbarPreferences(path); err == nil {
		t.Fatal("未知字型未拒絕")
	}
}

func TestLanguageSpecificFontSelection(t *testing.T) {
	f, err := font.Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	large, err := font.Load("../../assets/original-derived-png/fonts", "book-large")
	if err != nil {
		t.Fatal(err)
	}
	g := &game{cjk: f, large: large, strings: i18n.English(), localeApply: func(string) {}}
	g.toolbar.prefs = defaultToolbarPreferences()
	wChinese, _ := f.Measure("武士傳說")
	wDefault, _ := f.Measure("WWWiii")
	for _, mode := range englishFontModes {
		if err := g.setGameFont(mode); err != nil {
			t.Fatal(mode, err)
		}
		if g.toolbar.prefs.EnglishFont != mode || g.toolbar.prefs.GameFont != "current" {
			t.Fatal(g.toolbar.prefs)
		}
		if w, _ := f.Measure("武士傳說"); w != wChinese {
			t.Fatal("英文選項改變中文字距")
		}
		if err := g.setLanguage("zh-Hant"); err != nil {
			t.Fatal(err)
		}
		if len(g.fontModes()) != 2 || f.HasLatinTypeface() {
			t.Fatal("中文選單或字型未還原")
		}
		if err := g.setLanguage("en"); err != nil {
			t.Fatal(err)
		}
		if g.activeGameFont() != mode {
			t.Fatal("英文選擇遺失")
		}
	}
	if err := g.setGameFont("current"); err != nil {
		t.Fatal(err)
	}
	if w, _ := f.Measure("WWWiii"); w != wDefault || f.HasLatinTypeface() {
		t.Fatal("無法還原原有字距")
	}
	if err := g.setLanguage("zh-Hant"); err != nil {
		t.Fatal(err)
	}
	if err := g.setGameFont("rounded"); err != nil {
		t.Fatal(err)
	}
	if g.toolbar.prefs.EnglishFont != "current" {
		t.Fatal("修改中文覆蓋英文偏好")
	}
	if err := g.setGameFont("ibmplexmono"); err == nil {
		t.Fatal("中文接受英文限定字型")
	}
}

func TestGameFontEmbeddedSelectionAndPanelFit(t *testing.T) {
	f, err := font.Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	g := &game{cjk: f}
	g.toolbar.prefs = defaultToolbarPreferences()
	if err := g.setGameFont("rounded"); err != nil {
		t.Fatal(err)
	}
	if g.gameFont.normal == nil || g.gameFont.large == nil || g.displayCursor() != 0 {
		t.Fatal("字模或美術選項未初始化")
	}
	g.gameFont.tab = 1
	if g.displayCursor() != 1 {
		t.Fatal("字型游標不同步")
	}
	if err := g.setGameFont("current"); err != nil {
		t.Fatal(err)
	}
	if g.displayCursor() != 0 {
		t.Fatal("無法回到原字型")
	}
	root, _ := fs.Sub(toolbarFonts, "toolbarfont")
	face, err := font.LoadFS(root, "toolbar")
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"畫面設定", "美術", "字型", "遊戲中文字型", "粉圓柔邊　使用中", "現有字型　使用中", "切換後立即預覽，並記住選擇。", "工具列目前已使用粉圓。", "保留原有字距與操作位置。", "左右鍵切分頁，上下鍵選擇。", "此版本沒有可用的HD素材。", "HD無法載入，保留目前畫面。", "字模無法載入，保留目前字型。", "英文模式保留原字模。"} {
		w, h := face.Measure(text)
		if w > 500 || h > 24 {
			t.Fatal("設定文字超界", text, w, h)
		}
		for _, ch := range text {
			if !face.HasRune(ch) {
				t.Fatalf("設定缺字：%c", ch)
			}
		}
	}
	if !desktopDisplay.panel.In(imageForPanel()) {
		t.Fatal("面板超出最小桌面")
	}
}

func TestInnSaveFailureFitsDialogue(t *testing.T) {
	text := &i18n.Table{Language: "en"}
	if err := text.LoadInterface("../../docs/i18n/interface.tsv"); err != nil {
		t.Fatal(err)
	}
	if line := text.T(town.SaveFailedKey); utf8.RuneCountInString(line) > town.DialogBox.Cells {
		t.Errorf("英文住宿失敗提示超出原貌的 %d 個字格：%q", town.DialogBox.Cells, line)
	}
	f, err := font.Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	large, err := font.Load("../../assets/original-derived-png/fonts", "book-large")
	if err != nil {
		t.Fatal(err)
	}
	root, err := fs.Sub(toolbarFonts, "toolbarfont")
	if err != nil {
		t.Fatal(err)
	}
	face, err := font.LoadFS(root, "toolbar")
	if err != nil {
		t.Fatal(err)
	}
	g := &game{cjk: f, large: large, strings: text}
	g.toolbar.prefs, g.toolbar.face = defaultToolbarPreferences(), face
	l := town.CJKInn
	width, height := l.DialogX+l.DialogW-1-l.DialogTextX, l.DialogY+l.DialogH-1-l.DialogTextY
	for _, language := range []string{"en", "zh-Hant"} {
		text.Language = language
		line := text.T(town.SaveFailedKey)
		for _, mode := range g.fontModes() {
			if err := g.setGameFont(mode); err != nil {
				t.Fatal(language, mode, err)
			}
			w, h := f.Measure(line)
			if w > width || h > height {
				t.Errorf("%s/%s：住宿失敗提示 %dx%d 超出 %dx%d", language, mode, w, h, width, height)
			}
		}
	}
}

// 最小桌面為隱藏工具列後960×600；面板不依賴工具列高度。
func imageForPanel() image.Rectangle { return image.Rect(0, 0, 960, 600) }
