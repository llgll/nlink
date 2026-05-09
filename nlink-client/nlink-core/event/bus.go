package event

import "sync"

// EventHandler 事件处理函数
type EventHandler func(data interface{})

// EventBus 事件总线
type EventBus struct {
	handlers map[string][]EventHandler
	mu       sync.RWMutex
}

// NewEventBus 创建事件总线
func NewEventBus() *EventBus {
	return &EventBus{
		handlers: make(map[string][]EventHandler),
	}
}

// Subscribe 订阅事件
func (b *EventBus) Subscribe(event string, handler EventHandler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[event] = append(b.handlers[event], handler)
}

// Unsubscribe 取消订阅
func (b *EventBus) Unsubscribe(event string, handler EventHandler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	handlers := b.handlers[event]
	for i, h := range handlers {
		if &h == &handler {
			b.handlers[event] = append(handlers[:i], handlers[i+1:]...)
			return
		}
	}
}

// Publish 发布事件
func (b *EventBus) Publish(event string, data interface{}) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if handlers, ok := b.handlers[event]; ok {
		for _, handler := range handlers {
			go handler(data)
		}
	}
}
