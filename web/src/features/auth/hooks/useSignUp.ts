import { signUp } from "../api/api";
import { usePageNavigate } from "../../../hooks/usePageNavigate";

export function useSignUp() {
  const { navigateToMain } = usePageNavigate();

  const signUpHandler = async (
    username: string | undefined,
    email: string | undefined,
    password: string | undefined,
  ) => {
    if (!username || !email || !password) {
      return;
    }

    try {
      const resp = (await signUp({ username, email, password })).data;
      console.log(resp);
      navigateToMain();
    } catch (err) {
      console.log(err);
    }
  };

  return { signUpHandler };
}
