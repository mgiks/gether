import { useLocation, useParams } from "react-router"
import YouTube, { type YouTubeProps } from "react-youtube"
import { useEffect, useRef, useState } from "react"
import { backendEndpoints, RoomCmdSetYtVideo, RoomEventYtVideoUpdated, type RoomContracts, type RoomEventYtVideoUpdatedData, } from "../../types/contracts"
import { BACKEND_WS_URL } from "../../consts"
import type { RoomPageLocationState } from "./types/types"

type WsMsg = {
  type: RoomContracts,
  data: any,
}

const videoId = "8HBDE-msUjw"
const roomBaseUrl = `${BACKEND_WS_URL}${backendEndpoints.WS_ROOMS}`

function RoomPage() {
  const location = useLocation()

  const { roomId } = useParams()

  const { userRole: ur } = location.state as RoomPageLocationState || {}
  const [userRole] = useState(ur)

  const playerRef = useRef<any>(null)
  const wsConnRef = useRef<WebSocket | null>(null)

  useEffect(() => {
    wsConnRef.current = new WebSocket(`${roomBaseUrl}/${roomId}?userId=${Math.floor(Math.random() * 100)}`)
    const wsConn = wsConnRef.current

    if (userRole == "owner") {
      wsConn.addEventListener("open", () => {
        const msg: WsMsg = {
          type: RoomCmdSetYtVideo,
          data: {
            video_id: videoId,
          }
        }

        const payload = JSON.stringify(msg)
        wsConn.send(payload)
      })
    }

    wsConn.addEventListener("message", (ev) => {
      const payload = JSON.parse(ev.data) as WsMsg

      switch (payload.type) {
        case RoomEventYtVideoUpdated:
          const data = payload.data as RoomEventYtVideoUpdatedData

          playerRef.current?.cueVideoById(data.video_id, 0)
          break;
      }
    })

    return () => {
      wsConn.close()
      wsConnRef.current = null
    }
  }, [userRole])

  const sendVideoPlayEvent = () => {
  }

  const sendVideoPauseEvent = () => {
  }

  const opts: YouTubeProps['opts'] = {
    height: '500',
    width: "500",
    playerVars: {
      autoplay: 0,
    }
  }

  return <div>
    <YouTube
      onPlay={sendVideoPlayEvent}
      onPause={sendVideoPauseEvent}
      onReady={(ev) => { playerRef.current = ev.target }}
      opts={opts}
    />
  </div>
}

export default RoomPage
