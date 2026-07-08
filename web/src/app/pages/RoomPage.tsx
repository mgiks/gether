import { useLocation, useParams } from "react-router"
import { useRoom } from "../../features/room/hooks/useRoom"
import RoomYtPlayer from "../../features/room/components/RoomYtPlayer"
import type { RoomRouteState } from "../routes/room"
import { useYtPlayer } from "../../features/room/hooks/useYtPlayer"
import PlayerList from "../../features/room/components/PlayerList"
import JoinRoomModal from "../../features/room/components/JoinRoomModal"
import { useJoinRoom } from "../../features/room/hooks/useJoinRoom"
import type { User } from "../../features/room/types/types"

function RoomPage() {
  const { roomId } = useParams()
  if (!roomId) {
    return
  }

  const location = useLocation()
  const { userRole } = location.state as RoomRouteState || {}

  const player = useYtPlayer()

  const user: User = {
    role: userRole
  }
  const room = useRoom(roomId, user, player)

  const joinRoomHandler = useJoinRoom()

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
      userName={"1"}
      ownerName={room.ownerName}
      viewerNames={room.viewerNames}
    />
    <JoinRoomModal
      onSubmit={joinRoomHandler}
      defaultInputValue="userName"
    />
  </div>
}

export default RoomPage
