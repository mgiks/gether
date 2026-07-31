import styles from "./SignUpPage.module.scss";
import { useSignUp } from "../../features/auth/hooks/useSignUp";
import { usePageNavigate } from "../../hooks/usePageNavigate";

function SignUpPage() {
  const { navigateToMain, navigateToLogIn } = usePageNavigate();
  const { signUpHandler } = useSignUp();

  const onSubmit: React.SubmitEventHandler<HTMLFormElement> = (ev) => {
    ev.preventDefault();

    const formData = new FormData(ev.target);

    const username = formData.get("username")?.toString();
    const email = formData.get("email")?.toString();
    const password = formData.get("password")?.toString();

    signUpHandler(username, email, password);
  };

  return (
    <div className={styles.page}>
      <header className={styles.header}>
        <button className={styles.button} onClick={navigateToMain}>
          Home
        </button>
        <section className={styles.header__section}>
          <button className={styles.button} onClick={navigateToLogIn}>
            Log In
          </button>
        </section>
      </header>
      <main className={styles.main}>
        <div className={styles["signup-card"]}>
          <h1>Sign Up</h1>
          <form className={styles.form} onSubmit={onSubmit}>
            <input
              type="text"
              name="username"
              placeholder="Username"
              className={styles.form__field}
            />
            <input type="email" name="email" placeholder="Email" className={styles.form__field} />
            <input
              type="password"
              name="password"
              placeholder="Password"
              className={styles.form__field}
            />
            <input type="submit" value={"Sign Up"} className={styles.form__field} />
          </form>
        </div>
      </main>
    </div>
  );
}

export default SignUpPage;
