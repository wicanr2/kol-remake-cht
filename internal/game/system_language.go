package game

import (
	"os"
	"strings"
)

// Only the two available UI languages are selected. All Chinese locales use zh-Hant.
func languageForPreferences(tags []string) string {
	for _, tag := range tags {
		tag = strings.ToLower(strings.TrimSpace(tag))
		tag = strings.ReplaceAll(tag, "_", "-")
		tag = strings.Split(strings.Split(tag, ".")[0], "@")[0]
		if tag == "zh" || strings.HasPrefix(tag, "zh-") {
			return "zh-Hant"
		}
		if tag == "en" || strings.HasPrefix(tag, "en-") || tag == "c" || tag == "posix" {
			return "en"
		}
	}
	return "en"
}

func environmentLanguages(getenv func(string) string) []string {
	effective := ""
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if value := getenv(key); value != "" {
			effective = value
			break
		}
	}
	base := strings.ToUpper(strings.Split(effective, ".")[0])
	if base == "C" || base == "POSIX" {
		return []string{"en"}
	}
	var tags []string
	if value := getenv("LANGUAGE"); value != "" {
		tags = strings.Split(value, ":")
	}
	return append(tags, effective)
}

func systemLanguage() string {
	if languages := nativeSystemLanguages(); len(languages) != 0 {
		return languageForPreferences(languages)
	}
	return languageForPreferences(environmentLanguages(os.Getenv))
}

func startupLanguage(argument string, explicit bool, saved, detected string) string {
	if explicit {
		return argument
	}
	if saved != "" {
		return saved
	}
	return detected
}
