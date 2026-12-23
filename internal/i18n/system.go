package i18n

import (
	"os"
	"strings"
)

// DetectSystem 读取系统语言，对不上 8 种支持语言时返回英文。
func DetectSystem() Locale {
	for _, tag := range systemLanguageTags() {
		if loc := Match(normalizeTag(tag)); loc != "" {
			return loc
		}
	}
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if loc := Match(normalizeTag(os.Getenv(key))); loc != "" {
			return loc
		}
	}
	return En
}

func normalizeTag(raw string) string {
	tag := strings.TrimSpace(raw)
	if i := strings.IndexAny(tag, ".@"); i >= 0 {
		tag = tag[:i]
	}
	return tag
}
