package job

import "strings"

// Explain 把常见失败转成原因和建议。
func Explain(raw string) string {
	s := strings.ToLower(raw)
	switch {
	case strings.Contains(s, "invalid data") || strings.Contains(s, "moov atom not found") || strings.Contains(s, "error while decoding"):
		return "文件损坏或不完整。建议先用播放器确认能否打开，或换一个源文件。"
	case strings.Contains(s, "unknown encoder") || strings.Contains(s, "encoder not found"):
		return "当前 ffmpeg 没有这个编码器。建议改用软件编码，或重新扫描能力。"
	case strings.Contains(s, "could not find codec parameters") || strings.Contains(s, "not currently supported in container") || strings.Contains(s, "codec not currently supported"):
		return "目标格式不支持当前编码。建议改用重新编码，或换成 MKV。"
	case strings.Contains(s, "permission denied") || strings.Contains(s, "operation not permitted"):
		return "没有写入权限。建议换一个输出目录，或检查文件夹权限。"
	case strings.Contains(s, "no space left") || strings.Contains(s, "disk full"):
		return "磁盘已满。建议清理空间后再试。"
	case strings.Contains(s, "width not divisible") || strings.Contains(s, "height not divisible"):
		return "分辨率不是偶数。建议在画面任务里缩放，或让软件自动调整。"
	case strings.Contains(s, "font") && (strings.Contains(s, "not found") || strings.Contains(s, "cannot find")):
		return "缺少字幕字体。建议安装中文字体后再烧录。"
	case strings.Contains(s, "connection refused") || strings.Contains(s, "network is unreachable") || strings.Contains(s, "failed to resolve"):
		return "网络中断。建议检查推流地址和网络后再试。"
	case strings.Contains(s, "cannot open") && strings.Contains(s, "avfoundation") || strings.Contains(s, "screen recording") || strings.Contains(s, "not authorized"):
		return "没有录屏或麦克风权限。建议在系统设置里允许后再录。"
	default:
		if strings.TrimSpace(raw) == "" {
			return "处理失败。可以打开日志查看原始输出。"
		}
		return raw
	}
}
