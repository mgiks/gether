import { confirmEmail, signUp } from "../api/api";

export function useSignUp() {
  const signUpHandler = async (
    username: string | undefined,
    email: string | undefined,
    password: string | undefined,
  ) => {
    if (!username || !email || !password) {
      return;
    }

    const resp = await signUp({ username, email, password });
    return resp.data;
  };

  const confirmEmailHandler = async (userId: string | undefined, code: string | undefined) => {
    if (!userId || !code) {
      return;
    }

    const resp = await confirmEmail({ user_id: userId, code: code });
    return resp.data;
  };

  return { signUpHandler, confirmEmailHandler };
}
