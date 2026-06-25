import { useParams } from "react-router"
import YouTube from "react-youtube"
import { useEffect, useRef, useState } from "react"

type WsMsg = {
  type: string,
  data: any,
}

type SetYTvideEventData = {
  link: string
}

const videoId = "8HBDE-msUjw"
const roomBaseUrl = "ws://localhost:8080/rooms"

function RoomPage() {
  const { roomId } = useParams()

  const [ytVideoID, setYTvideoID] = useState("")
  const playerRef = useRef<any>(null)

  useEffect(() => {
    const wsConn = new WebSocket(`${roomBaseUrl}/${roomId}`)

    wsConn.addEventListener("open", (ev) => {

    })

    wsConn.addEventListener("message", (ev) => {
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
    })

    return wsConn.close()
  }, [])

  return <div>
    <YouTube videoId={ytVideoID}
      onPlay={wsType === "create" ? sendVideoPlayEvent : () => { }}
      onPause={wsType === "create" ? sendVideoPauseEvent : () => { }}
      onReady={(ev) => { playerRef.current = ev.target }}
    />
  </div>
}

export default RoomPage
