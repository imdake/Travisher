package ffrun

import (
	"runtime"
	"strings"
	"testing"
)

func TestRecordArgsByPlatform(t *testing.T) {
	args, err := RecordArgs("3", "1", 30, "/tmp/out.partial.mkv")
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "-c:v libx264") || !strings.Contains(joined, "-r 30") || !strings.HasSuffix(joined, "/tmp/out.partial.mkv") {
		t.Fatalf("%s", joined)
	}
	switch runtime.GOOS {
	case "darwin":
		if !strings.Contains(joined, "-f avfoundation") || !strings.Contains(joined, "3:1") || !strings.Contains(joined, "-pixel_format uyvy422") {
			t.Fatalf("%s", joined)
		}
	case "windows":
		if !strings.Contains(joined, "gdigrab") && !strings.Contains(joined, "dshow") {
			t.Fatalf("%s", joined)
		}
	default:
		if !strings.Contains(joined, "x11grab") {
			t.Fatalf("%s", joined)
		}
	}
}

func TestStreamArgs(t *testing.T) {
	args := StreamArgs("/tmp/a.mp4", "rtmp://live.example/app/key")
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "-re") || !strings.Contains(joined, "-f flv") {
		t.Fatalf("%s", joined)
	}
}

func TestParseAVFoundation(t *testing.T) {
	text := `[AVFoundation indev @ 0x0] AVFoundation video devices:
[AVFoundation indev @ 0x0] [0] FaceTime HD Camera
[AVFoundation indev @ 0x0] [3] Capture screen 0
[AVFoundation indev @ 0x0] AVFoundation audio devices:
[AVFoundation indev @ 0x0] [1] MacBook Pro麦克风
`
	devs := parseAVFoundation(text)
	if len(devs) != 3 {
		t.Fatalf("%#v", devs)
	}
	if devs[1].Kind != "screen" || devs[1].ID != "3" {
		t.Fatalf("%#v", devs[1])
	}
	if devs[2].Kind != "mic" {
		t.Fatalf("%#v", devs[2])
	}
}
