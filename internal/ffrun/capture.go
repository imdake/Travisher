package ffrun

import (
	"context"
	"fmt"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

type Device struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"` // screen camera mic
}

var avDev = regexp.MustCompile(`\[(\d+)\]\s+(.+?)(?:\s+\[uid:.*\])?\s*$`)

// ListDevices 列出当前系统可用于录制的屏幕、相机和麦克风。
func ListDevices(ctx context.Context, ffmpeg string) ([]Device, error) {
	switch runtime.GOOS {
	case "darwin":
		text, _ := output(ctx, ffmpeg, "-hide_banner", "-f", "avfoundation", "-list_devices", "true", "-i", "")
		return parseAVFoundation(text), nil
	case "windows":
		text, _ := output(ctx, ffmpeg, "-hide_banner", "-list_devices", "true", "-f", "dshow", "-i", "dummy")
		return parseDShow(text), nil
	default:
		return []Device{
			{ID: ":0.0", Name: "默认屏幕", Kind: "screen"},
			{ID: "default", Name: "默认麦克风", Kind: "mic"},
		}, nil
	}
}

func parseAVFoundation(text string) []Device {
	var out []Device
	section := ""
	for _, line := range strings.Split(text, "\n") {
		switch {
		case strings.Contains(line, "video devices"):
			section = "video"
		case strings.Contains(line, "audio devices"):
			section = "audio"
		}
		m := avDev.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil || section == "" {
			continue
		}
		name := strings.TrimSpace(m[2])
		kind := "camera"
		if section == "audio" {
			kind = "mic"
		} else if strings.Contains(strings.ToLower(name), "capture screen") || strings.Contains(name, "屏幕") {
			kind = "screen"
		}
		out = append(out, Device{ID: m[1], Name: name, Kind: kind})
	}
	return out
}

func parseDShow(text string) []Device {
	var out []Device
	kind := ""
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "DirectShow video devices") {
			kind = "camera"
		}
		if strings.Contains(line, "DirectShow audio devices") {
			kind = "mic"
		}
		line = strings.TrimSpace(line)
		if kind == "" || !strings.HasPrefix(line, "[dshow") {
			continue
		}
		if i := strings.Index(line, "\""); i >= 0 {
			rest := line[i+1:]
			if j := strings.Index(rest, "\""); j >= 0 {
				name := rest[:j]
				out = append(out, Device{ID: name, Name: name, Kind: kind})
			}
		}
	}
	out = append([]Device{{ID: "desktop", Name: "整个桌面", Kind: "screen"}}, out...)
	return out
}

// RecordArgs 生成录到 MKV 的参数。停止时由调用方发送 q。
func RecordArgs(screen, mic string, fps int, partial string) ([]string, error) {
	if fps <= 0 {
		fps = 30
	}
	if screen == "" {
		return nil, fmt.Errorf("请选择要录制的屏幕")
	}
	args := []string{"-hide_banner", "-nostats", "-loglevel", "error", "-progress", "pipe:1", "-y"}
	switch runtime.GOOS {
	case "darwin":
		input := screen
		if mic != "" {
			input = screen + ":" + mic
		} else {
			input = screen + ":none"
		}
		args = append(args, "-f", "avfoundation", "-framerate", strconv.Itoa(fps), "-pixel_format", "uyvy422", "-i", input)
	case "windows":
		if screen == "desktop" {
			args = append(args, "-f", "gdigrab", "-framerate", strconv.Itoa(fps), "-i", "desktop")
		} else {
			args = append(args, "-f", "dshow", "-i", "video="+screen)
		}
		if mic != "" {
			args = append(args, "-f", "dshow", "-i", "audio="+mic)
		}
	default:
		args = append(args, "-f", "x11grab", "-framerate", strconv.Itoa(fps), "-i", screen)
		if mic != "" {
			args = append(args, "-f", "pulse", "-i", mic)
		}
	}
	args = append(args, "-r", strconv.Itoa(fps), "-c:v", "libx264", "-preset", "veryfast", "-crf", "23", "-pix_fmt", "yuv420p", "-vf", "scale=trunc(iw/2)*2:trunc(ih/2)*2")
	if mic != "" {
		args = append(args, "-c:a", "aac", "-b:a", "160k")
	} else {
		args = append(args, "-an")
	}
	return append(args, partial), nil
}

// StreamArgs 把输入推到网络地址。
func StreamArgs(input, url string) []string {
	return []string{
		"-hide_banner", "-nostats", "-loglevel", "error", "-progress", "pipe:1", "-y",
		"-re", "-i", input,
		"-c:v", "libx264", "-preset", "veryfast", "-crf", "23",
		"-c:a", "aac", "-b:a", "128k",
		"-f", "flv", url,
	}
}
