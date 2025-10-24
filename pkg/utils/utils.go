package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// GenerateID 生成随机ID
func GenerateID() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		// 如果随机数生成失败，使用时间戳作为备选
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(bytes)
}

// FormatTimestamp 格式化时间戳
func FormatTimestamp(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

// FormatTimestampWithMillis 格式化时间戳（包含毫秒）
func FormatTimestampWithMillis(t time.Time) string {
	return t.Format("2006-01-02 15:04:05.000")
}

// SanitizeFileName 清理文件名，移除不允许的字符
func SanitizeFileName(name string) string {
	// 替换不允许在文件名中使用的字符
	invalidChars := []rune{'/', '\\', ':', '*', '?', '"', '<', '>', '|'}
	result := []rune(name)
	
	for i, c := range result {
		for _, invalid := range invalidChars {
			if c == invalid {
				result[i] = '_'
				break
			}
		}
	}
	
	return string(result)
}

// EnsureDir 确保目录存在，如果不存在则创建
func EnsureDir(dir string) error {
	return os.MkdirAll(dir, 0755)
}

// GetFileExt 根据是否为JSON格式返回文件扩展名
func GetFileExt(isJSON bool) string {
	if isJSON {
		return ".json"
	}
	return ".txt"
}

// ExtractVerificationCode 从短信内容中提取验证码
// 这是一个简单的实现，可能需要根据实际情况进行调整
func ExtractVerificationCode(content string) string {
	// 常见的验证码格式
	patterns := []string{
		"验证码[^0-9]*([0-9]{4,8})",
		"code[^0-9]*([0-9]{4,8})",
		"码.*?([0-9]{4,8})",
		"([0-9]{4,8}).*验证码",
	}

	for _, pattern := range patterns {
		var code string
		if _, err := fmt.Sscanf(content, pattern, &code); err == nil && code != "" {
			return code
		}
	}

	// 如果上面的模式都不匹配，尝试查找4-8位的数字
	words := strings.Fields(content)
	for _, word := range words {
		if len(word) >= 4 && len(word) <= 8 {
			// 检查是否全是数字
			isDigit := true
			for _, c := range word {
				if c < '0' || c > '9' {
					isDigit = false
					break
				}
			}
			if isDigit {
				return word
			}
		}
	}

	return ""
}

// GetAbsPath 获取绝对路径
func GetAbsPath(path string) (string, error) {
	if filepath.IsAbs(path) {
		return path, nil
	}
	return filepath.Abs(path)
}