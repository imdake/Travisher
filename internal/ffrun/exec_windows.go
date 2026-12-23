//go:build windows

package ffrun

import (
	"os"
	"os/exec"
	"syscall"
	"unsafe"
)

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

// Prepare 在 Windows 上隐藏控制台窗口。
func Prepare(cmd *exec.Cmd) { hideWindow(cmd) }

func Pause(p *os.Process) error  { return ntProcess(p, "NtSuspendProcess") }
func Resume(p *os.Process) error { return ntProcess(p, "NtResumeProcess") }

func ntProcess(p *os.Process, name string) error {
	if p == nil {
		return syscall.EINVAL
	}
	ntdll := syscall.NewLazyDLL("ntdll.dll")
	proc := ntdll.NewProc(name)
	handle, err := syscall.OpenProcess(0x0800, false, uint32(p.Pid))
	if err != nil {
		return err
	}
	defer syscall.CloseHandle(handle)
	r, _, e := proc.Call(uintptr(handle))
	if r != 0 {
		if e != nil {
			return e
		}
		return syscall.EINVAL
	}
	_ = unsafe.Sizeof(handle)
	return nil
}

func ForceKill(p *os.Process) error {
	if p == nil {
		return nil
	}
	return p.Kill()
}
