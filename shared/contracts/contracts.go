package contracts

import (
	userrole "github.com/mgiks/gether/shared/user-role"
	videoplaystate "github.com/mgiks/gether/shared/video-play-state"
)

type Contract string

const (
	RoomCmdSetYtVideo   Contract = "room.cmd.set_yt_video"
	RoomCmdPlayYtVideo  Contract = "room.cmd.play_yt_video"
	RoomCmdPauseYtVideo Contract = "room.cmd.pause_yt_video"
	RoomCmdSeekYtVideo  Contract = "room.cmd.seek_yt_video"
	RoomCmdEndYtVideo   Contract = "room.cmd.end_yt_video"

	RoomEventYtVideoSet           Contract = "room.event.yt_video_set"
	RoomEventYtVideoPlayed        Contract = "room.event.yt_video_played"
	RoomEventYtVideoPaused        Contract = "room.event.yt_video_paused"
	RoomEventYtVideoSeeked        Contract = "room.event.yt_video_seeked"
	RoomEventYtVideoEnded         Contract = "room.event.yt_video_ended"
	RoomEventPlayerStateChanged   Contract = "room.event.player_state_changed"
	RoomEventChatMessagesReceived Contract = "room.event.chat_messages_received"
	RoomEventUsersUpdated         Contract = "room.event.users_updated"
	RoomEventUserDisconnected     Contract = "room.event.user_disconnected"

	RoomRequestPlayerState  Contract = "room.request.player_state"
	RoomResponsePlayerState Contract = "room.response.player_state"

	RoomRequestPing  Contract = "room.request.ping"
	RoomResponsePong Contract = "room.response.pong"
)

const (
	EmailCmdSendRegistrationCode Contract = "email.cmd.send_registration_code"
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

type RoomCmdEndYtVideoData struct {
	SecondsElapsed float64 `json:"seconds_elapsed"`
}

type RoomCmdSeekYtVideoData struct {
	SecondToSeekTo float64 `json:"second_to_seek_to"`
}

type RoomEventYtVideoSetData struct {
	VideoId string `json:"video_id"`
}

type RoomEventYtVideoPlayedData struct {
	SecondsElapsed float64 `json:"seconds_elapsed"`
}

type RoomEvenYtVideoPausedData struct {
	SecondsElapsed float64 `json:"seconds_elapsed"`
}

type RoomEventYtVideoEndedData struct {
	SecondsElapsed float64 `json:"seconds_elapsed"`
}

type RoomEventYtVideoSeekedData struct {
	SecondToSeekTo float64 `json:"second_to_seek_to"`
}

type RoomEventChatMessagesReceivedData struct {
	Messages []ChatMsg `json:"messages"`
}

type RoomEventUsersUpdatedData struct {
	Users []User `json:"users"`
}

type RoomEventUserDisconnectedData struct {
	UserId string `json:"user_id"`
}

type RoomEventPlayerStateChangedData struct {
	YtVideoId      string                        `json:"yt_video_id"`
	PlayState      videoplaystate.VideoPlayState `json:"play_state"`
	SecondsElapsed float64                       `json:"seconds_elapsed"`
}

type RoomRequestPingData struct {
	Timestamp string `json:"timestamp"`
}

type RoomResponsePongData struct {
	Timestamp string `json:"timestamp"`
}

type RoomResponsePlayerStateData struct {
	YtVideoId      string                        `json:"yt_video_id"`
	PlayState      videoplaystate.VideoPlayState `json:"play_state"`
	SecondsElapsed float64                       `json:"seconds_elapsed"`
}

type EmailCmdSendRegistrationCodeData struct {
	ToEmail string `json:"to_email"`
	Code    string `json:"code"`
}

type User struct {
	Id        string            `json:"id"`
	Name      string            `json:"name"`
	Role      userrole.UserRole `json:"role"`
	Connected bool              `json:"connected"`
}

type ChatMsg struct {
	UserId  string `json:"user_id"`
	Content string `json:"content"`
	SentAt  string `json:"sent_at"`
}
