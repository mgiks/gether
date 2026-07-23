import { useParams } from "react-router";
import YtPlayer from "../../features/room/components/YtPlayer";
import UserList from "../../features/room/components/UserList";
import JoinRoomModal from "../../features/room/components/JoinRoomModal";
import styles from "./RoomPage.module.scss";
import { useState } from "react";

function RoomPage() {
  const { roomId } = useParams();
  const [playerShown, setPlayerShown] = useState(false);

  return (
    roomId && (
      <div className={styles.page}>
        <main className="main">
          <YtPlayer shown={playerShown} />
          <UserList />
          <JoinRoomModal roomId={roomId} onJoin={() => setPlayerShown(true)} />
        </main>
      </div>
    )
  );
}

export default RoomPage;
