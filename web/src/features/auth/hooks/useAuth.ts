import { useContext } from "react";
import { AccessTokenContext } from "../context/AccessTokenProvider";
import { getGuestAccessToken, refreshUserAccessToken } from "../api/api";
import type { AccessToken } from "../types/token";
import type { AccessTokenResponse } from "../types/api";
import { authActions } from "../stores/authStore";

export function useAuthToken() {
  const { getAccessToken, setAccessToken } = useContext(AccessTokenContext);
  const { setIsLoggedIn, setUserId, setUserName } = authActions();

  const accessToken = getAccessToken();

  const getAuthToken = async () => {
    const expiresInSeconds = (accessToken.expiresAt - Date.now()) / 1000;

    if (expiresInSeconds > 30) {
      return accessToken;
    }

    let resp: AccessTokenResponse | undefined;

    try {
      resp = (await refreshUserAccessToken()).data;

      setIsLoggedIn(true);
      setUserId(resp.user.id);
      setUserName(resp.user.user_name!);
    } catch (err) {
      try {
        resp = (await getGuestAccessToken()).data;

        setIsLoggedIn(false);
        setUserId(resp.user.id);
        setUserName("");
      } catch (err) {
        throw new Error("Unable to obtain a valid access token", { cause: err });
      }
    }

    return setAuthToken(resp.access_token.value, resp.access_token.expires_in_seconds);
  };

  const setAuthToken = (value: string, expires_in_seconds: number) => {
    const expiresAt = expires_in_seconds * 1000 + Date.now();

    const accessToken: AccessToken = {
      value,
      expiresAt: expiresAt,
    };

    setAccessToken(accessToken);

    return accessToken;
  };

  return { getAuthToken, setAuthToken };
}
