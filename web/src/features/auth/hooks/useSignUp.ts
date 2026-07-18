import type React from "react";
import { signUp } from "../api/api";

export function useSignUp(): React.SubmitEventHandler<HTMLFormElement> {
  return async (ev) => {
    ev.preventDefault();

    const formData = new FormData(ev.target);

    const formEntries = Object.fromEntries(formData);

    const resp = await signUp({
      username: formEntries["username"].toString(),
      email: formEntries["email"].toString(),
      password: formEntries["password"].toString(),
    });

    console.log(resp);
  };
}
