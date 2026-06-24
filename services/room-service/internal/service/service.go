package service

import (
	"context"
	"fmt"
	"sync"

	"github.com/mgiks/gether/services/room-service/internal/store"
)

type Service interface {
	CreateRoom(ctx context.Context, ownerId uint64, maxViewers uint32) (*store.Room, error)
	JoinRoom(ctx context.Context, roomId, userId uint64) (updatedViewerIdsSlice []uint64, err error)
}

type service struct {
	repo      store.RoomRepository
	liveRooms *struct {
		rooms map[uint64]*LiveRoom
		mu    sync.Mutex
	}
}

type LiveRoom struct {
	ownerId uint64
	viewers []uint64
}

func (s service) CreateRoom(ctx context.Context, ownerId uint64, maxViewers uint32) (*store.Room, error) {
	room := &store.Room{
		OwnerId:    ownerId,
		MaxViewers: maxViewers,
	}

	if err := s.repo.CreateRoom(ctx, room); err != nil {
		return nil, err
	}

	return room, nil
}

func (s service) JoinRoom(ctx context.Context, roomId, userId uint64) ([]uint64, error) {
	s.liveRooms.mu.Lock()
	defer s.liveRooms.mu.Unlock()

	if _, exists := s.liveRooms.rooms[roomId]; !exists {
		room, err := s.repo.GetRoomByID(ctx, roomId)
		if err != nil {
			return nil, fmt.Errorf("failed to get room by id '%v': %w", roomId, err)
		}

		s.liveRooms.rooms[room.Id] = &LiveRoom{
			ownerId: room.OwnerId,
			viewers: make([]uint64, 0),
		}
	}

	room := s.liveRooms.rooms[roomId]
	room.viewers = append(room.viewers, userId)

	return room.viewers, nil
}

func NewService(repo store.RoomRepository) service {
	return service{
		repo: repo,
		liveRooms: &struct {
			rooms map[uint64]*LiveRoom
			mu    sync.Mutex
		}{
			rooms: make(map[uint64]*LiveRoom),
		}}
}
