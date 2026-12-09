package ui

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/wicanr2/kol-remake-cht/internal/battle"
	"github.com/wicanr2/kol-remake-cht/internal/book"
	"github.com/wicanr2/kol-remake-cht/internal/font"
	"github.com/wicanr2/kol-remake-cht/internal/i18n"
	"github.com/wicanr2/kol-remake-cht/internal/town"
)

type plainT struct{}

func (plainT) T(en string) string { return en }

type englishBattleT struct{ plainT }

func (englishBattleT) IsEnglish() bool { return true }

func TestEncounterReadingSizeReflowsBothLanguages(t *testing.T) {
	f, err := font.Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	dst := ebiten.NewImage(960, 600)
	defer dst.Deallocate()
	sprite := ebiten.NewImage(320, 200)
	defer sprite.Deallocate()
	old := font.DrawObserver
	defer func() { font.DrawObserver = old }()
	encounter := &battle.State{Site: &battle.Site{}}
	for _, tc := range []struct {
		translator Translator
		lines      []string
		separator  string
	}{
		{englishBattleT{}, []string{"YOU HAVE BEEN", "AMBUSHED BY 2, LEVEL 1", "GOBLINS!"}, " "},
		{plainT{}, []string{"你遇上了任務中", "那些可怕的", "生物！"}, ""},
	} {
		for _, percent := range []int{80, 100, 150} {
			f.SetTextPercent(percent)
			var drawn []string
			font.DrawObserver = func(_, text string) { drawn = append(drawn, text) }
			if err := BattleEncounterCJK(dst, promptSprites{sprite}, f, tc.translator,
				encounter, tc.lines); err != nil {
				t.Fatal(err)
			}
			if got, want := strings.Join(drawn, tc.separator), strings.Join(tc.lines, tc.separator); got != want {
				t.Fatalf("%d%%: got %q, want %q", percent, got, want)
			}
			if slices.Equal(drawn, tc.lines) != (percent == 100) {
				t.Fatalf("%d%%: unexpected row layout %q", percent, drawn)
			}
		}
	}
}

func TestCJKBattleReplayTextFits(t *testing.T) {
	path := os.Getenv("KOL_CJK_BATTLE_TRACE")
	if path == "" {
		path = "../../docs/verification/cjk-ui/longest-battle-20261001/trace.json"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var trace struct {
		Steps []struct {
			Step   int
			Battle *struct {
				Stage     battle.Stage
				Prompt    battle.Prompt
				Encounter []string `json:"encounter_text"`
				Message   []string `json:"exec_text"`
			}
		}
	}
	if err := json.Unmarshal(data, &trace); err != nil {
		t.Fatal(err)
	}
	f, err := font.Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	trans, err := i18n.Load("../../docs/i18n/newchar-zh-Hant.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := trans.LoadBank("../../docs/i18n/ui-zh-Hant.json", town.BankUI); err != nil {
		t.Fatal(err)
	}
	layout := BattleCJKTextLayout()
	type measurements struct {
		pages, maxWidth, maxRows int
	}
	results := map[string]measurements{}
	for _, row := range trace.Steps {
		if row.Battle == nil {
			continue
		}
		state := row.Battle
		var kind string
		var lines []string
		switch {
		case state.Stage == battle.StageEncounter:
			kind, lines = "encounter", state.Encounter
		case state.Prompt == battle.PromptExecuting || state.Prompt == battle.PromptFlee ||
			state.Prompt == battle.PromptPickUp || state.Prompt == battle.PromptArea:
			kind = "message"
			lines = rewrapCJK(f, state.Message, trans, layout[kind].Bounds.Dx())
		}
		if len(lines) == 0 {
			continue
		}
		area := layout[kind]
		result := results[kind]
		result.pages++
		result.maxRows = max(result.maxRows, len(lines))
		for i, line := range lines {
			w, h := f.Measure(line)
			result.maxWidth = max(result.maxWidth, w)
			top := area.Bounds.Min.Add(image.Pt(0, i*area.Step))
			if w > area.Bounds.Dx() || top.Y+h > area.Bounds.Max.Y {
				t.Errorf("步驟 %d %s 第 %d 行超出 %v：%q (%d×%d)",
					row.Step, kind, i+1, area.Bounds, line, w, h)
			}
		}
		results[kind] = result
	}
	for _, kind := range []string{"encounter", "message"} {
		result := results[kind]
		if result.pages == 0 {
			t.Fatalf("重播未涵蓋 %s", kind)
		}
		t.Logf("%s：%d 頁，最寬 %d px，最多 %d 行，安全區 %v",
			kind, result.pages, result.maxWidth, result.maxRows, layout[kind].Bounds)
	}
}

func TestBattleSpellGlossRectsLeaveRoomForIconsAndTwoLines(t *testing.T) {
	const scale = book.CJKScale
	paper, text := battleSpellGlossRects(scale)
	wantPaper := image.Rect(96*scale, 164*scale, 304*scale, 196*scale)
	if paper != wantPaper {
		t.Fatalf("卷軸位置 %v，預期 %v", paper, wantPaper)
	}
	bar := town.IconBar
	icons := image.Rect(bar.X*scale, bar.Y*scale, (bar.X+bar.Step+bar.Width)*scale, (bar.Y+bar.Height)*scale)
	if paper.Min.X-icons.Max.X != 8*scale || !text.In(paper) {
		t.Fatalf("圖示 %v、卷軸 %v、文字 %v", icons, paper, text)
	}
	f, err := font.Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	for i, line := range []string{"Vartwelyrmi：", "布洛姆・疲勞・中等・遠距離"} {
		width, height := f.Measure(line)
		origin := text.Min.Add(image.Pt(0, i*battle.MessageArea.LineHeight*scale))
		lineRect := image.Rectangle{Min: origin, Max: origin.Add(image.Pt(width, height))}
		if !lineRect.In(text) {
			t.Fatalf("第 %d 行超出文字區 %v", i+1, text)
		}
	}
}

func TestEnglishSpellExpiryPossessiveInModernLayout(t *testing.T) {
	f, err := font.Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range [][]string{
		{"ZyX 's spell wears off!"},
		{"ZyX", "'s spell wears off!"},
		{"The RUFFIAN 's spell wears", "off!"},
	} {
		original := strings.Join(in, " ")
		want := strings.Replace(original, " 's spell wears off!", "'s spell wears off!", 1)
		out := rewrapCJK(f, in, englishBattleT{}, 400)
		if got := strings.Join(out, " "); got != want {
			t.Fatalf("法術失效所有格未接回：%q，預期%q", got, want)
		}
		if strings.Join(in, " ") != original {
			t.Fatal("排版修改了來源訊息")
		}
		for _, line := range out {
			if w, _ := f.Measure(line); w > 400 {
				t.Fatalf("法術失效句超寬%d：%q", w, line)
			}
		}
	}
	in := []string{"ZyX 的法術失效了！"}
	if got := strings.Join(rewrapCJK(f, in, plainT{}, 400), ""); got != in[0] {
		t.Fatal("繁中失效句改變", got)
	}
}

func TestEnglishBattleSettlementSeparatesSentences(t *testing.T) {
	f, err := font.Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	in := []string{"you have gained a level!", "ZyX wins a bet!", "Kenneth loses a bet!"}
	out := rewrapCJK(f, in, englishBattleT{}, 400)
	if got := strings.Join(out, " "); got != strings.Join(in, " ") {
		t.Fatalf("英文結算句子黏連或文字遺失：%q", out)
	}
	for _, line := range out {
		if w, _ := f.Measure(line); w > 400 {
			t.Fatalf("英文戰報超寬 %d：%q", w, line)
		}
	}
}

func TestBattleMessageWordSpacingAtEachTextSize(t *testing.T) {
	f, err := font.Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	dst := ebiten.NewImage(960, 600)
	defer dst.Deallocate()
	old := font.DrawObserver
	defer func() { font.DrawObserver = old }()
	for _, c := range []struct {
		translator Translator
		lines      []string
		want       string
	}{
		{englishBattleT{}, []string{"WWWWWWWWWWWWWWWW 's spell", "wears off!"}, "WWWWWWWWWWWWWWWW's spell wears off!"},
		{plainT{}, []string{"Warder", "Knight 的法術失效了！"}, "Warder Knight 的法術失效了！"},
	} {
		original := slices.Clone(c.lines)
		for _, percent := range []int{80, 90, 100, 110, 125, 150} {
			f.SetTextPercent(percent)
			var drawn []string
			font.DrawObserver = func(_, text string) { drawn = append(drawn, text) }
			drawBattleMessageCJK(dst, f, c.translator, c.lines)
			if got := strings.Join(drawn, " "); got != c.want {
				t.Errorf("%d%%: drawn %q, want %q", percent, got, c.want)
			}
			if !slices.Equal(c.lines, original) {
				t.Fatalf("source text changed: %q", c.lines)
			}
		}
	}
}

// 依原版 byte 數斷好的中文要接回整句並依像素寬度重排：行數變少、每行不超寬，
// 英文名字不被切開，內容一字不漏。
func TestRewrapCJKUsesPixelWidth(t *testing.T) {
	f, err := font.Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	in := []string{"這道法術產生了明顯", "負面的效果。Warder", "Knight 撿起了長矛。"}
	out := rewrapCJK(f, in, plainT{}, 400)
	if len(out) >= len(in) {
		t.Fatalf("行數沒有變少：%q", out)
	}
	for _, line := range out {
		if w, _ := f.Measure(line); w > 400 {
			t.Fatalf("超寬 %d：%q", w, line)
		}
	}
	joined := strings.Join(out, "")
	if strings.ReplaceAll(joined, " ", "") != strings.ReplaceAll(strings.Join(in, ""), " ", "") {
		t.Fatalf("內容有遺漏：%q", out)
	}
	if !strings.Contains(strings.Join(out, "\n"), "Warder Knight") && !strings.Contains(strings.Join(out, "\n"), "Warder\nKnight") {
		t.Fatalf("英文名字之間的空白沒有補回：%q", out)
	}
}

func TestBattleMessageDefaultSizeKeepsClosingPunctuation(t *testing.T) {
	f, err := font.Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		text, boundary string
		want           []string
	}{
		{"暴徒擊敗了你們！", "暴徒擊敗了你們", []string{"暴徒擊敗了你", "們！"}},
		{"暴徒擊敗了 Warder！", "暴徒擊敗了 Warder", []string{"暴徒擊敗了", "Warder！"}},
		{"你撿到「釘頭鎚！」", "你撿到「釘頭鎚！", []string{"你撿到「釘頭", "鎚！」"}},
	} {
		width, _ := f.Measure(tc.boundary)
		if got := wrapCJKParagraph(f, tc.text, width); !slices.Equal(got, tc.want) {
			t.Errorf("%q: got %q, want %q", tc.text, got, tc.want)
		}
	}
}
