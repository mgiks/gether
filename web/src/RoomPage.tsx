import { useLocation } from "react-router"
import YouTube from "react-youtube"
import { getWSconn } from "./ws"
import { useState } from "react"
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
  const wsType = location.state.wsType
  const [ytVideoID, setYTvideoID] = useState("")

  const wsConn = getWSconn("ws://localhost:8080/ws/rooms/0?userID=" + userId)

  if (wsType === "create") {
    wsConn.addEventListener("open", () => {
      wsConn.send(JSON.stringify(
        {
          type: "set_yt_video",
          data: {
            link: videoID
          }
        }
      ))
      setYTvideoID(videoID)
    })
  } else if (wsType === "join") {
    wsConn.addEventListener("message", (ev) => {
      const payload = JSON.parse(ev.data) as WsMsg

      switch (payload.type) {
        case "set_yt_video":
          const data = payload.data as SetYTvideEventData

          console.log("YOUTUBE LINK RECEIVED:", data.link)

          setYTvideoID(data.link)
      }
    })
  }

  return <div>
    <YouTube videoId={ytVideoID} />
  </div>
}

export default RoomPage
