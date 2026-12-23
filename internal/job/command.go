package job

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode"
)

// ParseCommand 把用户粘贴的命令拆成参数数组，不经过 shell。
func ParseCommand(text string) ([]string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("命令是空的")
	}
	var args []string
	var cur strings.Builder
	quote := rune(0)
	escaped := false
	flush := func() {
		if cur.Len() > 0 {
			args = append(args, cur.String())
			cur.Reset()
		}
	}
	for _, r := range text {
		if escaped {
			cur.WriteRune(r)
			escaped = false
			continue
		}
		if r == '\\' && quote != '\'' {
			escaped = true
			continue
		}
		if quote != 0 {
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
			continue
		}
		if r == '\'' || r == '"' {
			quote = r
			continue
		}
		if unicode.IsSpace(r) {
			flush()
			continue
		}
		if strings.ContainsRune("|;&<>", r) {
			return nil, fmt.Errorf("命令里不能包含 shell 符号")
		}
		cur.WriteRune(r)
	}
	if quote != 0 || escaped {
		return nil, fmt.Errorf("命令的引号没有闭合")
	}
	flush()
	if len(args) == 0 {
		return nil, fmt.Errorf("命令是空的")
	}
	base := strings.ToLower(filepath.Base(args[0]))
	if base == "ffmpeg" || base == "ffmpeg.exe" {
		args = args[1:]
	}
	if len(args) == 0 {
		return nil, fmt.Errorf("命令里没有参数")
	}
	return args, nil
}

// ImportPlan 把已解析的参数变成可执行计划。输出会先写到临时文件。
func ImportPlan(args []string) Plan {
	p := Plan{}
	if len(args) == 0 {
		p.Blocks = append(p.Blocks, "命令里没有参数")
		return p
	}
	out := args[len(args)-1]
	if strings.HasPrefix(out, "-") {
		p.Blocks = append(p.Blocks, "命令最后需要有输出文件")
		return p
	}
	inputs := commandInputs(args)
	if len(inputs) == 0 {
		p.Blocks = append(p.Blocks, "命令里没有输入文件")
		return p
	}
	for _, in := range inputs {
		if samePath(in, out) {
			p.Blocks = append(p.Blocks, "输出不能覆盖输入文件")
			return p
		}
		if isNetwork(in) {
			p.Warnings = append(p.Warnings, "命令会访问网络地址")
		}
	}
	if isNetwork(out) {
		p.Warnings = append(p.Warnings, "输出是网络地址，请确认推流目标")
	}
	p.Input = inputs[0]
	p.Output = out
	ext := filepath.Ext(out)
	if ext == "" {
		ext = ".mp4"
	}
	p.Partial = strings.TrimSuffix(out, filepath.Ext(out)) + ".partial" + ext
	rewritten := append([]string{}, args[:len(args)-1]...)
	rewritten = append(rewritten, p.Partial)
	if !hasFlag(rewritten, "-progress") {
		rewritten = append([]string{"-progress", "pipe:1"}, rewritten...)
	}
	if !hasFlag(rewritten, "-y") && !hasFlag(rewritten, "-n") {
		rewritten = append([]string{"-y"}, rewritten...)
	}
	p.Steps = []Step{{Args: rewritten}}
	p.Note = "按导入的命令执行，输出先写入临时文件"
	return p
}

func commandInputs(args []string) []string {
	var out []string
	for i := 0; i < len(args)-1; i++ {
		if args[i] == "-i" && i+1 < len(args) {
			out = append(out, args[i+1])
		}
	}
	return out
}

func hasFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}

func samePath(a, b string) bool {
	return filepath.Clean(a) == filepath.Clean(b)
}

func isNetwork(path string) bool {
	lower := strings.ToLower(path)
	return strings.HasPrefix(lower, "rtmp://") || strings.HasPrefix(lower, "rtmps://") || strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "udp://") || strings.HasPrefix(lower, "srt://")
}

// ExportCommand 把参数还原成可再导入的命令文本。
func ExportCommand(args []string) string {
	return Display("ffmpeg", args)
}

// Redact 隐藏推流地址里的密钥，供日志和界面显示。
func Redact(text string) string {
	parts := strings.Fields(text)
	for i, p := range parts {
		if isNetwork(p) {
			parts[i] = redactURL(p)
		}
	}
	return strings.Join(parts, " ")
}

func redactURL(raw string) string {
	if i := strings.Index(raw, "?"); i >= 0 {
		raw = raw[:i] + "?…"
	}
	u := raw
	if i := strings.LastIndex(u, "/"); i >= 0 && i+1 < len(u) && !strings.HasSuffix(u[:i], "/") {
		// 保留协议和主机，隐藏最后一段路径里的推流密钥。
		head := u[:i+1]
		if strings.Count(strings.TrimPrefix(strings.TrimPrefix(u, "rtmp://"), "rtmps://"), "/") >= 1 {
			return head + "…"
		}
	}
	return raw
}
