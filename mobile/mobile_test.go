package mobile

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeAssets(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	var list strings.Builder
	for name, body := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256([]byte(body))
		fmt.Fprintf(&list, "%s\t%d\t%s\n", hex.EncodeToString(sum[:]), len(body), name)
	}
	if err := os.WriteFile(filepath.Join(dir, AssetList), []byte(list.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestVerifyAssetsAcceptsMatchingFiles(t *testing.T) {
	dir := writeAssets(t, map[string]string{"assets/a.png": "png", "docs/i18n/b.json": "{}"})
	if err := VerifyAssets(dir); err != nil {
		t.Fatal(err)
	}
}

func TestVerifyAssetsRejectsChangedOrMissingFiles(t *testing.T) {
	dir := writeAssets(t, map[string]string{"assets/a.png": "png"})
	if err := os.WriteFile(filepath.Join(dir, "assets/a.png"), []byte("pnG"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := VerifyAssets(dir); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("改過內容應失敗，得到 %v", err)
	}
	if err := os.Remove(filepath.Join(dir, "assets/a.png")); err != nil {
		t.Fatal(err)
	}
	if err := VerifyAssets(dir); err == nil {
		t.Fatal("缺檔應失敗")
	}
}

func TestVerifyAssetsRejectsEscapingAndEmptyLists(t *testing.T) {
	dir := t.TempDir()
	bad := "0000\t1\t../outside.png\n"
	if err := os.WriteFile(filepath.Join(dir, AssetList), []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := VerifyAssets(dir); err == nil || !strings.Contains(err.Error(), "跳出") {
		t.Fatalf("跳出素材目錄應失敗，得到 %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, AssetList), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := VerifyAssets(dir); err == nil {
		t.Fatal("空清單應失敗")
	}
}
