package job

import (
	"strings"
	"testing"

	"github.com/imdake/travisher/internal/ffrun"
)

func TestAdvancedMapsAndParams(t *testing.T) {
	m := media()
	m.Streams = []ffrun.Stream{{Index: 0, Type: "video"}, {Index: 1, Type: "audio"}}
	req := Defaults()
	req.Task = "advanced"
	req.Advanced.Maps = []string{"0:0", "0:1"}
	req.Advanced.Video = "libx264"
	req.Advanced.Audio = "aac"
	req.Advanced.VF = "scale=1280:-2"
	req.Advanced.Params = map[string]string{"crf": "20", "preset": "fast"}
	p := Build(req, m, caps(), func(string) bool { return false })
	if len(p.Blocks) != 0 {
		t.Fatal(p.Blocks)
	}
	joined := strings.Join(p.Steps[0].Args, " ")
	for _, part := range []string{"-map 0:0", "-map 0:1", "-c:v libx264", "-c:a aac", "-vf scale=1280:-2", "-crf 20", "-preset fast"} {
		if !strings.Contains(joined, part) {
			t.Fatalf("missing %s in %s", part, joined)
		}
	}
}

func TestFilterChainStable(t *testing.T) {
	got := FilterChain([]FilterStep{
		{Name: "scale", Params: map[string]string{"w": "1280", "h": "-2"}},
		{Name: "fps", Params: map[string]string{"fps": "30"}},
	})
	if got != "scale=h=-2:w=1280,fps=fps=30" {
		t.Fatalf("%s", got)
	}
}
