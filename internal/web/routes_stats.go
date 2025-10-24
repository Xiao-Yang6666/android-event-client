package web

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// registerStatsRoutes 注册统计路由
func (s *Server) registerStatsRoutes(rg *gin.RouterGroup) {
	rg.GET("/stats", s.handleGetStats)
}

// handleGetStats 处理获取统计数据请求
func (s *Server) handleGetStats(c *gin.Context) {
	// 如果启用了数据库，从数据库读取统计
	if s.config.Database.Enabled && s.db != nil {
		stats, err := s.db.GetStatistics()
		if err != nil {
			log.Printf("从数据库获取统计数据失败: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取统计数据失败"})
			return
		}
		
		c.JSON(http.StatusOK, gin.H{
			"stats": stats,
		})
		return
	}

	// 如果未启用数据库，返回空统计（兼容性）
	c.JSON(http.StatusOK, gin.H{
		"stats": map[string]interface{}{
			"total_messages":      0,
			"messages_by_type":    make(map[string]int),
			"messages_by_sender":  make(map[string]int),
			"verification_codes":  0,
			"top_senders":         []interface{}{},
			"hourly_distribution": make(map[string]int),
			"daily_stats":         make(map[string]interface{}),
		},
	})
}
