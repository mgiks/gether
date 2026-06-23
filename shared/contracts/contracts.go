package contracts

type Contract string

const (
	RoomEventViewerJoined Contract = "room.event.user_joined"
	RoomCmdYtVideoSet     Contract = "room.cmd.yt_video_set"
	RoomCmdYtVideoPlay    Contract = "room.cmd.yt_video_play"
	RoomCmdYtVideoPause   Contract = "room.cmd.yt_video_pause"
)

type RoomEventViewerJoinedData struct {
	UserId uint64 `json:"user_id"`
}

type RoomCmdVideoSetData struct {
	VideoId string `json:"video_id"`
}
