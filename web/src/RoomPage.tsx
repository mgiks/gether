import { useLocation } from "react-router"
import YouTube from "react-youtube"
import { getWSconn } from "./ws"
import { useEffect, useRef, useState } from "react"
import type { YTstate } from "./MainPage"


type WsMsg = {
  type: string,
  data: any,
}

type SetYTvideEventData = {
  link: string
}

const videoID = "8HBDE-msUjw"

function RoomPage() {
  const location = useLocation()
  const state = location.state as YTstate
  const userId = state.userId
  const wsType = state.wsType
  const [ytVideoID, setYTvideoID] = useState("")

  const playerRef = useRef<any>(null)

  const wsConn = useRef(getWSconn("ws://localhost:8080/ws/rooms/0?userID=" + userId))

  function sendVideoPlayEvent() {
    const msg: WsMsg = {
      type: "play_video",
      data: null,
    }
    wsConn.current.send(JSON.stringify(msg))
  }

  function sendVideoPauseEvent() {
    const msg: WsMsg = {
      type: "pause_video",
      data: null,
    }
    wsConn.current.send(JSON.stringify(msg))
  }

  useEffect(() => {
    const wsConn = getWSconn("ws://localhost:8080/ws/rooms/0?userID=" + userId)

    if (wsType === "create") {
      const handleOpen = () => {
        wsConn.send(JSON.stringify({
          type: "set_yt_video",
          data: { link: videoID }
        }))
        setYTvideoID(videoID)
      }
      wsConn.addEventListener("open", handleOpen)

      // Cleanup listener if component unmounts
      return () => wsConn.removeEventListener("open", handleOpen)

    } else if (wsType === "join") {
      wsConn.onmessage = (ev) => {
        const payload = JSON.parse(ev.data) as WsMsg

        switch (payload.type) {
          case "set_yt_video": {
            const data = payload.data as SetYTvideEventData
            console.log("YOUTUBE LINK RECEIVED:", data.link)
            setYTvideoID(data.link)
            break
          }
          case "play_video": {
            if (playerRef.current) {
              playerRef.current.playVideo()
            } else {
              console.log("player is not ready yet")
            }
            break
          }
          case "pause_video": {
            if (playerRef.current) {
              playerRef.current.pauseVideo()
            } else {
              console.log("player is not ready yet")
            }
          }
        }
      }

      return () => {
        wsConn.onmessage = null
      }
    }
  }, [userId, wsType])

  return <div>
    <YouTube videoId={ytVideoID}
      onPlay={wsType === "create" ? sendVideoPlayEvent : () => { }}
      onPause={wsType === "create" ? sendVideoPauseEvent : () => { }}
      onReady={(ev) => { playerRef.current = ev.target }}
    />
  </div>
}

export default RoomPage
