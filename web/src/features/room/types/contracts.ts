import type { User } from "./user"

export const RoomCmdSetYtVideo = "room.cmd.set_yt_video"
export type RoomCmdSetYtVideoType = typeof RoomCmdSetYtVideo
export type RoomCmdSetYtVideoData = {
  video_id: string
}

export const RoomCmdPauseYtVideo = "room.cmd.pause_yt_video"
export type RoomCmdPauseYtVideoType = typeof RoomCmdPauseYtVideo
export type RoomCmdPauseYtVideoData = {
  seconds_elapsed: number
}

export const RoomCmdPlayYtVideo = "room.cmd.play_yt_video"
export type RoomCmdPlayYtVideoType = typeof RoomCmdPlayYtVideo
export type RoomCmdPlayYtVideoData = {
  seconds_elapsed: number
}

export const RoomCmdSeekYtVideo = "room.cmd.seek_yt_video"
export type RoomCmdSeekYtVideoType = typeof RoomCmdSeekYtVideo
export type RoomCmdSeekYtVideoData = {
  second_to_seek_to: number
}

export const RoomEventYtVideoSet = "room.event.yt_video_set"
export type RoomEventYtVideoSetType = typeof RoomEventYtVideoSet
export type RoomEventYtVideoSetData = {
  video_id: string
}

export const RoomEventYtVideoPaused = "room.event.yt_video_paused"
export type RoomEventYtVideoPausedType = typeof RoomEventYtVideoPaused
export type RoomEvenYtVideoPausedData = {
  seconds_elapsed: number
}

export const RoomEventYtVideoPlayed = "room.event.yt_video_played"
export type RoomEventYtVideoPlayedType = typeof RoomEventYtVideoPlayed
export type RoomEventYtVideoPlayedData = {
  seconds_elapsed: number
}

export const RoomEventYtVideoSeeked = "room.event.yt_video_seeked"
export type RoomEventYtVideoSeekedType = typeof RoomEventYtVideoSeeked
export type RoomEventYtVideoSeekedData = {
  second_to_seek_to: number
}

export const RoomEventYtVideoProgressUpdated = "room.event.yt_video_progress_updated"
export type RoomEventYtVideoProgressUpdatedType = typeof RoomEventYtVideoProgressUpdated
export type RoomEventYtVideoProgressUpdatedData = {
  seconds_elapsed: number
}

export const RoomQueryYtVideoProgress = "room.query.yt_video_progress"
export type RoomQueryYtVideoProgressType = typeof RoomQueryYtVideoProgress
export type RoomQueryYtVideoProgressData = null

export const RoomStateYtVideoProgress = "room.state.yt_video_progress"
export type RoomStateYtVideoProgressType = typeof RoomStateYtVideoProgress
export type RoomStateYtVideoProgressData = {
  seconds_elapsed: number
}

export const RoomEventUsersUpdated = "room.event.users_updated"
export type RoomEventUsersUpdatedType = typeof RoomEventUsersUpdated
export type RoomEventUsersUpdatedData = {
  users: User[]
}

export type RoomOutgoing = {
  [RoomCmdSetYtVideo]: RoomCmdSetYtVideoData,
  [RoomCmdPlayYtVideo]: RoomCmdPlayYtVideoData,
  [RoomCmdPauseYtVideo]: RoomCmdPauseYtVideoData,
  [RoomCmdSeekYtVideo]: RoomCmdSeekYtVideoData,
  [RoomStateYtVideoProgress]: RoomStateYtVideoProgressData,
}

export type RoomIncoming = {
  [RoomEventYtVideoSet]: RoomEventYtVideoSetData
  [RoomEventYtVideoPlayed]: RoomEventYtVideoPlayedData,
  [RoomEventYtVideoPaused]: RoomEvenYtVideoPausedData,
  [RoomEventYtVideoSeeked]: RoomEventYtVideoSeekedData,
  // [RoomEventYtVideoProgressUpdated]: RoomEventYtVideoProgressUpdatedData,
  [RoomEventUsersUpdated]: RoomEventUsersUpdatedData,
  [RoomQueryYtVideoProgress]: RoomQueryYtVideoProgressData,
}
