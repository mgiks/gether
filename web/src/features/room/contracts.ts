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
export type RoomCmdPlayYtVideoData = null

export const RoomEventYtVideoUpdated = "room.event.yt_video_updated"
export type RoomEventYtVideoUpdatedType = typeof RoomEventYtVideoUpdated
export type RoomEventYtVideoUpdatedData = {
  video_id: string
}

export const RoomEventYtVideoPaused = "room.event.yt_video_paused"
export type RoomEventYtVideoPausedType = typeof RoomEventYtVideoPaused
export type RoomEvenYtVideoPausedData = {
  seconds_elapsed: number
}

export const RoomEventYtVideoPlayed = "room.event.yt_video_played"
export type RoomEventYtVideoPlayedType = typeof RoomEventYtVideoPlayed
export type RoomEventYtVideoPlayedData = null

export type RoomEvents = {
  [RoomEventYtVideoUpdated]: RoomEventYtVideoUpdatedData
  [RoomEventYtVideoPlayed]: RoomEventYtVideoPlayedData,
  [RoomEventYtVideoPaused]: RoomEvenYtVideoPausedData,
}

export type RoomCommands = {
  [RoomCmdSetYtVideo]: RoomCmdSetYtVideoData,
  [RoomCmdPlayYtVideo]: RoomCmdPlayYtVideoData,
  [RoomCmdPauseYtVideo]: RoomCmdPauseYtVideoData,
}


