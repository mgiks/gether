import { useEffect, useRef, useState } from "react"
import { connectToRoom, exampleVideoId, type WsConn, type WsMsgHandlers } from "../api/ws"
import { RoomCmdPlayYtVideo, RoomEventYtVideoPlayed, RoomEventYtVideoUpdated, type RoomEventYtVideoUpdatedData } from "../contracts"
import type { Player } from "../types/types"

export function useRoom(
  roomId: string,
  userId: string,
  role: string,
  player: Player,
) {
  const wsConnRef = useRef<WsConn | null>(null)
  const [videoId, setVideoId] = useState(exampleVideoId)

  const handlers: WsMsgHandlers = new Map()

  handlers.set(RoomEventYtVideoUpdated, (data) => {
    const payload = data as RoomEventYtVideoUpdatedData
    setVideoId(payload.video_id)
  })

  handlers.set(RoomEventYtVideoPlayed, () => {
    player.playVideo()
  })

  const onPlayerPlay = () => {
    wsConnRef.current?.sendJson({
      type: RoomCmdPlayYtVideo,
      data: null,
    })
  }

  useEffect(() => {
    wsConnRef.current = connectToRoom(roomId, userId, role, handlers)

    return () => {
      wsConnRef.current?.close()
      wsConnRef.current = null
    }
  }, [role])

  return { videoId, onPlayerPlay }
}
