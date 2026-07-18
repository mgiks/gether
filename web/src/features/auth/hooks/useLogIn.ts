import { logIn } from "../api/api";

export function useLogIn(): React.SubmitEventHandler<HTMLFormElement> {
  return async (ev) => {
    ev.preventDefault();

    const formData = new FormData(ev.target);

    const formEntries = Object.fromEntries(formData);

    const resp = await logIn({
      email: formEntries["email"].toString(),
      password: formEntries["password"].toString(),
    });

    console.log(resp);
  };
}
