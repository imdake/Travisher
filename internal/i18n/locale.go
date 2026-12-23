package i18n

import "strings"

// Locale 是界面支持的语言。system 表示跟随系统。
type Locale string

const (
	System Locale = "system"
	En     Locale = "en"
	ZhCN   Locale = "zh-CN"
	ZhTW   Locale = "zh-TW"
	Ja     Locale = "ja"
	Ko     Locale = "ko"
	Es     Locale = "es"
	Fr     Locale = "fr"
	De     Locale = "de"
)

// Match 把 BCP-47 标签归一成 8 种支持语言之一。无法识别时返回空。
func Match(raw string) Locale {
	tag := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(raw), "_", "-"))
	if tag == "" {
		return ""
	}
	switch {
	case tag == "en" || strings.HasPrefix(tag, "en-"):
		return En
	case tag == "zh-tw" || tag == "zh-hk" || tag == "zh-mo" || strings.HasPrefix(tag, "zh-hant"):
		return ZhTW
	case tag == "zh" || tag == "zh-cn" || tag == "zh-sg" || strings.HasPrefix(tag, "zh-hans") || strings.HasPrefix(tag, "zh-"):
		return ZhCN
	case tag == "ja" || strings.HasPrefix(tag, "ja-"):
		return Ja
	case tag == "ko" || strings.HasPrefix(tag, "ko-"):
		return Ko
	case tag == "es" || strings.HasPrefix(tag, "es-"):
		return Es
	case tag == "fr" || strings.HasPrefix(tag, "fr-"):
		return Fr
	case tag == "de" || strings.HasPrefix(tag, "de-"):
		return De
	default:
		return ""
	}
}

// NormalizePref 把设置里的语言偏好收成 system 或 8 种语言之一。
func NormalizePref(raw string) string {
	if raw == "" || raw == string(System) {
		return string(System)
	}
	if loc := Match(raw); loc != "" {
		return string(loc)
	}
	return string(System)
}

// NormalizeTheme 把主题偏好收成 light、dark 或 system。
func NormalizeTheme(raw string) string {
	switch raw {
	case "light", "dark", "system":
		return raw
	default:
		return "system"
	}
}

var dialogs = map[Locale]map[string]string{
	ZhCN: {
		"pickMedia":  "选择媒体文件",
		"pickFilter": "媒体、图片和字幕",
		"pickFFmpeg": "选择 ffmpeg 所在文件夹",
	},
	ZhTW: {
		"pickMedia":  "選擇媒體檔案",
		"pickFilter": "媒體、圖片和字幕",
		"pickFFmpeg": "選擇 ffmpeg 所在資料夾",
	},
	En: {
		"pickMedia":  "Choose media files",
		"pickFilter": "Media, images, and subtitles",
		"pickFFmpeg": "Choose the folder that contains ffmpeg",
	},
	Ja: {
		"pickMedia":  "メディアファイルを選択",
		"pickFilter": "メディア、画像、字幕",
		"pickFFmpeg": "ffmpeg のあるフォルダを選択",
	},
	Ko: {
		"pickMedia":  "미디어 파일 선택",
		"pickFilter": "미디어, 이미지, 자막",
		"pickFFmpeg": "ffmpeg가 있는 폴더 선택",
	},
	Es: {
		"pickMedia":  "Elegir archivos multimedia",
		"pickFilter": "Medios, imágenes y subtítulos",
		"pickFFmpeg": "Elegir la carpeta de ffmpeg",
	},
	Fr: {
		"pickMedia":  "Choisir des fichiers multimédias",
		"pickFilter": "Médias, images et sous-titres",
		"pickFFmpeg": "Choisir le dossier de ffmpeg",
	},
	De: {
		"pickMedia":  "Mediendateien auswählen",
		"pickFilter": "Medien, Bilder und Untertitel",
		"pickFFmpeg": "Ordner mit ffmpeg auswählen",
	},
}

// Dialog 返回原生对话框文案。未知语言时回退到英文。
func Dialog(locale Locale, key string) string {
	if locale == "" || locale == System {
		locale = En
	}
	if m, ok := dialogs[locale]; ok {
		if s := m[key]; s != "" {
			return s
		}
	}
	return dialogs[En][key]
}

var titles = map[Locale]map[string]string{
	ZhCN: {"transcode": "转码", "compress": "压缩", "trim": "剪切", "image": "图像", "merge": "合并", "audio": "音频", "subtitle": "字幕", "picture": "画面", "advanced": "全部参数", "import": "导入命令"},
	ZhTW: {"transcode": "轉碼", "compress": "壓縮", "trim": "剪輯", "image": "影像", "merge": "合併", "audio": "音訊", "subtitle": "字幕", "picture": "畫面", "advanced": "全部參數", "import": "匯入命令"},
	En:   {"transcode": "Convert", "compress": "Compress", "trim": "Trim", "image": "Image", "merge": "Merge", "audio": "Audio", "subtitle": "Subtitles", "picture": "Picture", "advanced": "All parameters", "import": "Import command"},
	Ja:   {"transcode": "変換", "compress": "圧縮", "trim": "カット", "image": "画像", "merge": "結合", "audio": "音声", "subtitle": "字幕", "picture": "画面", "advanced": "すべてのパラメータ", "import": "コマンドを読み込む"},
	Ko:   {"transcode": "변환", "compress": "압축", "trim": "자르기", "image": "이미지", "merge": "합치기", "audio": "오디오", "subtitle": "자막", "picture": "화면", "advanced": "전체 매개변수", "import": "명령 가져오기"},
	Es:   {"transcode": "Convertir", "compress": "Comprimir", "trim": "Recortar", "image": "Imagen", "merge": "Unir", "audio": "Audio", "subtitle": "Subtítulos", "picture": "Imagen", "advanced": "Todos los parámetros", "import": "Importar comando"},
	Fr:   {"transcode": "Convertir", "compress": "Compresser", "trim": "Découper", "image": "Image", "merge": "Fusionner", "audio": "Audio", "subtitle": "Sous-titres", "picture": "Image", "advanced": "Tous les paramètres", "import": "Importer une commande"},
	De:   {"transcode": "Konvertieren", "compress": "Komprimieren", "trim": "Schneiden", "image": "Bild", "merge": "Zusammenfügen", "audio": "Audio", "subtitle": "Untertitel", "picture": "Bild", "advanced": "Alle Parameter", "import": "Befehl importieren"},
}

// TaskTitle 返回任务在队列里的短标题。
func TaskTitle(locale Locale, task string) string {
	if locale == "" || locale == System {
		locale = ZhCN
	}
	if m, ok := titles[locale]; ok {
		if s := m[task]; s != "" {
			return s
		}
		if s := m["transcode"]; s != "" && task == "" {
			return s
		}
	}
	if s := titles[En][task]; s != "" {
		return s
	}
	return titles[ZhCN]["transcode"]
}
