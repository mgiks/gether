package contracts

type Contract string

const (
	RoomCmdSetYtVideo   Contract = "room.cmd.set_yt_video"
	RoomCmdPlayYtVideo  Contract = "room.cmd.play_yt_video"
	RoomCmdPauseYtVideo Contract = "room.cmd.pause_yt_video"

	RoomEventUsersUpdated   Contract = "room.event.users_updated"
	RoomEventYtVideoUpdated Contract = "room.event.yt_video_updated"
	RoomEventYtVideoPlayed  Contract = "room.event.yt_video_played"
	RoomEventYtVideoPaused  Contract = "room.event.yt_video_paused"
)

type RoomCmdSetYtVideoData struct {
	VideoId string `json:"video_id"`
}

type RoomEventYtVideoUpdatedData struct {
	VideoId string `json:"video_id"`
}

type RoomCmdPauseYtVideoData struct {
	SecondsElapsed float64 `json:"seconds_elapsed"`
}

type RoomEvenYtVideoPausedData struct {
	SecondsElapsed float64 `json:"seconds_elapsed"`
}

type RoomEventUsersUpdatedData struct {
	UserIds []string `json:"user_ids"`
}
