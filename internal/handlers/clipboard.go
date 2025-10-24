package handlers

import (
	"fmt"
	"log"

	"android-event-client/internal/message"
	"android-event-client/pkg/utils"
)

// ClipboardHandler 剪贴板处理器
type ClipboardHandler struct {
	enabled       bool
	clipboardUtil *utils.ClipboardUtil
	annotation    *message.HandlerAnnotation
}

// NewClipboardHandler 创建新的剪贴板处理器
func NewClipboardHandler(enabled bool) *ClipboardHandler {
	clipboardUtil := utils.NewClipboardUtil()
	
	// 如果系统不支持剪贴板操作，记录日志
	if enabled && !clipboardUtil.IsSupported() {
		log.Printf("警告: 当前系统不支持剪贴板操作 (%s)", clipboardUtil.GetSystemInfo())
	}
	
	// 创建注解
	annotation := message.NewHandlerAnnotation("ClipboardHandler").
		WithSupportedTypes(message.SMSTypeVerificationCode).
		WithPriority(10). // 高优先级，确保验证码尽快复制到剪贴板
		WithAsync(true).
		WithDescription("将验证码复制到系统剪贴板")
	
	return &ClipboardHandler{
		enabled:       enabled,
		clipboardUtil: clipboardUtil,
		annotation:    annotation,
	}
}

// HandleMessage 处理消息
func (h *ClipboardHandler) HandleMessage(msg *message.SMSMessage) error {
	// 如果处理器未启用或不是验证码短信，则跳过
	if !h.enabled || !msg.IsVerificationCode() {
		return nil
	}

	// 获取验证码
	code := msg.GetVerificationCode()
	if code == "" {
		return fmt.Errorf("未找到验证码")
	}

	// 检查是否支持剪贴板操作
	if !h.clipboardUtil.IsSupported() {
		log.Printf("当前系统不支持剪贴板操作，无法复制验证码: %s", code)
		return nil
	}

	// 复制验证码到剪贴板
	if err := h.clipboardUtil.CopyToClipboard(code); err != nil {
		return fmt.Errorf("复制到剪贴板失败: %v", err)
	}

	log.Printf("验证码 %s 已复制到剪贴板", code)
	return nil
}

// GetAnnotation 获取处理器注解
func (h *ClipboardHandler) GetAnnotation() *message.HandlerAnnotation {
	return h.annotation
}