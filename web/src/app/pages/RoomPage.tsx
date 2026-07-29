import { useParams } from "react-router";
import YtPlayer from "../../features/room/components/YtPlayer";
import UserList from "../../features/room/components/UserList";
import JoinRoomModal from "../../features/room/components/JoinRoomModal";
import styles from "./RoomPage.module.scss";
import { useEffect, useRef, useState } from "react";
import { usePlayerSync } from "../../features/room/hooks/usePlayerSync";
import type YouTube from "react-youtube";
import { ytPlayer } from "../../features/room/utils/ytPlayer";
import { useWs } from "../../features/room/hooks/useWs";

function RoomPage() {
  const { roomId } = useParams();
  const ytPlayerRef = useRef<YouTube | null>(null);
  const [playerShown, setPlayerShown] = useState(false);
  const { closeWsConn } = useWs();

  usePlayerSync(ytPlayer(ytPlayerRef));

  useEffect(() => {
    return closeWsConn;
  }, []);

  return (
    roomId && (
      <div className={styles.page}>
        <main className="main">
          <YtPlayer ref={ytPlayerRef} shown={playerShown} />
          <UserList />
          <JoinRoomModal roomId={roomId} onJoin={() => setPlayerShown(true)} />
        </main>
      </div>
    )
  );
}

export default RoomPage;
