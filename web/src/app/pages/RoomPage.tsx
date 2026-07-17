import { useLocation, useParams } from "react-router"
import { useRoomState } from "../../features/room/hooks/useRoomState"
import RoomYtPlayer from "../../features/room/components/RoomYtPlayer"
import { useYtPlayer } from "../../features/room/hooks/useYtPlayer"
import PlayerList from "../../features/room/components/PlayerList"
import JoinRoomModal from "../../features/room/components/JoinRoomModal"
import styles from "./RoomPage.module.scss"
import { useRef, useState } from "react"
import type { WsConn } from "../../features/room/types/ws"
import { createWsHandlers } from "../../features/room/api/ws"
import { useJoinRoom } from "../../features/room/hooks/useJoinRoom"
import { usePlayerSync } from "../../features/room/hooks/usePlayerSync"

function RoomPage() {
  const { roomId } = useParams()
  if (!roomId) {
    return
  }

  const { state } = useLocation()
  const userRole = state as string

  const [roomState, dispatch] = useRoomState()

  const player = useYtPlayer()
  usePlayerSync(player, roomState, userRole)

  const wsConnRef = useRef<WsConn | null>(null)
  const wsMsgHandlers = createWsHandlers(dispatch, player, roomState.playerState.videoId, wsConnRef)

  const joinRoom = useJoinRoom(roomId, wsMsgHandlers)

  const [playerShown, setPlayerShown] = useState(false)
  const onJoin = () => {
    setPlayerShown(true)
  }

  return (
    <div className={styles.page}>
      <main className="main">
        <RoomYtPlayer
          ref={player.playerRef}
          wsConnRef={wsConnRef}
          videoId={roomState.playerState.videoId}
          shown={playerShown}
        />
        <PlayerList
          users={roomState.users}
        />
        <JoinRoomModal
          wsConnRef={wsConnRef}
          joinRoom={joinRoom}
          onJoin={onJoin}
        />
      </main>
    </div>)
}

export default RoomPage
