import { useParams } from "react-router";
import JoinRoomModal from "../../features/room/components/JoinRoomModal";
import styles from "./RoomPage.module.scss";
import { useEffect, useRef, useState } from "react";
import { useWs } from "../../features/room/hooks/useWs";
import Chat from "../../features/room/components/Chat";
import { clearRoomState } from "../../features/room/utils/clearRoomStates";
import SearchBar from "../../features/room/components/SearchBar";
import YtSearchResults from "../../features/yt/components/YtSearchResults";
import Player from "../../features/room/components/Player";
import { usePlayer } from "../../features/room/hooks/usePlayer";
import { usePlayerSync } from "../../features/room/hooks/usePlayerSync";
import YtSearchResultsToggleButton from "../../features/yt/components/YtSearchResultsToggleButton";
import type { VideoElement } from "../../features/room/types/videoElement";
import UserListButton from "../../features/room/components/UserListButton";
import { useUsers } from "../../features/room/stores/userStore";
import { useUserId } from "../../features/auth/stores/authStore";
import { getUserRoleIconElem } from "../../features/room/utils/getUserRoleIconElem";
import { UserRole } from "../../features/room/types/user";

function RoomPage() {
  const [userJoined, setUserJoined] = useState(false);
  const [searchQuery, setSearchQuery] = useState("");
  const [resultsOpened, setResultsOpened] = useState(true);

  const playerRef = useRef<VideoElement | null>(null);

  const { roomId } = useParams();
  const { player } = usePlayer(playerRef);
  const { closeWsConn } = useWs();

  const users = useUsers();
  const userId = useUserId();
  const user = users.find((user) => user.id === userId);

  usePlayerSync(player);

  useEffect(() => {
    clearRoomState();
    closeWsConn();
  }, []);

  return (
    roomId && (
      <div className={styles.page}>
        <main className={styles.main}>
          <section className={styles["search-section"]}>
            <div className={styles["search-top"]}>
              <SearchBar setSearchQuery={setSearchQuery} setResultsOpened={setResultsOpened} />
              <YtSearchResultsToggleButton setResultsOpened={setResultsOpened} />
            </div>
            <YtSearchResults
              searchQuery={searchQuery}
              resultsOpened={resultsOpened}
              setResultsOpened={setResultsOpened}
            />
          </section>
          <div className={styles["player-section"]}>
            {userJoined && (
              <div className={styles["player-wrapper"]}>
                <Player ref={playerRef} />
              </div>
            )}
          </div>
          <JoinRoomModal roomId={roomId} onJoin={() => setUserJoined(true)} />
        </main>
        <section className={styles["social-section"]}>
          {userJoined && (
            <div className={styles["social-section__users"]}>
              <p className={styles["social-section__username"]}>
                {getUserRoleIconElem(user?.role) || ""}
                {user?.name || ""}
              </p>
              <UserListButton />
            </div>
          )}
          <div className={styles["social-section__chat"]} hidden={!userJoined}>
            <Chat roomId={roomId} />
          </div>
        </section>
      </div>
    )
  );
}

export default RoomPage;
