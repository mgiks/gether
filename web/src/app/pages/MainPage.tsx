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
        <div className={styles.main__left}>
          <div className={styles["hero-text"]}>
            <h1 className={styles.title}>
              Watch YouTube together, <br />
              wherever you are
            </h1>

            <p className={styles.description}>
              Watch videos in sync with friends, chat as you watch, and enjoy YouTube together —
              even when you’re apart.
            </p>
          </div>
          <div className={styles["cta-section"]}>
            <button className={styles.button} onClick={createRoomHandler}>
              Create room
            </button>
            <p className={styles["cta-section__info"]}>(no account required)</p>
          </div>
        </div>
        <div className={styles.main__right}></div>
      </main>
    </div>
  );
}

export default MainPage;
