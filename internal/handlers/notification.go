package handlers

import (
	"fmt"
	"log"
	"runtime"

	"android-event-client/configs"
	"android-event-client/internal/message"
	"android-event-client/pkg/utils"

	"github.com/go-toast/toast"
)

// NotificationHandler 通知处理器
// Windows环境下发送系统Toast通知，Linux环境下调用钉钉推送
type NotificationHandler struct {
	config         *configs.NotificationConfig
	dingTalkConfig *configs.DingTalkConfig
	dingTalkClient *utils.DingTalkClient
	annotation     *message.HandlerAnnotation
	isWindows      bool
}

// NewNotificationHandler 创建新的通知处理器
func NewNotificationHandler(config *configs.NotificationConfig, dingTalkConfig *configs.DingTalkConfig) *NotificationHandler {
	// 创建注解
	annotation := message.NewHandlerAnnotation("NotificationHandler").
		WithHandleAllTypes(true). // 处理所有类型的消息
		WithPriority(20).          // 中等优先级
		WithAsync(true).           // 异步执行
		WithDescription("在Windows环境下发送系统通知，Linux环境下调用钉钉推送")

	// 判断是否为Windows环境
	isWindows := runtime.GOOS == "windows"

	// 创建钉钉客户端（用于Linux环境）
	var dingTalkClient *utils.DingTalkClient
	if !isWindows && config.UseDingTalkInLinux {
		dingTalkClient = utils.GetDingTalkClient(dingTalkConfig)
	}

	return &NotificationHandler{
		config:         config,
		dingTalkConfig: dingTalkConfig,
		dingTalkClient: dingTalkClient,
		annotation:     annotation,
		isWindows:      isWindows,
	}
}

// HandleMessage 处理消息
func (h *NotificationHandler) HandleMessage(msg *message.SMSMessage) error {
	// 如果处理器未启用，则跳过
	if !h.config.Enabled {
		return nil
	}

	// 根据操作系统选择不同的通知方式
	if h.isWindows {
		return h.sendWindowsNotification(msg)
	}
	return h.sendLinuxNotification(msg)
}

// sendWindowsNotification 发送Windows系统通知
func (h *NotificationHandler) sendWindowsNotification(msg *message.SMSMessage) error {
	// 如果Windows通知未启用，则跳过
	if !h.config.ShowInWindows {
		return nil
	}

	// 构建通知标题和内容
	title := h.buildNotificationTitle(msg)
	content := h.buildNotificationContent(msg)

	// 创建Toast通知
	notification := toast.Notification{
		AppID:   "Android SMS Client",
		Title:   title,
		Message: content,
	}

	// 发送通知
	err := notification.Push()
	if err != nil {
		log.Printf("发送Windows系统通知失败: %v", err)
		return fmt.Errorf("发送Windows系统通知失败: %v", err)
	}

	log.Printf("已发送Windows系统通知: %s", title)
	return nil
}

// sendLinuxNotification 发送Linux环境通知（通过钉钉）
func (h *NotificationHandler) sendLinuxNotification(msg *message.SMSMessage) error {
	// 如果钉钉推送未启用或配置不正确，则跳过
	if !h.config.UseDingTalkInLinux || !h.dingTalkConfig.Enabled || h.dingTalkClient == nil {
		log.Printf("Linux环境下钉钉推送未启用或配置不正确，跳过通知")
		return nil
	}

	// 根据消息类型选择不同的发送方式
	if msg.IsVerificationCode() {
		// 验证码消息使用专用格式
		code := msg.GetVerificationCode()
		if code == "" {
			return fmt.Errorf("未找到验证码")
		}

		err := h.dingTalkClient.SendVerificationCodeMessage(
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

	// 其他类型消息发送普通文本通知
	title := h.buildNotificationTitle(msg)
	content := h.buildNotificationContent(msg)
	message := fmt.Sprintf("**%s**\n\n%s", title, content)

	err := h.dingTalkClient.SendTextMessage(message)
	if err != nil {
		log.Printf("发送消息到钉钉失败: %v", err)
		return err
	}

	log.Printf("消息已推送到钉钉: %s", title)
	return nil
}

// buildNotificationTitle 构建通知标题
func (h *NotificationHandler) buildNotificationTitle(msg *message.SMSMessage) string {
	var title string

	switch msg.Payload.SMSType {
	case message.SMSTypeVerificationCode:
		title = fmt.Sprintf("验证码短信 - %s", msg.Payload.Sender)
	case message.SMSTypeNotification:
		title = fmt.Sprintf("通知短信 - %s", msg.Payload.Sender)
	case message.SMSTypePromotion:
		title = fmt.Sprintf("推广短信 - %s", msg.Payload.Sender)
	default:
		title = fmt.Sprintf("短信 - %s", msg.Payload.Sender)
	}

	return title
}

// buildNotificationContent 构建通知内容
func (h *NotificationHandler) buildNotificationContent(msg *message.SMSMessage) string {
	content := msg.Payload.RawContent

	// 如果是验证码短信，突出显示验证码
	if msg.IsVerificationCode() {
		code := msg.GetVerificationCode()
		if code != "" {
			content = fmt.Sprintf("验证码: %s\n\n%s", code, content)
		}
	}

	// 限制内容长度
	if h.config.MaxContentLength > 0 && len(content) > h.config.MaxContentLength {
		content = content[:h.config.MaxContentLength] + "..."
	}

	return content
}

// GetAnnotation 获取处理器注解
func (h *NotificationHandler) GetAnnotation() *message.HandlerAnnotation {
	return h.annotation
}

