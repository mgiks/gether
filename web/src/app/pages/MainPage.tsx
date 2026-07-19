import styles from "./MainPage.module.scss";
import { useCreateRoom } from "../../features/room/hooks/useCreateRoom";
import { usePageNavigate } from "../../hooks/usePageNavigate";

function MainPage() {
  const { navigateToLogIn, navigateToSignUp } = usePageNavigate();
  const { createRoomHandler } = useCreateRoom();

  return (
    <div className={styles.page}>
      <header className={styles.header}>
        <section className={styles.header__section}>
          <button className={styles.button}>User</button>
          <>
            <button className={styles.button} onClick={navigateToLogIn}>
              Log In
            </button>
            <button className={styles.button} onClick={navigateToSignUp}>
              Sign Up
            </button>
          </>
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
