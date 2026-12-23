package job

import (
	"fmt"
	"math"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/imdake/travisher/internal/ffrun"
)

// Request 是界面提交的一次快捷任务。每个输入文件生成一个独立任务。
type Request struct {
	Task      string             `json:"task"`
	Inputs    []string           `json:"inputs"`
	Trans     TranscodeOpts      `json:"transcode"`
	Comp      CompressOpts       `json:"compress"`
	Trim      TrimOpts           `json:"trim"`
	Image     ImageOpts          `json:"image"`
	Merge     MergeOpts          `json:"merge"`
	Audio     AudioOpts          `json:"audio"`
	Subtitle  SubtitleOpts       `json:"subtitle"`
	Picture   PictureOpts        `json:"picture"`
	Advanced  AdvancedOpts       `json:"advanced"`
	Graph     FilterGraph        `json:"graph"`
	Custom    bool               `json:"custom"`
	Overrides map[string]Request `json:"overrides,omitempty"`
}

type MergeOpts struct {
	Mode string `json:"mode"` // auto copy encode
}

type AudioOpts struct {
	Mode   string `json:"mode"`   // extract convert loudnorm
	Format string `json:"format"` // m4a mp3 wav flac opus
}

type SubtitleOpts struct {
	Mode   string `json:"mode"`   // embed burn
	Path   string `json:"path"`   // 外部字幕；空则从输入里找
	Format string `json:"format"` // mp4 mkv
}

type PictureOpts struct {
	Rotate  string `json:"rotate"` // auto 0 90 180 270
	Scale   string `json:"scale"`  // source 1080 720
	CropW   int    `json:"cropW"`
	CropH   int    `json:"cropH"`
	CropX   int    `json:"cropX"`
	CropY   int    `json:"cropY"`
	Deshake bool   `json:"deshake"`
}

type ImageOpts struct {
	Mode    string  `json:"mode"`    // convert video
	Format  string  `json:"format"`  // png jpg webp bmp tiff
	Quality int     `json:"quality"` // 1-100，越大越好
	Seconds float64 `json:"seconds"` // 图片转视频的时长
	FPS     int     `json:"fps"`
	GIFFPS  int     `json:"gifFps"`
	GIFW    int     `json:"gifWidth"`
}

type TranscodeOpts struct {
	Format     string `json:"format"` // mp4 mkv mov webm
	Video      string `json:"video"`  // copy h264 h265 av1
	CRF        int    `json:"crf"`
	Resolution string `json:"resolution"` // source 2160 1080 720
	Hardware   bool   `json:"hardware"`
	Audio      string `json:"audio"` // copy aac opus
}

type CompressOpts struct {
	Mode       string  `json:"mode"` // size quality bitrate
	TargetMB   float64 `json:"targetMB"`
	CRF        int     `json:"crf"`
	BitrateK   int     `json:"bitrateK"`
	Video      string  `json:"video"` // h264 h265
	Speed      string  `json:"speed"` // fast medium slow
	Resolution string  `json:"resolution"`
}

type TrimOpts struct {
	Start    float64 `json:"start"`
	End      float64 `json:"end"`
	Lossless bool    `json:"lossless"`
	Format   string  `json:"format"` // same mp4 mkv
}

// Step 是一次 ffmpeg 调用。两遍编码会有两个 Step。
type Step struct {
	Args    []string `json:"args"`
	Capture string   `json:"capture,omitempty"` // loudnorm：从日志读取测量值
}

// Sidecar 是执行前要写出的辅助文件，例如合并列表。
type Sidecar struct {
	Path string `json:"path"`
	Body string `json:"body"`
}

// Plan 是一个文件的执行计划。
type Plan struct {
	Input      string    `json:"input"`
	Output     string    `json:"output"`
	Partial    string    `json:"partial"`
	Steps      []Step    `json:"steps"`
	Sidecars   []Sidecar `json:"sidecars,omitempty"`
	Temps      []string  `json:"temps,omitempty"`
	Duration   float64   `json:"duration"`
	Warnings   []string  `json:"warnings"`
	Blocks     []string  `json:"blocks"`
	EstimateMB float64   `json:"estimateMB,omitempty"`
	Note       string    `json:"note,omitempty"`
}

func Defaults() Request {
	return Request{
		Task:     "transcode",
		Trans:    TranscodeOpts{Format: "mp4", Video: "h264", CRF: 20, Resolution: "source", Audio: "aac"},
		Comp:     CompressOpts{Mode: "quality", TargetMB: 50, CRF: 26, BitrateK: 2500, Video: "h264", Speed: "medium", Resolution: "source"},
		Trim:     TrimOpts{Lossless: true, Format: "same"},
		Image:    ImageOpts{Mode: "convert", Format: "jpg", Quality: 90, Seconds: 5, FPS: 30, GIFFPS: 12, GIFW: 480},
		Merge:    MergeOpts{Mode: "auto"},
		Audio:    AudioOpts{Mode: "extract", Format: "m4a"},
		Subtitle: SubtitleOpts{Mode: "embed", Format: "mp4"},
		Picture:  PictureOpts{Rotate: "auto", Scale: "source"},
		Advanced: AdvancedOpts{Video: "copy", Audio: "copy", Format: "mp4", Params: map[string]string{}},
	}
}

var heightOf = map[string]int{"2160": 2160, "1080": 1080, "720": 720}

func scaleFilter(res string) string {
	h, ok := heightOf[res]
	if !ok {
		return ""
	}
	return fmt.Sprintf("scale=-2:%d", h)
}

func presetOf(speed string) string {
	switch speed {
	case "fast":
		return "veryfast"
	case "slow":
		return "slow"
	default:
		return "medium"
	}
}

func nullSink() string {
	if runtime.GOOS == "windows" {
		return "NUL"
	}
	return "/dev/null"
}

// UniquePath 在目标已存在时追加编号，且绝不返回与输入相同的路径。
func UniquePath(dir, base, ext string, exists func(string) bool) string {
	p := filepath.Join(dir, base+ext)
	if !exists(p) {
		return p
	}
	for i := 2; i < 1000; i++ {
		p = filepath.Join(dir, fmt.Sprintf("%s_%d%s", base, i, ext))
		if !exists(p) {
			return p
		}
	}
	return filepath.Join(dir, base+"_out"+ext)
}

func stem(path string) string {
	b := filepath.Base(path)
	return strings.TrimSuffix(b, filepath.Ext(b))
}

func extOf(path string) string {
	return strings.ToLower(filepath.Ext(path))
}

// Build 根据探测结果生成执行计划。caps 用于判断编码器和硬件是否可用。
func Build(req Request, media ffrun.Media, caps *ffrun.Capabilities, exists func(string) bool) Plan {
	p := Plan{Input: media.Path, Duration: media.Duration}
	if media.Error != "" {
		p.Blocks = append(p.Blocks, media.Error)
		return p
	}
	dir := filepath.Dir(media.Path)
	switch req.Task {
	case "transcode":
		buildTranscode(&p, req.Trans, media, caps, dir, exists)
	case "compress":
		buildCompress(&p, req.Comp, media, caps, dir, exists)
	case "trim":
		buildTrim(&p, req.Trim, media, dir, exists)
	case "image":
		buildImage(&p, req.Image, media, caps, dir, exists)
	case "audio":
		buildAudio(&p, req.Audio, media, caps, dir, exists)
	case "subtitle":
		buildSubtitle(&p, req.Subtitle, media, caps, dir, exists)
	case "picture":
		buildPicture(&p, req.Picture, media, caps, dir, exists)
	case "advanced":
		p = BuildAdvanced(req, media, caps, exists)
	case "merge":
		p.Blocks = append(p.Blocks, "合并需要一次处理全部文件")
	default:
		p.Blocks = append(p.Blocks, "还不支持这个任务")
	}
	applyCompat(&p, req, media)
	applyGraph(&p, req.Graph)
	return p
}

// BuildAll 为一次提交生成计划。合并只产生一个任务。
func BuildAll(req Request, media []ffrun.Media, caps *ffrun.Capabilities, exists func(string) bool) []Plan {
	if req.Task == "merge" {
		p := BuildMerge(req, media, caps, exists)
		if len(media) > 0 {
			applyCompat(&p, req, media[0])
		}
		applyGraph(&p, req.Graph)
		return []Plan{p}
	}
	out := make([]Plan, 0, len(media))
	for _, m := range media {
		one := req
		if req.Overrides != nil {
			if ov, ok := req.Overrides[m.Path]; ok {
				one = ov
				one.Inputs = []string{m.Path}
				if one.Task == "" {
					one.Task = req.Task
				}
			}
		}
		out = append(out, Build(one, m, caps, exists))
	}
	return out
}

func finishPaths(p *Plan, dir, base, ext string, input string, exists func(string) bool) {
	out := UniquePath(dir, base, ext, exists)
	if out == input {
		out = UniquePath(dir, base+"_out", ext, exists)
	}
	p.Output = out
	p.Partial = strings.TrimSuffix(out, ext) + ".partial" + ext
}

func buildTranscode(p *Plan, o TranscodeOpts, m ffrun.Media, caps *ffrun.Capabilities, dir string, exists func(string) bool) {
	format := o.Format
	if format == "" {
		format = "mp4"
	}
	ext := "." + format
	video := o.Video
	if video == "" {
		video = "h264"
	}
	if format == "webm" && (video == "h264" || video == "h265") {
		p.Blocks = append(p.Blocks, "WebM 不能使用 H.264 或 H.265，请改用 AV1，或换成 MP4")
	}
	if format == "webm" && o.Audio == "aac" {
		p.Blocks = append(p.Blocks, "WebM 不能使用 AAC，请改用 Opus")
	}
	if video == "copy" && o.Resolution != "" && o.Resolution != "source" {
		p.Blocks = append(p.Blocks, "不重新编码时不能改变分辨率")
	}
	if video == "copy" && format != "mp4" && format != "mkv" && format != "mov" {
		p.Warnings = append(p.Warnings, "直接复制时，请确认原编码能放进目标格式")
	}
	if o.Hardware && (video == "av1" || video == "copy") {
		p.Warnings = append(p.Warnings, "当前选择不使用硬件编码")
	}

	finishPaths(p, dir, stem(m.Path)+"_转码", ext, m.Path, exists)
	args := []string{"-hide_banner", "-nostats", "-loglevel", "error", "-progress", "pipe:1", "-y", "-i", m.Path}

	if video == "copy" {
		args = append(args, "-map", "0", "-c", "copy")
		p.Steps = []Step{{Args: append(args, p.Partial)}}
		p.Note = "不重新编码，只更换封装"
		return
	}

	enc, hw, warn := pickVideoEncoder(video, o.Hardware, caps)
	if warn != "" {
		p.Warnings = append(p.Warnings, warn)
	}
	if enc == "" {
		p.Blocks = append(p.Blocks, "当前 ffmpeg 没有可用的"+video+"编码器")
		return
	}
	vf := scaleFilter(o.Resolution)
	if hw && strings.HasSuffix(enc, "_vaapi") {
		chain := "format=nv12,hwupload"
		if vf != "" {
			chain = "format=nv12,hwupload," + strings.Replace(vf, "scale=", "scale_vaapi=w=", 1)
			chain = strings.Replace(chain, ":", ":h=", 1)
		}
		args = append([]string{"-hide_banner", "-nostats", "-loglevel", "error", "-progress", "pipe:1", "-y", "-vaapi_device", "/dev/dri/renderD128", "-i", m.Path, "-vf", chain})
	} else if vf != "" {
		args = append(args, "-vf", vf)
	}
	args = append(args, "-c:v", enc)
	crf := o.CRF
	if crf <= 0 {
		crf = 20
	}
	args = append(args, qualityArgs(enc, crf)...)
	if !hw {
		args = append(args, "-preset", "medium")
	}
	args = append(args, audioArgs(o.Audio, m)...)
	if format == "mp4" || format == "mov" {
		args = append(args, "-movflags", "+faststart")
	}
	p.Steps = []Step{{Args: append(args, p.Partial)}}
}

func pickVideoEncoder(video string, hardware bool, caps *ffrun.Capabilities) (enc string, hw bool, warn string) {
	soft := map[string]string{"h264": "libx264", "h265": "libx265", "av1": "libsvtav1"}[video]
	if soft == "libsvtav1" && caps != nil && !caps.HasEncoder("libsvtav1") && caps.HasEncoder("libaom-av1") {
		soft = "libaom-av1"
	}
	if !hardware || video == "av1" {
		if caps != nil && soft != "" && !caps.HasEncoder(soft) {
			return "", false, ""
		}
		return soft, false, ""
	}
	hwName := ""
	switch runtime.GOOS {
	case "darwin":
		hwName = map[string]string{"h264": "h264_videotoolbox", "h265": "hevc_videotoolbox"}[video]
	case "windows":
		for _, n := range []string{video + "_nvenc", video + "_qsv", video + "_amf"} {
			if video == "h265" {
				n = strings.Replace(n, "h265", "hevc", 1)
			}
			if caps != nil && caps.HardwareOK(n) {
				hwName = n
				break
			}
		}
	default:
		for _, n := range []string{video + "_nvenc", video + "_qsv", video + "_vaapi"} {
			if video == "h265" {
				n = strings.Replace(n, "h265", "hevc", 1)
			}
			if caps != nil && caps.HardwareOK(n) {
				hwName = n
				break
			}
		}
	}
	if hwName != "" && caps != nil && caps.HardwareOK(hwName) {
		return hwName, true, ""
	}
	return soft, false, "硬件编码不可用，已改用软件编码"
}

func qualityArgs(enc string, crf int) []string {
	switch {
	case strings.Contains(enc, "videotoolbox"):
		q := 100 - int(math.Round(float64(crf)*1.8))
		if q < 1 {
			q = 1
		}
		if q > 100 {
			q = 100
		}
		return []string{"-q:v", strconv.Itoa(q)}
	case strings.Contains(enc, "nvenc"):
		return []string{"-cq", strconv.Itoa(crf), "-b:v", "0"}
	case strings.Contains(enc, "qsv"):
		return []string{"-global_quality", strconv.Itoa(crf)}
	case strings.Contains(enc, "vaapi"), strings.Contains(enc, "amf"):
		return []string{"-qp", strconv.Itoa(crf)}
	case enc == "libsvtav1" || enc == "libaom-av1":
		return []string{"-crf", strconv.Itoa(crf)}
	default:
		return []string{"-crf", strconv.Itoa(crf)}
	}
}

func audioArgs(mode string, m ffrun.Media) []string {
	if !m.HasAudio {
		return []string{"-an"}
	}
	switch mode {
	case "copy":
		return []string{"-c:a", "copy"}
	case "opus":
		return []string{"-c:a", "libopus", "-b:a", "128k"}
	default:
		return []string{"-c:a", "aac", "-b:a", "192k"}
	}
}

func buildCompress(p *Plan, o CompressOpts, m ffrun.Media, caps *ffrun.Capabilities, dir string, exists func(string) bool) {
	if !m.HasVideo {
		p.Blocks = append(p.Blocks, "压缩需要视频流")
		return
	}
	video := o.Video
	if video == "" {
		video = "h264"
	}
	enc := "libx264"
	if video == "h265" {
		enc = "libx265"
	}
	if caps != nil && !caps.HasEncoder(enc) {
		p.Blocks = append(p.Blocks, "当前 ffmpeg 没有 "+enc)
		return
	}
	finishPaths(p, dir, stem(m.Path)+"_压缩", ".mp4", m.Path, exists)
	preset := presetOf(o.Speed)
	vf := scaleFilter(o.Resolution)
	base := []string{"-hide_banner", "-nostats", "-loglevel", "error", "-progress", "pipe:1", "-y", "-i", m.Path}
	if vf != "" {
		base = append(base, "-vf", vf)
	}
	base = append(base, "-c:v", enc, "-preset", preset)

	audioK := 128
	switch o.Mode {
	case "size":
		if m.Duration <= 0 {
			p.Blocks = append(p.Blocks, "无法得知时长，不能按目标大小压缩")
			return
		}
		if o.TargetMB <= 0 {
			p.Blocks = append(p.Blocks, "请填写目标大小")
			return
		}
		// 预留约 4% 给封装开销，避免结果略超目标。
		totalK := o.TargetMB * 8192 / m.Duration * 0.96
		videoK := int(math.Round(totalK)) - audioK
		if !m.HasAudio {
			videoK = int(math.Round(totalK))
		}
		if videoK < 80 {
			p.Blocks = append(p.Blocks, "目标太小，请加大目标或先降低分辨率")
			return
		}
		if m.Size > 0 && o.TargetMB*1024*1024 >= float64(m.Size) {
			p.Warnings = append(p.Warnings, "目标不小于原文件，压缩可能没有效果")
		}
		p.EstimateMB = o.TargetMB
		pass := func(n int, tail ...string) []string {
			a := append([]string{}, base...)
			a = append(a, "-b:v", fmt.Sprintf("%dk", videoK))
			if enc == "libx265" {
				a = append(a, "-x265-params", fmt.Sprintf("pass=%d", n))
			} else {
				a = append(a, "-pass", strconv.Itoa(n))
			}
			return append(a, tail...)
		}
		log := p.Partial + ".log"
		p.Steps = []Step{
			{Args: pass(1, "-passlogfile", log, "-an", "-f", "null", nullSink())},
			{Args: append(pass(2, "-passlogfile", log), append(compressAudio(m, audioK), "-movflags", "+faststart", p.Partial)...)},
		}
		p.Note = fmt.Sprintf("两遍编码，视频约 %d kbps", videoK)
	case "bitrate":
		br := o.BitrateK
		if br <= 0 {
			br = 2500
		}
		args := append(base, "-b:v", fmt.Sprintf("%dk", br))
		args = append(args, compressAudio(m, audioK)...)
		args = append(args, "-movflags", "+faststart", p.Partial)
		p.Steps = []Step{{Args: args}}
		if m.Duration > 0 {
			p.EstimateMB = float64(br+audioK) * m.Duration / 8192
		}
	default:
		crf := o.CRF
		if crf <= 0 {
			crf = 26
		}
		args := append(base, "-crf", strconv.Itoa(crf))
		args = append(args, compressAudio(m, audioK)...)
		args = append(args, "-movflags", "+faststart", p.Partial)
		p.Steps = []Step{{Args: args}}
		p.Note = "按画质压缩，体积取决于画面内容"
	}
}

func compressAudio(m ffrun.Media, kbps int) []string {
	if !m.HasAudio {
		return []string{"-an"}
	}
	return []string{"-c:a", "aac", "-b:a", fmt.Sprintf("%dk", kbps)}
}

func buildTrim(p *Plan, o TrimOpts, m ffrun.Media, dir string, exists func(string) bool) {
	if o.End <= o.Start {
		p.Blocks = append(p.Blocks, "结束时间必须晚于开始时间")
		return
	}
	if m.Duration > 0 && o.Start >= m.Duration {
		p.Blocks = append(p.Blocks, "开始时间超出了文件时长")
		return
	}
	ext := extOf(m.Path)
	if o.Format == "mp4" || o.Format == "mkv" {
		ext = "." + o.Format
	}
	if ext == "" {
		ext = ".mp4"
	}
	finishPaths(p, dir, stem(m.Path)+"_片段", ext, m.Path, exists)
	dur := o.End - o.Start
	p.Duration = dur
	args := []string{"-hide_banner", "-nostats", "-loglevel", "error", "-progress", "pipe:1", "-y"}
	if o.Lossless {
		// -ss 放在 -i 前，从最近的关键帧开始复制。
		args = append(args, "-ss", formatTime(o.Start), "-i", m.Path, "-t", formatTime(dur), "-map", "0", "-c", "copy", "-avoid_negative_ts", "make_zero")
		p.Note = "无损剪切从关键帧开始，实际起点可能略早"
	} else {
		args = append(args, "-i", m.Path, "-ss", formatTime(o.Start), "-t", formatTime(dur), "-c:v", "libx264", "-crf", "18", "-preset", "medium")
		if m.HasAudio {
			args = append(args, "-c:a", "aac", "-b:a", "192k")
		} else {
			args = append(args, "-an")
		}
	}
	if ext == ".mp4" || ext == ".mov" {
		args = append(args, "-movflags", "+faststart")
	}
	p.Steps = []Step{{Args: append(args, p.Partial)}}
}

func buildImage(p *Plan, o ImageOpts, m ffrun.Media, caps *ffrun.Capabilities, dir string, exists func(string) bool) {
	if !m.IsImage && !m.HasVideo {
		p.Blocks = append(p.Blocks, "这个任务需要图片或视频画面")
		return
	}
	if o.Mode == "gif" {
		buildGIF(p, o, m, caps, dir, exists)
		return
	}
	if o.Mode == "video" {
		if !m.IsImage {
			p.Blocks = append(p.Blocks, "图片转视频需要单张图片")
			return
		}
		sec := o.Seconds
		if sec <= 0 {
			sec = 5
		}
		fps := o.FPS
		if fps <= 0 {
			fps = 30
		}
		if caps != nil && !caps.HasEncoder("libx264") {
			p.Blocks = append(p.Blocks, "当前 ffmpeg 没有 libx264")
			return
		}
		finishPaths(p, dir, stem(m.Path)+"_视频", ".mp4", m.Path, exists)
		p.Duration = sec
		args := []string{
			"-hide_banner", "-nostats", "-loglevel", "error", "-progress", "pipe:1", "-y",
			"-loop", "1", "-i", m.Path, "-t", formatTime(sec), "-r", strconv.Itoa(fps),
			"-vf", "scale=trunc(iw/2)*2:trunc(ih/2)*2", "-c:v", "libx264", "-pix_fmt", "yuv420p",
			"-movflags", "+faststart", p.Partial,
		}
		p.Steps = []Step{{Args: args}}
		p.Note = fmt.Sprintf("用这张图片生成 %.1f 秒视频", sec)
		return
	}

	format := o.Format
	if format == "" {
		format = "jpg"
	}
	ext := "." + format
	enc := map[string]string{"png": "png", "jpg": "mjpeg", "jpeg": "mjpeg", "webp": "libwebp", "bmp": "bmp", "tiff": "tiff"}[format]
	if format == "jpeg" {
		ext = ".jpg"
	}
	if enc == "" {
		p.Blocks = append(p.Blocks, "不支持这个图片格式")
		return
	}
	if caps != nil && !caps.HasEncoder(enc) {
		p.Blocks = append(p.Blocks, "当前 ffmpeg 不能写出 "+format)
		return
	}
	finishPaths(p, dir, stem(m.Path)+"_图片", ext, m.Path, exists)
	args := []string{"-hide_banner", "-nostats", "-loglevel", "error", "-progress", "pipe:1", "-y", "-i", m.Path, "-frames:v", "1"}
	switch format {
	case "jpg", "jpeg":
		q := o.Quality
		if q <= 0 {
			q = 90
		}
		// ffmpeg 的 q:v 越小越好，这里把 1-100 映射过去。
		qv := 2 + (100-q)*29/100
		args = append(args, "-q:v", strconv.Itoa(qv))
	case "webp":
		q := o.Quality
		if q <= 0 {
			q = 90
		}
		args = append(args, "-c:v", "libwebp", "-quality", strconv.Itoa(q))
	case "png":
		args = append(args, "-c:v", "png")
	}
	p.Steps = []Step{{Args: append(args, p.Partial)}}
	p.Duration = 1
	p.Note = "导出单张图片"
}

func formatTime(sec float64) string {
	if sec < 0 {
		sec = 0
	}
	return strconv.FormatFloat(sec, 'f', 3, 64)
}

// Display 把参数数组格式化成可复制的命令。仅用于显示。
func Display(ffmpeg string, args []string) string {
	parts := []string{quote(ffmpeg)}
	for _, a := range args {
		parts = append(parts, quote(a))
	}
	return strings.Join(parts, " ")
}

func quote(s string) string {
	if s == "" {
		return `""`
	}
	if runtime.GOOS == "windows" {
		if strings.ContainsAny(s, " \t\"&|<>^") {
			return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
		}
		return s
	}
	if strings.ContainsAny(s, " \t\n'\"\\$`&|;<>()*?[]#~!") {
		return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
	}
	return s
}
