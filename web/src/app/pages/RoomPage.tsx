import { useLocation, useParams } from "react-router"
import { useRoom } from "../../features/room/hooks/useRoom"
import RoomYtPlayer from "../../features/room/components/RoomYtPlayer"
import type { RoomRouteState } from "../routes/room"
import { useYtPlayer } from "../../features/room/hooks/useYtPlayer"
import PlayerList from "../../features/room/components/PlayerList"

function RoomPage() {
  const { roomId } = useParams()
  if (!roomId) {
    return
  }

  const location = useLocation()
  const { userRole, userId } = location.state as RoomRouteState || {}

  const player = useYtPlayer()
  const room = useRoom(roomId, userId, userRole, player)

  return <div className="room-page">
    <div>{userRole}</div>
    <RoomYtPlayer
      ref={player.playerRef}
      videoId={room.videoId}
      onPlay={room.onPlayerPlay}
      onPause={room.onPlayerPause}
      onSeek={room.onPlayerSeek}
    />
    <PlayerList
      userName={userId}
      ownerName={room.ownerName}
      viewerNames={room.viewerNames}
    />
  </div>
}

export default RoomPage
