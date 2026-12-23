package job

import "strings"

// ParseAdvanced 从已生成的参数里还原全部参数表单。
func ParseAdvanced(args []string) AdvancedOpts {
	o := AdvancedOpts{Video: "copy", Audio: "copy", Format: "mp4", Params: map[string]string{}}
	for i := 0; i < len(args); i++ {
		a := args[i]
		next := ""
		if i+1 < len(args) {
			next = args[i+1]
		}
		switch a {
		case "-map":
			if next != "" {
				o.Maps = append(o.Maps, next)
				i++
			}
		case "-c:v", "-codec:v", "-vcodec":
			if next != "" {
				o.Video = next
				i++
			}
		case "-c:a", "-codec:a", "-acodec":
			if next != "" {
				o.Audio = next
				i++
			}
		case "-c", "-codec":
			if next != "" {
				o.Video = next
				o.Audio = next
				i++
			}
		case "-vf":
			o.VF = next
			i++
		case "-af":
			o.AF = next
			i++
		case "-crf", "-preset", "-b:v", "-b:a", "-r", "-s", "-pix_fmt", "-movflags", "-tune", "-profile:v":
			if next != "" {
				o.Params[strings.TrimPrefix(a, "-")] = next
				i++
			}
		}
	}
	if len(args) > 0 {
		out := args[len(args)-1]
		if i := strings.LastIndex(out, "."); i >= 0 {
			o.Format = strings.TrimPrefix(strings.ToLower(out[i:]), ".")
			o.Format = strings.TrimSuffix(o.Format, "partial")
			if strings.Contains(out, ".partial.") {
				o.Format = strings.TrimPrefix(out[strings.LastIndex(out, ".partial.")+9:], ".")
			}
		}
	}
	return o
}

// RequestFromCommand 把导入的命令尽量还原成全部参数任务。
func RequestFromCommand(text string) (Request, error) {
	args, err := ParseCommand(text)
	if err != nil {
		return Request{}, err
	}
	req := Defaults()
	req.Task = "advanced"
	req.Advanced = ParseAdvanced(args)
	for i := 0; i < len(args)-1; i++ {
		if args[i] == "-i" {
			req.Inputs = append(req.Inputs, args[i+1])
		}
	}
	return req, nil
}
