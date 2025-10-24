package handlers

import (
	"log"

	"android-event-client/internal/database"
	"android-event-client/internal/message"
)

// DatabaseHandler 数据库处理器
type DatabaseHandler struct {
	db         *database.DB
	annotation *message.HandlerAnnotation
}

// NewDatabaseHandler 创建数据库处理器
func NewDatabaseHandler(db *database.DB) (*DatabaseHandler, error) {
	annotation := message.NewHandlerAnnotation("DatabaseHandler").
		WithHandleAllTypes(true). // 处理所有类型的消息
		WithPriority(10).          // 最高优先级，确保先保存到数据库
		WithAsync(false).          // 同步处理，确保数据保存成功
		WithDescription("将短信消息保存到数据库")

	return &DatabaseHandler{
		db:         db,
		annotation: annotation,
	}, nil
}

// HandleMessage 处理消息
func (h *DatabaseHandler) HandleMessage(msg *message.SMSMessage) error {
	// 转换为数据库消息格式
	dbMsg := &database.Message{
		Sender:           msg.Payload.Sender,
		Content:          msg.Payload.RawContent,
		SMSType:          string(msg.Payload.SMSType),
		VerificationCode: msg.GetVerificationCode(),
		Source:           msg.Source,
		ReceivedAt:       msg.ReceivedAt,
	}

	// 保存到数据库
	if err := h.db.SaveMessage(dbMsg); err != nil {
		log.Printf("保存消息到数据库失败: %v", err)
		return err
	}

	log.Printf("消息已保存到数据库: ID=%d, 发送方=%s", dbMsg.ID, dbMsg.Sender)
	return nil
}

// GetAnnotation 获取处理器注解
func (h *DatabaseHandler) GetAnnotation() *message.HandlerAnnotation {
	return h.annotation
}

