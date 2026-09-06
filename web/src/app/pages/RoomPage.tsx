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
import Chat from "../../features/room/components/Chat";
import { clearRoomState } from "../../features/room/utils/clearRoomStates";
import SearchBar from "../../features/room/components/SearchBar";
import YtSearchResults from "../../features/yt/components/YtSearchResults";

function RoomPage() {
  const [roomComponentsShown, setRoomComponentsShown] = useState(false);
  const [searchQuery, setSearchQuery] = useState("");
  const [resultsOpened, setResultsOpened] = useState(true);

  const ytPlayerRef = useRef<YouTube | null>(null);

  const { roomId } = useParams();
  const { closeWsConn } = useWs();

  usePlayerSync(ytPlayer(ytPlayerRef));

  useEffect(() => {
    clearRoomState();
    closeWsConn();
  }, []);

  return (
    roomId && (
      <div className={styles.page}>
        <main className={styles.main}>
          <section className={styles["search-section"]}>
            <SearchBar setSearchQuery={setSearchQuery} setResultsOpened={setResultsOpened} />
            <YtSearchResults
              searchQuery={searchQuery}
              resultsOpened={resultsOpened}
              setResultsOpened={setResultsOpened}
            />
          </section>
          <div className={styles.player}>
            <YtPlayer ref={ytPlayerRef} shown={roomComponentsShown} />
          </div>
          <UserList />
          <JoinRoomModal roomId={roomId} onJoin={() => setRoomComponentsShown(true)} />
        </main>
        <section className={styles["chat-section"]}>
          <Chat roomId={roomId} shown={roomComponentsShown} />
        </section>
      </div>
    )
  );
}

export default RoomPage;
