package ffrun

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestParseHelpKeepsSpacedEnum(t *testing.T) {
	text := `Filter afireqsrc
afireqsrc AVOptions:
   preset            <int>        ..F.A...... set equalizer preset (from -1 to 17) (default flat)
     deep bass       6            ..F.A......
     vocal booster   17           ..F.A......
Exiting with exit code 0
`
	opts := ParseHelp(text)
	if len(opts) != 1 || opts[0].Name != "preset" {
		t.Fatalf("%+v", opts)
	}
	if opts[0].Min != "-1" || opts[0].Max != "17" || opts[0].Default != "flat" {
		t.Fatalf("%+v", opts[0])
	}
	if len(opts[0].Values) != 2 || opts[0].Values[0].Name != "deep bass" || opts[0].Values[1].Name != "vocal booster" {
		t.Fatalf("%+v", opts[0].Values)
	}
}

func TestParseLists(t *testing.T) {
	enc := ParseCodecList(" ------\n V....D libx264    H.264\n A....D aac    AAC\n", "encoder")
	if len(enc) != 2 || enc[0].Name != "libx264" || enc[0].Media != "video" || enc[1].Media != "audio" {
		t.Fatalf("%+v", enc)
	}
	fl := ParseFilterList(" ------\n TS scale             V->V    Scale\n")
	if len(fl) != 1 || fl[0].Name != "scale" || fl[0].IO != "V->V" {
		t.Fatalf("%+v", fl)
	}
}

func devTools(t *testing.T) Tools {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	dir := filepath.Join(root, "third_party", "ffmpeg", runtime.GOOS+"-"+runtime.GOARCH)
	tools, ok := pair(dir, "bundled")
	if !ok {
		t.Skip("没有开发用 ffmpeg")
	}
	return tools
}

func TestProbeStillImage(t *testing.T) {
	tools := devTools(t)
	dir := t.TempDir()
	png := filepath.Join(dir, "样图.png")
	if b, err := exec.Command(tools.FFmpeg, "-hide_banner", "-loglevel", "error", "-y", "-f", "lavfi", "-i", "testsrc2=s=640x360", "-frames:v", "1", png).CombinedOutput(); err != nil {
		t.Fatalf("%s", b)
	}
	m := Probe(t.Context(), tools.FFprobe, png)
	if m.Error != "" || !m.IsImage || m.Width != 640 || m.Height != 360 {
		t.Fatalf("%+v", m)
	}
}

func TestStillImageRecognizesHEIC(t *testing.T) {
	if !isStillImage(Media{Path: "/tmp/照片.heic", VideoCodec: "hevc"}) {
		t.Fatal("HEIC 应识别为图片")
	}
	if !isStillImage(Media{Path: "/tmp/照片.avif", VideoCodec: "av1"}) {
		t.Fatal("AVIF 应识别为图片")
	}
	if isStillImage(Media{Path: "/tmp/片子.mp4", VideoCodec: "hevc", Duration: 0}) {
		t.Fatal("普通 HEVC 视频不应识别为图片")
	}
}

func TestProbeHEICAndAVIF(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("用系统工具生成 HEIC 和 AVIF")
	}
	tools := devTools(t)
	dir := t.TempDir()
	png := filepath.Join(dir, "样图.png")
	if b, err := exec.Command(tools.FFmpeg, "-hide_banner", "-loglevel", "error", "-y", "-f", "lavfi", "-i", "testsrc2=s=640x360", "-frames:v", "1", png).CombinedOutput(); err != nil {
		t.Fatalf("%s", b)
	}
	for _, item := range []struct{ format, name string }{{"heic", "样图.heic"}, {"avif", "样图.avif"}} {
		out := filepath.Join(dir, item.name)
		if b, err := exec.Command("sips", "-s", "format", item.format, png, "--out", out).CombinedOutput(); err != nil {
			t.Fatalf("%s: %s", item.name, b)
		}
		m := Probe(t.Context(), tools.FFprobe, out)
		if m.Error != "" || !m.IsImage || m.Width != 640 || m.Height != 360 {
			t.Fatalf("%s: %+v", item.name, m)
		}
	}
}

func TestLiveHelp(t *testing.T) {
	tools := devTools(t)
	text, err := output(t.Context(), tools.FFmpeg, "-hide_banner", "-h", "encoder=libx264")
	if err != nil && text == "" {
		t.Fatal(err)
	}
	opts := ParseHelp(text)
	found := false
	for _, o := range opts {
		if o.Name == "crf" {
			found = true
		}
	}
	if !found {
		t.Fatalf("libx264 没有解析到 crf，共 %d 个参数", len(opts))
	}
	text, _ = output(t.Context(), tools.FFmpeg, "-hide_banner", "-h", "filter=afireqsrc")
	opts = ParseHelp(text)
	ok := false
	for _, o := range opts {
		for _, v := range o.Values {
			if v.Name == "deep bass" {
				ok = true
			}
		}
	}
	if !ok {
		t.Fatal("没有解析到带空格的枚举名 deep bass")
	}
	if _, err := os.Stat(tools.FFprobe); err != nil {
		t.Fatal(err)
	}
}
