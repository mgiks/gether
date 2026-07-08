import "./MainPage.scss"
import { useCreateRoom } from "../../features/room/hooks/useCreateRoom"

function MainPage() {
  const createRoomHandler = useCreateRoom()

  return (
    <div className="main-page">
      <button onClick={createRoomHandler}>
        Create room
      </button>
    </div>
  )
}

export default MainPage
