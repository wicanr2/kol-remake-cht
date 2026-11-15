package i18n

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"
)

// English 使用原始英文資料及現代版面。nil Table 仍保留舊版英文對拍入口。
func English() *Table {
	return &Table{Language: "en", entries: map[string]Entry{}}
}

func (t *Table) IsEnglish() bool { return t == nil || t.Language == "en" }

// LoadInterface 載入重製版介面。新文字使用穩定 key，不把顯示文字用作資料識別。
// 整份通過才更新，避免損壞檔留下半張表。
func (t *Table) LoadInterface(path string) error {
	if t == nil {
		return fmt.Errorf("介面字串表是空的")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !utf8.Valid(raw) {
		return fmt.Errorf("介面字串表不是有效 UTF-8")
	}
	r := csv.NewReader(strings.NewReader(string(raw)))
	r.Comma, r.FieldsPerRecord = '\t', 5
	rows, err := r.ReadAll()
	if err != nil {
		return err
	}
	if len(rows) < 2 || strings.Join(rows[0], "\t") != "key\ten\tzh-Hant\tstatus\tsource" {
		return fmt.Errorf("介面字串表欄位不符或為空")
	}
	entries := make(map[string]Entry, len(rows)-1)
	for i, row := range rows[1:] {
		key, en, zh, status, source := row[0], row[1], row[2], row[3], row[4]
		if key == "" || en == "" || zh == "" || source == "" ||
			(status != "核准" && status != "暫譯") || entries[key].En != "" ||
			!strings.HasPrefix(key, "remake.") || strings.ContainsAny(key, " \r\n\t") ||
			strings.ContainsAny(en+zh, "\r\n\t") {
			return fmt.Errorf("介面字串表第 %d 行無效", i+2)
		}
		if strings.HasPrefix(formatVerbs(en), "invalid:") || formatVerbs(en) != formatVerbs(zh) {
			return fmt.Errorf("介面字串表第 %d 行格式參數不符", i+2)
		}
		entries[key] = Entry{En: en, Zh: zh, Status: status, Note: source}
	}
	t.interfaceEntries = entries
	t.missingInterface = map[string]bool{}
	return nil
}

// 新介面目前只使用簡單的 %d／%s 與 %%；拒絕其他格式，避免翻譯改動型別。
func formatVerbs(text string) string {
	var verbs strings.Builder
	for i := 0; i < len(text); i++ {
		if text[i] != '%' {
			continue
		}
		i++
		if i >= len(text) || !strings.ContainsRune("ds%", rune(text[i])) {
			return "invalid:" + text
		}
		if text[i] != '%' {
			verbs.WriteByte(text[i])
		}
	}
	return verbs.String()
}

func (t *Table) interfaceText(key string) string {
	if entry, ok := t.interfaceEntries[key]; ok {
		if t.IsEnglish() {
			return entry.En
		}
		return entry.Zh
	}
	if t.missingInterface == nil {
		t.missingInterface = map[string]bool{}
	}
	if !t.missingInterface[key] {
		fmt.Fprintf(os.Stderr, "i18n missing key=%s language=%s\n", key, t.Language)
		t.missingInterface[key] = true
	}
	return "[" + key + "]"
}
