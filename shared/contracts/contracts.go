package contracts

import "github.com/mgiks/gether/shared/types"

type Contract string

const (
	RoomCmdSetYtVideo   Contract = "room.cmd.set_yt_video"
	RoomCmdPlayYtVideo  Contract = "room.cmd.play_yt_video"
	RoomCmdPauseYtVideo Contract = "room.cmd.pause_yt_video"
	RoomCmdSeekYtVideo  Contract = "room.cmd.seek_yt_video"

	RoomEventUsersUpdated           Contract = "room.event.users_updated"
	RoomEventYtVideoSet             Contract = "room.event.yt_video_set"
	RoomEventYtVideoPlayed          Contract = "room.event.yt_video_played"
	RoomEventYtVideoPaused          Contract = "room.event.yt_video_paused"
	RoomEventYtVideoSeeked          Contract = "room.event.yt_video_seeked"
	RoomEventUserDisconnected       Contract = "room.event.user_disconnected"
	RoomEventYtVideoProgressUpdated Contract = "room.event.yt_video_progress_updated"

	RoomQueryPlayerState Contract = "room.query.player_state"

	RoomInfoPlayerState Contract = "room.info.player_state"
)

type RoomCmdSetYtVideoData struct {
	VideoId string `json:"video_id"`
}

type RoomCmdPlayYtVideoData struct {
	SecondsElapsed float64 `json:"seconds_elapsed"`
}

type RoomCmdPauseYtVideoData struct {
	SecondsElapsed float64 `json:"seconds_elapsed"`
}

type RoomCmdSeekYtVideoData struct {
	SecondToSeekTo float64 `json:"second_to_seek_to"`
}

type RoomEventYtVideoUpdatedData struct {
	VideoId string `json:"video_id"`
}

type RoomEventPlayYtVideoData struct {
	SecondsElapsed float64 `json:"seconds_elapsed"`
}

type RoomEvenYtVideoPausedData struct {
	SecondsElapsed float64 `json:"seconds_elapsed"`
}

type RoomEventYtVideoSeekedData struct {
	SecondToSeekTo float64 `json:"second_to_seek_to"`
}

type RoomEventUsersUpdatedData struct {
	Users []User `json:"users"`
}

type RoomInfoPlayerStateData struct {
	YtVideoId      string               `json:"yt_video_id"`
	PlayState      types.VideoPlayState `json:"play_state"`
	SecondsElapsed float64              `json:"seconds_elapsed"`
}

type User struct {
	Id      string `json:"id"`
	Name    string `json:"name"`
	IsOwner bool   `json:"is_owner"`
}

type RoomEventUserDisconnectedData struct {
	UserId string `json:"user_id"`
}

type RoomEventYtVideoProgressUpdatedData struct {
	SecondsElapsed float64 `json:"seconds_elapsed"`
}
