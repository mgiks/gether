import styles from "./MainPage.module.scss";
import { useCreateRoom } from "../../features/room/hooks/useCreateRoom";
import { usePageNavigate } from "../../hooks/usePageNavigate";
import { useIsLoggedIn } from "../../features/auth/stores/authStore";
import { useEffect } from "react";
import { useAuthToken } from "../../features/auth/hooks/useAuth";

function MainPage() {
  const { navigateToLogIn, navigateToSignUp } = usePageNavigate();
  const { createRoomHandler } = useCreateRoom();
  const { getAuthToken } = useAuthToken();
  const isLoggedIn = useIsLoggedIn();

  useEffect(() => {
    getAuthToken();
  }, []);

  return (
    <div className={styles.page}>
      <header className={styles.header}>
        <section className={styles.header__section}>
          {isLoggedIn ? (
            <button className={styles.button}>User</button>
          ) : (
            <>
              <button className={styles.button} onClick={navigateToLogIn}>
                Log In
              </button>
              <button className={styles.button} onClick={navigateToSignUp}>
                Sign Up
              </button>
            </>
          )}
        </section>
      </header>
      <main className={styles.main}>
        <h1 className={styles.title}>Watch YouTube together</h1>
        <button className={styles.button} onClick={createRoomHandler}>
          Create room
        </button>
      </main>
    </div>
  );
}

export default MainPage;
