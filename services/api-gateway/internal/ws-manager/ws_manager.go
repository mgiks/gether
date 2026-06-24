package wsmanager

import (
	"context"
	"fmt"
	"sync"

	"github.com/coder/websocket"
)

type WsManager struct {
	conns map[uint64]*websocket.Conn
	mu    sync.RWMutex
}

func (m *WsManager) RemoveAndCloseConn(userId uint64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	conn, exists := m.conns[userId]
	if !exists {
		return fmt.Errorf("connection with userId '%v' does not exist", userId)
	}

	delete(m.conns, userId)

	return conn.CloseNow()
}

func (m *WsManager) AddConn(userId uint64, conn *websocket.Conn) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.conns[userId] = conn
}

func (m *WsManager) WriteMsgToConn(ctx context.Context, userId uint64, msg []byte) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	conn, exists := m.conns[userId]
	if !exists {
		return fmt.Errorf("connection with userId '%v' does not exist", userId)
	}

	return conn.Write(ctx, websocket.MessageText, msg)
}

func NewWsManager() *WsManager {
	return &WsManager{
		conns: make(map[uint64]*websocket.Conn),
	}
}
