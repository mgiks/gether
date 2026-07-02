package roommanager

import (
	"context"
	"sync"
	"time"

	"github.com/mgiks/gether/shared/contracts"
	"github.com/mgiks/gether/shared/messaging"
)

type RoomManager interface {
	NewLiveRoom(roomId, ownerId string, maxViewers int, logger DebugLogger, rmq MessagePublisher) *liveRoom
	GetLiveRoom(roomId string) (room *liveRoom, exists bool)
}

type roomManager struct {
	liveRooms map[string]*liveRoom
	mu        sync.RWMutex
}

const ownerProgressCheckFreq = time.Second * 2

type DebugLogger interface {
	Errorw(msg string, keysAndVals ...any)
	Debugw(msg string, keysAndVals ...any)
}

type MessagePublisher interface {
	PublishWithContext(ctx context.Context, exchange string, routingKey contracts.Contract, msg messaging.Message) error
}

func (m *roomManager) NewLiveRoom(roomId, ownerId string, maxViewers int, logger DebugLogger, msgPublisher MessagePublisher) *liveRoom {
	m.mu.Lock()
	defer m.mu.Unlock()

	vpsCh := make(chan VideoPlayState)

	room := &liveRoom{
		videoPlayState:   VideoUnstarted,
		videoPlayStateCh: vpsCh,
		viewer: &struct {
			ids []string
			mu  sync.RWMutex
		}{
			ids: make([]string, 0, maxViewers),
		},
		msgPublisher: msgPublisher,
		owner: struct {
			id        string
			connected bool
		}{
			id: ownerId,
		},
		logger: logger,
	}

	m.liveRooms[roomId] = room

	go func() {
		ticker := time.NewTicker(ownerProgressCheckFreq)
		ticker.Stop()

		for {
			select {
			case playState := <-vpsCh:
				if playState == VideoPlaying {
					ticker.Reset(ownerProgressCheckFreq)
				} else {
					ticker.Stop()
				}

			case <-ticker.C:
				err := msgPublisher.PublishWithContext(
					context.Background(),
					messaging.RoomExchange,
					contracts.RoomQueryYtVideoProgress,
					messaging.Message{
						Type: contracts.RoomQueryYtVideoProgress,
						Target: messaging.MessageTarget{
							Type: "user",
							Ids:  []string{ownerId},
						},
					},
				)

				if err != nil {
					logger.Errorw("failed to publish message", "err", err)
				}
			}
		}
	}()

	return room
}

func (m *roomManager) GetLiveRoom(roomId string) (room *liveRoom, exists bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	room, exists = m.liveRooms[roomId]
	return
}

func NewRoomManager() *roomManager {
	return &roomManager{
		liveRooms: make(map[string]*liveRoom),
	}
}
