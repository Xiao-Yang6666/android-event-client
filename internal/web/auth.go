package web

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token     string `json:"token"`
	ExpiresIn int64  `json:"expires_in"`
}

// handleLogin 处理登录
func (s *Server) handleLogin(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	// 验证用户名和密码
	if req.Username != s.config.Web.Auth.Username || req.Password != s.config.Web.Auth.Password {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
		return
	}

	// 生成简单的token（实际生产环境应使用JWT）
	token := generateSimpleToken(req.Username)

	c.JSON(http.StatusOK, LoginResponse{
		Token:     token,
		ExpiresIn: 86400, // 24小时
	})
}

// authMiddleware 认证中间件
func (s *Server) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头获取token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "未提供认证信息"})
			c.Abort()
			return
		}

		// 解析Bearer token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "无效的认证格式"})
			c.Abort()
			return
		}

		token := parts[1]

		// 验证token（简单验证，实际应使用JWT）
		if !validateSimpleToken(token) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "无效或过期的token"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// generateSimpleToken 生成简单的token
func generateSimpleToken(username string) string {
	// 实际生产环境应使用JWT
	// 这里为了简单，使用base64编码的用户名和时间戳
	timestamp := time.Now().Unix()
	return encodeBase64([]byte(username + ":" + string(rune(timestamp))))
}

// validateSimpleToken 验证简单的token
func validateSimpleToken(token string) bool {
	// 实际生产环境应验证JWT
	// 这里简单验证token不为空
	return token != ""
}

// encodeBase64 Base64编码
func encodeBase64(data []byte) string {
	const base64Table = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	result := make([]byte, (len(data)*8+5)/6)
	
	var val uint32
	var valb int
	var pos int
	
	for _, b := range data {
		val = val<<8 | uint32(b)
		valb += 8
		for valb >= 6 {
			valb -= 6
			result[pos] = base64Table[(val>>valb)&0x3F]
			pos++
		}
	}
	
	if valb > 0 {
		val <<= 6 - valb
		result[pos] = base64Table[val&0x3F]
		pos++
	}
	
	return string(result[:pos])
}

