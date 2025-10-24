package handlers

import (
	"fmt"
	"log"
	"sort"
	"sync"

	"android-event-client/internal/message"
)

// Registry 处理器注册中心
type Registry struct {
	handlers map[string]message.Handler
	mu       sync.RWMutex
}

// NewRegistry 创建新的处理器注册中心
func NewRegistry() *Registry {
	return &Registry{
		handlers: make(map[string]message.Handler),
	}
}

// Register 注册处理器
func (r *Registry) Register(handler message.Handler) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	annotation := handler.GetAnnotation()
	if annotation == nil {
		return fmt.Errorf("处理器未提供注解")
	}

	name := annotation.Name
	if _, exists := r.handlers[name]; exists {
		return fmt.Errorf("处理器 %s 已存在", name)
	}

	r.handlers[name] = handler
	log.Printf("注册处理器: %s, 优先级: %d, 异步: %v, 支持类型: %v", 
		name, annotation.Priority, annotation.Async, annotation.SupportedTypes)
	return nil
}

// Unregister 注销处理器
func (r *Registry) Unregister(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.handlers[name]; !exists {
		return fmt.Errorf("处理器 %s 不存在", name)
	}

	delete(r.handlers, name)
	log.Printf("注销处理器: %s", name)
	return nil
}

// GetHandler 获取处理器
func (r *Registry) GetHandler(name string) (message.Handler, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	handler, exists := r.handlers[name]
	if !exists {
		return nil, fmt.Errorf("处理器 %s 不存在", name)
	}

	return handler, nil
}

// GetAllHandlers 获取所有处理器
func (r *Registry) GetAllHandlers() []message.Handler {
	r.mu.RLock()
	defer r.mu.RUnlock()

	handlers := make([]message.Handler, 0, len(r.handlers))
	for _, handler := range r.handlers {
		handlers = append(handlers, handler)
	}

	return handlers
}

// HandleMessage 处理消息
func (r *Registry) HandleMessage(msg *message.SMSMessage) []*message.AsyncResult {
	// 获取适用的处理器
	handlers := r.getApplicableHandlers(msg)
	
	// 按优先级排序
	sort.Slice(handlers, func(i, j int) bool {
		return handlers[i].GetAnnotation().Priority < handlers[j].GetAnnotation().Priority
	})
	
	var results []*message.AsyncResult
	var wg sync.WaitGroup
	resultChan := make(chan *message.AsyncResult, len(handlers))
	
	// 处理消息
	for _, handler := range handlers {
		annotation := handler.GetAnnotation()
		
		if annotation.Async {
			// 异步处理
			wg.Add(1)
			go func(h message.Handler) {
				defer wg.Done()
				err := h.HandleMessage(msg)
				resultChan <- message.NewAsyncResult(h.GetAnnotation().Name, msg, err)
			}(handler)
		} else {
			// 同步处理
			err := handler.HandleMessage(msg)
			results = append(results, message.NewAsyncResult(annotation.Name, msg, err))
		}
	}
	
	// 等待所有异步处理完成
	go func() {
		wg.Wait()
		close(resultChan)
	}()
	
	// 收集异步处理结果
	for result := range resultChan {
		results = append(results, result)
	}
	
	return results
}

// getApplicableHandlers 获取适用于指定消息的处理器
func (r *Registry) getApplicableHandlers(msg *message.SMSMessage) []message.Handler {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	var applicableHandlers []message.Handler
	
	for _, handler := range r.handlers {
		annotation := handler.GetAnnotation()
		
		if annotation.HandleAllTypes || annotation.CanHandle(msg.Payload.SMSType) {
			applicableHandlers = append(applicableHandlers, handler)
		}
	}
	
	return applicableHandlers
}