package job

import (
	"strings"

	"github.com/imdake/travisher/internal/ffrun"
)

// Job 是所有界面共同编辑的任务。
type Job struct {
	Inputs  []JobInput  `json:"inputs"`
	Outputs []JobOutput `json:"outputs"`
	Graph   FilterGraph `json:"graph"`
	Passes  int         `json:"passes"`
	Origin  string      `json:"origin"`
	Custom  bool        `json:"custom"`
	Extra   []string    `json:"extra,omitempty"`
	Request Request     `json:"request"`
}

type JobInput struct {
	Path  string  `json:"path"`
	Start float64 `json:"start,omitempty"`
	End   float64 `json:"end,omitempty"`
}

type JobOutput struct {
	Path      string   `json:"path"`
	Container string   `json:"container"`
	Streams   []string `json:"streams,omitempty"`
	Video     string   `json:"video,omitempty"`
	Audio     string   `json:"audio,omitempty"`
}

// FromPlan 把已生成的计划还原成可继续编辑的 Job。
func FromPlan(req Request, media ffrun.Media, p Plan) Job {
	j := Job{
		Inputs:  []JobInput{{Path: media.Path, Start: req.Trim.Start, End: req.Trim.End}},
		Outputs: []JobOutput{{Path: p.Output, Container: strings.TrimPrefix(extOf(p.Output), ".")}},
		Passes:  len(p.Steps),
		Origin:  req.Task,
		Request: req,
		Custom:  req.Custom,
		Graph:   req.Graph,
	}
	if j.Passes == 0 {
		j.Passes = 1
	}
	if len(p.Steps) > 0 {
		adv := ParseAdvanced(p.Steps[len(p.Steps)-1].Args)
		j.Outputs[0].Video = adv.Video
		j.Outputs[0].Audio = adv.Audio
		j.Outputs[0].Streams = adv.Maps
		j.Extra = extraFromParams(adv.Params)
	}
	return j
}

func extraFromParams(params map[string]string) []string {
	var out []string
	for k, v := range params {
		if v == "" {
			out = append(out, k)
		} else {
			out = append(out, k+"="+v)
		}
	}
	return out
}
