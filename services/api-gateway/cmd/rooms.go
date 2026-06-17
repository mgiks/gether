package main

import (
	"context"
	"fmt"
	"sync"

	"github.com/coder/websocket"
)

type activeRoom struct {
	ownerConn   *websocket.Conn
	viewers     []*websocket.Conn
	ytVideoLink string
	sync.Mutex
}

func (r *activeRoom) setYTvideoLink(link string, msg []byte) {
	r.Lock()
	defer r.Unlock()

	r.ytVideoLink = link

	r.sendToAllViewers(msg)
}

func (r *activeRoom) sendToAllViewers(msg []byte) {
	for _, v := range r.viewers {
		v.Write(context.Background(), websocket.MessageText, msg)
	}
}

func (r *activeRoom) SetOwnerConn(c *websocket.Conn) {
	r.Lock()
	defer r.Unlock()
	r.ownerConn = c
}

func (r *activeRoom) AppendViewerConn(c *websocket.Conn) {
	r.Lock()
	defer r.Unlock()
	r.viewers = append(r.viewers, c)
}

type activeRoomManager struct {
	activeRooms map[uint64]*activeRoom
	sync.Mutex
}

func (m *activeRoomManager) getRoomByID(id uint64) (*activeRoom, error) {
	m.Lock()
	defer m.Unlock()

	ar, exists := m.activeRooms[id]
	if !exists {
		return nil, fmt.Errorf("no room found")
	}

	return ar, nil
}

func (m *activeRoomManager) createRoom(id uint64) *activeRoom {
	m.Lock()
	defer m.Unlock()

	ar := &activeRoom{
		viewers: make([]*websocket.Conn, 0),
	}

	m.activeRooms[id] = ar

	return ar
}

func newActiveRoomManager() *activeRoomManager {
	return &activeRoomManager{
		activeRooms: make(map[uint64]*activeRoom, 0),
	}
}
