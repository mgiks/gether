import { logIn } from "../api/api";
import { useAuthToken } from "./useAuth";
import { usePageNavigate } from "../../../hooks/usePageNavigate";

export function useLogIn() {
  const { navigateToMain } = usePageNavigate();
  const { setAuthToken } = useAuthToken();

  const logInHandler: React.SubmitEventHandler<HTMLFormElement> = async (ev) => {
    ev.preventDefault();

    const formData = new FormData(ev.target);

    const email = formData.get("email")?.toString();
    const password = formData.get("password")?.toString();

    if (!email || !password) {
      return;
    }

    try {
      const resp = (await logIn({ email, password })).data;
      setAuthToken(resp.access_token, resp.expires_in_seconds);
      navigateToMain();
    } catch (err) {
      console.log(err);
    }
  };

  return { logInHandler };
}
