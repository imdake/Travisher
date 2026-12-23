package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

type Preset struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Task    string `json:"task"`
	Request string `json:"request"`
	Builtin bool   `json:"builtin"`
}

// JobRow 是队列里的一条任务记录。OutputMissing 只在列出时计算，不写入数据库。
type JobRow struct {
	ID            string  `json:"id"`
	Task          string  `json:"task"`
	Title         string  `json:"title"`
	Input         string  `json:"input"`
	Output        string  `json:"output"`
	Status        string  `json:"status"`
	Progress      float64 `json:"progress"`
	Speed         string  `json:"speed"`
	Error         string  `json:"error"`
	LogPath       string  `json:"logPath"`
	PlanJSON      string  `json:"-"`
	CreatedAt     int64   `json:"createdAt"`
	UpdatedAt     int64   `json:"updatedAt"`
	OutputMissing bool    `json:"outputMissing"`
}

const schemaVersion = 2

func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	dbPath := filepath.Join(dir, "travisher.db")
	if _, err := os.Stat(dbPath); err == nil {
		_ = backupDB(dbPath)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS settings (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS capabilities (
  fingerprint TEXT PRIMARY KEY,
  json TEXT NOT NULL,
  scanned_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS jobs (
  id TEXT PRIMARY KEY,
  task TEXT NOT NULL,
  title TEXT NOT NULL,
  input TEXT NOT NULL,
  output TEXT NOT NULL,
  status TEXT NOT NULL,
  progress REAL NOT NULL,
  speed TEXT NOT NULL,
  error TEXT NOT NULL,
  log_path TEXT NOT NULL,
  plan_json TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS presets (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  task TEXT NOT NULL,
  request TEXT NOT NULL,
  builtin INTEGER NOT NULL,
  created_at INTEGER NOT NULL
);
`)
	if err != nil {
		return err
	}
	if err := s.seedPresets(); err != nil {
		return err
	}
	if _, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS recent (
  id TEXT PRIMARY KEY,
  task TEXT NOT NULL,
  title TEXT NOT NULL,
  request TEXT NOT NULL,
  used_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS meta (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);
`); err != nil {
		return err
	}
	_ = s.SetSetting("schemaVersion", "2")
	_, _ = s.db.Exec(`INSERT INTO meta(key,value) VALUES('schemaVersion','2') ON CONFLICT(key) DO UPDATE SET value=excluded.value`)
	_, _ = s.db.Exec(`DELETE FROM jobs WHERE created_at < ?`, time.Now().Add(-90*24*time.Hour).Unix())
	// 上次异常退出时仍在运行的任务，改为已中断，不自动重跑。
	_, err = s.db.Exec(`UPDATE jobs SET status='interrupted', error='上次运行被中断', updated_at=? WHERE status IN ('running','paused')`, time.Now().Unix())
	return err
}

func backupDB(path string) error {
	in, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return os.WriteFile(path+".bak", in, 0o644)
}

func (s *Store) GetSetting(key, fallback string) string {
	var v string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key=?`, key).Scan(&v)
	if err != nil {
		return fallback
	}
	return v
}

func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO settings(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

func (s *Store) SaveCapabilities(fp string, raw []byte) error {
	_, err := s.db.Exec(`INSERT INTO capabilities(fingerprint,json,scanned_at) VALUES(?,?,?)
ON CONFLICT(fingerprint) DO UPDATE SET json=excluded.json, scanned_at=excluded.scanned_at`, fp, string(raw), time.Now().Unix())
	return err
}

func (s *Store) LoadCapabilities(fp string) ([]byte, bool) {
	var raw string
	err := s.db.QueryRow(`SELECT json FROM capabilities WHERE fingerprint=?`, fp).Scan(&raw)
	if err != nil {
		return nil, false
	}
	return []byte(raw), true
}

func (s *Store) UpsertJob(j JobRow) error {
	now := time.Now().Unix()
	if j.CreatedAt == 0 {
		j.CreatedAt = now
	}
	j.UpdatedAt = now
	_, err := s.db.Exec(`INSERT INTO jobs(id,task,title,input,output,status,progress,speed,error,log_path,plan_json,created_at,updated_at)
VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)
ON CONFLICT(id) DO UPDATE SET status=excluded.status, progress=excluded.progress, speed=excluded.speed,
 error=excluded.error, output=excluded.output, log_path=excluded.log_path, plan_json=excluded.plan_json, updated_at=excluded.updated_at`,
		j.ID, j.Task, j.Title, j.Input, j.Output, j.Status, j.Progress, j.Speed, j.Error, j.LogPath, j.PlanJSON, j.CreatedAt, j.UpdatedAt)
	return err
}

func (s *Store) ListJobs() ([]JobRow, error) {
	rows, err := s.db.Query(`SELECT id,task,title,input,output,status,progress,speed,error,log_path,plan_json,created_at,updated_at FROM jobs ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []JobRow
	for rows.Next() {
		var j JobRow
		if err := rows.Scan(&j.ID, &j.Task, &j.Title, &j.Input, &j.Output, &j.Status, &j.Progress, &j.Speed, &j.Error, &j.LogPath, &j.PlanJSON, &j.CreatedAt, &j.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

func (s *Store) DeleteJob(id string) error {
	_, err := s.db.Exec(`DELETE FROM jobs WHERE id=?`, id)
	return err
}

func (s *Store) ClearFinished() error {
	_, err := s.db.Exec(`DELETE FROM jobs WHERE status IN ('done','failed','canceled','interrupted')`)
	return err
}

func (s *Store) Job(id string) (JobRow, error) {
	var j JobRow
	err := s.db.QueryRow(`SELECT id,task,title,input,output,status,progress,speed,error,log_path,plan_json,created_at,updated_at FROM jobs WHERE id=?`, id).
		Scan(&j.ID, &j.Task, &j.Title, &j.Input, &j.Output, &j.Status, &j.Progress, &j.Speed, &j.Error, &j.LogPath, &j.PlanJSON, &j.CreatedAt, &j.UpdatedAt)
	return j, err
}

func (s *Store) seedPresets() error {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM presets WHERE builtin=1`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	builtins := []Preset{
		{ID: "builtin-transcode", Name: "转成 MP4", Task: "transcode", Builtin: true, Request: `{"task":"transcode","transcode":{"format":"mp4","video":"h264","crf":20,"resolution":"source","hardware":false,"audio":"aac"}}`},
		{ID: "builtin-compress", Name: "压缩到较小体积", Task: "compress", Builtin: true, Request: `{"task":"compress","compress":{"mode":"quality","targetMB":50,"crf":28,"bitrateK":2500,"video":"h264","speed":"medium","resolution":"720"}}`},
		{ID: "builtin-audio", Name: "提取 AAC 音频", Task: "audio", Builtin: true, Request: `{"task":"audio","audio":{"mode":"extract","format":"m4a"}}`},
	}
	now := time.Now().Unix()
	for _, p := range builtins {
		if _, err := s.db.Exec(`INSERT INTO presets(id,name,task,request,builtin,created_at) VALUES(?,?,?,?,1,?)`, p.ID, p.Name, p.Task, p.Request, now); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) ListPresets() ([]Preset, error) {
	rows, err := s.db.Query(`SELECT id,name,task,request,builtin FROM presets ORDER BY builtin DESC, created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Preset
	for rows.Next() {
		var p Preset
		var builtin int
		if err := rows.Scan(&p.ID, &p.Name, &p.Task, &p.Request, &builtin); err != nil {
			return nil, err
		}
		p.Builtin = builtin == 1
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) SavePreset(p *Preset) error {
	if p.ID == "" {
		p.ID = fmt.Sprintf("user-%d", time.Now().UnixNano())
	}
	_, err := s.db.Exec(`INSERT INTO presets(id,name,task,request,builtin,created_at) VALUES(?,?,?,?,0,?)
ON CONFLICT(id) DO UPDATE SET name=excluded.name, task=excluded.task, request=excluded.request`, p.ID, p.Name, p.Task, p.Request, time.Now().Unix())
	return err
}

func (s *Store) DeletePreset(id string) error {
	_, err := s.db.Exec(`DELETE FROM presets WHERE id=? AND builtin=0`, id)
	return err
}

type Recent struct {
	ID      string `json:"id"`
	Task    string `json:"task"`
	Title   string `json:"title"`
	Request string `json:"request"`
	UsedAt  int64  `json:"usedAt"`
}

func (s *Store) TouchRecent(task, title, request string) error {
	id := task
	_, err := s.db.Exec(`INSERT INTO recent(id,task,title,request,used_at) VALUES(?,?,?,?,?)
ON CONFLICT(id) DO UPDATE SET title=excluded.title, request=excluded.request, used_at=excluded.used_at`,
		id, task, title, request, time.Now().Unix())
	return err
}

func (s *Store) ListRecent() ([]Recent, error) {
	rows, err := s.db.Query(`SELECT id,task,title,request,used_at FROM recent ORDER BY used_at DESC LIMIT 12`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Recent
	for rows.Next() {
		var r Recent
		if err := rows.Scan(&r.ID, &r.Task, &r.Title, &r.Request, &r.UsedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) ClearHistory() error {
	if _, err := s.db.Exec(`DELETE FROM jobs`); err != nil {
		return err
	}
	_, err := s.db.Exec(`DELETE FROM recent`)
	return err
}

func DecodePlan[T any](raw string, dst *T) error {
	if raw == "" {
		return fmt.Errorf("任务数据为空")
	}
	return json.Unmarshal([]byte(raw), dst)
}
