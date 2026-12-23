package job

import (
	"strings"
	"testing"
)

func TestParseAndExportRoundTrip(t *testing.T) {
	src := `ffmpeg -y -i "海边 日落.mp4" -c:v libx264 -crf 20 -c:a aac out.mp4`
	args, err := ParseCommand(src)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"-y", "-i", "海边 日落.mp4", "-c:v", "libx264", "-crf", "20", "-c:a", "aac", "out.mp4"}
	if strings.Join(args, "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("parsed %#v", args)
	}
	exported := ExportCommand(args)
	again, err := ParseCommand(exported)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(again, "\x00") != strings.Join(args, "\x00") {
		t.Fatalf("roundtrip %q -> %#v", exported, again)
	}
}

func TestParseRejectsShell(t *testing.T) {
	if _, err := ParseCommand("ffmpeg -i a.mp4 out.mp4 && rm -rf /"); err == nil {
		t.Fatal("shell command should be rejected")
	}
}

func TestImportPlanRewritesPartial(t *testing.T) {
	args, err := ParseCommand(`ffmpeg -i in.mp4 -c copy out.mp4`)
	if err != nil {
		t.Fatal(err)
	}
	p := ImportPlan(args)
	if len(p.Blocks) != 0 {
		t.Fatal(p.Blocks)
	}
	joined := strings.Join(p.Steps[0].Args, " ")
	if !strings.Contains(joined, "out.partial.mp4") || !strings.Contains(joined, "-progress") {
		t.Fatalf("%s", joined)
	}
	if p.Output != "out.mp4" {
		t.Fatalf("output %s", p.Output)
	}
}

func TestRedactHidesStreamKey(t *testing.T) {
	got := Redact("ffmpeg -re -i a.mp4 -f flv rtmp://live.example/app/secret-key")
	if strings.Contains(got, "secret-key") {
		t.Fatalf("key leaked: %s", got)
	}
}
