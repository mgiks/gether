package store

import (
	"context"

	roomPb "github.com/mgiks/gether/shared/proto/room"
)

type Store interface {
	Room() RoomRepository
	ChatMessage() ChatMessageRepository
}

type RoomRepository interface {
	Create(context.Context, *Room) error
	GetByID(ctx context.Context, id string) (Room, error)
}

type Room struct {
	Id         string `json:"id"`
	OwnerId    string `json:"owner_id"`
	MaxViewers int    `json:"max_viewers"`
	RoomCode   string `json:"room_code"`
	CreatedAt  string `json:"created_at"`
}

func (r Room) ToProto() *roomPb.Room {
	return &roomPb.Room{
		Id:         r.Id,
		OwnerId:    r.OwnerId,
		MaxViewers: int32(r.MaxViewers),
		RoomCode:   r.RoomCode,
		CreatedAt:  r.CreatedAt,
	}
}

type ChatMessageRepository interface {
	Create(context.Context, *ChatMessage) error
	GetByRoomId(ctx context.Context, roomId string) ([]*ChatMessage, error)
}

type ChatMessage struct {
	Id        int64  `json:"id"`
	UserId    string `json:"user_id"`
	RoomId    string `json:"room_id"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

func (m ChatMessage) ToProto() *roomPb.ChatMessage {
	return &roomPb.ChatMessage{
		Id:        m.Id,
		UserId:    m.UserId,
		RoomId:    m.RoomId,
		Content:   m.Content,
		CreatedAt: m.CreatedAt,
	}
}
