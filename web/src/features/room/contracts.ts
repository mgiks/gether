export const RoomCmdSetYtVideo = "room.cmd.set_yt_video"
export type RoomCmdSetYtVideoData = {
  video_id: string
}

export const RoomEventYtVideoUpdated = "room.event.yt_video_updated"
export type RoomEventYtVideoUpdatedData = {
  video_id: string
}

export const RoomCmdPlayYtVideo = "room.cmd.play_yt_video"

export const RoomEventYtVideoPlayed = "room.event.yt_video_played"

export type RoomContracts = (typeof RoomCmdSetYtVideo) | (typeof RoomCmdPlayYtVideo) | (typeof RoomEventYtVideoUpdated) | (typeof RoomEventYtVideoPlayed)
export type RoomMsgData = RoomCmdSetYtVideoData | RoomEventYtVideoUpdatedData | null
