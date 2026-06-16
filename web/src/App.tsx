import "./App.css"

function App() {
  return (
    <div className="app">
      <button onClick={createRoomHandler}>
        Create room
      </button>
      <button onClick={joinRoomHandler}>
        Join room
      </button>
    </ div>
  )
}

let room: null | Room = null

type WsMsg = {
  type: string,
  data: any,
}

type SetYTvideEventData = {
  link: string
}

type Room = {
  id: string
  owner_id: string
  max_viewers: string
  room_code: string
}

async function createRoomHandler() {
  const resp = await fetch("http://localhost:8080/api/rooms", {
    method: "POST",
    body: JSON.stringify({
      owner_id: 1,
      max_viewers: 2,
    })
  })
  const body = await resp.json()
  room = body as Room

  const wsConn = new WebSocket("ws://localhost:8080/ws/rooms/0" + "?userID=1")
  wsConn.addEventListener("open", () => {
    setTimeout(() =>
      wsConn.send(JSON.stringify(
        {
          type: "set_yt_video",
          data: {
            link: "https://youtu.be/bHIhgxav9LY?si=-CARGPHVmcmipVSY"
          }
        }
      )), 5000
    )
  })
}

async function joinRoomHandler() {
  const wsConn = new WebSocket("ws://localhost:8080/ws/rooms/0" + "?userID=2")

  wsConn.addEventListener("message", (ev) => {
    const payload = JSON.parse(ev.data) as WsMsg

    switch (payload.type) {
      case "set_yt_video":
        const data = payload.data as SetYTvideEventData
        console.log("YOUTUBE LINK RECEIVED:", data.link)
    }
  })
}

export default App
