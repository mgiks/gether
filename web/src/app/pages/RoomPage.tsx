import { useLocation, useParams } from "react-router"
import { useRoom } from "../../features/room/hooks/useRoom"
import RoomPlayer from "../../features/room/components/RoomPlayer"
import type { RoomRouteState } from "../routes/room"

function RoomPage() {
  const { roomId } = useParams()
  if (!roomId) {
    return
  }

  const location = useLocation()
  const { userRole } = location.state as RoomRouteState || {}

  const room = useRoom(roomId, Math.floor(Math.random() * 100).toString(), userRole)

  return <div className="room-page">
    <RoomPlayer videoId={room.videoId} />
  </div>
}

export default RoomPage
