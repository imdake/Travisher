package ffrun

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Tools 是一对配套的 ffmpeg 与 ffprobe。
type Tools struct {
	FFmpeg  string `json:"ffmpeg"`
	FFprobe string `json:"ffprobe"`
	Source  string `json:"source"` // bundled、custom、path
}

func exe(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func usable(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func pair(dir, source string) (Tools, bool) {
	ff := filepath.Join(dir, exe("ffmpeg"))
	fp := filepath.Join(dir, exe("ffprobe"))
	if usable(ff) && usable(fp) {
		return Tools{FFmpeg: ff, FFprobe: fp, Source: source}, true
	}
	return Tools{}, false
}

// Locate 按顺序查找：用户指定路径、程序旁的内置目录、开发目录、系统 PATH。
func Locate(custom string) (Tools, error) {
	if custom != "" {
		if st, err := os.Stat(custom); err == nil && st.IsDir() {
			if t, ok := pair(custom, "custom"); ok {
				return t, nil
			}
		} else if usable(custom) {
			dir := filepath.Dir(custom)
			if t, ok := pair(dir, "custom"); ok {
				return t, nil
			}
			if fp, err := exec.LookPath(exe("ffprobe")); err == nil {
				return Tools{FFmpeg: custom, FFprobe: fp, Source: "custom"}, nil
			}
		}
		return Tools{}, fmt.Errorf("指定的位置没有同时找到 ffmpeg 和 ffprobe")
	}

	var dirs []string
	if exePath, err := os.Executable(); err == nil {
		base := filepath.Dir(exePath)
		dirs = append(dirs, filepath.Join(base, "ffmpeg"), base)
		// macOS 应用包：可执行文件在 Contents/MacOS，资源在 Contents/Resources。
		plat := runtime.GOOS + "-" + runtime.GOARCH
		dirs = append(dirs, filepath.Join(base, "..", "Resources", "ffmpeg", plat))
		dirs = append(dirs, filepath.Join(base, "..", "Resources", "ffmpeg"))
	}
	plat := runtime.GOOS + "-" + runtime.GOARCH
	if wd, err := os.Getwd(); err == nil {
		dirs = append(dirs, filepath.Join(wd, "third_party", "ffmpeg", plat))
	}
	if exePath, err := os.Executable(); err == nil {
		dir := filepath.Dir(exePath)
		for i := 0; i < 5; i++ {
			dirs = append(dirs, filepath.Join(dir, "third_party", "ffmpeg", plat))
			dir = filepath.Dir(dir)
		}
	}
	for _, dir := range dirs {
		if t, ok := pair(dir, "bundled"); ok {
			return t, nil
		}
	}
	ff, err1 := exec.LookPath(exe("ffmpeg"))
	fp, err2 := exec.LookPath(exe("ffprobe"))
	if err1 == nil && err2 == nil {
		return Tools{FFmpeg: ff, FFprobe: fp, Source: "path"}, nil
	}
	return Tools{}, fmt.Errorf("没有找到 ffmpeg 和 ffprobe")
}

// VersionLine 返回 `ffmpeg -version` 的第一行。
func VersionLine(bin string) (string, error) {
	out, err := exec.Command(bin, "-hide_banner", "-version").Output()
	if err != nil {
		return "", err
	}
	line, _, _ := strings.Cut(string(out), "\n")
	return strings.TrimSpace(line), nil
}
