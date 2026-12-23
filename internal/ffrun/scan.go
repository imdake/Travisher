package ffrun

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Capabilities 是一次扫描的完整结果。
type Capabilities struct {
	Fingerprint string      `json:"fingerprint"`
	Version     string      `json:"version"`
	FFmpeg      string      `json:"ffmpeg"`
	FFprobe     string      `json:"ffprobe"`
	Source      string      `json:"source"`
	Encoders    []Component `json:"encoders"`
	Decoders    []Component `json:"decoders"`
	Filters     []Component `json:"filters"`
	Muxers      []Component `json:"muxers"`
	Demuxers    []Component `json:"demuxers"`
	BSFs        []Component `json:"bsfs"`
	Protocols   []Component `json:"protocols"`
	Hardware    []HWEncoder `json:"hardware"`
	ScannedAt   time.Time   `json:"scannedAt"`
}

// HWEncoder 是经过实际试编码的硬件编码器。
type HWEncoder struct {
	Name string `json:"name"`
	OK   bool   `json:"ok"`
	Note string `json:"note,omitempty"`
}

func output(ctx context.Context, bin string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, bin, args...)
	hideWindow(cmd)
	b, err := cmd.CombinedOutput()
	return string(b), err
}

// Fingerprint 用路径、大小和修改时间标识一个 ffmpeg，文件变化后缓存失效。
func Fingerprint(path string) (string, error) {
	st, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%d", path, st.Size(), st.ModTime().UnixNano())))
	return hex.EncodeToString(sum[:8]), nil
}

func fillOptions(ctx context.Context, bin, helpKind string, list []Component) {
	sem := make(chan struct{}, max(4, runtime.NumCPU()))
	var wg sync.WaitGroup
	for i := range list {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			text, err := output(ctx, bin, "-hide_banner", "-h", helpKind+"="+list[i].Name)
			if err != nil && text == "" {
				return
			}
			list[i].Options = ParseHelp(text)
		}(i)
	}
	wg.Wait()
}

// Scan 列出当前 ffmpeg 的全部组件，并解析每个组件的参数。
func Scan(ctx context.Context, tools Tools) (*Capabilities, error) {
	fp, err := Fingerprint(tools.FFmpeg)
	if err != nil {
		return nil, err
	}
	ver, err := VersionLine(tools.FFmpeg)
	if err != nil {
		return nil, fmt.Errorf("无法运行 ffmpeg：%w", err)
	}
	caps := &Capabilities{
		Fingerprint: fp,
		Version:     ver,
		FFmpeg:      tools.FFmpeg,
		FFprobe:     tools.FFprobe,
		Source:      tools.Source,
		ScannedAt:   time.Now(),
	}
	type job struct {
		args []string
		dst  *[]Component
		kind string
		help string
		mode string
	}
	jobs := []job{
		{[]string{"-encoders"}, &caps.Encoders, "encoder", "encoder", "codec"},
		{[]string{"-decoders"}, &caps.Decoders, "decoder", "decoder", "codec"},
		{[]string{"-filters"}, &caps.Filters, "filter", "filter", "filter"},
		{[]string{"-muxers"}, &caps.Muxers, "muxer", "muxer", "format"},
		{[]string{"-demuxers"}, &caps.Demuxers, "demuxer", "demuxer", "format"},
		{[]string{"-bsfs"}, &caps.BSFs, "bsf", "bsf", "name"},
		{[]string{"-protocols"}, &caps.Protocols, "protocol", "protocol", "protocol"},
	}
	for _, j := range jobs {
		text, err := output(ctx, tools.FFmpeg, append([]string{"-hide_banner"}, j.args...)...)
		if err != nil && text == "" {
			return nil, fmt.Errorf("读取 %s 失败：%w", j.args[0], err)
		}
		switch j.mode {
		case "codec":
			*j.dst = ParseCodecList(text, j.kind)
		case "filter":
			*j.dst = ParseFilterList(text)
		case "format":
			*j.dst = ParseFormatList(text, j.kind)
		case "protocol":
			*j.dst = ParseNameList(text, "protocol")
		default:
			*j.dst = ParseNameList(text, j.kind)
		}
		if j.help != "" {
			fillOptions(ctx, tools.FFmpeg, j.help, *j.dst)
		}
	}
	caps.Hardware = probeHardware(ctx, tools.FFmpeg, caps.Encoders)
	return caps, nil
}

func hasEncoder(list []Component, name string) bool {
	for _, c := range list {
		if c.Name == name {
			return true
		}
	}
	return false
}

// HasEncoder 判断扫描结果里是否包含某个编码器。
func (c *Capabilities) HasEncoder(name string) bool {
	return c != nil && hasEncoder(c.Encoders, name)
}

// HardwareOK 判断某个硬件编码器是否试编码成功。
func (c *Capabilities) HardwareOK(name string) bool {
	if c == nil {
		return false
	}
	for _, h := range c.Hardware {
		if h.Name == name {
			return h.OK
		}
	}
	return false
}

func probeHardware(ctx context.Context, bin string, encoders []Component) []HWEncoder {
	candidates := []string{
		"h264_videotoolbox", "hevc_videotoolbox",
		"h264_nvenc", "hevc_nvenc", "av1_nvenc",
		"h264_qsv", "hevc_qsv", "av1_qsv",
		"h264_amf", "hevc_amf",
		"h264_vaapi", "hevc_vaapi",
	}
	var out []HWEncoder
	for _, name := range candidates {
		if !hasEncoder(encoders, name) {
			continue
		}
		cctx, cancel := context.WithTimeout(ctx, 8*time.Second)
		args := []string{"-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc2=s=320x240:d=0.2"}
		if strings.HasSuffix(name, "_vaapi") {
			args = append([]string{"-hide_banner", "-loglevel", "error", "-vaapi_device", "/dev/dri/renderD128", "-f", "lavfi", "-i", "testsrc2=s=320x240:d=0.2", "-vf", "format=nv12,hwupload"}, "-c:v", name, "-f", "null", "-")
		} else {
			args = append(args, "-c:v", name, "-f", "null", "-")
		}
		text, err := output(cctx, bin, args...)
		cancel()
		item := HWEncoder{Name: name, OK: err == nil}
		if err != nil {
			item.Note = firstLine(text)
			if item.Note == "" {
				item.Note = err.Error()
			}
		}
		out = append(out, item)
	}
	return out
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return s
}

// Marshal 把扫描结果编码为 JSON，供缓存。
func (c *Capabilities) Marshal() ([]byte, error) { return json.Marshal(c) }
