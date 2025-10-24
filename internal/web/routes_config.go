package web

import (
	"net/http"
	"os"

	"android-event-client/configs"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
)

// registerConfigRoutes 注册配置相关路由
func (s *Server) registerConfigRoutes(api *gin.RouterGroup) {
	config := api.Group("/config")
	{
		config.GET("", s.handleGetConfig)
		config.POST("", s.handleSaveConfig)
	}
}

// handleGetConfig 获取配置
func (s *Server) handleGetConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"config": s.config,
	})
}

// handleSaveConfig 保存配置
func (s *Server) handleSaveConfig(c *gin.Context) {
	var newConfig configs.Config
	if err := c.ShouldBindJSON(&newConfig); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的配置格式: " + err.Error()})
		return
	}

	// 将配置保存到文件
	data, err := yaml.Marshal(&newConfig)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "序列化配置失败: " + err.Error()})
		return
	}

	if err := os.WriteFile(s.configPath, data, 0644); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "写入配置文件失败: " + err.Error()})
		return
	}

	// 更新当前配置（注意：某些配置需要重启才能生效）
	s.config = &newConfig

	c.JSON(http.StatusOK, gin.H{
		"message": "配置保存成功，部分配置需要重启应用后生效",
	})
}

