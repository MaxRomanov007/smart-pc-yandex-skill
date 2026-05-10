package topicRouter

import (
	"sync"

	"github.com/eclipse/paho.golang/paho"
)

type handlerEntry struct {
	id      uint64
	handler paho.MessageHandler
}

type multiHandler struct {
	mu      sync.RWMutex
	entries []handlerEntry
	nextID  uint64
}

func (m *multiHandler) add(h paho.MessageHandler) uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := m.nextID
	m.nextID++
	m.entries = append(m.entries, handlerEntry{id: id, handler: h})
	return id
}

func (m *multiHandler) remove(id uint64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, e := range m.entries {
		if e.id == id {
			m.entries = append(m.entries[:i], m.entries[i+1:]...)
			break
		}
	}
	return len(m.entries) == 0
}

func (m *multiHandler) invoke(pub *paho.Publish) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, e := range m.entries {
		e.handler(pub)
	}
}

// ─────────────────────────────────────────────

type TopicRouter struct {
	*paho.StandardRouter
	mu       sync.RWMutex
	handlers map[string]*multiHandler
}

func NewTopicRouter() *TopicRouter {
	return &TopicRouter{
		StandardRouter: paho.NewStandardRouter(),
		handlers:       make(map[string]*multiHandler),
		mu:             sync.RWMutex{},
	}
}

// RegisterHandler реализует paho.Router — нужен для совместимости.
func (r *TopicRouter) RegisterHandler(topic string, handler paho.MessageHandler) {
	r.AddHandler(topic, handler) // просто игнорируем ID
}

// AddHandler регистрирует хендлер и возвращает ID для последующего удаления.
func (r *TopicRouter) AddHandler(topic string, handler paho.MessageHandler) uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()

	multi, ok := r.handlers[topic]
	if !ok {
		multi = &multiHandler{}
		r.handlers[topic] = multi
		r.StandardRouter.RegisterHandler(topic, multi.invoke)
	}
	return multi.add(handler)
}

// UnregisterHandler реализует paho.Router — удаляет топик целиком.
func (r *TopicRouter) UnregisterHandler(topic string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.handlers, topic)
	r.StandardRouter.UnregisterHandler(topic)
}

// RemoveHandler удаляет конкретный хендлер по ID из RegisterHandler.
func (r *TopicRouter) RemoveHandler(topic string, id uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()

	multi, ok := r.handlers[topic]
	if !ok {
		return
	}

	if multi.remove(id) {
		delete(r.handlers, topic)
		r.StandardRouter.UnregisterHandler(topic)
	}
}

func (r *TopicRouter) HasHandlers(topic string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.handlers[topic]
	return ok
}

func (r *TopicRouter) Topics() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	topics := make([]string, 0, len(r.handlers))
	for t := range r.handlers {
		topics = append(topics, t)
	}
	return topics
}
