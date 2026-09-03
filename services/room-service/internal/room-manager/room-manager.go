package roommanager

import (
	"sync"

	"github.com/mgiks/gether/shared/messaging"
	videoplaystate "github.com/mgiks/gether/shared/video-play-state"
)

type RoomManager interface {
	NewLiveRoom(roomId, ownerId string, maxViewers int, logger DebugLogger, msgPublisher messaging.MessagePublisher) *liveRoom
	GetLiveRoom(roomId string) (room *liveRoom, exists bool)
	DeleteLiveRoom(roomId string)
}

type roomManager struct {
	liveRooms map[string]*liveRoom
	mu        sync.RWMutex
}

type DebugLogger interface {
	Errorw(msg string, keysAndVals ...any)
	Debugw(msg string, keysAndVals ...any)
}

func (m *roomManager) NewLiveRoom(roomId, ownerId string, maxViewers int, logger DebugLogger, msgPublisher messaging.MessagePublisher) *liveRoom {
	m.mu.Lock()
	defer m.mu.Unlock()

	const exampleVideoId = "8HBDE-msUjw"

	room := &liveRoom{
		videoState: &videoState{
			videoPlayState: videoplaystate.VideoUnstarted,
			videoId:        exampleVideoId,
		},
		usersState: &usersState{
			ownerUserId: ownerId,
			users:       make(map[string]*user),
		},
		msgPublisher: msgPublisher,
		logger:       logger,
	}

	m.liveRooms[roomId] = room

	return room
}

func (m *roomManager) GetLiveRoom(roomId string) (room *liveRoom, exists bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	room, exists = m.liveRooms[roomId]
	return
}

func (m *roomManager) DeleteLiveRoom(roomId string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.liveRooms, roomId)
}

func NewRoomManager() *roomManager {
	return &roomManager{
		liveRooms: make(map[string]*liveRoom),
	}
}
