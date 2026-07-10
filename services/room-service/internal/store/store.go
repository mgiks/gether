package store

import (
	"context"

	"github.com/mgiks/gether/shared/proto/room"
)

type RoomRepository interface {
	CreateRoom(context.Context, *Room) error
	GetRoomByID(ctx context.Context, id string) (Room, error)
}

type Room struct {
	Id         string `json:"id"`
	OwnerId    string `json:"owner_id"`
	MaxViewers int    `json:"max_viewers"`
	RoomCode   string `json:"room_code"`
	CreatedAt  string `json:"created_at"`
}

func (r Room) ToProto() *room.Room {
	return &room.Room{
		Id:         r.Id,
		OwnerId:    r.OwnerId,
		MaxViewers: int32(r.MaxViewers),
		RoomCode:   r.RoomCode,
		CreatedAt:  r.CreatedAt,
	}
}
