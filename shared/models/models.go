package models

type Room struct {
	ID         uint64 `json:"id"`
	OwnerID    uint64 `json:"owner_id"`
	MaxViewers uint8  `json:"max_viewers"`
	RoomCode   string `json:"room_code"`
}
