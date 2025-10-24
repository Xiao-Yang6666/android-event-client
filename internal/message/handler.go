package message

// Handler 消息处理器接口
type Handler interface {
	// HandleMessage 处理消息
	HandleMessage(msg *SMSMessage) error
	// GetAnnotation 获取处理器注解
	GetAnnotation() *HandlerAnnotation
}

// AsyncResult 异步处理结果
type AsyncResult struct {
	// 处理器名称
	HandlerName string
	// 处理结果
	Error error
	// 消息
	Message *SMSMessage
}

// NewAsyncResult 创建异步处理结果
func NewAsyncResult(handlerName string, message *SMSMessage, err error) *AsyncResult {
	return &AsyncResult{
		HandlerName: handlerName,
		Error:       err,
		Message:     message,
	}
}