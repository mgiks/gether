import { useEffect, useRef, useState } from "react"
import { connectToRoom, exampleVideoId, type WsConn, type WsMsgHandlers } from "../api/ws"
import { RoomCmdPauseYtVideo, RoomCmdPlayYtVideo, RoomEventYtVideoPaused, RoomEventYtVideoPlayed, RoomEventYtVideoUpdated } from "../contracts"
import type { Player, PlayerOnPause, PlayerOnPlay } from "../types/types"

export function useRoom(
  roomId: string,
  userId: string,
  role: string,
  player: Player,
) {
  const wsConnRef = useRef<WsConn | null>(null)
  const [videoId, setVideoId] = useState(exampleVideoId)

  const handlers: WsMsgHandlers = {
    [RoomEventYtVideoUpdated](data) {
      setVideoId(data.video_id)
    },
    [RoomEventYtVideoPlayed]() {
      player.playVideo()
    },
    [RoomEventYtVideoPaused](data) {
      player.pauseVideo(data.seconds_elapsed)
    }
  }

  const onPlayerPlay: PlayerOnPlay = () => {
    wsConnRef.current?.sendJson({
      type: RoomCmdPlayYtVideo,
      data: null,
    })
  }

  const onPlayerPause: PlayerOnPause = (secondsElapsed) => {
    wsConnRef.current?.sendJson({
      type: RoomCmdPauseYtVideo,
      data: { seconds_elapsed: secondsElapsed },
    })
  }

  useEffect(() => {
    wsConnRef.current = connectToRoom(roomId, userId, role, handlers)

    return () => {
      wsConnRef.current?.close()
      wsConnRef.current = null
    }
  }, [role])

  return { videoId, onPlayerPlay, onPlayerPause }
}
