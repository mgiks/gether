package wsmanager

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/coder/websocket"
	"github.com/mgiks/gether/shared/contracts"
	"github.com/mgiks/gether/shared/messaging"
)

type MessagePublisher interface {
	PublishWithContext(ctx context.Context, exchange string, routingKey contracts.Contract, msg messaging.Message) error
}

type WsManager struct {
	msgPublisher MessagePublisher
	conns        map[string]*websocket.Conn
	mu           sync.RWMutex
}

func (m *WsManager) RemoveAndCloseConn(userId, roomId string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	conn, exists := m.conns[userId]
	if !exists {
		return fmt.Errorf("connection with userId '%v' does not exist", userId)
	}

	delete(m.conns, userId)

	data, err := json.Marshal(contracts.RoomEventUserDisconnectedData{UserId: userId})
	if err != nil {
		return fmt.Errorf("failed to marshal user disconnected message data: %w", err)
	}

	err = m.msgPublisher.PublishWithContext(context.Background(),
		messaging.RoomExchange,
		contracts.RoomEventUserDisconnected,
		messaging.Message{
			Type: contracts.RoomEventUserDisconnected,
			Target: messaging.MessageTarget{
				Type: "room",
				Ids:  []string{roomId},
			},
			Data: data,
		},
	)

	if err != nil {
		return fmt.Errorf("failed to publish user disconnected message : %w", err)
	}

	return conn.CloseNow()
}

func (m *WsManager) AddConn(userId string, conn *websocket.Conn) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.conns[userId] = conn
}

func (m *WsManager) WriteMsgToConn(ctx context.Context, userId string, msg []byte) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	conn, exists := m.conns[userId]
	if !exists {
		return fmt.Errorf("connection with userId '%v' does not exist", userId)
	}

	return conn.Write(ctx, websocket.MessageText, msg)
}

func NewWsManager(msgPublisher MessagePublisher) *WsManager {
	return &WsManager{
		msgPublisher: msgPublisher,
		conns:        make(map[string]*websocket.Conn),
	}
}
