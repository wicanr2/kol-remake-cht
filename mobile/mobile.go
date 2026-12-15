// Package mobile 是 Android 版的綁定入口（SPEC-047）。ebitenmobile bind 只能綁非 main 套件，
// 遊戲本體在 internal/game，這裡只負責啟動順序。
//
// App 啟動時 Java 先把 APK 內的素材解到私有目錄，再呼叫 Start。遊戲在下一次 Update 才載入：
// 載入在遊戲執行緒上跑，不卡住 Android 的介面執行緒。載入前畫面全黑；失敗時印出原因，不靜默。
package mobile

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"

	"github.com/wicanr2/kol-remake-cht/internal/game"
)

// AssetList 是 APK 素材清單的檔名，放在素材根目錄。每行是「SHA-256<TAB>位元組<TAB>相對路徑」。
const AssetList = "kol-android-assets.tsv"

type boot struct {
	mu                       sync.Mutex
	dataDir, configDir, lang string
	logInput                 bool
	requested                bool
	inner                    ebiten.Game
	err                      error
	updates, draws           int
	updateErr                bool
	layoutW, layoutH         int
}

var app = &boot{}

// Start 由 Java 在素材解完後呼叫一次。dataDir 是素材根目錄，configDir 放存檔與偏好，
// languageTag 是系統語言（例如 zh-TW），交給遊戲的語言偵測。logInput 由啟動 Intent 的
// `log_input` 決定，為真時把觸控與輸入 token 印到 logcat，供模擬器驗收判讀。
func Start(dataDir, configDir, languageTag string, logInput bool) {
	app.mu.Lock()
	defer app.mu.Unlock()
	if app.requested {
		return
	}
	app.dataDir, app.configDir, app.lang, app.logInput = dataDir, configDir, languageTag, logInput
	app.requested = true
}

// Back 是系統返回鍵，由 Activity 的返回回呼在介面執行緒呼叫；遊戲在下一次 Update 依 D7 處理。
// 遊戲還沒載入時沒有作用。
func Back() { game.RequestBack() }

// Dummy 讓 gobind 一定有可匯出的函式；Java 端不呼叫。
func Dummy() {}

func (b *boot) Update() error {
	if b.inner == nil && b.err == nil {
		b.mu.Lock()
		ready := b.requested
		b.mu.Unlock()
		if !ready {
			return nil
		}
		b.inner, b.err = load(b.dataDir, b.configDir, b.lang, b.logInput)
		if b.err != nil {
			fmt.Fprintln(os.Stderr, "kol:", b.err)
		} else {
			fmt.Fprintln(os.Stderr, "kol: 素材核對通過，遊戲已載入")
		}
	}
	if b.inner == nil {
		return nil
	}
	b.updates++
	if b.updates%600 == 1 {
		// 約每十秒記一行狀態到 logcat，模擬器與實機都能確認遊戲有在前進、畫面有在繪製。
		fmt.Fprintf(os.Stderr, "kol: updates=%d draws=%d tps=%.1f fps=%.1f outside=%dx%d %s\n",
			b.updates, b.draws, ebiten.ActualTPS(), ebiten.ActualFPS(), b.layoutW, b.layoutH, game.MobileStatus(b.inner))
	}
	err := b.inner.Update()
	if err != nil && !b.updateErr {
		b.updateErr = true
		fmt.Fprintln(os.Stderr, "kol: 遊戲停止：", err)
	}
	return err
}

func (b *boot) Draw(screen *ebiten.Image) {
	switch {
	case b.inner != nil:
		b.draws++
		b.inner.Draw(screen)
	case b.err != nil:
		ebitenutil.DebugPrint(screen, b.err.Error())
	}
}

func (b *boot) Layout(w, h int) (int, int) {
	b.layoutW, b.layoutH = w, h
	if b.inner != nil {
		return b.inner.Layout(w, h)
	}
	return 960, 600
}

// load 核對素材清單後切到素材目錄，再以預設旗標建立遊戲。
func load(dataDir, configDir, lang string, logInput bool) (ebiten.Game, error) {
	if err := VerifyAssets(dataDir); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		return nil, err
	}
	if err := os.Chdir(dataDir); err != nil {
		return nil, err
	}
	if lang != "" {
		_ = os.Setenv("LANG", lang)
	}
	return game.NewMobile(configDir, logInput)
}

// VerifyAssets 依素材清單逐檔核對大小與 SHA-256；缺檔、多出路徑跳脫或雜湊不符都失敗。
func VerifyAssets(dataDir string) error {
	f, err := os.Open(filepath.Join(dataDir, AssetList))
	if err != nil {
		return fmt.Errorf("素材清單：%w", err)
	}
	defer f.Close()
	rows := 0
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		line := scan.Text()
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) != 3 {
			return fmt.Errorf("素材清單第 %d 行格式不符", rows+1)
		}
		size, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil {
			return fmt.Errorf("素材清單第 %d 行大小：%w", rows+1, err)
		}
		rel := filepath.FromSlash(parts[2])
		if !filepath.IsLocal(rel) {
			return fmt.Errorf("素材路徑跳出素材目錄：%s", parts[2])
		}
		if err := verifyFile(filepath.Join(dataDir, rel), size, parts[0]); err != nil {
			return fmt.Errorf("%s：%w", parts[2], err)
		}
		rows++
	}
	if err := scan.Err(); err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("素材清單是空的")
	}
	return nil
}

func verifyFile(path string, size int64, want string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return err
	}
	if n != size {
		return fmt.Errorf("大小 %d，清單是 %d", n, size)
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		return fmt.Errorf("SHA-256 %s，清單是 %s", got, want)
	}
	return nil
}
