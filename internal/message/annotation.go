package message

// HandlerAnnotation 处理器注解，用于定义处理器支持的事件类型
type HandlerAnnotation struct {
	// 处理器名称
	Name string
	// 支持的消息类型
	SupportedTypes []SMSType
	// 是否处理所有类型
	HandleAllTypes bool
	// 处理优先级，数字越小优先级越高
	Priority int
	// 是否异步执行
	Async bool
	// 描述
	Description string
}

// NewHandlerAnnotation 创建处理器注解
func NewHandlerAnnotation(name string) *HandlerAnnotation {
	return &HandlerAnnotation{
		Name:           name,
		SupportedTypes: []SMSType{},
		HandleAllTypes: false,
		Priority:       100, // 默认优先级
		Async:          true, // 默认异步执行
		Description:    "",
	}
}

// WithSupportedTypes 设置支持的消息类型
func (a *HandlerAnnotation) WithSupportedTypes(types ...SMSType) *HandlerAnnotation {
	a.SupportedTypes = types
	return a
}

// WithHandleAllTypes 设置是否处理所有类型
func (a *HandlerAnnotation) WithHandleAllTypes(handleAll bool) *HandlerAnnotation {
	a.HandleAllTypes = handleAll
	return a
}

// WithPriority 设置处理优先级
func (a *HandlerAnnotation) WithPriority(priority int) *HandlerAnnotation {
	a.Priority = priority
	return a
}

// WithAsync 设置是否异步执行
func (a *HandlerAnnotation) WithAsync(async bool) *HandlerAnnotation {
	a.Async = async
	return a
}

// WithDescription 设置描述
func (a *HandlerAnnotation) WithDescription(description string) *HandlerAnnotation {
	a.Description = description
	return a
}

// CanHandle 检查是否可以处理指定类型的消息
func (a *HandlerAnnotation) CanHandle(msgType SMSType) bool {
	if a.HandleAllTypes {
		return true
	}
	
	for _, t := range a.SupportedTypes {
		if t == msgType {
			return true
		}
	}
	
	return false
}
