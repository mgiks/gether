export const RoomCmdSetYtVideo = "room.cmd.set_yt_video"
export type RoomCmdSetYtVideoData = {
  video_id: string
}

export const RoomEventYtVideoUpdated = "room.event.yt_video_updated"
export type RoomEventYtVideoUpdatedData = {
  video_id: string
}

export type RoomContracts = (typeof RoomCmdSetYtVideo) | (typeof RoomEventYtVideoUpdated)
export type RoomMsgData = RoomCmdSetYtVideoData | RoomEventYtVideoUpdatedData
