package ffrun

import (
	"regexp"
	"strconv"
	"strings"
)

// EnumValue 是参数的一个可选值。
type EnumValue struct {
	Name  string `json:"name"`
	Value string `json:"value,omitempty"`
	Help  string `json:"help,omitempty"`
}

// Option 是从 ffmpeg 帮助文本解析出的一个参数。
type Option struct {
	Name    string      `json:"name"`
	Type    string      `json:"type"`
	Flags   string      `json:"flags"`
	Help    string      `json:"help"`
	Default string      `json:"default,omitempty"`
	Min     string      `json:"min,omitempty"`
	Max     string      `json:"max,omitempty"`
	Group   string      `json:"group,omitempty"`
	Values  []EnumValue `json:"values,omitempty"`
}

// Component 是一个编码器、滤镜、封装格式等。
type Component struct {
	Name    string   `json:"name"`
	Kind    string   `json:"kind"`
	Media   string   `json:"media,omitempty"`
	IO      string   `json:"io,omitempty"`
	Help    string   `json:"help,omitempty"`
	Options []Option `json:"options,omitempty"`
}

var (
	flagField = regexp.MustCompile(`^[A-Z.]{6,}$`)
	rangeRe   = regexp.MustCompile(`\(from ([^ ]+) to ([^)]+)\)`)
	defaultRe = regexp.MustCompile(`\(default (.*)\)$`)
)

// ParseHelp 解析 `ffmpeg -h encoder=…`、`-h filter=…` 这类输出。
// 帮助文本不是稳定接口，解析失败的行会被跳过，不影响其余参数。
func ParseHelp(text string) []Option {
	var opts []Option
	group := ""
	inOpts := false
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimRight(raw, "\r")
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "Exiting with exit code") {
			continue
		}
		if strings.HasSuffix(trim, "AVOptions:") {
			inOpts = true
			group = strings.TrimSpace(strings.TrimSuffix(trim, "AVOptions:"))
			continue
		}
		if !inOpts {
			continue
		}
		fields := strings.Fields(line)
		flagAt := -1
		for i, f := range fields {
			if flagField.MatchString(f) {
				flagAt = i
				break
			}
		}
		if flagAt < 0 {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		help := ""
		if flagAt+1 < len(fields) {
			help = strings.Join(fields[flagAt+1:], " ")
		}
		// 选项行带 <类型>；枚举行缩进更深，且类型位置不是 <…>。
		if flagAt >= 2 && strings.HasPrefix(fields[1], "<") && strings.HasSuffix(fields[1], ">") && indent <= 4 {
			opt := Option{
				Name:  strings.TrimPrefix(fields[0], "-"),
				Type:  strings.TrimSuffix(strings.TrimPrefix(fields[1], "<"), ">"),
				Flags: fields[flagAt],
				Help:  help,
				Group: group,
			}
			if m := rangeRe.FindStringSubmatch(help); m != nil {
				opt.Min, opt.Max = m[1], m[2]
			}
			if m := defaultRe.FindStringSubmatch(help); m != nil {
				opt.Default = strings.Trim(m[1], `"`)
			}
			opts = append(opts, opt)
			continue
		}
		if len(opts) == 0 || indent < 5 {
			continue
		}
		nameParts := fields[:flagAt]
		value := ""
		if n := len(nameParts); n > 0 {
			if _, err := strconv.Atoi(nameParts[n-1]); err == nil && n > 1 {
				value = nameParts[n-1]
				nameParts = nameParts[:n-1]
			}
		}
		if len(nameParts) == 0 {
			continue
		}
		last := &opts[len(opts)-1]
		last.Values = append(last.Values, EnumValue{
			Name:  strings.Join(nameParts, " "),
			Value: value,
			Help:  help,
		})
	}
	return opts
}

func afterSeparator(text string) []string {
	lines := strings.Split(text, "\n")
	start := 0
	for i, line := range lines {
		if strings.Contains(line, "------") || strings.TrimSpace(line) == "---" {
			start = i + 1
		}
	}
	return lines[start:]
}

// ParseCodecList 解析 -encoders / -decoders。
func ParseCodecList(text, kind string) []Component {
	var out []Component
	for _, line := range afterSeparator(text) {
		f := strings.Fields(line)
		if len(f) < 2 || len(f[0]) != 6 {
			continue
		}
		media := ""
		switch f[0][0] {
		case 'V':
			media = "video"
		case 'A':
			media = "audio"
		case 'S':
			media = "subtitle"
		}
		out = append(out, Component{Name: f[1], Kind: kind, Media: media, Help: strings.Join(f[2:], " ")})
	}
	return out
}

// ParseFilterList 解析 -filters。
func ParseFilterList(text string) []Component {
	var out []Component
	for _, line := range afterSeparator(text) {
		f := strings.Fields(line)
		if len(f) < 3 || !strings.Contains(f[2], "->") {
			continue
		}
		out = append(out, Component{Name: f[1], Kind: "filter", IO: f[2], Help: strings.Join(f[3:], " ")})
	}
	return out
}

// ParseFormatList 解析 -muxers / -demuxers。
func ParseFormatList(text, kind string) []Component {
	var out []Component
	for _, line := range afterSeparator(text) {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		// 标志位长度不固定，名称是第一个不含点号标记的字段。
		nameIdx := 0
		if len(f[0]) <= 3 && strings.Trim(f[0], "DE.") == "" {
			nameIdx = 1
		}
		if nameIdx >= len(f) {
			continue
		}
		out = append(out, Component{Name: f[nameIdx], Kind: kind, Help: strings.Join(f[nameIdx+1:], " ")})
	}
	return out
}

// ParseNameList 解析 -bsfs，以及 -protocols 的输入或输出段。
func ParseNameList(text, kind string) []Component {
	var out []Component
	section := ""
	for _, line := range strings.Split(text, "\n") {
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasSuffix(trim, ":") && !strings.HasPrefix(line, " ") {
			if strings.HasPrefix(trim, "Input") {
				section = "input"
			} else if strings.HasPrefix(trim, "Output") {
				section = "output"
			}
			continue
		}
		if strings.HasSuffix(trim, "filters:") || strings.HasSuffix(trim, "protocols:") {
			continue
		}
		name := trim
		if kind == "protocol" && section == "" {
			continue
		}
		out = append(out, Component{Name: name, Kind: kind, IO: section})
	}
	return out
}
