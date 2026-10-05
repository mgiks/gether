import styles from "./SignUpPage.module.scss";
import { useSignUp } from "../../features/auth/hooks/useSignUp";
import { usePageNavigate } from "../../hooks/usePageNavigate";
import { useState } from "react";

function SignUpPage() {
  const { navigateToMain, navigateToLogIn } = usePageNavigate();
  const { signUpHandler, confirmEmailHandler } = useSignUp();
  const [signedUp, setSignedUp] = useState(false);
  const [userId, setUserId] = useState("");

  const onSignUpSubmit: React.SubmitEventHandler<HTMLFormElement> = (ev) => {
    ev.preventDefault();

    const formData = new FormData(ev.target);

    const username = formData.get("username")?.toString();
    const email = formData.get("email")?.toString();
    const password = formData.get("password")?.toString();

    signUpHandler(username, email, password)
      .then((user) => setUserId(user!.id))
      .then(() => setSignedUp(true))
      .catch((e) => console.log(e));
  };

  const onConfirmationCodeSubmit: React.SubmitEventHandler<HTMLFormElement> = (ev) => {
    ev.preventDefault();

    const formData = new FormData(ev.target);

    const code = formData.get("code")?.toString();

    confirmEmailHandler(userId, code)
      .then(navigateToMain)
      .catch((e) => console.log(e));
  };

  return (
    <div className={styles.page}>
      <header className={styles.header}>
        <section className={styles.header__section}>
          <button className={styles.button} onClick={navigateToMain}>
            Home
          </button>
          <button className={styles.button} onClick={navigateToLogIn}>
            Log In
          </button>
        </section>
      </header>
      <main className={styles.main}>
        <div className={styles["signup-card"]}>
          <h1 className={styles.title}>{signedUp ? "Enter the confirmation code" : "Sign Up"}</h1>
          {signedUp ? (
            <ConfirmationCodeForm onSubmit={onConfirmationCodeSubmit} />
          ) : (
            <SignUpForm onSubmit={onSignUpSubmit} />
          )}
        </div>
      </main>
    </div>
  );
}

type SignUpFormProps = {
  onSubmit: React.SubmitEventHandler<HTMLFormElement>;
};

function SignUpForm({ onSubmit }: SignUpFormProps) {
  return (
    <form className={styles.form} onSubmit={onSubmit}>
      <input
        required
        type="text"
        name="username"
        placeholder="Username"
        className={styles.form__field}
        autoFocus
      />
      <input
        required
        type="email"
        name="email"
        placeholder="Email"
        className={styles.form__field}
      />
      <input
        required
        type="password"
        name="password"
        placeholder="Password"
        className={styles.form__field}
      />
      <button type="submit" className={styles.form__field + " " + styles["form__field--submit"]}>
        Create account
      </button>
    </form>
  );
}

type ConfirmationCodeFormProps = {
  onSubmit: React.SubmitEventHandler<HTMLFormElement>;
};

function ConfirmationCodeForm({ onSubmit }: ConfirmationCodeFormProps) {
  return (
    <form className={styles.form} onSubmit={onSubmit} autoFocus>
      <input
        required
        type="text"
        name="code"
        placeholder="Confirmation code"
        className={styles.form__field}
        autoFocus
      />
      <button type="submit" className={styles.form__field}>
        Confirm
      </button>
    </form>
  );
}

export default SignUpPage;
