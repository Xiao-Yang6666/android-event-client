package web

import (
	"fmt"
	"net/http"

	"android-event-client/pkg/utils"

	"github.com/gin-gonic/gin"
)

// TestDingTalkRequest 测试钉钉推送请求
type TestDingTalkRequest struct {
	Message string `json:"message" binding:"required"`
}

// TestMQTTRequest 测试MQTT连接请求
type TestMQTTRequest struct {
	Broker   string `json:"broker"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// registerTestRoutes 注册测试相关路由
func (s *Server) registerTestRoutes(api *gin.RouterGroup) {
	test := api.Group("/test")
	{
		test.POST("/dingtalk", s.handleTestDingTalk)
		test.POST("/mqtt", s.handleTestMQTT)
	}
}

// handleTestDingTalk 测试钉钉推送
func (s *Server) handleTestDingTalk(c *gin.Context) {
	var req TestDingTalkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	// 检查钉钉是否已配置
	if !s.config.DingTalk.Enabled {
		c.JSON(http.StatusBadRequest, gin.H{"error": "钉钉推送未启用"})
		return
	}

	if s.config.DingTalk.AccessToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "钉钉AccessToken未配置"})
		return
	}

	// 发送测试消息
	err := utils.SendDingTalkMessage(
		s.config.DingTalk.AccessToken,
		s.config.DingTalk.Secret,
		req.Message,
		s.config.DingTalk.AtMobiles,
		s.config.DingTalk.IsAtAll,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "发送失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "钉钉推送测试成功"})
}

// handleTestMQTT 测试MQTT连接
func (s *Server) handleTestMQTT(c *gin.Context) {
	var req TestMQTTRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	// 如果请求中没有提供参数，使用配置中的参数
	if req.Broker == "" {
		req.Broker = s.config.MQTT.Broker
		req.Port = s.config.MQTT.Port
		req.Username = s.config.MQTT.Username
		req.Password = s.config.MQTT.Password
	}

	// 测试MQTT连接
	// 注意：这里简化处理，实际应该创建一个临时的MQTT客户端进行测试
	if req.Broker == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "MQTT Broker地址不能为空"})
		return
	}

	// 简单验证连接参数
	connStr := fmt.Sprintf("ssl://%s:%d", req.Broker, req.Port)
	if req.Port == 1883 {
		connStr = fmt.Sprintf("tcp://%s:%d", req.Broker, req.Port)
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "MQTT参数验证通过",
		"connection": connStr,
		"note":       "实际连接测试需要重启应用",
	})
}

