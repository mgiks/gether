import { logIn } from "../api/api";
import { useAuthToken } from "./useAuth";
import { usePageNavigate } from "../../../hooks/usePageNavigate";
import { authActions } from "../stores/authStore";

export function useLogIn() {
  const { navigateToMain } = usePageNavigate();
  const { setAuthToken } = useAuthToken();
  const { setIsLoggedIn, setUserName, setUserId } = authActions();

  const logInHandler = async (email: string | undefined, password: string | undefined) => {
    if (!email || !password) {
      return;
    }

    try {
      const resp = (await logIn({ email, password })).data;

      console.log(resp);

      setAuthToken(resp.access_token.value, resp.access_token.expires_in_seconds);
      setIsLoggedIn(true);
      setUserId(resp.user.id);
      setUserName(resp.user.user_name!);

      navigateToMain();
    } catch (err) {
      console.log(err);
    }
  };

  return { logInHandler };
}
