package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/imdake/travisher/internal/ffrun"
	"github.com/imdake/travisher/internal/i18n"
	"github.com/imdake/travisher/internal/job"
	"github.com/imdake/travisher/internal/queue"
	"github.com/imdake/travisher/internal/record"
	"github.com/imdake/travisher/internal/secure"
	"github.com/imdake/travisher/internal/store"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type AppService struct {
	mu         sync.Mutex
	db         *store.Store
	queue      *queue.Queue
	tools      ffrun.Tools
	caps       *ffrun.Capabilities
	scan       string
	live       record.Session
	allowClose bool
	locale     i18n.Locale
}

type Status struct {
	Ready    bool              `json:"ready"`
	Scanning bool              `json:"scanning"`
	Error    string            `json:"error"`
	Version  string            `json:"version"`
	FFmpeg   string            `json:"ffmpeg"`
	Source   string            `json:"source"`
	Encoders int               `json:"encoders"`
	Filters  int               `json:"filters"`
	Hardware []ffrun.HWEncoder `json:"hardware"`
}

type Settings struct {
	FFmpegPath  string `json:"ffmpegPath"`
	Concurrency int    `json:"concurrency"`
	Language    string `json:"language"`
	Theme       string `json:"theme"`
}

type PlanView struct {
	Input      string   `json:"input"`
	Name       string   `json:"name"`
	Output     string   `json:"output"`
	Command    string   `json:"command"`
	Commands   []string `json:"commands"`
	Warnings   []string `json:"warnings"`
	Blocks     []string `json:"blocks"`
	EstimateMB float64  `json:"estimateMB"`
	Note       string   `json:"note"`
	Duration   float64  `json:"duration"`
}

func NewAppService() *AppService {
	return &AppService{scan: "正在查找 ffmpeg", locale: i18n.DetectSystem()}
}

func (s *AppService) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	dir, err := appDataDir()
	if err != nil {
		return err
	}
	db, err := store.Open(dir)
	if err != nil {
		return err
	}
	s.db = db
	s.resolveStartupLocale()
	// 此时应用尚未进入运行态，原生菜单要等 ApplicationStarted 后再挂上。
	go s.boot()
	return nil
}

// resolveStartupLocale 按已保存的语言偏好决定菜单和对话框语言。
func (s *AppService) resolveStartupLocale() {
	pref := "system"
	if s.db != nil {
		pref = s.db.GetSetting("language", "system")
	}
	loc := i18n.DetectSystem()
	if pref != "" && pref != "system" {
		if matched := i18n.Match(pref); matched != "" {
			loc = matched
		}
	}
	s.mu.Lock()
	s.locale = loc
	s.mu.Unlock()
}

func (s *AppService) ServiceShutdown() error {
	if s.live.Running() {
		_, _ = s.live.Stop()
	}
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

func (s *AppService) boot() {
	custom := ""
	if s.db != nil {
		custom = s.db.GetSetting("ffmpegPath", "")
	}
	tools, err := ffrun.Locate(custom)
	if err != nil {
		s.setScan(err.Error())
		return
	}
	s.mu.Lock()
	s.tools = tools
	s.mu.Unlock()
	s.ensureQueue()
	s.loadOrScan(false)
}

func (s *AppService) setScan(msg string) {
	s.mu.Lock()
	s.scan = msg
	s.mu.Unlock()
	s.emit("status", s.Status())
}

func (s *AppService) ensureQueue() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.queue != nil || s.db == nil || s.tools.FFmpeg == "" {
		if s.queue != nil {
			s.queue.SetTools(s.tools.FFmpeg)
		}
		return
	}
	limit, _ := strconv.Atoi(s.db.GetSetting("concurrency", "1"))
	logDir := filepath.Join(filepath.Dir(s.dbPath()), "logs")
	s.queue = queue.New(s.db, s.tools.FFmpeg, logDir, limit, func(row store.JobRow) {
		if app := application.Get(); app != nil {
			app.Event.Emit("job", row)
		}
	})
}

func (s *AppService) dbPath() string {
	dir, _ := appDataDir()
	return filepath.Join(dir, "travisher.db")
}

func appDataDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "Travisher")
	legacy := filepath.Join(base, "Reelkit")
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if st, err := os.Stat(legacy); err == nil && st.IsDir() {
			_ = os.Rename(legacy, dir)
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	newDB := filepath.Join(dir, "travisher.db")
	oldDB := filepath.Join(dir, "reelkit.db")
	if _, err := os.Stat(newDB); os.IsNotExist(err) {
		if _, err := os.Stat(oldDB); err == nil {
			_ = os.Rename(oldDB, newDB)
			_ = os.Rename(oldDB+".bak", newDB+".bak")
		}
	}
	return dir, nil
}

func (s *AppService) loadOrScan(force bool) {
	s.mu.Lock()
	tools := s.tools
	s.scan = "正在读取 ffmpeg 能力"
	s.mu.Unlock()
	s.emit("status", s.Status())

	fp, err := ffrun.Fingerprint(tools.FFmpeg)
	if err != nil {
		s.setScan(err.Error())
		return
	}
	if !force {
		if raw, ok := s.db.LoadCapabilities(fp); ok {
			var caps ffrun.Capabilities
			if json.Unmarshal(raw, &caps) == nil && caps.Fingerprint == fp {
				s.mu.Lock()
				s.caps = &caps
				s.scan = ""
				s.mu.Unlock()
				s.emit("status", s.Status())
				return
			}
		}
	}
	caps, err := ffrun.Scan(context.Background(), tools)
	if err != nil {
		s.setScan(err.Error())
		return
	}
	if raw, err := caps.Marshal(); err == nil {
		_ = s.db.SaveCapabilities(fp, raw)
	}
	s.mu.Lock()
	s.caps = caps
	s.scan = ""
	s.mu.Unlock()
	s.emit("status", s.Status())
}

func (s *AppService) emit(name string, data any) {
	if app := application.Get(); app != nil {
		app.Event.Emit(name, data)
	}
}

func (s *AppService) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := Status{Error: s.scan, Scanning: s.scan != "" && s.caps == nil, FFmpeg: s.tools.FFmpeg, Source: s.tools.Source}
	if s.caps != nil {
		st.Ready = true
		st.Scanning = false
		st.Error = ""
		st.Version = s.caps.Version
		st.Encoders = len(s.caps.Encoders)
		st.Filters = len(s.caps.Filters)
		st.Hardware = s.caps.Hardware
	}
	return st
}

func (s *AppService) Rescan() Status {
	s.loadOrScan(true)
	return s.Status()
}

func (s *AppService) Settings() Settings {
	n, _ := strconv.Atoi(s.db.GetSetting("concurrency", "1"))
	if n < 1 {
		n = 1
	}
	return Settings{
		FFmpegPath:  s.db.GetSetting("ffmpegPath", ""),
		Concurrency: n,
		Language:    i18n.NormalizePref(s.db.GetSetting("language", "system")),
		Theme:       i18n.NormalizeTheme(s.db.GetSetting("theme", "system")),
	}
}

// SetLocale 记下界面当前实际使用的语言，供对话框和新建任务标题使用。
func (s *AppService) SetLocale(locale string) {
	loc := i18n.Match(locale)
	if loc == "" {
		loc = i18n.En
	}
	s.mu.Lock()
	s.locale = loc
	s.mu.Unlock()
	s.applyMenu()
}

func (s *AppService) currentLocale() i18n.Locale {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.locale == "" {
		return i18n.DetectSystem()
	}
	return s.locale
}

// SetWindowTheme 按当前浅色或深色更新窗口底色，避免切换主题时露出旧背景。
func (s *AppService) SetWindowTheme(resolved string) {
	app := application.Get()
	if app == nil {
		return
	}
	win := app.Window.Current()
	if win == nil {
		return
	}
	if resolved == "dark" {
		win.SetBackgroundColour(application.NewRGB(30, 33, 36))
		return
	}
	win.SetBackgroundColour(application.NewRGB(247, 248, 249))
}

func (s *AppService) SaveSettings(in Settings) (Status, error) {
	if in.Concurrency < 1 {
		in.Concurrency = 1
	}
	if in.Concurrency > 4 {
		in.Concurrency = 4
	}
	in.Language = i18n.NormalizePref(in.Language)
	in.Theme = i18n.NormalizeTheme(in.Theme)
	if err := s.db.SetSetting("ffmpegPath", strings.TrimSpace(in.FFmpegPath)); err != nil {
		return s.Status(), err
	}
	if err := s.db.SetSetting("concurrency", strconv.Itoa(in.Concurrency)); err != nil {
		return s.Status(), err
	}
	if err := s.db.SetSetting("language", in.Language); err != nil {
		return s.Status(), err
	}
	if err := s.db.SetSetting("theme", in.Theme); err != nil {
		return s.Status(), err
	}
	tools, err := ffrun.Locate(strings.TrimSpace(in.FFmpegPath))
	if err != nil {
		s.setScan(err.Error())
		return s.Status(), err
	}
	s.mu.Lock()
	s.tools = tools
	s.caps = nil
	s.mu.Unlock()
	s.ensureQueue()
	if s.queue != nil {
		s.queue.SetLimit(in.Concurrency)
	}
	s.loadOrScan(false)
	return s.Status(), nil
}

func (s *AppService) PickFiles() ([]string, error) {
	app := application.Get()
	return app.Dialog.OpenFile().
		SetTitle(i18n.Dialog(s.currentLocale(), "pickMedia")).
		CanChooseFiles(true).
		CanChooseDirectories(false).
		AllowsOtherFileTypes(true).
		AddFilter(i18n.Dialog(s.currentLocale(), "pickFilter"), "*.mp4;*.mov;*.mkv;*.webm;*.avi;*.m4v;*.mpg;*.mpeg;*.ts;*.mts;*.m2ts;*.wmv;*.flv;*.mp3;*.m4a;*.wav;*.flac;*.aac;*.ogg;*.opus;*.png;*.jpg;*.jpeg;*.webp;*.bmp;*.tif;*.tiff;*.gif;*.heic;*.avif;*.srt;*.ass;*.ssa;*.vtt").
		PromptForMultipleSelection()
}

func (s *AppService) PickFFmpeg() (string, error) {
	app := application.Get()
	return app.Dialog.OpenFile().
		SetTitle(i18n.Dialog(s.currentLocale(), "pickFFmpeg")).
		CanChooseFiles(false).
		CanChooseDirectories(true).
		PromptForSingleSelection()
}

func (s *AppService) Probe(paths []string) []ffrun.Media {
	s.mu.Lock()
	fp := s.tools.FFprobe
	s.mu.Unlock()
	out := make([]ffrun.Media, 0, len(paths))
	for _, p := range paths {
		if fp == "" {
			out = append(out, ffrun.Media{Path: p, Name: filepath.Base(p), Error: "还没有可用的 ffprobe"})
			continue
		}
		out = append(out, ffrun.Probe(context.Background(), fp, p))
	}
	return out
}

func (s *AppService) Preview(path string, seconds float64) (string, error) {
	s.mu.Lock()
	ff := s.tools.FFmpeg
	s.mu.Unlock()
	if ff == "" {
		return "", fmt.Errorf("还没有可用的 ffmpeg")
	}
	return ffrun.PreviewJPEG(context.Background(), ff, path, seconds, 960)
}

func (s *AppService) KeyframeBefore(path string, seconds float64) (float64, error) {
	s.mu.Lock()
	fp := s.tools.FFprobe
	s.mu.Unlock()
	return ffrun.KeyframeBefore(context.Background(), fp, path, seconds)
}

func (s *AppService) Plan(req job.Request) []PlanView {
	media := s.Probe(req.Inputs)
	s.mu.Lock()
	caps := s.caps
	ff := s.tools.FFmpeg
	s.mu.Unlock()
	exists := func(p string) bool { _, err := os.Stat(p); return err == nil }
	req = fillSubtitle(req, media)
	plans := job.BuildAll(req, media, caps, exists)
	views := make([]PlanView, 0, len(plans))
	for _, p := range plans {
		name := filepath.Base(p.Input)
		v := PlanView{Input: p.Input, Name: name, Output: p.Output, Warnings: p.Warnings, Blocks: p.Blocks, EstimateMB: p.EstimateMB, Note: p.Note, Duration: p.Duration}
		for _, step := range p.Steps {
			v.Commands = append(v.Commands, job.Redact(job.Display(ff, step.Args)))
		}
		v.Command = strings.Join(v.Commands, " && ")
		views = append(views, v)
	}
	return views
}

func (s *AppService) Enqueue(req job.Request) ([]store.JobRow, error) {
	s.mu.Lock()
	q := s.queue
	caps := s.caps
	s.mu.Unlock()
	if q == nil || caps == nil {
		return nil, fmt.Errorf("ffmpeg 还没准备好")
	}
	media := s.Probe(req.Inputs)
	exists := func(p string) bool { _, err := os.Stat(p); return err == nil }
	req = fillSubtitle(req, media)
	var rows []store.JobRow
	for _, p := range job.BuildAll(req, media, caps, exists) {
		name := filepath.Base(p.Input)
		if len(p.Blocks) > 0 {
			return rows, fmt.Errorf("%s：%s", name, p.Blocks[0])
		}
		if s.db != nil {
			raw, _ := json.Marshal(req)
			_ = s.db.TouchRecent(req.Task, s.taskTitle(req.Task), string(raw))
		}
		title := s.taskTitle(req.Task) + " · " + name
		row, err := q.Enqueue(req.Task, title, p)
		if err != nil {
			return rows, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func fillSubtitle(req job.Request, media []ffrun.Media) job.Request {
	if req.Task != "subtitle" || strings.TrimSpace(req.Subtitle.Path) != "" {
		return req
	}
	for _, m := range media {
		if m.HasSubtitle && !m.HasVideo {
			req.Subtitle.Path = m.Path
			break
		}
	}
	return req
}

func (s *AppService) taskTitle(task string) string {
	return i18n.TaskTitle(s.currentLocale(), task)
}

type ComponentBrief struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	Help string `json:"help"`
}

func (s *AppService) Components(kind, query string) []ComponentBrief {
	s.mu.Lock()
	caps := s.caps
	s.mu.Unlock()
	if caps == nil {
		return nil
	}
	var src []ffrun.Component
	switch kind {
	case "filter":
		src = caps.Filters
	case "muxer":
		src = caps.Muxers
	default:
		src = caps.Encoders
	}
	query = strings.ToLower(strings.TrimSpace(query))
	out := make([]ComponentBrief, 0, 40)
	for _, c := range src {
		if query != "" && !strings.Contains(strings.ToLower(c.Name), query) && !strings.Contains(strings.ToLower(c.Help), query) {
			continue
		}
		out = append(out, ComponentBrief{Name: c.Name, Kind: c.Kind, Help: c.Help})
		if len(out) >= 40 {
			break
		}
	}
	return out
}

func (s *AppService) ComponentOptions(kind, name string) []ffrun.Option {
	s.mu.Lock()
	caps := s.caps
	s.mu.Unlock()
	if caps == nil {
		return nil
	}
	var src []ffrun.Component
	switch kind {
	case "filter":
		src = caps.Filters
	default:
		src = caps.Encoders
	}
	for _, c := range src {
		if c.Name == name {
			return c.Options
		}
	}
	return nil
}

func (s *AppService) ParseImport(text string) (PlanView, error) {
	args, err := job.ParseCommand(text)
	if err != nil {
		return PlanView{}, err
	}
	p := job.ImportPlan(args)
	s.mu.Lock()
	ff := s.tools.FFmpeg
	s.mu.Unlock()
	v := PlanView{Input: p.Input, Name: filepath.Base(p.Input), Output: p.Output, Warnings: p.Warnings, Blocks: p.Blocks, Note: p.Note}
	for _, step := range p.Steps {
		v.Commands = append(v.Commands, job.Redact(job.Display(ff, step.Args)))
	}
	v.Command = strings.Join(v.Commands, " && ")
	return v, nil
}

func (s *AppService) EnqueueImport(text string) (store.JobRow, error) {
	args, err := job.ParseCommand(text)
	if err != nil {
		return store.JobRow{}, err
	}
	p := job.ImportPlan(args)
	if len(p.Blocks) > 0 {
		return store.JobRow{}, fmt.Errorf("%s", p.Blocks[0])
	}
	s.mu.Lock()
	q := s.queue
	s.mu.Unlock()
	if q == nil {
		return store.JobRow{}, fmt.Errorf("ffmpeg 还没准备好")
	}
	return q.Enqueue("import", s.taskTitle("import")+" · "+filepath.Base(p.Output), p)
}

func (s *AppService) Devices() []ffrun.Device {
	s.mu.Lock()
	ff := s.tools.FFmpeg
	s.mu.Unlock()
	if ff == "" {
		return nil
	}
	devs, _ := ffrun.ListDevices(context.Background(), ff)
	return devs
}

func (s *AppService) StartRecord(screen, mic string, fps int) error {
	s.mu.Lock()
	ff := s.tools.FFmpeg
	s.mu.Unlock()
	if ff == "" {
		return fmt.Errorf("还没有可用的 ffmpeg")
	}
	dir, err := recordDir()
	if err != nil {
		return err
	}
	_ = os.MkdirAll(dir, 0o755)
	stamp := time.Now().Format("20060102-150405")
	output := filepath.Join(dir, "录制-"+stamp+".mkv")
	partial := filepath.Join(dir, "录制-"+stamp+".partial.mkv")
	args, err := ffrun.RecordArgs(screen, mic, fps, partial)
	if err != nil {
		return err
	}
	logPath := filepath.Join(filepath.Dir(s.dbPath()), "logs", "record-"+stamp+".log")
	_ = os.MkdirAll(filepath.Dir(logPath), 0o755)
	return s.live.Start(ff, args, partial, output, logPath)
}

func (s *AppService) StopRecord() (string, error) {
	partial, err := s.live.Stop()
	if err != nil {
		return "", err
	}
	output := strings.Replace(partial, ".partial.mkv", ".mkv", 1)
	if err := os.Rename(partial, output); err != nil {
		return "", fmt.Errorf("无法保存录制文件")
	}
	s.mu.Lock()
	ff := s.tools.FFmpeg
	s.mu.Unlock()
	mp4 := strings.TrimSuffix(output, ".mkv") + ".mp4"
	cmd := exec.Command(ff, "-hide_banner", "-loglevel", "error", "-y", "-i", output, "-c", "copy", "-movflags", "+faststart", mp4)
	ffrun.Prepare(cmd)
	if err := cmd.Run(); err != nil {
		return output, nil
	}
	return mp4, nil
}

func (s *AppService) StartStream(input, url string) error {
	url = strings.TrimSpace(url)
	if input == "" || url == "" {
		return fmt.Errorf("请选择文件并填写推流地址")
	}
	s.mu.Lock()
	ff := s.tools.FFmpeg
	s.mu.Unlock()
	if ff == "" {
		return fmt.Errorf("还没有可用的 ffmpeg")
	}
	stamp := time.Now().Format("20060102-150405")
	logPath := filepath.Join(filepath.Dir(s.dbPath()), "logs", "stream-"+stamp+".log")
	_ = os.MkdirAll(filepath.Dir(logPath), 0o755)
	_ = secure.Save("stream", url)
	return s.live.Start(ff, ffrun.StreamArgs(input, url), "", "", logPath)
}

func (s *AppService) StopStream() error {
	_, err := s.live.Stop()
	return err
}

func (s *AppService) LiveRunning() bool {
	return s.live.Running()
}

func (s *AppService) Version() string { return "0.1.0" }

// repoURL 是对外公布的项目主页。Go 模块路径必须全小写，所以模块名是 github.com/imdake/travisher。
const repoURL = "https://github.com/imdake/Travisher"

// RepoURL 返回项目主页，供关于页显示。
func (s *AppService) RepoURL() string { return repoURL }

// OpenRepo 用系统浏览器打开项目主页。只打开固定地址，不接受界面传入的链接。
func (s *AppService) OpenRepo() error {
	switch runtime.GOOS {
	case "darwin":
		return runOpen("open", repoURL)
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", repoURL).Start()
	default:
		return runOpen("xdg-open", repoURL)
	}
}

func (s *AppService) CheckUpdate() string {
	switch s.currentLocale() {
	case i18n.ZhTW:
		return "目前版本 0.1.0。發行說明見 https://github.com/imdake/Travisher/releases 。檢查更新尚未自動連線。"
	case i18n.En:
		return "Current version 0.1.0. Release notes are at https://github.com/imdake/Travisher/releases. The app does not check online yet."
	case i18n.Ja:
		return "現在のバージョンは 0.1.0 です。リリース情報は https://github.com/imdake/Travisher/releases を確認してください。自動のオンライン確認はまだ行いません。"
	case i18n.Ko:
		return "현재 버전은 0.1.0입니다. 릴리스 정보는 https://github.com/imdake/Travisher/releases 에서 확인할 수 있습니다. 아직 온라인으로 자동 확인하지 않습니다."
	case i18n.Es:
		return "Versión actual 0.1.0. Las notas de la versión están en https://github.com/imdake/Travisher/releases. La app aún no comprueba en línea."
	case i18n.Fr:
		return "Version actuelle 0.1.0. Les notes de version sont sur https://github.com/imdake/Travisher/releases. L’application ne vérifie pas encore en ligne."
	case i18n.De:
		return "Aktuelle Version 0.1.0. Versionshinweise stehen unter https://github.com/imdake/Travisher/releases. Die App prüft noch nicht online."
	default:
		return "当前版本 0.1.0。发行说明见 https://github.com/imdake/Travisher/releases 。检查更新尚未自动联网。"
	}
}

func (s *AppService) ExportImport(text string) (string, error) {
	args, err := job.ParseCommand(text)
	if err != nil {
		return "", err
	}
	return job.ExportCommand(args), nil
}

func (s *AppService) BuildFilter(steps []job.FilterStep) string {
	return job.FilterChain(steps)
}

func recordDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Movies"), nil
	default:
		return filepath.Join(home, "Videos"), nil
	}
}

func (s *AppService) Presets() []store.Preset {
	if s.db == nil {
		return nil
	}
	rows, err := s.db.ListPresets()
	if err != nil {
		return nil
	}
	return rows
}

func (s *AppService) SavePreset(name string, req job.Request) (store.Preset, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return store.Preset{}, fmt.Errorf("请填写预设名称")
	}
	if s.db == nil {
		return store.Preset{}, fmt.Errorf("还不能保存预设")
	}
	raw, err := json.Marshal(req)
	if err != nil {
		return store.Preset{}, err
	}
	p := store.Preset{Name: name, Task: req.Task, Request: string(raw)}
	if err := s.db.SavePreset(&p); err != nil {
		return store.Preset{}, err
	}
	return p, nil
}

func (s *AppService) DeletePreset(id string) error {
	if s.db == nil {
		return fmt.Errorf("还不能删除预设")
	}
	return s.db.DeletePreset(id)
}

// Jobs 返回队列任务。已完成但输出文件不在时，标记 OutputMissing，方便界面直接提示。
func (s *AppService) Jobs() []store.JobRow {
	s.mu.Lock()
	q := s.queue
	s.mu.Unlock()
	if q == nil {
		return []store.JobRow{}
	}
	rows := q.List()
	for i := range rows {
		if rows[i].Status == "done" && rows[i].Output != "" {
			if _, err := os.Stat(rows[i].Output); err != nil {
				rows[i].OutputMissing = true
			}
		}
	}
	return rows
}

func (s *AppService) Cancel(id string) error {
	return s.withQueue(func(q *queue.Queue) error { return q.Cancel(id) })
}
func (s *AppService) Pause(id string) error {
	return s.withQueue(func(q *queue.Queue) error { return q.Pause(id) })
}
func (s *AppService) Resume(id string) error {
	return s.withQueue(func(q *queue.Queue) error { return q.Resume(id) })
}
func (s *AppService) Retry(id string) error {
	return s.withQueue(func(q *queue.Queue) error { return q.Retry(id) })
}
func (s *AppService) Remove(id string) error {
	return s.withQueue(func(q *queue.Queue) error { return q.Remove(id) })
}
func (s *AppService) ClearFinished() error {
	return s.withQueue(func(q *queue.Queue) error { return q.ClearFinished() })
}

func (s *AppService) withQueue(fn func(*queue.Queue) error) error {
	s.mu.Lock()
	q := s.queue
	s.mu.Unlock()
	if q == nil {
		return fmt.Errorf("队列还没准备好")
	}
	return fn(q)
}

// existingPath 确认路径非空且文件还在。界面据此提示“文件已不存在”。
func existingPath(path string) error {
	if path == "" {
		return fmt.Errorf("没有文件路径")
	}
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("文件已不存在")
	}
	return nil
}

// runOpen 等待系统打开命令结束。失败时优先返回命令输出，避免界面毫无反馈。
func runOpen(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg != "" {
			return fmt.Errorf("%s", msg)
		}
		return err
	}
	return nil
}

// Reveal 在文件管理器中显示输出文件。
func (s *AppService) Reveal(path string) error {
	if err := existingPath(path); err != nil {
		return err
	}
	switch runtime.GOOS {
	case "darwin":
		return runOpen("open", "-R", path)
	case "windows":
		// explorer 即使成功也常返回非零退出码，这里只负责拉起进程。
		return exec.Command("explorer", "/select,", path).Start()
	default:
		return runOpen("xdg-open", filepath.Dir(path))
	}
}

// ReadLog 读取任务日志。只允许读取应用日志目录中的文件，最多返回末尾 64KB。
func (s *AppService) ReadLog(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("没有日志")
	}
	logDir := filepath.Join(filepath.Dir(s.dbPath()), "logs")
	clean := filepath.Clean(path)
	rel, err := filepath.Rel(logDir, clean)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("日志路径无效")
	}
	b, err := os.ReadFile(clean)
	if err != nil {
		return "", fmt.Errorf("日志已不存在")
	}
	if len(b) > 64*1024 {
		b = b[len(b)-64*1024:]
	}
	return string(b), nil
}

func (s *AppService) cacheDir() string {
	return filepath.Join(filepath.Dir(s.dbPath()), "cache")
}

func (s *AppService) ToAdvanced(req job.Request) job.Request {
	views := s.Plan(req)
	if len(views) == 0 {
		req.Task = "advanced"
		return req
	}
	media := s.Probe(req.Inputs)
	s.mu.Lock()
	caps := s.caps
	s.mu.Unlock()
	exists := func(p string) bool { _, err := os.Stat(p); return err == nil }
	plans := job.BuildAll(req, media, caps, exists)
	if len(plans) == 0 || len(plans[0].Steps) == 0 {
		req.Task = "advanced"
		return req
	}
	req.Advanced = job.ParseAdvanced(plans[0].Steps[len(plans[0].Steps)-1].Args)
	req.Task = "advanced"
	req.Custom = true
	return req
}

func (s *AppService) JobOf(req job.Request) job.Job {
	media := s.Probe(req.Inputs)
	if len(media) == 0 {
		return job.Job{Origin: req.Task, Request: req}
	}
	s.mu.Lock()
	caps := s.caps
	s.mu.Unlock()
	exists := func(p string) bool { _, err := os.Stat(p); return err == nil }
	plans := job.BuildAll(req, media, caps, exists)
	if len(plans) == 0 {
		return job.Job{Origin: req.Task, Request: req}
	}
	return job.FromPlan(req, media[0], plans[0])
}

func (s *AppService) RequestFromCommand(text string) (job.Request, error) {
	return job.RequestFromCommand(text)
}

func (s *AppService) Favorites() []string {
	if s.db == nil {
		return nil
	}
	raw := s.db.GetSetting("favorites", "[]")
	var out []string
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

func (s *AppService) SaveFavorites(names []string) error {
	if s.db == nil {
		return fmt.Errorf("还不能保存收藏")
	}
	raw, err := json.Marshal(names)
	if err != nil {
		return err
	}
	return s.db.SetSetting("favorites", string(raw))
}

func (s *AppService) Recent() []store.Recent {
	if s.db == nil {
		return nil
	}
	rows, err := s.db.ListRecent()
	if err != nil {
		return nil
	}
	return rows
}

func (s *AppService) ClearHistory() error {
	if s.db == nil {
		return fmt.Errorf("还不能清空历史")
	}
	return s.db.ClearHistory()
}

func (s *AppService) Timeline(path string, duration float64) []string {
	s.mu.Lock()
	ff := s.tools.FFmpeg
	s.mu.Unlock()
	if ff == "" || path == "" {
		return nil
	}
	rows, _ := ffrun.Timeline(context.Background(), ff, path, s.cacheDir(), duration, 8)
	return rows
}

func (s *AppService) Waveform(path string) (string, error) {
	s.mu.Lock()
	ff := s.tools.FFmpeg
	s.mu.Unlock()
	if ff == "" {
		return "", fmt.Errorf("还没有可用的 ffmpeg")
	}
	return ffrun.Waveform(context.Background(), ff, path, s.cacheDir())
}

func (s *AppService) PreviewClip(path string, start float64) (string, error) {
	s.mu.Lock()
	ff := s.tools.FFmpeg
	s.mu.Unlock()
	if ff == "" {
		return "", fmt.Errorf("还没有可用的 ffmpeg")
	}
	return ffrun.PreviewClip(context.Background(), ff, path, s.cacheDir(), start, 4)
}

type TrialResult struct {
	Before     string  `json:"before"`
	After      string  `json:"after"`
	EstimateMB float64 `json:"estimateMB"`
	Note       string  `json:"note"`
}

func (s *AppService) Trial(req job.Request) (TrialResult, error) {
	if len(req.Inputs) == 0 {
		return TrialResult{}, fmt.Errorf("请先添加文件")
	}
	media := s.Probe(req.Inputs[:1])
	s.mu.Lock()
	caps := s.caps
	ff := s.tools.FFmpeg
	s.mu.Unlock()
	exists := func(p string) bool { _, err := os.Stat(p); return err == nil }
	plans := job.BuildAll(req, media, caps, exists)
	if len(plans) == 0 || len(plans[0].Blocks) > 0 {
		msg := "无法试处理"
		if len(plans) > 0 && len(plans[0].Blocks) > 0 {
			msg = plans[0].Blocks[0]
		}
		return TrialResult{}, fmt.Errorf("%s", msg)
	}
	before, _ := ffrun.PreviewJPEG(context.Background(), ff, media[0].Path, 1, 480)
	tmp := filepath.Join(s.cacheDir(), "trial.mp4")
	_ = os.MkdirAll(s.cacheDir(), 0o755)
	args := append([]string{}, plans[0].Steps[len(plans[0].Steps)-1].Args...)
	if len(args) > 0 {
		args[len(args)-1] = tmp
	}
	args = append([]string{"-t", "10"}, args...)
	cmd := exec.Command(ff, args...)
	ffrun.Prepare(cmd)
	if err := cmd.Run(); err != nil {
		return TrialResult{}, fmt.Errorf("%s", job.Explain(err.Error()))
	}
	after, _ := ffrun.PreviewJPEG(context.Background(), ff, tmp, 1, 480)
	info, _ := os.Stat(tmp)
	est := 0.0
	if info != nil && media[0].Duration > 0 {
		est = float64(info.Size()) / 10 * media[0].Duration / 1024 / 1024
	}
	return TrialResult{Before: before, After: after, EstimateMB: est, Note: "已用前 10 秒估算整片体积"}, nil
}

// OpenPath 用系统默认程序打开文件。文件不存在时返回明确错误。
func (s *AppService) OpenPath(path string) error {
	if err := existingPath(path); err != nil {
		return err
	}
	switch runtime.GOOS {
	case "darwin":
		return runOpen("open", path)
	case "windows":
		return exec.Command("cmd", "/c", "start", "", path).Start()
	default:
		return runOpen("xdg-open", path)
	}
}

func (s *AppService) AllowClose() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.allowClose
}

func (s *AppService) ConfirmClose(stop bool) {
	if stop {
		s.StopAll()
		s.mu.Lock()
		s.allowClose = true
		s.mu.Unlock()
		if app := application.Get(); app != nil {
			app.Quit()
		}
		return
	}
	app := application.Get()
	if app == nil {
		return
	}
	for _, w := range app.Window.GetAll() {
		w.Minimise()
	}
}

func (s *AppService) HasActiveJobs() bool {
	s.mu.Lock()
	q := s.queue
	s.mu.Unlock()
	if q == nil {
		return s.live.Running()
	}
	for _, row := range q.List() {
		if row.Status == "running" || row.Status == "paused" || row.Status == "waiting" {
			return true
		}
	}
	return s.live.Running()
}

func (s *AppService) StopAll() {
	s.mu.Lock()
	q := s.queue
	s.mu.Unlock()
	if q != nil {
		for _, row := range q.List() {
			if row.Status == "running" || row.Status == "paused" || row.Status == "waiting" {
				_ = q.Cancel(row.ID)
			}
		}
	}
	if s.live.Running() {
		_, _ = s.live.Stop()
	}
}

func (s *AppService) SaveStreamKey(url string) error {
	return secure.Save("stream", url)
}

func (s *AppService) LoadStreamKey() string {
	return secure.Load("stream")
}

func (s *AppService) Explain(raw string) string {
	return job.Explain(raw)
}
