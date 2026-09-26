import { signUp } from "../api/api";

export function useSignUp() {
  const signUpHandler = async (
    username: string | undefined,
    email: string | undefined,
    password: string | undefined,
  ) => {
    if (!username || !email || !password) {
      return;
    }

    console.log((await signUp({ username, email, password })).data);
  };

  return { signUpHandler };
}
