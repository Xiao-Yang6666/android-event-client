package desktop

import (
	"fmt"
	"log"
	"os/exec"
	"runtime"
	"time"
)

// OpenBrowser 在默认浏览器中打开URL
func OpenBrowser(url string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		// 尝试多个可能的浏览器
		browsers := []string{"xdg-open", "google-chrome", "firefox", "chromium"}
		for _, browser := range browsers {
			if _, err := exec.LookPath(browser); err == nil {
				cmd = exec.Command(browser, url)
				break
			}
		}
		if cmd == nil {
			return fmt.Errorf("未找到可用的浏览器")
		}
	default:
		return fmt.Errorf("不支持的操作系统: %s", runtime.GOOS)
	}

	return cmd.Start()
}

// OpenBrowserAfterDelay 延迟后打开浏览器
func OpenBrowserAfterDelay(url string, delay time.Duration) {
	go func() {
		time.Sleep(delay)
		log.Printf("正在打开浏览器: %s", url)
		if err := OpenBrowser(url); err != nil {
			log.Printf("打开浏览器失败: %v", err)
			log.Printf("请手动访问: %s", url)
		}
	}()
}

