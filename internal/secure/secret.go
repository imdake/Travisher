package secure

import (
	"os/exec"
	"runtime"
	"strings"
)

const service = "Travisher"
const legacyService = "Reelkit"

// Save 把推流密钥写入系统钥匙串。失败时返回错误，调用方仍可继续推流。
func Save(account, secret string) error {
	account = strings.TrimSpace(account)
	if account == "" || secret == "" {
		return nil
	}
	switch runtime.GOOS {
	case "darwin":
		_ = exec.Command("security", "delete-generic-password", "-s", service, "-a", account).Run()
		return exec.Command("security", "add-generic-password", "-s", service, "-a", account, "-w", secret).Run()
	default:
		return nil
	}
}

// Load 读取已保存的推流密钥。
func Load(account string) string {
	if runtime.GOOS != "darwin" {
		return ""
	}
	if v := loadService(service, account); v != "" {
		return v
	}
	return loadService(legacyService, account)
}

func loadService(name, account string) string {
	out, err := exec.Command("security", "find-generic-password", "-s", name, "-a", account, "-w").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
