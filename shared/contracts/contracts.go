package contracts

type Contract string

const (
	RoomCmdYtVideoSet   Contract = "room.cmd.yt_video_set"
	RoomCmdYtVideoPlay  Contract = "room.cmd.yt_video_play"
	RoomCmdYtVideoPause Contract = "room.cmd.yt_video_pause"
)

type RoomCmdVideoSetData struct {
	VideoId string `json:"video_id"`
}
