package ffrun

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// PreviewJPEG 截取某一时刻的画面，返回 data URL。
func PreviewJPEG(ctx context.Context, ffmpeg, path string, seconds float64, width int) (string, error) {
	if width <= 0 {
		width = 960
	}
	if seconds < 0 {
		seconds = 0
	}
	cmd := exec.CommandContext(ctx, ffmpeg, "-hide_banner", "-loglevel", "error",
		"-ss", fmt.Sprintf("%.3f", seconds), "-i", path, "-frames:v", "1",
		"-vf", fmt.Sprintf("scale=%d:-2", width), "-f", "image2pipe", "-vcodec", "mjpeg", "-")
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("无法生成预览")
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(out), nil
}

// PreviewClip 生成一小段低分辨率预览视频。
func PreviewClip(ctx context.Context, ffmpeg, path, cacheDir string, start, seconds float64) (string, error) {
	if seconds <= 0 {
		seconds = 4
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return "", err
	}
	out := filepath.Join(cacheDir, "clip.mp4")
	cmd := exec.CommandContext(ctx, ffmpeg, "-hide_banner", "-loglevel", "error", "-y",
		"-ss", fmt.Sprintf("%.3f", start), "-t", fmt.Sprintf("%.3f", seconds), "-i", path,
		"-vf", "scale=640:-2", "-c:v", "libx264", "-preset", "veryfast", "-crf", "28", "-an", "-movflags", "+faststart", out)
	hideWindow(cmd)
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("无法生成预览片段")
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		return "", err
	}
	return "data:video/mp4;base64," + base64.StdEncoding.EncodeToString(raw), nil
}

// Timeline 生成时间轴缩略图。
func Timeline(ctx context.Context, ffmpeg, path, cacheDir string, duration float64, n int) ([]string, error) {
	if n <= 0 {
		n = 8
	}
	if duration <= 0 {
		duration = 1
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return nil, err
	}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		at := duration * float64(i) / float64(n)
		url, err := PreviewJPEG(ctx, ffmpeg, path, at, 160)
		if err != nil {
			continue
		}
		out = append(out, url)
	}
	trimCache(cacheDir, 1<<30)
	return out, nil
}

// Waveform 生成音频波形图。
func Waveform(ctx context.Context, ffmpeg, path, cacheDir string) (string, error) {
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return "", err
	}
	out := filepath.Join(cacheDir, "wave.png")
	cmd := exec.CommandContext(ctx, ffmpeg, "-hide_banner", "-loglevel", "error", "-y", "-i", path,
		"-filter_complex", "aformat=channel_layouts=mono,showwavespic=s=960x80:colors=4a94ff", "-frames:v", "1", out)
	hideWindow(cmd)
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("无法生成波形")
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		return "", err
	}
	trimCache(cacheDir, 1<<30)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(raw), nil
}

func trimCache(dir string, limit int64) {
	var total int64
	var files []string
	_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		total += info.Size()
		files = append(files, path)
		return nil
	})
	if total <= limit {
		return
	}
	for _, path := range files {
		if total <= limit {
			return
		}
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		_ = os.Remove(path)
		total -= info.Size()
	}
	_ = strings.TrimSpace(dir)
}
