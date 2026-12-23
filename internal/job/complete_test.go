package job

import (
	"strings"
	"testing"
)

func TestGraphLinearAndExplain(t *testing.T) {
	vf, complex := GraphFilter(FilterGraph{
		Nodes: []GraphNode{
			{ID: "a", Name: "scale", Params: map[string]string{"w": "1280", "h": "-2"}},
			{ID: "b", Name: "fps", Params: map[string]string{"fps": "30"}},
		},
		Edges: []GraphEdge{{From: "a", To: "b"}},
	})
	if vf != "scale=h=-2:w=1280,fps=fps=30" || complex != "" {
		t.Fatalf("vf=%s complex=%s", vf, complex)
	}
	if !strings.Contains(Explain("No space left on device"), "磁盘已满") {
		t.Fatal(Explain("No space left on device"))
	}
}

func TestParseAdvancedRoundTrip(t *testing.T) {
	args := []string{"-i", "a.mp4", "-map", "0:0", "-c:v", "libx264", "-crf", "20", "-c:a", "aac", "out.mp4"}
	o := ParseAdvanced(args)
	if o.Video != "libx264" || o.Audio != "aac" || o.Params["crf"] != "20" {
		t.Fatalf("%#v", o)
	}
}
