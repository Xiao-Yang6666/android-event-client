package message

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// SMSType 短信类型
type SMSType string

const (
	// SMSTypeVerificationCode 验证码短信
	SMSTypeVerificationCode SMSType = "VERIFICATION_CODE"
	// SMSTypeNotification 通知短信
	SMSTypeNotification SMSType = "NOTIFICATION"
	// SMSTypePromotion 推广短信
	SMSTypePromotion SMSType = "PROMOTION"
	// SMSTypeUnknown 未知类型
	SMSTypeUnknown SMSType = "UNKNOWN"
)

// SMSPayload 短信内容结构
type SMSPayload struct {
	RawContent string  `json:"rawContent"`
	Sender     string  `json:"sender"`
	SMSType    SMSType `json:"smsType"`
	Data       string  `json:"data,omitempty"`
}

// SMSMessage 完整的短信消息结构
type SMSMessage struct {
	Payload    SMSPayload `json:"payload"`
	Source     string     `json:"source"`
	Type       string     `json:"type"`
	ReceivedAt time.Time  `json:"-"`
	Timestamp  string     `json:"-"` // 从原始消息中解析的时间戳
}

// RawMessage 原始消息格式，包含时间戳和JSON内容
type RawMessage struct {
	Timestamp string
	Content   string
}

// ParseRawMessage 解析原始消息格式
// 格式例如：
// 2025-09-23 10:51:07:526
//
// Topic: sms/messagesQoS: 0
//
// {
//   "payload": {...},
//   "source": "2410DPN6CC",
//   "type": "SMS"
// }
func ParseRawMessage(data []byte) (*RawMessage, error) {
	content := string(data)
	lines := strings.Split(content, "\n")
	
	if len(lines) < 3 {
		return nil, fmt.Errorf("消息格式不正确")
	}
	
	// 提取时间戳
	timestamp := strings.TrimSpace(lines[0])
	
	// 查找JSON内容的起始位置
	var jsonStartIndex int
	for i, line := range lines {
		if strings.TrimSpace(line) == "{" {
			jsonStartIndex = i
			break
		}
	}
	
	if jsonStartIndex == 0 {
		return nil, fmt.Errorf("未找到JSON内容")
	}
	
	// 提取JSON内容
	jsonContent := strings.Join(lines[jsonStartIndex:], "\n")
	
	return &RawMessage{
		Timestamp: timestamp,
		Content:   jsonContent,
	}, nil
}

// ParseMessage 从JSON字符串解析消息
func ParseMessage(data []byte) (*SMSMessage, error) {
	// 首先尝试解析原始格式
	rawMsg, err := ParseRawMessage(data)
	if err == nil {
		// 解析JSON部分
		var msg SMSMessage
		if err := json.Unmarshal([]byte(rawMsg.Content), &msg); err != nil {
			return nil, fmt.Errorf("解析JSON内容失败: %v", err)
		}
		msg.ReceivedAt = time.Now()
		msg.Timestamp = rawMsg.Timestamp
		return &msg, nil
	}
	
	// 如果不是原始格式，尝试直接解析JSON
	var msg SMSMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, fmt.Errorf("解析消息失败: %v", err)
	}
	msg.ReceivedAt = time.Now()
	return &msg, nil
}

// IsVerificationCode 判断是否为验证码短信
func (m *SMSMessage) IsVerificationCode() bool {
	return m.Payload.SMSType == SMSTypeVerificationCode
}

// GetVerificationCode 获取验证码内容
func (m *SMSMessage) GetVerificationCode() string {
	if m.IsVerificationCode() {
		return m.Payload.Data
	}
	return ""
}

// ExtractMessageInfo 提取消息的关键信息
func (m *SMSMessage) ExtractMessageInfo() map[string]string {
	info := map[string]string{
		"sender":     m.Payload.Sender,
		"type":       string(m.Payload.SMSType),
		"source":     m.Source,
		"content":    m.Payload.RawContent,
		"receivedAt": m.ReceivedAt.Format("2006-01-02 15:04:05"),
	}
	
	if m.Timestamp != "" {
		info["timestamp"] = m.Timestamp
	}
	
	if m.IsVerificationCode() {
		info["verificationCode"] = m.Payload.Data
	}
	
	return info
}
