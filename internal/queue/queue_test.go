package queue

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/imdake/travisher/internal/ffrun"
	"github.com/imdake/travisher/internal/job"
	"github.com/imdake/travisher/internal/store"
)

func tools(t *testing.T) ffrun.Tools {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	dir := filepath.Join(root, "third_party", "ffmpeg", runtime.GOOS+"-"+runtime.GOARCH)
	ff := filepath.Join(dir, "ffmpeg")
	fp := filepath.Join(dir, "ffprobe")
	if _, err := os.Stat(ff); err != nil {
		t.Skip("没有开发用 ffmpeg")
	}
	return ffrun.Tools{FFmpeg: ff, FFprobe: fp}
}

func sample(t *testing.T, ff, dir string) string {
	t.Helper()
	out := filepath.Join(dir, "样片.mp4")
	cmd := exec.Command(ff, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "testsrc2=s=640x360:r=30:d=4",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=4",
		"-c:v", "libx264", "-preset", "ultrafast", "-g", "30", "-c:a", "aac", "-shortest", out)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("生成样片失败: %s", b)
	}
	return out
}

func waitStatus(t *testing.T, q *Queue, id, want string) store.JobRow {
	t.Helper()
	deadline := time.Now().Add(40 * time.Second)
	for time.Now().Before(deadline) {
		for _, row := range q.List() {
			if row.ID == id && row.Status == want {
				return row
			}
			if row.ID == id && (row.Status == "failed" || row.Status == "canceled") && row.Status != want {
				t.Fatalf("任务变成 %s: %s", row.Status, row.Error)
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	t.Fatalf("等待 %s 超时", want)
	return store.JobRow{}
}

func TestTranscodeCompressTrimAndCancel(t *testing.T) {
	tl := tools(t)
	dir := t.TempDir()
	src := sample(t, tl.FFmpeg, dir)
	db, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	q := New(db, tl.FFmpeg, filepath.Join(dir, "logs"), 1, nil)
	media := ffrun.Probe(t.Context(), tl.FFprobe, src)
	if media.Error != "" || !media.HasVideo {
		t.Fatalf("probe: %+v", media)
	}
	caps := &ffrun.Capabilities{Encoders: []ffrun.Component{{Name: "libx264"}, {Name: "libx265"}, {Name: "mjpeg"}, {Name: "png"}, {Name: "libwebp"}}}
	exists := func(p string) bool { _, err := os.Stat(p); return err == nil }

	req := job.Defaults()
	req.Task = "transcode"
	req.Trans.Video = "h264"
	req.Trans.CRF = 28
	plan := job.Build(req, media, caps, exists)
	if len(plan.Blocks) > 0 {
		t.Fatal(plan.Blocks)
	}
	row, err := q.Enqueue("transcode", "转码", plan)
	if err != nil {
		t.Fatal(err)
	}
	if row.CreatedAt == 0 || row.UpdatedAt == 0 {
		t.Fatal("入队后缺少时间戳")
	}
	listed := q.List()
	if len(listed) == 0 || listed[0].CreatedAt == 0 || listed[0].UpdatedAt == 0 {
		t.Fatal("队列内存任务缺少时间戳")
	}
	done := waitStatus(t, q, row.ID, "done")
	if done.CreatedAt == 0 || done.UpdatedAt == 0 {
		t.Fatal("完成后缺少时间戳")
	}
	if _, err := os.Stat(done.Output); err != nil {
		t.Fatal("转码输出不存在")
	}
	if _, err := os.Stat(plan.Partial); err == nil {
		t.Fatal("完成后仍留下临时文件")
	}
	got := ffrun.Probe(t.Context(), tl.FFprobe, done.Output)
	if got.Error != "" || got.Duration < 3 {
		t.Fatalf("转码结果无法读取: %+v", got)
	}

	req.Task = "compress"
	req.Comp.Mode = "size"
	req.Comp.TargetMB = 1
	plan = job.Build(req, media, caps, exists)
	if len(plan.Blocks) > 0 {
		t.Fatal(plan.Blocks)
	}
	row, err = q.Enqueue("compress", "压缩", plan)
	if err != nil {
		t.Fatal(err)
	}
	done = waitStatus(t, q, row.ID, "done")
	st, err := os.Stat(done.Output)
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() > 1<<20 {
		t.Fatalf("压缩结果 %d 字节，超过 1 MB", st.Size())
	}

	req.Task = "trim"
	req.Trim.Start = 1
	req.Trim.End = 2.5
	req.Trim.Lossless = true
	plan = job.Build(req, media, caps, exists)
	row, err = q.Enqueue("trim", "剪切", plan)
	if err != nil {
		t.Fatal(err)
	}
	done = waitStatus(t, q, row.ID, "done")
	got = ffrun.Probe(t.Context(), tl.FFprobe, done.Output)
	if got.Error != "" || got.Duration < 1 {
		t.Fatalf("剪切结果异常: %+v", got)
	}

	// 取消：用很慢的预设，确保任务还在跑。
	slow := media
	req = job.Defaults()
	req.Trans.Video = "h264"
	plan = job.Build(req, slow, caps, exists)
	plan.Steps[0].Args = append([]string{}, plan.Steps[0].Args...)
	for i, a := range plan.Steps[0].Args {
		if a == "medium" {
			plan.Steps[0].Args[i] = "veryslow"
		}
	}
	// 加长输入，避免瞬间结束。
	long := filepath.Join(dir, "长样片.mp4")
	cmd := exec.Command(tl.FFmpeg, "-hide_banner", "-loglevel", "error", "-y", "-stream_loop", "8", "-i", src, "-c", "copy", long)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s", b)
	}
	mediaLong := ffrun.Probe(t.Context(), tl.FFprobe, long)
	plan = job.Build(req, mediaLong, caps, exists)
	for i, a := range plan.Steps[0].Args {
		if a == "medium" {
			plan.Steps[0].Args[i] = "veryslow"
		}
	}
	row, err = q.Enqueue("transcode", "取消", plan)
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		running := false
		for _, r := range q.List() {
			if r.ID == row.ID && r.Status == "running" && r.Progress > 0 {
				running = true
			}
		}
		if running {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err := q.Cancel(row.ID); err != nil {
		t.Fatal(err)
	}
	waitStatus(t, q, row.ID, "canceled")
	if _, err := os.Stat(plan.Partial); err == nil {
		t.Fatal("取消后留下了临时文件")
	}
	if _, err := os.Stat(plan.Output); err == nil {
		t.Fatal("取消后不应生成正式输出")
	}
	if _, err := os.Stat(src); err != nil {
		t.Fatal("原文件被改动")
	}

	png := filepath.Join(dir, "样图.png")
	if b, err := exec.Command(tl.FFmpeg, "-hide_banner", "-loglevel", "error", "-y", "-f", "lavfi", "-i", "testsrc2=s=640x360", "-frames:v", "1", png).CombinedOutput(); err != nil {
		t.Fatalf("%s", b)
	}
	img := ffrun.Probe(t.Context(), tl.FFprobe, png)
	if !img.IsImage {
		t.Fatalf("样图未被识别为图片: %+v", img)
	}
	req = job.Defaults()
	req.Task = "image"
	req.Image.Mode = "convert"
	req.Image.Format = "jpg"
	plan = job.Build(req, img, caps, exists)
	if len(plan.Blocks) > 0 {
		t.Fatal(plan.Blocks)
	}
	row, err = q.Enqueue("image", "图片", plan)
	if err != nil {
		t.Fatal(err)
	}
	done = waitStatus(t, q, row.ID, "done")
	got = ffrun.Probe(t.Context(), tl.FFprobe, done.Output)
	if got.Error != "" || got.VideoCodec != "mjpeg" {
		t.Fatalf("图片转换结果异常: %+v", got)
	}

	req.Image.Mode = "video"
	req.Image.Seconds = 1
	plan = job.Build(req, img, caps, exists)
	row, err = q.Enqueue("image", "图片转视频", plan)
	if err != nil {
		t.Fatal(err)
	}
	done = waitStatus(t, q, row.ID, "done")
	got = ffrun.Probe(t.Context(), tl.FFprobe, done.Output)
	if got.Error != "" || !got.HasVideo || got.Duration < 0.8 {
		t.Fatalf("图片转视频结果异常: %+v", got)
	}
}

func TestMergeAudioSubtitlePictureAndGIF(t *testing.T) {
	tl := tools(t)
	dir := t.TempDir()
	src := sample(t, tl.FFmpeg, dir)
	src2 := filepath.Join(dir, "样片2.mp4")
	if b, err := exec.Command(tl.FFmpeg, "-hide_banner", "-loglevel", "error", "-y", "-i", src, "-c", "copy", src2).CombinedOutput(); err != nil {
		t.Fatalf("%s", b)
	}
	db, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	q := New(db, tl.FFmpeg, filepath.Join(dir, "logs"), 1, nil)
	a := ffrun.Probe(t.Context(), tl.FFprobe, src)
	b := ffrun.Probe(t.Context(), tl.FFprobe, src2)
	caps := &ffrun.Capabilities{Encoders: []ffrun.Component{{Name: "libx264"}, {Name: "aac"}, {Name: "gif"}, {Name: "libmp3lame"}}}
	exists := func(p string) bool { _, err := os.Stat(p); return err == nil }

	req := job.Defaults()
	req.Task = "merge"
	plan := job.BuildMerge(req, []ffrun.Media{a, b}, caps, exists)
	if len(plan.Blocks) > 0 {
		t.Fatal(plan.Blocks)
	}
	row, err := q.Enqueue("merge", "合并", plan)
	if err != nil {
		t.Fatal(err)
	}
	done := waitStatus(t, q, row.ID, "done")
	got := ffrun.Probe(t.Context(), tl.FFprobe, done.Output)
	if got.Error != "" || got.Duration < 7 {
		t.Fatalf("合并结果异常: %+v", got)
	}

	req = job.Defaults()
	req.Task = "audio"
	req.Audio.Mode = "loudnorm"
	plan = job.Build(req, a, caps, exists)
	row, err = q.Enqueue("audio", "响度", plan)
	if err != nil {
		t.Fatal(err)
	}
	done = waitStatus(t, q, row.ID, "done")
	got = ffrun.Probe(t.Context(), tl.FFprobe, done.Output)
	if got.Error != "" || !got.HasAudio || got.HasVideo {
		t.Fatalf("音频结果异常: %+v", got)
	}

	srt := filepath.Join(dir, "字幕.srt")
	if err := os.WriteFile(srt, []byte("1\n00:00:00,000 --> 00:00:02,000\n你好\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	req = job.Defaults()
	req.Task = "subtitle"
	req.Subtitle.Mode = "burn"
	req.Subtitle.Path = srt
	plan = job.Build(req, a, caps, exists)
	if len(plan.Blocks) > 0 {
		t.Fatal(plan.Blocks)
	}
	row, err = q.Enqueue("subtitle", "字幕", plan)
	if err != nil {
		t.Fatal(err)
	}
	done = waitStatus(t, q, row.ID, "done")
	got = ffrun.Probe(t.Context(), tl.FFprobe, done.Output)
	if got.Error != "" || !got.HasVideo {
		t.Fatalf("字幕结果异常: %+v", got)
	}

	req = job.Defaults()
	req.Task = "picture"
	req.Picture.Rotate = "90"
	plan = job.Build(req, a, caps, exists)
	row, err = q.Enqueue("picture", "画面", plan)
	if err != nil {
		t.Fatal(err)
	}
	done = waitStatus(t, q, row.ID, "done")
	got = ffrun.Probe(t.Context(), tl.FFprobe, done.Output)
	if got.Error != "" || got.Width != 360 || got.Height != 640 {
		t.Fatalf("画面结果异常: %+v", got)
	}

	req = job.Defaults()
	req.Task = "image"
	req.Image.Mode = "gif"
	plan = job.Build(req, a, caps, exists)
	row, err = q.Enqueue("image", "GIF", plan)
	if err != nil {
		t.Fatal(err)
	}
	done = waitStatus(t, q, row.ID, "done")
	if _, err := os.Stat(done.Output); err != nil {
		t.Fatal("没有生成 GIF")
	}
}
