package job

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/imdake/travisher/internal/ffrun"
)

func baseArgs() []string {
	return []string{"-hide_banner", "-nostats", "-loglevel", "error", "-progress", "pipe:1", "-y"}
}

func even(n int) int {
	if n < 2 {
		return 2
	}
	return n - n%2
}

func BuildMerge(req Request, media []ffrun.Media, caps *ffrun.Capabilities, exists func(string) bool) Plan {
	p := Plan{}
	var vids []ffrun.Media
	for _, m := range media {
		if m.Error != "" {
			p.Blocks = append(p.Blocks, m.Name+"："+m.Error)
			return p
		}
		if m.HasVideo && !m.IsImage {
			vids = append(vids, m)
		}
	}
	if len(vids) < 2 {
		p.Blocks = append(p.Blocks, "合并至少需要两个视频")
		return p
	}
	p.Input = vids[0].Path
	dir := filepath.Dir(vids[0].Path)
	finishPaths(&p, dir, stem(vids[0].Path)+"_合并", ".mp4", vids[0].Path, exists)

	same := true
	for i := 1; i < len(vids); i++ {
		if vids[i].VideoCodec != vids[0].VideoCodec || vids[i].Width != vids[0].Width || vids[i].Height != vids[0].Height || vids[i].HasAudio != vids[0].HasAudio || vids[i].AudioCodec != vids[0].AudioCodec {
			same = false
			break
		}
	}
	mode := req.Merge.Mode
	if mode == "" {
		mode = "auto"
	}
	if mode == "copy" && !same {
		p.Blocks = append(p.Blocks, "这些文件的编码或画面尺寸不同，不能直接拼接")
		return p
	}
	useCopy := mode == "copy" || (mode == "auto" && same)
	var dur float64
	for _, m := range vids {
		dur += m.Duration
	}
	p.Duration = dur

	if useCopy {
		var b strings.Builder
		for _, m := range vids {
			b.WriteString("file ")
			b.WriteString(concatQuote(m.Path))
			b.WriteByte('\n')
		}
		list := p.Partial + ".concat.txt"
		p.Sidecars = []Sidecar{{Path: list, Body: b.String()}}
		p.Temps = []string{list}
		args := append(baseArgs(), "-f", "concat", "-safe", "0", "-i", list, "-c", "copy", "-movflags", "+faststart", p.Partial)
		p.Steps = []Step{{Args: args}}
		p.Note = "编码和尺寸一致，直接拼接，不重新编码"
		return p
	}

	if caps != nil && !caps.HasEncoder("libx264") {
		p.Blocks = append(p.Blocks, "当前 ffmpeg 没有 libx264")
		return p
	}
	w, h := even(vids[0].Width), even(vids[0].Height)
	if w < 2 || h < 2 {
		p.Blocks = append(p.Blocks, "无法确定合并后的画面尺寸")
		return p
	}
	fps := 30
	if len(vids[0].Streams) > 0 {
		for _, st := range vids[0].Streams {
			if st.Type == "video" && st.FPS > 1 {
				fps = int(st.FPS + 0.5)
				break
			}
		}
	}
	needAudio := false
	for _, m := range vids {
		if m.HasAudio {
			needAudio = true
		}
		if m.Duration <= 0 {
			p.Blocks = append(p.Blocks, m.Name+" 没有时长，不能重新编码合并")
			return p
		}
	}
	args := baseArgs()
	var filters []string
	var concatIn strings.Builder
	for i, m := range vids {
		args = append(args, "-i", m.Path)
		filters = append(filters, fmt.Sprintf("[%d:v]scale=%d:%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2,setsar=1,fps=%d,format=yuv420p[v%d]", i, w, h, w, h, fps, i))
		if needAudio {
			if m.HasAudio {
				filters = append(filters, fmt.Sprintf("[%d:a]aformat=sample_rates=48000:channel_layouts=stereo,aresample=async=1[a%d]", i, i))
			} else {
				filters = append(filters, fmt.Sprintf("anullsrc=channel_layout=stereo:sample_rate=48000,atrim=duration=%s,asetpts=N/SR/TB[a%d]", formatTime(m.Duration), i))
			}
			concatIn.WriteString(fmt.Sprintf("[v%d][a%d]", i, i))
		} else {
			concatIn.WriteString(fmt.Sprintf("[v%d]", i))
		}
	}
	if needAudio {
		filters = append(filters, fmt.Sprintf("%sconcat=n=%d:v=1:a=1[v][a]", concatIn.String(), len(vids)))
	} else {
		filters = append(filters, fmt.Sprintf("%sconcat=n=%d:v=1:a=0[v]", concatIn.String(), len(vids)))
	}
	args = append(args, "-filter_complex", strings.Join(filters, ";"), "-map", "[v]")
	if needAudio {
		args = append(args, "-map", "[a]", "-c:a", "aac", "-b:a", "192k")
	} else {
		args = append(args, "-an")
	}
	args = append(args, "-c:v", "libx264", "-crf", "20", "-preset", "medium", "-movflags", "+faststart", p.Partial)
	p.Steps = []Step{{Args: args}}
	if !same {
		p.Warnings = append(p.Warnings, "文件规格不一致，将统一画面后重新编码")
	}
	p.Note = fmt.Sprintf("重新编码合并为 %d×%d", w, h)
	return p
}

func concatQuote(path string) string {
	return "'" + strings.ReplaceAll(path, "'", `'\''`) + "'"
}

func buildAudio(p *Plan, o AudioOpts, m ffrun.Media, caps *ffrun.Capabilities, dir string, exists func(string) bool) {
	if !m.HasAudio {
		p.Blocks = append(p.Blocks, "这个文件没有音轨")
		return
	}
	format := o.Format
	if format == "" {
		format = "m4a"
	}
	ext, enc, copyOK := audioTarget(format, m.AudioCodec)
	if enc == "" {
		p.Blocks = append(p.Blocks, "不支持这个音频格式")
		return
	}
	if caps != nil && enc != "copy" && !caps.HasEncoder(enc) {
		p.Blocks = append(p.Blocks, "当前 ffmpeg 不能写出 "+format)
		return
	}
	mode := o.Mode
	if mode == "" {
		mode = "extract"
	}
	finishPaths(p, dir, stem(m.Path)+"_音频", ext, m.Path, exists)
	args := append(baseArgs(), "-i", m.Path, "-vn")
	switch mode {
	case "loudnorm":
		// 测量结果打在 info 日志里，error 级别会把它吃掉。
		measure := []string{"-hide_banner", "-nostats", "-loglevel", "info", "-progress", "pipe:1", "-y", "-i", m.Path, "-vn", "-af", "loudnorm=I=-16:TP=-1.5:LRA=11:print_format=json", "-f", "null", nullSink()}
		filter := "loudnorm=I=-16:TP=-1.5:LRA=11:measured_I=__input_i__:measured_LRA=__input_lra__:measured_TP=__input_tp__:measured_thresh=__input_thresh__:offset=__target_offset__:linear=true"
		args = append(args, "-af", filter)
		args = append(args, audioEncodeArgs(format)...)
		p.Steps = []Step{{Args: measure, Capture: "loudnorm"}, {Args: append(args, p.Partial)}}
		p.Note = "先测量响度，再标准化到 -16 LUFS"
	case "extract":
		if copyOK {
			args = append(args, "-c:a", "copy")
			p.Note = "直接复制原音轨"
		} else {
			args = append(args, audioEncodeArgs(format)...)
			p.Note = "原音轨不能直接放进目标格式，已重新编码"
		}
		p.Steps = []Step{{Args: append(args, p.Partial)}}
	default:
		args = append(args, audioEncodeArgs(format)...)
		p.Steps = []Step{{Args: append(args, p.Partial)}}
		p.Note = "重新编码音频"
	}
}

func audioTarget(format, codec string) (ext, enc string, copyOK bool) {
	switch format {
	case "m4a", "aac":
		return ".m4a", "aac", codec == "aac"
	case "mp3":
		return ".mp3", "libmp3lame", codec == "mp3"
	case "wav":
		return ".wav", "pcm_s16le", false
	case "flac":
		return ".flac", "flac", codec == "flac"
	case "opus":
		return ".opus", "libopus", codec == "opus"
	default:
		return "", "", false
	}
}

func audioEncodeArgs(format string) []string {
	switch format {
	case "mp3":
		return []string{"-c:a", "libmp3lame", "-q:a", "2"}
	case "wav":
		return []string{"-c:a", "pcm_s16le"}
	case "flac":
		return []string{"-c:a", "flac"}
	case "opus":
		return []string{"-c:a", "libopus", "-b:a", "128k"}
	default:
		return []string{"-c:a", "aac", "-b:a", "192k"}
	}
}

func buildSubtitle(p *Plan, o SubtitleOpts, m ffrun.Media, caps *ffrun.Capabilities, dir string, exists func(string) bool) {
	if !m.HasVideo || m.IsImage {
		p.Blocks = append(p.Blocks, "字幕任务需要视频")
		return
	}
	sub := strings.TrimSpace(o.Path)
	if sub == "" && !m.HasSubtitle {
		p.Blocks = append(p.Blocks, "请同时加入字幕文件，或选择带字幕的视频")
		return
	}
	mode := o.Mode
	if mode == "" {
		mode = "embed"
	}
	format := o.Format
	if format == "" {
		format = "mp4"
	}
	if mode == "burn" {
		if caps != nil && !caps.HasEncoder("libx264") {
			p.Blocks = append(p.Blocks, "当前 ffmpeg 没有 libx264")
			return
		}
		finishPaths(p, dir, stem(m.Path)+"_字幕", ".mp4", m.Path, exists)
		var vf string
		args := append(baseArgs(), "-i", m.Path)
		if sub != "" {
			vf = "subtitles=filename=" + filterPath(sub)
		} else {
			vf = "subtitles=filename=" + filterPath(m.Path)
		}
		args = append(args, "-vf", vf, "-c:v", "libx264", "-crf", "20", "-preset", "medium")
		if m.HasAudio {
			args = append(args, "-c:a", "aac", "-b:a", "192k")
		} else {
			args = append(args, "-an")
		}
		args = append(args, "-movflags", "+faststart", p.Partial)
		p.Steps = []Step{{Args: args}}
		p.Note = "把字幕烧进画面，需要重新编码"
		return
	}

	ext := ".mp4"
	if format == "mkv" {
		ext = ".mkv"
	}
	finishPaths(p, dir, stem(m.Path)+"_字幕", ext, m.Path, exists)
	args := append(baseArgs(), "-i", m.Path)
	if sub != "" {
		args = append(args, "-i", sub, "-map", "0", "-map", "1:0", "-c", "copy")
	} else {
		args = append(args, "-map", "0", "-c", "copy")
	}
	if ext == ".mp4" {
		args = append(args, "-c:s", "mov_text", "-movflags", "+faststart")
	}
	p.Steps = []Step{{Args: append(args, p.Partial)}}
	p.Note = "字幕作为独立轨道封装进文件"
}

func filterPath(path string) string {
	path = strings.ReplaceAll(path, `\`, `\\`)
	path = strings.ReplaceAll(path, `:`, `\:`)
	path = strings.ReplaceAll(path, `'`, `\'`)
	return "'" + path + "'"
}

func buildPicture(p *Plan, o PictureOpts, m ffrun.Media, caps *ffrun.Capabilities, dir string, exists func(string) bool) {
	if !m.HasVideo || m.IsImage {
		p.Blocks = append(p.Blocks, "画面任务需要视频")
		return
	}
	if caps != nil && !caps.HasEncoder("libx264") {
		p.Blocks = append(p.Blocks, "当前 ffmpeg 没有 libx264")
		return
	}
	rotate := o.Rotate
	if rotate == "" {
		rotate = "auto"
	}
	var vf []string
	args := append(baseArgs())
	if rotate != "auto" {
		args = append(args, "-noautorotate")
	}
	args = append(args, "-i", m.Path)
	switch rotate {
	case "90":
		vf = append(vf, "transpose=1")
	case "270":
		vf = append(vf, "transpose=2")
	case "180":
		vf = append(vf, "hflip", "vflip")
	case "auto", "0":
	default:
		p.Blocks = append(p.Blocks, "不支持这个旋转角度")
		return
	}
	if o.CropW > 0 && o.CropH > 0 {
		vf = append(vf, fmt.Sprintf("crop=%d:%d:%d:%d", even(o.CropW), even(o.CropH), o.CropX, o.CropY))
	}
	if scale := scaleFilter(o.Scale); scale != "" {
		vf = append(vf, scale)
	}
	if o.Deshake {
		vf = append(vf, "deshake")
	}
	vf = append(vf, "scale=trunc(iw/2)*2:trunc(ih/2)*2")
	finishPaths(p, dir, stem(m.Path)+"_画面", ".mp4", m.Path, exists)
	args = append(args, "-vf", strings.Join(vf, ","), "-c:v", "libx264", "-crf", "18", "-preset", "medium")
	if m.HasAudio {
		args = append(args, "-c:a", "copy")
	} else {
		args = append(args, "-an")
	}
	args = append(args, "-movflags", "+faststart", p.Partial)
	p.Steps = []Step{{Args: args}}
	if rotate == "auto" && m.Rotation != 0 {
		p.Note = "按旋转标记摆正画面"
	} else {
		p.Note = "按所选方式调整画面"
	}
}

func buildGIF(p *Plan, o ImageOpts, m ffrun.Media, caps *ffrun.Capabilities, dir string, exists func(string) bool) {
	if !m.HasVideo || m.IsImage {
		p.Blocks = append(p.Blocks, "导出 GIF 需要视频")
		return
	}
	if caps != nil && !caps.HasEncoder("gif") {
		p.Blocks = append(p.Blocks, "当前 ffmpeg 不能写出 GIF")
		return
	}
	fps := o.GIFFPS
	if fps <= 0 {
		fps = 12
	}
	width := o.GIFW
	if width <= 0 {
		width = 480
	}
	if m.Duration > 15 {
		p.Warnings = append(p.Warnings, "超过 15 秒的 GIF 体积会很大")
	}
	finishPaths(p, dir, stem(m.Path)+"_动图", ".gif", m.Path, exists)
	palette := p.Partial + ".palette.png"
	p.Temps = []string{palette}
	vf := fmt.Sprintf("fps=%d,scale=%d:-1:flags=lanczos", fps, width)
	p.Steps = []Step{
		{Args: append(baseArgs(), "-i", m.Path, "-vf", vf+",palettegen", palette)},
		{Args: append(baseArgs(), "-i", m.Path, "-i", palette, "-lavfi", vf+"[x];[x][1:v]paletteuse", p.Partial)},
	}
	p.Note = fmt.Sprintf("导出 %d px、%d fps 的 GIF", width, fps)
}
