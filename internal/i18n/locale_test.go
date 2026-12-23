package i18n

import "testing"

func TestMatch(t *testing.T) {
	cases := map[string]Locale{
		"en-US":      En,
		"zh":         ZhCN,
		"zh-CN":      ZhCN,
		"zh-Hans-SG": ZhCN,
		"zh-TW":      ZhTW,
		"zh-HK":      ZhTW,
		"zh-Hant":    ZhTW,
		"ja-JP":      Ja,
		"ko-KR":      Ko,
		"es-MX":      Es,
		"fr-FR":      Fr,
		"de-DE":      De,
		"pt-BR":      "",
	}
	for in, want := range cases {
		if got := Match(in); got != want {
			t.Fatalf("%s: got %s want %s", in, got, want)
		}
	}
}

func TestNormalizePref(t *testing.T) {
	if NormalizePref("") != "system" || NormalizePref("zh") != "zh-CN" || NormalizePref("nope") != "system" {
		t.Fatal("语言偏好归一化不符合预期")
	}
	if NormalizeTheme("dark") != "dark" || NormalizeTheme("") != "system" {
		t.Fatal("主题偏好归一化不符合预期")
	}
}

func TestMenu(t *testing.T) {
	if Menu(ZhCN).File != "文件" || Menu(En).Open != "Open Files…" || Menu("").File == "" || Menu(ZhCN).Record != "录制与推流" {
		t.Fatal("菜单文案不符合预期")
	}
	if Menu(Es).Image == Menu(Es).Picture || Menu(Fr).Image == Menu(Fr).Picture || Menu(De).Image == Menu(De).Picture {
		t.Fatal("图像和画面的菜单名不能相同")
	}
	if Menu(ZhCN).Usage != "使用说明" || Menu(En).About != "About Travisher" {
		t.Fatal("帮助菜单文案不符合预期")
	}
}
