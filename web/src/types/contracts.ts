export const backendEndpoints = {
  API_ROOMS: "/rooms",
  WS_ROOMS: "/rooms",
} as const

type BackendEndpoints = (typeof backendEndpoints)[keyof typeof backendEndpoints]

export type { BackendEndpoints }

export const RoomCmdSetYtVideo = "room.cmd.set_yt_video"
export type RoomCmdSetYtVideoData = {
  video_id: string
}

export const RoomEventYtVideoUpdated = "room.event.yt_video_updated"
export type RoomEventYtVideoUpdatedData = {
  video_id: string
}

export type RoomContracts = (typeof RoomCmdSetYtVideo) | (typeof RoomEventYtVideoUpdated)
