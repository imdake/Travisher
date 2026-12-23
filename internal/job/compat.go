package job

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/imdake/travisher/internal/ffrun"
)

func applyCompat(p *Plan, req Request, m ffrun.Media) {
	if m.Width > 0 && (m.Width%2 != 0 || m.Height%2 != 0) && req.Task != "trim" {
		p.Warnings = append(p.Warnings, "画面宽或高不是偶数，编码时会自动调整")
	}
	if isHDR(m) && req.Task == "transcode" && req.Trans.Video != "copy" {
		p.Warnings = append(p.Warnings, "源文件像是 HDR。当前转码没有做色调映射，画面可能发灰或过亮")
	}
	if req.Task == "transcode" && req.Trans.Resolution != "" && req.Trans.Resolution != "source" {
		if h, ok := heightOf[req.Trans.Resolution]; ok && m.Height > 0 && m.Height < h {
			p.Warnings = append(p.Warnings, "目标分辨率高于原片，放大后画质不会变好")
		}
	}
	if req.Task == "transcode" && req.Trans.Video == "copy" && canRemux(m, req.Trans.Format) {
		p.Warnings = append(p.Warnings, "原编码可以放进目标格式，只换封装就能完成")
	}
	if req.Task == "compress" && req.Comp.Mode == "size" && m.Duration > 0 && req.Comp.TargetMB > 0 {
		kbps := req.Comp.TargetMB * 8192 / m.Duration
		if kbps < 400 {
			p.Warnings = append(p.Warnings, "目标过小，画质会很差，建议先降低分辨率")
		}
	}
	if req.Task == "subtitle" && req.Subtitle.Mode == "burn" {
		if !fontAvailable() {
			p.Warnings = append(p.Warnings, "没有找到常用中文字体，烧录字幕可能缺字")
		}
		if m.SubtitleCodec != "" && m.SubtitleCodec != "subrip" && m.SubtitleCodec != "ass" && m.SubtitleCodec != "mov_text" && m.SubtitleCodec != "webvtt" {
			p.Warnings = append(p.Warnings, "字幕编码比较特殊，烧录前请先预览")
		}
	}
	if free, err := freeBytes(filepath.Dir(m.Path)); err == nil && m.Size > 0 && free < m.Size {
		p.Blocks = append(p.Blocks, "磁盘空间不足，请清理后再试")
	}
}

func isHDR(m ffrun.Media) bool {
	for _, st := range m.Streams {
		if st.Type != "video" {
			continue
		}
		pix := strings.ToLower(st.PixFmt)
		tr := strings.ToLower(st.ColorTransfer)
		if strings.Contains(pix, "10") || strings.Contains(tr, "smpte2084") || strings.Contains(tr, "arib") || strings.Contains(tr, "bt2020") {
			return true
		}
	}
	return false
}

func canRemux(m ffrun.Media, format string) bool {
	if format == "" {
		format = "mp4"
	}
	v, a := m.VideoCodec, m.AudioCodec
	switch format {
	case "mp4", "mov":
		return (v == "h264" || v == "hevc" || v == "mpeg4") && (a == "" || a == "aac" || a == "mp3" || a == "ac3")
	case "mkv":
		return v != ""
	case "webm":
		return (v == "vp8" || v == "vp9" || v == "av1") && (a == "" || a == "opus" || a == "vorbis")
	}
	return false
}

func fontAvailable() bool {
	candidates := []string{
		"/System/Library/Fonts/PingFang.ttc",
		"/System/Library/Fonts/STHeiti Light.ttc",
		"/usr/share/fonts/truetype/noto/NotoSansCJK-Regular.ttc",
		"C:\\Windows\\Fonts\\msyh.ttc",
		"C:\\Windows\\Fonts\\simhei.ttf",
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	return false
}
