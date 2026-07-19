import type React from "react";
import { signUp } from "../api/api";
import { usePageNavigate } from "../../../hooks/usePageNavigate";

export function useSignUp() {
  const { navigateToMain } = usePageNavigate();

  const signUpHandler: React.SubmitEventHandler<HTMLFormElement> = async (ev) => {
    ev.preventDefault();

    const formData = new FormData(ev.target);

    const username = formData.get("username")?.toString();
    const email = formData.get("email")?.toString();
    const password = formData.get("password")?.toString();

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
