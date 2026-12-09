package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wicanr2/kol-remake-cht/internal/battle"
	"github.com/wicanr2/kol-remake-cht/internal/font"
	"github.com/wicanr2/kol-remake-cht/internal/i18n"
	"github.com/wicanr2/kol-remake-cht/internal/roster"
	"github.com/wicanr2/kol-remake-cht/internal/save"
	"github.com/wicanr2/kol-remake-cht/internal/screen"
	"github.com/wicanr2/kol-remake-cht/internal/town"
	"github.com/wicanr2/kol-remake-cht/internal/world"
)

func TestToolbarTextFitsButtons(t *testing.T) {
	root, e := fs.Sub(toolbarFonts, "toolbarfont")
	if e != nil {
		t.Fatal(e)
	}
	f, e := font.LoadFS(root, "toolbar")
	if e != nil {
		t.Fatal(e)
	}
	for _, set := range []struct {
		labels []string
		rects  [][4]int
	}{
		{[]string{"原貌", "HD畫面", "輔助 F8", "配樂 F9", "畫面 F10", "暫停", "快捷鍵", "收起 F12"}, nil},
		{[]string{"玩家不疲勞：關", "敵疲勞：6倍", "免怯戰：關", "角色強化（永久）", "戰鬥輔助歸零"}, nil},
	} {
		for i, label := range set.labels {
			r := toolbarTop[i]
			if len(set.labels) == 5 {
				r = toolbarQuick[i]
			}
			w, h := f.Measure(label)
			if w > r.Dx()-12 || h > r.Dy()-8 {
				t.Fatalf("文字超框：%s %dx%d", label, w, h)
			}
			dst := screen.NewCanvasScaled(3).Image()
			if f.Draw(dst, 0, 0, label, 255, 255, 255) != len([]rune(label)) {
				t.Fatal("工具列缺字", label)
			}
		}
	}
}

func TestRepeatShotToolbarTextFits(t *testing.T) {
	root, err := fs.Sub(toolbarFonts, "toolbarfont")
	if err != nil {
		t.Fatal(err)
	}
	face, err := font.LoadFS(root, "toolbar")
	if err != nil {
		t.Fatal(err)
	}
	cjk, err := font.Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	g := &game{cjk: cjk}
	g.toolbar.face = face
	for _, c := range []struct {
		text string
		max  int
	}{
		{"重複射擊：關", 212}, {"Repeat shot: Off", 212},
		{"彈藥用完，請重新選擇指令。", 506}, {"請先裝填，或重新選擇指令。", 506},
		{"武器無法使用，請重新選擇指令。", 506}, {"原目標已失效，請重新選擇指令。", 506},
		{"Target lost. Choose another command.", 506},
	} {
		f := g.toolbarTextFont(c.text)
		w, h := f.Measure(c.text)
		if w > c.max || h > 24 {
			t.Fatalf("文字超框：%q %dx%d", c.text, w, h)
		}
		for _, ch := range c.text {
			if ch != ' ' && !f.HasRune(ch) {
				t.Fatalf("文字缺字：%q 的 %q", c.text, ch)
			}
		}
	}
}

func TestToolbarHelpTextFitsBothLanguages(t *testing.T) {
	root, err := fs.Sub(toolbarFonts, "toolbarfont")
	if err != nil {
		t.Fatal(err)
	}
	face, err := font.LoadFS(root, "toolbar")
	if err != nil {
		t.Fatal(err)
	}
	cjk, err := font.Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	labels := &i18n.Table{}
	if err := labels.LoadInterface("../../docs/i18n/interface.tsv"); err != nil {
		t.Fatal(err)
	}
	g := &game{cjk: cjk, interfaceStrings: labels}
	g.toolbar.face = face
	for _, language := range []string{"en", "zh-Hant"} {
		labels.Language = language
		for _, speed := range []string{"1", "1.5", "2"} {
			label := fmt.Sprintf(g.interfaceText("remake.assist.marker_speed"), speed)
			font := g.toolbarTextFont(label)
			box := toolbarQuick[battleMarkerSpeedButton]
			if w, h := font.Measure(label); w > box.Dx()-12 || h > box.Dy()-8 {
				t.Errorf("%s 圓環速度超框：%q %dx%d", language, label, w, h)
			}
			for _, r := range label {
				if r != ' ' && !font.HasRune(r) {
					t.Errorf("%s 圓環速度缺字：%q", language, r)
				}
			}
		}
		for _, entry := range []string{"live", "controls", "pause", "navigate", "numbers", "assists", "release"} {
			text := g.interfaceText("remake.help." + entry)
			font := g.toolbarTextFont(text)
			if w, h := font.Measure(text); w > 656 || h > 40 {
				t.Errorf("%s/%s 說明超框：%dx%d", language, entry, w, h)
			}
			for _, r := range text {
				if r != ' ' && !font.HasRune(r) {
					t.Errorf("%s/%s 缺字：%q", language, entry, r)
				}
			}
		}
	}
}

func TestToolbarPreferencesColdStartAndCorruption(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prefs", "toolbar.json")
	p, e := loadToolbarPreferences(path)
	if e != nil || p != defaultToolbarPreferences() {
		t.Fatal(p, e)
	}
	p.Stats = "110"
	p.EnemyMultiplier = 3
	if e = saveToolbarPreferences(path, p); e != nil {
		t.Fatal(e)
	}
	got, e := loadToolbarPreferences(path)
	if e != nil || got != p {
		t.Fatal(got, e)
	}
	var cold toolbarState
	cold.prefs = got
	if cold.assist.NoFatigue || cold.assist.FearImmune || cold.assist.Multiplier() != 1 {
		t.Fatal("重開自動啟用輔助")
	}
	for _, raw := range []string{`{"repeat_shot":true}`, `{"repeat_shot":true,"battle_marker_speed_percent":900}`} {
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		got, e = loadToolbarPreferences(path)
		if e != nil || got.BattleMarkerSpeedPercent != normalBattleMarkerSpeed || !got.RepeatShot {
			t.Fatalf("舊設定或無效倍率讀回錯誤：%v，%+v", e, got)
		}
	}
	for _, raw := range []string{"{", `{"enemy_multiplier":99}`, `{"enemy_multiplier":6,"stats_floor":"999"}`} {
		os.WriteFile(path, []byte(raw), 0600)
		got, e = loadToolbarPreferences(path)
		if e == nil || got != defaultToolbarPreferences() {
			t.Fatal("壞偏好沒有回預設", raw, got, e)
		}
	}
}

func TestToolbarActionsReachBattleAndHiddenControlsReturn(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := &battle.State{Actors: []battle.Actor{{Side: battle.SideParty, Head: 10, Chest: 10, Fatigue: 300}}}
	g := &game{quest: &questBattle{state: s}}
	g.toolbar.prefs = defaultToolbarPreferences()
	g.toolbarAction(8)
	g.toolbarAction(9)
	g.toolbarAction(10)
	if s.Actors[0].Fatigue != 0 || !s.Assistance.FearImmune || s.Assistance.Multiplier() != 6 {
		t.Fatal("工具列沒有接到正式戰鬥")
	}
	g.toolbarAction(12)
	if s.Assistance.NoFatigue || s.Assistance.FearImmune || s.Assistance.Multiplier() != 1 {
		t.Fatal("歸零沒有返回原規則")
	}
	g.toolbar.quick, g.toolbar.character = true, true
	g.toolbarAction(7)
	if !g.toolbar.hidden || g.toolbar.quick || g.toolbar.character {
		t.Fatal("收合後留下不可見的設定頁")
	}
	g.toolbarAction(2)
	if g.toolbar.hidden || !g.toolbar.quick {
		t.Fatal("F8無法找回設定")
	}
	g.toolbarAction(13)
	path, err := toolbarPreferencesPath()
	if err != nil {
		t.Fatal(err)
	}
	prefs, err := loadToolbarPreferences(path)
	if err != nil || !prefs.RepeatShot {
		t.Fatalf("重複射擊開關未保存：%v", err)
	}
	g.toolbarAction(13)
	prefs, err = loadToolbarPreferences(path)
	if err != nil || prefs.RepeatShot {
		t.Fatalf("關閉重複射擊未保存：%v", err)
	}
	for _, want := range []int{150, 200, normalBattleMarkerSpeed} {
		g.toolbarAction(8 + battleMarkerSpeedButton)
		prefs, err = loadToolbarPreferences(path)
		if err != nil || prefs.BattleMarkerSpeedPercent != want {
			t.Fatalf("圓環速度保存為 %d，應為 %d：%v", prefs.BattleMarkerSpeedPercent, want, err)
		}
	}
}

func TestToolbarViewportMapping(t *testing.T) {
	for _, scale := range []int{1, 3, 6} {
		g := &game{interactive: true, canvas: screen.NewCanvasScaled(scale)}
		for _, quick := range []bool{false, true} {
			for _, hidden := range []bool{false, true} {
				g.toolbar.quick, g.toolbar.hidden = quick, hidden
				w, h := g.desktopSize()
				native := g.canvas.Image().Bounds().Dx()
				if w < 960 || h != 600*w/960+g.toolbarHeader()*w/960 {
					t.Fatal("桌面尺寸錯誤")
				}
				x, y := g.gamePoint(w/2, g.toolbarHeader()*w/960+100*w/960)
				if x != native/2 || y != 100*native/960 {
					t.Fatal("遊戲滑鼠座標錯誤", scale, x, y)
				}
				if !hidden {
					x, y = g.gamePoint(50, 2)
					if x != -1000 || y != -1000 {
						t.Fatal("工具列穿透遊戲")
					}
				}
			}
		}
	}
}

func TestAssistanceFullSaveAndBattleWriteGuard(t *testing.T) {
	m := town.Member{ID: "PLAYER", Name: "PLAYER", Gold: 100, Sheet: &town.Sheet{Weapons: []town.WeaponRow{{Offence: 12, Defence: 13}}}}
	m.SyncCarried()
	s := &town.Session{Party: []town.Member{m}, Outdoor: &town.Outdoor{}}
	r := &roster.Roster{Slots: make([]roster.Slot, 16)}
	r.Slots[0] = roster.Slot{Slot: 0, ID: m.ID, Name: m.Name, Occupied: true}
	w := &world.Screen{Travel: &world.Travel{}, Clock: world.NewClock()}
	g := &game{play: s, quest: &questBattle{state: &battle.State{}}}
	g.strings = i18n.English()
	if err := g.strings.LoadInterface("../../docs/i18n/interface.tsv"); err != nil {
		t.Fatal(err)
	}
	g.strengthenFromToolbar("gold", "9000")
	for language, want := range map[string]string{"en": "Finish the battle first.", "zh-Hant": "戰鬥結束後才能修改角色"} {
		g.strings.Language = language
		if s.Party[0].Gold != 100 || g.toolbarStatusText(g.toolbar.message) != want {
			t.Fatal("戰鬥中改寫角色或錯誤訊息未隨語言更新", language)
		}
	}
	g.quest = nil
	for _, x := range []struct {
		k string
		n int
	}{{"stats", 110}, {"skills", 200}, {"gold", 9000}} {
		if _, e := s.Strengthen(false, x.k, x.n); e != nil {
			t.Fatal(e)
		}
	}
	out, e := buildCompleteSave(s, w, r, false)
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "save.dat")
	if e = save.Write(path, out); e != nil {
		t.Fatal(e)
	}
	loaded, e := save.Read(path)
	if e != nil {
		t.Fatal(e)
	}
	party := savedParty(loaded)
	if !reflect.DeepEqual(party[0].Sheet, s.Party[0].Sheet) || party[0].Gold != 9000 {
		t.Fatal("永久強化沒有完整保存")
	}
	ss, rr := &town.Session{}, &roster.Roster{}
	if e = restoreRoster(loaded, rr, ss); e != nil {
		t.Fatal(e)
	}
	if ss.Roster[0].Member().Gold != 9000 || ss.Roster[0].Member().Sheet.Stats[0] != 165 {
		t.Fatal("名冊重載丟失強化")
	}
	raw, _ := json.Marshal(loaded)
	var fields map[string]any
	json.Unmarshal(raw, &fields)
	if loaded.Schema != save.CompleteSchema || fields["assistance"] != nil {
		t.Fatal("擴張了遊戲存檔格式")
	}
}

func TestToolbarStatusFollowsLanguage(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	root, err := fs.Sub(toolbarFonts, "toolbarfont")
	if err != nil {
		t.Fatal(err)
	}
	face, err := font.LoadFS(root, "toolbar")
	if err != nil {
		t.Fatal(err)
	}
	table := i18n.English()
	if err := table.LoadInterface("../../docs/i18n/interface.tsv"); err != nil {
		t.Fatal(err)
	}
	member := town.Member{ID: "PLAYER", Name: "PLAYER", Gold: 100, Sheet: &town.Sheet{}}
	g := &game{
		strings: table, localeApply: func(string) {},
		play: &town.Session{Party: []town.Member{member}, Outdoor: &town.Outdoor{}},
	}
	g.toolbar.prefs = defaultToolbarPreferences()
	g.strengthenFromToolbar("gold", "9000")

	for _, check := range []struct{ language, want string }{
		{"en", "Characters updated (1). Stay at an inn to save."},
		{"zh-Hant", "已套用1名角色；住宿時保存"},
		{"en", "Characters updated (1). Stay at an inn to save."},
	} {
		if err := g.setLanguage(check.language); err != nil {
			t.Fatal(err)
		}
		if got := g.toolbarStatusText(g.toolbar.message); got != check.want || g.play.Party[0].Gold != 9000 {
			t.Fatalf("%s: %q, gold=%d", check.language, got, g.play.Party[0].Gold)
		}
		if got := fitToolbarText(face, check.want, 656); got != check.want {
			t.Fatalf("%s: 結果文字遭截斷 %q", check.language, got)
		}
	}
}

func TestLiveGraphicsNoticeSurvivesLanguageChoice(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	table := i18n.English()
	if err := table.LoadInterface("../../docs/i18n/interface.tsv"); err != nil {
		t.Fatal(err)
	}
	g := &game{strings: table, hdDir: t.TempDir(), hdLanguage: "en", localeApply: func(string) {}}
	g.toolbar.prefs = defaultToolbarPreferences()
	g.toggleLiveGraphics()
	if !g.toolbar.help || g.toolbar.message.key != "remake.error.hd.missing" || g.hd != nil || g.toolbar.prefs.Graphics != "ega" {
		t.Fatalf("缺少 HD 時應保留原貌並顯示提示：%+v", g.toolbar.message)
	}
	g.openLiveMenu(1)
	g.applyLiveChoice(0)
	if !g.toolbar.help || g.toolbar.menu != 0 || g.toolbarStatusText(g.toolbar.message) != "此版本沒有可用的HD素材" {
		t.Fatalf("語言切換後未保留提示：%+v", g.toolbar.message)
	}
}
