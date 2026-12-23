package queue

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/imdake/travisher/internal/ffrun"
	"github.com/imdake/travisher/internal/job"
	"github.com/imdake/travisher/internal/store"
)

type Listener func(store.JobRow)

type Queue struct {
	mu       sync.Mutex
	db       *store.Store
	ffmpeg   string
	logDir   string
	limit    int
	jobs     map[string]*runtimeJob
	order    []string
	listener Listener
	wake     chan struct{}
}

type runtimeJob struct {
	row     store.JobRow
	plan    job.Plan
	cancel  context.CancelFunc
	proc    *os.Process
	paused  bool
	stopped bool
}

func New(db *store.Store, ffmpeg, logDir string, limit int, listener Listener) *Queue {
	if limit < 1 {
		limit = 1
	}
	q := &Queue{db: db, ffmpeg: ffmpeg, logDir: logDir, limit: limit, jobs: map[string]*runtimeJob{}, listener: listener, wake: make(chan struct{}, 1)}
	_ = os.MkdirAll(logDir, 0o755)
	if rows, err := db.ListJobs(); err == nil {
		for i := len(rows) - 1; i >= 0; i-- {
			row := rows[i]
			var plan job.Plan
			_ = json.Unmarshal([]byte(row.PlanJSON), &plan)
			q.jobs[row.ID] = &runtimeJob{row: row, plan: plan}
			q.order = append(q.order, row.ID)
		}
	}
	go q.loop()
	return q
}

func (q *Queue) SetTools(ffmpeg string) {
	q.mu.Lock()
	q.ffmpeg = ffmpeg
	q.mu.Unlock()
}

func (q *Queue) SetLimit(n int) {
	if n < 1 {
		n = 1
	}
	q.mu.Lock()
	q.limit = n
	q.mu.Unlock()
	q.kick()
}

func (q *Queue) kick() {
	select {
	case q.wake <- struct{}{}:
	default:
	}
}

func newID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func stampJob(row *store.JobRow) {
	now := time.Now().Unix()
	if row.CreatedAt == 0 {
		row.CreatedAt = now
	}
	row.UpdatedAt = now
}

func (q *Queue) Enqueue(task, title string, plan job.Plan) (store.JobRow, error) {
	raw, err := json.Marshal(plan)
	if err != nil {
		return store.JobRow{}, err
	}
	row := store.JobRow{
		ID: newID(), Task: task, Title: title, Input: plan.Input, Output: plan.Output,
		Status: "waiting", PlanJSON: string(raw), LogPath: filepath.Join(q.logDir, newID()+".log"),
	}
	stampJob(&row)
	if err := q.db.UpsertJob(row); err != nil {
		return store.JobRow{}, err
	}
	q.mu.Lock()
	q.jobs[row.ID] = &runtimeJob{row: row, plan: plan}
	q.order = append(q.order, row.ID)
	q.mu.Unlock()
	q.emit(row)
	q.kick()
	return row, nil
}

func (q *Queue) List() []store.JobRow {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := make([]store.JobRow, 0, len(q.order))
	for i := len(q.order) - 1; i >= 0; i-- {
		if j, ok := q.jobs[q.order[i]]; ok {
			out = append(out, j.row)
		}
	}
	return out
}

func (q *Queue) emit(row store.JobRow) {
	if q.listener != nil {
		q.listener(row)
	}
}

func (q *Queue) update(id string, fn func(*runtimeJob)) {
	q.mu.Lock()
	j, ok := q.jobs[id]
	if !ok {
		q.mu.Unlock()
		return
	}
	fn(j)
	stampJob(&j.row)
	row := j.row
	q.mu.Unlock()
	_ = q.db.UpsertJob(row)
	q.emit(row)
}

func (q *Queue) loop() {
	for range q.wake {
		for {
			id := q.next()
			if id == "" {
				break
			}
			go q.run(id)
		}
	}
}

func (q *Queue) next() string {
	q.mu.Lock()
	defer q.mu.Unlock()
	running := 0
	for _, j := range q.jobs {
		if j.row.Status == "running" || j.row.Status == "paused" {
			running++
		}
	}
	if running >= q.limit {
		return ""
	}
	for _, id := range q.order {
		j := q.jobs[id]
		if j != nil && j.row.Status == "waiting" {
			j.row.Status = "running"
			return id
		}
	}
	return ""
}

func (q *Queue) run(id string) {
	q.mu.Lock()
	j := q.jobs[id]
	ffmpeg := q.ffmpeg
	q.mu.Unlock()
	if j == nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	q.mu.Lock()
	j.cancel = cancel
	stampJob(&j.row)
	row := j.row
	plan := j.plan
	q.mu.Unlock()
	_ = q.db.UpsertJob(row)
	q.emit(row)

	logf, _ := os.Create(row.LogPath)
	if logf != nil {
		defer logf.Close()
	}
	err := q.preparePlan(plan)
	if err == nil {
		err = q.execPlan(ctx, id, ffmpeg, plan, logf)
	}
	cancel()

	q.mu.Lock()
	j = q.jobs[id]
	stopped := j != nil && j.stopped
	q.mu.Unlock()

	if stopped {
		cleanup(plan)
		q.update(id, func(j *runtimeJob) {
			j.row.Status = "canceled"
			j.row.Speed = ""
			j.proc = nil
		})
		q.kick()
		return
	}
	if err != nil {
		cleanup(plan)
		q.update(id, func(j *runtimeJob) {
			j.row.Status = "failed"
			j.row.Error = job.Explain(err.Error())
			j.row.Speed = ""
			j.proc = nil
		})
		q.kick()
		return
	}
	if err := os.Rename(plan.Partial, plan.Output); err != nil {
		cleanup(plan)
		q.update(id, func(j *runtimeJob) {
			j.row.Status = "failed"
			j.row.Error = "无法保存输出文件"
			j.proc = nil
		})
		q.kick()
		return
	}
	for _, side := range plan.Sidecars {
		_ = os.Remove(side.Path)
	}
	for _, temp := range plan.Temps {
		_ = os.Remove(temp)
	}
	removePassLogs(plan)
	q.update(id, func(j *runtimeJob) {
		j.row.Status = "done"
		j.row.Progress = 1
		j.row.Speed = ""
		j.row.Error = ""
		j.proc = nil
	})
	q.kick()
}

func (q *Queue) preparePlan(plan job.Plan) error {
	for _, side := range plan.Sidecars {
		if err := os.WriteFile(side.Path, []byte(side.Body), 0o644); err != nil {
			return fmt.Errorf("无法写出辅助文件")
		}
	}
	return nil
}

func cleanup(plan job.Plan) {
	_ = os.Remove(plan.Partial)
	for _, side := range plan.Sidecars {
		_ = os.Remove(side.Path)
	}
	for _, temp := range plan.Temps {
		_ = os.Remove(temp)
	}
	removePassLogs(plan)
}

func removePassLogs(plan job.Plan) {
	_ = os.Remove(plan.Partial + ".log")
	_ = os.Remove(plan.Partial + ".log.mbtree")
	matches, _ := filepath.Glob(plan.Partial + ".log*")
	for _, m := range matches {
		_ = os.Remove(m)
	}
}

func (q *Queue) execPlan(ctx context.Context, id, ffmpeg string, plan job.Plan, logf *os.File) error {
	n := len(plan.Steps)
	if n == 0 {
		return fmt.Errorf("没有可执行的命令")
	}
	measured := map[string]string{}
	for i, step := range plan.Steps {
		args := applyMeasured(step.Args, measured)
		stderr, err := q.execStep(ctx, id, ffmpeg, args, plan.Duration, i, n, logf)
		if err != nil {
			return err
		}
		if step.Capture == "loudnorm" {
			measured = parseLoudnorm(stderr)
			if len(measured) == 0 {
				return fmt.Errorf("响度测量失败")
			}
		}
	}
	if _, err := os.Stat(plan.Partial); err != nil {
		return fmt.Errorf("没有生成输出文件")
	}
	return nil
}

func (q *Queue) execStep(ctx context.Context, id, ffmpeg string, args []string, duration float64, index, total int, logf *os.File) (string, error) {
	cmd := exec.Command(ffmpeg, args...)
	ffrunPrepare(cmd)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return "", err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", err
	}
	if logf != nil {
		fmt.Fprintf(logf, "$ %s\n", job.Redact(job.Display(ffmpeg, args)))
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	q.mu.Lock()
	if j := q.jobs[id]; j != nil {
		j.proc = cmd.Process
	}
	q.mu.Unlock()

	errCh := make(chan string, 1)
	go func() {
		b, _ := io.ReadAll(stderr)
		if logf != nil && len(b) > 0 {
			_, _ = logf.Write(b)
		}
		errCh <- string(b)
	}()

	done := make(chan struct{})
	go func() {
		scanProgress(stdout, func(frac float64, speed string) {
			overall := (float64(index) + frac) / float64(total)
			q.update(id, func(j *runtimeJob) {
				if j.row.Status == "running" {
					j.row.Progress = overall
					j.row.Speed = speed
				}
			})
		}, duration)
		close(done)
	}()

	wait := make(chan error, 1)
	go func() { wait <- cmd.Wait() }()

	select {
	case <-ctx.Done():
		_, _ = io.WriteString(stdin, "q\n")
		_ = stdin.Close()
		select {
		case <-wait:
		case <-time.After(4 * time.Second):
			_ = ffrunKill(cmd.Process)
			<-wait
		}
		<-done
		return "", context.Canceled
	case err := <-wait:
		_ = stdin.Close()
		<-done
		msg := <-errCh
		if err != nil {
			if line := lastUseful(msg); line != "" {
				return msg, fmt.Errorf("%s", job.Explain(line+"\n"+msg))
			}
			return msg, fmt.Errorf("ffmpeg 退出失败")
		}
		return msg, nil
	}
}

func applyMeasured(args []string, measured map[string]string) []string {
	if len(measured) == 0 {
		return args
	}
	out := make([]string, len(args))
	for i, a := range args {
		for k, v := range measured {
			a = strings.ReplaceAll(a, "__"+k+"__", v)
		}
		out[i] = a
	}
	return out
}

func parseLoudnorm(stderr string) map[string]string {
	start := strings.LastIndex(stderr, "{")
	end := strings.LastIndex(stderr, "}")
	if start < 0 || end <= start {
		return nil
	}
	var raw map[string]string
	if err := json.Unmarshal([]byte(stderr[start:end+1]), &raw); err != nil {
		return nil
	}
	return raw
}

func scanProgress(r io.Reader, fn func(float64, string), duration float64) {
	sc := bufio.NewScanner(r)
	var outUS int64
	speed := ""
	for sc.Scan() {
		line := sc.Text()
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch key {
		case "out_time_us":
			outUS, _ = strconv.ParseInt(strings.TrimSpace(val), 10, 64)
		case "speed":
			speed = strings.TrimSpace(val)
		case "progress":
			frac := 0.0
			if duration > 0 {
				frac = float64(outUS) / 1e6 / duration
				if frac > 0.99 {
					frac = 0.99
				}
				if frac < 0 {
					frac = 0
				}
			}
			fn(frac, speed)
		}
	}
}

func lastUseful(msg string) string {
	lines := strings.Split(strings.TrimSpace(msg), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line != "" {
			return line
		}
	}
	return ""
}

func (q *Queue) Cancel(id string) error {
	q.mu.Lock()
	j := q.jobs[id]
	if j == nil {
		q.mu.Unlock()
		return fmt.Errorf("任务不存在")
	}
	switch j.row.Status {
	case "waiting":
		j.row.Status = "canceled"
		stampJob(&j.row)
		row := j.row
		q.mu.Unlock()
		_ = q.db.UpsertJob(row)
		q.emit(row)
		return nil
	case "running", "paused":
		j.stopped = true
		if j.paused && j.proc != nil {
			_ = ffrunResume(j.proc)
			j.paused = false
		}
		cancel := j.cancel
		q.mu.Unlock()
		if cancel != nil {
			cancel()
		}
		return nil
	default:
		q.mu.Unlock()
		return fmt.Errorf("这个任务已经结束")
	}
}

func (q *Queue) Pause(id string) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	j := q.jobs[id]
	if j == nil || j.row.Status != "running" || j.proc == nil {
		return fmt.Errorf("只能暂停正在运行的任务")
	}
	if err := ffrunPause(j.proc); err != nil {
		return err
	}
	j.paused = true
	j.row.Status = "paused"
	stampJob(&j.row)
	row := j.row
	go func() {
		_ = q.db.UpsertJob(row)
		q.emit(row)
	}()
	return nil
}

func (q *Queue) Resume(id string) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	j := q.jobs[id]
	if j == nil || j.row.Status != "paused" || j.proc == nil {
		return fmt.Errorf("只能继续已暂停的任务")
	}
	if err := ffrunResume(j.proc); err != nil {
		return err
	}
	j.paused = false
	j.row.Status = "running"
	stampJob(&j.row)
	row := j.row
	go func() {
		_ = q.db.UpsertJob(row)
		q.emit(row)
	}()
	return nil
}

func (q *Queue) Retry(id string) error {
	q.mu.Lock()
	j := q.jobs[id]
	if j == nil {
		q.mu.Unlock()
		return fmt.Errorf("任务不存在")
	}
	switch j.row.Status {
	case "failed", "canceled", "interrupted":
	default:
		q.mu.Unlock()
		return fmt.Errorf("只能重试失败、取消或中断的任务")
	}
	j.row.Status = "waiting"
	j.row.Progress = 0
	j.row.Error = ""
	j.row.Speed = ""
	j.row.CreatedAt = 0
	j.stopped = false
	stampJob(&j.row)
	row := j.row
	q.mu.Unlock()
	_ = q.db.UpsertJob(row)
	q.emit(row)
	q.kick()
	return nil
}

func (q *Queue) Remove(id string) error {
	q.mu.Lock()
	j := q.jobs[id]
	if j == nil {
		q.mu.Unlock()
		return nil
	}
	if j.row.Status == "running" || j.row.Status == "paused" || j.row.Status == "waiting" {
		q.mu.Unlock()
		return fmt.Errorf("请先取消任务")
	}
	delete(q.jobs, id)
	for i, x := range q.order {
		if x == id {
			q.order = append(q.order[:i], q.order[i+1:]...)
			break
		}
	}
	q.mu.Unlock()
	return q.db.DeleteJob(id)
}

func (q *Queue) ClearFinished() error {
	q.mu.Lock()
	var keep []string
	for _, id := range q.order {
		j := q.jobs[id]
		if j == nil {
			continue
		}
		switch j.row.Status {
		case "done", "failed", "canceled", "interrupted":
			delete(q.jobs, id)
		default:
			keep = append(keep, id)
		}
	}
	q.order = keep
	q.mu.Unlock()
	return q.db.ClearFinished()
}

func (q *Queue) Active() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	n := 0
	for _, j := range q.jobs {
		if j.row.Status == "running" || j.row.Status == "waiting" || j.row.Status == "paused" {
			n++
		}
	}
	return n
}

// 下面三个函数转到 ffrun，避免 queue 直接依赖平台文件。
func ffrunPrepare(cmd *exec.Cmd)      { ffrun.Prepare(cmd) }
func ffrunKill(p *os.Process) error   { return ffrun.ForceKill(p) }
func ffrunPause(p *os.Process) error  { return ffrun.Pause(p) }
func ffrunResume(p *os.Process) error { return ffrun.Resume(p) }
