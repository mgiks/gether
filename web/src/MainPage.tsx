import { useNavigate, type NavigateFunction } from "react-router"
import "./MainPage.css"

function MainPage() {
  const navigate = useNavigate()

  return (
    <div className="app">
      <button onClick={newCreateRoomHandler(navigate)}>
        Create room
      </button>
      <button onClick={newJoinRoomHandler(navigate)}>
        Join room
      </button>
    </ div>
  )
}

export type YTstate = {
  userId: string
  wsType: "create" | "join"
}

function newCreateRoomHandler(navigate: NavigateFunction) {
  return async () => {
    await fetch("http://localhost:8080/api/rooms", {
      method: "POST",
      body: JSON.stringify({
        owner_id: 1,
        max_viewers: 2,
      })
    })

    const state: YTstate = {
      userId: "1",
      wsType: "create"
    }

    navigate("/room", {
      state: state
    })
  }
}

function newJoinRoomHandler(navigate: NavigateFunction) {
  return () => {
    const state: YTstate = {
      userId: "2",
      wsType: "join"
    }

    navigate("/room", {
      state: state
    })
  }
}

export default MainPage
