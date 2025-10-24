package web

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// MessageResponse 消息响应
type MessageResponse struct {
	ID               int64  `json:"id"`
	Sender           string `json:"sender"`
	Content          string `json:"content"`
	SMSType          string `json:"sms_type"`
	VerificationCode string `json:"verification_code"`
	Source           string `json:"source"`
	ReceivedAt       string `json:"received_at"`
	CreatedAt        string `json:"created_at"`
}

// MessagesResponse 消息列表响应
type MessagesResponse struct {
	Messages []*MessageResponse `json:"messages"`
	Total    int                `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"page_size"`
}

// registerLogRoutes 注册日志路由
func (s *Server) registerLogRoutes(rg *gin.RouterGroup) {
	rg.GET("/messages", s.handleGetMessages)
	rg.GET("/messages/stats", s.handleGetMessageStats)
}

// handleGetMessages 处理获取消息列表请求
func (s *Server) handleGetMessages(c *gin.Context) {
	// 获取查询参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	smsType := c.Query("sms_type")
	sender := c.Query("sender")
	keyword := c.Query("keyword")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// 如果未启用数据库
	if !s.config.Database.Enabled || s.db == nil {
		c.JSON(http.StatusOK, MessagesResponse{
			Messages: []*MessageResponse{},
			Total:    0,
			Page:     page,
			PageSize: pageSize,
		})
		return
	}

	// 构建查询条件
	offset := (page - 1) * pageSize
	messages, err := s.db.GetMessagesWithFilter(pageSize, offset, smsType, sender, keyword, startDate, endDate)
	if err != nil {
		log.Printf("从数据库获取消息失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取消息列表失败"})
		return
	}

	// 获取总数
	total, err := s.db.GetMessagesCountWithFilter(smsType, sender, keyword, startDate, endDate)
	if err != nil {
		log.Printf("获取消息总数失败: %v", err)
		total = 0
	}

	// 转换为响应格式
	var messageResponses []*MessageResponse
	for _, msg := range messages {
		messageResponses = append(messageResponses, &MessageResponse{
			ID:               msg.ID,
			Sender:           msg.Sender,
			Content:          msg.Content,
			SMSType:          msg.SMSType,
			VerificationCode: msg.VerificationCode,
			Source:           msg.Source,
			ReceivedAt:       msg.ReceivedAt.Format("2006-01-02 15:04:05"),
			CreatedAt:        msg.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	c.JSON(http.StatusOK, MessagesResponse{
		Messages: messageResponses,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

// handleGetMessageStats 处理获取消息统计请求
func (s *Server) handleGetMessageStats(c *gin.Context) {
	if !s.config.Database.Enabled || s.db == nil {
		c.JSON(http.StatusOK, gin.H{
			"total":        0,
			"today":        0,
			"verification": 0,
		})
		return
	}

	total, _ := s.db.GetTotalCount()
	verification, _ := s.db.GetVerificationCodeCount()

	// 获取今天的消息数
	today := time.Now().Format("2006-01-02")
	todayMessages, _ := s.db.GetMessagesByDate(today)
	todayCount := len(todayMessages)

	c.JSON(http.StatusOK, gin.H{
		"total":        total,
		"today":        todayCount,
		"verification": verification,
	})
}
