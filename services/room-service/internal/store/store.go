package store

import "context"

type RoomRepository interface {
	CreateRoom(context.Context, *Room) error
}

type Room struct {
	ID         uint64 `json:"id"`
	OwnerID    uint64 `json:"owner_id"`
	MaxViewers uint64 `json:"max_viewers"`
	RoomCode   []byte `json:"room_code"`
}
