import { useEffect, useRef, useState } from "react"
import { connectToRoom, exampleVideoId, type WsMsgHandlers } from "../api/ws"
import { RoomEventYtVideoUpdated, type RoomEventYtVideoUpdatedData } from "../contracts"

export function useRoom(roomId: string, userId: string, role: string) {
  const wsConnRef = useRef<WebSocket | null>(null)
  const [videoId, setVideoId] = useState(exampleVideoId)

  const handlers: WsMsgHandlers = new Map()
  handlers.set(RoomEventYtVideoUpdated, (data: RoomEventYtVideoUpdatedData) => {
    setVideoId(data.video_id)
  })

  useEffect(() => {
    wsConnRef.current = connectToRoom(roomId, userId, role, handlers)

    return () => {
      wsConnRef.current?.close()
      wsConnRef.current = null
    }
  }, [role])

  return { videoId: videoId }
}
