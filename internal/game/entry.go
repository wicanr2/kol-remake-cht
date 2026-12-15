package game

import (
	"errors"
	"fmt"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
)

// Main 是桌面版入口：照命令列旗標執行；批次模式截圖後結束，互動模式開視窗玩到關閉。
func Main() {
	run(os.Args[1:], runWindow)
}

// runWindow 開桌面視窗跑遊戲，關閉後停掉配樂與標題音效。
func runWindow(g *game, width, height int) error {
	ebiten.SetWindowSize(width, height)
	ebiten.SetWindowTitle("武士傳說")
	err := ebiten.RunGame(g)
	if g.music != nil {
		g.music.close()
	}
	if g.titleSound != nil {
		g.titleSound.stop()
	}
	return err
}

// configDirOverride 由行動版指定；空字串時用作業系統的設定目錄。
var configDirOverride string

// userConfigDir 是存檔、偏好與回合存檔的根目錄，底下再分 kol-remake-cht/。
// Go 在 Android 上要有 XDG_CONFIG_HOME 或 HOME 才算得出 os.UserConfigDir，App 程序通常兩者都沒有，
// 所以行動版由 App 把私有目錄傳進來。
func userConfigDir() (string, error) {
	if configDirOverride != "" {
		return configDirOverride, nil
	}
	return os.UserConfigDir()
}

// NewMobile 以預設旗標在目前工作目錄載入資料，回傳交給 ebitenmobile 的遊戲物件，不開視窗。
// 呼叫前工作目錄要已經是素材所在處；configDir 是 App 的私有目錄，存檔與偏好放在這裡。
// 旗標登記在全域 flag.CommandLine，一個程序只能呼叫一次。行動版一律是觸控版面（SPEC-047）；
// logInput 為真時把觸控與輸入 token 印到 stderr（logcat），供模擬器驗收判讀。
func NewMobile(configDir string, logInput bool) (ebiten.Game, error) {
	if configDir == "" {
		return nil, errors.New("行動版要指定設定目錄")
	}
	configDirOverride = configDir
	var args []string
	if logInput {
		args = []string{"-log-input"}
	}
	var out *game
	run(args, func(g *game, _, _ int) error {
		out = g
		return nil
	})
	if out == nil {
		return nil, errors.New("預設旗標沒有進入互動模式")
	}
	out.enableTouch(1, false)
	return out, nil
}

// MobileStatus 回傳行動版診斷用的一行狀態：場景、標題畫格、是否已繪、繪圖錯誤與畫布大小。
// 只供 logcat 記錄，不影響遊戲。
func MobileStatus(eg ebiten.Game) string {
	g, ok := eg.(*game)
	if !ok || g == nil {
		return "非遊戲物件"
	}
	b := g.outputCanvas().Image().Bounds()
	w, h := g.desktopSize()
	return fmt.Sprintf("scene=%v title_frame=%d drawn=%t draw_err=%v canvas=%dx%d layout=%dx%d",
		g.snapshot()["scene"], g.frame.Index, g.drawn, g.drawErr, b.Dx(), b.Dy(), w, h)
}
