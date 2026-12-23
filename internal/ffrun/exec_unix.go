//go:build !windows

package ffrun

import (
	"os"
	"os/exec"
	"syscall"
)

func hideWindow(cmd *exec.Cmd) {}

// Prepare 设置进程组，便于取消时一并结束。
func Prepare(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func Pause(p *os.Process) error  { return p.Signal(syscall.SIGSTOP) }
func Resume(p *os.Process) error { return p.Signal(syscall.SIGCONT) }

func ForceKill(p *os.Process) error {
	if p == nil {
		return nil
	}
	// 结束整个进程组，避免留下子进程。
	_ = syscall.Kill(-p.Pid, syscall.SIGKILL)
	return p.Kill()
}
