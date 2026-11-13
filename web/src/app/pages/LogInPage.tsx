import styles from "./LogInPage.module.scss";
import { useLogIn } from "../../features/auth/hooks/useLogIn";
import { usePageNavigate } from "../../hooks/usePageNavigate";

function LogInPage() {
  const { navigateToMain, navigateToSignUp } = usePageNavigate();
  const { logInHandler } = useLogIn();

  const onSubmit: React.SubmitEventHandler<HTMLFormElement> = (ev) => {
    ev.preventDefault();

    const formData = new FormData(ev.target);

    const email = formData.get("email")?.toString();
    const password = formData.get("password")?.toString();

    logInHandler(email, password);
  };

  return (
    <div className={styles.page}>
      <header className={styles.header}>
        <section className={styles.header__section}>
          <button className={styles.button} onClick={navigateToMain}>
            Home
          </button>
          <button className={styles.button} onClick={navigateToSignUp}>
            Sign Up
          </button>
        </section>
      </header>
      <main className={styles.main}>
        <div className={styles["signup-card"]}>
          <h1 className={styles.title}>Log In</h1>
          <form className={styles.form} onSubmit={onSubmit}>
            <input
              type="email"
              name="email"
              placeholder="Email"
              autoFocus
              className={styles.form__field}
              required
            />
            <input
              type="password"
              name="password"
              placeholder="Password"
              className={styles.form__field}
              required
            />
            <input type="submit" value={"Log In"} className={styles.button} />
          </form>
        </div>
      </main>
    </div>
  );
}

export default LogInPage;
