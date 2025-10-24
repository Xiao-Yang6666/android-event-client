package handlers

import (
	"fmt"
	"log"

	"android-event-client/configs"
	"android-event-client/internal/message"
	"android-event-client/pkg/utils"
)

// DingTalkHandler 钉钉处理器
type DingTalkHandler struct {
	config     *configs.DingTalkConfig
	client     *utils.DingTalkClient
	annotation *message.HandlerAnnotation
}

// NewDingTalkHandler 创建新的钉钉处理器
func NewDingTalkHandler(config *configs.DingTalkConfig) *DingTalkHandler {
	// 创建注解
	annotation := message.NewHandlerAnnotation("DingTalkHandler").
		WithSupportedTypes(message.SMSTypeVerificationCode). // 只处理验证码类型的消息
		WithPriority(30). // 优先级适中
		WithAsync(true).  // 异步执行
		WithDescription("将验证码推送到钉钉")

	return &DingTalkHandler{
		config:     config,
		client:     utils.GetDingTalkClient(config),
		annotation: annotation,
	}
}

// HandleMessage 处理消息
func (h *DingTalkHandler) HandleMessage(msg *message.SMSMessage) error {
	// 如果钉钉推送未启用，则跳过
	if !h.config.Enabled {
		return nil
	}

	// 只处理验证码短信
	if !msg.IsVerificationCode() {
		return nil
	}

	code := msg.GetVerificationCode()
	if code == "" {
		return fmt.Errorf("未找到验证码")
	}

	// 发送验证码到钉钉
	err := h.client.SendVerificationCodeMessage(
		msg.Payload.Sender,
		code,
		msg.Payload.RawContent,
	)

	if err != nil {
		log.Printf("发送验证码到钉钉失败: %v", err)
		return err
	}

	log.Printf("验证码 %s 已推送到钉钉", code)
	return nil
}

// GetAnnotation 获取处理器注解
func (h *DingTalkHandler) GetAnnotation() *message.HandlerAnnotation {
	return h.annotation
}
