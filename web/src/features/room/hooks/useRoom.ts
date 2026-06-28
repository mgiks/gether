import { useEffect, useRef, useState } from "react"
import { connectToRoom, exampleVideoId, type WsConn, type WsMsgHandlers } from "../api/ws"
import { RoomCmdPauseYtVideo, RoomCmdPlayYtVideo, RoomCmdSeekYtVideo, RoomEventYtVideoPaused, RoomEventYtVideoPlayed, RoomEventYtVideoSeeked, RoomEventYtVideoSet } from "../contracts"
import type { Player, PlayerOnPause, PlayerOnPlay, PlayerOnSeek, Room, UserRole } from "../types/types"

export function useRoom(
  roomId: string,
  userId: string,
  role: UserRole,
  player: Player,
) {
  const wsConnRef = useRef<WsConn | null>(null)
  const [videoId, setVideoId] = useState(exampleVideoId)

  const handlers: WsMsgHandlers = {
    async [RoomEventYtVideoSet](data) {
      setVideoId(data.video_id)
    },
    async [RoomEventYtVideoPlayed](data) {
      await player.playVideo(data.seconds_elapsed)
    },
    async [RoomEventYtVideoPaused](data) {
      await player.pauseVideo(data.seconds_elapsed)
    },
    async [RoomEventYtVideoSeeked](data) {
      player.seekVideo(data.second_to_seek_to)
    }
  }

  const onPlayerPlay: PlayerOnPlay = (secondsElapsed) => {
    wsConnRef.current?.sendJson({
      type: RoomCmdPlayYtVideo,
      data: { seconds_elapsed: secondsElapsed },
    })
  }

  const onPlayerPause: PlayerOnPause = (secondsElapsed) => {
    wsConnRef.current?.sendJson({
      type: RoomCmdPauseYtVideo,
      data: { seconds_elapsed: secondsElapsed },
    })
  }

  const onPlayerSeek: PlayerOnSeek = (toSecond) => {
    wsConnRef.current?.sendJson({
      type: RoomCmdSeekYtVideo,
      data: { second_to_seek_to: toSecond }
    })
  }

  useEffect(() => {
    wsConnRef.current = connectToRoom(roomId, userId, role, handlers)

    return () => {
      wsConnRef.current?.close()
      wsConnRef.current = null
    }
  }, [role])

  let room: Room = {
    videoId,
  }

  if (role === "owner") {
    room.onPlayerPause = onPlayerPause
    room.onPlayerPlay = onPlayerPlay
    room.onPlayerSeek = onPlayerSeek
  }

  return room
}
