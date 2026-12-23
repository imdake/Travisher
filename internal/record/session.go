package record

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/imdake/travisher/internal/ffrun"
)

// Session 是一次不进普通队列的录制或推流。
type Session struct {
	mu      sync.Mutex
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	partial string
	output  string
	logPath string
	running bool
}

func (s *Session) Running() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

func (s *Session) Start(ffmpeg string, args []string, partial, output, logPath string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return fmt.Errorf("已经在录制或推流")
	}
	logf, err := os.Create(logPath)
	if err != nil {
		return err
	}
	cmd := exec.Command(ffmpeg, args...)
	ffrun.Prepare(cmd)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		logf.Close()
		return err
	}
	cmd.Stdout = logf
	cmd.Stderr = logf
	if err := cmd.Start(); err != nil {
		logf.Close()
		return err
	}
	s.cmd = cmd
	s.stdin = stdin
	s.partial = partial
	s.output = output
	s.logPath = logPath
	s.running = true
	go func() {
		_ = cmd.Wait()
		_ = logf.Close()
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
	}()
	return nil
}

// Stop 先发送 q，让 ffmpeg 写完文件头。
func (s *Session) Stop() (string, error) {
	s.mu.Lock()
	cmd := s.cmd
	stdin := s.stdin
	partial := s.partial
	output := s.output
	running := s.running
	s.mu.Unlock()
	if cmd == nil || !running {
		return "", fmt.Errorf("当前没有正在进行的录制或推流")
	}
	if stdin != nil {
		_, _ = io.WriteString(stdin, "q\n")
		_ = stdin.Close()
	}
	done := make(chan struct{})
	go func() {
		for s.Running() {
			time.Sleep(100 * time.Millisecond)
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		_ = ffrun.ForceKill(cmd.Process)
		<-done
	}
	if partial != "" && output != "" && partial != output {
		if _, err := os.Stat(partial); err != nil {
			return "", fmt.Errorf("没有生成录制文件")
		}
	}
	return partial, nil
}
