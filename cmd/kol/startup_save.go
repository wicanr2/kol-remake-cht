package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wicanr2/kol-remake-cht/internal/save"
)

const legacyImportTool = "kol-v1-to-v2"

func readStartupSave(path string) (*save.Save, string, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, "", fmt.Errorf("讀取存檔失敗：%w", err)
	}
	loaded, err := save.Decode(body)
	if err != nil {
		return nil, "", err
	}
	if loaded.Schema == save.Schema {
		return loaded, fmt.Sprintf("%x", sha256.Sum256(body)), nil
	}
	return loaded, "", nil
}

// legacyImportDestination 保留已有進度。自動選定的匯入檔若可確認來源，就續玩該檔。
func legacyImportDestination(source, target, sourceSHA256 string) (string, *save.Save, error) {
	automatic := target == "" || filepath.Clean(target) == filepath.Clean(source)
	if !automatic {
		if dst, err := os.Stat(target); err == nil {
			src, err := os.Stat(source)
			if err != nil {
				return "", nil, err
			}
			automatic = os.SameFile(src, dst)
		}
	}
	if automatic {
		target = source + ".v2.json"
	}
	info, err := os.Lstat(target)
	if os.IsNotExist(err) {
		return target, nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	if automatic && info.Mode().IsRegular() {
		converted, err := save.Read(target)
		if err == nil && converted.Schema == save.CompleteSchema && converted.Origin.Kind == "imported" && converted.Origin.Tool == legacyImportTool {
			// 較早的匯入檔只有工具識別，仍依既有的相鄰檔名續玩。
			if digest := converted.Origin.SourceSHA256; digest == "" || digest == sourceSHA256 {
				return target, converted, nil
			}
		}
	}
	return "", nil, fmt.Errorf("匯入目的地已有檔案，請指定新的 -save 路徑：%s", target)
}

// resolveUserPaths 讓玩家指定的檔案相對於啟動位置。AppImage 的 AppRun 先切到資源目錄，
// 並以 KOL_LAUNCH_DIR 傳入切換前的位置。
func resolveUserPaths(paths ...*string) error {
	launchDir := os.Getenv("KOL_LAUNCH_DIR")
	for _, path := range paths {
		if *path == "" || filepath.IsAbs(*path) {
			continue
		}
		if filepath.IsAbs(launchDir) {
			*path = filepath.Join(launchDir, *path)
			continue
		}
		abs, err := filepath.Abs(*path)
		if err != nil {
			return err
		}
		*path = abs
	}
	return nil
}

// interactiveSavePaths 只供互動入口使用；批次重播仍須明確指定輸入。
func interactiveSavePaths(writePath, readPath string, explicitLoad bool) (string, string, error) {
	if writePath == "" {
		if readPath != "" {
			writePath = readPath
		} else {
			var err error
			writePath, err = defaultSavePath()
			if err != nil {
				return "", "", err
			}
		}
	}
	if readPath != "" || explicitLoad {
		return writePath, readPath, nil
	}
	info, err := os.Stat(writePath)
	if os.IsNotExist(err) {
		return writePath, "", nil
	}
	if err != nil {
		return "", "", err
	}
	if !info.Mode().IsRegular() {
		return "", "", fmt.Errorf("存檔不是一般檔案：%s", writePath)
	}
	return writePath, writePath, nil
}
