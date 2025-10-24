package app

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
)

// 这些变量将在构建时通过 -ldflags 注入
var (
	BuildVersion = "1.0.0"  // 构建版本
	CommitHash   = "unknown" // Git提交哈希
	BuildDate    = "unknown" // 构建日期
)

// Version 版本信息
type Version struct {
	Major      int    // 主版本号
	Minor      int    // 次版本号
	Patch      int    // 补丁版本号
	CommitHash string // Git提交哈希
	BuildDate  string // 构建日期
}

// GetCurrentVersion 获取当前版本
func GetCurrentVersion() Version {
	// 解析版本号
	parts := strings.Split(BuildVersion, ".")
	major, minor, patch := 1, 0, 0

	if len(parts) >= 1 {
		if m, err := strconv.Atoi(parts[0]); err == nil {
			major = m
		}
	}
	if len(parts) >= 2 {
		if m, err := strconv.Atoi(parts[1]); err == nil {
			minor = m
		}
	}
	if len(parts) >= 3 {
		if p, err := strconv.Atoi(parts[2]); err == nil {
			patch = p
		}
	}

	return Version{
		Major:      major,
		Minor:      minor,
		Patch:      patch,
		CommitHash: CommitHash,
		BuildDate:  BuildDate,
	}
}

// String 返回版本字符串
func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

// FullString 返回完整版本字符串
func (v Version) FullString() string {
	return fmt.Sprintf("%s (commit: %s, build: %s)", v.String(), v.CommitHash, v.BuildDate)
}

// GetVersionInfo 获取版本信息
func GetVersionInfo() string {
	version := GetCurrentVersion()
	return fmt.Sprintf("Android SMS Client 版本: %s\nGo版本: %s\n系统: %s/%s",
		version.FullString(),
		runtime.Version(),
		runtime.GOOS,
		runtime.GOARCH,
	)
}