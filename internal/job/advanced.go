package job

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/imdake/travisher/internal/ffrun"
)

type AdvancedOpts struct {
	Maps    []string          `json:"maps"`
	Video   string            `json:"video"`
	Audio   string            `json:"audio"`
	VF      string            `json:"vf"`
	AF      string            `json:"af"`
	Params  map[string]string `json:"params"`
	Format  string            `json:"format"`
	Filters []FilterStep      `json:"filters"`
}

type FilterStep struct {
	Name   string            `json:"name"`
	Params map[string]string `json:"params"`
}

func BuildAdvanced(req Request, m ffrun.Media, caps *ffrun.Capabilities, exists func(string) bool) Plan {
	p := Plan{Input: m.Path, Duration: m.Duration}
	if m.Error != "" {
		p.Blocks = append(p.Blocks, m.Error)
		return p
	}
	o := req.Advanced
	format := o.Format
	if format == "" {
		format = "mp4"
	}
	dir := filepath.Dir(m.Path)
	finishPaths(&p, dir, stem(m.Path)+"_高级", "."+format, m.Path, exists)
	args := append(baseArgs(), "-i", m.Path)
	maps := o.Maps
	if len(maps) == 0 {
		maps = defaultMaps(m)
	}
	for _, mp := range maps {
		args = append(args, "-map", mp)
	}
	vf := strings.TrimSpace(o.VF)
	if vf == "" {
		vf = FilterChain(o.Filters)
	}
	if vf != "" {
		args = append(args, "-vf", vf)
	}
	if strings.TrimSpace(o.AF) != "" {
		args = append(args, "-af", o.AF)
	}
	video := o.Video
	if video == "" {
		video = "copy"
	}
	if video != "copy" && caps != nil && !caps.HasEncoder(video) {
		p.Blocks = append(p.Blocks, "当前 ffmpeg 没有编码器 "+video)
		return p
	}
	args = append(args, "-c:v", video)
	audio := o.Audio
	if audio == "" {
		audio = "copy"
	}
	if m.HasAudio {
		if audio != "copy" && caps != nil && !caps.HasEncoder(audio) {
			p.Blocks = append(p.Blocks, "当前 ffmpeg 没有编码器 "+audio)
			return p
		}
		args = append(args, "-c:a", audio)
	} else {
		args = append(args, "-an")
	}
	keys := make([]string, 0, len(o.Params))
	for k := range o.Params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := o.Params[k]
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		if !strings.HasPrefix(k, "-") {
			k = "-" + k
		}
		args = append(args, k)
		if strings.TrimSpace(v) != "" {
			args = append(args, v)
		}
	}
	if format == "mp4" || format == "mov" {
		args = append(args, "-movflags", "+faststart")
	}
	p.Steps = []Step{{Args: append(args, p.Partial)}}
	p.Note = "按所选流、编码器和参数生成"
	return p
}

func defaultMaps(m ffrun.Media) []string {
	var maps []string
	for _, st := range m.Streams {
		switch st.Type {
		case "video", "audio", "subtitle":
			maps = append(maps, fmt.Sprintf("0:%d", st.Index))
		}
	}
	if len(maps) == 0 {
		maps = []string{"0"}
	}
	return maps
}

// FilterChain 把滤镜步骤收成 -vf 或 -af 字符串。
func FilterChain(steps []FilterStep) string {
	var parts []string
	for _, st := range steps {
		if strings.TrimSpace(st.Name) == "" {
			continue
		}
		keys := make([]string, 0, len(st.Params))
		for k := range st.Params {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var kv []string
		for _, k := range keys {
			v := st.Params[k]
			if strings.TrimSpace(k) == "" || strings.TrimSpace(v) == "" {
				continue
			}
			kv = append(kv, k+"="+v)
		}
		if len(kv) == 0 {
			parts = append(parts, st.Name)
		} else {
			parts = append(parts, st.Name+"="+strings.Join(kv, ":"))
		}
	}
	return strings.Join(parts, ",")
}
