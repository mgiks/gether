import styles from "./MainPage.module.scss";
import { useCreateRoom } from "../../features/room/hooks/useCreateRoom";
import { useNavigate } from "react-router";

function MainPage() {
  const navigate = useNavigate();
  const createRoomHandler = useCreateRoom();

  return (
    <div className={styles.page}>
      <header className={styles.header}>
        <section className={styles.header__section}>
          <button className={styles.button} onClick={() => navigate("/login")}>
            Log In
          </button>
          <button className={styles.button} onClick={() => navigate("/signup")}>
            Sign Up
          </button>
        </section>
      </header>
      <main className={styles.main}>
        <button className={styles.button} onClick={createRoomHandler}>
          Create room
        </button>
      </main>
    </div>
  );
}

export default MainPage;
