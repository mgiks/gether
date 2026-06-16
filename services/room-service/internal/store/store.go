package store

import (
	"context"

	"github.com/mgiks/gether/shared/models"
)

type RoomRepository interface {
	CreateRoom(context.Context, *models.Room) error
	GetRoomByID(ctx context.Context, id uint64) (models.Room, error)
}
