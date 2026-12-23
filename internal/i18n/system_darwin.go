//go:build darwin

package i18n

import (
	"os/exec"
	"regexp"
)

var appleLang = regexp.MustCompile(`"([^"]+)"`)

func systemLanguageTags() []string {
	out, err := exec.Command("defaults", "read", "-g", "AppleLanguages").Output()
	if err != nil {
		return nil
	}
	matches := appleLang.FindAllStringSubmatch(string(out), -1)
	tags := make([]string, 0, len(matches))
	for _, m := range matches {
		tags = append(tags, m[1])
	}
	return tags
}
