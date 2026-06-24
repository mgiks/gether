package contracts

type Contract string

const (
	RoomEventViewersUpdated Contract = "room.event.viewers_updated"
	RoomCmdYtVideoSet       Contract = "room.cmd.yt_video_set"
	RoomCmdYtVideoPlay      Contract = "room.cmd.yt_video_play"
	RoomCmdYtVideoPause     Contract = "room.cmd.yt_video_pause"
)

type RoomEventViewersUpdatedData struct {
	ViewerIds []uint64 `json:"viewer_ids"`
}

type RoomCmdVideoSetData struct {
	VideoId string `json:"video_id"`
}
