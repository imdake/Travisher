package job

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/imdake/travisher/internal/ffrun"
)

func media() ffrun.Media {
	return ffrun.Media{Path: "/tmp/海边 日落.mp4", Name: "海边 日落.mp4", Duration: 60, Size: 20 << 20, HasVideo: true, HasAudio: true, VideoCodec: "h264", AudioCodec: "aac", Width: 1920, Height: 1080}
}

func caps() *ffrun.Capabilities {
	return &ffrun.Capabilities{Encoders: []ffrun.Component{{Name: "libx264"}, {Name: "libx265"}, {Name: "libsvtav1"}, {Name: "aac"}, {Name: "png"}, {Name: "mjpeg"}, {Name: "libwebp"}, {Name: "bmp"}, {Name: "tiff"}, {Name: "gif"}, {Name: "libmp3lame"}, {Name: "flac"}, {Name: "libopus"}, {Name: "pcm_s16le"}}}
}

func TestTranscodeCopyAndWebMBlock(t *testing.T) {
	req := Defaults()
	req.Trans.Video = "copy"
	p := Build(req, media(), caps(), func(string) bool { return false })
	if len(p.Blocks) != 0 {
		t.Fatalf("blocks: %v", p.Blocks)
	}
	joined := strings.Join(p.Steps[0].Args, " ")
	if !strings.Contains(joined, "-c copy") {
		t.Fatalf("expected copy: %s", joined)
	}
	if !strings.HasSuffix(p.Output, "_转码.mp4") || !strings.Contains(p.Partial, ".partial.mp4") {
		t.Fatalf("paths %s %s", p.Output, p.Partial)
	}

	req.Trans.Video = "h265"
	req.Trans.Format = "webm"
	p = Build(req, media(), caps(), func(string) bool { return false })
	if len(p.Blocks) == 0 {
		t.Fatal("webm+h265 should be blocked")
	}
}

func TestCompressTargetUsesTwoPasses(t *testing.T) {
	req := Defaults()
	req.Task = "compress"
	req.Comp.Mode = "size"
	req.Comp.TargetMB = 5
	p := Build(req, media(), caps(), func(string) bool { return false })
	if len(p.Blocks) != 0 {
		t.Fatalf("blocks %v", p.Blocks)
	}
	if len(p.Steps) != 2 {
		t.Fatalf("steps %d", len(p.Steps))
	}
	if !strings.Contains(strings.Join(p.Steps[0].Args, " "), "-pass 1") {
		t.Fatalf("pass1 %v", p.Steps[0].Args)
	}
	if !strings.Contains(strings.Join(p.Steps[1].Args, " "), p.Partial) {
		t.Fatal("pass2 should write partial")
	}
}

func TestTrimLosslessAndRange(t *testing.T) {
	req := Defaults()
	req.Task = "trim"
	req.Trim.Start = 3
	req.Trim.End = 8
	req.Trim.Lossless = true
	p := Build(req, media(), caps(), func(string) bool { return false })
	if len(p.Blocks) != 0 {
		t.Fatal(p.Blocks)
	}
	args := strings.Join(p.Steps[0].Args, " ")
	if !strings.Contains(args, "-c copy") || !strings.Contains(args, "-ss 3.000") {
		t.Fatalf("%s", args)
	}
	req.Trim.End = 2
	p = Build(req, media(), caps(), func(string) bool { return false })
	if len(p.Blocks) == 0 {
		t.Fatal("bad range should block")
	}
}

func TestImageConvertAndVideo(t *testing.T) {
	req := Defaults()
	req.Task = "image"
	img := ffrun.Media{Path: "/tmp/封面.png", Name: "封面.png", IsImage: true, HasVideo: true, VideoCodec: "png", Width: 641, Height: 361}
	p := Build(req, img, caps(), func(string) bool { return false })
	if len(p.Blocks) != 0 {
		t.Fatal(p.Blocks)
	}
	if !strings.HasSuffix(p.Output, "_图片.jpg") {
		t.Fatalf("%s", p.Output)
	}
	req.Image.Mode = "video"
	req.Image.Seconds = 3
	p = Build(req, img, caps(), func(string) bool { return false })
	if len(p.Blocks) != 0 || !strings.Contains(strings.Join(p.Steps[0].Args, " "), "-loop 1") {
		t.Fatalf("%v %v", p.Blocks, p.Steps)
	}
	req.Image.Mode = "video"
	p = Build(req, media(), caps(), func(string) bool { return false })
	if len(p.Blocks) == 0 {
		t.Fatal("普通视频不应走图片转视频")
	}
}

func TestMergeAudioSubtitlePictureGIF(t *testing.T) {
	a := media()
	b := media()
	b.Path = "/tmp/第二段.mp4"
	b.Name = "第二段.mp4"
	req := Defaults()
	req.Task = "merge"
	p := BuildMerge(req, []ffrun.Media{a, b}, caps(), func(string) bool { return false })
	if len(p.Blocks) != 0 || len(p.Sidecars) != 1 || !strings.Contains(strings.Join(p.Steps[0].Args, " "), "-c copy") {
		t.Fatalf("lossless merge: %v %v", p.Blocks, p.Steps)
	}
	b.Width = 1280
	p = BuildMerge(req, []ffrun.Media{a, b}, caps(), func(string) bool { return false })
	if len(p.Blocks) != 0 || !strings.Contains(strings.Join(p.Steps[0].Args, " "), "concat=n=2") {
		t.Fatalf("encode merge: %v %v", p.Blocks, p.Steps)
	}

	req = Defaults()
	req.Task = "audio"
	p = Build(req, media(), caps(), func(string) bool { return false })
	if len(p.Blocks) != 0 || !strings.Contains(strings.Join(p.Steps[0].Args, " "), "-c:a copy") {
		t.Fatalf("extract: %v %v", p.Blocks, p.Steps)
	}
	req.Audio.Mode = "loudnorm"
	p = Build(req, media(), caps(), func(string) bool { return false })
	if len(p.Steps) != 2 || p.Steps[0].Capture != "loudnorm" {
		t.Fatalf("loudnorm steps: %+v", p.Steps)
	}

	req = Defaults()
	req.Task = "subtitle"
	req.Subtitle.Path = "/tmp/字幕.srt"
	p = Build(req, media(), caps(), func(string) bool { return false })
	if len(p.Blocks) != 0 || !strings.Contains(strings.Join(p.Steps[0].Args, " "), "mov_text") {
		t.Fatalf("embed: %v %v", p.Blocks, p.Steps)
	}
	req.Subtitle.Mode = "burn"
	p = Build(req, media(), caps(), func(string) bool { return false })
	if len(p.Blocks) != 0 || !strings.Contains(strings.Join(p.Steps[0].Args, " "), "subtitles=") {
		t.Fatalf("burn: %v %v", p.Blocks, p.Steps)
	}

	req = Defaults()
	req.Task = "picture"
	req.Picture.Rotate = "90"
	p = Build(req, media(), caps(), func(string) bool { return false })
	if len(p.Blocks) != 0 || !strings.Contains(strings.Join(p.Steps[0].Args, " "), "transpose=1") {
		t.Fatalf("picture: %v %v", p.Blocks, p.Steps)
	}

	req = Defaults()
	req.Task = "image"
	req.Image.Mode = "gif"
	p = Build(req, media(), caps(), func(string) bool { return false })
	if len(p.Blocks) != 0 || len(p.Steps) != 2 || !strings.HasSuffix(p.Output, "_动图.gif") {
		t.Fatalf("gif: %v %s", p.Blocks, p.Output)
	}
}

func TestUniquePathAndQuote(t *testing.T) {
	dir := filepath.Join(string(filepath.Separator), "tmp")
	seen := map[string]bool{filepath.Join(dir, "a_转码.mp4"): true}
	got := UniquePath(dir, "a_转码", ".mp4", func(p string) bool { return seen[p] })
	want := filepath.Join(dir, "a_转码_2.mp4")
	if got != want {
		t.Fatalf("%s", got)
	}
	q := Display("/bin/ffmpeg", []string{"-i", "海边 日落.mp4"})
	if !strings.Contains(q, "海边 日落.mp4") {
		t.Fatalf("%s", q)
	}
}
