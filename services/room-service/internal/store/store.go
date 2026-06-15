package store

import "context"

type RoomRepository interface {
	CreateRoom(context.Context, *Room) error
	GetRoomByID(ctx context.Context, id uint64) (Room, error)
}

type Room struct {
	ID         uint64 `json:"id"`
	OwnerID    uint64 `json:"owner_id"`
	MaxViewers uint64 `json:"max_viewers"`
	RoomCode   string `json:"room_code"`
}
