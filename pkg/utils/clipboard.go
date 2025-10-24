package utils

import (
	"fmt"
	"runtime"

	"github.com/atotto/clipboard"
)

// ClipboardUtil 剪贴板工具类
type ClipboardUtil struct {
	// 是否支持剪贴板操作
	supported bool
}

// NewClipboardUtil 创建新的剪贴板工具实例
func NewClipboardUtil() *ClipboardUtil {
	// 检查当前系统是否支持剪贴板操作
	supported := runtime.GOOS == "windows" || runtime.GOOS == "darwin" || 
		(runtime.GOOS == "linux" && clipboard.Unsupported == false)

	return &ClipboardUtil{
		supported: supported,
	}
}

// IsSupported 检查当前系统是否支持剪贴板操作
func (c *ClipboardUtil) IsSupported() bool {
	return c.supported
}

// CopyToClipboard 复制文本到剪贴板
func (c *ClipboardUtil) CopyToClipboard(text string) error {
	if !c.supported {
		return fmt.Errorf("当前系统不支持剪贴板操作: %s", runtime.GOOS)
	}

	return clipboard.WriteAll(text)
}

// ReadFromClipboard 从剪贴板读取文本
func (c *ClipboardUtil) ReadFromClipboard() (string, error) {
	if !c.supported {
		return "", fmt.Errorf("当前系统不支持剪贴板操作: %s", runtime.GOOS)
	}

	return clipboard.ReadAll()
}

// GetSystemInfo 获取当前系统信息
func (c *ClipboardUtil) GetSystemInfo() string {
	return fmt.Sprintf("操作系统: %s, 架构: %s, 剪贴板支持: %v", 
		runtime.GOOS, runtime.GOARCH, c.supported)
}
