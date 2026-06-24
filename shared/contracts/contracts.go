package contracts

type Contract string

const (
	RoomEventViewersUpdated Contract = "room.event.viewers_updated"
	RoomEventYtVideoUpdated Contract = "room.event.yt_video_updated"

	RoomCmdSetYtVideo   Contract = "room.cmd.set_yt_video"
	RoomCmdPlayYtVideo  Contract = "room.cmd.play_yt_video"
	RoomCmdPauseYtVideo Contract = "room.cmd.pause_yt_video"
)

type RoomEventViewersUpdatedData struct {
	ViewerIds []string `json:"viewer_ids"`
}

type RoomEventYtVideoUpdatedData struct {
	VideoId string `json:"video_id"`
}

type RoomCmdSetYtVideoData struct {
	VideoId string `json:"video_id"`
}
