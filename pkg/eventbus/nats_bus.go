package eventbus

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/nats-io/nats.go"
)

// NATSEventBus 基于 NATS 的事件总线实现
type NATSEventBus struct {
	conn          *nats.Conn
	mu            sync.RWMutex
	handlers      map[string][]EventHandler
	subscriptions map[string]struct{}
	delivery      *delivery
}

// NewNATSEventBus 创建 NATS 事件总线
func NewNATSEventBus(url string) (*NATSEventBus, error) {
	nc, err := nats.Connect(url,
		nats.MaxReconnects(-1),
		nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
			log.Printf("⚠️  NATS 断开连接: %v", err)
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			log.Printf("✅ NATS 重连成功: %s", nc.ConnectedUrl())
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("connect nats: %w", err)
	}
	bus := &NATSEventBus{
		conn:          nc,
		handlers:      make(map[string][]EventHandler),
		subscriptions: make(map[string]struct{}),
		delivery:      newDelivery(),
	}
	log.Printf("✅ NATS 连接成功: %s", nc.ConnectedUrl())
	return bus, nil
}

func (b *NATSEventBus) Publish(ctx context.Context, event Event) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.delivery.ctx.Err() != nil {
		return ErrClosed
	}
	return b.conn.Publish(event.Type, data)
}

func (b *NATSEventBus) Subscribe(eventType string, handler EventHandler) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.delivery.ctx.Err() != nil {
		return ErrClosed
	}
	if _, ok := b.subscriptions[eventType]; ok {
		b.handlers[eventType] = append(b.handlers[eventType], handler)
		return nil
	}

	_, err := b.conn.Subscribe(eventType, func(msg *nats.Msg) {
		var event Event
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			log.Printf("❌ 事件反序列化失败: %v", err)
			return
		}
		b.mu.RLock()
		handlers := append([]EventHandler(nil), b.handlers[eventType]...)
		ctx, err := b.delivery.start()
		b.mu.RUnlock()
		if err != nil {
			return
		}
		defer b.delivery.finish()
		for _, h := range handlers {
			if ctx.Err() != nil {
				return
			}
			if err := h(ctx, event); err != nil {
				log.Printf("❌ 事件处理失败 [%s]: %v", event.Type, err)
			}
		}
	})
	if err != nil {
		return err
	}
	b.handlers[eventType] = append(b.handlers[eventType], handler)
	b.subscriptions[eventType] = struct{}{}
	return nil
}

func (b *NATSEventBus) Connected() bool { return b.conn.IsConnected() }

func (b *NATSEventBus) Close() error { return closeWithin(b.Shutdown) }

func (b *NATSEventBus) Shutdown(ctx context.Context) error {
	b.mu.Lock()
	b.delivery.stop()
	b.mu.Unlock()
	b.conn.Close()
	return b.delivery.wait(ctx)
}
