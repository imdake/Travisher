package ffrun

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Stream 是媒体文件中的一条流。
type Stream struct {
	Index      int     `json:"index"`
	Type       string  `json:"type"`
	Codec      string  `json:"codec"`
	Width      int     `json:"width,omitempty"`
	Height     int     `json:"height,omitempty"`
	FPS        float64 `json:"fps,omitempty"`
	PixFmt     string  `json:"pixFmt,omitempty"`
	SampleRate int     `json:"sampleRate,omitempty"`
	Channels   int     `json:"channels,omitempty"`
	Language      string  `json:"language,omitempty"`
	Rotation      int     `json:"rotation,omitempty"`
	ColorTransfer string  `json:"colorTransfer,omitempty"`
}

// Media 是一个输入文件的探测结果。
type Media struct {
	Path       string   `json:"path"`
	Name       string   `json:"name"`
	Format     string   `json:"format"`
	Duration   float64  `json:"duration"`
	Size       int64    `json:"size"`
	BitRate    int64    `json:"bitRate"`
	Streams    []Stream `json:"streams"`
	HasVideo      bool     `json:"hasVideo"`
	HasAudio      bool     `json:"hasAudio"`
	HasSubtitle   bool     `json:"hasSubtitle"`
	IsImage       bool     `json:"isImage"`
	VideoCodec    string   `json:"videoCodec,omitempty"`
	AudioCodec    string   `json:"audioCodec,omitempty"`
	SubtitleCodec string   `json:"subtitleCodec,omitempty"`
	Width         int      `json:"width,omitempty"`
	Height        int      `json:"height,omitempty"`
	Rotation      int      `json:"rotation,omitempty"`
	Error         string   `json:"error,omitempty"`
}

type probeJSON struct {
	Streams []struct {
		Index       int               `json:"index"`
		CodecType   string            `json:"codec_type"`
		CodecName   string            `json:"codec_name"`
		Width       int               `json:"width"`
		Height      int               `json:"height"`
		PixFmt         string            `json:"pix_fmt"`
		ColorTransfer  string            `json:"color_transfer"`
		RFrameRate     string            `json:"r_frame_rate"`
		SampleRate  string            `json:"sample_rate"`
		Channels    int               `json:"channels"`
		Tags        map[string]string `json:"tags"`
		Disposition struct {
			AttachedPic int `json:"attached_pic"`
		} `json:"disposition"`
		SideDataList []struct {
			Rotation float64 `json:"rotation"`
		} `json:"side_data_list"`
	} `json:"streams"`
	Format struct {
		FormatName string `json:"format_name"`
		Duration   string `json:"duration"`
		Size       string `json:"size"`
		BitRate    string `json:"bit_rate"`
	} `json:"format"`
}

func parseRate(s string) float64 {
	a, b, ok := strings.Cut(s, "/")
	if !ok {
		v, _ := strconv.ParseFloat(s, 64)
		return v
	}
	n, _ := strconv.ParseFloat(a, 64)
	d, _ := strconv.ParseFloat(b, 64)
	if d == 0 {
		return 0
	}
	return n / d
}

// Probe 读取一个文件的时长、大小和流信息。
func Probe(ctx context.Context, ffprobe, path string) Media {
	m := Media{Path: path, Name: baseName(path)}
	cmd := exec.CommandContext(ctx, ffprobe, "-v", "error", "-print_format", "json", "-show_format", "-show_streams", path)
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		m.Error = "无法读取这个文件"
		if ee, ok := err.(*exec.ExitError); ok && len(ee.Stderr) > 0 {
			m.Error = firstLine(string(ee.Stderr))
		}
		return m
	}
	var raw probeJSON
	if err := json.Unmarshal(out, &raw); err != nil {
		m.Error = "媒体信息解析失败"
		return m
	}
	m.Format = raw.Format.FormatName
	m.Duration, _ = strconv.ParseFloat(raw.Format.Duration, 64)
	m.Size, _ = strconv.ParseInt(raw.Format.Size, 10, 64)
	m.BitRate, _ = strconv.ParseInt(raw.Format.BitRate, 10, 64)
	for _, s := range raw.Streams {
		st := Stream{
			Index: s.Index, Type: s.CodecType, Codec: s.CodecName,
			Width: s.Width, Height: s.Height, PixFmt: s.PixFmt, ColorTransfer: s.ColorTransfer,
			FPS: parseRate(s.RFrameRate), Channels: s.Channels,
		}
		st.SampleRate, _ = strconv.Atoi(s.SampleRate)
		if s.Tags != nil {
			st.Language = s.Tags["language"]
		}
		for _, sd := range s.SideDataList {
			if sd.Rotation != 0 {
				st.Rotation = int(sd.Rotation)
			}
		}
		m.Streams = append(m.Streams, st)
		switch s.CodecType {
		case "video":
			if s.Disposition.AttachedPic == 1 {
				continue // 封面图不算正片
			}
			if !m.HasVideo {
				m.HasVideo = true
				m.VideoCodec = s.CodecName
				m.Width, m.Height = s.Width, s.Height
				m.Rotation = st.Rotation
				if st.Rotation == 90 || st.Rotation == -90 || st.Rotation == 270 {
					m.Width, m.Height = s.Height, s.Width
				}
			}
		case "audio":
			if !m.HasAudio {
				m.HasAudio = true
				m.AudioCodec = s.CodecName
			}
		case "subtitle":
			if !m.HasSubtitle {
				m.HasSubtitle = true
				m.SubtitleCodec = s.CodecName
			}
		}
	}
	if m.HasVideo && !m.HasAudio && isStillImage(m) {
		m.IsImage = true
		m.Duration = 0
	}
	if !m.HasVideo && !m.HasAudio && !m.HasSubtitle {
		m.Error = "文件里没有可用的音频、视频、图片或字幕"
	}
	return m
}

func isStillImage(m Media) bool {
	switch m.VideoCodec {
	case "png", "mjpeg", "webp", "bmp", "tiff", "gif", "ljpeg", "jpeg2000", "pam", "ppm", "pgm", "pbm":
	case "hevc", "av1":
		// HEIC、AVIF 在容器里是单帧视频，按时长和扩展名识别。
		switch stillExt(m.Path) {
		case ".heic", ".heif", ".avif":
		default:
			return false
		}
	default:
		return false
	}
	// 动态 GIF、动态 WebP 按时长判断，不当成单张图片。
	return m.Duration <= 0.05
}

func stillExt(path string) string {
	path = strings.ReplaceAll(path, "\\", "/")
	if i := strings.LastIndex(path, "."); i >= 0 {
		return strings.ToLower(path[i:])
	}
	return ""
}

func baseName(path string) string {
	path = strings.ReplaceAll(path, "\\", "/")
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}

// KeyframeBefore 返回不晚于 t 的最近关键帧时间。找不到时返回 0。
func KeyframeBefore(ctx context.Context, ffprobe, path string, t float64) (float64, error) {
	if t <= 0 {
		return 0, nil
	}
	// 只读取起点前一小段，避免扫描整个文件。
	from := t - 15
	if from < 0 {
		from = 0
	}
	cmd := exec.CommandContext(ctx, ffprobe, "-v", "error", "-select_streams", "v:0",
		"-skip_frame", "nokey", "-show_entries", "frame=pts_time", "-of", "csv=p=0",
		"-read_intervals", fmt.Sprintf("%.3f%%%.3f", from, t+0.05), path)
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return 0, err
	}
	best := 0.0
	found := false
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, ","))
		if line == "" || line == "N/A" {
			continue
		}
		v, err := strconv.ParseFloat(line, 64)
		if err != nil {
			continue
		}
		if v <= t+0.001 && (!found || v > best) {
			best = v
			found = true
		}
	}
	if !found {
		return 0, nil
	}
	return best, nil
}
