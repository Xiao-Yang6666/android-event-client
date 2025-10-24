package web

import (
	"net/http"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
)

// SystemStatus 系统状态
type SystemStatus struct {
	Version       string  `json:"version"`
	GoVersion     string  `json:"go_version"`
	OS            string  `json:"os"`
	Arch          string  `json:"arch"`
	Uptime        int64   `json:"uptime"`
	MQTTConnected bool    `json:"mqtt_connected"`
	MemoryUsage   uint64  `json:"memory_usage"`
	NumGoroutine  int     `json:"num_goroutine"`
}

var startTime = time.Now()

// registerSystemRoutes 注册系统相关路由
func (s *Server) registerSystemRoutes(api *gin.RouterGroup) {
	system := api.Group("/system")
	{
		system.GET("/status", s.handleGetSystemStatus)
	}
}

// handleGetSystemStatus 获取系统状态
func (s *Server) handleGetSystemStatus(c *gin.Context) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	status := SystemStatus{
		Version:       "1.0.0", // 版本号
		GoVersion:     runtime.Version(),
		OS:            runtime.GOOS,
		Arch:          runtime.GOARCH,
		Uptime:        int64(time.Since(startTime).Seconds()),
		MQTTConnected: s.mqttClient.IsConnected(),
		MemoryUsage:   m.Alloc / 1024 / 1024, // MB
		NumGoroutine:  runtime.NumGoroutine(),
	}

	c.JSON(http.StatusOK, gin.H{
		"status": status,
	})
}

